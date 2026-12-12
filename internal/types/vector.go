package types

import (
	"strconv"
	"strings"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/cpu"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/token"
)

// The vectors of the package simd (SPEC §5.4): twenty vector types, the
// eight types of their masks, and what can be done with them. The language
// has no way to declare such a type, so the compiler puts the names into the
// scope of the package when it checks it, as it does for unsafe: the types,
// and the functions "simd.LoadU8x16" and the others. The methods of a vector
// are in no scope: they are found through the type of the value, as what an
// error is asked (errmethods.go).

// SimdPath is the import path of the package with the vector types.
const SimdPath = "simd"

// A Vector is a fixed number of numbers that the processor works on
// together: 128 or 256 bits. There is one Vector for each type, so two are
// the same type when they are the same pointer.
type Vector struct {
	elem *Basic
	n    int
	name string // "F32x4"
	mask *Mask  // what a comparison of two gives
}

// Elem returns the type of the elements of v.
func (v *Vector) Elem() *Basic { return v.elem }

// Len returns the number of elements of v.
func (v *Vector) Len() int { return v.n }

// Name returns the name of v in the package simd.
func (v *Vector) Name() string { return v.name }

// Mask returns the type of the mask that a comparison of two vectors of the
// type v gives.
func (v *Vector) Mask() *Mask { return v.mask }

// Underlying returns v.
func (v *Vector) Underlying() Type { return v }

// String returns the name of v with its package.
func (v *Vector) String() string { return "simd." + v.name }

// bits returns the size of an element in bits.
func (v *Vector) bits() int { return v.mask.bits }

// size returns the size of the vector in bytes.
func (v *Vector) size() int { return v.mask.bits / 8 * v.n }

// A Mask says yes or no for each element of a vector. It has the layout of
// a vector of as many unsigned integers, each with all its bits set or none.
// There is one Mask for each type, as for a Vector.
type Mask struct {
	bits, n int
	name    string // "Mask32x4"
}

// Bits returns the number of bits of an element of m.
func (m *Mask) Bits() int { return m.bits }

// Len returns the number of elements of m.
func (m *Mask) Len() int { return m.n }

// Elem returns the type of the elements of m as they lie in memory: an
// integer without a sign.
func (m *Mask) Elem() *Basic {
	for _, e := range vectorElems {
		if e.bits == m.bits && e.name[0] == 'U' {
			return Typ[e.kind]
		}
	}
	return Typ[Invalid]
}

// Name returns the name of m in the package simd.
func (m *Mask) Name() string { return m.name }

// Underlying returns m.
func (m *Mask) Underlying() Type { return m }

// String returns the name of m with its package.
func (m *Mask) String() string { return "simd." + m.name }

// vectorElems has the types that an element can have, in the order of SPEC
// §5.4, with the letters that the name of the vector starts with.
var vectorElems = [...]struct {
	name string
	kind BasicKind
	bits int
}{
	{"I8", Int8, 8}, {"I16", Int16, 16}, {"I32", Int32, 32}, {"I64", Int64, 64},
	{"U8", Uint8, 8}, {"U16", Uint16, 16}, {"U32", Uint32, 32}, {"U64", Uint64, 64},
	{"F32", Float32, 32}, {"F64", Float64, 64},
}

// vectorTypes has every vector type and maskTypes every mask: the ones of
// 128 bits, then the ones of 256.
var vectorTypes, maskTypes = newVectors()

func newVectors() ([]*Vector, []*Mask) {
	var vectors []*Vector
	var masks []*Mask
	for _, size := range []int{128, 256} {
		of := map[int]*Mask{}
		for bits := 8; bits <= 64; bits *= 2 {
			m := &Mask{bits: bits, n: size / bits}
			m.name = "Mask" + strconv.Itoa(bits) + "x" + strconv.Itoa(m.n)
			of[bits] = m
			masks = append(masks, m)
		}
		for _, e := range vectorElems {
			n := size / e.bits
			vectors = append(vectors, &Vector{elem: Typ[e.kind], n: n, name: e.name + "x" + strconv.Itoa(n), mask: of[e.bits]})
		}
	}
	return vectors, masks
}

