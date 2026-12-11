package types

import "github.com/rm4n0s/varemara/internal/ast"

// Places (SPEC §8.4). "here()" keeps the route of the moment as a value
// of the type place, and "resume p { ... }" runs a block under it.

// builtinHere checks "here()" and "here(a)": a place with the route of
// the function, whose memory comes from a, or from context.allocator.
func (check *Checker) builtinHere(x *operand, e *ast.CallExpr) exprKind {
	x.mode = invalid
	if !check.argCount(e, "here", 0, 1) {
		return expression
	}
	check.hasCall = true
	if len(e.Args) == 1 {
		var a operand
		check.expr(&a, e.Args[0])
		if !check.allocatorArg(&a, "here") {
			return expression
		}
	}
	x.mode = value
	x.typ = Typ[Place]
	return expression
}

// isPlaceType reports whether t is place, or a type made of it.
func isPlaceType(t Type) bool {
	if t == nil {
		return false
	}
	b, ok := t.Underlying().(*Basic)
	return ok && b.kind == Place
}

// resumeStmt checks "resume p { ... }": p is a place, and the block is a
// block of the function it stands in, which a break, a continue and a
// return leave as they leave any block. ctxt is what the statement
// around it allows.
func (check *Checker) resumeStmt(ctxt stmtContext, s *ast.ResumeStmt) {
	var x operand
	check.expr(&x, s.Place)
	if x.mode != invalid && !isPlaceType(x.typ) {
		check.errorf(x.Pos(), "resume needs a place, what here() returns; found %s", &x)
	}
	if s.Body == nil {
		return
	}
	check.openScope(s.Body, "resume")
	check.stmtList(ctxt, s.Body.List)
	check.closeScope()
}
