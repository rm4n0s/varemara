package lower

import (
	"strings"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/types"
)

// The source position of a memory operation (SPEC §27.2). In the program of
// a test that keeps a history (Options.Sites) each call that is a memory
// operation of the source carries the number of its position in
// Program.Sites (CallStmt.Site): the calls of the runtime that new, make,
// clone, here, free and freeAll come to, the free of an error that nothing
// holds any more, and a call of Alloc, Free, Resize or FreeAll of an
// allocator. The number is only a mark on the call. It adds no statement,
// changes no operand, and the order in which anything runs is the one of a
// program without it; the backends read it from 55.2 on.
//
// Without Options.Sites nothing here does anything: no number, no table.

// memoryOps are the functions of the runtime whose calls are memory
// operations: the ones that get memory from an allocator, give it back, or
// give back the memory of a value that holds its allocator.
var memoryOps = map[string]bool{
	"alloc": true, "tryAlloc": true, "makeSlice": true, "tryMakeSlice": true,
	"dealloc": true, "freeAll": true,
	"mapMake": true, "mapFree": true, "freeDynamic": true,
	"cloneEnv": true, "tryCloneEnv": true, "freeFunc": true,
	"herePlace": true, "tryHerePlace": true, "freePlace": true,
	"freeError": true,
}

// allocatorMethods are the methods of an allocator (SPEC §11.4) whose direct
// call is a memory operation.
var allocatorMethods = map[string]bool{"Alloc": true, "Free": true, "Resize": true, "FreeAll": true}

// siteOf returns the number of the site of the source position pos, which it
// adds to the table when it is not there: NoSite when the program has no
// table, and for a helper of the runtime or of a package without steps,
// which works for the operation that called it; SiteUnavailable when the
// position is not known.
func (l *lowerer) siteOf(pos source.Pos) int {
	if !l.opts.Sites || l.noStep[l.path] {
		return NoSite
	}
	at := l.set.Position(pos)
	if !at.IsValid() {
		return SiteUnavailable
	}
	site := SitePos{File: l.fileName(at.File), Line: at.Line, Col: at.Col}
	if id, ok := l.siteIDs[site]; ok {
		return id
	}
	if l.siteIDs == nil {
		l.siteIDs = map[SitePos]int{}
	}
	l.prog.Sites = append(l.prog.Sites, site)
	id := len(l.prog.Sites)
	l.siteIDs[site] = id
	return id
}

// memorySite returns the site that a call of the runtime function fn that is
// being written carries: the one that the builtin being lowered gave
// (l.site), and otherwise the one of the statement, which is where the
// implicit cleanup of a block stands. NoSite when fn is no memory operation.
func (l *lowerer) memorySite(fn *Func) int {
	if !l.opts.Sites || !memoryOps[strings.TrimPrefix(fn.Symbol, RuntimePath+"_")] {
		return NoSite
	}
	if l.site != NoSite {
		return l.site
	}
	return l.siteOf(l.pos)
}

// atSite makes the position of the call e the site of the memory operations
// that are written until the function that it returns is called: that of a
// builtin that is a memory operation, as the source wrote it, which is also
// where the call of a deferred builtin is written again. The operands of e are
// lowered inside, so an operation that is nested there and has a site of its
// own, as a deferred call or a call of an allocator, keeps it.
func (l *lowerer) atSite(e ast.Expr) (restore func()) {
	saved := l.site
	if l.opts.Sites {
		l.site = l.siteOf(e.Pos())
	}
	return func() { l.site = saved }
}

// allocatorCallSite returns the site of the call e if it is a call of a
// method of an allocator, "a.Alloc(...)": the method has the name of one of
// the four of an allocator, and the type of the receiver is one that can be
// used as a mem.Allocator, an interface or a type with its methods.
func (l *lowerer) allocatorCallSite(e *ast.CallExpr, sel *ast.SelectorExpr, s *types.Selection) int {
	if !l.opts.Sites || !allocatorMethods[s.Method().Name()] {
		return NoSite
	}
	iface, ok := l.allocatorIface()
	if !ok {
		return NoSite
	}
	recv := l.typeOf(sel.X)
	if recv == nil || !types.Implements(recv, iface) && !types.Implements(types.NewPointer(recv), iface) {
		return NoSite
	}
	return l.siteOf(e.Pos())
}

// allocatorIface returns the interface mem.Allocator of the program.
func (l *lowerer) allocatorIface() (*types.Interface, bool) {
	t := l.allocatorType()
	if t == nil {
		return nil, false
	}
	iface, ok := t.Underlying().(*types.Interface)
	return iface, ok
}
