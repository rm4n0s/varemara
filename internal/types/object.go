package types

import (
	"github.com/rm4n0s/varemara/internal/ast"
	"go/constant"
	"unicode"
	"unicode/utf8"

	"github.com/rm4n0s/varemara/internal/source"
)

// An Object is something a name stands for: a constant, a variable, a
// type, a function, a package, a builtin function or nil.
type Object interface {
	Parent() *Scope  // the scope the object is declared in; nil for fields and methods
	Pos() source.Pos // where the name is declared; NoPos for predeclared objects
	Pkg() *Package   // the package of the object; nil for predeclared objects
	Name() string
	Type() Type
	Exported() bool // whether the name starts with an upper-case letter
	String() string // a description for messages: "variable x", "type T"

	setParent(*Scope)
	setScopePos(source.Pos)
	scopePos() source.Pos
	color() color
	setColor(color)
}

// A color says how far the declaration of an object is resolved. A grey
// object is being resolved: its color is grey plus its index in the path
// of objects that lead to it.
type color uint32

const (
	white color = iota // not started
	black              // done
	grey               // being resolved
)

// object is what every Object has.
type object struct {
	parent    *Scope
	pos       source.Pos
	pkg       *Package
	name      string
	typ       Type
	col       color
	scopeFrom source.Pos // in a function, the name is visible from here on
}

// Parent returns the scope the object is declared in.
func (o *object) Parent() *Scope { return o.parent }

// Pos returns the position of the declaration of the name.
func (o *object) Pos() source.Pos { return o.pos }

// ScopeStart returns the position from which the name is visible in the
// function that declares it: the end of its declaration, which is where a
// debugger starts to show it (SPEC §25.5). It is NoPos for an object that was
// not declared in a function.
func (o *object) ScopeStart() source.Pos { return o.scopeFrom }

// Pkg returns the package of the object.
func (o *object) Pkg() *Package { return o.pkg }

// Name returns the name of the object.
func (o *object) Name() string { return o.name }

// Type returns the type of the object.
func (o *object) Type() Type { return o.typ }

// Exported reports whether the name starts with an upper-case letter.
func (o *object) Exported() bool { return isExported(o.name) }

func (o *object) setParent(s *Scope)       { o.parent = s }
func (o *object) setScopePos(p source.Pos) { o.scopeFrom = p }
func (o *object) scopePos() source.Pos     { return o.scopeFrom }
func (o *object) color() color             { return o.col }
func (o *object) setColor(c color)         { o.col = c }

func isExported(name string) bool {
	r, _ := utf8.DecodeRuneInString(name)
	return unicode.IsUpper(r)
}

// colorFor returns the color of a new object: an object that has its type
// already needs no resolving.
func colorFor(t Type) color {
	if t != nil {
		return black
	}
	return white
}

// A Const is a declared constant.
type Const struct {
	object
	val constant.Value
}

// NewConst returns a constant with the given type and value.
func NewConst(pos source.Pos, pkg *Package, name string, typ Type, val constant.Value) *Const {
	return &Const{object{pos: pos, pkg: pkg, name: name, typ: typ, col: colorFor(typ)}, val}
}

// Val returns the value of the constant.
func (c *Const) Val() constant.Value { return c.val }

// String describes the constant for a message.
func (c *Const) String() string { return "constant " + c.name }

// A TypeName is the name of a type: declared, predeclared, or an alias.
type TypeName struct {
	object
	alias      bool   // declared with "="
	tparam     bool   // with alias: the name of a type parameter, which stands for its type argument in an instance
	unionCType string // the type in the C header for a //vare:union declaration

	generic *genericType // for a type with type parameters: its declaration, its methods and its instances
}

// NewTypeName returns the name of the type typ, which may be nil when the
// type is made afterwards with NewNamed.
func NewTypeName(pos source.Pos, pkg *Package, name string, typ Type) *TypeName {
	return &TypeName{object: object{pos: pos, pkg: pkg, name: name, typ: typ, col: colorFor(typ)}}
}

// IsAlias reports whether the name is another name of an existing type.
func (t *TypeName) IsAlias() bool { return t.alias }

// UnionCType returns the union's C type for header checking, or "" when the
// declaration does not bind to a C header.
func (t *TypeName) UnionCType() string { return t.unionCType }

