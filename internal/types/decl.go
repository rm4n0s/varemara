package types

import (
	"go/constant"
	"strings"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/token"
)

// declare puts obj into scope under the name of ident and records the
// definition. A name that the scope has already is a mistake. pos is where
// the name starts to be visible in a function; NoPos means everywhere.
func (check *Checker) declare(scope *Scope, ident *ast.Ident, obj Object, pos source.Pos) {
	// "_" declares nothing, and may be declared any number of times.
	if obj.Name() != "_" {
		if alt := scope.typeParam(obj.Name()); alt != nil {
			check.errorf(obj.Pos(), "%s redeclared in this block (the other declaration is at %s)", obj.Name(), check.posString(alt.Pos()))
			return
		}
		if alt := scope.Insert(obj); alt != nil {
			check.errorf(obj.Pos(), "%s redeclared in this block (the other declaration is at %s)", obj.Name(), check.posString(alt.Pos()))
			return
		}
		obj.setScopePos(pos)
	}
	if ident != nil {
		check.recordDef(ident, obj)
	}
}

// posString writes pos as "file:line:col", or says that the object is
// predeclared.
func (check *Checker) posString(pos source.Pos) string {
	if !pos.IsValid() {
		return "the universe"
	}
	return check.set.Position(pos).String()
}

// collectInit takes a function init of the package (SPEC §6). A package
// may have several, and the program cannot name one: the name is declared
// in no scope, and the function is checked like the others.
func (check *Checker) collectInit(obj *Func, info *declInfo) {
	d := info.fdecl
	obj.parent = check.pkg.scope
	check.recordDef(d.Name, obj)
	switch {
	case d.TypeParams != nil:
		check.errorf(d.Name.Pos(), "func init must have no type parameters")
		return
	case d.Body == nil:
		check.errorf(d.Name.Pos(), "func init must have a body")
		return
	case d.Type.Params != nil && len(d.Type.Params.List) > 0 || d.Type.Results != nil:
		check.errorf(d.Name.Pos(), "func init must have no arguments and no return values")
	case d.Type.Cant != nil:
		check.errorf(d.Name.Pos(), "func init cannot have cant: what fails in it is handled in it")
	}
	// The program calls it at its start and from nowhere else: no directive
	// that says who else calls it.
	for _, name := range []string{"export", "extern", "variadic", "import", "caller", "startup", "panic", "noreturn", "stack"} {
		if dir := directive(info.directives, name); dir != nil {
			check.errorf(d.Name.Pos(), "func init cannot have //vare:%s", name)
			return
		}
	}
	check.pkg.inits = append(check.pkg.inits, obj)
	check.objMap[obj] = info
	check.objList = append(check.objList, obj)
}

// declarePkgObj declares a package-level object and remembers its
// declaration.
func (check *Checker) declarePkgObj(ident *ast.Ident, obj Object, d *declInfo) {
	if ident.Name == "init" {
		// The name is of the functions init alone, as in Go.
		check.errorf(ident.Pos(), "cannot declare init - must be func")
		return
	}
	check.declare(check.pkg.scope, ident, obj, source.NoPos)
	check.objMap[obj] = d
	check.objList = append(check.objList, obj)
}

// collectObjects declares the package-level objects of all files, without
// resolving them: the order of the source does not matter.
func (check *Checker) collectObjects() {
	pkg := check.pkg
	for _, file := range check.files {
		if file.Name != nil {
			check.recordDef(file.Name, nil)
			if file.Name.Name != pkg.name && file.Name.Name != "_" {
				// The files of the outer test package are a package
				// of their own (SPEC §15): a test file that is left
				// here has neither of the two names.
				if strings.HasSuffix(check.set.Position(file.FileStart).File, "_test.vare") {
					check.errorf(file.Name.Pos(), "package %s; expected package %s or %s_test", file.Name.Name, pkg.name, pkg.name)
				} else {
					check.errorf(file.Name.Pos(), "package %s; expected package %s", file.Name.Name, pkg.name)
				}
			}
		}
		fileScope := NewScope(pkg.scope, file.FileStart, file.FileEnd, "file")
		check.recordScope(file, fileScope)

		for _, decl := range file.Decls {
			switch d := decl.(type) {
			case *ast.BadDecl:
				// The parser reported it.
			case *ast.GenDecl:
				check.collectGenDecl(fileScope, d)
			case *ast.FuncDecl:
				check.collectFuncDecl(fileScope, d)
			}
		}
	}
}

