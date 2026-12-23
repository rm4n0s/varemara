package lower

import (
	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/types"
)

// Calls (SPEC §6, §21): the callee, the receiver, the arguments with
// what "..." and default values add to them, and the results.

// callRuntime emits a call of a function of the runtime and returns its
// result, which is in a temporary.
func (l *lowerer) callRuntime(fn *Func, args ...Expr) Expr {
	all := append([]Expr{&Load{X: &LocalRef{Local: l.ctx}}}, args...)
	if l.opts.TypedSlices {
		for i := 1; i < len(all) && i < len(fn.Params); i++ {
			all[i] = l.pointerTo(fn.Params[i].Type, all[i], WhyRuntime)
		}
	}
	site := l.memorySite(fn)
	if fn.Result == nil {
		l.emit(&CallStmt{At: l.pos, Fn: &FuncAddr{Fn: fn}, Args: all, Site: site})
		return nil
	}
	result := l.newLocal("t", fn.Result)
	result.Temp = true
	l.emit(&CallStmt{At: l.pos, Dst: &LocalRef{Local: result}, Fn: &FuncAddr{Fn: fn}, Args: all, Site: site})
	return &Load{X: &LocalRef{Local: result}}
}

// call lowers a call expression and returns its values: none, one, or
// several for a function with several results.
func (l *lowerer) call(e *ast.CallExpr) []Expr {
	if l.info.Types[e.Fun].IsType() {
		return []Expr{l.conversion(e)}
	}
	if f, recv := l.vectorFunc(e); f != nil {
		return l.vectorCall(e, f, recv)
	}
	if b := l.builtinName(e); b != "" {
		return l.builtin(e, b)
	}
	if recv, name := l.errorMethod(e); name != "" {
		return l.errorCall(e, recv, name)
	}
	name, _ := unparen(e.Fun).(*ast.Ident)
	if q := l.qualified(e.Fun); q != nil {
		name = q
	}
	var obj *types.Func
	if name != nil {
		obj, _ = l.info.Uses[name].(*types.Func)
	}
	if inst := l.instanceOf(e.Fun); inst != nil {
		obj = inst // "f[T](x)": the instance is called like any function
	}
	if c := l.known(e, obj); c != nil {
		return []Expr{c}
	}
	// "x.m(...)": the receiver is the first argument, worked out before
	// the others.
	var recv, callee Expr
	extern := false
	site := NoSite // of a call of a method of an allocator
	if sel, ok := unparen(e.Fun).(*ast.SelectorExpr); ok {
		if s := l.info.Selections[sel]; s != nil && s.Method() != nil && !s.MethodExpr() {
			obj = s.Method()
			site = l.allocatorCallSite(e, sel, s)
			if iface, ok := s.Holder().Underlying().(*types.Interface); ok {
				// A method of an interface: the function comes from
				// the Itab of the value, or of the embedded field that
				// has the method.
				callee, recv = l.interfaceCallee(l.holderValue(sel, s), iface, obj, obj.Signature())
			} else if l.funcOf(obj) != nil {
				recv = l.receiver(sel, s)
				if !stable(recv) && (l.anyMayCall(e.Args) || l.defaultsMayCall(e, obj.Signature())) {
					recv = l.temp(recv)
				}
			}
		}
	}
	if fn := l.funcOf(obj); fn != nil && callee == nil {
		callee = &FuncAddr{Fn: fn}
		extern = fn.Extern != ""
	}
	var sig *types.Signature
	if callee == nil {
		// A function value: its code is called with env (SPEC §21).
		sig, _ = l.typeOf(e.Fun).Underlying().(*types.Signature)
		if sig == nil {
			l.bug(e.Pos(), e)
			return l.zeroResults(e)
		}
		callee, recv = l.valueCallee(e.Fun, sig)
	} else {
		sig = obj.Signature()
	}
	_, direct := callee.(*FuncAddr)
	through := "" // read now: the arguments may have calls of their own
	if !direct {
		through = l.through
	}

	if direct && l.isInPlace(obj) {
		return l.inPlace(obj, l.arguments(e, sig))
	}

	var args []Expr
	if !extern {
		args = append(args, &Load{X: &LocalRef{Local: l.ctx}})
	}
	if recv != nil {
		args = append(args, recv)
	}
	args = append(args, l.arguments(e, sig)...)

	call := &CallStmt{At: l.pos, Fn: callee, Args: args, Site: site, Through: through}
	var results []Expr
	returned, pointers := l.resultShape(sig)
	if extern && sig.Results().Len() == 1 {
		returned, pointers = l.typ(sig.Results().At(0).Type()), nil
	}
	// The error of a function that can fail is one of the values of the
	// call, the last, where an assignment takes it (SPEC §9.1).
	// Otherwise the call stands under try. In generic code a method that
	// cannot fail may be written so too: its error is nil (SPEC §5.3).
	taken := l.info.ErrorCalls[e]
	withError := sig.Cant() && taken
	// SPEC §21: the results are written through pointers.
	for _, t := range pointers {
		local := l.newLocal("t", t)
		local.Temp = true
		if withError {
			// A function that fails writes no result: the value of
			// an earlier call from this place must not show.
			l.assign(&LocalRef{Local: local}, zero(t))
		}
		call.Args = append(call.Args, &AddrOf{X: &LocalRef{Local: local}})
		results = append(results, &Load{X: &LocalRef{Local: local}})
	}
	var err Expr
	switch {
	case sig.Cant():
		local := l.newLocal("err", ErrorType)
		local.Temp = true
		call.Dst = &LocalRef{Local: local}
		err = &Load{X: call.Dst}
		if withError {
			results = append(results, err)
		}
	case returned != nil:
		local := l.newLocal("t", returned)
		local.Temp = true
		call.Dst = &LocalRef{Local: local}
		results = []Expr{&Load{X: call.Dst}}
	}
	if taken && !sig.Cant() {
		results = append(results, zero(ErrorType))
	}
	if l.keep == e {
		// The call of a defer statement (defer.go): what it calls and
		// its arguments are worked out now, into variables that
		// nothing changes, and the call is written where the block
		// ends.
		call.Fn = l.settle(call.Fn)
		for i := range call.Args {
			if !l.isContext(call.Args[i]) {
				call.Args[i] = l.settle(call.Args[i])
			}
		}
		l.kept = call
		if obj != nil && obj.NotesCaller() {
			l.keptSite = l.callSite(e)
		}
		return results
	}
	if obj != nil && obj.NotesCaller() {
		l.noteCaller(l.callSite(e))
	}
	var check Expr // the place of a question of destiny that a test file asks (evidence.go)
	if isDestinyQuery(obj) {
		check = l.checkSite(e.Pos())
	}
	if check != nil {
		l.setQuerySite(check)
	}
	l.emit(call)
	if check != nil {
		l.clearQuerySite()
	}
	if err != nil && !withError {
		// "try f(x)": the error leaves through this function.
		l.failed(err)
	}
	return results
}

