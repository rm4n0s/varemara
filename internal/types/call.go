package types

import (
	"go/constant"
	"unicode"

	"github.com/rm4n0s/varemara/internal/ast"
)

// call checks a call expression: a conversion "T(x)", a call of a builtin
// or a call of a function. It says what the call is as a statement.
func (check *Checker) call(x *operand, e *ast.CallExpr) exprKind {
	if fn, name, written, ok := check.genericCallee(e.Fun); ok {
		// A generic function without all of its type arguments: the
		// arguments of the call say what they are (SPEC §5.3).
		return check.genericCall(x, e, fn, name, written)
	}
	check.exprOrType(x, e.Fun)
	switch x.mode {
	case invalid:
		// The arguments are still looked at, for their own mistakes.
		check.use(e.Args...)
		x.expr = e
		return statement

	case typexpr:
		// A conversion.
		T := x.typ
		x.mode = invalid
		if g, isGeneric := T.(*GenericType); isGeneric {
			check.use(e.Args...)
			check.errorf(e.Fun.Pos(), "cannot use the generic type %s without its type arguments: %s[...]", g.obj.name, ExprString(e.Fun))
			x.expr = e
			return conversion
		}
		if iface, isIface := T.Underlying().(*Interface); isIface && constraintOnly(iface) {
			check.use(e.Args...)
			check.errorf(e.Fun.Pos(), "%s", check.constraintOnlyMessage(T, iface))
			x.expr = e
			return conversion
		}
		switch n := len(e.Args); {
		case n == 0:
			check.errorf(e.Rparen, "missing argument in conversion to %s", T)
		case n > 1:
			check.use(e.Args...)
			check.errorf(e.Args[n-1].Pos(), "too many arguments in conversion to %s", T)
		case e.Ellipsis.IsValid():
			check.use(e.Args...)
			check.errorf(e.Ellipsis, "invalid use of ... in conversion to %s", T)
		default:
			check.expr(x, e.Args[0])
			if x.mode != invalid {
				check.conversion(x, T)
			}
		}
		x.expr = e
		return conversion

	case builtin:
		return check.builtinCall(x, e, x.id)
	}

	// A call of a function or of a function value.
	callee := *x
	sig, _ := x.typ.Underlying().(*Signature)
	if sig == nil {
		check.errorf(x.Pos(), invalidOp+"cannot call non-function %s", x)
		check.use(e.Args...)
		x.mode = invalid
		x.expr = e
		return statement
	}

	return check.callFunc(x, e, &callee, sig, nil)
}

// callFunc checks the call e of the function callee, whose type is sig,
// and leaves its result in x. args are the arguments when they were
// checked already, and nil otherwise.
func (check *Checker) callFunc(x *operand, e *ast.CallExpr, callee *operand, sig *Signature, args []*operand) exprKind {
	check.hasCall = true
	if args == nil {
		args = check.argList(e.Args, sig)
	}
	check.arguments(e, callee, sig, args)
	if sig.cant {
		// The values are the results, or the results and the error: it
		// depends on where the call stands (SPEC §9.1).
		check.cantCall(x, e, sig)
		x.val = nil
		x.expr = e
		return statement
	}
	if check.writtenAsCant(x, e, sig) {
		x.val = nil
		x.expr = e
		return statement
	}

	switch sig.results.Len() {
	case 0:
		x.mode = novalue
		x.typ = Typ[Invalid]
	case 1:
		x.mode = value
		x.typ = sig.results.vars[0].typ
	default:
		x.mode = value
		x.typ = sig.results
	}
	x.val = nil
	x.expr = e
	return statement
}

// calleeName names the function of a call for a message.
func calleeName(e *ast.CallExpr) string {
	return ExprString(e.Fun)
}

