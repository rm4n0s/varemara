package lower

import (
	"go/constant"
	"math"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/types"
)

// The vectors of the package simd (SPEC §5.4) are lowered in two ways. A
// backend that knows vectors gets the type Vec and the operations of
// vecir.go. With Options.NoSIMD, the flag -no-simd, a vector is a struct
// that holds an array of its elements, and every operation is written out
// here as a loop over them: what the program does is the same, element by
// element, and a backend needs to know nothing of vectors.
//
// Every operation has one function here, which takes and returns values in
// whichever of the two forms the program has.

// vecType returns the lowered type of the vector with n elements of the
// type elem.
func (l *lowerer) vecType(elem Type, n int) Type {
	v := &Vec{Elem: elem, N: n}
	if !l.opts.NoSIMD {
		return v
	}
	name := "simd_" + vecName(v)
	if st := l.vecStructs[name]; st != nil {
		return st
	}
	key := name
	if _, taken := l.symbols[name]; taken {
		name = l.unique(name, "the vector type "+name)
	}
	l.symbols[name] = "the vector type " + name
	st := &Struct{Name: name, Vec: v, Fields: []Field{{"v", &Array{Len: int64(n), Elem: elem}}}}
	if l.vecStructs == nil {
		l.vecStructs = map[string]*Struct{}
	}
	l.vecStructs[key] = st
	l.prog.Types = append(l.prog.Types, st)
	return st
}

// vecName returns the name that the package simd gives to the vector t:
// F32x4.
func vecName(t *Vec) string { return VecElemName(t.Elem) + t.String()[len(t.Elem.String()):] }

// VecElemName returns the letters that the names of the vectors with
// elements of the type t start with: F32, I8, U64.
func VecElemName(t Type) string {
	bits := t.String()
	for i := range bits {
		if bits[i] >= '0' && bits[i] <= '9' {
			bits = bits[i:]
			break
		}
	}
	switch t := t.(type) {
	case *Float:
		return "F" + bits
	case *Int:
		if t.Signed {
			return "I" + bits
		}
	}
	return "U" + bits
}

// vecOf returns the vector that the lowered type t is, in either form, or
// nil for any other type.
func vecOf(t Type) *Vec {
	switch t := t.(type) {
	case *Vec:
		return t
	case *Struct:
		return t.Vec
	}
	return nil
}

// typeOfVec returns the lowered type of the vector v in the form that the
// program has.
func (l *lowerer) typeOfVec(v *Vec) Type { return l.vecType(v.Elem, v.N) }

// vecElem returns the place of the element i of the vector in x.
func (l *lowerer) vecElem(x Place, i Expr) Place {
	if l.opts.NoSIMD {
		return &IndexOf{X: &FieldOf{X: x, Index: 0}, Index: i}
	}
	return &VecElem{X: x, Index: i}
}

// vecLoop emits a loop that runs body for the numbers from 0 to n-1.
func (l *lowerer) vecLoop(n Expr, body func(i Expr)) {
	index := l.newLocal("i", l.IntType)
	ip := &LocalRef{Local: index}
	l.assign(ip, l.intConst(0))
	label := l.newLabel()
	label.Used = true
	pos := l.pos
	list := l.block(func() {
		l.emit(&If{At: pos, Cond: &Binary{Op: Ge, X: &Load{X: ip}, Y: n}, Then: []Stmt{&Break{At: pos, Label: label}}})
		body(&Load{X: ip})
		l.assign(ip, &Binary{Op: Add, X: &Load{X: ip}, Y: l.intConst(1)})
	})
	l.emit(&Loop{At: pos, Label: label, Body: list})
}

// eachElem returns a new vector of the type t, for a program without
// vectors: fill writes the element i into its place out, once for every i.
func (l *lowerer) eachElem(t *Vec, fill func(out Place, i Expr)) Expr {
	result := l.newLocal("v", l.typeOfVec(t))
	rp := &LocalRef{Local: result}
	l.vecLoop(l.intConst(int64(t.N)), func(i Expr) { fill(l.vecElem(rp, i), i) })
	result.Temp = true // not assigned again
	return &Load{X: rp}
}