// arguments lowers the arguments of the call e of a declared function or
// method with the signature sig, from left to right, and returns one
// value for each parameter (SPEC §6):
//
//   - "f(g())" passes on the results of g;
//   - the arguments for a "...T" parameter are stored in a hidden array
//     of the caller and passed as a slice of it, which is valid during
//     the call; "f(s...)" passes the slice s itself, and no argument
//     passes a nil slice;
//   - a parameter that the call leaves out gets its default value, which
//     is worked out here, in the caller, after the arguments that were
//     given.
func (l *lowerer) arguments(e *ast.CallExpr, sig *types.Signature) []Expr {
	npars := sig.Params().Len()
	spread := e.Ellipsis.IsValid()
	var elem types.Type // the type of one argument of the "...T" parameter
	if sig.Variadic() && npars > 0 {
		if s, ok := sig.Params().At(npars - 1).Type().(*types.Slice); ok {
			elem = s.Elem()
		}
	}
	// The type that the argument with the index i is for.
	want := func(i int) types.Type {
		if elem != nil && !spread && i >= npars-1 {
			return elem
		}
		if i < npars {
			return sig.Params().At(i).Type()
		}
		return nil
	}

	var values []Expr
	if tuple, ok := firstType(l, e.Args).(*types.Tuple); ok && len(e.Args) == 1 {
		kinds := make([]types.Type, tuple.Len())
		for i := range kinds {
			kinds[i] = want(i)
		}
		results := l.callResults(e.Args[0])
		l.lentResults(e.Args[0], tuple, results, handedOver(kinds))
		values = l.flowResults(results, e.Args[0], kinds)
	} else {
		kinds := make([]types.Type, len(e.Args))
		for i := range kinds {
			kinds[i] = want(i)
		}
		values = l.movedOperands(e.Args, kinds, handedOver(kinds), false)
	}

	if elem != nil && !spread {
		fixed := min(npars-1, len(values))
		rest := values[fixed:]
		values = values[:fixed:fixed]
		if len(rest) == 0 {
			return append(values, zero(l.sliceOf(elem)))
		}
		// The array is filled when every argument is worked out.
		for i := range rest {
			rest[i] = l.settle(rest[i])
		}
		arr := &Array{Len: int64(len(rest)), Elem: l.typ(elem)}
		hidden := l.hiddenPlace(arr)
		for i, x := range rest {
			l.assign(&IndexOf{X: hidden, Index: l.intConst(int64(i))}, x)
		}
		slice := l.newLocal("t", l.sliceOf(elem))
		slice.Temp = true
		sp := &LocalRef{Local: slice}
		n := l.intConst(int64(len(rest)))
		l.assign(&FieldOf{X: sp, Index: 0}, &Convert{To: RawPtr, X: &AddrOf{X: hidden}})
		l.assign(&FieldOf{X: sp, Index: 1}, n)
		l.assign(&FieldOf{X: sp, Index: 2}, n)
		return append(values, &Load{X: sp})
	}

	// The default values of the parameters that the call leaves out.
	if len(values) < npars {
		if l.defaultsMayCall(e, sig) {
			for i := range values {
				values[i] = l.settle(values[i])
			}
		}
		for i := len(values); i < npars; i++ {
			p := sig.Params().At(i)
			if p.Default() == nil {
				l.bug(e.Rparen, e)
				values = append(values, zero(l.typ(p.Type())))
				continue
			}
			var x Expr
			l.inPackage(p, func() { x = l.value(p.Default(), p.Type()) })
			if i < npars-1 {
				// A later default value may call something.
				x = l.settle(x)
			}
			values = append(values, x)
		}
	}
	return values
}

