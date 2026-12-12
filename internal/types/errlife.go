package types

import (
	"strings"

	"github.com/rm4n0s/varemara/internal/ast"
)

// The life of an error (SPEC §9.6). A variable of the type error holds
// its error: the error is freed when the block of a local variable ends,
// and it moves, leaving the variable nil, when it is assigned, stored,
// returned or passed on with "fail e". Both are the work of the lowering.
// The checker knows the variables that hold nothing, because they only
// look at an error that something else holds, and refuses what would
// give such an error a second holder: storing it, returning it, passing
// it on, freeing it, and assigning to the variable.

// A lentKind says why a variable does not hold the error that it has.
type lentKind uint8

const (
	lentParam      lentKind = iota + 1 // a parameter: the caller holds the error
	lentRange                          // the variable of a range: the element holds it
	lentTypeSwitch                     // the variable of a type switch: the interface holds it
	lentAssertion                      // the variable of "err, ok := v.(error)": the interface holds it
)

// lentError returns the variable that e names when it only looks at its
// error, and nil for any other expression.
func (check *Checker) lentError(e ast.Expr) *Var {
	id, ok := unparenExpr(e).(*ast.Ident)
	if !ok {
		return nil
	}
	v, _ := check.info.Uses[id].(*Var)
	if v == nil || v.lent == 0 || v.typ == nil || !HoldsError(v.typ) {
		return nil
	}
	return v
}

// kept reports a variable e that is lent and would be kept: verb says
// how ("store", "return", "pass on", "free", "assign to"). It returns
// false after a diagnostic.
func (check *Checker) kept(e ast.Expr, verb string) bool {
	v := check.lentError(e)
	if v == nil {
		return true
	}
	why := "a parameter is lent: the caller still holds the error"
	switch v.lent {
	case lentRange:
		why = "the variable of a range is lent: the element still holds the error"
	case lentTypeSwitch:
		why = "the variable of a type switch is lent: the interface still holds the error"
	case lentAssertion:
		why = "the variable of a type assertion is lent: the interface still holds the error"
	}
	if verb == "assign to" || verb == "free" {
		check.errorf(e.Pos(), "cannot %s %s: %s (SPEC §9.6)", verb, v.name, why)
	} else {
		check.errorf(e.Pos(), "cannot %s %s: %s (use %s.Clone())", verb, v.name, why, v.name)
	}
	return false
}

// asserted reports whether x is the error that a type assertion found in an
// interface, v.(error), which still holds it.
func asserted(x *operand) bool {
	if x.mode == invalid || x.expr == nil || x.typ == nil || !HoldsError(x.typ) {
		return false
	}
	a, _ := unparenExpr(x.expr).(*ast.TypeAssertExpr)
	return a != nil && a.Type != nil
}

// unconverted returns what e converts to error or to an interface, through
// every such conversion: the conversion makes no error, so "error(x)" and
// "any(x)" have the one that x has. A conversion to another type,
// "unsafe.Pointer(x)", looks at it and holds nothing.
func (check *Checker) unconverted(e ast.Expr) ast.Expr {
	for {
		call, ok := unparenExpr(e).(*ast.CallExpr)
		if !ok || len(call.Args) != 1 || !check.info.Types[call.Fun].IsType() || !CarriesError(check.info.Types[call.Fun].Type) {
			return unparenExpr(e)
		}
		e = call.Args[0]
	}
}

// keptValue is kept for the value x, which may also be an assertion, and
// either of the two under conversions.
func (check *Checker) keptValue(x *operand, verb string) bool {
	if x.mode == invalid || x.expr == nil {
		return true
	}
	e := check.unconverted(x.expr)
	if a, ok := e.(*ast.TypeAssertExpr); ok && a.Type != nil {
		// The type of x, or of what x converts: that of the assertion in
		// "v, ok = a.(error)" is recorded as its two values.
		t := x.typ
		if e != unparenExpr(x.expr) {
			t = check.info.Types[a].Type
		}
		if t != nil && HoldsError(t) {
			what := ExprString(e)
			check.errorf(x.Pos(), "cannot %s %s: the interface still holds the error (use %s.Clone())", verb, what, what)
			return false
		}
	}
	return check.kept(e, verb)
}

// keeps returns how the value of an assignment in the context given is
// kept, or "" when it is only looked at: the argument of a call is lent
// (SPEC §9.6), but what append adds is stored.
func keeps(context string) string {
	switch {
	case context == "return statement":
		return "return"
	case context == "argument to append":
		return "store"
	case strings.HasPrefix(context, "argument"), context == "default value", context == "switch expression",
		context == "map index", context == "constant declaration", context == "assignment to _ identifier":
		return ""
	}
	return "store"
}

// failError checks "fail e" (SPEC §9.2, P5): e is an error, which leaves
// through the function when it is not nil. "fail f()" passes on the
// error of a function f that can fail and has no results.
func (check *Checker) failError(s *ast.FailStmt) {
	if check.sig == nil || !check.sig.cant {
		check.errorf(s.Pos(), "fail in a function without cant: the function cannot fail (SPEC §9.1)")
	}
	if call, ok := unparenExpr(s.X).(*ast.CallExpr); ok {
		// The error is the value: one place, for a function without
		// results. With results the number never matches, and the
		// values say so below.
		check.takeError(call, -1)
	}
	values := check.multiExpr(s.X)
	if len(values) != 1 {
		if len(values) > 1 && values[0].mode != invalid {
			check.errorf(s.X.Pos(), "fail passes on one error: %s has results (use try)", ExprString(s.X))
		}
		return
	}
	x := values[0]
	switch {
	case x.mode == invalid:
	case x.isNil():
		check.errorf(x.Pos(), "fail of nil does nothing: fail passes on an error, or makes one with a tag, fail Tag(\"message\")")
	case !isErrorType(x.typ):
		check.errorf(x.Pos(), "cannot fail with %s: fail passes on an error, or makes one with a tag, fail Tag(\"message\")", x)
	default:
		check.keptValue(x, "pass on")
	}
}

// isTagType reports whether t is tag, or a type made of it.
func isTagType(t Type) bool {
	b, ok := t.Underlying().(*Basic)
	return ok && b.kind == Tag
}

// isErrorType reports whether t is error, or a type made of it.
func isErrorType(t Type) bool {
	b, ok := t.Underlying().(*Basic)
	return ok && b.kind == Error
}
