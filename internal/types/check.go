package types

import (
	"fmt"
	"go/constant"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/source"
)

// A TypeAndValue is what the checker found out about an expression.
type TypeAndValue struct {
	mode  operandMode
	Type  Type           // the type of the expression
	Value constant.Value // its value when it is a constant, or nil
}

// IsVoid reports whether the expression is a call of a function without a
// result.
func (tv TypeAndValue) IsVoid() bool { return tv.mode == novalue }

// IsType reports whether the expression is a type.
func (tv TypeAndValue) IsType() bool { return tv.mode == typexpr }

// IsBuiltin reports whether the expression is a predeclared function.
func (tv TypeAndValue) IsBuiltin() bool { return tv.mode == builtin }

// IsValue reports whether the expression is a value: a constant, a
// variable, a computed value or nil.
func (tv TypeAndValue) IsValue() bool {
	switch tv.mode {
	case constant_, variable, value, nilvalue:
		return true
	}
	return false
}

// IsNil reports whether the expression is the value nil.
func (tv TypeAndValue) IsNil() bool { return tv.mode == nilvalue }

// IsConst reports whether the expression is a constant.
func (tv TypeAndValue) IsConst() bool { return tv.mode == constant_ }

// Addressable reports whether the expression has an address.
func (tv TypeAndValue) Addressable() bool { return tv.mode == variable }

// An Initializer is the initialization of package-level variables by one
// expression.
type Initializer struct {
	Lhs []*Var // the variables: one, or several for a call with several results
	Rhs ast.Expr
}

// Info holds what the checker found out about the syntax trees of a
// package, as in go/types.
type Info struct {
	// Embeds lists valid asset declarations in source order. The loader
	// resolves their paths after source selection.
	Embeds []*ast.GenDecl

	// Types has the type of every expression and, for a constant, its
	// value. An identifier that is declared, and not used, is in Defs
	// only.
	Types map[ast.Expr]TypeAndValue

	// Defs has, for every identifier that declares something, the object
	// it declares. The value is nil for the name of the package clause.
	Defs map[*ast.Ident]Object

	// Uses has, for every identifier that uses something, the object it
	// stands for.
	Uses map[*ast.Ident]Object

	// Scopes has the scope of every node that opens one: an *ast.File, a
	// function type, a block, an if, switch, for and range statement, a
	// case clause.
	Scopes map[ast.Node]*Scope

	// Selections has, for every selector expression that names a field,
	// which field it is.
	Selections map[*ast.SelectorExpr]*Selection

	// SliceLits has, for every literal of a slice type, the type of the
	// hidden array variable that holds its elements: the literal is a view
	// of that array, which belongs to the function that writes the
	// literal, or to the package for a literal outside a function (SPEC
	// §11.3: a literal allocates nothing).
	SliceLits map[*ast.CompositeLit]*Array

	// Captures has, for every function literal, the variables of the
	// functions around it that the literal uses, itself or in a literal
	// inside it, in the order of their first use (SPEC §5.2). A literal
	// that uses none has an empty list.
	Captures map[*ast.FuncLit][]*Var

	// Implicits has, for every case of a type switch with a variable
	// ("switch v := x.(type)"), the variable of that case: v is a new
	// variable in each, of the type of the case.
	Implicits map[*ast.CaseClause]*Var

	// PrintsFloat is where the package first writes a float or a complex
	// number with print or println, and source.NoPos when it writes none:
	// a program with such a package needs the package internal/strconv,
	// which formats the float (SPEC §4.4), whether a package imports it
	// or not.
	PrintsFloat source.Pos

	// WritesErrorJSON is where the package first calls the method Json of
	// an error (SPEC §9.8): a program that does has the package that
	// writes the text.
	WritesErrorJSON source.Pos

	// ErrorCalls has the calls of functions that can fail whose error is
	// one of their values, the last: the right side of "v, err := f()"
	// (SPEC §9.1). A call of such a function that is not here stands
	// under try, and its error leaves the function around it.
	ErrorCalls map[*ast.CallExpr]bool

	// Instances has, for every identifier that names a generic function
	// where it is given type arguments ("Max" in "Max[int]"), the instance
	// that the type arguments make (SPEC §5.3).
	Instances map[*ast.Ident]*Func

	// Routes has every route that the source names (SPEC §8.6): a route
	// literal, and an expression that names one function, method or tag
	// where a route is expected. Each is a constant of the type route.
	Routes map[ast.Expr]*SourceRoute

	// InitOrder lists the package-level variables that have an initial
	// value in the order in which they are initialized.
	InitOrder []*Initializer
}

