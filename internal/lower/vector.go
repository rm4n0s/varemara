package lower

import (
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
	index := l.newLocal("i", IntType)
	ip := &LocalRef{Local: index}
	l.assign(ip, intConst(0))
	label := l.newLabel()
	label.Used = true
	pos := l.pos
	list := l.block(func() {
		l.emit(&If{At: pos, Cond: &Binary{Op: Ge, X: &Load{X: ip}, Y: n}, Then: []Stmt{&Break{At: pos, Label: label}}})
		body(&Load{X: ip})
		l.assign(ip, &Binary{Op: Add, X: &Load{X: ip}, Y: intConst(1)})
	})
	l.emit(&Loop{At: pos, Label: label, Body: list})
}

// eachElem returns a new vector of the type t, for a program without
// vectors: fill writes the element i into its place out, once for every i.
func (l *lowerer) eachElem(t *Vec, fill func(out Place, i Expr)) Expr {
	result := l.newLocal("v", l.typeOfVec(t))
	rp := &LocalRef{Local: result}
	l.vecLoop(intConst(int64(t.N)), func(i Expr) { fill(l.vecElem(rp, i), i) })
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
	return l.eachElem(v, func(out Place, i Expr) { l.assign(out, &Binary{Op: op, X: xs(i), Y: ys(i)}) })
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
	return l.eachElem(vecOf(x.Type()), func(out Place, i Expr) { l.assign(out, &Unary{Op: op, X: xs(i)}) })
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
		l.assign(l.vecElem(rp, intConst(int64(i))), x)
	}
	result.Temp = true // not assigned again
	return &Load{X: rp}
}

// vecLoad returns the vector of the type t in the memory at data, a pointer
// without a type. With n, a number of elements up to all of them, the
// others are zero.
func (l *lowerer) vecLoad(t *Vec, data, n Expr) Expr {
	ptr := Expr(&Convert{To: &Ptr{Elem: t.Elem}, X: data})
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
	ptr := Expr(&Convert{To: &Ptr{Elem: t.Elem}, X: data})
	if !l.opts.NoSIMD {
		l.emit(&VecStore{At: l.pos, Ptr: ptr, X: x, Len: n})
		return
	}
	// The memory may be that of x itself: x is read first.
	ptr = l.settle(ptr)
	xs := l.elemsOf(l.settle(x))
	if n == nil {
		n = intConst(int64(t.N))
	}
	l.vecLoop(n, func(i Expr) { l.assign(l.elemPlace(ptr, t.Elem, i), xs(i)) })
}

// vecMemory returns the address of the first element of the slice in s, for
// a vector with n elements. With part it returns how many of them the slice
// has too; otherwise the slice must have them all, and one that does not
// ends the program as s[n-1] would.
func (l *lowerer) vecMemory(s Expr, n int, part bool) (data, count Expr) {
	sp := l.asPlace(s)
	data = &Load{X: &FieldOf{X: sp, Index: 0}}
	length := Expr(&Load{X: &FieldOf{X: sp, Index: 1}})
	all := intConst(int64(n))
	if !part {
		if !l.opts.NoBoundsCheck {
			l.emit(&If{At: l.pos, Cond: &Binary{Op: Lt, X: length, Y: all},
				Then: []Stmt{&Panic{At: l.pos, Kind: IndexOutOfRange, Args: []Expr{intConst(int64(n - 1)), length}}}})
		}
		return data, nil
	}
	local := l.newLocal("n", IntType)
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
			x = &Load{X: &Deref{Ptr: l.expr(recv)}}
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

// vectorCall lowers the call e of f, a function of the package simd or a
// method of the vector or mask recv.
func (l *lowerer) vectorCall(e *ast.CallExpr, f *types.VectorFunc, recv ast.Expr) []Expr {
	x, args := l.vectorOperands(e, f, recv)
	if !f.Pure() {
		l.vecStoreCall(f, x, args[0])
		return nil
	}
	result := vecOf(l.typ(l.typeOf(e)))
	switch f.Op() {
	case types.VecSplat:
		return []Expr{l.vecSplat(result, args[0])}
	case types.VecLoad, types.VecLoadPart:
		data, n := l.vecMemory(args[0], result.N, f.Op() == types.VecLoadPart)
		return []Expr{l.vecLoad(result, data, n)}
	}
	l.diags.Add(e.Pos(), "%s of a vector: not implemented yet (step 24.3)", f.Name())
	return l.zeroResults(e)
}