func (check *Checker) collectGenDecl(fileScope *Scope, d *ast.GenDecl) {
	pkg := check.pkg
	var last *ast.ValueSpec // the last constant with a type or a value
	for index, spec := range d.Specs {
		// The directives of a declaration without parentheses stand on
		// the declaration; in a group each spec has its own.
		directives := d.Directives
		switch s := spec.(type) {
		case *ast.ValueSpec:
			directives = append(directives[:len(directives):len(directives)], s.Directives...)
		case *ast.TypeSpec:
			directives = append(directives[:len(directives):len(directives)], s.Directives...)
		}

		switch s := spec.(type) {
		case *ast.ImportSpec:
			check.importDecl(fileScope, s)

		case *ast.ValueSpec:
			switch d.Tok {
			case token.Const:
				// A constant without a type and a value repeats the
				// expressions of the one before.
				inherited := true
				switch {
				case s.Type != nil || len(s.Values) > 0:
					last = s
					inherited = false
				case last == nil:
					last = new(ast.ValueSpec) // the parser reported it
				}
				for i, name := range s.Names {
					obj := NewConst(name.Pos(), pkg, name.Name, nil, constant.MakeInt64(int64(index)))
					var init ast.Expr
					if i < len(last.Values) {
						init = last.Values[i]
					}
					check.declarePkgObj(name, obj, &declInfo{file: fileScope, typ: last.Type, init: init, inherited: inherited, directives: directives})
				}
				check.arityMatch(s, last)

			case token.Var:
				lhs := make([]*Var, len(s.Names))
				// With one value for several names, all the variables
				// share one declaration: "var a, b = f()".
				var d1 *declInfo
				if len(s.Values) == 1 && len(s.Names) > 1 {
					d1 = &declInfo{file: fileScope, lhs: lhs, typ: s.Type, init: s.Values[0], directives: directives}
				}
				for i, name := range s.Names {
					obj := NewVar(name.Pos(), pkg, name.Name, nil)
					lhs[i] = obj
					di := d1
					if di == nil {
						var init ast.Expr
						if i < len(s.Values) {
							init = s.Values[i]
						}
						di = &declInfo{file: fileScope, typ: s.Type, init: init, directives: directives}
					}
					check.declarePkgObj(name, obj, di)
				}
				check.arityMatch(s, nil)
			}

		case *ast.TypeSpec:
			obj := NewTypeName(s.Name.Pos(), pkg, s.Name.Name, nil)
			check.declarePkgObj(s.Name, obj, &declInfo{file: fileScope, tdecl: s, directives: directives})
		}
	}
}

func (check *Checker) collectFuncDecl(fileScope *Scope, d *ast.FuncDecl) {
	obj := NewFunc(d.Name.Pos(), check.pkg, d.Name.Name, nil)
	obj.hasBody = d.Body != nil
	info := &declInfo{file: fileScope, fdecl: d, directives: d.Directives}
	if d.Recv == nil && d.Name.Name == "init" {
		check.collectInit(obj, info)
		return
	}
	if d.Recv != nil {
		// A method is not a name of the package: it is resolved like one,
		// and then belongs to the type of its receiver (SPEC §6).
		check.recordDef(d.Name, obj)
		check.objMap[obj] = info
		check.objList = append(check.objList, obj)
		check.methodList = append(check.methodList, obj)
		return
	}
	check.declarePkgObj(d.Name, obj, info)
}

// arityMatch checks that a const or var declaration has as many values as
// names. For a constant that repeats the one before, init is that one.
func (check *Checker) arityMatch(s, init *ast.ValueSpec) {
	l := len(s.Names)
	r := len(s.Values)
	if init != nil {
		r = len(init.Values)
	}
	switch {
	case init == nil && r == 0:
		// A variable without a value: the parser asked for a type.
	case l < r:
		if l < len(s.Values) {
			n := s.Values[l]
			check.errorf(n.Pos(), "extra init expr %s", n)
		} else {
			check.errorf(s.Pos(), "extra init expr at %s", check.posString(init.Values[l].Pos()))
		}
	case l > r && (init != nil || r != 1):
		n := s.Names[r]
		check.errorf(n.Pos(), "missing init expr for %s", n.Name)
	}
}

