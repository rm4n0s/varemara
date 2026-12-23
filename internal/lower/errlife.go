package lower

import (
	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/types"
)

// The life of an error (SPEC §9.6, P4). A variable of the type error
// holds its error, and an error has one holder.
//
// A local variable frees its error when its block ends: the declaration
// leaves a deferred call of the block (defer.go), which every way out of
// the block writes, in its place among the other deferred calls. So a
// variable that is declared after "defer arena.Destroy()" is freed
// before the arena goes.
//
// A value that goes to a new holder is moved (an assignment, an element
// of a literal, what append adds, a result, the error of "fail e"): a
// place that it is read from is left nil. A place that gets a new error
// frees the one that it held.
//
// The result of a call that goes to no holder ("report(make())",
// "make().Route()", a call as a statement) is held by a hidden variable
// of the block, and freed with it.
//
// None of this happens to a value that has the type error through a type
// parameter (types.HoldsError): generic code copies it.

// isErrorType reports whether t is error, or a type made of it.
func isErrorType(t types.Type) bool {
	if t == nil {
		return false
	}
	b, ok := t.Underlying().(*types.Basic)
	return ok && b.Kind() == types.Error
}

// holdsError reports whether the expression e has the type error itself.
func (l *lowerer) holdsError(e ast.Expr) bool {
	t := l.typeOf(e)
	return t != nil && types.HoldsError(t)
}

// own makes the innermost block free the error of local when it ends.
// The local is nil whenever it has no error: it starts so, as every
// local does, and is left so by each free.
func (l *lowerer) own(local *Local) {
	if len(l.scopes) == 0 {
		return // a variable of the package is never freed by itself
	}
	sc := l.scopes[len(l.scopes)-1]
	sc.pending = append(sc.pending, &pending{pos: l.pos, held: local})
}

// ownVar makes the variable that the identifier id declares hold its
// error, when it is a local variable of the type error. One that a type
// assertion gave its value only looks at the error of the interface.
func (l *lowerer) ownVar(id *ast.Ident) {
	if l.sig == nil || id.Name == "_" {
		return
	}
	if v, ok := l.info.Defs[id].(*types.Var); ok && types.HoldsError(v.Type()) && !v.Lent() {
		l.own(l.localFor(v))
	}
}

// release frees the error of local, if it has one, and leaves it nil.
func (l *lowerer) release(local *Local) {
	ref := &LocalRef{Local: local}
	then := l.block(func() {
		l.callRuntime(l.runtimeFunc("freeError", nil, ErrorType), &Load{X: ref})
		l.assign(ref, zero(ErrorType))
	})
	l.emit(&If{At: l.pos, Cond: &Binary{Op: Ne, X: &Load{X: ref}, Y: zero(ErrorType)}, Then: then})
}

// drop frees the error x, which nothing holds any more, unless it is nil
// or the error keep.
func (l *lowerer) drop(x, keep Expr) {
	x = l.settle(x)
	free := l.block(func() {
		l.callRuntime(l.runtimeFunc("freeError", nil, ErrorType), x)
	})
	if keep != nil {
		free = []Stmt{&If{At: l.pos, Cond: &Binary{Op: Ne, X: x, Y: keep}, Then: free}}
	}
	l.emit(&If{At: l.pos, Cond: &Binary{Op: Ne, X: x, Y: zero(ErrorType)}, Then: free})
}

// held gives the error x, the result of the call e, a holder when the
// call stands where nothing takes it: a hidden variable of the innermost
// block, which frees it. The same call may run again before the block
// ends (the condition of a loop): the variable then frees what it had.
func (l *lowerer) held(e ast.Expr, x Expr) Expr {
	if l.fresh == e || len(l.scopes) == 0 || !l.holdsError(e) {
		return x
	}
	if call, ok := e.(*ast.CallExpr); ok && l.info.Types[call.Fun].IsType() {
		return x // a conversion makes no error
	}
	return l.hold(x)
}

// hold gives the error x, which a call made and nothing takes, its holder:
// the hidden variable of held.
func (l *lowerer) hold(x Expr) Expr {
	local := l.newLocal("held", ErrorType)
	l.storeError(&LocalRef{Local: local}, x)
	l.own(local)
	return &Load{X: &LocalRef{Local: local}}
}

