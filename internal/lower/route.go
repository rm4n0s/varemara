package lower

import (
	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/types"
)

// Routes in the source and the switch on an error (SPEC §8.6, §9.5). A
// route that the source names is a constant of the type route, a string:
// the checker made its text, and nothing is left to lower. A switch on an
// error tries its cases in order: nil; a tag, which the error has or not;
// a route, which the route of the error has or not, for the function
// that the switch stands in.

// isTagType reports whether t is tag, or a type made of it.
func isTagType(t types.Type) bool {
	if t == nil {
		return false
	}
	b, ok := t.Underlying().(*types.Basic)
	return ok && b.Kind() == types.Tag
}

// errorCase lowers the case ce of a switch on the error err, which is
// not "case nil": when the error is not nil and has the tag or the
// route, the switch takes the clause with the index i.
//
//	if err != nil {
//		if errTag(err) == tag { sel = i; break found }
//	}
func (l *lowerer) errorCase(err Expr, ce ast.Expr, sel Place, i int, found *Label) {
	at := l.pos
	then := l.block(func() {
		var cond Expr
		if isTagType(l.typeOf(ce)) {
			tag := l.callRuntime(l.runtimeFunc("errTag", RawPtr, ErrorType), err)
			if t := l.ifaceTag(ce); t != nil {
				cond = l.tagIn(tag, t)
			} else {
				cond = &Binary{Op: Eq, X: tag, Y: l.expr(ce)}
			}
		} else {
			r := l.value(ce, types.Typ[types.Route])
			if l.checkSite(ce.Pos()) != nil {
				r = l.settle(r)
			}
			cond = l.callRuntime(l.runtimeFunc("errHasRoute", BoolType, ErrorType, l.StringType), err, r)
			l.evidenceCheck(ce.Pos(), err, r, cond)
		}
		found.Used = true
		l.emit(&If{At: at, Cond: cond, Then: []Stmt{
			&Assign{At: at, Dst: sel, Src: l.intConst(int64(i))},
			&Break{At: at, Label: found},
		}})
	})
	l.emit(&If{At: at, Cond: &Binary{Op: Ne, X: err, Y: zero(ErrorType)}, Then: then})
}