// Vectors returns the vector types, those of 128 bits first.
func Vectors() []*Vector { return append([]*Vector(nil), vectorTypes...) }

// Masks returns the types of the masks, those for 128 bits first.
func Masks() []*Mask { return append([]*Mask(nil), maskTypes...) }

// vectorNamed returns the vector type with the name given, or nil.
func vectorNamed(name string) *Vector {
	for _, v := range vectorTypes {
		if v.name == name {
			return v
		}
	}
	return nil
}

// vectorOf returns the vector type with n elements of the kind given, or
// nil.
func vectorOf(kind BasicKind, n int) *Vector {
	for _, v := range vectorTypes {
		if v.elem.kind == kind && v.n == n {
			return v
		}
	}
	return nil
}

// asVector returns the vector type that t is or is made of, or nil.
func asVector(t Type) *Vector {
	if t == nil {
		return nil
	}
	v, _ := t.Underlying().(*Vector)
	return v
}

// asMask returns the mask type that t is or is made of, or nil.
func asMask(t Type) *Mask {
	if t == nil {
		return nil
	}
	m, _ := t.Underlying().(*Mask)
	return m
}

// resized returns the kind of the elements of twice the size of kind, or
// with half set of half the size, or Invalid.
func resized(kind BasicKind, half bool) BasicKind {
	for _, chain := range [...][]BasicKind{{Int8, Int16, Int32, Int64}, {Uint8, Uint16, Uint32, Uint64}, {Float32, Float64}} {
		for i, k := range chain {
			switch {
			case k != kind:
			case half && i > 0:
				return chain[i-1]
			case !half && i+1 < len(chain):
				return chain[i+1]
			}
		}
	}
	return Invalid
}

// A VectorOp is what a function or a method of the package simd does.
type VectorOp int

// The functions, then the methods of the vectors, then those of the masks.
const (
	VecSplat    VectorOp = iota + 1 // simd.Splat<T>(x)
	VecLoad                         // simd.Load<T>(s)
	VecLoadPart                     // simd.LoadPart<T>(s)
	VecJoin                         // simd.Join(lo, hi)
	VecCrypto                       // simd.AESEnc(state, key) and the others of cryptoFuncs, by their names

	VecStore
	VecStorePart
	VecEq
	VecNe
	VecLt
	VecLe
	VecGt
	VecGe
	VecMin
	VecMax
	VecAbs
	VecSqrt
	VecAddSat
	VecSubSat
	VecSum
	VecMinOf
	VecMaxOf
	VecLookup
	VecPermute
	VecLo
	VecHi
	VecAs // As<T>()
	VecTo // To<T>()
	VecWidenLo
	VecWidenHi
	VecNarrow
	VecNarrowSat

	MaskBits
	MaskAny
	MaskAll
	MaskCount
	MaskAnd
	MaskOr
	MaskNot
	MaskSelect
)

// A VectorFunc is a function of the package simd or a method of a vector or
// of a mask, with its types worked out for one vector type.
type VectorFunc struct {
	op     VectorOp
	name   string
	recv   Type   // a *Vector or a *Mask, or nil for a function
	params []Type // without the receiver; for Join and Select, whose types come from the arguments, nil
	least  int    // how many arguments a call must give
	result Type   // nil for a method without a result

	needs cpu.Features // for VecCrypto: the function that calls it has //vare:cpu with one of them
}

// Op returns what the function does.
func (f *VectorFunc) Op() VectorOp { return f.op }

// Name returns the name of the function or of the method.
func (f *VectorFunc) Name() string { return f.name }

// Needs returns, for an instruction for cryptography, the features of which
// the function that calls it has one, and 0 for everything else.
func (f *VectorFunc) Needs() cpu.Features { return f.needs }

// Params returns the types of the parameters, without the receiver; nothing
// for simd.Join and for Select, whose arguments say their types themselves.
func (f *VectorFunc) Params() []Type { return f.params }

// Pure reports whether the function changes no memory.
func (f *VectorFunc) Pure() bool { return f.op != VecStore && f.op != VecStorePart }

