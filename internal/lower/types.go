package lower

import (
	"slices"
	"strconv"
	"strings"
)

// A Type is the type of a value of the lowered form. There are only the
// types a machine knows: numbers, pointers, and structs and arrays of
// them. Two Struct types are the same type when they are the same
// *Struct, or slices or dynamic arrays with an Elem that is the same; every
// other type is the same as one with equal parts.
type Type interface {
	String() string
	typ()
}

// Int is an integer of 8, 16, 32 or 64 bits.
type Int struct {
	Bits   int
	Signed bool
}

// Float is a floating-point number of 32 or 64 bits.
type Float struct {
	Bits int
}

// Bool is a truth value in one byte: 0 or 1.
type Bool struct{}

// Ptr is a pointer. Elem is nil for a pointer to memory of no known type.
type Ptr struct {
	Elem Type
}

// Struct is a struct type. Name is its symbol; a built-in struct has the
// name that SPEC §21 gives it.
type Struct struct {
	Name    string
	Fields  []Field
	Packed  bool // no padding: every field follows the one before (//vare:packed)
	Union   bool // overlapping fields at offset zero (//vare:union)
	Builtin bool // one of the structs of the runtime (SPEC §21)
	Vec     *Vec // in a program without vectors (Options.NoSIMD): the vector whose elements the struct holds; its size is its alignment too
	Elem    Type // of a slice or a dynamic array of a program with Options.TypedSlices: the type of its elements
	Dynamic bool // with Elem: a dynamic array
}

// Field is a field of a Struct.
type Field struct {
	Name string
	Type Type
}

// Array is an array with a fixed number of elements.
type Array struct {
	Len  int64
	Elem Type
}

// FuncPtr is a pointer to the code of a function with these parameters
// and this result (nil for none).
type FuncPtr struct {
	Params []Type
	Result Type
}

func (*Int) typ()     {}
func (*Float) typ()   {}
func (*Bool) typ()    {}
func (*Ptr) typ()     {}
func (*Struct) typ()  {}
func (*Array) typ()   {}
func (*FuncPtr) typ() {}

// String returns the type as the dump writes it: int64, uint8.
func (t *Int) String() string {
	if t.Signed {
		return "int" + strconv.Itoa(t.Bits)
	}
	return "uint" + strconv.Itoa(t.Bits)
}

// String returns the type as the dump writes it: float64.
func (t *Float) String() string { return "float" + strconv.Itoa(t.Bits) }

// String returns the type as the dump writes it.
func (t *Bool) String() string { return "bool" }

// String returns the type as the dump writes it: *T, or ptr for a pointer
// to memory of no known type.
func (t *Ptr) String() string {
	if t.Elem == nil {
		return "ptr"
	}
	return "*" + t.Elem.String()
}

// String returns the name of the struct.
func (t *Struct) String() string { return t.Name }

// String returns the type as the dump writes it: [4]int64.
func (t *Array) String() string {
	return "[" + strconv.FormatInt(t.Len, 10) + "]" + t.Elem.String()
}

// String returns the type as the dump writes it: func(int64, bool) int64.
func (t *FuncPtr) String() string {
	var b strings.Builder
	b.WriteString("func(")
	for i, p := range t.Params {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString(p.String())
	}
	b.WriteString(")")
	if t.Result != nil {
		b.WriteString(" " + t.Result.String())
	}
	return b.String()
}

// The types that the lowering uses again and again. They are never
// changed.
var (
	BoolType    Type = &Bool{}
	Int8Type    Type = &Int{Bits: 8, Signed: true}
	Int16Type   Type = &Int{Bits: 16, Signed: true}
	Int32Type   Type = &Int{Bits: 32, Signed: true}
	Int64Type   Type = &Int{Bits: 64, Signed: true}
	Uint8Type   Type = &Int{Bits: 8}
	Uint16Type  Type = &Int{Bits: 16}
	Uint32Type  Type = &Int{Bits: 32}
	Uint64Type  Type = &Int{Bits: 64}
	Float32Type Type = &Float{Bits: 32}
	Float64Type Type = &Float{Bits: 64}
	RawPtr      Type = &Ptr{}
	BytePtr     Type = &Ptr{Elem: Uint8Type}
)

// Same reports whether a and b are the same type.
func Same(a, b Type) bool { return same(a, b, nil) }

// same is Same inside of a comparison of the pairs of slices in open. A slice
// may be made of itself ("type T []T"): two that are being compared are the
// same as far as their parts are.
func same(a, b Type, open [][2]*Struct) bool {
	switch a := a.(type) {
	case nil:
		return b == nil
	case *Int:
		b, ok := b.(*Int)
		return ok && a.Bits == b.Bits && a.Signed == b.Signed
	case *Float:
		b, ok := b.(*Float)
		return ok && a.Bits == b.Bits
	case *Bool:
		_, ok := b.(*Bool)
		return ok
	case *Ptr:
		b, ok := b.(*Ptr)
		return ok && same(a.Elem, b.Elem, open)
	case *Struct:
		b, ok := b.(*Struct)
		return ok && (a == b || a.Elem != nil && b.Elem != nil && a.Dynamic == b.Dynamic &&
			(slices.Contains(open, [2]*Struct{a, b}) || same(a.Elem, b.Elem, append(open, [2]*Struct{a, b}))))
	case *Array:
		b, ok := b.(*Array)
		return ok && a.Len == b.Len && same(a.Elem, b.Elem, open)
	case *Vec:
		b, ok := b.(*Vec)
		return ok && a.N == b.N && same(a.Elem, b.Elem, open)
	case *FuncPtr:
		b, ok := b.(*FuncPtr)
		if !ok || len(a.Params) != len(b.Params) || !same(a.Result, b.Result, open) {
			return false
		}
		for i := range a.Params {
			if !same(a.Params[i], b.Params[i], open) {
				return false
			}
		}
		return true
	}
	return false
}