// packageObjects resolves every package-level object. Types come first, so
// that a mistake in a type is reported where the type is declared.
func (check *Checker) packageObjects() {
	for _, obj := range check.objList {
		if _, ok := obj.(*TypeName); ok {
			check.objDecl(obj)
		}
	}
	for _, obj := range check.objList {
		check.objDecl(obj)
	}
	for _, obj := range check.objList {
		if tn, ok := obj.(*TypeName); ok && !tn.alias {
			if named, ok := tn.typ.(*Named); ok {
				check.validType(named, nil)
			}
		}
	}
	check.sameVariadic()
}

// objDecl resolves the declaration of obj unless that was done before. An
// object that is being resolved already is the end of a cycle.
func (check *Checker) objDecl(obj Object) {
	switch obj.color() {
	case black:
		return
	case white:
		// A variable that got its type with another one: "var a, b = f()".
		if obj.Type() != nil {
			obj.setColor(black)
			return
		}
	default:
		// The object is on the path: a cycle.
		switch obj := obj.(type) {
		case *Const:
			if !check.validCycle(obj) || obj.typ == nil {
				obj.typ = Typ[Invalid]
			}
		case *Var:
			if !check.validCycle(obj) || obj.typ == nil {
				obj.typ = Typ[Invalid]
			}
		case *TypeName:
			if !check.validCycle(obj) {
				obj.typ = Typ[Invalid]
			}
		case *Func:
			// A function that uses itself is fine; its type is known when
			// it is needed, or the use is reported there.
			check.validCycle(obj)
		}
		return
	}

	d := check.objMap[obj]
	if d == nil {
		// Not an object of this package's top level: it has its type
		// already or gets it from its declaration statement.
		return
	}

	obj.setColor(grey + color(len(check.objPath)))
	check.objPath = append(check.objPath, obj)
	saved := check.context
	check.context = context{decl: d, scope: d.file}
	defer func() {
		check.context = saved
		check.objPath = check.objPath[:len(check.objPath)-1]
		obj.setColor(black)
	}()

	switch obj := obj.(type) {
	case *Const:
		check.onlyStruct(d.directives, obj.Pos())
		check.onlyFunc(d.directives, obj.Pos())
		check.constDecl(obj, d.typ, d.init, d.inherited)
	case *Var:
		check.onlyStruct(d.directives, obj.Pos())
		check.onlyFunc(d.directives, obj.Pos())
		check.varDecl(obj, d.lhs, d.typ, d.init)
		if dir := directive(d.directives, "extern"); dir != nil {
			check.externVar(obj, d, dir)
		}
	case *TypeName:
		check.onlyFunc(d.directives, obj.Pos())
		check.typeDecl(obj, d)
	case *Func:
		check.onlyStruct(d.directives, obj.Pos())
		check.funcDecl(obj, d)
	}
}

// validCycle looks at the cycle of objects that ends with obj, which is on
// the path, and reports whether it is allowed. A cycle of constants and
// variables only is left to the check of the initialization order; a cycle
// of types needs a type definition in it, which the check for recursive
// types then looks at.
func (check *Checker) validCycle(obj Object) bool {
	start := int(obj.color() - grey)
	cycle := check.objPath[start:]
	nval := 0 // constants and variables in the cycle
	ndef := 0 // type definitions in the cycle
	for _, o := range cycle {
		switch o := o.(type) {
		case *Const, *Var:
			nval++
		case *TypeName:
			if !o.alias {
				ndef++
			}
		}
	}
	if nval == len(cycle) {
		return true
	}
	if nval == 0 && ndef > 0 {
		return true
	}
	check.cycleError(cycle)
	return false
}