// String describes the type name for a message.
func (t *TypeName) String() string { return "type " + t.name }

// A Var is a variable: of a package, of a function, a parameter, a result
// or a field of a struct.
type Var struct {
	object
	isField  bool
	embedded bool // a field without a name in the source (SPEC §24.3): its name is the one of its type
	isParam  bool
	result   bool // with isParam: the variable is a named or unnamed result
	used     bool
	lent     lentKind // for a variable that only looks at an error that something else holds (SPEC §9.6)
	dflt     ast.Expr // the default value of a parameter of a declared function or method, or nil
	extern   string   // for a variable of a package with //vare:extern: the name of its constant in C (SPEC §14.5)
}

// Lent reports whether the variable only looks at an error that something
// else holds (SPEC §9.6): it does not free it.
func (v *Var) Lent() bool { return v.lent != 0 }

// Extern returns the name in C of the constant that the variable has the
// value of, when it is declared with //vare:extern, and "" for any other
// variable.
func (v *Var) Extern() string { return v.extern }

// NewVar returns a variable.
func NewVar(pos source.Pos, pkg *Package, name string, typ Type) *Var {
	return &Var{object: object{pos: pos, pkg: pkg, name: name, typ: typ, col: colorFor(typ)}}
}

// NewParam returns a parameter or a result of a function. The checker
// marks the results of a signature as such.
func NewParam(pos source.Pos, pkg *Package, name string, typ Type) *Var {
	return &Var{object: object{pos: pos, pkg: pkg, name: name, typ: typ, col: colorFor(typ)}, isParam: true, used: true}
}

// NewField returns a field of a struct.
func NewField(pos source.Pos, pkg *Package, name string, typ Type) *Var {
	return &Var{object: object{pos: pos, pkg: pkg, name: name, typ: typ, col: colorFor(typ)}, isField: true}
}

// NewEmbeddedField returns a field that has no name in the source (SPEC
// §24.3): name is the name of its type, which the field has.
func NewEmbeddedField(pos source.Pos, pkg *Package, name string, typ Type) *Var {
	f := NewField(pos, pkg, name, typ)
	f.embedded = true
	return f
}

// Embedded reports whether the variable is a field written without a name,
// as a type or a pointer to one (SPEC §24.3).
func (v *Var) Embedded() bool { return v.embedded }

// IsField reports whether the variable is a field of a struct.
func (v *Var) IsField() bool { return v.isField }

// IsParam reports whether the variable is a parameter or a result.
func (v *Var) IsParam() bool { return v.isParam }

// IsResult reports whether the variable is a result of a function. A
// receiver and a parameter are not.
func (v *Var) IsResult() bool { return v.result }

// Default returns the default value of a parameter of a declared function
// or method (SPEC §6), and nil for every other variable. The expression
// is checked in the package that declares the function, whose Info has
// its types: a call that leaves the argument out works it out, in the
// caller, each time it runs.
func (v *Var) Default() ast.Expr { return v.dflt }

// String describes the variable for a message.
func (v *Var) String() string {
	if v.isField {
		return "field " + v.name
	}
	return "variable " + v.name
}

// A Func is a declared function or method, or a method of an interface.
type Func struct {
	object
	hasBody  bool
	extern   string     // its name in C when it is declared with //vare:extern, else ""
	module   string     // the module or the library that it comes from when it is declared with //vare:import, else ""
	export   string     // its name in C when it is declared with //vare:export, else ""
	variadic int        // with //vare:variadic: how many parameters stand before the "..." of the C function, else 0
	caller   bool       // it is declared with //vare:caller: a call by its name notes where it stands
	startup  bool       // it is declared with //vare:startup: it runs while the program starts
	handler  bool       // it is declared with //vare:panic: the runtime calls it for a panic
	noReturn bool       // it is declared with //vare:noreturn: it never returns
	hasStack bool       // it is declared with //vare:stack
	stack    int        // the number of bytes there
	generic  *generic   // for a function with type parameters: its declaration and its instances
	inst     *Instance  // for an instance of a generic function: its type arguments and its copy of the declaration
	tags     []*TagName // the tags after cant (SPEC §9.2); an instance has those of its generic function
	grows    []*TagName // the tags after grows (SPEC §10.1), in the same way
}