// calledFunc returns the declared function or method that the callee fun
// of a call names: a function of this or of another package, a method of
// a type, a method of an interface. It returns nil for a function value:
// a variable, a field, the result of a call.
func (check *Checker) calledFunc(fun ast.Expr) *Func {
	switch f := unparenExpr(fun).(type) {
	case *ast.Ident:
		if inst := check.info.Instances[f]; inst != nil {
			return inst // a generic function whose type arguments the call gave
		}
		obj, _ := check.info.Uses[f].(*Func)
		return obj
	case *ast.SelectorExpr:
		if s := check.info.Selections[f]; s != nil {
			return s.Method()
		}
		if inst := check.info.Instances[f.Sel]; inst != nil {
			return inst
		}
		obj, _ := check.info.Uses[f.Sel].(*Func) // pkg.Name
		return obj
	case *ast.IndexExpr:
		// "f[T]": the instance of a generic function.
		if id := instanceIdent(f.X); id != nil {
			return check.info.Instances[id]
		}
	}
	return nil
}

// paramsSummary writes the types of the parameters of sig in
// parentheses, the last one as "...T" for a function that takes any
// number of arguments.
func (check *Checker) paramsSummary(sig *Signature) string {
	var params []Type
	for _, p := range paramsOf(sig) {
		params = append(params, p.typ)
	}
	out := check.typesSummary(params)
	if sig.variadic && len(params) > 0 {
		if s, ok := params[len(params)-1].(*Slice); ok {
			out = check.typesSummary(params[:len(params)-1])
			sep := ""
			if len(params) > 1 {
				sep = ", "
			}
			out = out[:len(out)-1] + sep + "..." + check.typeString(s.elem) + ")"
		}
	}
	return out
}

// arguments checks the arguments args of the call e of a function with
// the signature sig (SPEC §6). A function with a "...T" parameter takes
// any number of arguments for it, or one slice with "..." after it. The
// last parameters with a default value may be left out, from the right,
// in a call that names a declared function or method; a function value
// has no default values.
func (check *Checker) arguments(e *ast.CallExpr, callee *operand, sig *Signature, args []*operand) {
	for _, a := range args {
		if a.mode == invalid {
			return // reported
		}
	}

	spread := e.Ellipsis.IsValid()
	if spread {
		if !sig.variadic {
			check.errorf(e.Ellipsis, "have (...) in call to non-variadic %s", calleeName(e))
			return
		}
		if len(e.Args) == 1 && len(args) > 1 {
			check.errorf(e.Ellipsis, "cannot use ... with the %d results of %s", len(args), e.Args[0])
			return
		}
	}

	fn := check.calledFunc(e.Fun)
	nargs, npars := len(args), sig.params.Len()
	least, most := npars, npars
	switch {
	case sig.variadic && !spread:
		least, most = npars-1, nargs
	case fn != nil:
		least = npars - sig.defaults
	}
	if nargs < least || nargs > most {
		qualifier := "not enough"
		pos := e.Rparen
		if nargs > most {
			qualifier = "too many"
			pos = args[most].Pos()
		} else if nargs > 0 {
			pos = args[nargs-1].Pos()
		}
		note := ""
		if fn == nil && sig.defaults > 0 && nargs < npars && nargs >= npars-sig.defaults {
			note = " (a function value has no default values)"
		}
		check.errorf(pos, "%s arguments in call to %s%s: have %s, want %s", qualifier, calleeName(e), note,
			check.typesSummary(operandTypes(args)), check.paramsSummary(sig))
		return
	}

	for i, a := range args {
		T := sig.params.vars[min(i, npars-1)].typ
		if sig.variadic && !spread && i >= npars-1 {
			T = T.(*Slice).elem
		}
		check.assignment(a, T, "argument")
	}

	// The default values that the call uses are worked out here, in the
	// caller. Inside a default value that makes the two functions need
	// each other (defaultCycles).
	if nargs < npars && !sig.variadic && fn != nil && check.defaultOf != nil {
		check.defaultCalls[check.defaultOf] = append(check.defaultCalls[check.defaultOf], fn)
	}
}

// paramsOf returns the parameters of sig, which may have none.
func paramsOf(sig *Signature) []*Var {
	if sig.params == nil {
		return nil
	}
	return sig.params.vars
}

// noDefaults reports the default values in the type of a function value:
// only a declared function or method has them, because the caller works
// them out and must know which function it calls (SPEC §6).
func (check *Checker) noDefaults(sig *Signature) {
	for _, p := range paramsOf(sig) {
		if p.dflt != nil {
			check.errorf(p.dflt.Pos(), "a function type has no default values: only the parameters of a declared function or method have them (SPEC §6)")
			p.dflt = nil
		}
	}
	sig.defaults = 0
}

