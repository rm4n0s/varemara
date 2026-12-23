package lower

import (
	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/types"
)

// defer (SPEC §7, P11). A deferred call belongs to the block that its
// statement stands in. What it calls and its arguments are worked out at
// the defer statement and kept in hidden variables of the function; the
// call itself is written at every way out of the block, the deferred
// calls of one block in the reverse order of their statements: at its
// end, and at each return, break and continue that leaves it, for every
// block that is left. Nothing is kept in memory, and a panic runs none of
// them.
//
// The statements of a function are lowered in their order, so a way out
// that stands before a defer statement does not know the call, as it
// must not; and one that stands after it, in the same block or in a
// block inside it, is reached only when the defer statement has run:
// there is no goto.

// A scope is a block of the source while its statements are lowered.
type scope struct {
	pending []*pending // the deferred calls of the block, in the order of their statements
}

// A pending is one deferred call.
type pending struct {
	pos source.Pos

	// A call of a function, a method or a function value: the call with
	// every operand in a variable, written again at each way out.
	call *CallStmt
	site *Global // the CallSite of the defer statement, for a function with //vare:caller
	errs []Expr  // the results of the call that are errors: nothing takes them, and each is freed when the call has returned (SPEC §9.6)

	// What the lowering itself owes at the end of a block: the context
	// that a resume block changed is put back (place.go).
	run func()

	// A call of a builtin (free, println): it is lowered again at each
	// way out, with the values that its arguments had at the defer
	// statement.
	builtin *ast.CallExpr
	name    string
	values  map[ast.Expr][]Expr
	alloc   Expr               // context.allocator at the defer statement, for a free that names no allocator
	places  map[ast.Expr]Place // for the free of a dynamic array: where the array is, since it is freed as it is when the block ends

	// A local variable that holds an error (errlife.go): the error is
	// freed.
	held *Local
}

// scoped lowers the statements of one block of the source, and its
// deferred calls where the block ends.
func (l *lowerer) scoped(list []ast.Stmt) {
	l.inScope(func() { l.stmts(list) })
}

// inScope runs f, which lowers what stands in one block of the source,
// and writes the deferred calls of the block where it ends. A statement
// that declares a variable before its own blocks ("if err := f(); ...")
// is such a block.
func (l *lowerer) inScope(f func()) {
	sc := &scope{}
	l.scopes = append(l.scopes, sc)
	f()
	if len(sc.pending) > 0 && !ends(*l.cur) {
		l.runPending(sc)
	}
	l.scopes = l.scopes[:len(l.scopes)-1]
}

// pushTarget makes t the innermost loop or switch. The blocks that are
// lowered from here on are inside it: a break or a continue to t leaves
// them.
func (l *lowerer) pushTarget(t *target) {
	t.depth = len(l.scopes)
	l.targets = append(l.targets, t)
}

// builtinName returns the name of the builtin that e calls, or "".
func (l *lowerer) builtinName(e *ast.CallExpr) string {
	name, _ := unparen(e.Fun).(*ast.Ident)
	if q := l.qualified(e.Fun); q != nil {
		name = q
	}
	if name != nil {
		if b, ok := l.info.Uses[name].(*types.Builtin); ok {
			return b.Name()
		}
	}
	return ""
}

