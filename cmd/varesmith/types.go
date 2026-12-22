package main

// A kind is what a type is made of.
type kind int

const (
	kindInt kind = iota
	kindBool
	kindStruct
	kindArray
)

// A typ is a type of the program.
type typ struct {
	kind   kind
	name   string
	bits   int // of an integer
	signed bool
	fields []field // of a struct
	elem   *typ    // of an array
	n      int     // how many elements it has
}

type field struct {
	name string
	t    *typ
}

func (t *typ) isScalar() bool { return t.kind == kindInt || t.kind == kindBool }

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