func newInfo() *Info {
	return &Info{
		Types:  map[ast.Expr]TypeAndValue{},
		Defs:   map[*ast.Ident]Object{},
		Uses:   map[*ast.Ident]Object{},
		Scopes: map[ast.Node]*Scope{},

		Selections: map[*ast.SelectorExpr]*Selection{},
		SliceLits:  map[*ast.CompositeLit]*Array{},
		Implicits:  map[*ast.CaseClause]*Var{},
		Captures:   map[*ast.FuncLit][]*Var{},
		Instances:  map[*ast.Ident]*Func{},
		ErrorCalls: map[*ast.CallExpr]bool{},
		Routes:     map[ast.Expr]*SourceRoute{},
	}
}

// TypeOf returns the type of the expression e, or nil when the checker has
// none for it.
func (info *Info) TypeOf(e ast.Expr) Type {
	if tv, ok := info.Types[e]; ok {
		return tv.Type
	}
	if id, ok := e.(*ast.Ident); ok {
		if obj := info.ObjectOf(id); obj != nil {
			return obj.Type()
		}
	}
	return nil
}

// ObjectOf returns the object that id declares or uses, or nil.
func (info *Info) ObjectOf(id *ast.Ident) Object {
	if obj := info.Defs[id]; obj != nil {
		return obj
	}
	return info.Uses[id]
}

// A declInfo describes the declaration of a package-level object.
type declInfo struct {
	file      *Scope        // the scope of the file with the declaration
	lhs       []*Var        // the variables of "a, b = f()", else nil
	typ       ast.Expr      // the type written in the declaration, or nil
	init      ast.Expr      // the initial value, or nil
	inherited bool          // the constant repeats the expression of the one before
	tdecl     *ast.TypeSpec // the declaration of a type, or nil
	fdecl     *ast.FuncDecl // the declaration of a function, or nil

	// directives holds the //vare: directives above the declaration.
	directives []*ast.Directive

	// deps holds the package-level objects that the initial value or the
	// body uses: the order of initialization comes from them.
	deps map[Object]bool
}

func (d *declInfo) addDep(obj Object) {
	if d.deps == nil {
		d.deps = map[Object]bool{}
	}
	d.deps[obj] = true
}

// An exprInfo is what is known about an expression that has no type yet:
// an untyped constant, or a value built from one.
type exprInfo struct {
	isLhs bool // the expression is the left side of a shift whose count is not a constant
	mode  operandMode
	typ   *Basic
	val   constant.Value // the value, or nil when it is not a constant
}

// A context is where in the source the checker is.
type context struct {
	decl   *declInfo      // the package-level declaration being checked, or nil
	scope  *Scope         // the scope in which names are looked up
	pos    source.Pos     // when valid, names are looked up as if used here
	iota   constant.Value // the value of iota in a constant declaration, or nil
	errpos source.Pos     // when valid, where the mistakes of a repeated constant expression are reported
	sig    *Signature     // the function whose body is being checked, or nil

	// generic says that the body being checked is that of a generic
	// function, of a method of a generic type, or of a function literal
	// in one: a copy of it (SPEC §5.3).
	generic bool
}