// elemsOf returns a function that reads an element of the vector x, for a
// program without vectors. x is read only in the statements that follow at
// once.
func (l *lowerer) elemsOf(x Expr) func(i Expr) Expr {
	p := l.asPlace(x)
	return func(i Expr) Expr { return &Load{X: l.vecElem(p, i)} }
}

// vecBinary returns "x op y" for two vectors of one type, element by
// element. A comparison gives a mask.
func (l *lowerer) vecBinary(op Op, x, y Expr) Expr {
	if !l.opts.NoSIMD {
		return &VecBinary{Op: op, X: x, Y: y}
	}
	v := vecOf(x.Type())
	xs, ys := l.elemsOf(x), l.elemsOf(y)
	if op.IsComparison() {
		mask := maskOf(v)
		return l.eachElem(mask, func(out Place, i Expr) {
			l.assign(out, &Const{Typ: mask.Elem})
			l.emit(&If{At: l.pos, Cond: &Binary{Op: op, X: xs(i), Y: ys(i)},
				Then: []Stmt{&Assign{At: l.pos, Dst: out, Src: allOnes(mask.Elem)}}})
		})
	}
	if op == AddSat || op == SubSat {
		plain := Add
		if op == SubSat {
			plain = Sub
		}
		return l.eachElem(v, func(out Place, i Expr) {
			// Worked out in 32 bits, where nothing wraps around.
			wide := func(x Expr) Expr { return &Convert{To: Int32Type, X: x} }
			r := &Binary{Op: plain, X: wide(xs(i)), Y: wide(ys(i))}
			l.assign(out, &Convert{To: v.Elem, X: l.clamp(r, v.Elem.(*Int))})
		})
	}
	return l.eachElem(v, func(out Place, i Expr) { l.assign(out, &Binary{Op: op, X: xs(i), Y: ys(i)}) })
}

// rangeOf returns the smallest and the largest value of an integer type of
// less than 64 bits.
func rangeOf(t *Int) (lowest, highest int64) {
	if t.Signed {
		return -1 << (t.Bits - 1), 1<<(t.Bits-1) - 1
	}
	return 0, 1<<t.Bits - 1
}

// allOnes returns the number of the type t, an integer without a sign, that
// has all its bits set.
func allOnes(t Type) *Const {
	return &Const{Typ: t, Bits: ^uint64(0) >> (64 - uint(t.(*Int).Bits))}
}

// vecUnary returns "op x" for a vector, element by element.
func (l *lowerer) vecUnary(op Op, x Expr) Expr {
	if !l.opts.NoSIMD {
		return &VecUnary{Op: op, X: x}
	}
	xs := l.elemsOf(x)
	t := vecOf(x.Type())
	return l.eachElem(t, func(out Place, i Expr) {
		y := xs(i)
		if op == Sqrt && !Same(t.Elem, Float64Type) {
			// The root of a float32 as a float64, rounded once more, is the
			// correctly rounded one.
			l.assign(out, &Convert{To: t.Elem, X: &Unary{Op: op, X: &Convert{To: Float64Type, X: y}}})
			return
		}
		l.assign(out, &Unary{Op: op, X: y})
	})
}

// vecShift returns x with every element shifted by count, a uint64 that
// may be the width of an element or more when wide is set.
func (l *lowerer) vecShift(op Op, x, count Expr, wide bool) Expr {
	count = l.reuse(count)
	if !l.opts.NoSIMD {
		return &VecShift{Op: op, X: x, Count: count, Wide: wide}
	}
	xs := l.elemsOf(x)
	return l.eachElem(vecOf(x.Type()), func(out Place, i Expr) {
		l.assign(out, &Binary{Op: op, X: xs(i), Y: count, Wide: wide})
	})
}

// vecArith returns "x op y" for an operator of the source whose left
// operand is a vector: the other is one too, or the count of a shift.
func (l *lowerer) vecArith(op Op, x, y Expr) Expr {
	if op != Shl && op != Shr {
		return l.vecBinary(op, x, y)
	}
	// The count of a shift is checked as for a single number.
	shift := l.arith(op, &Const{Typ: vecOf(x.Type()).Elem}, y).(*Binary)
	return l.vecShift(op, x, shift.Y, shift.Wide)
}