// methodOps has the methods whose names are the same for every type.
var methodOps = map[string]VectorOp{
	"Store": VecStore, "StorePart": VecStorePart,
	"Eq": VecEq, "Ne": VecNe, "Lt": VecLt, "Le": VecLe, "Gt": VecGt, "Ge": VecGe,
	"Min": VecMin, "Max": VecMax, "Abs": VecAbs, "Sqrt": VecSqrt, "AddSat": VecAddSat, "SubSat": VecSubSat,
	"Sum": VecSum, "MinOf": VecMinOf, "MaxOf": VecMaxOf,
	"Lookup": VecLookup, "Permute": VecPermute, "Lo": VecLo, "Hi": VecHi,
	"WidenLo": VecWidenLo, "WidenHi": VecWidenHi, "Narrow": VecNarrow, "NarrowSat": VecNarrowSat,
	"Bits": MaskBits, "Any": MaskAny, "All": MaskAll, "Count": MaskCount,
	"And": MaskAnd, "Or": MaskOr, "Not": MaskNot, "Select": MaskSelect,
}

// vectorMethod returns the method of the vector or mask type t with the name
// given. When t has none, the text says which types have it, or is empty for
// a name that no type has a method of.
func vectorMethod(t Type, name string) (*VectorFunc, string) {
	op, ok := methodOps[name]
	if m, isMask := t.(*Mask); isMask {
		switch {
		case ok && op >= MaskBits:
			return maskMethod(m, op, name), ""
		case ok || convertsTo(name) != nil:
			return nil, name + " is for vectors"
		}
		return nil, ""
	}
	v := t.(*Vector)
	if !ok {
		return conversionMethod(v, name)
	}
	if op >= MaskBits {
		return nil, name + " is for masks"
	}

	f := &VectorFunc{op: op, name: name, recv: v, result: v}
	isInt := v.elem.info&IsInteger != 0
	switch op {
	case VecStore, VecStorePart:
		f.params, f.result = []Type{&Slice{elem: v.elem}}, nil
	case VecEq, VecNe, VecLt, VecLe, VecGt, VecGe:
		f.params, f.result = []Type{v}, v.mask
	case VecMin, VecMax:
		f.params = []Type{v}
	case VecAbs:
		if v.elem.info&IsUnsigned != 0 {
			return nil, "Abs is for vectors of signed integers and of floats"
		}
	case VecSqrt:
		if isInt {
			return nil, "Sqrt is for vectors of floats"
		}
	case VecAddSat, VecSubSat:
		if !isInt || v.bits() > 16 {
			return nil, name + " is for vectors of integers of 8 and 16 bits"
		}
		f.params = []Type{v}
	case VecSum, VecMinOf, VecMaxOf:
		f.result = v.elem
	case VecLookup:
		if v.elem.kind != Uint8 {
			return nil, "Lookup is for U8x16 and U8x32"
		}
		f.params = []Type{v}
	case VecPermute:
		for range v.n {
			f.params = append(f.params, Typ[Int])
		}
	case VecLo, VecHi:
		if v.size() != 32 {
			return nil, name + " is for vectors of 256 bits"
		}
		f.result = vectorOf(v.elem.kind, v.n/2)
	case VecWidenLo, VecWidenHi:
		kind := resized(v.elem.kind, false)
		if kind == Invalid {
			return nil, name + " is for elements of 8, 16 and 32 bits"
		}
		f.result = vectorOf(kind, v.n/2)
	case VecNarrow, VecNarrowSat:
		kind := resized(v.elem.kind, true)
		switch {
		case op == VecNarrowSat && (!isInt || kind == Invalid):
			return nil, "NarrowSat is for vectors of integers of 16, 32 and 64 bits"
		case kind == Invalid:
			return nil, "Narrow is for vectors of integers of 16, 32 and 64 bits and of float64"
		}
		f.result = vectorOf(kind, v.n*2)
		f.params = []Type{v}
		return f, "" // the argument may be left out
	}
	f.least = len(f.params)
	return f, ""
}

// convertsTo returns the vector type T of the name of a method "As<T>" or
// "To<T>", or nil for another name.
func convertsTo(name string) *Vector {
	if len(name) < 3 || name[:2] != "As" && name[:2] != "To" {
		return nil
	}
	return vectorNamed(name[2:])
}