// defaultValues checks the default values of the parameters of the
// declared function or method fn, whose type is sig (SPEC §6). A default
// value is an expression of the package: it is checked where the package
// declares its names, so it sees those and nothing of the function, and
// it must be a value that the parameter takes. That happens when every
// declaration has its type, like the body of a function.
func (check *Checker) defaultValues(fn *Func, sig *Signature) {
	if sig.defaults == 0 {
		return
	}
	// The scope of the file: the default value sees the names of the
	// package and of the imports of its file.
	scope := check.scope
	for scope.parent != nil && scope.parent != check.pkg.scope && scope.parent != Universe {
		scope = scope.parent
	}
	decl := check.decl
	check.defaultFuncs = append(check.defaultFuncs, fn)
	check.later(func() {
		saved := check.context
		savedFn := check.defaultOf
		check.context = context{decl: decl, scope: scope}
		check.defaultOf = fn
		defer func() {
			check.context = saved
			check.defaultOf = savedFn
		}()
		checked := map[ast.Expr]bool{} // "a, b int = f()" has one expression for two parameters
		for _, p := range paramsOf(sig) {
			if p.dflt == nil || checked[p.dflt] {
				continue
			}
			checked[p.dflt] = true
			var x operand
			check.exprFor(&x, p.dflt, p.typ) // a route of one step, where a route is declared
			check.assignment(&x, p.typ, "default value")
		}
	})
}

// defaultCycles reports the functions whose default values need each
// other: a default value of f that calls g without an argument that g
// has a default value for, where that default value calls f in the same
// way. Every such call would work out the default values of the other
// without an end.
func (check *Checker) defaultCycles() {
	const (
		white = iota
		grey
		black
	)
	state := map[*Func]int{}
	var path []*Func
	var visit func(fn *Func)
	visit = func(fn *Func) {
		state[fn] = grey
		path = append(path, fn)
		for _, next := range check.defaultCalls[fn] {
			switch state[next] {
			case white:
				visit(next)
			case grey:
				// The cycle: from next to fn and back to next.
				start := 0
				for i, f := range path {
					if f == next {
						start = i
					}
				}
				names := ""
				for _, f := range path[start:] {
					names += f.name + " -> "
				}
				check.errorf(next.pos, "the default values of %s need themselves: %s%s", next.name, names, next.name)
			}
		}
		path = path[:len(path)-1]
		state[fn] = black
	}
	for _, fn := range check.defaultFuncs {
		if state[fn] == white {
			visit(fn)
		}
	}
}

// exprList checks a list of expressions that are the values of something:
// one value each, or one call whose results are the values ("f(g())").
func (check *Checker) exprList(list []ast.Expr) []*operand {
	if len(list) == 1 {
		return check.multiExpr(list[0])
	}
	return check.operandsOf(list)
}

// argList is exprList for the arguments of a call of a function with the
// signature sig: where a parameter is a route, an argument that names
// one function, method or tag is a route of one step (SPEC §8.6), also
// when the name could not stand there as a value: a generic function, a
// method with a pointer receiver.
func (check *Checker) argList(list []ast.Expr, sig *Signature) []*operand {
	n := sig.params.Len()
	out := make([]*operand, 0, len(list))
	for i, e := range list {
		x := new(operand)
		if n > 0 {
			T := sig.params.vars[min(i, n-1)].typ
			if s, ok := T.(*Slice); ok && sig.variadic && i >= n-1 {
				T = s.elem
			}
			if T != nil && isRoute(T) && check.oneStepRoute(x, e) {
				out = append(out, x)
				continue
			}
		}
		if len(list) == 1 {
			return check.multiExpr(e)
		}
		check.expr(x, e)
		out = append(out, x)
	}
	return out
}

// operandsOf checks every expression of list as one value.
func (check *Checker) operandsOf(list []ast.Expr) []*operand {
	out := make([]*operand, len(list))
	for i, e := range list {
		x := new(operand)
		check.expr(x, e)
		out[i] = x
	}
	return out
}

