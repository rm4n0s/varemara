package lower

import (
	"go/constant"
	"math"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/token"
)

// How often a loop runs at most, for the file that a tool for times reads (SPEC §22.9).
// Three forms have a limit: a range over a constant number, a range over an array, and
// "for i := a; i < b; i += c" with constants, whose body leaves i alone. Nothing else is
// looked into: for another loop the user of the tool gives the limit.

// constInt returns the value of an expression that is a constant integer.
func (l *lowerer) constInt(e ast.Expr) (int64, bool) {
	tv := l.info.Types[unparen(e)]
	if tv.Value == nil {
		return 0, false
	}
	v := constant.ToInt(tv.Value)
	if v.Kind() != constant.Int {
		return 0, false
	}
	return constant.Int64Val(v)
}

// forLimit returns the most times that the body of the statement runs.
func (l *lowerer) forLimit(s *ast.ForStmt) (int64, bool) {
	// i := a
	init, ok := s.Init.(*ast.AssignStmt)
	if !ok || init.Tok != token.Define || len(init.Lhs) != 1 || len(init.Rhs) != 1 {
		return 0, false
	}
	name, ok := init.Lhs[0].(*ast.Ident)
	if !ok {
		return 0, false
	}
	first, ok := l.constInt(init.Rhs[0])
	if !ok {
		return 0, false
	}
	// i < b
	cond, ok := unparen(s.Cond).(*ast.BinaryExpr)
	if !ok || !isName(cond.X, name.Name) {
		return 0, false
	}
	end, ok := l.constInt(cond.Y)
	if !ok {
		return 0, false
	}
	// i++, i += c
	step, ok := l.forStep(s.Post, name.Name)
	if !ok {
		return 0, false
	}
	of, ok := l.typ(l.info.Defs[name].Type()).(*Int)
	if !ok || changes(s.Body, name.Name) {
		return 0, false
	}
	// The last value that the condition lets through.
	switch cond.Op {
	case token.Lss:
		if end == math.MinInt64 {
			return 0, false
		}
		end--
	case token.Gtr:
		if end == math.MaxInt64 {
			return 0, false
		}
		end++
	case token.Leq, token.Geq:
	default:
		return 0, false
	}
	up := cond.Op == token.Lss || cond.Op == token.Leq
	switch {
	case step == 0 || up != (step > 0):
		return 0, false
	case up && first > end || !up && first < end:
		return 0, true
	}
	distance := uint64(end) - uint64(first)
	size := uint64(step)
	if !up {
		distance, size = -distance, -size
	}
	times := distance / size
	if times >= math.MaxInt64 {
		return 0, false
	}
	// The value that ends the loop must be one of the type: otherwise the variable
	// wraps around, and the loop goes on.
	if last := first + int64(times)*step; !fits(of, last, step) {
		return 0, false
	}
	return int64(times) + 1, true
}

// forStep returns what the statement behind a loop adds to the variable.
func (l *lowerer) forStep(post ast.Stmt, name string) (int64, bool) {
	switch s := post.(type) {
	case *ast.IncDecStmt:
		if !isName(s.X, name) {
			return 0, false
		}
		if s.Tok == token.Inc {
			return 1, true
		}
		return -1, true
	case *ast.AssignStmt:
		if len(s.Lhs) != 1 || len(s.Rhs) != 1 || !isName(s.Lhs[0], name) {
			return 0, false
		}
		n, ok := l.constInt(s.Rhs[0])
		if !ok || n == math.MinInt64 {
			return 0, false
		}
		switch s.Tok {
		case token.AddAssign:
			return n, true
		case token.SubAssign:
			return -n, true
		}
	}
	return 0, false
}

// fits reports whether last+step is a value of the type.
func fits(t *Int, last, step int64) bool {
	low, high := int64(math.MinInt64), int64(math.MaxInt64)
	switch {
	case t.Signed:
		low, high = low>>(64-t.Bits), high>>(64-t.Bits)
	case t.Bits < 64:
		low, high = 0, 1<<t.Bits-1
	default:
		low = 0 // a variable of 64 bits without a sign has room above every int64
		if step > 0 {
			return true
		}
	}
	if step > 0 {
		return last <= high-step
	}
	return last >= low-step
}

// isName reports whether the expression is the name alone.
func isName(e ast.Expr, name string) bool {
	id, ok := unparen(e).(*ast.Ident)
	return ok && id.Name == name
}

// changes reports whether the statements may change the variable: they, or a function
// literal in them, assign to a variable of its name, take its address or call a method of
// it. A variable of the same name that they declare themselves counts too: the
// loop has no limit then, though it may have one.
func changes(body *ast.BlockStmt, name string) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			for _, e := range n.Lhs {
				found = found || isName(e, name)
			}
		case *ast.IncDecStmt:
			found = found || isName(n.X, name)
		case *ast.RangeStmt:
			found = found || n.Key != nil && isName(n.Key, name) || n.Value != nil && isName(n.Value, name)
		case *ast.UnaryExpr:
			found = found || n.Op == token.And && isName(n.X, name)
		case *ast.SelectorExpr:
			found = found || isName(n.X, name)
		}
		return !found
	})
	return found
}