// vecSplat returns the vector of the type t whose elements are all x.
func (l *lowerer) vecSplat(t *Vec, x Expr) Expr {
	x = l.reuse(x)
	if !l.opts.NoSIMD {
		return &VecSplat{Typ: t, X: x}
	}
	return l.eachElem(t, func(out Place, i Expr) { l.assign(out, x) })
}

// vecLit lowers the literal e of the vector type t.
func (l *lowerer) vecLit(e *ast.CompositeLit, t *types.Vector) Expr {
	typ := l.typ(t)
	if len(e.Elts) == 0 {
		return zero(typ)
	}
	want := make([]types.Type, len(e.Elts))
	for i := range want {
		want[i] = t.Elem()
	}
	elems := l.operands(e.Elts, want)
	if !l.opts.NoSIMD {
		return &VecLit{Typ: vecOf(typ), Elems: elems}
	}
	result := l.newLocal("v", typ)
	rp := &LocalRef{Local: result}
	for i, x := range elems {
		l.assign(l.vecElem(rp, l.intConst(int64(i))), x)
	}
	result.Temp = true // not assigned again
	return &Load{X: rp}
}

// vecLoad returns the vector of the type t in the memory at data, a pointer
// without a type. With n, a number of elements up to all of them, the
// others are zero.
func (l *lowerer) vecLoad(t *Vec, data, n Expr) Expr {
	ptr := l.pointer(&Ptr{Elem: t.Elem}, data, WhyBlock)
	if !l.opts.NoSIMD {
		return &VecLoad{Typ: t, Ptr: ptr, Len: n}
	}
	ptr = l.settle(ptr)
	if n == nil {
		return l.eachElem(t, func(out Place, i Expr) { l.assign(out, &Load{X: l.elemPlace(ptr, t.Elem, i)}) })
	}
	result := l.newLocal("v", l.typeOfVec(t))
	rp := &LocalRef{Local: result}
	l.assign(rp, zero(rp.Type()))
	l.vecLoop(n, func(i Expr) { l.assign(l.vecElem(rp, i), &Load{X: l.elemPlace(ptr, t.Elem, i)}) })
	result.Temp = true // not assigned again
	return &Load{X: rp}
}

// vecStore emits the store of the vector x, or with n of its first elements,
// to the memory at data.
func (l *lowerer) vecStore(data, x, n Expr) {
	t := vecOf(x.Type())
	ptr := l.pointer(&Ptr{Elem: t.Elem}, data, WhyBlock)
	if !l.opts.NoSIMD {
		l.emit(&VecStore{At: l.pos, Ptr: ptr, X: x, Len: n})
		return
	}
	// The memory may be that of x itself: x is read first.
	ptr = l.settle(ptr)
	xs := l.elemsOf(l.settle(x))
	if n == nil {
		n = l.intConst(int64(t.N))
	}
	l.vecLoop(n, func(i Expr) { l.assign(l.elemPlace(ptr, t.Elem, i), xs(i)) })
}

// vecSelect returns the elements of x where the mask is set, and those of y
// elsewhere.
func (l *lowerer) vecSelect(mask, x, y Expr) Expr {
	if !l.opts.NoSIMD {
		return &VecSelect{Mask: mask, X: x, Y: y}
	}
	ms, xs, ys := l.elemsOf(mask), l.elemsOf(x), l.elemsOf(y)
	return l.eachElem(vecOf(x.Type()), func(out Place, i Expr) {
		l.assign(out, ys(i))
		m := ms(i)
		l.emit(&If{At: l.pos, Cond: &Binary{Op: Ne, X: m, Y: zero(m.Type())}, Then: []Stmt{&Assign{At: l.pos, Dst: out, Src: xs(i)}}})
	})
}

// vecPick returns "x[i] op y[i] ? x[i] : y[i]": the smaller elements for Lt and
// the larger ones for Gt. With a NaN it is y[i]. It is written so, and not as
// the minimum of the processor, since those differ in what they answer for a
// NaN and for the two zeros.
func (l *lowerer) vecPick(op Op, x, y Expr) Expr {
	x, y = l.reuse(x), l.reuse(y)
	return l.vecSelect(l.vecBinary(op, x, y), x, y)
}