// A Checker checks one package.
type Checker struct {
	conf  *Config
	set   *source.Set
	diags *source.Diagnostics
	pkg   *Package
	info  *Info
	files []*ast.File
	reach []*Package // the package and what it imports, also through others: where a route finds its steps (route.go)

	takesAddr bool // the argument of unsafe.FuncAddr is being checked: a function with //vare:export may be named

	objMap  map[Object]*declInfo // the package-level objects
	objList []Object             // the same, in the order of the source
	objPath []Object             // the objects being resolved, outermost first

	untyped map[ast.Expr]exprInfo // the expressions without a type yet
	delayed []func()              // what is checked after the declarations

	labels          *labelScope             // the labels of the function being checked
	hasCall         bool                    // the expression being checked calls a function
	isPanic         map[*ast.CallExpr]bool  // the calls of the builtin panic
	lits            map[*Scope]*ast.FuncLit // for the scope of a function literal, the literal
	defaultOf       *Func                   // the function whose default values are being checked, or nil
	defaultCalls    map[*Func][]*Func       // for a function, the functions that its default values call without all their arguments
	defaultFuncs    []*Func                 // the functions with default values, in the order of the source
	methodList      []*Func                 // the methods declared in the package, in the order of the source
	methodsResolved bool                    // resolveMethods has run
	imports         []importUse             // the import declarations of the files
	returning       []ast.Expr              // the results of the return statement being checked
	appendDst       ast.Expr                // the left side of "a = append(a, x)" while its right side is checked
	single          bool                    // the assignment being checked has one place and one value
	errorTaken      map[*ast.CallExpr]int   // for the call on the right of an assignment: how many places stand on the left (cant.go)
	tried           map[*ast.CallExpr]bool  // the calls that are the operand of a try, until they are checked
	inst            *instCtx                // the instance of a generic function or type whose copy is being checked, or nil

	context
}

// A Result is a checked package with what was found out about its trees.
type Result struct {
	Pkg  *Package
	Info *Info

	// Sizes is the data layout of the target used to check the package.
	Sizes Sizes

	files []*ast.File
}

// Files returns the syntax trees that were checked, in the order given.
func (r *Result) Files() []*ast.File { return r.files }

// Check resolves the names and checks the types of the files of one
// package that imports nothing. The files must come from set. Mistakes are
// added to diags; the result is as complete as the checker could make it.
func Check(files []*ast.File, set *source.Set, diags *source.Diagnostics) *Result {
	return (&Config{}).Check(files, set, diags)
}

// Check resolves the names and checks the types of the files of one
// package, which may import the packages of the configuration. The files
// must come from set. Mistakes are added to diags; the result is as
// complete as the checker could make it.
func (conf *Config) Check(files []*ast.File, set *source.Set, diags *source.Diagnostics) *Result {
	name := conf.Name
	if name == "" && len(files) > 0 && files[0].Name != nil {
		name = files[0].Name.Name
	}
	if name == "" {
		name = "_"
	}
	path := conf.Path
	if path == "" {
		path = name
	}
	check := &Checker{
		conf:    conf,
		set:     set,
		diags:   diags,
		pkg:     NewPackage(path, name),
		info:    newInfo(),
		files:   files,
		objMap:  map[Object]*declInfo{},
		untyped: map[ast.Expr]exprInfo{},
		isPanic: map[*ast.CallExpr]bool{},

		defaultCalls: map[*Func][]*Func{},
		lits:         map[*Scope]*ast.FuncLit{},
	}
	check.pkg.std = conf.Std
	check.packageDirectives()
	check.cDirectives()
	check.pkg.branches = callsBranch(files)
	if conf.Std && path == SimdPath {
		declareVectors(check.pkg)
	}
	check.collectObjects()
	check.importConflicts()
	check.packageObjects()
	check.embedDeclarations()
	check.processDelayed()
	check.defaultCycles()
	check.initOrder()
	check.recordUntyped()
	check.unusedImports()
	return &Result{Pkg: check.pkg, Info: check.info, Sizes: conf.Sizes, files: files}
}

// later runs f after the declarations of the package are resolved.
func (check *Checker) later(f func()) {
	check.delayed = append(check.delayed, f)
}

func (check *Checker) processDelayed() {
	// A delayed function may delay others.
	for i := 0; i < len(check.delayed); i++ {
		check.delayed[i]()
	}
	check.delayed = nil
}

// ----------------------------------------------------------------------------
// Diagnostics