// Tags returns the tags that the function declares after cant: what it
// can't do itself (SPEC §9.2).
func (f *Func) Tags() []*TagName { return f.tags }

// Outcomes returns the tags that the function declares after grows: the
// outcomes that it grows itself (SPEC §10.1).
func (f *Func) Outcomes() []*TagName { return f.grows }

// NewFunc returns a function with the given signature, which may be nil
// and set when the declaration is resolved.
func NewFunc(pos source.Pos, pkg *Package, name string, sig *Signature) *Func {
	var typ Type
	if sig != nil {
		typ = sig
	}
	return &Func{object: object{pos: pos, pkg: pkg, name: name, typ: typ, col: colorFor(typ)}}
}

// Signature returns the type of the function, or nil while its declaration
// is not resolved or when it has a mistake.
func (f *Func) Signature() *Signature {
	sig, _ := f.typ.(*Signature)
	return sig
}

// Extern returns the name in C of a function that is declared with
// //vare:extern (SPEC §14.1), the name in its module of one that is declared
// with //vare:import (SPEC §14.6), and "" for any other function.
func (f *Func) Extern() string { return f.extern }

// Variadic returns how many parameters stand before the "..." of a function
// of C that is declared with //vare:variadic (SPEC §14.1), and 0 for any
// other function.
func (f *Func) Variadic() int { return f.variadic }

// Module returns the module or the library of the system that a function
// comes from which is declared with //vare:import (SPEC §14.6), and "" for any
// other function.
func (f *Func) Module() string { return f.module }

// Export returns the name in C of a function that is declared with
// //vare:export (SPEC §13.2), and "" for any other function.
func (f *Func) Export() string { return f.export }

// NotesCaller reports whether the function is declared with
// //vare:caller (SPEC §4.5): a call of it by its name notes its file and
// its line in the context, where runtime.Caller reads them.
func (f *Func) NotesCaller() bool { return f.caller }

// Startup reports whether the function is declared with //vare:startup (SPEC
// §22.8): it runs while the program starts, and in a program with the safety
// profile nothing calls it later.
func (f *Func) Startup() bool { return f.startup }

// NoReturn reports whether the function is declared with //vare:noreturn (SPEC
// §22.10): it never returns.
func (f *Func) NoReturn() bool { return f.noReturn }

// Stack returns how many bytes of the stack the function uses, as the directive
// //vare:stack above it says (SPEC §22.8), and whether it has one. The compiler does not
// see into such a function.
func (f *Func) Stack() (bytes int, ok bool) { return f.stack, f.hasStack }

// String describes the function for a message.
func (f *Func) String() string { return "function " + f.name }

// id returns the name by which two methods are the same method: a
// lower-case name belongs to its package.
func (f *Func) id() string {
	if f.Exported() || f.pkg == nil {
		return f.name
	}
	return f.pkg.path + "." + f.name
}

// A PkgName is the name of an imported package in a file.
type PkgName struct {
	object
	imported *Package // nil when the package could not be loaded
	used     bool     // a name of the file uses the import
}

// NewPkgName returns the name by which a file calls the package imported.
func NewPkgName(pos source.Pos, pkg *Package, name string, imported *Package) *PkgName {
	return &PkgName{object: object{pos: pos, pkg: pkg, name: name, typ: Typ[Invalid], col: black}, imported: imported}
}

// Imported returns the package the name stands for.
func (p *PkgName) Imported() *Package { return p.imported }

// String describes the package name for a message.
func (p *PkgName) String() string { return "package " + p.name }

// A Builtin is a predeclared function (SPEC §4.4).
type Builtin struct {
	object
	id  builtinID
	vec *VectorFunc // for a function or a method of the package simd (vector.go): which
}

// Vector returns the function of the package simd or the method of a vector
// that the builtin is, and nil for every other builtin.
func (b *Builtin) Vector() *VectorFunc { return b.vec }

// String describes the builtin for a message.
func (b *Builtin) String() string { return "builtin " + b.name }

// Nil is the predeclared nil.
type Nil struct{ object }

// String describes nil for a message.
func (*Nil) String() string { return "nil" }