// firstInSrc returns the index of the object of path that comes first in
// the source.
func firstInSrc(path []Object) int {
	first, pos := 0, path[0].Pos()
	for i, o := range path[1:] {
		if o.Pos() < pos {
			first, pos = i+1, o.Pos()
		}
	}
	return first
}

// cycleError reports a cycle of declarations, starting with the object
// that comes first in the source.
func (check *Checker) cycleError(cycle []Object) {
	start := firstInSrc(cycle)
	obj := cycle[start]
	isType := true // every object of the cycle is a type
	for _, o := range cycle {
		if _, ok := o.(*TypeName); !ok {
			isType = false
		}
	}
	what := "invalid cycle in declaration"
	if isType {
		what = "invalid recursive type"
	}
	if len(cycle) == 1 {
		check.errorf(obj.Pos(), "%s: %s refers to itself", what, obj.Name())
		return
	}
	var refs []string
	for i := range cycle {
		from := cycle[(start+i)%len(cycle)]
		to := cycle[(start+i+1)%len(cycle)]
		refs = append(refs, from.Name()+" refers to "+to.Name())
	}
	sep := " of "
	if isType {
		sep = " "
	}
	check.errorf(obj.Pos(), "%s%s%s: %s", what, sep, obj.Name(), strings.Join(refs, ", "))
}

// validType reports a type that contains itself by value: such a type
// would have no size (SPEC §5). path holds the named types that lead to t.
func (check *Checker) validType(t Type, path []*Named) bool {
	switch t := t.(type) {
	case *Array:
		return check.validType(t.elem, path)
	case *Struct:
		for _, f := range t.fields {
			if !check.validType(f.typ, path) {
				return false
			}
		}
	case *Named:
		if t.obj.pkg != check.pkg {
			return true // a type of another package was checked there
		}
		switch t.valid {
		case typeValid:
			return true
		case typeInvalid:
			return false
		}
		for i, p := range path {
			if p == t {
				cycle := make([]Object, 0, len(path)-i)
				for _, n := range path[i:] {
					cycle = append(cycle, n.obj)
				}
				check.cycleError(cycle)
				for _, n := range path[i:] {
					n.valid = typeInvalid
					n.underlying = Typ[Invalid]
				}
				return false
			}
		}
		if !check.validType(t.rhs, append(path, t)) {
			return false
		}
		t.valid = typeValid
	}
	return true
}

// constDecl resolves the declaration of a constant.
func (check *Checker) constDecl(obj *Const, typ, init ast.Expr, inherited bool) {
	// The value of iota is the index of the constant in its group, which
	// collectObjects left in obj.val.
	check.iota = obj.val
	defer func() { check.iota = nil; check.errpos = source.NoPos }()

	obj.val = constant.MakeUnknown() // a value under all circumstances

	if typ != nil {
		t := check.typ(typ)
		if !isConstType(t) {
			if isValid(t.Underlying()) {
				check.errorf(typ.Pos(), "invalid constant type %s", t)
			}
			obj.typ = Typ[Invalid]
			return
		}
		obj.typ = t
	}

	var x operand
	if init != nil {
		if inherited {
			// The expression stands at the constant before: its mistakes
			// are reported at this one.
			check.errpos = obj.pos
		}
		check.expr(&x, init)
	}
	check.initConst(obj, &x)
}

// initConst gives the constant lhs the value of x.
func (check *Checker) initConst(lhs *Const, x *operand) {
	if x.mode == invalid || !isValid(x.typ) || lhs.typ != nil && !isValid(lhs.typ) {
		if lhs.typ == nil {
			lhs.typ = Typ[Invalid]
		}
		return
	}
	if x.mode != constant_ {
		check.errorf(x.Pos(), "%s is not constant", x)
		if lhs.typ == nil {
			lhs.typ = Typ[Invalid]
		}
		return
	}
	if lhs.typ == nil {
		lhs.typ = x.typ
	}
	check.assignment(x, lhs.typ, "constant declaration")
	if x.mode == invalid {
		return
	}
	lhs.val = x.val
}

