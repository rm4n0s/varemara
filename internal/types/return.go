package types

import (
	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/token"
)

// isTerminating reports whether the statement s ends the function it
// stands in, in the sense of Go's specification ("terminating
// statements"): a function with results must end with one. label is the
// label of s, or "".
func (check *Checker) isTerminating(s ast.Stmt, label string) bool {
	switch s := s.(type) {
	case *ast.LabeledStmt:
		return check.isTerminating(s.Stmt, s.Label.Name)

	case *ast.ExprStmt:
		// A call of the builtin panic.
		if call, ok := unparenExpr(s.X).(*ast.CallExpr); ok && check.isPanic[call] {
			return true
		}

	case *ast.ReturnStmt:
		return true

	case *ast.FailStmt:
		// "fail Tag(...)" always leaves the function; "fail e" goes on
		// when e is nil (SPEC §9.2).
		return s.Call != nil

	case *ast.BranchStmt:
		return s.Tok == token.Fallthrough

	case *ast.BlockStmt:
		return check.isTerminatingList(s.List, "")

	case *ast.IfStmt:
		return s.Else != nil && check.isTerminating(s.Body, "") && check.isTerminating(s.Else, "")

	case *ast.SwitchStmt:
		return check.isTerminatingSwitch(s.Body, label)

	case *ast.TypeSwitchStmt:
		return check.isTerminatingSwitch(s.Body, label)

	case *ast.ForStmt:
		// A loop without a condition that no break leaves.
		return s.Cond == nil && !hasBreak(s.Body, label, true)
	}
	return false
}

func (check *Checker) isTerminatingList(list []ast.Stmt, label string) bool {
	// Empty statements at the end do not count.
	for i := len(list) - 1; i >= 0; i-- {
		if _, ok := list[i].(*ast.EmptyStmt); !ok {
			return check.isTerminating(list[i], label)
		}
	}
	return false
}

func (check *Checker) isTerminatingSwitch(body *ast.BlockStmt, label string) bool {
	hasDefault := false
	for _, s := range body.List {
		cc, ok := s.(*ast.CaseClause)
		if !ok {
			return false
		}
		if cc.List == nil {
			hasDefault = true
		}
		if !check.isTerminatingList(cc.Body, "") || hasBreakList(cc.Body, label, true) {
			return false
		}
	}
	return hasDefault
}

// HasBreak reports whether s, the body of a loop or a clause of a switch with the
// label given, or "", has a break that leaves that loop or switch.
func HasBreak(s ast.Stmt, label string) bool { return hasBreak(s, label, true) }

// hasBreak reports whether s has a break that leaves the statement with
// the given label: a break with that label, or, when implicit is set, a
// break without a label that is not inside another loop or switch.
func hasBreak(s ast.Stmt, label string, implicit bool) bool {
	switch s := s.(type) {
	case *ast.LabeledStmt:
		return hasBreak(s.Stmt, label, implicit)

	case *ast.BranchStmt:
		if s.Tok == token.Break {
			if s.Label == nil {
				return implicit
			}
			return s.Label.Name == label
		}

	case *ast.BlockStmt:
		return hasBreakList(s.List, label, implicit)

	case *ast.IfStmt:
		return hasBreak(s.Body, label, implicit) || s.Else != nil && hasBreak(s.Else, label, implicit)

	case *ast.CaseClause:
		return hasBreakList(s.Body, label, implicit)

	case *ast.ResumeStmt:
		return hasBreak(s.Body, label, implicit)

	case *ast.SwitchStmt:
		return label != "" && hasBreak(s.Body, label, false)

	case *ast.TypeSwitchStmt:
		return label != "" && hasBreak(s.Body, label, false)

	case *ast.ForStmt:
		return label != "" && hasBreak(s.Body, label, false)

	case *ast.RangeStmt:
		return label != "" && hasBreak(s.Body, label, false)
	}
	return false
}

func hasBreakList(list []ast.Stmt, label string, implicit bool) bool {
	for _, s := range list {
		if hasBreak(s, label, implicit) {
			return true
		}
	}
	return false
}

// unparenExpr returns x without the parentheses around it.
func unparenExpr(x ast.Expr) ast.Expr {
	for {
		p, ok := x.(*ast.ParenExpr)
		if !ok {
			return x
		}
		x = p.X
	}
}
