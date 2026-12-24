package main

// A kind is what a type is made of.
type kind int

const (
	kindInt kind = iota
	kindBool
	kindStruct
	kindArray
	kindFloat
	kindComplex
	kindString
	kindVector

	// Those behind these belong to somebody, or point somewhere: a variable has
	// one, and no value of another type has it as a part.
	kindSlice
	kindDynamic
	kindMap
	kindPointer
	kindInterface
	kindFunc
)

// A typ is a type of the program.
type typ struct {
	kind   kind
	name   string
	bits   int // of a number: of both parts of a complex one
	signed bool
	fields []field // of a struct
	elem   *typ    // of an array, a vector, a slice, a map, and what a pointer points to
	n      int     // how many elements an array or a vector has
	key    *typ    // of a map

	// open is the type parameter of a generic function: any type of integers. Its
	// numbers are the ones that all of them have.
	open bool
}

type field struct {
	name     string
	t        *typ
	embedded bool
}

// isScalar reports whether println writes a value of the type.
func (t *typ) isScalar() bool {
	switch t.kind {
	case kindInt, kindBool, kindFloat, kindComplex, kindString:
		return true
	}
	return false
}

// compares reports whether two values of the type can be compared with "==".
func (t *typ) compares() bool {
	for _, f := range t.fields {
		if !f.t.compares() {
			return false
		}
	}
	return t.kind != kindVector && t.kind < kindSlice && (t.kind != kindArray || t.elem.compares())
}

var (
	intType  = &typ{name: "int", bits: 64, signed: true}
	uintType = &typ{name: "uint", bits: 64}
	boolType = &typ{kind: kindBool, name: "bool"}
)

var ints = []*typ{
	{name: "int8", bits: 8, signed: true}, {name: "int16", bits: 16, signed: true},
	{name: "int32", bits: 32, signed: true}, {name: "int64", bits: 64, signed: true},
	{name: "uint8", bits: 8}, {name: "uint16", bits: 16}, {name: "uint32", bits: 32}, {name: "uint64", bits: 64},
	intType, uintType,
}

// scalars are the types of numbers and truth values. An int comes more often
// than another one.
var scalars = append([]*typ{boolType, intType, intType}, ints...)

var (
	float32Type    = &typ{kind: kindFloat, name: "float32", bits: 32}
	float64Type    = &typ{kind: kindFloat, name: "float64", bits: 64}
	complex64Type  = &typ{kind: kindComplex, name: "complex64", bits: 64}
	complex128Type = &typ{kind: kindComplex, name: "complex128", bits: 128}
	stringType     = &typ{kind: kindString, name: "string"}
)

// part returns the type of the two floats of a complex number.
func (t *typ) part() *typ {
	if t == complex64Type {
		return float32Type
	}
	return float64Type
}

// vectors are the types of the package simd that the programs use: one of each
// element, and one of 256 bits.
var vectors = func() []*typ {
	var list []*typ
	for _, v := range []struct {
		name string
		elem *typ
		n    int
	}{
		{"I8x16", ints[0], 16}, {"I16x8", ints[1], 8}, {"I32x4", ints[2], 4}, {"I64x2", ints[3], 2},
		{"U8x16", ints[4], 16}, {"U16x8", ints[5], 8}, {"U32x4", ints[6], 4}, {"U64x2", ints[7], 2},
		{"F32x4", float32Type, 4}, {"F64x2", float64Type, 2}, {"I32x8", ints[2], 8}, {"F64x4", float64Type, 4},
	} {
		list = append(list, &typ{kind: kindVector, name: "simd." + v.name, elem: v.elem, n: v.n})
	}
	return list
}()

// features are the parts of the language that a flag turns off, each with what it
// adds to the programs, and whether that means the same in Go.
var features = []struct {
	name, what string
	pure       bool
}{
	{"floats", "float32 and float64", true},
	{"complex", "complex numbers", true},
	{"strings", "strings: parts of them, joining, range", false},
	{"vectors", "the vectors of the package simd", false},
	{"slices", "slices and slice expressions", false},
	{"dynamic", "dynamic arrays", false},
	{"maps", "maps, and an assignment to one that is nil", false},
	{"pointers", "pointers to variables", false},
	{"memory", "new, make and free", false},
	{"arenas", "functions that work in an arena", false},
	{"defer", "deferred calls", false},
	{"methods", "methods", true},
	{"embedding", "structs with an embedded one", true},
	{"interfaces", "interfaces and type switches", false},
	{"closures", "function literals, function values and their clones", false},
	{"generics", "functions and types with type parameters", true},
	{"errors", "cant, fail and try, and the routes of the errors", false},
	{"init", "functions init", true},
}