// vecBits returns a number with one bit for each element of a mask.
func (l *lowerer) vecBits(mask Expr) Expr {
	if !l.opts.NoSIMD {
		return &VecBits{X: mask}
	}
	t := vecOf(mask.Type())
	ms := l.elemsOf(mask)
	result := l.newLocal("bits", &Int{Bits: max(t.N, 8)})
	rp := &LocalRef{Local: result}
	l.assign(rp, zero(rp.Type()))
	l.vecLoop(l.intConst(int64(t.N)), func(i Expr) {
		bit := &Binary{Op: And, X: ms(i), Y: &Const{Typ: t.Elem, Bits: 1}}
		l.assign(rp, &Binary{Op: Or, X: &Load{X: rp}, Y: &Binary{Op: Shl, X: &Convert{To: rp.Type(), X: bit}, Y: l.toUint(i)}})
	})
	result.Temp = true // not assigned again
	return &Load{X: rp}
}

// vecCast returns the bits of x as the vector type t, which has the same
// size.
func (l *lowerer) vecCast(t *Vec, x Expr) Expr {
	if !l.opts.NoSIMD {
		return &VecCast{To: t, X: x}
	}
	return &Load{X: &Deref{Ptr: &Convert{To: &Ptr{Elem: l.typeOfVec(t)}, X: &AddrOf{X: l.asPlace(x)}, Why: WhyBytes}}}
}

// vecPermute returns the elements of x in another order.
func (l *lowerer) vecPermute(x Expr, index []int) Expr {
	if !l.opts.NoSIMD {
		return &VecPermute{X: l.reuse(x), Index: index}
	}
	p := l.asPlace(x)
	result := l.newLocal("v", x.Type())
	rp := &LocalRef{Local: result}
	for i, from := range index {
		l.assign(l.vecElem(rp, l.intConst(int64(i))), &Load{X: l.vecElem(p, l.intConst(int64(from)))})
	}
	result.Temp = true // not assigned again
	return &Load{X: rp}
}

// vecLookup returns the elements of the table x that index names.
func (l *lowerer) vecLookup(x, index Expr) Expr {
	if !l.opts.NoSIMD {
		return &VecLookup{X: x, Index: index}
	}
	table, is := l.asPlace(x), l.elemsOf(index)
	return l.eachElem(vecOf(x.Type()), func(out Place, i Expr) {
		at := l.reuse(is(i))
		l.assign(out, zero(Uint8Type))
		// In the same half as the element that it is for.
		from := &Binary{Op: Or,
			X: &Binary{Op: And, X: i, Y: l.intConst(16)},
			Y: &Convert{To: l.IntType, X: &Binary{Op: And, X: at, Y: &Const{Typ: Uint8Type, Bits: 15}}}}
		l.emit(&If{At: l.pos, Cond: &Binary{Op: Lt, X: at, Y: &Const{Typ: Uint8Type, Bits: 0x80}},
			Then: []Stmt{&Assign{At: l.pos, Dst: out, Src: &Load{X: l.vecElem(table, from)}}}})
	})
}

// vecHalf returns one half of the elements of a vector of 256 bits.
func (l *lowerer) vecHalf(x Expr, high bool) Expr {
	if !l.opts.NoSIMD {
		return &VecHalf{X: x, High: high}
	}
	t := vecOf(x.Type())
	half := &Vec{Elem: t.Elem, N: t.N / 2}
	return l.vecPart(half, x, high)
}

// vecPart returns a vector of the type t with the elements of x from the
// first on, or from the middle on, each converted to the type of t's.
func (l *lowerer) vecPart(t *Vec, x Expr, high bool) Expr {
	first := l.intConst(0)
	if high {
		first = l.intConst(int64(t.N))
	}
	xs := l.elemsOf(x)
	return l.eachElem(t, func(out Place, i Expr) {
		l.assign(out, converted(t.Elem, xs(&Binary{Op: Add, X: i, Y: first})))
	})
}

// converted returns x as a value of the number type t (SPEC §7.1).
func converted(t Type, x Expr) Expr {
	if Same(t, x.Type()) {
		return x
	}
	_, isInt := t.(*Int)
	_, wasInt := x.Type().(*Int)
	return &Convert{To: t, X: x, Saturating: isInt && !wasInt}
}