// deferStmt lowers a defer statement: everything that the call needs is
// worked out here, and the call waits for the end of the block.
func (l *lowerer) deferStmt(s *ast.DeferStmt) {
	call, ok := s.Call.(*ast.CallExpr)
	if !ok || len(l.scopes) == 0 {
		l.bug(s.Pos(), s)
		return
	}
	sc := l.scopes[len(l.scopes)-1]
	d := &pending{pos: l.pos}
	if f, recv := l.vectorFunc(call); f != nil && !f.Pure() {
		// "defer v.Store(s)": the vector and the slice as they are now.
		x, args := l.vectorOperands(call, f, recv)
		x, s := l.settle(x), l.settle(args[0])
		d.run = func() { l.vecStoreCall(f, x, s) }
		sc.pending = append(sc.pending, d)
		return
	}
	if name := l.builtinName(call); name != "" {
		d.builtin, d.name = call, name
		d.values = map[ast.Expr][]Expr{}
		for _, arg := range call.Args {
			if l.isNil(arg) {
				continue
			}
			_, isDyn := l.typeOf(arg).Underlying().(*types.Dynamic)
			if l.mapOf(arg) != nil && l.info.Types[unparen(arg)].Addressable() {
				isDyn = true // a map in a variable, which may be made later
			}
			if name == "free" {
				// "free(error(err))" frees what err has, and leaves it nil.
				if x := l.unconverted(arg); l.holdsError(x) && !l.isNil(x) {
					arg = x
				}
			}
			if isErrorType(l.typeOf(arg)) && l.mapElem(arg) == nil && l.info.Types[unparen(arg)].Addressable() {
				isDyn = true // an error in a variable: the one that it holds when the block ends
			}
			// A deferred clear of a dynamic array in a variable clears it as
			// it is when the block ends, too: by then it may have grown,
			// and its memory of now is given back.
			clearsDyn := name == "clear" && l.mapOf(arg) == nil && l.info.Types[unparen(arg)].Addressable()
			if isDyn && (name == "free" || clearsDyn) {
				// Not its value now: the array grows before the
				// block ends.
				if d.places == nil {
					d.places = map[ast.Expr]Place{}
				}
				d.places[unparen(arg)] = l.settlePlace(l.place(arg))
				continue
			}
			var values []Expr
			if tuple, several := l.typeOf(arg).(*types.Tuple); several {
				values = l.callResults(arg)
				l.lentResults(arg, tuple, values, func(int) bool { return false })
			} else {
				saved := l.fresh
				if name == "free" {
					l.fresh = unparen(arg) // "defer free(f())": free is what takes it
				}
				values = []Expr{l.expr(arg)}
				l.fresh = saved
			}
			for i := range values {
				values[i] = l.settle(values[i])
			}
			d.values[unparen(arg)] = values
		}
		if name == "free" && len(call.Args) == 1 && d.places == nil {
			d.alloc = l.temp(&Load{X: l.contextAllocator()})
		}
	} else {
		l.keep = call
		results := l.call(call)
		d.call, d.site = l.kept, l.keptSite
		l.keep, l.kept, l.keptSite = nil, nil, nil
		if d.call == nil {
			l.bug(s.Pos(), s)
			return
		}
		// The results are dropped (SPEC §7). An error among them has no
		// holder: it is freed like the one of a call that is a statement.
		if tuple, several := l.typeOf(call).(*types.Tuple); several {
			for i := 0; i < tuple.Len() && i < len(results); i++ {
				if types.HoldsError(tuple.At(i).Type()) {
					d.errs = append(d.errs, results[i])
				}
			}
		} else if len(results) == 1 && l.holdsError(call) {
			d.errs = results
		}
	}
	sc.pending = append(sc.pending, d)
}

// runPending writes the deferred calls of the block sc, the last one
// first. They are not the operands of a builtin even when the exit that they
// belong to stands in them ("make([]int, try f())": the failing exit is
// written while the operands of make are), so the site of that builtin is not
// theirs: the implicit cleanup of a variable has the position of the
// statement that made the holder (d.pos), and a deferred builtin sets its own.
func (l *lowerer) runPending(sc *scope) {
	saved, savedSite := l.pos, l.site
	l.site = NoSite
	for i := len(sc.pending) - 1; i >= 0; i-- {
		d := sc.pending[i]
		l.pos = d.pos
		if d.held != nil {
			l.release(d.held)
			continue
		}
		if d.run != nil {
			d.run()
			continue
		}
		if d.call != nil {
			if d.site != nil {
				l.noteCaller(d.site)
			}
			call := *d.call
			l.emit(&call)
			for _, x := range d.errs {
				l.drop(x, nil)
			}
			continue
		}
		l.replay, l.replayPlace = d.values, d.places
		if d.alloc != nil {
			l.replayAlloc = map[*ast.CallExpr]Expr{d.builtin: d.alloc}
		}
		l.builtin(d.builtin, d.name)
		l.replay, l.replayAlloc, l.replayPlace = nil, nil, nil
	}
	l.pos, l.site = saved, savedSite
}

// leave writes the deferred calls of every block from the innermost one
// out to the one with the index depth: the blocks that a return (depth
// 0), a break or a continue leaves.
func (l *lowerer) leave(depth int) {
	for i := len(l.scopes) - 1; i >= depth; i-- {
		l.runPending(l.scopes[i])
	}
}

// leaving reports whether a way out to depth has deferred calls to run.
func (l *lowerer) leaving(depth int) bool {
	for i := len(l.scopes) - 1; i >= depth; i-- {
		if len(l.scopes[i].pending) > 0 {
			return true
		}
	}
	return false
}
