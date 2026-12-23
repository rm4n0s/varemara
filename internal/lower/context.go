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

// contextFateRoot is the index in ContextType of the frame that set the
// fate.
const contextFateRoot = 1

// contextCaller is the index in ContextType of the field that a call of
// a function with //vare:caller writes (SPEC §4.5): the address of the
// CallSite of the call.
const contextCaller = 6

// callSite writes the CallSite of the call e, the file and the line that
// it stands at, as constant data of the program.
func (l *lowerer) callSite(e *ast.CallExpr) *Global {
	at := l.set.Position(e.Pos())
	at.File = l.fileName(at.File)
	st := l.runtimeStruct("CallSite", []Field{{"File", l.StringType}, {"Line", l.IntType}})
	site := &Global{
		Symbol:   l.unique(l.fn.Symbol+"_call", "a call of "+l.fn.Name),
		Type:     st,
		ReadOnly: true,
		Init:     &StaticList{Typ: st, Elems: []Static{l.stringStatic(at.File), l.intConst(int64(at.Line))}},
	}
	l.prog.Globals = append(l.prog.Globals, site)
	return site
}

// noteCaller emits what a call of a function with //vare:caller does
// first: it puts the address of the CallSite of the call into the
// context that the function gets. The runtime gives it out once, with
// Caller.
func (l *lowerer) noteCaller(site *Global) {
	field := &FieldOf{X: &Deref{Ptr: &Load{X: &LocalRef{Local: l.ctx}}}, Index: contextCaller}
	l.assign(field, &Convert{To: RawPtr, X: &AddrOf{X: &GlobalRef{Global: site}}})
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
	field := &FieldOf{X: &Deref{Ptr: &Load{X: &LocalRef{Local: l.ctx}}}, Index: index}
	if e.Sel.Name == "fate" || e.Sel.Name == "cancel" {
		// The context holds the tree and the token as plain pointers:
		// the runtime knows neither the package destiny nor the package
		// cancel. A program reads and writes the fields as the
		// *destiny.Tree and the *cancel.Token that they are.
		if T := l.typeOf(e); T != nil {
			return &Deref{Ptr: &Convert{To: &Ptr{Elem: l.typ(T)}, X: &AddrOf{X: field}, Why: WhyRuntime}}
		}
	}
	return field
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
	copied := l.newLocal("context", l.ContextType)
	cp := &LocalRef{Local: copied}
	ctx := &LocalRef{Local: l.ctx}
	if l.frame != nil {
		// The frame of this function leaves the route of the caller's
		// context when the function ends (popFrame).
		l.given = l.newLocal("given", l.ContextPtr)
		l.given.Temp = true
		l.assign(&LocalRef{Local: l.given}, &Load{X: ctx})
	}
	l.assign(cp, &Load{X: &Deref{Ptr: &Load{X: ctx}}})
	l.assign(ctx, &AddrOf{X: cp})
}
