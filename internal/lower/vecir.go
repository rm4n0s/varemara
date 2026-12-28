package lower

import (
	"strconv"

	"github.com/rm4n0s/varemara/internal/source"
)

// The vectors of the lowered form (SPEC §5.4). Nothing of a processor is
// here: each operation says what it does to every element, and a backend
// writes it with the instructions that it may use. With Options.NoSIMD none
// of these types and operations is in a program: a vector is then a Struct
// with an array of its elements, and an operation is a loop (vector.go).
//
// A backend may write the text of an operand more than once where the
// comment of the operation says that the operand is simple: a constant or a
// variable.

// Vec is a vector of N numbers: Elem is an *Int or a *Float, and the whole
// has 128 or 256 bits. A mask is a Vec of integers without a sign, each with
// all its bits set or with none. Element 0 is at the lowest address.
type Vec struct {
	Elem Type
	N    int
}

func (*Vec) typ() {}

// String returns the type as the dump writes it: float32x4.
func (t *Vec) String() string { return t.Elem.String() + "x" + strconv.Itoa(t.N) }

// maskOf returns the type of the mask of the vector type t.
func maskOf(t *Vec) *Vec {
	return &Vec{Elem: &Int{Bits: int(Layout64.SizeOf(t.Elem)) * 8}, N: t.N}
}

// A VecExpr is an operation on vectors. Operands returns the values that it
// works on.
type VecExpr interface {
	Expr
	Operands() []Expr
}

// VecElem is the element Index of the vector in X, as a place: it is read
// and assigned to, and has no address. The index lies in the vector.
type VecElem struct {
	X     Place
	Index Expr
}

// VecBinary is an operation on two vectors of one type, element by element:
// Add, Sub, Mul, Div of floats, And, Or, Xor and AndNot of integers, AddSat
// and SubSat of integers of 8 and 16 bits, and the comparisons, which give a
// mask.
type VecBinary struct {
	Op   Op
	X, Y Expr
}

// VecUnary is an operation on one vector, element by element: Neg, Compl of
// integers, or Sqrt of floats, correctly rounded.
type VecUnary struct {
	Op Op
	X  Expr
}

// VecShift shifts every element of X by Count, a uint64: Shl, or Shr, which
// fills the high bits of a signed element with its sign. Wide says that the
// count may be the width of an element or more, as in Binary. Count is
// simple.
type VecShift struct {
	Op    Op
	X     Expr
	Count Expr
	Wide  bool
}

// VecSplat is the vector whose elements are all X, which is simple.
type VecSplat struct {
	Typ *Vec
	X   Expr
}

// VecLit is the vector with the elements given, one for each.
type VecLit struct {
	Typ   *Vec
	Elems []Expr
}

// VecSelect has the elements of X where Mask is set, and those of Y
// elsewhere. Mask is the mask of their type.
type VecSelect struct {
	Mask, X, Y Expr
}

// VecBits is a number with one bit for each element of the mask X, element 0
// the lowest: an integer without a sign of as many bits as X has elements,
// and at least of 8.
type VecBits struct {
	X Expr
}

// VecCast is the bits of X as another vector type of the same size.
type VecCast struct {
	To *Vec
	X  Expr
}

// VecPermute has the elements of X in another order: the element i is the
// element Index[i] of X, which is simple.
type VecPermute struct {
	X     Expr
	Index []int
}

// VecLookup has, for each element of Index, the element of the table X that
// its lowest four bits name, or zero where its highest bit is set. Both are
// vectors of bytes without a sign. Of 256 bits each half of X is a table of
// its own, for the same half of Index.
type VecLookup struct {
	X, Index Expr
}

// VecHalf is the first or, with High, the second half of the elements of X, a
// vector of 256 bits.
type VecHalf struct {
	X    Expr
	High bool
}

// VecJoin is a vector of 256 bits: the elements of X, then those of Y.
type VecJoin struct {
	X, Y Expr
}

// VecConvert has each element of X converted to the type of those of To, which
// has as many and is of 128 or 256 bits too. It is Convert for each of them,
// with three rules:
//   - A float becomes an integer only as an int32, and only when every element
//     has a value that fits, after its fraction is cut. The lowering sees to
//     the others.
//   - Saturate is for an int16 to an int8 and an int32 to an int16: the nearest
//     value that fits, in place of the low bits.
//   - An integer becomes a float as a single one does: rounded once.
type VecConvert struct {
	To       *Vec
	X        Expr
	Saturate bool
}