// varDecl resolves the declaration of a package-level variable. lhs is not
// nil when several variables share one value.
func (check *Checker) varDecl(obj *Var, lhs []*Var, typ, init ast.Expr) {
	if typ != nil {
		obj.typ = check.varType(typ)
	}
	if init == nil {
		if typ == nil {
			obj.typ = Typ[Invalid] // the parser or arityMatch reported it
		}
		return
	}
	if lhs == nil {
		// One variable and one value. A call may have the wrong number of
		// results: that is said as a mismatch of the assignment.
		if isCall([]ast.Expr{init}) {
			check.takeError(init, 1)
			values := check.multiExpr(init)
			if len(values) != 1 {
				check.assignError([]ast.Expr{init}, 1, len(values))
				if obj.typ == nil {
					obj.typ = Typ[Invalid]
				}
				return
			}
			check.initVar(obj, values[0], "variable declaration")
			return
		}
		var x operand
		check.exprFor(&x, init, obj.typ) // a route of one step, where a route is declared
		check.initVar(obj, &x, "variable declaration")
		return
	}

	// Several variables and one value: a call with several results. All
	// the variables get their types here.
	if typ != nil {
		for _, v := range lhs {
			v.typ = obj.typ
		}
	}
	check.initVars(lhs, []ast.Expr{init}, nil)
}

// initVar gives the variable lhs the value of x. A variable without a
// declared type takes the type of x.
func (check *Checker) initVar(lhs *Var, x *operand, context string) {
	check.noIfaceTag(x) // no value, and no type for the variable
	if x.mode == invalid || !isValid(x.typ) || lhs.typ != nil && !isValid(lhs.typ) {
		if lhs.typ == nil {
			lhs.typ = Typ[Invalid]
		}
		x.mode = invalid
		return
	}
	if lhs.typ == nil {
		typ := x.typ
		if isUntyped(typ) {
			if x.isNil() {
				check.errorf(x.Pos(), "use of untyped nil in %s", context)
				lhs.typ = Typ[Invalid]
				x.mode = invalid
				return
			}
			typ = Default(typ)
		}
		lhs.typ = typ
	}
	if check.sig != nil && context != "return statement" && asserted(x) && HoldsError(lhs.typ) {
		// "err, ok := v.(error)" looks at the error of the interface, as
		// the variable of a type switch does, and so does a declaration
		// that names the type: "var err error = v.(error)".
		lhs.lent = lentAssertion
		return
	}
	check.assignment(x, lhs.typ, context)
}

// typeDecl resolves the declaration of a type.
func (check *Checker) typeDecl(obj *TypeName, d *declInfo) {
	tdecl := d.tdecl
	union := directive(d.directives, "union")
	if union != nil && (tdecl.TypeParams != nil || tdecl.Assign.IsValid()) {
		check.errorf(tdecl.Name.Pos(), "//vare:union requires a non-generic struct definition")
	}
	if tdecl.TypeParams != nil {
		check.genericTypeDecl(obj, d)
		return
	}

	if tdecl.Assign.IsValid() {
		// An alias: another name of the type on the right.
		obj.alias = true
		obj.typ = Typ[Invalid] // while the right side is resolved
		obj.typ = check.typ(tdecl.Type)
		return
	}

	named := NewNamed(obj, nil)
	obj.typ = named // the name can be used before its type is complete
	rhs := check.typ(tdecl.Type)
	named.rhs = rhs
	if union != nil {
		check.unionDecl(obj, rhs, union, directive(d.directives, "packed") != nil)
		return
	}
	for _, dir := range d.directives {
		if dir.Name != "packed" {
			continue
		}
		// At the name, the place that the directive is about.
		if dir.Args != "" {
			check.errorf(tdecl.Name.Pos(), "//vare:packed takes no argument (found %q)", dir.Args)
		}
		if s, ok := rhs.(*Struct); ok {
			s.packed = true
		} else if isValid(rhs) {
			check.errorf(tdecl.Name.Pos(), "//vare:packed is for a struct type")
		}
	}
}

// onlyStruct reports struct layout directives on declarations that cannot use them.
func (check *Checker) onlyStruct(list []*ast.Directive, pos source.Pos) {
	if directive(list, "packed") != nil {
		check.errorf(pos, "//vare:packed is for a struct type")
	}
	if directive(list, "union") != nil {
		check.errorf(pos, "//vare:union is for a struct type")
	}
}

