package types

import (
	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/source"
)

// maxInstanceDepth is how deep instances may make instances: a generic
// function that uses itself with a larger type each time never ends.
const maxInstanceDepth = 100

// instantiate checks "f[T1, T2]" for the generic function fn: x holds f,
// and becomes the instance as a value of its function type.
func (check *Checker) instantiate(x *operand, e *ast.IndexExpr, fn *Func) {
	x.mode = invalid
	g := fn.generic
	if g == nil {
		return
	}
	check.addDeclDep(fn)

	// The type arguments, in the place that writes them.
	targs := make([]Type, len(e.Indices))
	ok := true
	for i, arg := range e.Indices {
		targs[i] = check.typ(arg)
		if iface, isIface := targs[i].Underlying().(*Interface); isIface && constraintOnly(iface) {
			// A constraint is no type of a value.
			check.errorf(arg.Pos(), "%s", check.constraintOnlyMessage(targs[i], iface))
			targs[i] = Typ[Invalid]
		}
		ok = ok && isValid(targs[i])
	}
	if len(targs) > len(g.names) {
		check.errorf(e.Lbrack, "got %d type arguments but %s has %d type parameters", len(targs), fn.name, len(g.names))
		return
	}
	if !ok {
		return
	}
	if written := len(targs); written < len(g.names) {
		// The first type arguments, where nothing is called: the others
		// are known only when a constraint says what they are made of
		// ("Index[[]int]" for "[S ~[]E, E comparable]").
		targs = append(targs, make([]Type, len(g.names)-written)...)
		for i := written; i < len(targs); i++ {
			targs[i] = nil
		}
		if !check.inferRest(fn, targs, e.Rbrack) {
			return
		}
	}

	inst := check.instanceOf(fn, targs, e.Pos())
	if inst == nil {
		return
	}
	// Each use is told whether its type arguments fit, at the argument.
	for i, c := range inst.inst.constraints {
		pos := e.Rbrack
		if i < len(e.Indices) {
			pos = e.Indices[i].Pos()
		}
		if c != nil && !check.satisfies(pos, targs[i], c) {
			ok = false
		}
	}
	sig := inst.Signature()
	if !ok || sig == nil {
		return
	}
	if id := instanceIdent(e.X); id != nil {
		check.info.Instances[id] = inst
	}
	x.mode = value
	x.typ = sig
}

// instanceIdent returns the identifier that names the generic function in
// "f[T]" and "pkg.f[T]".
func instanceIdent(e ast.Expr) *ast.Ident {
	switch e := unparenExpr(e).(type) {
	case *ast.Ident:
		return e
	case *ast.SelectorExpr:
		return e.Sel
	}
	return nil
}

// instanceOf returns the instance of fn with the type arguments given,
// which it makes at the first use: the signature at once, and the body
// after the declarations of the package (P31). It returns nil after a
// diagnostic at pos.
func (check *Checker) instanceOf(fn *Func, targs []Type, pos source.Pos) *Func {
	g := fn.generic
	for _, inst := range g.instances {
		same := true
		for i, t := range inst.inst.TypeArgs {
			if !Identical(t, targs[i]) {
				same = false
				break
			}
		}
		if same {
			return inst
		}
	}

	depth := check.depth() + 1
	if depth > maxInstanceDepth {
		check.tooDeep(pos, fn.name)
		return nil
	}

	decl := ast.Clone(g.decl)
	inst := NewFunc(fn.pos, fn.pkg, fn.name, nil)
	inst.hasBody = decl.Body != nil
	inst.inst = &Instance{Origin: fn, TypeArgs: targs, Decl: decl}
	inst.inst.ctx = &instCtx{
		name:     func(qf Qualifier) string { return instanceName(inst, qf) },
		usedAt:   pos,
		depth:    depth,
		outer:    check.inst,
		reported: g.reported,
	}
	ctx := inst.inst.ctx
	g.instances = append(g.instances, inst)

	// The copy is checked as a part of the package that declares the
	// function: its names are looked up there, and its fields that are
	// not exported can be named.
	c := check
	var d *declInfo
	if fn.pkg == check.pkg {
		d = g.info
	} else {
		c = check.sub(fn.pkg)
	}
	inst.inst.Info = c.info

	// Each type parameter is another name of its type argument.
	scope := NewScope(g.file, decl.Pos(), decl.End(), "type parameters")
	for i, name := range g.names {
		if name.Name == "_" || scope.Lookup(name.Name) != nil {
			continue // reported at the declaration
		}
		tn := NewTypeName(name.Pos(), fn.pkg, name.Name, typeArg(targs[i]))
		tn.alias = true
		tn.tparam = true
		scope.Insert(tn)
	}

	var sig *Signature
	c.inInstance(ctx, func() {
		saved, savedCall := c.context, c.hasCall
		c.context = context{decl: d, scope: scope}
		i := 0
		for _, field := range decl.TypeParams.List {
			constraint := c.constraintType(field.Type)
			for range field.Names {
				if i < len(targs) {
					inst.inst.constraints = append(inst.inst.constraints, constraint)
				}
				i++
			}
		}
		sig = c.funcType(nil, decl.Type)
		c.ownTags(sig, fn.tags, fn.grows)
		inst.tags = fn.tags
		inst.grows = fn.grows
		inst.typ = sig
		inst.col = black
		c.defaultValues(inst, sig)
		c.context, c.hasCall = saved, savedCall
	})

	// A type argument that does not fit is reported where it is written,
	// by whoever uses the instance; what the body then does with it is
	// not worth a second message.
	fits := true
	for i, constraint := range inst.inst.constraints {
		if constraint != nil && c.unsatisfied(targs[i], constraint) != "" {
			fits = false
		}
	}
	check.later(func() {
		c.inInstance(ctx, func() {
			if decl.Body != nil && fits {
				if d == nil {
					d = &declInfo{file: g.file, fdecl: decl}
				}
				c.genericBody(d, sig, decl.Body)
				c.unusedTags(sig)
			}
		})
		if c != check {
			c.processDelayed()
			c.recordUntyped()
		}
	})
	return inst
}

