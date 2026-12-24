package types

import (
	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/source"
)

// Generic types (SPEC §5.3). A type with type parameters is parsed and
// kept, with its methods. For every set of type arguments that the
// program uses it with, the checker makes a type of its own: a copy of
// the declaration with each type parameter as another name of its type
// argument. The methods of such a type are copies too: their signatures
// are made when the methods of the type are first asked for, and the body
// of a method is checked when the method is first used, or when a value
// of the type goes into an interface.

// A GenericType is the type of the name of a type with type parameters
// before it has its type arguments: "Stack" before "Stack[int]". No value
// has this type.
type GenericType struct {
	obj *TypeName
}

// Underlying returns the type itself.
func (g *GenericType) Underlying() Type { return g }

// String writes the type as a message shows it.
func (g *GenericType) String() string { return TypeString(g, nil) }

// Obj returns the name of the generic type.
func (g *GenericType) Obj() *TypeName { return g.obj }

// genericType is what a type with type parameters keeps for its
// instances.
type genericType struct {
	decl       *ast.TypeSpec
	info       *declInfo
	file       *Scope
	names      []*ast.Ident
	directives []*ast.Directive
	methods    []*genericMethod
	instances  []*Named
	reported   map[instDiag]bool
}

// A genericMethod is a method of a generic type as it was declared.
type genericMethod struct {
	decl  *ast.FuncDecl
	info  *declInfo
	file  *Scope
	tags  []*TagName // the tags after cant, for every instance of the method
	grows []*TagName // and those after grows
}

// A TypeInstance is what makes a named type an instance of a generic
// type.
type TypeInstance struct {
	Origin   *TypeName // the generic type
	TypeArgs []Type    // one for each type parameter

	ctx         *instCtx
	constraints []Type // the constraint of each type parameter, with the type arguments in place
	unfit       bool   // a type argument does not satisfy its constraint: the type is not made
}

// IsGeneric reports whether the name is the name of a type with type
// parameters.
func (t *TypeName) IsGeneric() bool { return t.generic != nil }

// Instances returns the instances of a generic type that the checker has
// made, in the order of their first use; nil for any other type.
func (t *TypeName) Instances() []*Named {
	if t.generic == nil {
		return nil
	}
	return t.generic.instances
}

// Instance returns what makes t an instance of a generic type, or nil for
// a type that is none.
func (t *Named) Instance() *TypeInstance { return t.inst }

// genericTypeDecl resolves the declaration of a type with type
// parameters: the names are kept, and nothing else of it is checked until
// it is used with type arguments (P31).
func (check *Checker) genericTypeDecl(obj *TypeName, d *declInfo) {
	tdecl := d.tdecl
	g := &genericType{decl: tdecl, info: d, file: d.file, directives: d.directives, reported: map[instDiag]bool{}}
	seen := map[string]bool{}
	for _, field := range tdecl.TypeParams.List {
		for _, name := range field.Names {
			switch {
			case name.Name == "_":
				check.errorf(name.Pos(), "a type parameter needs a name: _ cannot be given a type argument")
			case seen[name.Name]:
				check.errorf(name.Pos(), "%s redeclared in the type parameters of %s", name.Name, obj.name)
			}
			seen[name.Name] = true
			g.names = append(g.names, name)
		}
		if len(field.Names) == 0 {
			check.errorf(field.Pos(), "a type parameter needs a name before its constraint")
		}
	}
	if tdecl.Assign.IsValid() {
		check.errorf(tdecl.Assign, "a type with type parameters is no alias: write %s without =", obj.name)
	}
	obj.generic = g
	obj.typ = &GenericType{obj: obj}
	check.markImports(tdecl, d.file)
}

// markImports counts the packages that node names as used: a generic
// declaration is not checked where it stands, so a package that only it
// names would be "imported and not used".
func (check *Checker) markImports(node ast.Node, file *Scope) {
	if file == nil {
		return
	}
	ast.Inspect(node, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			if pn, isPkg := file.Lookup(id.Name).(*PkgName); isPkg {
				pn.used = true
			}
		}
		return true
	})
}

