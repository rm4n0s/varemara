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
		check.info.ErrorCalls[e] = true
		if results == 0 {
			x.mode = value
			x.typ = Typ[Error]
			return
		}
		vars := make([]*Var, 0, results+1)
		vars = append(vars, sig.results.vars...)
		vars = append(vars, NewVar(e.Pos(), check.pkg, "", Typ[Error]))
		x.mode = value
		x.typ = NewTuple(vars...)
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

// errorMembers are the names of what an error holds (SPEC §9.3).
var errorMembers = map[string]bool{
	"Tag": true, "Message": true, "Route": true, "HasRoute": true, "Trace": true,
	"Int": true, "Float": true, "Bool": true, "String": true, "TagOf": true,
	"Keys": true, "Clone": true, "Full": true,
}
