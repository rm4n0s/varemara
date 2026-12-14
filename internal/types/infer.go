package types

import (
	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/token"
)

// Working out type arguments (SPEC §5.3): a generic function is called
// without them, or with the first of them, and the rest come from the
// arguments of the call, as Go works them out from function arguments.
// The type that a parameter is written with is laid over the type of its
// argument: where the one has a type parameter, the other has its type
// argument.

// genericCallee reports whether fun, the function of a call, names a
// generic function that still needs type arguments: "f" and "pkg.f", and
// "f[A]" with fewer type arguments than f has type parameters. name is
// the part that names the function, and written the type arguments that
// the call has.
func (check *Checker) genericCallee(fun ast.Expr) (fn *Func, name ast.Expr, written []ast.Expr, ok bool) {
	switch f := unparenExpr(fun).(type) {
	case *ast.Ident, *ast.SelectorExpr:
		if fn, isFunc := check.lookupFunc(f); isFunc && fn != nil && fn.IsGeneric() {
			return fn, f, nil, true
		}
	case *ast.IndexExpr:
		if fn, isFunc := check.lookupFunc(f.X); isFunc && fn != nil && fn.IsGeneric() && len(f.Indices) < len(fn.generic.names) {
			return fn, f.X, f.Indices, true
		}
	}
	return nil, nil, nil, false
}

// genericCall checks the call e of the generic function fn, whose type
// arguments are worked out from the arguments, all of them or the ones
// after those that the call writes.
func (check *Checker) genericCall(x *operand, e *ast.CallExpr, fn *Func, name ast.Expr, written []ast.Expr) exprKind {
	g := fn.generic
	fail := func() exprKind {
		x.mode = invalid
		x.expr = e
		return statement
	}

	// The name is used, and the function is something that this
	// declaration needs.
	var fx operand
	check.exprOrType(&fx, name)
	if fx.mode == invalid {
		check.use(e.Args...)
		return fail()
	}
	check.addDeclDep(fn)

	targs := make([]Type, len(g.names))
	ok := true
	for i, arg := range written {
		t := check.typ(arg)
		if iface, isIface := t.Underlying().(*Interface); isIface && constraintOnly(iface) {
			check.errorf(arg.Pos(), "%s", check.constraintOnlyMessage(t, iface))
			t = Typ[Invalid]
		}
		if !isValid(t) {
			ok = false
			continue
		}
		targs[i] = t
	}
	args := check.exprList(e.Args)
	for _, a := range args {
		ok = ok && a.mode != invalid
	}
	if !ok || !check.infer(fn, targs, args, e.Ellipsis.IsValid(), e.Rparen) {
		return fail()
	}

	inst := check.instanceOf(fn, targs, e.Pos())
	if inst == nil {
		return fail()
	}
	for i, c := range inst.inst.constraints {
		if c == nil {
			continue
		}
		if i < len(written) {
			ok = check.satisfies(written[i].Pos(), targs[i], c) && ok
		} else if cause := check.unsatisfied(targs[i], c); cause != "" {
			check.errorf(name.Pos(), "%s: the type argument for %s of %s, worked out from the call", cause, g.names[i].Name, fn.name)
			ok = false
		}
	}
	sig := inst.Signature()
	if !ok || sig == nil {
		return fail()
	}
	if id := instanceIdent(name); id != nil {
		check.info.Instances[id] = inst
	}
	x.mode = value
	x.typ = sig
	x.val = nil
	x.expr = e.Fun
	check.record(x, e.Fun)
	callee := *x
	return check.callFunc(x, e, &callee, sig, args)
}

// A param is a parameter of a generic function as its declaration writes
// it.
type param struct {
	typ      ast.Expr
	variadic bool
}

// paramsOfDecl returns the parameters of a function type, one for each
// name.
func paramsOfDecl(list *ast.FieldList) []param {
	var out []param
	if list == nil {
		return nil
	}
	for _, f := range list.List {
		n := len(f.Names)
		if n == 0 {
			n = 1
		}
		for i := 0; i < n; i++ {
			out = append(out, param{f.Type, f.Variadic})
		}
	}
	return out
}