// conversionMethod returns the method "As<T>" or "To<T>" of v, as
// vectorMethod does.
func conversionMethod(v *Vector, name string) (*VectorFunc, string) {
	to := convertsTo(name)
	if to == nil {
		return nil, ""
	}
	f := &VectorFunc{op: VecAs, name: name, recv: v, result: to}
	if name[:2] == "To" {
		f.op = VecTo
	}
	switch {
	case to == v:
		return nil, "it is one"
	case f.op == VecAs && to.size() != v.size():
		return nil, name + " is for vectors of " + strconv.Itoa(to.size()*8) + " bits"
	case f.op == VecTo && to.n != v.n:
		return nil, name + " is for vectors of " + strconv.Itoa(to.n) + " elements"
	}
	return f, ""
}

// maskMethod returns the method of the mask type m that op says.
func maskMethod(m *Mask, op VectorOp, name string) *VectorFunc {
	f := &VectorFunc{op: op, name: name, recv: m, result: m}
	switch op {
	case MaskBits:
		// The unsigned type with a bit for each element.
		kind := Uint8
		for _, e := range vectorElems {
			if e.bits == m.n && e.name[0] == 'U' {
				kind = e.kind
			}
		}
		f.result = Typ[kind]
	case MaskAny, MaskAll:
		f.result = Typ[Bool]
	case MaskCount:
		f.result = Typ[Int]
	case MaskAnd, MaskOr:
		f.params = []Type{m}
		f.least = 1
	case MaskSelect:
		f.least, f.result = 2, nil // the type of the two vectors
	}
	return f
}

// cryptoFuncs has the instructions for cryptography (SPEC §5.4, P38): one
// for each name, with args vectors of the type elem and, with choice, a
// constant from 0 to 3 after them.
var cryptoFuncs = [...]struct {
	name   string
	elem   BasicKind
	n      int
	args   int
	choice bool
	needs  cpu.Features
}{
	{"AESEnc", Uint8, 16, 2, false, cpu.AES},
	{"AESEncLast", Uint8, 16, 2, false, cpu.AES},
	{"AESDec", Uint8, 16, 2, false, cpu.AES},
	{"AESDecLast", Uint8, 16, 2, false, cpu.AES},
	{"CLMul", Uint64, 2, 2, true, cpu.PCLMUL | cpu.PMULL},
	{"SHA1Rounds4", Uint32, 4, 2, true, cpu.SHA},
	{"SHA1NextE", Uint32, 4, 2, false, cpu.SHA},
	{"SHA1Msg1", Uint32, 4, 2, false, cpu.SHA},
	{"SHA1Msg2", Uint32, 4, 2, false, cpu.SHA},
	{"SHA256Rounds2", Uint32, 4, 3, false, cpu.SHA},
	{"SHA256Msg1", Uint32, 4, 2, false, cpu.SHA},
	{"SHA256Msg2", Uint32, 4, 2, false, cpu.SHA},
}

// declareVectors puts the names that the compiler knows into the scope of
// the package simd.
func declareVectors(pkg *Package) {
	def := func(f *VectorFunc) {
		f.least = len(f.params)
		if f.op == VecJoin {
			f.least = 2
		}
		pkg.scope.Insert(&Builtin{object{pkg: pkg, name: f.name, typ: Typ[Invalid], col: black}, builtinVector, f})
	}
	for _, v := range vectorTypes {
		pkg.scope.Insert(NewTypeName(source.NoPos, pkg, v.name, v))
		def(&VectorFunc{op: VecSplat, name: "Splat" + v.name, params: []Type{v.elem}, result: v})
		def(&VectorFunc{op: VecLoad, name: "Load" + v.name, params: []Type{&Slice{elem: v.elem}}, result: v})
		def(&VectorFunc{op: VecLoadPart, name: "LoadPart" + v.name, params: []Type{&Slice{elem: v.elem}}, result: v})
	}
	for _, m := range maskTypes {
		pkg.scope.Insert(NewTypeName(source.NoPos, pkg, m.name, m))
	}
	def(&VectorFunc{op: VecJoin, name: "Join"})
	for _, c := range cryptoFuncs {
		f := &VectorFunc{op: VecCrypto, name: c.name, needs: c.needs}
		v := vectorOf(c.elem, c.n)
		f.result = v
		for range c.args {
			f.params = append(f.params, v)
		}
		if c.choice {
			f.params = append(f.params, Typ[Int])
		}
		def(f)
	}
}

