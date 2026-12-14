package types

import (
	"go/constant"

	"github.com/rm4n0s/varemara/internal/source"
)

// Universe is the scope of the predeclared names (SPEC §4.4).
var Universe = newUniverse()

// The predeclared interface types.
var (
	anyType        = &Interface{}
	comparableType = &Interface{comparable: true}
)

// A builtinID says which predeclared function a Builtin is.
type builtinID int

const (
	builtinNew builtinID = iota
	builtinMake
	builtinFree
	builtinFreeAll
	builtinClone
	builtinAppend
	builtinLen
	builtinCap
	builtinCopy
	builtinDelete
	builtinMin
	builtinMax
	builtinClear
	builtinComplex
	builtinReal
	builtinImag
	builtinPanic
	builtinPrint
	builtinPrintln
	builtinHere
	builtinBranch

	// The functions of the package unsafe (SPEC §14.4).
	builtinSizeof
	builtinAlignof
	builtinOffsetof
	builtinAdd
	builtinString
	builtinStringData
	builtinFuncAddr
	builtinLoad
	builtinStore

	// What an error is asked (SPEC §9.3): "err.Int(key)" and the others.
	// They are found through an error, not by a name of their own
	// (errmethods.go).
	builtinErrInt
	builtinErrFloat
	builtinErrBool
	builtinErrString
	builtinErrTagOf
	builtinErrKeys
	builtinErrClone
	builtinErrRoute
	builtinErrHasRoute
	builtinErrTrace
	builtinErrFull
	builtinErrJSON

	// Every function of the package simd and every method of a vector
	// (SPEC §5.4): the Builtin says which (vector.go).
	builtinVector
)

// builtins lists the predeclared functions with the step of
// docs/IMPLEMENTATION.md that makes each one work. Until then a use of the
// function is a diagnostic that names the step. The ones marked unsafe are
// names of the package unsafe, not of the universe.
var builtins = [...]struct {
	name   string
	step   string
	unsafe bool
	method bool // a method of an error or of a vector: not in the universe
}{
	builtinNew:     {name: "new", step: "5.2"},
	builtinMake:    {name: "make", step: "5.2"},
	builtinFree:    {name: "free", step: "5.2"},
	builtinFreeAll: {name: "freeAll", step: "5.2"},
	builtinClone:   {name: "clone", step: "5.6"},
	builtinAppend:  {name: "append", step: "5.3"},
	builtinLen:     {name: "len", step: "2.4"},
	builtinCap:     {name: "cap", step: "2.4"},
	builtinCopy:    {name: "copy", step: "2.4"},
	builtinDelete:  {name: "delete", step: "5.4"},
	builtinMin:     {name: "min", step: "37.1"},
	builtinMax:     {name: "max", step: "37.1"},
	builtinClear:   {name: "clear", step: "37.1"},
	builtinComplex: {name: "complex", step: "39.1"},
	builtinReal:    {name: "real", step: "39.1"},
	builtinImag:    {name: "imag", step: "39.1"},
	builtinPanic:   {name: "panic", step: "3.4"},
	builtinPrint:   {name: "print", step: "3.4"},
	builtinPrintln: {name: "println", step: "3.4"},
	builtinHere:    {name: "here", step: "9.1"},
	builtinBranch:  {name: "branch", step: "10.2"},

	builtinSizeof:   {name: "Sizeof", step: "3.4", unsafe: true},
	builtinAlignof:  {name: "Alignof", step: "3.4", unsafe: true},
	builtinOffsetof: {name: "Offsetof", step: "3.4", unsafe: true},
	builtinAdd:      {name: "Add", step: "3.4", unsafe: true},

	builtinString:     {name: "String", step: "4.6", unsafe: true},
	builtinStringData: {name: "StringData", step: "4.6", unsafe: true},
	builtinFuncAddr:   {name: "FuncAddr", step: "17.2", unsafe: true},
	builtinLoad:       {name: "Load", step: "17.2", unsafe: true},
	builtinStore:      {name: "Store", step: "17.2", unsafe: true},

	builtinErrInt:      {name: "Int", step: "7.4", method: true},
	builtinErrFloat:    {name: "Float", step: "7.4", method: true},
	builtinErrBool:     {name: "Bool", step: "7.4", method: true},
	builtinErrString:   {name: "String", step: "7.4", method: true},
	builtinErrTagOf:    {name: "TagOf", step: "7.4", method: true},
	builtinErrKeys:     {name: "Keys", step: "7.4", method: true},
	builtinErrClone:    {name: "Clone", step: "7.4", method: true},
	builtinErrRoute:    {name: "Route", step: "7.4", method: true},
	builtinErrHasRoute: {name: "HasRoute", step: "7.4", method: true},
	builtinErrTrace:    {name: "Trace", step: "7.4", method: true},
	builtinErrFull:     {name: "Full", step: "7.4", method: true},
	builtinErrJSON:     {name: "Json", step: "26.7", method: true},

	builtinVector: {name: "a function of simd", step: "24.1", method: true},
}

// Unsafe is the package unsafe (SPEC §14.4). The compiler knows its
// names: the type Pointer and the functions Sizeof, Alignof, Offsetof,
// Add, String and StringData. Whoever loads the packages of a program gives it to the checker
// for the import path "unsafe".
var Unsafe = newUnsafe()

func newUnsafe() *Package {
	pkg := &Package{path: "unsafe", name: "unsafe", scope: &Scope{comment: "package unsafe"}}
	pkg.scope.Insert(NewTypeName(source.NoPos, pkg, "Pointer", Typ[UnsafePointer]))
	for id, b := range builtins {
		if b.unsafe {
			pkg.scope.Insert(&Builtin{object: object{pkg: pkg, name: b.name, typ: Typ[Invalid], col: black}, id: builtinID(id)})
		}
	}
	return pkg
}

func newUniverse() *Scope {
	u := &Scope{comment: "universe"}
	def := func(obj Object) {
		if u.Insert(obj) != nil {
			panic("types: " + obj.Name() + " is declared twice in the universe")
		}
	}

	for _, t := range Typ[Bool : String+1] {
		def(NewTypeName(source.NoPos, nil, t.name, t))
	}
	for _, t := range Typ[Error : Place+1] {
		def(NewTypeName(source.NoPos, nil, t.name, t))
	}
	for _, alias := range []struct {
		name string
		typ  Type
	}{
		{"byte", byteType},
		{"rune", runeType},
		{"any", anyType},
		{"comparable", comparableType},
	} {
		obj := NewTypeName(source.NoPos, nil, alias.name, alias.typ)
		obj.alias = true
		def(obj)
	}

	def(NewConst(source.NoPos, nil, "true", Typ[UntypedBool], constant.MakeBool(true)))
	def(NewConst(source.NoPos, nil, "false", Typ[UntypedBool], constant.MakeBool(false)))
	def(NewConst(source.NoPos, nil, "iota", Typ[UntypedInt], constant.MakeInt64(0)))
	def(&Nil{object{name: "nil", typ: Typ[UntypedNil], col: black}})

	for id, b := range builtins {
		if !b.unsafe && !b.method {
			def(&Builtin{object: object{name: b.name, typ: Typ[Invalid], col: black}, id: builtinID(id)})
		}
	}
	return u
}