// An inference is the state of working out the type arguments of one
// call.
type inference struct {
	check *Checker
	fn    *Func
	index map[string]int // the type parameters by name
	targs []Type         // what is known; nil for one that is not
	ok    bool           // no argument disagreed with another
	given []bool         // the type arguments that the call writes: they are known before any argument is looked at
}

// infer fills in the type arguments of fn that are nil in targs, from
// the arguments args of a call, whose last one stands for the rest of the
// parameters when spread is set ("f(xs...)"), and from the constraints.
// It reports whether it found all of them, after a diagnostic at pos when
// not.
func (check *Checker) infer(fn *Func, targs []Type, args []*operand, spread bool, pos source.Pos) bool {
	g := fn.generic
	inf := &inference{check: check, fn: fn, index: map[string]int{}, targs: targs, ok: true, given: make([]bool, len(targs))}
	for i, name := range g.names {
		inf.index[name.Name] = i
		// Go puts the type arguments that a call writes into the types of
		// the parameters before it looks at the arguments: a parameter that
		// is then no longer made of a type parameter takes any argument that
		// can be assigned to it (f[any](x, y) with "y T"), and the call is
		// checked against the instance afterwards. Here the type that an
		// argument gives is matched with the one that is written, and it fits
		// when the one that is written is an interface that the other
		// implements; for any other difference the diagnostic is the one of
		// two types that do not match.
		inf.given[i] = targs[i] != nil
	}

	// From the typed arguments. An untyped constant waits: it has the
	// type of its parameter when another argument fixes that.
	params := paramsOfDecl(g.decl.Type.Params)
	untyped := make([][]*operand, len(targs))
	for i, arg := range args {
		var p param
		switch {
		case i < len(params):
			p = params[i]
		case len(params) > 0 && params[len(params)-1].variadic:
			p = params[len(params)-1]
		default:
			continue // too many arguments: reported with the call
		}
		rest := p.variadic && spread && i == len(args)-1
		switch {
		case isUntyped(arg.typ):
			if id, isName := unparenExpr(p.typ).(*ast.Ident); isName && !rest && arg.mode != nilvalue {
				if k, isParam := inf.index[id.Name]; isParam {
					untyped[k] = append(untyped[k], arg)
				}
			}
		case rest:
			// "f(xs...)": the slice is the parameter as a whole.
			if s, isSlice := arg.typ.Underlying().(*Slice); isSlice {
				inf.unify(p.typ, s.elem, arg)
			}
		default:
			inf.unify(p.typ, arg.typ, arg)
		}
	}
	if !inf.ok {
		return false
	}

	// From a constraint that says what a type parameter is made of:
	// "[S ~[]E, E any]" gives E when S is known, and S when E is.
	for changed := true; changed; {
		changed = false
		i := 0
		for _, field := range g.decl.TypeParams.List {
			for range field.Names {
				if i < len(targs) && inf.core(i, field.Type) {
					changed = true
				}
				i++
			}
		}
		if !inf.ok {
			return false
		}
	}

	// From the untyped constants, for a type parameter that nothing
	// else fixed: the type that the constant has by itself.
	for i, list := range untyped {
		if targs[i] != nil || len(list) == 0 {
			continue
		}
		best := list[0]
		for _, arg := range list[1:] {
			switch a, b := untypedRank(best.typ), untypedRank(arg.typ); {
			case a == 0 || b == 0:
				if !Identical(best.typ, arg.typ) {
					check.errorf(arg.Pos(), "the constants %s and %s have no type in common for %s of %s", best.expr, arg.expr, g.names[i].Name, fn.name)
					return false
				}
			case b > a:
				best = arg
			}
		}
		targs[i] = Default(best.typ)
	}

	for i, t := range targs {
		if t == nil {
			check.errorf(pos, "in call to %s, cannot infer %s (write the type arguments: %s[...](...))", fn.name, g.names[i].Name, fn.name)
			return false
		}
	}
	return true
}

// untypedRank orders the types of untyped numbers: an integer becomes a
// rune, those a float, and all of them a complex number, when they meet. Other untyped types have 0.
func untypedRank(t Type) int {
	if b, ok := t.(*Basic); ok {
		switch b.kind {
		case UntypedInt:
			return 1
		case UntypedRune:
			return 2
		case UntypedFloat:
			return 3
		case UntypedComplex:
			return 4
		}
	}
	return 0
}

