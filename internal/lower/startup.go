package lower

import (
	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/token"
	"github.com/rm4n0s/varemara/internal/types"
)

// The start of a program with the safety profile (SPEC §22.8, SP-1): the function
// main starts with the calls of its start functions, and behind them the lowering
// writes a call of runtime.SealStart, from which on the runtime gives no memory of
// the system any more. A program of another kind has no such call, and the runtime
// asks runtime.SealBuild, which the compiler answers (cpu.go, known), whether it is
// one of these.

// sealBuild is the function of the runtime that says whether the program is
// sealed when its start is over.
const sealBuild = "SealBuild"

// isSealBuild reports whether obj is runtime.SealBuild.
func isSealBuild(obj *types.Func) bool {
	return obj != nil && obj.Pkg() != nil && obj.Pkg().Path() == RuntimePath && obj.Name() == sealBuild && obj.Signature().Recv() == nil
}

// boolConst returns the truth value v.
func boolConst(v bool) *Const {
	c := &Const{Typ: BoolType}
	if v {
		c.Bits = 1
	}
	return c
}

// MainStart returns how many statements at the beginning of body, the body of the
// function main, are the start of the program (SPEC §22.8): each is a call of a
// function with //vare:startup, a declaration or an assignment whose values are such
// calls, or an assignment to context.allocator or to context.temp.
func MainStart(body *ast.BlockStmt, info *types.Info) int {
	for i, s := range body.List {
		if !startStmt(s, info) {
			return i
		}
	}
	return len(body.List)
}

// startStmt reports whether the statement is one of the start of main.
func startStmt(s ast.Stmt, info *types.Info) bool {
	switch s := s.(type) {
	case *ast.ExprStmt:
		return StartCall(s.X, info) != nil
	case *ast.AssignStmt:
		return s.Tok == token.Assign && allOf(s.Lhs, isContextAllocator) || (s.Tok == token.Assign || s.Tok == token.Define) && startCalls(s.Rhs, info)
	case *ast.DeclStmt:
		d, ok := s.Decl.(*ast.GenDecl)
		if !ok || d.Tok != token.Var {
			return false
		}
		for _, spec := range d.Specs {
			if v, ok := spec.(*ast.ValueSpec); !ok || !startCalls(v.Values, info) {
				return false
			}
		}
		return true
	}
	return false
}

func allOf(list []ast.Expr, is func(ast.Expr) bool) bool {
	for _, e := range list {
		if !is(e) {
			return false
		}
	}
	return len(list) > 0
}

func startCalls(list []ast.Expr, info *types.Info) bool {
	return allOf(list, func(e ast.Expr) bool { return StartCall(e, info) != nil })
}

// isContextAllocator reports whether e is context.allocator or context.temp.
func isContextAllocator(e ast.Expr) bool {
	return IsContextField(e, "allocator") || IsContextField(e, "temp")
}

// IsContextField reports whether e is the field of the context with the name.
func IsContextField(e ast.Expr, name string) bool {
	sel, ok := unparen(e).(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != name {
		return false
	}
	_, ok = sel.X.(*ast.ContextExpr)
	return ok
}

// StartCall returns the function with //vare:startup that the expression e calls by
// its name, or nil when e is something else.
func StartCall(e ast.Expr, info *types.Info) *types.Func {
	call, ok := unparen(e).(*ast.CallExpr)
	if !ok {
		return nil
	}
	name, _ := unparen(call.Fun).(*ast.Ident)
	if sel, ok := unparen(call.Fun).(*ast.SelectorExpr); ok {
		name = sel.Sel
	}
	if name == nil {
		return nil
	}
	if fn, ok := info.Uses[name].(*types.Func); ok && fn.Startup() {
		return fn
	}
	return nil
}

// sealMain notes, before the statements of the function main are lowered, behind
// which of them the program is sealed, and seals it at once when main has no start.
func (l *lowerer) sealMain(d *funcBody) {
	if !l.opts.Seal || l.opts.Freestanding || d.pkg.Path != "main" || d.obj.Name() != "main" || d.obj.Signature().Recv() != nil {
		return
	}
	n := MainStart(d.decl.Body, l.info)
	if n == 0 {
		l.seal()
		return
	}
	l.sealAfter = d.decl.Body.List[n-1]
}

// sealBehind seals the program when s, which was just lowered, is the last
// statement of its start.
func (l *lowerer) sealBehind(s ast.Stmt) {
	if l.sealAfter != nil && l.sealAfter == s {
		l.sealAfter = nil
		l.seal()
	}
}

// seal writes the call that ends the start of the program.
func (l *lowerer) seal() { l.callRuntime(l.runtimeFunc("SealStart", nil)) }