// lentResults gives the errors among the results of the call e, which are the
// arguments of another call, "log(pair())", their holders: each is lent to
// that call like any argument, and no place takes it (SPEC §9.6). over says
// which results the call is given, for a parameter of a type parameter.
func (l *lowerer) lentResults(e ast.Expr, tuple *types.Tuple, values []Expr, over func(i int) bool) {
	if _, replayed := l.replay[unparen(e)]; replayed || !isCall(e) {
		return
	}
	for i := 0; i < tuple.Len() && i < len(values); i++ {
		if types.HoldsError(tuple.At(i).Type()) && !over(i) {
			values[i] = l.hold(values[i])
		}
	}
}

// moved lowers e as a value of the type want that goes to a new holder.
// An error that a call made is taken as it is. An error that is read
// from a place leaves the place nil: a variable, a field, an element,
// what a pointer points to, and the element of a map.
func (l *lowerer) moved(e ast.Expr, want types.Type) Expr {
	u := unparen(e)
	if _, replayed := l.replay[u]; replayed {
		return l.value(e, want)
	}
	if x := l.unconverted(u); x != u && !l.isNil(x) && l.holdsError(x) {
		// A conversion makes no error: what it converts goes to the new
		// holder, "s.err = error(err)" and "a = any(err)" leave err nil.
		to := l.typeOf(u)
		return l.flow(l.moved(x, to), to, want)
	}
	if l.isNil(u) || !l.holdsError(u) {
		return l.value(e, want)
	}
	switch u.(type) {
	case *ast.CallExpr, *ast.TryExpr:
		saved := l.fresh
		l.fresh = u
		x := l.value(e, want)
		l.fresh = saved
		return x
	}
	var t Expr
	switch ix := l.mapElem(u); {
	case ix != nil:
		slot := l.mapSlotOf(ix)
		t = l.temp(slot.read())
		saved := l.cur
		var then []Stmt
		l.cur = &then
		slot.store(zero(ErrorType))
		l.cur = saved
		l.emit(&If{At: l.pos, Cond: &Binary{Op: Ne, X: t, Y: zero(ErrorType)}, Then: then})
	case l.info.Types[u].Addressable():
		p := l.settlePlace(l.place(u))
		t = l.temp(&Load{X: p})
		l.assign(p, zero(ErrorType))
	default:
		return l.value(e, want)
	}
	return l.flow(t, l.typeOf(u), want)
}

// movedPair is "m[k]" read with two values from a map of errors: the
// error moves to the side that takes it, and the map has nil under the key
// (SPEC §9.6). A map without the key is left as it is. It returns the
// error and whether the map has the key.
func (l *lowerer) movedPair(ix *ast.IndexExpr) []Expr {
	slot := l.mapSlotOf(ix)
	xs := l.mapGet(slot.mt, slot.current(), slot.key, true)
	x, found := l.temp(xs[0]), l.temp(xs[1])
	then := l.block(func() { slot.store(zero(ErrorType)) })
	l.emit(&If{At: l.pos, Cond: &Binary{Op: Ne, X: x, Y: zero(ErrorType)}, Then: then})
	return []Expr{x, found}
}

// unconverted returns what e converts to error or to an interface, through
// every such conversion, which makes no error.
func (l *lowerer) unconverted(e ast.Expr) ast.Expr {
	for {
		call, ok := unparen(e).(*ast.CallExpr)
		if !ok || len(call.Args) != 1 || !l.info.Types[call.Fun].IsType() || !types.CarriesError(l.typeOf(call)) {
			return unparen(e)
		}
		e = call.Args[0]
	}
}

// movedOperands is operands for values that go to new holders. keep
// says which of them do, all when it is nil: the others are only worked
// out. With blank set, a value that is not kept goes to a "_".
func (l *lowerer) movedOperands(list []ast.Expr, want []types.Type, keep func(i int) bool, blank bool) []Expr {
	out := make([]Expr, len(list))
	var waiting []int // the operands whose error waits in a hidden variable
	var holders []*Local
	for i, e := range list {
		var x Expr
		switch {
		case i < len(want) && want[i] != nil && (keep == nil || keep(i)):
			x = l.moved(e, want[i])
			if l.takesError(e) && Same(x.Type(), ErrorType) && l.anyMayFail(list[i+1:]) {
				// A try of a later operand may leave the function before
				// this error has its new holder. Until all operands are
				// worked out a hidden variable of the block holds it, and
				// frees it on that way out.
				holder := l.newLocal("moving", ErrorType)
				l.assign(&LocalRef{Local: holder}, x)
				l.own(holder)
				waiting, holders = append(waiting, i), append(holders, holder)
				continue
			}
		case blank && l.holdsError(l.unconverted(e)) && isCall(l.unconverted(e)):
			// "_ = f()": the error goes nowhere, and is freed now.
			l.dropCall(l.unconverted(e))
			x = zero(ErrorType)
		case i < len(want) && want[i] != nil:
			x = l.value(e, want[i])
		default:
			x = l.expr(e)
		}
		if !stable(x) && l.anyMayCall(list[i+1:]) {
			x = l.temp(x)
		}
		out[i] = x
	}
	for k, i := range waiting {
		ref := &LocalRef{Local: holders[k]}
		out[i] = l.temp(&Load{X: ref})
		l.assign(ref, zero(ErrorType))
	}
	return out
}