// needsFeature reports the call e of an instruction for cryptography in a
// function that may not use it.
func (check *Checker) needsFeature(e *ast.CallExpr, f *VectorFunc) {
	if check.sig != nil && check.decl != nil && CPUFeatures(check.decl.fdecl)&f.needs != 0 {
		return
	}
	check.errorf(e.Pos(), "simd.%s needs //vare:cpu %s on the function that calls it", f.name, strings.Join(f.needs.Names(), " or "))
}

// choice checks an argument that says which form of an instruction is meant:
// a constant from 0 to 3, which is a part of the instruction.
func (check *Checker) choice(a *operand, f *VectorFunc) bool {
	if a.mode != constant_ {
		check.errorf(a.Pos(), invalidArg+"%s of simd.%s must be constant, from 0 to 3", a.expr, f.name)
		return false
	}
	if i := constInt64(a); i < 0 || i > 3 {
		check.errorf(a.Pos(), invalidArg+"%s of simd.%s is not from 0 to 3", a.val, f.name)
		return false
	}
	return true
}

// vectorSelector checks "x.sel" for a vector or a mask x, or a pointer to
// one, whose type is t: a method, which can only be called.
func (check *Checker) vectorSelector(x *operand, e *ast.SelectorExpr, t Type) {
	sel := e.Sel.Name
	f, why := vectorMethod(t, sel)
	if f == nil {
		if why != "" {
			check.errorf(e.Sel.Pos(), "%s has no method %s (%s)", t, sel, why)
		} else {
			check.errorf(e.Sel.Pos(), "%s.%s undefined (type %s has no field or method %s)", e.X, sel, x.typ, sel)
		}
		x.mode = invalid
		return
	}
	// The lowering finds the method through the name.
	check.recordUse(e.Sel, &Builtin{object{name: sel, typ: Typ[Invalid], col: black}, builtinVector, f})
	x.mode = builtin
	x.id = builtinVector
	x.vec = f
}

// pointedVector returns the vector or mask type that a value of the type t
// has the methods of: t itself, or what the pointer t points to. A type
// that a program declares has its own methods alone, as in Go.
func pointedVector(t Type) Type {
	if p, ok := t.(*Pointer); ok {
		t = p.base
	}
	switch t.(type) {
	case *Vector, *Mask:
		return t
	}
	return nil
}

// vectorCall checks the call e of the function or the method f of the
// package simd. x is the result. It says what the call is as a statement.
func (check *Checker) vectorCall(x *operand, e *ast.CallExpr, f *VectorFunc) exprKind {
	x.mode = invalid
	x.expr = e
	check.hasCall = true
	kind := expression
	name := "simd." + f.name
	if f.recv != nil {
		name = f.name
	}
	if f.recv != nil && f.result == nil && f.op != MaskSelect {
		kind = statement
	}

	most := max(f.least, len(f.params))
	if e.Ellipsis.IsValid() {
		check.use(e.Args...)
		check.errorf(e.Ellipsis, invalidOp+"invalid use of ... with %s", name)
		return kind
	}
	if n := len(e.Args); n < f.least || n > most {
		check.use(e.Args...)
		qualifier, pos := "not enough", e.Rparen
		if n > most {
			qualifier, pos = "too many", e.Args[most].Pos()
		}
		check.errorf(pos, "%s arguments for %s (expected %d, found %d)", qualifier, name, most, n)
		return kind
	}

	if f.op == VecCrypto {
		check.needsFeature(e, f)
	}
	switch f.op {
	case VecJoin, MaskSelect:
		check.vectorPair(x, e, f, name)
		return kind
	case VecPermute:
		ok := true
		n := int64(len(f.params))
		for _, arg := range e.Args {
			ok = check.permuteIndex(arg, n) && ok
		}
		if !ok {
			return kind
		}
	default:
		ok := true
		for i, arg := range e.Args {
			var a operand
			check.expr(&a, arg)
			check.assignment(&a, f.params[i], "argument to "+name)
			ok = ok && a.mode != invalid
			if ok && f.op == VecCrypto && f.params[i] == Type(Typ[Int]) {
				ok = check.choice(&a, f)
			}
		}
		if !ok {
			return kind
		}
	}
	if f.result == nil {
		x.mode = novalue
		x.typ = Typ[Invalid]
		return kind
	}
	x.mode = value
	x.typ = f.result
	return kind
}

