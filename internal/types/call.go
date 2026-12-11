package types

import (
	"go/constant"
	"unicode"

	"github.com/rm4n0s/varemara/internal/ast"
)

// call checks a call expression: a conversion "T(x)", a call of a builtin
// or a call of a function. It says what the call is as a statement.
func (check *Checker) call(x *operand, e *ast.CallExpr) exprKind {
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

	check.hasCall = true
	if sig.cant {
		// Without try, a call of a function that can fail has the error as
		// one more value (SPEC §9.2): step 7.2.
		check.use(e.Args...)
		check.notYet(e.Pos(), "a call of a function that can fail", "7.2")
		x.mode = invalid
		x.expr = e
		return statement
	}
	args := check.exprList(e.Args)
	check.arguments(e, &callee, sig, args)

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

// arguments checks the arguments args of the call e of a function with
// the signature sig.
func (check *Checker) arguments(e *ast.CallExpr, callee *operand, sig *Signature, args []*operand) {
	for _, a := range args {
		if a.mode == invalid {
			return // reported
		}
	}

	if sig.variadic || sig.defaults > 0 {
		check.notYet(e.Pos(), "a call of a function with a ... parameter or with default values", "4.4")
		return
	}
	if e.Ellipsis.IsValid() {
		check.errorf(e.Ellipsis, "have (...) in call to non-variadic %s", calleeName(e))
		return
	}

	nargs, npars := len(args), sig.params.Len()
	if nargs != npars {
		qualifier := "not enough"
		pos := e.Rparen
		if nargs > npars {
			qualifier = "too many"
			pos = args[npars].Pos()
		} else if nargs > 0 {
			pos = args[nargs-1].Pos()
		}
		var params []Type
		for i := 0; i < npars; i++ {
			params = append(params, sig.params.vars[i].typ)
		}
		check.errorf(pos, "%s arguments in call to %s: have %s, want %s", qualifier, calleeName(e),
			check.typesSummary(operandTypes(args)), check.typesSummary(params))
		return
	}

	for i, a := range args {
		check.assignment(a, sig.params.vars[i].typ, "argument")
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

	// The same underlying type.
	if Identical(Vu, Tu) {
		return true, ""
	}

	// Pointers to types with the same underlying type.
	if V, ok := V.(*Pointer); ok {
		if T, ok := T.(*Pointer); ok {
			if Identical(V.base.Underlying(), T.base.Underlying()) {
				return true, ""
			}
		}
	}

	// Numbers.
	if isNumeric(Vu) && isNumeric(Tu) {
		return true, ""
	}

	// SPEC §14.4: any pointer converts to unsafe.Pointer and back, and
	// unsafe.Pointer converts to and from uintptr.
	if isUnsafePointer(Tu) && (isPointer(Vu) || isUintptr(Vu)) {
		return true, ""
	}
	if isUnsafePointer(Vu) && (isPointer(Tu) || isUintptr(Tu)) {
		return true, ""
	}

	// SPEC §5: no conversion allocates.
	if isString(Tu) && isInteger(Vu) {
		return false, "only a constant number converts to a string; use the package strings or strconv"
	}
	if isString(Vu) || isString(Tu) {
		if isByteOrRuneSlice(Vu) || isByteOrRuneSlice(Tu) {
			return false, "use the package strings"
		}
	}
	return false, ""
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

// isByteOrRuneSlice reports whether t is []byte or []rune.
func isByteOrRuneSlice(t Type) bool {
	s, ok := t.(*Slice)
	if !ok {
		return false
	}
	b, ok := s.elem.Underlying().(*Basic)
	return ok && (b.kind == Byte || b.kind == Rune)
}