// vecJoin returns the elements of x, then those of y.
func (l *lowerer) vecJoin(x, y Expr) Expr {
	if !l.opts.NoSIMD {
		return &VecJoin{X: x, Y: y}
	}
	half := vecOf(x.Type())
	xs, ys := l.elemsOf(x), l.elemsOf(y)
	result := l.newLocal("v", l.vecType(half.Elem, half.N*2))
	rp := &LocalRef{Local: result}
	n := l.intConst(int64(half.N))
	l.vecLoop(n, func(i Expr) {
		l.assign(l.vecElem(rp, i), xs(i))
		l.assign(l.vecElem(rp, &Binary{Op: Add, X: i, Y: n}), ys(i))
	})
	result.Temp = true // not assigned again
	return &Load{X: rp}
}

// vecConvert returns x with each element converted to the type of those of t
// (SPEC §7.1), which has as many. With saturate an integer that does not fit
// is the nearest one that does, as a float always is.
func (l *lowerer) vecConvert(t *Vec, x Expr, saturate bool) Expr {
	from := vecOf(x.Type())
	if Same(t, from) {
		return x
	}
	toInt, isInt := t.Elem.(*Int)
	fromInt, wasInt := from.Elem.(*Int)
	if l.opts.NoSIMD {
		xs := l.elemsOf(x)
		return l.eachElem(t, func(out Place, i Expr) {
			y := xs(i)
			if saturate {
				y = l.clamp(y, toInt)
			}
			l.assign(out, converted(t.Elem, y))
		})
	}
	int32s := &Vec{Elem: Int32Type, N: t.N}
	switch {
	case saturate && fromInt.Signed && fromInt.Bits <= 32:
		return &VecConvert{To: t, X: x, Saturate: true}
	case saturate:
		lowest, highest := rangeOf(toInt)
		bound := func(v int64) Expr { return l.vecSplat(from, &Const{Typ: from.Elem, Bits: uint64(v)}) }
		if fromInt.Signed {
			x = l.vecPick(Gt, x, bound(lowest))
		}
		return &VecConvert{To: t, X: l.vecPick(Lt, x, bound(highest))}

	case isInt && !wasInt && toInt.Bits <= 16:
		// A float32 by way of an int32, which takes a value out of its range
		// to its ends and so to those of the smaller type.
		x = l.vecConvert(int32s, x, false)
		if toInt.Signed {
			return &VecConvert{To: t, X: x, Saturate: true}
		}
		_, highest := rangeOf(toInt)
		x = l.vecPick(Gt, x, zero(x.Type()))
		return &VecConvert{To: t, X: l.vecPick(Lt, x, l.vecSplat(int32s, &Const{Typ: Int32Type, Bits: uint64(highest)}))}
	case isInt && !wasInt && Same(t, int32s):
		return l.floatsToInts(t, x)
	case isInt && !wasInt:
		// No processor of SPEC §1 has it for all of them.
		x = l.reuse(x)
		elems := make([]Expr, t.N)
		for i := range elems {
			elems[i] = converted(t.Elem, &Load{X: l.vecElem(l.asPlace(x), l.intConst(int64(i)))})
		}
		return &VecLit{Typ: t, Elems: elems}

	case !isInt && wasInt && fromInt.Bits <= 16:
		return &VecConvert{To: t, X: &VecConvert{To: int32s, X: x}}
	}
	return &VecConvert{To: t, X: x}
}

