package arm64

import (
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/native/walk"
)

// An argument is one that a call passes, with the place it goes to and how it
// gets there.
type argument struct {
	class walk.Class
	loc   argLoc
	expr  lower.Expr
	from  Mem  // for done and for walk.ClassMem: where the value, or the large value itself, is
	done  bool // the value was worked out before the registers are filled, and is kept at from
}

// call writes a call. The arguments that need work are worked out first, each
// into a place of the frame; then the registers are filled, from the frame,
// from constants and from direct places, which changes none that is filled
// already.
func (g *Gen) call(dst lower.Place, fn lower.Expr, exprs []lower.Expr) {
	b := &g.Buf
	t := fn.Type().(*lower.FuncPtr)
	resultClass := walk.ClassOf(t.Result)

	name, named := fn.(*lower.FuncAddr)
	w := argWalk{darwin: g.Darwin}
	var buf [12]argument
	args := buf[:0]
	for i, e := range exprs {
		if i == 1 && resultClass == walk.ClassMem {
			args = append(args, argument{class: walk.ClassMem, loc: w.next(walk.ClassMem, nil)})
		}
		if c := walk.ClassOf(e.Type()); c != walk.ClassNone {
			var loc argLoc
			if g.Darwin && named && name.Fn.Variadic > 0 && i >= name.Fn.Variadic {
				loc = w.onStack(8)
			} else {
				loc = w.next(c, e.Type())
			}
			args = append(args, argument{class: c, loc: loc, expr: e})
		}
	}
	if len(exprs) <= 1 && resultClass == walk.ClassMem {
		args = append(args, argument{class: walk.ClassMem, loc: w.next(walk.ClassMem, nil)})
	}
	g.out = max(g.out, (w.stack+15)&^15)

	// The function, when it is no name and lies behind a pointer.
	var target Mem
	simple := named || g.simple(fn)
	if !simple {
		g.value(fn)
		target = g.keep(X0)
	}

	for i := range args {
		a := &args[i]
		switch {
		case a.expr == nil:
			// The address for the result.
			if dst == nil {
				a.from = inFrame(g.allocFor(t.Result))
			} else if m, ok := g.direct(dst); ok {
				a.from = m
			} else {
				g.value(&lower.AddrOf{X: dst})
				a.from, a.class, a.done = g.keep(X0), walk.ClassInt, true
			}
		case a.class == walk.ClassMem:
			g.largeArg(a)
		case a.class == walk.ClassFloat:
			if !g.simpleFloat(a.expr) {
				g.float(a.expr)
				a.from, a.done = g.keepFloat(), true
			}
		case !g.simple(a.expr):
			g.value(a.expr)
			a.from, a.done = g.keep(X0), true
		}
	}

	for i := range args {
		if a := &args[i]; a.loc.stack >= 0 {
			g.argTo(X0, a)
			typ := lower.Uint64Type
			if g.Darwin && a.class != walk.ClassMem {
				typ = a.expr.Type()
			}
			g.store(typ, MemB(SP, int64(a.loc.stack)), X0)
		}
	}
	for i := range args {
		a := &args[i]
		switch {
		case a.loc.stack >= 0:
		case a.loc.reg != NoReg:
			g.argTo(a.loc.reg, a)
		case a.done:
			g.loadFloat(width(a.expr.Type()), a.loc.freg, a.from)
		default:
			g.simpleFloatTo(a.loc.freg, a.expr)
		}
	}
	switch {
	case named:
		g.flow.Call(b.Len(), name.Fn)
		b.CallSym(g.syms.Symbol(name.Fn))
	case simple:
		g.simpleTo(X16, fn)
		g.flow.Call(b.Len(), nil)
		b.CallR(X16)
	default:
		g.load(lower.Uint64Type, X16, target)
		g.flow.Call(b.Len(), nil)
		b.CallR(X16)
	}

	switch {
	case dst == nil || resultClass == walk.ClassMem || resultClass == walk.ClassNone:
	case resultClass == walk.ClassFloat:
		g.storeFloat(dst)
	default:
		g.storeResult(t.Result, dst)
	}
}

// largeArg finds an address for a struct or an array that is passed. The
// function that is called reads what lies there, and does not change it
// (params); so the variable itself will do when nothing else can change it
// meanwhile: a variable of this function that no pointer leads to, a large
// parameter, for which the caller saw to the same, or constant data. Anything
// else is copied.
func (g *Gen) largeArg(a *argument) {
	load, isLoad := a.expr.(*lower.Load)
	if isLoad {
		if p, ok := load.X.(*lower.LocalRef); ok && g.vars.Slots[p.Local].ByAddr {
			a.from, a.done = inFrame(g.vars.Slots[p.Local].Off), true
			return
		}
		if v, ok := load.X.(*lower.GlobalRef); ok && v.Global.ReadOnly {
			a.from = symbol(g.syms.Symbol(v.Global), 0)
			return
		}
		if l := walk.Root(load.X); l != nil {
			if s := g.vars.Slots[l]; !s.Addressed && !s.ByAddr {
				if m, ok := g.direct(load.X); ok {
					a.from = m
					return
				}
			}
		}
	}
	t := a.expr.Type()
	size := lower.Sizeof(t)
	a.from = inFrame(g.allocFor(t))
	switch _, isVec := a.expr.(lower.VecExpr); {
	case isLoad:
		g.copy(a.from, g.addr(load.X), size)
	case isVec:
		g.vec(a.expr)
		g.storeVec(a.from, vecX, size)
	default:
		g.zero(a.from, size)
	}
}

// argTo puts an argument into a register; a float, which goes on the stack
// from there, as its bits. It changes no other register, but for a float d16.
func (g *Gen) argTo(r Reg, a *argument) {
	switch {
	case a.class == walk.ClassFloat && !a.done:
		g.simpleFloatTo(16, a.expr)
		g.Buf.FMovTo(W64, r, 16)
	case a.done:
		g.load(lower.Uint64Type, r, a.from)
	case a.class == walk.ClassMem:
		g.lea(r, a.from)
	default:
		g.simpleTo(r, a.expr)
	}
}
