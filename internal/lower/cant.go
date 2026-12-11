package lower

import (
	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/types"
)

// Functions that can fail (SPEC §9.1, §21). A cant function returns its
// error, one pointer that is nil when it did what it was asked to; its
// results are written through pointers that the caller gives, all of
// them, also a single one.

// ErrorType is an error in the lowered form: one pointer.
var ErrorType Type = RawPtr

// resultShape says how a function with the signature sig gives its
// results back (SPEC §21): what it returns, or nil, and the types of the
// results that it writes through pointers, which are its last
// parameters. One result of a function that cannot fail is returned;
// several are written through pointers; a cant function returns its
// error and writes every result through a pointer.
func (l *lowerer) resultShape(sig *types.Signature) (Type, []Type) {
	res := sig.Results()
	n := res.Len()
	if n == 1 && !sig.Cant() {
		return l.typ(res.At(0).Type()), nil
	}
	var returned Type
	if sig.Cant() {
		returned = ErrorType
	}
	if n == 0 {
		return returned, nil
	}
	through := make([]Type, n)
	for i := 0; i < n; i++ {
		through[i] = l.typ(res.At(i).Type())
	}
	return returned, through
}

// failed lowers what follows a call under try (SPEC §9.1): when the
// error err of the call is not nil, the function being lowered runs its
// deferred calls, takes its step off the route and returns the same
// error, untouched.
func (l *lowerer) failed(err Expr) {
	saved := l.cur
	var then []Stmt
	l.cur = &then
	pos := l.pos
	l.leave(0)
	l.pos = pos
	l.ret(l.pos, err)
	l.cur = saved
	l.emit(&If{At: l.pos, Cond: &Binary{Op: Ne, X: err, Y: zero(ErrorType)}, Then: then})
}

// tryCall returns the call that is the operand of "try X".
func tryCall(e *ast.TryExpr) *ast.CallExpr {
	call, _ := unparen(e.X).(*ast.CallExpr)
	return call
}

// writeTestFail writes the body of runtime.TestFail, a function that
// fails, for the tests of the compiler until step 7.3: it returns the
// address of the variable testSite of the runtime with its lowest bit
// set.
func (l *lowerer) writeTestFail() {
	fn := l.bySymbol[RuntimePath+"_TestFail"]
	if fn == nil || !l.reached(fn) || l.runtimePkg == nil {
		return
	}
	site, _ := l.runtimePkg.Scope().Lookup("testSite").(*types.Var)
	g := l.globals[site]
	if g == nil || fn.Result == nil {
		return
	}
	addr := &Convert{To: BytePtr, X: &AddrOf{X: &GlobalRef{Global: g}}}
	fn.Locals = nil
	fn.Body = []Stmt{
		&Return{At: fn.Pos, Value: &Convert{To: ErrorType, X: &Binary{Op: PtrAdd, X: addr, Y: intConst(1)}}},
	}
}