// floatsToInts returns the floats of x as the int32 of t: the fraction is cut,
// a value that does not fit becomes the nearest one that does, and a NaN 0
// (SPEC §7.1). The conversion itself gets only values that fit.
func (l *lowerer) floatsToInts(t *Vec, x Expr) Expr {
	from := vecOf(x.Type())
	splat := func(v float64) Expr { return l.vecSplat(from, &Const{Typ: from.Elem, Float: v}) }
	x = l.reuse(x)
	if Same(from.Elem, Float64Type) {
		// A float64 holds both ends.
		number := l.temp(l.vecSelect(l.vecBinary(Eq, x, x), x, zero(from)))
		y := l.vecPick(Gt, number, splat(math.MinInt32))
		return &VecConvert{To: t, X: l.vecPick(Lt, y, splat(math.MaxInt32))}
	}
	// A float32 does not hold the largest int32, but the number after it.
	const end = math.MaxInt32 + 1
	above, below := l.temp(l.vecBinary(Ge, x, splat(end))), l.temp(l.vecBinary(Lt, x, splat(-end)))
	fits := l.vecBinary(And, l.vecBinary(Lt, x, splat(end)), l.vecBinary(Ge, x, splat(-end)))
	y := &VecConvert{To: t, X: l.vecSelect(fits, x, zero(from))}
	ints := func(v int64) Expr { return l.vecSplat(t, &Const{Typ: Int32Type, Bits: uint64(v)}) }
	return l.vecSelect(above, ints(math.MaxInt32), l.vecSelect(below, ints(math.MinInt32), y))
}

// clamp returns the integer x, or the nearest value that the type t holds.
func (l *lowerer) clamp(x Expr, t *Int) Expr {
	lowest, highest := rangeOf(t)
	from := x.Type().(*Int)
	r := l.newLocal("r", from)
	rp := &LocalRef{Local: r}
	l.assign(rp, x)
	limit := func(op Op, v int64) {
		bound := &Const{Typ: from, Bits: uint64(v)}
		l.emit(&If{At: l.pos, Cond: &Binary{Op: op, X: &Load{X: rp}, Y: bound}, Then: []Stmt{&Assign{At: l.pos, Dst: rp, Src: bound}}})
	}
	if from.Signed {
		limit(Lt, lowest)
	}
	limit(Gt, highest)
	return &Load{X: rp}
}

// vecWiden returns one half of the elements of x, each converted to the type
// of those of t, which is twice as large.
func (l *lowerer) vecWiden(t *Vec, x Expr, high bool) Expr {
	if l.opts.NoSIMD {
		return l.vecPart(t, x, high)
	}
	if l.SizeOf(t) == 32 {
		return l.vecConvert(t, l.vecHalf(x, high), false)
	}
	return &VecWiden{To: t, X: x, High: high}
}

// vecNarrow returns the elements of x and then those of y, each converted to
// the type of those of t, which is half as large.
func (l *lowerer) vecNarrow(t *Vec, x, y Expr, saturate bool) Expr {
	if l.SizeOf(t) == 16 {
		return l.vecConvert(t, l.vecJoin(x, y), saturate)
	}
	half := &Vec{Elem: t.Elem, N: t.N / 2}
	x = l.vecConvert(half, x, saturate)
	return l.vecJoin(x, l.vecConvert(half, y, saturate))
}

// vecAbs returns the absolute value of every element. That of a float is the
// float without its sign, a NaN and the zeros included; that of the smallest
// integer is itself.
func (l *lowerer) vecAbs(x Expr) Expr {
	t := vecOf(x.Type())
	if _, isInt := t.Elem.(*Int); isInt {
		// With s all ones for a negative element: (x ^ s) - s.
		x = l.reuse(x)
		s := l.reuse(l.vecCast(t, l.vecBinary(Lt, x, zero(x.Type()))))
		return l.vecBinary(Sub, l.vecBinary(Xor, x, s), s)
	}
	bits := maskOf(t)
	rest := &Const{Typ: bits.Elem, Bits: allOnes(bits.Elem).Bits >> 1}
	return l.vecCast(t, l.vecBinary(And, l.vecCast(bits, x), l.vecSplat(bits, rest)))
}

// vecReduce makes one number of all elements of x: combine puts two vectors
// together element by element, first each element with its neighbour, then
// the pairs, and so on: "(x0+x1) + (x2+x3)" (SPEC §5.4).
func (l *lowerer) vecReduce(x Expr, combine func(x, y Expr) Expr) Expr {
	n := vecOf(x.Type()).N
	for step := 1; step < n; step *= 2 {
		// The element 0 gets what the element step has.
		x = l.reuse(x)
		index := make([]int, n)
		for i := range index {
			index[i] = (i + step) % n
		}
		x = combine(x, l.vecPermute(x, index))
	}
	return &Load{X: l.vecElem(l.asPlace(x), l.intConst(0))}
}

