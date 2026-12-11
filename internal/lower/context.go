package lower

import (
	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/token"
)

// The context (SPEC §11.1, §21). Every function gets the address of the
// context of its caller as its first parameter. Reading a field reads
// through that address. A function that assigns to a field does not
// change the context of its caller: when it starts, it copies the
// context into a hidden variable of its own and uses the address of the
// copy from then on, for itself and for everything it calls.

// The fields of the context that a program names, by their index in
// ContextType.
var contextFields = map[string]int{
	"allocator": 2,
	"temp":      3,
	"fate":      4,
	"cancel":    5,
}

// contextPlace returns the place of the field "context.f", or nil when e
// is something else.
func (l *lowerer) contextPlace(e *ast.SelectorExpr) Place {
	if _, ok := e.X.(*ast.ContextExpr); !ok {
		return nil
	}
	index, ok := contextFields[e.Sel.Name]
	if !ok {
		l.bug(e.Pos(), e)
		index = contextFields["allocator"]
	}
	return &FieldOf{X: &Deref{Ptr: &Load{X: &LocalRef{Local: l.ctx}}}, Index: index}
}

// assignsContext reports whether the statements of body assign to a
// field of the context: in an assignment, or as the variable of a range
// loop. A function literal inside them is a function of its own.
func assignsContext(body *ast.BlockStmt) bool {
	if body == nil {
		return false
	}
	found := false
	field := func(e ast.Expr) {
		if e == nil {
			return
		}
		if sel, ok := unparen(e).(*ast.SelectorExpr); ok {
			if _, isContext := sel.X.(*ast.ContextExpr); isContext {
				found = true
			}
		}
	}
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.AssignStmt:
			if n.Tok == token.Assign {
				for _, lhs := range n.Lhs {
					field(lhs)
				}
			}
		case *ast.RangeStmt:
			if n.Tok == token.Assign {
				field(n.Key)
				field(n.Value)
			}
		}
		return !found
	})
	return found
}

// ownContext gives the function being lowered a context of its own when
// its body assigns to a field of the context: a copy of the caller's, in
// a hidden variable, which the context parameter points to from here on.
// It is decided for the function, not for the path that reaches the
// assignment: the copy is made when the function starts.
func (l *lowerer) ownContext(body *ast.BlockStmt) {
	if !assignsContext(body) {
		return
	}
	copied := l.newLocal("context", ContextType)
	cp := &LocalRef{Local: copied}
	ctx := &LocalRef{Local: l.ctx}
	if l.frame != nil {
		// The frame of this function leaves the route of the caller's
		// context when the function ends (popFrame).
		l.given = l.newLocal("given", ContextPtr)
		l.given.Temp = true
		l.assign(&LocalRef{Local: l.given}, &Load{X: ctx})
	}
	l.assign(cp, &Load{X: &Deref{Ptr: &Load{X: ctx}}})
	l.assign(ctx, &AddrOf{X: cp})
}