// genericReceiver looks at the receiver of the method declaration fdecl.
// When it names a generic type of this package, "(s *Stack[T])", the
// method is kept with that type and the result is true: it is checked for
// each instance of the type.
func (check *Checker) genericReceiver(obj *Func, d *declInfo) bool {
	fdecl := d.fdecl
	if fdecl.Recv == nil || len(fdecl.Recv.List) != 1 || fdecl.Recv.List[0].Type == nil {
		return false
	}
	base := unparenExpr(fdecl.Recv.List[0].Type)
	if star, ok := base.(*ast.StarExpr); ok {
		base = unparenExpr(star.X)
	}
	var name *ast.Ident
	var params []ast.Expr
	switch b := base.(type) {
	case *ast.Ident:
		name = b
	case *ast.IndexExpr:
		name, _ = unparenExpr(b.X).(*ast.Ident)
		params = b.Indices
	}
	if name == nil {
		// "(b box.Box[T])": a method belongs to the package of its type.
		sel, _ := base.(*ast.SelectorExpr)
		if idx, ok := base.(*ast.IndexExpr); ok {
			sel, _ = unparenExpr(idx.X).(*ast.SelectorExpr)
		}
		if sel == nil || d.file == nil {
			return false
		}
		id, _ := unparenExpr(sel.X).(*ast.Ident)
		if id == nil {
			return false
		}
		pn, _ := d.file.Lookup(id.Name).(*PkgName)
		if pn == nil || pn.imported == nil {
			return false
		}
		if other, _ := pn.imported.scope.Lookup(sel.Sel.Name).(*TypeName); other == nil || other.generic == nil || !other.Exported() {
			return false
		}
		obj.typ = Typ[Invalid]
		check.markImports(fdecl, d.file)
		check.errorf(fdecl.Recv.List[0].Pos(), "cannot define new methods on non-local type %s", ExprString(sel))
		return true
	}
	tn, _ := check.pkg.scope.Lookup(name.Name).(*TypeName)
	if tn == nil {
		return false
	}
	if tn.Type() == nil || tn.color() != black {
		check.objDecl(tn)
	}
	g := tn.generic
	if g == nil {
		return false
	}
	obj.typ = Typ[Invalid] // the method exists for the instances of the type only
	check.markImports(fdecl, d.file)

	if params == nil {
		check.errorf(name.Pos(), "cannot use the generic type %s without its type parameters: the receiver of a method of it is written (%s %s%s)", tn.name, receiverName(fdecl), tn.name, typeParamsString(g))
		return true
	}
	if len(params) != len(g.names) {
		check.errorf(name.Pos(), "the receiver names %d type parameters but %s has %d", len(params), tn.name, len(g.names))
		return true
	}
	seen := map[string]bool{}
	var names []*ast.Ident
	for _, p := range params {
		id, isName := unparenExpr(p).(*ast.Ident)
		switch {
		case !isName:
			check.errorf(p.Pos(), "the receiver of a method of %s names the type parameters: %s is no name", tn.name, ExprString(p))
			return true
		case id.Name != "_" && seen[id.Name]:
			check.errorf(id.Pos(), "%s stands twice in the type parameters of the receiver", id.Name)
			return true
		}
		seen[id.Name] = true
		names = append(names, id)
	}
	check.paramsAgain(fdecl, names)
	if fdecl.Body == nil {
		check.errorf(fdecl.Name.Pos(), "missing function body")
		return true
	}
	if directive(fdecl.Directives, "variadic") != nil {
		check.errorf(fdecl.Name.Pos(), "//vare:variadic is for a function without type parameters: a function of C has one type")
	}
	if fdecl.Name.Name == "_" {
		return true
	}
	for _, other := range g.methods {
		if other.decl.Name.Name == fdecl.Name.Name {
			check.errorf(fdecl.Name.Pos(), "method %s.%s already declared at %s", tn.name, fdecl.Name.Name, check.posString(other.decl.Name.Pos()))
			return true
		}
	}
	// The tags of the method belong to it, whatever the type arguments
	// of its type are.
	tags := check.newTags(fdecl.Type.Cant, obj.pkg, stepName(fdecl), nil)
	grows := check.newOutcomes(fdecl.Type.Grows, obj.pkg, stepName(fdecl), nil, tags)
	g.methods = append(g.methods, &genericMethod{decl: fdecl, info: d, file: d.file, tags: tags, grows: grows})
	return true
}