// maskCount returns how many elements of a mask are set, as an int: the
// number of the bits that are set in VecBits.
func (l *lowerer) maskCount(mask Expr) Expr {
	n := vecOf(mask.Type()).N
	num := func(v uint64) Expr { return &Const{Typ: l.UintType, Bits: v} }
	x := l.temp(l.toUint(l.vecBits(mask)))
	// The sums of 2, of 4 and of 8 bits at their places, then of the bytes.
	for _, s := range []struct{ shift, keep uint64 }{{1, 0x55555555}, {2, 0x33333333}, {4, 0x0F0F0F0F}, {8, 0x00FF00FF}, {16, 0xFFFF}} {
		if s.shift >= uint64(n) {
			break
		}
		high := &Binary{Op: And, X: &Binary{Op: Shr, X: x, Y: num(s.shift)}, Y: num(s.keep)}
		x = l.temp(&Binary{Op: Add, X: &Binary{Op: And, X: x, Y: num(s.keep)}, Y: high})
	}
	return &Convert{To: l.IntType, X: x}
}

// vecMemory returns the address of the first element of the slice in s, for
// a vector with n elements. With part it returns how many of them the slice
// has too; otherwise the slice must have them all, and one that does not
// ends the program as s[n-1] would.
func (l *lowerer) vecMemory(s Expr, n int, part bool) (data, count Expr) {
	sp := l.asPlace(s)
	data = &Load{X: &FieldOf{X: sp, Index: 0}}
	length := Expr(&Load{X: &FieldOf{X: sp, Index: 1}})
	all := l.intConst(int64(n))
	if !part {
		if !l.opts.NoBoundsCheck {
			l.emit(&If{At: l.pos, Cond: &Binary{Op: Lt, X: length, Y: all},
				Then: []Stmt{&Panic{At: l.pos, Kind: IndexOutOfRange, Args: []Expr{l.intConst(int64(n - 1)), length}}}})
		}
		return data, nil
	}
	local := l.newLocal("n", l.IntType)
	np := &LocalRef{Local: local}
	l.assign(np, all)
	l.emit(&If{At: l.pos, Cond: &Binary{Op: Lt, X: length, Y: all}, Then: []Stmt{&Assign{At: l.pos, Dst: np, Src: length}}})
	local.Temp = true // not assigned again
	return data, &Load{X: np}
}

// vectorFunc returns the function of the package simd or the method of a
// vector that the call e calls, with the expression of its receiver, or nil
// for any other call.
func (l *lowerer) vectorFunc(e *ast.CallExpr) (*types.VectorFunc, ast.Expr) {
	if !l.hasVectors {
		return nil, nil
	}
	var name *ast.Ident
	var recv ast.Expr
	switch f := unparen(e.Fun).(type) {
	case *ast.Ident:
		name = f // in the package simd itself
	case *ast.SelectorExpr:
		name = f.Sel
		if l.qualified(f) == nil {
			recv = f.X
		}
	}
	if b, ok := l.info.Uses[name].(*types.Builtin); ok && b.Vector() != nil {
		return b.Vector(), recv
	}
	return nil, nil
}

// vectorOperands lowers the receiver and the arguments of the call e of f,
// from left to right.
func (l *lowerer) vectorOperands(e *ast.CallExpr, f *types.VectorFunc, recv ast.Expr) (x Expr, args []Expr) {
	if recv != nil {
		if _, isPtr := l.typeOf(recv).(*types.Pointer); isPtr {
			x = &Load{X: &Deref{Ptr: l.follow(l.expr(recv))}}
		} else {
			x = l.expr(recv)
		}
		if !stable(x) && l.anyMayCall(e.Args) {
			x = l.temp(x)
		}
	}
	return x, l.operands(e.Args, f.Params())
}

// vecStoreCall emits what f, Store or StorePart, does with the vector x and
// the slice s.
func (l *lowerer) vecStoreCall(f *types.VectorFunc, x, s Expr) {
	data, n := l.vecMemory(s, vecOf(x.Type()).N, f.Op() == types.VecStorePart)
	l.vecStore(data, x, n)
}