// qualifier leaves out the name of the package being checked: in a message
// its types are written as its source writes them.
func (check *Checker) qualifier(pkg *Package) string {
	if pkg == check.pkg {
		return ""
	}
	return pkg.name
}

func (check *Checker) typeString(t Type) string {
	return TypeString(t, check.qualifier)
}

// sprintf is fmt.Sprintf for messages: an operand, a type, an expression
// and an object are written as a message shows them.
func (check *Checker) sprintf(format string, args ...any) string {
	for i, arg := range args {
		switch a := arg.(type) {
		case nil:
			args[i] = "<nil>"
		case *operand:
			args[i] = check.operandString(a)
		case operand:
			panic("types: an operand is passed by pointer")
		case ast.Expr:
			args[i] = ExprString(a)
		case Type:
			args[i] = check.typeString(a)
		case Object:
			args[i] = a.Name()
		case constant.Value:
			args[i] = a.String()
		}
	}
	return fmt.Sprintf(format, args...)
}

// errorf reports a mistake at pos. Inside a repeated constant expression
// the position is the one of the constant that repeats it.
func (check *Checker) errorf(pos source.Pos, format string, args ...any) {
	if check.errpos.IsValid() {
		pos = check.errpos
	}
	msg := check.sprintf(format, args...)
	if check.inst != nil {
		// Inside an instance of a generic function (SPEC §5.3): the
		// same mistake is shown once, with the instance that has it
		// and where that one is used.
		key := instDiag{pos, msg}
		if check.inst.reported[key] {
			return
		}
		check.inst.reported[key] = true
		msg += check.instanceNote()
	}
	check.diags.Add(pos, "%s", msg)
}

// skip passes over a piece of the program that a later step checks. It
// only marks the variables that the piece names as used, so that what is
// not checked yet does not make a variable "declared and not used".
func (check *Checker) skip(node ast.Node) {
	if node == nil || check.scope == nil {
		return
	}
	ast.Inspect(node, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			if _, obj := check.scope.LookupParent(id.Name, id.Pos()); obj != nil {
				if v, isVar := obj.(*Var); isVar {
					v.used = true
				}
			}
		}
		return true
	})
}

// notYet reports the use of something that a later step of
// docs/IMPLEMENTATION.md implements.
func (check *Checker) notYet(pos source.Pos, what, step string) {
	check.errorf(pos, "%s: not implemented yet (step %s)", what, step)
}

// invalidOp starts the message of an operation that its operands do not
// allow.
const invalidOp = "invalid operation: "

// ----------------------------------------------------------------------------
// Recording

func (check *Checker) recordTypeAndValue(x ast.Expr, mode operandMode, typ Type, val constant.Value) {
	if mode == invalid {
		return // omit
	}
	if mode != constant_ {
		val = nil
	}
	check.info.Types[x] = TypeAndValue{mode, typ, val}
}

func (check *Checker) recordDef(id *ast.Ident, obj Object) {
	check.info.Defs[id] = obj
}

func (check *Checker) recordUse(id *ast.Ident, obj Object) {
	check.info.Uses[id] = obj
}

func (check *Checker) recordScope(node ast.Node, scope *Scope) {
	check.info.Scopes[node] = scope
}

// rememberUntyped notes an expression whose type is not final yet.
func (check *Checker) rememberUntyped(e ast.Expr, lhs bool, mode operandMode, typ *Basic, val constant.Value) {
	check.untyped[e] = exprInfo{lhs, mode, typ, val}
}

// recordUntyped records the expressions that kept an untyped type to the
// end, such as the value of "const c = 1".
func (check *Checker) recordUntyped() {
	for x, info := range check.untyped {
		check.recordTypeAndValue(x, info.mode, info.typ, info.val)
	}
	check.untyped = nil
}

// sizeof returns the size in bits of the integer type t.
func (check *Checker) bitsOf(t *Basic) uint {
	switch t.kind {
	case Int8, Uint8:
		return 8
	case Int16, Uint16:
		return 16
	case Int32, Uint32:
		return 32
	case Int64, Uint64:
		return 64
	case Int, Uint, Uintptr:
		return uint(check.conf.Sizes.Word() * 8)
	}
	return 0
}