func receiverName(fdecl *ast.FuncDecl) string {
	if names := fdecl.Recv.List[0].Names; len(names) > 0 {
		return names[0].Name
	}
	return "x"
}

func typeParamsString(g *genericType) string {
	out := "["
	for i, n := range g.names {
		if i > 0 {
			out += ", "
		}
		out += n.Name
	}
	return out + "]"
}

// typeArgs checks the type arguments of "X[A, B]" for a generic type or
// function with n type parameters: each is a type that a value can have.
// It returns nil after a diagnostic.
func (check *Checker) typeArgs(list []ast.Expr) []Type {
	targs := make([]Type, len(list))
	ok := true
	for i, arg := range list {
		targs[i] = check.typ(arg)
		if iface, isIface := targs[i].Underlying().(*Interface); isIface && constraintOnly(iface) {
			// A constraint is no type of a value.
			check.errorf(arg.Pos(), "%s", check.constraintOnlyMessage(targs[i], iface))
			targs[i] = Typ[Invalid]
		}
		ok = ok && isValid(targs[i])
	}
	if !ok {
		return nil
	}
	return targs
}

// genericTypeOf returns the generic type that the expression e names, "T"
// or "pkg.T", or nil.
func (check *Checker) genericTypeOf(e ast.Expr) *TypeName {
	switch e := unparenExpr(e).(type) {
	case *ast.Ident:
		tn, _ := check.lookup(e).(*TypeName)
		if tn != nil && (tn.Type() == nil || tn.color() != black) {
			check.objDecl(tn)
		}
		if tn != nil && tn.generic != nil {
			return tn
		}
	case *ast.SelectorExpr:
		if id, ok := unparenExpr(e.X).(*ast.Ident); ok {
			if pn, isPkg := check.lookup(id).(*PkgName); isPkg && pn.imported != nil {
				if tn, _ := pn.imported.scope.Lookup(e.Sel.Name).(*TypeName); tn != nil && tn.generic != nil {
					return tn
				}
			}
		}
	}
	return nil
}

// instanceType checks "T[A, B]" where T names a generic type, and returns
// the type that it is: the invalid type after a diagnostic.
func (check *Checker) instanceType(e *ast.IndexExpr, tn *TypeName) Type {
	// The name is used, as any name.
	var x operand
	check.exprOrType(&x, e.X)
	if x.mode == invalid {
		check.use(e.Indices...)
		return Typ[Invalid]
	}
	g := tn.generic
	targs := check.typeArgs(e.Indices)
	if len(e.Indices) != len(g.names) {
		check.errorf(e.Lbrack, "got %d type arguments but %s has %d type parameters", len(e.Indices), tn.name, len(g.names))
		return Typ[Invalid]
	}
	if targs == nil {
		return Typ[Invalid]
	}
	named := check.typeInstance(tn, targs, e.Pos())
	if named == nil {
		return Typ[Invalid]
	}
	return named
}