// VecWiden has the first or, with High, the second half of the elements of X,
// each converted to the type of those of To, which is twice as large. Both
// vectors are of 128 bits.
type VecWiden struct {
	To   *Vec
	X    Expr
	High bool
}

// VecInstr is an instruction for cryptography (SPEC §5.4, P38) on vectors of
// 128 bits, by the name that it has in the package simd. The function that it
// stands in may use it. CLMul and SHA1Rounds4 have a Choice from 0 to 3.
type VecInstr struct {
	Name   string
	Typ    *Vec
	Args   []Expr
	Choice int
}

// VecLoad reads a vector from the memory at Ptr, a pointer to an element:
// its address is a multiple of the size of an element and no more. With Len,
// a number of elements from 0 to N, it reads as many and the others are
// zero: no other memory is read. Len is simple, and nil for all.
type VecLoad struct {
	Typ *Vec
	Ptr Expr
	Len Expr
}

// VecStore is the statement that writes the vector X to the memory at Ptr,
// or with Len its first elements, as VecLoad reads them.
type VecStore struct {
	At  source.Pos
	Ptr Expr
	X   Expr
	Len Expr
}

// Pos returns the position in the source that the statement comes from.
func (s *VecStore) Pos() source.Pos { return s.At }

func (*VecStore) stmt() {}

func (*VecElem) place() {}

// Type returns the type of the value in the place.
func (p *VecElem) Type() Type { return p.X.Type().(*Vec).Elem }

// Type returns the type of the value.
func (e *VecBinary) Type() Type {
	if e.Op.IsComparison() {
		return maskOf(e.X.Type().(*Vec))
	}
	return e.X.Type()
}

// Type returns the type of the value.
func (e *VecUnary) Type() Type { return e.X.Type() }

// Type returns the type of the value.
func (e *VecShift) Type() Type { return e.X.Type() }

// Type returns the type of the value.
func (e *VecSplat) Type() Type { return e.Typ }

// Type returns the type of the value.
func (e *VecLit) Type() Type { return e.Typ }

// Type returns the type of the value.
func (e *VecLoad) Type() Type { return e.Typ }

// Type returns the type of the value.
func (e *VecSelect) Type() Type { return e.X.Type() }

// Type returns the type of the value.
func (e *VecBits) Type() Type { return &Int{Bits: max(e.X.Type().(*Vec).N, 8)} }

// Type returns the type of the value.
func (e *VecCast) Type() Type { return e.To }

// Type returns the type of the value.
func (e *VecPermute) Type() Type { return e.X.Type() }

// Type returns the type of the value.
func (e *VecLookup) Type() Type { return e.X.Type() }

// Type returns the type of the value.
func (e *VecConvert) Type() Type { return e.To }

// Type returns the type of the value.
func (e *VecWiden) Type() Type { return e.To }

// Type returns the type of the value.
func (e *VecHalf) Type() Type {
	t := e.X.Type().(*Vec)
	return &Vec{Elem: t.Elem, N: t.N / 2}
}

// Type returns the type of the value.
func (e *VecJoin) Type() Type {
	t := e.X.Type().(*Vec)
	return &Vec{Elem: t.Elem, N: t.N * 2}
}

// Operands returns the values that the operation works on.
func (e *VecBinary) Operands() []Expr { return []Expr{e.X, e.Y} }

// Operands returns the values that the operation works on.
func (e *VecUnary) Operands() []Expr { return []Expr{e.X} }

// Operands returns the values that the operation works on.
func (e *VecShift) Operands() []Expr { return []Expr{e.X, e.Count} }

// Operands returns the values that the operation works on.
func (e *VecSplat) Operands() []Expr { return []Expr{e.X} }

// Operands returns the values that the operation works on.
func (e *VecLit) Operands() []Expr { return e.Elems }

// Operands returns the values that the operation works on.
func (e *VecLoad) Operands() []Expr {
	if e.Len == nil {
		return []Expr{e.Ptr}
	}
	return []Expr{e.Ptr, e.Len}
}

// Operands returns the values that the operation works on.
func (e *VecSelect) Operands() []Expr { return []Expr{e.Mask, e.X, e.Y} }