// permuteIndex checks an argument of Permute: a constant that is the index
// of one of the n elements.
func (check *Checker) permuteIndex(arg ast.Expr, n int64) bool {
	var a operand
	check.expr(&a, arg)
	if !check.isValidIndex(&a, "index") {
		return false
	}
	if a.mode != constant_ {
		check.errorf(a.Pos(), invalidArg+"index %s of Permute must be constant (Lookup takes the indexes from a vector)", a.expr)
		return false
	}
	if i := constInt64(&a); i < 0 || i >= n {
		check.errorf(a.Pos(), invalidArg+"index %s out of bounds [0:%d]", a.val, n)
		return false
	}
	check.assignment(&a, Typ[Int], "argument to Permute")
	return a.mode != invalid
}

// vectorPair checks a call of simd.Join or of the method Select, which takes
// two vectors of one type.
func (check *Checker) vectorPair(x *operand, e *ast.CallExpr, f *VectorFunc, name string) {
	var a, b operand
	check.expr(&a, e.Args[0])
	check.expr(&b, e.Args[1])
	if a.mode == invalid || b.mode == invalid {
		return
	}
	for _, arg := range []*operand{&a, &b} {
		if asVector(arg.typ) == nil {
			check.errorf(arg.Pos(), invalidArg+"%s for %s: it takes two vectors of one type", arg, name)
			return
		}
	}
	if !Identical(a.typ, b.typ) {
		check.errorf(b.Pos(), invalidArg+"%s takes two vectors of one type; found %s and %s", name, a.typ, b.typ)
		return
	}
	v := asVector(a.typ)
	if f.op == VecJoin {
		whole := vectorOf(v.elem.kind, v.n*2)
		if whole == nil || v.size() != 16 {
			check.errorf(a.Pos(), invalidArg+"%s for simd.Join: it joins two vectors of 128 bits", &a)
			return
		}
		x.mode = value
		x.typ = whole
		return
	}
	if m := f.recv.(*Mask); v.mask != m {
		check.errorf(a.Pos(), invalidArg+"%s for Select of a %s: the vectors have %d elements of %d bits", &a, m, m.n, m.bits)
		return
	}
	x.mode = value
	x.typ = a.typ
}

// vectorLit checks the elements of a literal of the vector type v, written
// as base: all of them, or none.
func (check *Checker) vectorLit(e *ast.CompositeLit, base Type, v *Vector) {
	for _, elt := range e.Elts {
		if kv, _ := elt.(*ast.KeyValueExpr); kv != nil {
			check.errorf(kv.Pos(), "a literal of %s has no indexes: it has all the elements, or none", base)
			check.useElts(e.Elts)
			return
		}
	}
	for _, elt := range e.Elts {
		var x operand
		check.expr(&x, elt)
		check.assignment(&x, v.elem, "vector literal")
	}
	if n := len(e.Elts); n != 0 && n != v.n {
		check.errorf(e.Rbrace, "a literal of %s has %d elements or none; found %d", base, v.n, n)
	}
}

// vectorUnary checks "op x" for a vector or a mask x.
func (check *Checker) vectorUnary(x *operand, op token.Kind) {
	v := asVector(x.typ)
	switch {
	case v == nil:
		check.errorf(x.Pos(), invalidOp+"operator %s not defined on %s (a mask has the methods And, Or and Not)", op.String(), x)
	case op == token.Sub:
		x.mode = value
		return
	case op == token.Xor:
		if v.elem.info&IsInteger != 0 {
			x.mode = value
			return
		}
		check.errorf(x.Pos(), invalidOp+"operator ^ not defined on %s (it is for vectors of integers)", x)
	default:
		check.errorf(x.Pos(), invalidOp+"operator %s not defined on %s", op.String(), x)
	}
	x.mode = invalid
}

