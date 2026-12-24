package arm64

import (
	"math"

	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/native/walk"
	"github.com/rm4n0s/varemara/internal/rewrite"
)

// simple reports whether simpleTo can work the value out: it is a constant,
// a value in a direct place, or an address there.
func (g *Gen) simple(e lower.Expr) bool {
	if walk.ClassOf(e.Type()) != walk.ClassInt {
		return false
	}
	switch e := e.(type) {
	case *lower.Const, *lower.Zero, *lower.FuncAddr, *lower.DataAddr:
		return true
	case *lower.Load:
		_, ok := g.direct(e.X)
		return ok
	case *lower.AddrOf:
		_, ok := g.direct(e.X)
		return ok
	case *lower.Convert:
		// One that changes no bit of what the register holds.
		return g.simple(e.X) && walk.Keeps(e.X.Type(), e.To)
	}
	return false
}

// simpleTo puts a simple value into r. It changes no other register, and not
// the flags.
func (g *Gen) simpleTo(r Reg, e lower.Expr) {
	switch e := e.(type) {
	case *lower.Const:
		g.Buf.MovI(r, walk.Constant(e))
	case *lower.Zero:
		g.Buf.MovI(r, 0)
	case *lower.FuncAddr:
		g.lea(r, symbol(g.syms.Symbol(e.Fn), 0))
	case *lower.DataAddr:
		g.lea(r, symbol(g.syms.Symbol(e.Data), 0))
	case *lower.Load:
		m, _ := g.direct(e.X)
		g.load(e.Type(), r, m)
	case *lower.AddrOf:
		m, _ := g.direct(e.X)
		g.lea(r, m)
	case *lower.Convert:
		g.simpleTo(r, e.X)
	}
}

// normalize extends what x0 holds, whose low bits are a value of the type t,
// to 64 bits.
func (g *Gen) normalize(t lower.Type) {
	if w := width(t); w != W64 {
		g.Buf.Extend(w, walk.Signed(t), X0, X0)
	}
}

// value works out a value of the class walk.ClassInt into x0. It may change
// x1, x2, x16 and x17 too, and for floats d0 and d1.
func (g *Gen) value(e lower.Expr) {
	if g.simple(e) {
		g.simpleTo(X0, e)
		return
	}
	switch e := e.(type) {
	case *lower.Load:
		g.load(e.Type(), X0, g.addr(e.X))
	case *lower.AddrOf:
		g.lea(X0, g.addr(e.X))
	case *lower.Unary:
		g.unary(e)
	case *lower.Binary:
		g.binary(e)
	case *lower.Convert:
		g.convert(e)
	case *lower.VecBits:
		g.vecBits(e)
	case *lower.CPUFeatures:
		g.flow.Own(g.Buf.Len(), walk.FeaturesFunc)
		g.Buf.CallSym(g.syms.Symbol(walk.FeaturesFunc))
		g.pushed = g.FeaturesStack
	default:
		g.notYet("a value")
	}
}

// xy works out two values: x into x0 and y into x1.
func (g *Gen) xy(x, y lower.Expr) {
	switch {
	case g.simple(y):
		g.value(x)
		g.simpleTo(X1, y)
	case g.simple(x):
		g.value(y)
		g.Buf.MovR(X1, X0)
		g.simpleTo(X0, x)
	default:
		g.value(y)
		w := g.wait(X0)
		g.value(x)
		g.resume(w, X1)
	}
}

// constantFor returns the right side of an operation of the width w when it is a
// constant, as the instructions take one.
func constantFor(e lower.Expr, w Width) (int64, bool) {
	c, ok := e.(*lower.Const)
	if !ok {
		return 0, false
	}
	v := walk.Constant(c)
	if w == W32 {
		v = int64(int32(v)) // the low bits are what counts
	}
	return v, true
}