// multiExpr checks e, which may be a call with several results, and
// returns its values. A call without a result gives one invalid operand,
// after the diagnostic.
func (check *Checker) multiExpr(e ast.Expr) []*operand {
	var x operand
	check.rawExpr(&x, e)
	switch x.mode {
	case novalue:
		check.errorf(x.Pos(), "%s used as value", &x)
		x.mode = invalid
	case builtin:
		check.errorf(x.Pos(), "%s must be called", &x)
		x.mode = invalid
	case typexpr:
		check.errorf(x.Pos(), "%s is not an expression", &x)
		x.mode = invalid
	}
	if t, ok := x.typ.(*Tuple); ok && x.mode != invalid {
		list := make([]*operand, t.Len())
		for i, v := range t.vars {
			list[i] = &operand{mode: value, expr: e, typ: v.typ}
		}
		return list
	}
	return []*operand{&x}
}

// use checks expressions whose values are not needed, so that their own
// mistakes are reported and their names are recorded as used. It reports
// whether they are fine.
func (check *Checker) use(args ...ast.Expr) bool {
	ok := true
	for _, arg := range args {
		if arg == nil {
			continue
		}
		var x operand
		check.rawExpr(&x, arg)
		if x.mode == invalid {
			ok = false
		}
	}
	return ok
}

// conversion checks the conversion of x to the type T.
func (check *Checker) conversion(x *operand, T Type) {
	if check.noIfaceTag(x) {
		return
	}
	constArg := x.mode == constant_

	ok := false
	cause := ""
	switch {
	case x.isNil():
		ok = hasNil(T)
		if ok {
			x.mode = value
		}

	case constArg && isConstType(T):
		// A constant conversion.
		t := T.Underlying().(*Basic)
		switch {
		case representableConst(x.val, check, t, &x.val):
			ok = true
		case isInteger(x.typ) && isString(t):
			// string(65) is "A", for constants only (SPEC §5).
			codepoint := unicode.ReplacementChar
			if i, isUint := constant.Uint64Val(x.val); isUint && i <= unicode.MaxRune {
				codepoint = rune(i)
			}
			x.val = constant.MakeString(string(codepoint))
			ok = true
		}
		// An integer constant that an integer type cannot hold.
		if !ok && isInteger(x.typ) && isInteger(t) {
			check.errorf(x.Pos(), "constant %s overflows %s", x.val, T)
			x.mode = invalid
			return
		}
		if !ok && isComplex(x.typ) && !isComplex(t) && constant.Sign(constant.Imag(x.val)) != 0 {
			cause = "its imaginary part is not 0"
		}

	default:
		ok, cause = check.convertibleTo(x, T)
		if ok {
			x.mode = value
		}
	}

	if !ok {
		if cause != "" {
			check.errorf(x.Pos(), "cannot convert %s to type %s: %s", x, T, cause)
		} else {
			check.errorf(x.Pos(), "cannot convert %s to type %s", x, T)
		}
		x.mode = invalid
		return
	}

	// The argument has its final type: the conversion gives an untyped
	// value its type.
	if isUntyped(x.typ) {
		final := T
		switch {
		case isInterface(T) || constArg && !isConstType(T) || x.isNil():
			final = Default(x.typ)
		case x.mode == constant_ && isInteger(x.typ) && isString(T):
			final = x.typ
		case isRoute(T):
			// The argument is a string, which the conversion makes a
			// route: a string constant is none by itself (SPEC §8.6).
			final = Default(x.typ)
		}
		check.updateExprType(x.expr, final, true)
	}
	x.typ = T
}

