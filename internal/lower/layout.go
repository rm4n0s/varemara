package lower

import "github.com/rm4n0s/varemara/internal/types"

// A Layout has the types of the lowered form that depend on the size of a word,
// and what it says of sizes (SPEC §21): an int of a target with a word of 32 bits
// is an Int of 32 bits, and a string there has 8 bytes. The lowering has the one of
// its target (Options.Sizes), and so has the program that it writes
// (Program.Words). There is one for each word, and it is never changed: two built-in
// structs are the same when they are the same *Struct.
type Layout struct {
	types.Sizes // of the types of the checker, by which the lowering works out constants

	IntType  Type // of int: a word
	UintType Type // of uint and uintptr

	StringType    *Struct // a string, and a route: the bytes and their number
	SliceType     *Struct // a slice of any element type
	InterfaceType *Struct // a value of an interface type, any included
	DynamicType   *Struct // a dynamic array of any element type
	FuncValueType *Struct // a function value: the code and what it closes over
	FrameType     *Struct // a step of the route on the stack
	ContextType   *Struct // the context that every function gets
	ContextPtr    Type    // the type of the first parameter of every function
}

// The two layouts.
var (
	Layout64 = newLayout(types.Sizes64)
	Layout32 = newLayout(types.Sizes32)
)

// LayoutOf returns the layout for a word of that size.
func LayoutOf(sizes types.Sizes) *Layout {
	if sizes.Word() == types.Sizes32.WordSize {
		return Layout32
	}
	return Layout64
}

// newLayout makes the built-in structs. A value that the table of SPEC §21 gives as
// one pointer (a map, an error, a tag, a place) is a Ptr and has no struct here.
func newLayout(sizes types.Sizes) *Layout {
	z := &Layout{Sizes: sizes, IntType: Int64Type, UintType: Uint64Type}
	if sizes.Word() == types.Sizes32.WordSize {
		z.IntType, z.UintType = Int32Type, Uint32Type
	}
	z.StringType = &Struct{Name: "String", Builtin: true, Fields: []Field{
		{"data", BytePtr}, {"len", z.IntType},
	}}
	z.SliceType = &Struct{Name: "Slice", Builtin: true, Fields: []Field{
		{"data", RawPtr}, {"len", z.IntType}, {"cap", z.IntType},
	}}
	z.InterfaceType = &Struct{Name: "Interface", Builtin: true, Fields: []Field{
		{"tab", RawPtr}, {"data", RawPtr},
	}}
	z.DynamicType = &Struct{Name: "Dynamic", Builtin: true, Fields: []Field{
		{"data", RawPtr}, {"len", z.IntType}, {"cap", z.IntType}, {"alloc", z.InterfaceType},
	}}
	z.FuncValueType = &Struct{Name: "FuncValue", Builtin: true, Fields: []Field{
		{"code", RawPtr}, {"env", RawPtr},
	}}
	z.FrameType = &Struct{Name: "Frame", Builtin: true}
	z.FrameType.Fields = []Field{{"parent", &Ptr{Elem: z.FrameType}}, {"fn", RawPtr}}
	z.ContextType = &Struct{Name: "Context", Builtin: true, Fields: []Field{
		{"route", &Ptr{Elem: z.FrameType}},
		{"fateRoot", &Ptr{Elem: z.FrameType}},
		{"allocator", z.InterfaceType},
		{"temp", z.InterfaceType},
		{"fate", RawPtr},
		{"cancel", RawPtr},
		{"caller", RawPtr},
		{"test", RawPtr},
	}}
	z.ContextPtr = &Ptr{Elem: z.ContextType}
	return z
}

// BuiltinStructs lists the built-in structs in an order in which each
// comes after the structs it holds by value. A Program has them at the
// start of its Types.
func (z *Layout) BuiltinStructs() []*Struct {
	return []*Struct{z.StringType, z.SliceType, z.InterfaceType, z.DynamicType, z.FuncValueType, z.FrameType, z.ContextType}
}

// intConst returns the int constant n.
func (z *Layout) intConst(n int64) *Const {
	return &Const{Typ: z.IntType, Bits: uint64(n) & wordMask(z)}
}