// onlyFunc reports the directives that say something of a function,
// //vare:cpu and //vare:variadic, above a declaration that is none: they
// would be lost here.
func (check *Checker) onlyFunc(list []*ast.Directive, pos source.Pos) {
	if directive(list, "cpu") != nil {
		check.errorf(pos, "//vare:cpu is for a function or a method")
	}
	if directive(list, "variadic") != nil {
		check.errorf(pos, "//vare:variadic is for a function with //vare:extern")
	}
}

// funcDecl resolves the signature of a function. Its body is checked after
// all declarations, in step 2.3.
func (check *Checker) funcDecl(obj *Func, d *declInfo) {
	fdecl := d.fdecl
	if dir := directive(d.directives, "cpu"); dir != nil {
		check.cpuDecl(fdecl, dir)
	}
	if fdecl.TypeParams != nil {
		if directive(d.directives, "export") != nil {
			check.errorf(fdecl.Name.Pos(), "the generic function %s cannot have //vare:export: C knows no type parameters", obj.name)
		}
		check.genericDecl(obj, d)
		return
	}
	if check.genericReceiver(obj, d) {
		return // a method of a generic type: checked for each instance of the type
	}
	sig := check.funcType(fdecl.Recv, fdecl.Type)
	obj.tags = check.newTags(fdecl.Type.Cant, obj.pkg, stepName(fdecl), nil)
	obj.grows = check.newOutcomes(fdecl.Type.Grows, obj.pkg, stepName(fdecl), nil, obj.tags)
	check.ownTags(sig, obj.tags, obj.grows)
	obj.typ = sig
	check.defaultValues(obj, sig)
	if fdecl.Recv != nil {
		check.addMethod(obj, fdecl, sig)
	}
	if fdecl.Body != nil {
		// The body is checked when every declaration has its type.
		check.later(func() {
			check.funcBody(d, sig, fdecl.Body)
			check.unusedTags(sig)
		})
	}
	dir, imported := directive(d.directives, "extern"), directive(d.directives, "import")
	switch {
	case dir != nil && imported != nil:
		check.errorf(fdecl.Name.Pos(), "the function %s has //vare:extern and //vare:import: it comes from one place", obj.name)
	case dir != nil:
		check.externDecl(obj, fdecl, sig, dir)
	case imported != nil:
		check.importedDecl(obj, fdecl, sig, imported)
	case fdecl.Body == nil:
		check.errorf(fdecl.Name.Pos(), "missing function body (a function without a body needs //vare:extern)")
	}
	if obj.extern == "" && fdecl.Body != nil && directive(d.directives, "variadic") != nil {
		check.errorf(fdecl.Name.Pos(), "the function %s has //vare:variadic and no //vare:extern: it is for a function of C", obj.name)
	}
	if dir := directive(d.directives, "export"); dir != nil {
		if obj.extern != "" {
			name := "extern"
			if imported != nil {
				name = "import"
			}
			check.errorf(fdecl.Name.Pos(), "the function %s has //vare:%s and //vare:export: it is written in one place", obj.name, name)
		} else {
			check.exportDecl(obj, fdecl, sig, dir)
		}
	}
	if dir := directive(d.directives, "caller"); dir != nil {
		check.callerDecl(obj, fdecl, dir)
	}
	if dir := directive(d.directives, "startup"); dir != nil {
		check.startupDecl(obj, fdecl, dir)
	}
	if dir := directive(d.directives, "panic"); dir != nil {
		check.handlerDecl(obj, fdecl, sig, dir)
	}
	if dir := directive(d.directives, "noreturn"); dir != nil {
		check.noReturnDecl(obj, fdecl, sig, dir)
	}
	if dir := directive(d.directives, "stack"); dir != nil {
		check.stackDecl(obj, fdecl, dir)
	}
}

// addDeclDep notes that the declaration being checked uses the
// package-level object to.
func (check *Checker) addDeclDep(to Object) {
	from := check.decl
	if from == nil {
		return // not in a package-level declaration
	}
	if _, found := check.objMap[to]; !found {
		return // not a package-level object
	}
	from.addDep(to)
}