// Operands returns the values that the operation works on.
func (e *VecBits) Operands() []Expr { return []Expr{e.X} }

// Operands returns the values that the operation works on.
func (e *VecCast) Operands() []Expr { return []Expr{e.X} }

// Operands returns the values that the operation works on.
func (e *VecPermute) Operands() []Expr { return []Expr{e.X} }

// Operands returns the values that the operation works on.
func (e *VecLookup) Operands() []Expr { return []Expr{e.X, e.Index} }

// Type returns the type of the value.
func (e *VecInstr) Type() Type { return e.Typ }

// Operands returns the values that the operation works on.
func (e *VecInstr) Operands() []Expr { return e.Args }

// Operands returns the values that the operation works on.
func (e *VecHalf) Operands() []Expr { return []Expr{e.X} }

// Operands returns the values that the operation works on.
func (e *VecJoin) Operands() []Expr { return []Expr{e.X, e.Y} }

// Operands returns the values that the operation works on.
func (e *VecConvert) Operands() []Expr { return []Expr{e.X} }

// Operands returns the values that the operation works on.
func (e *VecWiden) Operands() []Expr { return []Expr{e.X} }

func (*VecBinary) expr()  {}
func (*VecUnary) expr()   {}
func (*VecShift) expr()   {}
func (*VecSplat) expr()   {}
func (*VecLit) expr()     {}
func (*VecLoad) expr()    {}
func (*VecSelect) expr()  {}
func (*VecBits) expr()    {}
func (*VecCast) expr()    {}
func (*VecPermute) expr() {}
func (*VecInstr) expr()   {}
func (*VecLookup) expr()  {}
func (*VecHalf) expr()    {}
func (*VecJoin) expr()    {}
func (*VecConvert) expr() {}
func (*VecWiden) expr()   {}

// vecString writes an operation on vectors for the dump.
func vecString(e VecExpr) string {
	switch e := e.(type) {
	case *VecBinary:
		return "(" + exprString(e.X) + " ." + e.Op.String() + " " + exprString(e.Y) + ")"
	case *VecUnary:
		return "." + e.Op.String() + atom(exprString(e.X))
	case *VecShift:
		op := e.Op.String()
		if e.Wide {
			op += "?"
		}
		return "(" + exprString(e.X) + " ." + op + " " + exprString(e.Count) + ")"
	case *VecSplat:
		return "splat(" + e.Typ.String() + ", " + exprString(e.X) + ")"
	case *VecLit:
		return e.Typ.String() + "{" + exprStrings(e.Elems) + "}"
	case *VecSelect:
		return "select(" + exprStrings(e.Operands()) + ")"
	case *VecBits:
		return "bits(" + exprString(e.X) + ")"
	case *VecCast:
		return "cast(" + e.To.String() + ", " + exprString(e.X) + ")"
	case *VecPermute:
		s := "permute(" + exprString(e.X)
		for _, i := range e.Index {
			s += ", " + strconv.Itoa(i)
		}
		return s + ")"
	case *VecInstr:
		return e.Name + "(" + exprStrings(e.Args) + ", " + strconv.Itoa(e.Choice) + ")"
	case *VecLookup:
		return "lookup(" + exprStrings(e.Operands()) + ")"
	case *VecHalf:
		return half("half", e.High) + exprString(e.X) + ")"
	case *VecJoin:
		return "join(" + exprStrings(e.Operands()) + ")"
	case *VecConvert:
		name := "vconvert("
		if e.Saturate {
			name = "vsaturate("
		}
		return name + e.To.String() + ", " + exprString(e.X) + ")"
	case *VecWiden:
		return half("widen", e.High) + e.To.String() + ", " + exprString(e.X) + ")"
	case *VecLoad:
		return "load(" + e.Typ.String() + ", " + exprStrings(e.Operands()) + ")"
	}
	return "?vector"
}

// exprStrings writes expressions with commas between them.
func exprStrings(list []Expr) string {
	s := ""
	for i, e := range list {
		if i > 0 {
			s += ", "
		}
		s += exprString(e)
	}
	return s
}

// half writes the start of an operation on one half of a vector.
func half(name string, high bool) string {
	if high {
		return name + "hi("
	}
	return name + "lo("
}