// withNumber writes x0 = x0 op v, and reports false and writes nothing when no
// instruction does.
func (g *Gen) withNumber(op Op3, w Width, v int64) bool {
	switch {
	case op == ADD:
		return g.Buf.AddI(w, X0, X0, v)
	case op == SUB && v != math.MinInt64:
		return g.Buf.AddI(w, X0, X0, -v)
	case op == AND || op == ORR || op == EOR:
		return g.Buf.LogicI(op, w, X0, X0, uint64(v))
	}
	return false
}

// arith writes x0 = x op y.
func (g *Gen) arith(op Op3, w Width, x, y lower.Expr) {
	if v, ok := constantFor(y, w); ok {
		g.value(x)
		if g.withNumber(op, w, v) {
			return
		}
		g.Buf.MovI(X1, v)
	} else {
		g.xy(x, y)
	}
	g.Buf.RRR(op, w, X0, X0, X1)
}

func (g *Gen) unary(e *lower.Unary) {
	b := &g.Buf
	t := e.X.Type()
	g.value(e.X)
	switch e.Op {
	case lower.Not:
		b.LogicI(EOR, W32, X0, X0, 1)
	case lower.Neg:
		b.RRR(SUB, opWidth(t), X0, XZR, X0)
		g.normalize(t)
	case lower.Compl:
		b.Mvn(W64, X0, X0)
		g.normalize(t)
	case lower.BitLen:
		b.Clz(W64, X0, X0)
		b.MovI(X1, 64)
		b.RRR(SUB, W64, X0, X1, X0)
	case lower.TrailingZeros:
		b.Rbit(W64, X0, X0)
		b.Clz(W64, X0, X0)
	default:
		g.notYet("the operation " + e.Op.String())
	}
}

func (g *Gen) binary(e *lower.Binary) {
	b := &g.Buf
	if e.Op.IsComparison() {
		if walk.ClassOf(e.X.Type()) == walk.ClassFloat {
			b.CSet(X0, g.compareFloats(e))
			return
		}
		b.CSet(X0, g.compare(e))
		return
	}
	t := e.X.Type()
	w := opWidth(t)
	switch e.Op {
	case lower.Add:
		g.arith(ADD, w, e.X, e.Y)
		g.normalize(t)
	case lower.Sub:
		g.arith(SUB, w, e.X, e.Y)
		g.normalize(t)

	// The bits of two extended values stay extended, when all 64 of them
	// take part.
	case lower.And:
		g.arith(AND, W64, e.X, e.Y)
	case lower.Or:
		g.arith(ORR, W64, e.X, e.Y)
	case lower.Xor:
		g.arith(EOR, W64, e.X, e.Y)
	case lower.AndNot:
		g.xy(e.X, e.Y)
		b.RRR(BIC, W64, X0, X0, X1)

	case lower.Mul:
		if c, ok := e.Y.(*lower.Const); ok {
			g.value(e.X)
			g.times(X0, t, walk.Constant(c))
		} else {
			g.xy(e.X, e.Y)
			b.RRR(MUL, w, X0, X0, X1)
		}
		g.normalize(t)

	case lower.Div, lower.Rem:
		g.divide(e)
	case lower.Shl, lower.Shr:
		g.shift(e)

	case lower.PtrAdd:
		g.ptrAdd(e)
	case lower.MulHigh:
		g.xy(e.X, e.Y)
		b.Umulh(X0, X0, X1)
	default:
		g.notYet("the operation " + e.Op.String())
	}
}

func (g *Gen) ptrAdd(e *lower.Binary) {
	size := int64(1)
	if p := e.X.Type().(*lower.Ptr); p.Elem != nil {
		size = lower.Sizeof(p.Elem)
	}
	if n, ok := g.distance(e.Y, size); ok {
		g.value(e.X)
		g.addTo(X0, X0, n)
		return
	}
	g.xy(e.X, e.Y)
	if m := g.scaled(MemB(X0, 0), size); m != MemB(X0, 0) {
		g.lea(X0, m)
	}
}