// typeInstance returns the instance of the generic type tn with the type
// arguments given, which it makes at the first use. It returns nil after
// a diagnostic at pos.
func (check *Checker) typeInstance(tn *TypeName, targs []Type, pos source.Pos) *Named {
	g := tn.generic
	for _, n := range g.instances {
		same := true
		for i, t := range n.inst.TypeArgs {
			if !Identical(t, targs[i]) {
				same = false
				break
			}
		}
		if same {
			if n.inst.unfit {
				// Said again, where this use stands.
				check.fits(n, pos)
				return nil
			}
			return n
		}
	}
	depth := check.depth() + 1
	if depth > maxInstanceDepth {
		check.tooDeep(pos, tn.name)
		return nil
	}

	obj := NewTypeName(tn.pos, tn.pkg, tn.name, nil)
	obj.parent = tn.parent
	named := NewNamed(obj, nil)
	obj.col = black
	ctx := &instCtx{
		name:     func(qf Qualifier) string { return TypeString(named, qf) },
		usedAt:   pos,
		depth:    depth,
		outer:    check.inst,
		reported: g.reported,
	}
	named.inst = &TypeInstance{Origin: tn, TypeArgs: targs, ctx: ctx}
	g.instances = append(g.instances, named)

	c := check
	var d *declInfo
	if tn.pkg == check.pkg {
		d = g.info
	} else {
		c = check.sub(tn.pkg)
	}
	spec := ast.Clone(g.decl)
	scope := NewScope(g.file, spec.Pos(), spec.End(), "type parameters")
	for i, name := range g.names {
		if name.Name == "_" || scope.Lookup(name.Name) != nil {
			continue // reported at the declaration
		}
		alias := NewTypeName(name.Pos(), tn.pkg, name.Name, typeArg(targs[i]))
		alias.alias = true
		alias.tparam = true
		scope.Insert(alias)
	}

	c.inInstance(ctx, func() {
		saved := c.context
		c.context = context{decl: d, scope: scope}
		for _, field := range spec.TypeParams.List {
			constraint := c.constraintType(field.Type)
			for range field.Names {
				named.inst.constraints = append(named.inst.constraints, constraint)
			}
		}
		c.context = saved
	})
	// A type argument that does not fit is reported where the type is
	// written, at every use, and the type is not made: what it would be
	// made of could only repeat the message.
	if !check.fits(named, pos) {
		named.inst.unfit = true
		named.rhs = Typ[Invalid]
		return nil
	}
	c.inInstance(ctx, func() {
		saved := c.context
		c.context = context{decl: d, scope: scope}
		rhs := c.typ(spec.Type)
		named.rhs = rhs
		if st, ok := rhs.(*Struct); ok && directive(g.directives, "packed") != nil {
			st.packed = true
		}
		c.context = saved
	})

	// The methods of the instance: their signatures when somebody asks
	// for the methods, and at the end of this package at the latest.
	named.lazy = func() { c.instanceMethods(named) }
	check.later(func() {
		named.allMethods()
		c.inInstance(ctx, func() { c.validType(named, nil) })
		if c != check {
			c.processDelayed()
			c.recordUntyped()
			c.untyped = map[ast.Expr]exprInfo{}
		}
	})
	return named
}

// fits reports whether the type arguments of the instance named satisfy
// their constraints, and says at pos which one does not.
func (check *Checker) fits(named *Named, pos source.Pos) bool {
	ok := true
	for i, constraint := range named.inst.constraints {
		if i < len(named.inst.TypeArgs) && constraint != nil {
			ok = check.satisfies(pos, named.inst.TypeArgs[i], constraint) && ok
		}
	}
	return ok
}

