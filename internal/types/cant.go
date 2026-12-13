package types

import (
	"github.com/rm4n0s/varemara/internal/ast"
)

// Functions that can fail (SPEC §9.1). A call of a cant function is used
// in one of three ways: as the operand of try, which gives its results;
// as the right side of an assignment or a declaration whose last place
// takes the error; or, from step 7.3, as the expression of fail. Any
// other use is a mistake: an error is never ignored by accident.

// takeError notes that rhs, the only expression on the right of an
// assignment or a declaration with n places on the left, may give its
// error to the last of them when it is a call of a cant function.
func (check *Checker) takeError(rhs ast.Expr, n int) {
	if call, ok := unparenExpr(rhs).(*ast.CallExpr); ok {
		if check.errorTaken == nil {
			check.errorTaken = map[*ast.CallExpr]int{}
		}
		check.errorTaken[call] = n
	}
}

// cantCall gives x the values of the call e of a function with the
// signature sig, which can fail. Under try they are the results of the
// function. Where an assignment takes the error they are the results and
// the error, the last value. Anywhere else the error would be lost: a
// diagnostic, and the call has its results, so that nothing more is said
// about it.
func (check *Checker) cantCall(x *operand, e *ast.CallExpr, sig *Signature) {
	results := sig.results.Len()
	places, taken := check.errorTaken[e]
	delete(check.errorTaken, e)
	tried := check.tried[e]
	switch {
	case tried:
		delete(check.tried, e)
	case taken && places != results:
		// "v, err := f()", "err := f()", "_ = f()". With another number
		// of places the assignment says how many values there are.
		check.withError(x, e, sig)
		return
	default:
		check.errorf(e.Pos(), "the error of %s is not used (use try, or assign it)", ExprString(e.Fun))
	}
	switch results {
	case 0:
		x.mode = novalue
		x.typ = Typ[Invalid]
		if !tried {
			x.mode = invalid // the mistake is said: nothing more about a value that is none
		}
	case 1:
		x.mode = value
		x.typ = sig.results.vars[0].typ
	default:
		x.mode = value
		x.typ = sig.results
	}
}

// withError gives x the results of the call e of a function with the
// signature sig and, behind them, its error.
func (check *Checker) withError(x *operand, e *ast.CallExpr, sig *Signature) {
	check.info.ErrorCalls[e] = true
	x.mode = value
	if sig.results.Len() == 0 {
		x.typ = Typ[Error]
		return
	}
	vars := make([]*Var, 0, sig.results.Len()+1)
	vars = append(vars, sig.results.vars...)
	vars = append(vars, NewVar(e.Pos(), check.pkg, "", Typ[Error]))
	x.typ = NewTuple(vars...)
}

// writtenAsCant looks at the call e of a function that cannot fail, with
// the signature sig. In generic code one body serves type arguments whose
// method can fail and ones whose method cannot, so there a call of a
// method may be written in the forms of a call that can (SPEC §5.3): under
// try, or with a place for the error, which is nil. It reports whether it
// gave x its values, those with the error among them.
func (check *Checker) writtenAsCant(x *operand, e *ast.CallExpr, sig *Signature) bool {
	if !check.generic || !check.isMethodCall(e.Fun) {
		return false
	}
	results := sig.results.Len()
	places, taken := check.errorTaken[e]
	switch {
	case check.tried[e]:
		// The values of the try are the results.
		delete(check.tried, e)
	case taken && (places == results+1 || places < 0 && results == 0):
		// "v, err := x.m()", "_ = x.m()", and "fail x.m()".
		delete(check.errorTaken, e)
		check.withError(x, e, sig)
		return true
	}
	return false
}

// isMethodCall reports whether fun, what a call calls, names a method: of
// a value, of a type ("T.m"), or of an interface.
func (check *Checker) isMethodCall(fun ast.Expr) bool {
	sel, ok := unparenExpr(fun).(*ast.SelectorExpr)
	if !ok {
		return false
	}
	s := check.info.Selections[sel]
	return s != nil && s.Method() != nil
}

// tryExpr checks "try f(x)" (SPEC §9.1): f can fail, and the function
// that the expression stands in can fail too, because the error of f
// leaves through it. The values are the results of f.
func (check *Checker) tryExpr(x *operand, e *ast.TryExpr) exprKind {
	call, _ := unparenExpr(e.X).(*ast.CallExpr)
	if call == nil {
		check.errorf(e.X.Pos(), "try needs a call of a function that can fail")
		check.use(e.X)
		x.mode = invalid
		x.expr = e
		return statement
	}
	if check.sig == nil || !check.sig.cant {
		check.errorf(e.Pos(), "try in a function without cant: the error of %s has nowhere to go (SPEC §9.1)", ExprString(call.Fun))
	}
	if check.tried == nil {
		check.tried = map[*ast.CallExpr]bool{}
	}
	check.tried[call] = true
	check.rawExpr(x, call)
	if check.tried[call] {
		// Nothing took the mark: no call of a cant function.
		delete(check.tried, call)
		if x.mode != invalid {
			check.errorf(e.Pos(), "try of %s, which cannot fail", ExprString(call))
		}
	}
	x.expr = e
	return statement
}