// takesError reports whether moved takes the error of e from the place that
// held it, or from the call that made it: nothing holds that error until it
// has reached its new holder.
func (l *lowerer) takesError(e ast.Expr) bool {
	u := unparen(e)
	if _, replayed := l.replay[u]; replayed {
		return false
	}
	u = l.unconverted(u)
	if l.isNil(u) || !l.holdsError(u) {
		return false
	}
	return isCall(u) || l.mapElem(u) != nil || l.info.Types[u].Addressable()
}

// anyMayFail reports whether working out one of the expressions of list can
// leave the function: it has a try, outside every function literal.
func (l *lowerer) anyMayFail(list []ast.Expr) bool {
	found := false
	for _, e := range list {
		if e == nil || found {
			continue
		}
		ast.Inspect(e, func(n ast.Node) bool {
			switch n.(type) {
			case *ast.FuncLit:
				return false
			case *ast.TryExpr:
				found = true
			}
			return !found
		})
	}
	return found
}

// dropCall lowers the call e, whose result is an error that nothing
// takes, and frees the error.
func (l *lowerer) dropCall(e ast.Expr) {
	saved := l.fresh
	l.fresh = unparen(e)
	x := l.expr(e)
	l.fresh = saved
	l.drop(x, nil)
}

// handedOver returns which arguments of a call go to a new holder, for
// movedOperands: the ones for a parameter that has the type error through
// a type parameter. Generic code may keep what it gets, so it is given
// the error; any other argument is lent, and stays with its variable.
func handedOver(params []types.Type) func(i int) bool {
	return func(i int) bool {
		return i < len(params) && params[i] != nil && types.TakesError(params[i])
	}
}

// storeError stores the error x in the place p, which may hold another:
// that one is freed, unless it is x itself.
func (l *lowerer) storeError(p Place, x Expr) {
	p = l.settlePlace(p)
	x = l.settle(x)
	old := l.temp(&Load{X: p})
	l.assign(p, x)
	l.drop(old, x)
}

// freeError lowers "free(err)": the error goes back to its allocator,
// and the place that held it is left nil.
func (l *lowerer) freeError(e *ast.CallExpr) {
	arg := l.unconverted(e.Args[0])
	place, deferred := l.replayPlace[arg]
	if !deferred {
		if l.mapElem(arg) == nil && l.info.Types[arg].Addressable() {
			place = l.settlePlace(l.place(arg))
		}
	}
	if place == nil {
		// The result of a call, or what a map has under a key.
		saved := l.fresh
		l.fresh = arg
		x := l.expr(arg)
		l.fresh = saved
		l.drop(x, nil)
		return
	}
	x := l.temp(&Load{X: place})
	l.assign(place, zero(ErrorType))
	l.drop(x, nil)
}

// failError lowers "fail e" (SPEC §9.2, P5): when e is an error, the
// function returns it, untouched, after its deferred calls; when it is
// nil the statement does nothing.
func (l *lowerer) failError(s *ast.FailStmt) {
	x := l.settle(l.moved(s.X, types.Typ[types.Error]))
	l.failed(x)
}

// dropResults frees the errors among the results of the call e that go
// to no place: keep says which results do.
func (l *lowerer) dropResults(e ast.Expr, values []Expr, keep func(i int) bool) {
	tuple, ok := l.typeOf(e).(*types.Tuple)
	if !ok {
		return
	}
	if !isCall(e) {
		return // "v, ok := m[k]": the map still holds it
	}
	for i := 0; i < tuple.Len() && i < len(values); i++ {
		if types.HoldsError(tuple.At(i).Type()) && !keep(i) {
			l.drop(values[i], nil)
		}
	}
}

// isCall reports whether e is a call, with or without try: what makes a
// value that nothing holds yet.
func isCall(e ast.Expr) bool {
	switch unparen(e).(type) {
	case *ast.CallExpr, *ast.TryExpr:
		return true
	}
	return false
}