// inPackage runs f with the names and types of the package that declares
// the parameter p, when the program has it: a default value is an
// expression of the package that declares the function, lowered into the
// function that calls it.
func (l *lowerer) inPackage(p *types.Var, f func()) {
	info := l.paramInfo[p] // a parameter of an instance of a generic function
	if info == nil {
		info = l.infos[p.Pkg()]
	}
	if info == nil || info == l.info {
		f()
		return
	}
	saved := l.info
	l.info = info
	f()
	l.info = saved
}

// defaultsMayCall reports whether a default value that the call e of a
// function with the signature sig works out can run code that changes a
// variable.
func (l *lowerer) defaultsMayCall(e *ast.CallExpr, sig *types.Signature) bool {
	if sig.Variadic() || sig.Defaults() == 0 || len(e.Args) >= sig.Params().Len() {
		return false
	}
	given := len(e.Args)
	if tuple, ok := firstType(l, e.Args).(*types.Tuple); ok && len(e.Args) == 1 {
		given = tuple.Len()
	}
	found := false
	for i := given; i < sig.Params().Len(); i++ {
		p := sig.Params().At(i)
		if p.Default() != nil {
			l.inPackage(p, func() { found = found || l.mayCall(p.Default()) })
		}
	}
	return found
}

// receiver lowers the receiver of the method call "x.m(...)", whose
// selection is s (SPEC §6: as in Go). A method with a pointer receiver
// gets x itself when x is a pointer, and the address of x otherwise; a
// method with a value receiver gets what a pointer x points to, or x.
func (l *lowerer) receiver(sel *ast.SelectorExpr, s *types.Selection) Expr {
	if len(s.Path()) > 0 {
		// A method of an embedded field (SPEC §24.3): the field is the
		// receiver.
		field, typ := l.holder(sel, s)
		return l.holderReceiver(field, typ, s.Method())
	}
	_, wantsPointer := s.Method().Signature().Recv().Type().(*types.Pointer)
	switch {
	case wantsPointer && s.Indirect():
		return l.expr(sel.X)
	case wantsPointer:
		return &AddrOf{X: l.place(sel.X)}
	case s.Indirect():
		return &Load{X: &Deref{Ptr: l.follow(l.expr(sel.X))}}
	}
	return l.expr(sel.X)
}

// callResults lowers e, an expression with several values, and returns
// them: a call of a function with several results, or the type assertion
// of "v, ok := x.(T)".
func (l *lowerer) callResults(e ast.Expr) []Expr {
	if values, ok := l.replay[unparen(e)]; ok {
		return append([]Expr(nil), values...)
	}
	switch e := unparen(e).(type) {
	case *ast.CallExpr:
		return l.call(e)
	case *ast.TryExpr:
		if call := tryCall(e); call != nil {
			return l.call(call)
		}
	case *ast.TypeAssertExpr:
		// "v, ok := x.(T)".
		if _, pair := l.typeOf(e).(*types.Tuple); pair {
			return l.typeAssert(e, true)
		}
	case *ast.IndexExpr:
		// "v, ok := m[k]".
		if _, pair := l.typeOf(e).(*types.Tuple); pair && l.mapOf(e.X) != nil {
			return l.mapRead(e, true)
		}
	}
	return []Expr{l.expr(e)}
}

// zeroResults returns zero values for the results of a call that could
// not be lowered.
func (l *lowerer) zeroResults(e *ast.CallExpr) []Expr {
	switch t := l.typeOf(e).(type) {
	case nil:
		return nil
	case *types.Tuple:
		var out []Expr
		for i := 0; i < t.Len(); i++ {
			out = append(out, zero(l.typ(t.At(i).Type())))
		}
		return out
	default:
		if l.info.Types[e].IsVoid() {
			return nil
		}
		return []Expr{zero(l.typ(t))}
	}
}

// isContext reports whether x is the context of the function being
// lowered, as it is passed on to every function that is called. It is the
// same for the whole function, or from its first statement on.
func (l *lowerer) isContext(x Expr) bool {
	load, ok := x.(*Load)
	if !ok {
		return false
	}
	ref, ok := load.X.(*LocalRef)
	return ok && ref.Local == l.ctx
}