// divide works out a quotient or a remainder. The divisor is not zero: the
// statements before the division checked it. The smallest value by -1 is itself,
// as the processor says too, and the remainder of that is 0.
func (g *Gen) divide(e *lower.Binary) {
	b := &g.Buf
	t := e.X.Type()
	w := opWidth(t)
	rem := e.Op == lower.Rem
	op := UDIV
	if walk.Signed(t) {
		op = SDIV
	} else if c, ok := e.Y.(*lower.Const); ok {
		if shift, ok := g.ruled(rewrite.DividePower, t, c.Bits); ok && !rem {
			g.value(e.X)
			g.shiftRight(X0, shift)
			return
		}
		if mask, ok := g.ruled(rewrite.RemainderPower, t, c.Bits); ok && rem {
			g.value(e.X)
			if !b.LogicI(AND, W64, X0, X0, mask) {
				b.MovI(X1, int64(mask))
				b.RRR(AND, W64, X0, X0, X1)
			}
			return
		}
	}
	g.xy(e.X, e.Y)
	if rem {
		b.RRR(op, w, X2, X0, X1)
		b.Msub(w, X0, X2, X1, X0)
	} else {
		b.RRR(op, w, X0, X0, X1)
	}
	if op == SDIV { // else both are smaller than what was divided: they stay extended
		g.normalize(t)
	}
}

// shift works out a shift by any count (SPEC §7.1): a count of the width or
// more gives 0, or -1 for a negative number shifted right. The processor
// looks at the low six bits of the count alone. The shift itself is done on
// all 64 bits, so only a count of 64 and more needs care.
func (g *Gen) shift(e *lower.Binary) {
	b := &g.Buf
	t := e.X.Type()
	if c, ok := e.Y.(*lower.Const); ok && g.shiftConst(e, c.Bits) {
		return
	}

	g.xy(e.X, e.Y)
	if e.Op == lower.Shr && walk.Signed(t) {
		if e.Wide {
			b.MovI(X2, 63)
			b.RRR(SUBS, W64, XZR, X1, X2)
			b.CSel(W64, X1, X1, X2, LO)
		}
		b.RRR(ASRV, W64, X0, X0, X1)
		return
	}
	op := LSRV
	if e.Op == lower.Shl {
		op = LSLV
	}
	b.RRR(op, W64, X0, X0, X1)
	if e.Wide {
		b.CmpI(W64, X1, 64)
		b.CSel(W64, X0, X0, XZR, LO)
	}
	if e.Op == lower.Shl {
		g.normalize(t)
	}
}

// shiftConst works out a shift by a constant, when there is a rule for it.
func (g *Gen) shiftConst(e *lower.Binary, n uint64) bool {
	t := e.X.Type()
	zero, plain, all := rewrite.ShiftRightZero, rewrite.ShiftRightPlain, rewrite.ShiftRightAll
	op := LSR
	switch {
	case e.Op == lower.Shl:
		zero, plain, all = rewrite.ShiftLeftZero, rewrite.ShiftLeftPlain, rewrite.ShiftLeftAll
		op = LSL
	case walk.Signed(t):
		op = ASR
	}
	if _, ok := g.ruled(zero, t, n); ok {
		g.value(e.X)
		return true
	}
	if _, ok := g.ruled(all, t, n); ok {
		g.Buf.MovI(X0, 0)
		return true
	}
	if _, ok := g.ruled(plain, t, n); !ok {
		if op != ASR {
			return false
		}
		if n, ok = g.ruled(rewrite.ShiftRightSigns, t, n); !ok {
			return false
		}
	}
	g.value(e.X)
	g.Buf.ShiftI(op, W64, X0, X0, uint8(n))
	if op == LSL {
		g.normalize(t)
	}
	return true
}

func (g *Gen) convert(e *lower.Convert) {
	from := e.X.Type()
	if walk.ClassOf(from) == walk.ClassFloat {
		g.toInt(e)
		return
	}
	g.value(e.X)
	if !walk.Keeps(from, e.To) {
		g.normalize(e.To)
	}
}