// vectorMethodOf has, for the comparison operators, the method of a vector
// that compares.
var vectorMethodOf = map[token.Kind]string{
	token.Eql: "Eq", token.Neq: "Ne", token.Lss: "Lt", token.Leq: "Le", token.Gtr: "Gt", token.Geq: "Ge",
}

// vectorBinary checks "x op y" where x or y is a vector or a mask, and op is
// no shift. text is the operation as the source has it, and pos where it
// stands. The result is in x.
func (check *Checker) vectorBinary(x, y *operand, op token.Kind, pos source.Pos, text string) {
	fail := func(format string, args ...any) {
		check.errorf(pos, invalidOp+"%s (%s)", text, check.sprintf(format, args...))
		x.mode = invalid
	}
	v, w := asVector(x.typ), asVector(y.typ)
	switch {
	case !isValid(x.typ) || !isValid(y.typ):
		x.mode = invalid
		return
	case asMask(x.typ) != nil || asMask(y.typ) != nil:
		if !Identical(x.typ, y.typ) {
			fail("mismatched types %s and %s", check.nilOrType(x), check.nilOrType(y))
			return
		}
		fail("a mask has no operators: it has the methods And, Or, Not and Select")
		return
	case v == nil || w == nil:
		other, vec := x, w
		if w == nil {
			other, vec = y, v
		}
		if isNumeric(other.typ) {
			fail("no operator takes a vector and a number: use simd.Splat%s(%s)", vec.name, ExprString(other.expr))
			return
		}
		fail("mismatched types %s and %s", check.nilOrType(x), check.nilOrType(y))
		return
	case !Identical(x.typ, y.typ):
		fail("mismatched types %s and %s", x.typ, y.typ)
		return
	}

	isInt := v.elem.info&IsInteger != 0
	switch op {
	case token.Add, token.Sub, token.Mul:
	case token.Quo:
		if isInt {
			fail("integer vectors have no division")
			return
		}
	case token.Rem:
		if isInt {
			fail("integer vectors have no division")
		} else {
			fail("operator %% not defined on %s", x.typ)
		}
		return
	case token.And, token.Or, token.Xor, token.AndNot:
		if !isInt {
			fail("operator %s is for vectors of integers; %s is of floats", op.String(), x.typ)
			return
		}
	default:
		if method := vectorMethodOf[op]; method != "" {
			left := ExprString(x.expr)
			switch unparenExpr(x.expr).(type) {
			case *ast.BinaryExpr, *ast.UnaryExpr, *ast.StarExpr:
				left = "(" + left + ")"
			}
			fail("vectors are compared element by element: %s.%s(%s) gives a mask", left, method, ExprString(y.expr))
			return
		}
		fail("operator %s not defined on %s", op.String(), x.typ)
		return
	}
	x.mode = value
}

// isVectorElem reports whether e is "v[i]" for a variable v that is a
// vector: an element, which can be assigned to and has no address.
func (check *Checker) isVectorElem(e ast.Expr) bool {
	ix, _ := unparenExpr(e).(*ast.IndexExpr)
	if ix == nil {
		return false
	}
	tv, ok := check.info.Types[ix.X]
	return ok && tv.mode == variable && asVector(tv.Type) != nil
}

// isElemOfVector reports whether e is "v[i]" for a vector v, a variable or
// not.
func (check *Checker) isElemOfVector(e ast.Expr) bool {
	ix, _ := unparenExpr(e).(*ast.IndexExpr)
	return ix != nil && asVector(check.info.Types[ix.X].Type) != nil
}

// vectorConversion says why a vector or a mask of the type V does not
// convert to T, or returns "" when neither is one.
func vectorConversion(V, T Type) string {
	v, t := asVector(V), asVector(T)
	switch {
	case v == nil && t == nil:
		return ""
	case v == nil && isNumeric(V):
		return "use simd.Splat" + t.name
	case v == nil || t == nil:
		return ""
	}
	var how []string
	if t.size() == v.size() {
		how = append(how, "As"+t.name+"() has the same bits")
	}
	if t.n == v.n {
		how = append(how, "To"+t.name+"() converts each element")
	}
	return strings.Join(how, ", ")
}