// uintConst returns the uint constant n.
func (z *Layout) uintConst(n int64) *Const {
	return &Const{Typ: z.UintType, Bits: uint64(n) & wordMask(z)}
}

// wordMask has a 1 for each bit of a word: the Bits of a Const have no others.
func wordMask(z *Layout) uint64 { return 1<<(8*uint(z.Word())-1)<<1 - 1 }

// SizeOf returns the number of bytes that a value of the type takes, its
// padding included. The layout is that of C on the target, so that both
// backends and C code agree on it.
func (z *Layout) SizeOf(t Type) int64 {
	switch t := t.(type) {
	case *Int:
		return int64(t.Bits / 8)
	case *Float:
		return int64(t.Bits / 8)
	case *Bool:
		return 1
	case *Ptr, *FuncPtr:
		return z.Word()
	case *Array:
		return t.Len * z.SizeOf(t.Elem)
	case *Vec:
		return int64(t.N) * z.SizeOf(t.Elem)
	case *Struct:
		var size int64
		for i := range t.Fields {
			size = max(size, z.OffsetOf(t, i)+z.SizeOf(t.Fields[i].Type))
		}
		return roundUp(size, z.AlignOf(t))
	}
	return 0
}

// AlignOf returns the number that the address of a value of the type is a
// multiple of. A number of 64 bits stands at a multiple of 8 for both words.
func (z *Layout) AlignOf(t Type) int64 {
	switch t := t.(type) {
	case *Int:
		return int64(t.Bits / 8)
	case *Float:
		return int64(t.Bits / 8)
	case *Bool:
		return 1
	case *Ptr, *FuncPtr:
		return z.Word()
	case *Array:
		return z.AlignOf(t.Elem)
	case *Vec:
		return z.SizeOf(t)
	case *Struct:
		align := int64(1)
		if t.Packed {
			return align
		}
		if t.Vec != nil {
			return z.SizeOf(t.Vec)
		}
		for _, f := range t.Fields {
			align = max(align, z.AlignOf(f.Type))
		}
		return align
	}
	return 1
}

// OffsetOf returns where the field with the index i starts in a value of
// the struct type t.
func (z *Layout) OffsetOf(t *Struct, i int) int64 {
	if t.Union {
		return 0
	}
	var offset int64
	for j := 0; ; j++ {
		f := t.Fields[j].Type
		if !t.Packed {
			offset = roundUp(offset, z.AlignOf(f))
		}
		if j == i {
			return offset
		}
		offset += z.SizeOf(f)
	}
}

func roundUp(n, align int64) int64 {
	return (n + align - 1) / align * align
}

// What a program for a word of 64 bits has: the types of Layout64, for the native
// backends, which know no other word, and for what reads their programs. The
// lowering and the C backend, which know both, ask the Layout of the program
// (TestNoWordAssumed).
var (
	IntType       = Layout64.IntType
	UintType      = Layout64.UintType
	StringType    = Layout64.StringType
	SliceType     = Layout64.SliceType
	InterfaceType = Layout64.InterfaceType
	DynamicType   = Layout64.DynamicType
	FuncValueType = Layout64.FuncValueType
	FrameType     = Layout64.FrameType
	ContextType   = Layout64.ContextType
	ContextPtr    = Layout64.ContextPtr
)

// BuiltinStructs is Layout.BuiltinStructs for a word of 64 bits.
func BuiltinStructs() []*Struct { return Layout64.BuiltinStructs() }

// Sizeof is Layout.SizeOf for a word of 64 bits.
func Sizeof(t Type) int64 { return Layout64.SizeOf(t) }

// Alignof is Layout.AlignOf for a word of 64 bits.
func Alignof(t Type) int64 { return Layout64.AlignOf(t) }

// Offsetof is Layout.OffsetOf for a word of 64 bits.
func Offsetof(t *Struct, i int) int64 { return Layout64.OffsetOf(t, i) }

// Empty reports whether a value of the type t has no bytes, which is the same
// for both words.
func Empty(t Type) bool { return Layout64.SizeOf(t) == 0 }
