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
	builtinPanic
	builtinPrint
	builtinPrintln
	builtinHere
	builtinBranch
)

// builtins lists the predeclared functions with the step of
// docs/IMPLEMENTATION.md that makes each one work. Until then a use of the
// function is a diagnostic that names the step.
var builtins = [...]struct {
	name string
	step string
}{
	builtinNew:     {"new", "5.2"},
	builtinMake:    {"make", "5.2"},
	builtinFree:    {"free", "5.2"},
	builtinFreeAll: {"freeAll", "5.2"},
	builtinClone:   {"clone", "5.6"},
	builtinAppend:  {"append", "5.3"},
	builtinLen:     {"len", "2.4"},
	builtinCap:     {"cap", "2.4"},
	builtinCopy:    {"copy", "2.4"},
	builtinDelete:  {"delete", "5.4"},
	builtinPanic:   {"panic", "3.4"},
	builtinPrint:   {"print", "3.4"},
	builtinPrintln: {"println", "3.4"},
	builtinHere:    {"here", "9.1"},
	builtinBranch:  {"branch", "10.2"},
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
		def(&Builtin{object{name: b.name, typ: Typ[Invalid], col: black}, builtinID(id)})
	}
	return u
}