// bind notes that the type parameter with the index i is t. A second
// type for the same parameter that is another type is a diagnostic at
// the argument arg.
func (inf *inference) bind(i int, t Type, arg *operand) {
	if !isValid(t) {
		return
	}
	have := inf.targs[i]
	if have == nil {
		inf.targs[i] = t
		return
	}
	if inf.given[i] && inf.fits(have, t) {
		return
	}
	if Identical(have, t) || !inf.ok {
		return
	}
	inf.ok = false
	name := inf.fn.generic.names[i].Name
	if arg != nil {
		inf.check.errorf(arg.Pos(), "type %s of %s does not match %s, which %s of %s is already", arg.typ, arg.expr, have, name, inf.fn.name)
		return
	}
	inf.check.errorf(inf.fn.generic.names[i].Pos(), "%s of %s cannot be both %s and %s", name, inf.fn.name, have, t)
}

// fits reports whether the type t, which an argument gives for a type
// parameter whose type argument is written, is one that can be assigned to
// it: the type argument is an interface type that t implements.
func (inf *inference) fits(have, t Type) bool {
	iface, ok := have.Underlying().(*Interface)
	return ok && !constraintOnly(iface) && Implements(t, iface)
}

// unify lays the type expression p of the declaration over the type t,
// and binds the type parameters that p names. Where the two have another
// shape nothing is bound: the call is checked against the instance
// afterwards, and says what does not fit.
func (inf *inference) unify(p ast.Expr, t Type, arg *operand) {
	if t == nil || !isValid(t) {
		return
	}
	switch p := unparenExpr(p).(type) {
	case *ast.Ident:
		if i, isParam := inf.index[p.Name]; isParam {
			inf.bind(i, t, arg)
		}
	case *ast.StarExpr:
		if pt, ok := t.Underlying().(*Pointer); ok {
			inf.unify(p.X, pt.base, arg)
		}
	case *ast.SliceType:
		if st, ok := t.Underlying().(*Slice); ok {
			inf.unify(p.Elt, st.elem, arg)
		}
	case *ast.DynamicArrayType:
		if dt, ok := t.Underlying().(*Dynamic); ok {
			inf.unify(p.Elt, dt.elem, arg)
		}
	case *ast.ArrayType:
		if at, ok := t.Underlying().(*Array); ok {
			inf.unify(p.Elt, at.elem, arg)
		}
	case *ast.MapType:
		if mt, ok := t.Underlying().(*Map); ok {
			inf.unify(p.Key, mt.key, arg)
			inf.unify(p.Value, mt.elem, arg)
		}
	case *ast.IndexExpr:
		// "Stack[E]" over "Stack[int]": the type arguments of an
		// instance of the same generic type.
		named, ok := t.(*Named)
		if !ok || named.inst == nil || !inf.names(p.X, named.inst.Origin) {
			return
		}
		for i, arg := range p.Indices {
			if i < len(named.inst.TypeArgs) {
				inf.unify(arg, named.inst.TypeArgs[i], nil)
			}
		}
	case *ast.FuncType:
		sig, ok := t.Underlying().(*Signature)
		if !ok {
			return
		}
		params := paramsOfDecl(p.Params)
		for i, q := range params {
			if i >= sig.params.Len() {
				break
			}
			pt := sig.params.vars[i].typ
			if q.variadic {
				// "...T" is a []T in the signature.
				if s, isSlice := pt.(*Slice); isSlice && sig.variadic && i == sig.params.Len()-1 {
					pt = s.elem
				}
			}
			inf.unify(q.typ, pt, arg)
		}
		for i, q := range paramsOfDecl(p.Results) {
			if i >= sig.results.Len() {
				break
			}
			inf.unify(q.typ, sig.results.vars[i].typ, arg)
		}
	}
}