// compare compares the two sides of a comparison of integers, truth values
// or pointers, and returns the condition that holds when it is true.
func (g *Gen) compare(e *lower.Binary) Cond {
	t := e.X.Type()
	w := opWidth(t)
	if v, ok := constantFor(e.Y, w); ok {
		g.value(e.X)
		if !g.Buf.CmpI(w, X0, v) {
			g.Buf.MovI(X1, v)
			g.Buf.RRR(SUBS, w, XZR, X0, X1)
		}
	} else {
		g.xy(e.X, e.Y)
		g.Buf.RRR(SUBS, w, XZR, X0, X1)
	}
	return conditionOf(e.Op, walk.Signed(t))
}

// conditionOf returns the condition for a comparison of integers.
func conditionOf(op lower.Op, signed bool) Cond {
	switch op {
	case lower.Eq:
		return EQ
	case lower.Ne:
		return NE
	case lower.Lt:
		if signed {
			return LT
		}
		return LO
	case lower.Le:
		if signed {
			return LE
		}
		return LS
	case lower.Gt:
		if signed {
			return GT
		}
		return HI
	}
	if signed {
		return GE
	}
	return HS
}

// compared returns the variant of the rules about a comparison.
func compared(e *lower.Binary) rewrite.Variant {
	return rewrite.Variant{T: lower.RuleType(e.X.Type()), Cmp: e.Op.Rule()}
}

// jump goes to the label when the value of e, a truth value, is want.
func (g *Gen) jump(e lower.Expr, want bool, to Label) {
	b := &g.Buf
	switch e := e.(type) {
	case *lower.Const:
		rule := rewrite.IfFalse
		if e.Bits != 0 {
			rule = rewrite.IfTrue
		}
		if _, ok := g.Rules.Apply(rule, ofTruth, e.Bits, 0); ok {
			if (e.Bits != 0) == want {
				b.B(to)
			}
			return
		}
	case *lower.Unary:
		if e.Op == lower.Not && g.applies(rewrite.IfNot, ofTruth) {
			g.jump(e.X, !want, to)
			return
		}
	case *lower.Binary:
		_, isBool := e.X.Type().(*lower.Bool)
		switch {
		case e.Op.IsComparison() && !g.applies(rewrite.IfCompare, compared(e)):
		case e.Op.IsComparison() && (want || g.applies(rewrite.NotCompare, compared(e))):
			g.jumpCompare(e, want, to)
			return
		// Both sides of an And and of an Or can be worked out, and the
		// second need not be when the first decides.
		case !isBool || e.Op != lower.And && e.Op != lower.Or:
		case e.Op == lower.And && !g.applies(rewrite.IfAnd, ofTruth), e.Op == lower.Or && !g.applies(rewrite.IfOr, ofTruth):
		case (e.Op == lower.And) != want:
			g.jump(e.X, want, to)
			g.jump(e.Y, want, to)
			return
		default:
			skip := b.NewLabel()
			g.jump(e.X, !want, skip)
			g.jump(e.Y, want, to)
			b.Bind(skip)
			return
		}
	}
	g.value(e)
	g.jumpZero(W32, X0, want, to)
}

// jumpCompare goes to the label when the comparison is want.
func (g *Gen) jumpCompare(e *lower.Binary, want bool, to Label) {
	if walk.ClassOf(e.X.Type()) == walk.ClassFloat {
		c := g.compareFloats(e)
		if !want {
			c = c.Not() // which holds for a NaN too
		}
		g.jumpIf(c, to)
		return
	}
	if e.Op == lower.Eq || e.Op == lower.Ne {
		if c, ok := e.Y.(*lower.Const); ok {
			if _, ok := g.Rules.Apply(rewrite.CompareZero, compared(e), c.Bits, 0); ok {
				g.value(e.X)
				g.jumpZero(opWidth(e.X.Type()), X0, (e.Op == lower.Ne) == want, to)
				return
			}
		}
	}
	c := g.compare(e)
	if !want {
		c = c.Not()
	}
	g.jumpIf(c, to)
}