// genericBody checks the body of a copy of a generic function, or of a
// method of a generic type.
func (check *Checker) genericBody(decl *declInfo, sig *Signature, body *ast.BlockStmt) {
	saved := check.generic
	check.generic = true
	check.funcBody(decl, sig, body)
	check.generic = saved
}

// sub returns a checker for a piece of the package pkg, which was checked
// before: the instance of one of its generic functions. It writes its
// diagnostics where check does, and keeps what it finds out in an Info of
// its own.
func (check *Checker) sub(pkg *Package) *Checker {
	return &Checker{
		conf:     check.conf,
		set:      check.set,
		diags:    check.diags,
		pkg:      pkg,
		info:     newInfo(),
		wordSize: check.wordSize,
		objMap:   map[Object]*declInfo{},
		untyped:  map[ast.Expr]exprInfo{},
		isPanic:  map[*ast.CallExpr]bool{},

		defaultCalls:    map[*Func][]*Func{},
		lits:            map[*Scope]*ast.FuncLit{},
		methodsResolved: true,
		inst:            check.inst,
	}
}

// inInstance runs f while the checker is inside the instance ctx: a
// diagnostic then names the instance and where it was first used.
func (check *Checker) inInstance(ctx *instCtx, f func()) {
	saved := check.inst
	check.inst = ctx
	f()
	check.inst = saved
}

// depth returns how many instances deep the checker is: 0 outside every
// instance.
func (check *Checker) depth() int {
	if check.inst == nil {
		return 0
	}
	return check.inst.depth
}

// tooDeep reports that the instances of the generic function or type
// name stand inside one another without an end. The diagnostic names the
// outermost of them, the one that the program wrote: the innermost has a
// hundred type arguments inside one another.
func (check *Checker) tooDeep(pos source.Pos, name string) {
	first := check.inst
	for first.outer != nil {
		first = first.outer
	}
	// Said once for the place, as every mistake inside an instance is.
	msg := check.sprintf("%s is used with type arguments that never stop growing: more than %d instances inside one another", name, maxInstanceDepth)
	key := instDiag{pos, msg}
	if check.inst.reported[key] {
		return
	}
	check.inst.reported[key] = true
	check.diags.Add(pos, "%s (the first is %s, used at %s)", msg, first.name(check.qualifier), check.posString(first.usedAt))
}

// instanceNote is what a diagnostic inside the instance being checked
// ends with: "(in Max[int], used at a.vare:10:5)".
func (check *Checker) instanceNote() string {
	return " (in " + check.inst.name(check.qualifier) + ", used at " + check.posString(check.inst.usedAt) + ")"
}

// inferRest works out the type arguments that "f[A]" does not write,
// where f is not called: only the constraints can say them.
func (check *Checker) inferRest(fn *Func, targs []Type, pos source.Pos) bool {
	return check.infer(fn, targs, nil, false, pos)
}