// instanceMethods gives the instance named its methods: a copy of every
// method of the generic type, with the type parameters that its receiver
// names as other names of the type arguments. Only the signature is
// checked here.
func (check *Checker) instanceMethods(named *Named) {
	tn := named.inst.Origin
	g := tn.generic
	if tn.pkg == check.pkg {
		check.resolveMethods() // every method of the package stands with its type
	}
	for _, gm := range g.methods {
		decl := ast.Clone(gm.decl)
		scope := NewScope(gm.file, decl.Pos(), decl.End(), "type parameters")
		base := unparenExpr(decl.Recv.List[0].Type)
		if star, ok := base.(*ast.StarExpr); ok {
			base = unparenExpr(star.X)
		}
		if idx, ok := base.(*ast.IndexExpr); ok {
			for i, p := range idx.Indices {
				id, isName := unparenExpr(p).(*ast.Ident)
				if !isName || id.Name == "_" || i >= len(named.inst.TypeArgs) {
					continue
				}
				alias := NewTypeName(id.Pos(), tn.pkg, id.Name, typeArg(named.inst.TypeArgs[i]))
				alias.alias = true
				alias.tparam = true
				scope.Insert(alias)
			}
		}

		m := NewFunc(decl.Name.Pos(), tn.pkg, decl.Name.Name, nil)
		m.hasBody = true
		var d *declInfo
		if tn.pkg == check.pkg {
			d = gm.info
		}
		ctx := &instCtx{
			name:     func(qf Qualifier) string { return instanceName(m, qf) },
			usedAt:   named.inst.ctx.usedAt,
			depth:    named.inst.ctx.depth,
			outer:    named.inst.ctx.outer,
			reported: g.reported,
		}
		m.inst = &Instance{Recv: named, TypeArgs: named.inst.TypeArgs, Decl: decl, Info: check.info, ctx: ctx, file: scope, decl: d}
		check.inInstance(ctx, func() {
			saved, savedCall := check.context, check.hasCall
			check.context = context{decl: d, scope: scope}
			sig := check.funcType(decl.Recv, decl.Type)
			check.ownTags(sig, gm.tags, gm.grows)
			m.tags = gm.tags
			m.grows = gm.grows
			m.typ = sig
			m.col = black
			check.defaultValues(m, sig)
			check.context, check.hasCall = saved, savedCall
		})
		named.methods = append(named.methods, m)

		// A field keeps its name for itself.
		if st, ok := named.Underlying().(*Struct); ok {
			for _, f := range st.fields {
				if f.name == m.name {
					key := instDiag{decl.Name.Pos(), "field"}
					if !g.reported[key] {
						g.reported[key] = true
						check.errorf(decl.Name.Pos(), "field and method with the same name %s (the field is declared at %s)", m.name, check.posString(f.pos))
					}
				}
			}
		}
	}
}

// useMethod notes that the method m is used at pos. For a method of an
// instance of a generic type that starts the check of its body, once:
// what is wrong in the body is said with this first use.
func (check *Checker) useMethod(m *Func, pos source.Pos) {
	inst := m.inst
	if inst == nil || inst.Recv == nil || inst.queued {
		return
	}
	if pos.IsValid() {
		inst.ctx.usedAt = pos
		inst.ctx.outer = check.inst
		inst.ctx.depth = check.depth() + 1
	}
	inst.queued = true
	sig := m.Signature()
	if sig == nil || inst.Decl.Body == nil {
		return
	}
	// The body is a part of the package that declares the type, and what
	// is found out about it goes where the signature went.
	c := check
	if m.pkg != check.pkg || inst.Info != check.info {
		c = check.sub(m.pkg)
		c.info = inst.Info
	}
	check.later(func() {
		c.inInstance(inst.ctx, func() {
			d := inst.decl
			if d == nil || c != check {
				d = &declInfo{fdecl: inst.Decl}
			}
			c.genericBody(d, sig, inst.Decl.Body)
			c.unusedTags(sig)
		})
		if c != check {
			c.processDelayed()
			c.recordUntyped()
		}
	})
}

// useMethods notes that a value of the type t goes into an interface at
// pos: every method of an instance of a generic type can be called from
// then on, through that interface or through another that the value is
// asserted to, so the body of every one is checked (SPEC §5.3).
func (check *Checker) useMethods(t Type, pos source.Pos) {
	check.useMethodsOf(t, pos, map[*Named]bool{})
}

// useMethodsOf is useMethods, and goes into the types that t embeds too: the
// methods of an embedded instance are methods of t (SPEC §24.3).
func (check *Checker) useMethodsOf(t Type, pos source.Pos, seen map[*Named]bool) {
	named, _ := receiverBase(t)
	if named != nil {
		if seen[named] {
			return
		}
		seen[named] = true
		if named.inst != nil {
			for _, m := range named.allMethods() {
				check.useMethod(m, pos)
			}
		}
	}
	base := t
	if p, ok := t.(*Pointer); ok {
		base = p.base
	}
	if st, ok := base.Underlying().(*Struct); ok {
		for _, f := range st.fields {
			if f.embedded {
				check.useMethodsOf(f.typ, pos, seen)
			}
		}
	}
}
