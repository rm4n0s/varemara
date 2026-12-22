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

	// IntType is the type of int: a word (SPEC §21).
	IntType = Int64Type
	// UintType is the type of uint and of uintptr.
	UintType = Uint64Type
)

// The built-in structs, with the layouts of SPEC §21. A value that the
// table of §21 gives as one pointer (a map, an error, a tag, a place) is a
// Ptr and has no struct here.
var (
	// StringType is a string, and a route: the bytes and their number.
	StringType = &Struct{Name: "String", Builtin: true, Fields: []Field{
		{"data", BytePtr}, {"len", IntType},
	}}
	// SliceType is a slice of any element type.
	SliceType = &Struct{Name: "Slice", Builtin: true, Fields: []Field{
		{"data", RawPtr}, {"len", IntType}, {"cap", IntType},
	}}
	// InterfaceType is a value of an interface type, any included.
	InterfaceType = &Struct{Name: "Interface", Builtin: true, Fields: []Field{
		{"tab", RawPtr}, {"data", RawPtr},
	}}
	// DynamicType is a dynamic array of any element type.
	DynamicType = &Struct{Name: "Dynamic", Builtin: true, Fields: []Field{
		{"data", RawPtr}, {"len", IntType}, {"cap", IntType}, {"alloc", InterfaceType},
	}}
	// FuncValueType is a function value: the code and what it closes over.
	FuncValueType = &Struct{Name: "FuncValue", Builtin: true, Fields: []Field{
		{"code", RawPtr}, {"env", RawPtr},
	}}
	// FrameType is a step of the route on the stack.
	FrameType = newFrameType()
	// ContextType is the context that every function gets.
	ContextType = &Struct{Name: "Context", Builtin: true, Fields: []Field{
		{"route", &Ptr{Elem: FrameType}},
		{"fateRoot", &Ptr{Elem: FrameType}},
		{"allocator", InterfaceType},
		{"temp", InterfaceType},
		{"fate", RawPtr},
		{"cancel", RawPtr},
		{"caller", RawPtr},
		{"test", RawPtr},
	}}
	// ContextPtr is the type of the first parameter of every function.
	ContextPtr Type = &Ptr{Elem: ContextType}
)

func newFrameType() *Struct {
	t := &Struct{Name: "Frame", Builtin: true}
	t.Fields = []Field{{"parent", &Ptr{Elem: t}}, {"fn", RawPtr}}
	return t
}

// BuiltinStructs lists the built-in structs in an order in which each
// comes after the structs it holds by value. A Program has them at the
// start of its Types.
func BuiltinStructs() []*Struct {
	return []*Struct{StringType, SliceType, InterfaceType, DynamicType, FuncValueType, FrameType, ContextType}
}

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

// WordSize is the size of a pointer in bytes on the targets of this
// version (SPEC P25: x86-64, and arm64 through C).
const WordSize = 8

// Sizeof returns the number of bytes that a value of the type takes, its
// padding included. The layout is that of C on the targets of this
// version, so that both backends and C code agree on it.
func Sizeof(t Type) int64 {
	switch t := t.(type) {
	case *Int:
		return int64(t.Bits / 8)
	case *Float:
		return int64(t.Bits / 8)
	case *Bool:
		return 1
	case *Ptr, *FuncPtr:
		return WordSize
	case *Array:
		return t.Len * Sizeof(t.Elem)
	case *Vec:
		return int64(t.N) * Sizeof(t.Elem)
	case *Struct:
		var size int64
		for i := range t.Fields {
			size = Offsetof(t, i) + Sizeof(t.Fields[i].Type)
		}
		return roundUp(size, Alignof(t))
	}
	return 0
}

// Alignof returns the number that the address of a value of the type is a
// multiple of.
func Alignof(t Type) int64 {
	switch t := t.(type) {
	case *Int:
		return int64(t.Bits / 8)
	case *Float:
		return int64(t.Bits / 8)
	case *Bool:
		return 1
	case *Ptr, *FuncPtr:
		return WordSize
	case *Array:
		return Alignof(t.Elem)
	case *Vec:
		return Sizeof(t)
	case *Struct:
		align := int64(1)
		if t.Packed {
			return align
		}
		if t.Vec != nil {
			return Sizeof(t.Vec)
		}
		for _, f := range t.Fields {
			align = max(align, Alignof(f.Type))
		}
		return align
	}
	return 1
}

// Offsetof returns where the field with the index i starts in a value of
// the struct type t.
func Offsetof(t *Struct, i int) int64 {
	var offset int64
	for j := 0; ; j++ {
		f := t.Fields[j].Type
		if !t.Packed {
			offset = roundUp(offset, Alignof(f))
		}
		if j == i {
			return offset
		}
		offset += Sizeof(f)
	}
}

func roundUp(n, align int64) int64 {
	return (n + align - 1) / align * align
}
