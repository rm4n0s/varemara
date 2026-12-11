package types

import "github.com/rm4n0s/varemara/internal/ast"

// branch (SPEC §8.3). "branch(name)" gives the step of the function it
// stands in the name, in every route that is read from then on until the
// function returns; called again in the same function, it adds a step
// with the new name below. It is a statement of its own.

// branchCall returns the call that e is when it calls the predeclared
// function branch, or nil.
func (check *Checker) branchCall(e ast.Expr) *ast.CallExpr {
	call, ok := unparenExpr(e).(*ast.CallExpr)
	if !ok {
		return nil
	}
	id, ok := unparenExpr(call.Fun).(*ast.Ident)
	if !ok {
		return nil
	}
	if b, isBuiltin := check.lookup(id).(*Builtin); !isBuiltin || b.id != builtinBranch {
		return nil
	}
	return call
}

// branchName checks the statement "branch(name)": one argument, a
// string. Every call has one hidden frame in its function, so a call
// that could run twice in one call of the function is refused: branch
// may not stand in a loop. ctxt is what the statements around it allow.
func (check *Checker) branchName(ctxt stmtContext, e *ast.CallExpr) {
	id := unparenExpr(e.Fun).(*ast.Ident)
	check.recordUse(id, check.lookup(id))
	check.hasCall = true
	switch {
	case e.Ellipsis.IsValid():
		check.use(e.Args...)
		check.errorf(e.Ellipsis, invalidOp+"invalid use of ... with built-in branch")
		return
	case len(e.Args) != 1:
		check.use(e.Args...)
		qualifier, pos := "not enough", e.Rparen
		if len(e.Args) > 1 {
			qualifier, pos = "too many", e.Args[1].Pos()
		}
		check.errorf(pos, "%s arguments for branch (expected 1, found %d)", qualifier, len(e.Args))
		return
	}
	var x operand
	check.expr(&x, e.Args[0])
	if x.mode != invalid {
		check.assignment(&x, Typ[String], "argument to branch")
	}
	if ctxt&continueOk != 0 {
		check.errorf(e.Pos(), "branch in a loop: move the loop body into a function")
	}
	if check.pkg.noStep {
		check.errorf(e.Pos(), "branch in a package with //vare:nostep: its functions are no steps, and have none to name (SPEC §12.3)")
	}
}

// givesNames reports whether a function of the program calls branch: a
// step of a route in the source may then be a name that branch gives.
// Which names the program gives, and below which functions, is known to
// the check of the whole program (SPEC §8.6).
func (check *Checker) givesNames() bool {
	for _, p := range check.program() {
		if p.branches {
			return true
		}
	}
	return false
}

// callsBranch reports whether one of the files has a call of something
// with the name branch. It is asked before the bodies are checked, and
// may say yes for a function of the program with that name: the answer
// only makes the checker leave a name to the check of the whole program.
func callsBranch(files []*ast.File) bool {
	found := false
	for _, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok {
				if id, ok := unparenExpr(call.Fun).(*ast.Ident); ok && id.Name == "branch" {
					found = true
				}
			}
			return !found
		})
	}
	return found
}