// names reports whether the expression e of the declaration, "T" or
// "pkg.T", names the generic type tn.
func (inf *inference) names(e ast.Expr, tn *TypeName) bool {
	file := inf.fn.generic.file
	switch e := unparenExpr(e).(type) {
	case *ast.Ident:
		if _, isParam := inf.index[e.Name]; isParam {
			return false
		}
		if file == nil {
			return false
		}
		_, obj := file.LookupParent(e.Name, source.NoPos)
		return obj == tn
	case *ast.SelectorExpr:
		id, ok := unparenExpr(e.X).(*ast.Ident)
		if !ok || file == nil {
			return false
		}
		_, obj := file.LookupParent(id.Name, source.NoPos)
		pn, isPkg := obj.(*PkgName)
		return isPkg && pn.imported != nil && pn.imported.scope.Lookup(e.Sel.Name) == tn
	}
	return false
}

// core uses the constraint of the type parameter with the index i when
// the constraint says what the parameter is made of: "~[]E", "[]E", or an
// interface with one such element, beside methods. A known parameter gives the
// ones that the constraint names; when those are all known, they give
// the parameter. It reports whether something new is known.
func (inf *inference) core(i int, constraint ast.Expr) bool {
	shape, tilde := coreOf(constraint)
	if shape == nil {
		return false
	}
	before := 0
	for _, t := range inf.targs {
		if t != nil {
			before++
		}
	}
	if t := inf.targs[i]; t != nil {
		if tilde {
			t = t.Underlying()
		}
		inf.unify(shape, t, nil)
	} else if inf.allKnown(shape) {
		if t := inf.typeOf(shape); t != nil {
			inf.targs[i] = t
		}
	}
	after := 0
	for _, t := range inf.targs {
		if t != nil {
			after++
		}
	}
	return after > before
}

// coreOf returns the one type that a constraint is made of, when it has
// one, and whether it stands behind "~".
func coreOf(constraint ast.Expr) (shape ast.Expr, tilde bool) {
	switch c := unparenExpr(constraint).(type) {
	case *ast.InterfaceType:
		if c.Methods == nil {
			return nil, false
		}
		// The methods that the interface asks for, and the interfaces that
		// it takes in by name, say nothing about what the type is made of:
		// "interface{ *T; io.Writer }" is *T. What was worked out is
		// checked against the whole constraint afterwards.
		for _, elem := range c.Methods.List {
			if len(elem.Names) != 0 {
				continue
			}
			s, t := coreOf(elem.Type)
			if s != nil && shape != nil {
				return nil, false
			}
			if s != nil {
				shape, tilde = s, t
			}
		}
		return shape, tilde
	case *ast.UnaryExpr:
		if c.Op == token.Tilde {
			return c.X, true
		}
		return nil, false
	case *ast.SliceType, *ast.DynamicArrayType, *ast.ArrayType, *ast.MapType, *ast.StarExpr, *ast.FuncType:
		return c, false
	}
	return nil, false
}

// allKnown reports whether every type parameter that the type expression
// e names is known, and whether it names one at all.
func (inf *inference) allKnown(e ast.Expr) bool {
	named, known := false, true
	ast.Inspect(e, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			if i, isParam := inf.index[id.Name]; isParam {
				named = true
				known = known && inf.targs[i] != nil
			}
		}
		return true
	})
	return named && known
}

// typeOf returns the type that the type expression e of the declaration
// stands for with the type parameters that are known in place.
func (inf *inference) typeOf(e ast.Expr) Type {
	check := inf.check
	g := inf.fn.generic
	c := check
	if inf.fn.pkg != check.pkg {
		c = check.sub(inf.fn.pkg)
	}
	scope := NewScope(g.file, e.Pos(), e.End(), "type parameters")
	for i, name := range g.names {
		if inf.targs[i] == nil || name.Name == "_" || scope.Lookup(name.Name) != nil {
			continue
		}
		tn := NewTypeName(name.Pos(), inf.fn.pkg, name.Name, typeArg(inf.targs[i]))
		tn.alias = true
		tn.tparam = true
		scope.Insert(tn)
	}
	saved := c.context
	c.context = context{scope: scope}
	t := c.typ(ast.Clone(e))
	c.context = saved
	if c != check {
		c.processDelayed()
	}
	if !isValid(t) {
		return nil
	}
	return t
}