// vectorOps has the operation of the methods that are one.
var vectorOps = map[types.VectorOp]Op{
	types.VecEq: Eq, types.VecNe: Ne, types.VecLt: Lt, types.VecLe: Le, types.VecGt: Gt, types.VecGe: Ge,
	types.VecAddSat: AddSat, types.VecSubSat: SubSat,
}

// vectorCall lowers the call e of f, a function of the package simd or a
// method of the vector or mask recv.
func (l *lowerer) vectorCall(e *ast.CallExpr, f *types.VectorFunc, recv ast.Expr) []Expr {
	x, args := l.vectorOperands(e, f, recv)
	if !f.Pure() {
		l.vecStoreCall(f, x, args[0])
		return nil
	}
	one := func(x Expr) []Expr { return []Expr{x} }
	result := vecOf(l.typ(l.typeOf(e)))
	switch op := f.Op(); op {
	case types.VecSplat:
		return one(l.vecSplat(result, args[0]))
	case types.VecLoad, types.VecLoadPart:
		data, n := l.vecMemory(args[0], result.N, op == types.VecLoadPart)
		return one(l.vecLoad(result, data, n))

	case types.VecEq, types.VecNe, types.VecLt, types.VecLe, types.VecGt, types.VecGe, types.VecAddSat, types.VecSubSat:
		return one(l.vecBinary(vectorOps[op], x, args[0]))
	case types.VecMin:
		return one(l.vecPick(Lt, x, args[0]))
	case types.VecMax:
		return one(l.vecPick(Gt, x, args[0]))
	case types.VecAbs:
		return one(l.vecAbs(x))
	case types.VecSqrt:
		return one(l.vecUnary(Sqrt, x))
	case types.VecSum:
		return one(l.vecReduce(x, func(x, y Expr) Expr { return l.vecBinary(Add, x, y) }))
	case types.VecMinOf:
		return one(l.vecReduce(x, func(x, y Expr) Expr { return l.vecPick(Lt, x, y) }))
	case types.VecMaxOf:
		return one(l.vecReduce(x, func(x, y Expr) Expr { return l.vecPick(Gt, x, y) }))

	case types.MaskBits:
		return one(l.vecBits(x))
	case types.MaskAny:
		bits := l.vecBits(x)
		return one(&Binary{Op: Ne, X: bits, Y: zero(bits.Type())})
	case types.MaskAll:
		bits := l.vecBits(x)
		return one(&Binary{Op: Eq, X: bits, Y: &Const{Typ: bits.Type(), Bits: 1<<vecOf(x.Type()).N - 1}})
	case types.MaskCount:
		return one(l.maskCount(x))
	case types.MaskAnd:
		return one(l.vecBinary(And, x, args[0]))
	case types.MaskOr:
		return one(l.vecBinary(Or, x, args[0]))
	case types.MaskNot:
		return one(l.vecUnary(Compl, x))
	case types.MaskSelect:
		return one(l.vecSelect(x, args[0], args[1]))

	case types.VecLookup:
		return one(l.vecLookup(x, args[0]))
	case types.VecPermute:
		index := make([]int, len(e.Args))
		for i, arg := range e.Args {
			v, _ := constant.Int64Val(constant.ToInt(l.info.Types[arg].Value))
			index[i] = int(v)
		}
		return one(l.vecPermute(x, index))
	case types.VecCrypto:
		return one(l.vecCrypto(f, args))
	case types.VecLo, types.VecHi:
		return one(l.vecHalf(x, op == types.VecHi))
	case types.VecJoin:
		return one(l.vecJoin(args[0], args[1]))
	case types.VecAs:
		return one(l.vecCast(result, x))
	case types.VecTo:
		return one(l.vecConvert(result, x, false))
	case types.VecWidenLo, types.VecWidenHi:
		return one(l.vecWiden(result, x, op == types.VecWidenHi))
	case types.VecNarrow, types.VecNarrowSat:
		hi := zero(x.Type())
		if len(args) > 0 {
			hi = args[0]
		}
		return one(l.vecNarrow(result, x, hi, op == types.VecNarrowSat))
	}
	panic("lower: unknown function of a vector: " + f.Name())
}