// convertibleTo reports whether the value x, which is not a constant that
// the type T can hold, can be converted to T, and may say why not.
func (check *Checker) convertibleTo(x *operand, T Type) (bool, string) {
	ok, cause := check.assignableTo(x, T)
	if ok {
		return true, ""
	}
	if isInterface(T) || isInterface(x.typ) {
		return false, cause // the method that is missing, or the need for an assertion
	}

	V := x.typ
	Vu := V.Underlying()
	Tu := T.Underlying()

	// The same underlying type; the tags of fields do not count (P34).
	if IdenticalIgnoreTags(Vu, Tu) {
		return true, ""
	}

	// Pointers to types with the same underlying type.
	if V, ok := V.(*Pointer); ok {
		if T, ok := T.(*Pointer); ok {
			if IdenticalIgnoreTags(V.base.Underlying(), T.base.Underlying()) {
				return true, ""
			}
		}
	}

	// Numbers: integers and floats convert to one another, and a complex
	// number to the other complex type. Nothing else does (SPEC §24.5): the
	// parts of a complex number are made and read with complex, real and
	// imag.
	if isIntegerOrFloat(Vu) && isIntegerOrFloat(Tu) {
		return true, ""
	}
	if isComplex(Vu) && isComplex(Tu) {
		return true, ""
	}
	if cause := complexConversion(x, Vu, Tu); cause != "" {
		return false, cause
	}

	// SPEC §14.4: any pointer converts to unsafe.Pointer and back, and
	// unsafe.Pointer converts to and from uintptr.
	if isUnsafePointer(Tu) && (isPointer(Vu) || isUintptr(Vu)) {
		return true, ""
	}
	if isUnsafePointer(Vu) && (isPointer(Tu) || isUintptr(Tu)) {
		return true, ""
	}

	if cause := vectorConversion(V, T); cause != "" {
		return false, cause
	}

	// A route is a text (SPEC §8.6): it converts to a string and back.
	if isString(Vu) && isString(Tu) {
		return true, ""
	}

	// An error, a tag and a place are each one pointer (SPEC §21). The
	// package runtime makes them and reads what they point to; no other
	// package can: there is no way to make an error but fail (§9.2).
	if check.pkg != nil && check.pkg.path == runtimePath {
		if isUnsafePointer(Tu) && isOnePointer(Vu) || isUnsafePointer(Vu) && isOnePointer(Tu) {
			return true, ""
		}
	}

	// SPEC §5: no conversion allocates. The package strings has a function
	// with an allocator for each, and the message names it.
	if isString(Tu) && isInteger(Vu) {
		return false, "only a constant number converts to a string; use strings.FromRune for a character, or the package strconv for the digits of a number"
	}
	switch {
	case isString(Tu) && isSliceOf(Vu, Byte):
		return false, "use strings.FromBytes"
	case isString(Tu) && isSliceOf(Vu, Rune):
		return false, "use strings.FromRunes"
	case isString(Vu) && isSliceOf(Tu, Byte):
		return false, "use strings.Bytes"
	case isString(Vu) && isSliceOf(Tu, Rune):
		return false, "use strings.Runes"
	}
	return false, ""
}

// complexConversion says why a number of type V does not convert to the
// type T when one of them is a complex type and the other is not, or
// returns "" for any other pair.
func complexConversion(x *operand, V, T Type) string {
	arg := ExprString(x.expr)
	switch {
	case isComplex(V) && isNumeric(T):
		what := "float"
		if isInteger(T) {
			what = "integer"
		}
		return "a complex number has no " + what + " value; use real(" + arg + ") or imag(" + arg + ")"
	case isNumeric(V) && isComplex(T):
		if isInteger(V) {
			return "use complex(float64(" + arg + "), 0)"
		}
		return "use complex(" + arg + ", 0)"
	}
	return ""
}

// runtimePath is the import path of the package runtime.
const runtimePath = "runtime"

// isOnePointer reports whether t is error, tag or place: a value that
// the runtime makes, one pointer.
func isOnePointer(t Type) bool {
	b, ok := t.Underlying().(*Basic)
	return ok && (b.kind == Error || b.kind == Tag || b.kind == Place)
}

// isUnsafePointer reports whether t is unsafe.Pointer.
func isUnsafePointer(t Type) bool {
	b, ok := t.Underlying().(*Basic)
	return ok && b.kind == UnsafePointer
}

// isUintptr reports whether t is uintptr.
func isUintptr(t Type) bool {
	b, ok := t.Underlying().(*Basic)
	return ok && b.kind == Uintptr
}

// isSliceOf reports whether t is a slice whose elements are of the basic
// kind, byte or rune: one of the four types that Go converts to and from
// a string.
func isSliceOf(t Type, kind BasicKind) bool {
	s, ok := t.(*Slice)
	if !ok {
		return false
	}
	b, ok := s.elem.Underlying().(*Basic)
	return ok && b.kind == kind
}
