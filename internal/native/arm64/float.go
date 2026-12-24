package arm64

import (
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/native/walk"
)

// Floats are worked out in d0, with d1 for the right side of an operation. Every
// operation is the one of IEEE 754 on its type, rounded by itself (SPEC §7.1):
// a multiplication and an addition are never joined to one instruction, which
// would round once.

// simpleFloat reports whether simpleFloatTo can work the float out.
func (g *Gen) simpleFloat(e lower.Expr) bool {
	switch e := e.(type) {
	case *lower.Const, *lower.Zero:
		return true
	case *lower.Load:
		_, ok := g.direct(e.X)
		return ok
	}
	return false
}

// simpleFloatTo puts a simple float into r. It may change x16.
func (g *Gen) simpleFloatTo(r VReg, e lower.Expr) {
	switch e := e.(type) {
	case *lower.Const:
		g.floatConst(r, width(e.Typ), e.Float, walk.FloatBits(e))
	case *lower.Zero:
		g.Buf.FMovFrom(W64, r, XZR)
	case *lower.Load:
		m, _ := g.direct(e.X)
		g.loadFloat(width(e.Type()), r, m)
	}
}

// floatConst puts a float into r, given as it is and as its bits.
func (g *Gen) floatConst(r VReg, w Width, v float64, bits int64) {
	switch {
	case bits == 0:
		g.Buf.FMovFrom(W64, r, XZR)
	case g.Buf.FMovI(w, r, v):
	default:
		g.Buf.MovI(X16, bits)
		g.Buf.FMovFrom(w, r, X16)
	}
}

// loadFloat reads a float from m into r. It may change x16.
func (g *Gen) loadFloat(w Width, r VReg, m Mem) { g.Buf.FLdr(w, r, g.reach(m, w, X16)) }

// keepFloat stores d0 in the frame until the statement ends.
func (g *Gen) keepFloat() Mem {
	m := inFrame(g.alloc(8, 8))
	g.Buf.FStr(W64, 0, g.reach(m, W64, X16))
	return m
}

// float works out a value of the class walk.ClassFloat into d0. It may change
// every register that value may change, and d1.
func (g *Gen) float(e lower.Expr) {
	if g.simpleFloat(e) {
		g.simpleFloatTo(0, e)
		return
	}
	b := &g.Buf
	w := width(e.Type())
	switch e := e.(type) {
	case *lower.Load:
		g.loadFloat(w, 0, g.addr(e.X))
	case *lower.Unary:
		g.float(e.X)
		switch e.Op {
		case lower.Neg:
			b.FRR(FNEG, w, 0, 0) // the sign alone is turned: the negation of 0 is -0
		case lower.Sqrt:
			b.FRR(FSQRT, w, 0, 0)
		default:
			g.notYet("the operation " + e.Op.String())
		}
	case *lower.Binary:
		var op FOp
		switch e.Op {
		case lower.Add:
			op = FADD
		case lower.Sub:
			op = FSUB
		case lower.Mul:
			op = FMUL
		case lower.Div:
			op = FDIV
		default:
			g.notYet("the operation " + e.Op.String())
		}
		g.floats(e.X, e.Y)
		b.FRRR(op, w, 0, 0, 1)
	case *lower.Convert:
		g.toFloat(e)
	default:
		g.notYet("a float")
	}
}

// floats works out two floats: x into d0 and y into d1.
func (g *Gen) floats(x, y lower.Expr) {
	if g.simpleFloat(y) {
		g.float(x)
		g.simpleFloatTo(1, y)
		return
	}
	g.float(y)
	if g.simpleFloat(x) {
		g.Buf.FRR(FMOV, W64, 1, 0)
		g.simpleFloatTo(0, x)
		return
	}
	frame := g.frame
	m := g.keepFloat()
	g.float(x)
	g.loadFloat(W64, 1, m)
	g.frame = frame
}

// toFloat converts a number to a float.
func (g *Gen) toFloat(e *lower.Convert) {
	from, to := e.X.Type(), width(e.To)
	if walk.ClassOf(from) == walk.ClassFloat {
		g.float(e.X)
		if width(from) != to {
			g.Buf.FCvt(to, 0, 0)
		}
		return
	}
	g.value(e.X)
	// The extended value of a smaller type is the number itself.
	g.Buf.IntToF(to, 0, W64, width(from) < W64 || walk.Signed(from), X0)
}

// toInt converts a float to an integer in x0: the fraction is cut. The
// instruction gives what SPEC §7.1 asks for a float that does not fit 32 or 64
// bits: the nearest value of the type, and 0 for NaN. For a smaller type the
// limits are asked for behind it.
func (g *Gen) toInt(e *lower.Convert) {
	b := &g.Buf
	t, ok := e.To.(*lower.Int)
	if !ok {
		g.notYet("the conversion of a float")
		return
	}
	g.float(e.X)
	w := opWidth(t)
	b.FToInt(w, t.Signed, width(e.X.Type()), X0, 0)
	if t.Bits < 32 && e.Saturating {
		low, high, less, more := int64(0), int64(1)<<t.Bits-1, LO, HI
		if t.Signed {
			low, high, less, more = -1<<(t.Bits-1), 1<<(t.Bits-1)-1, LT, GT
		}
		if t.Signed {
			b.MovI(X1, low)
			b.RRR(SUBS, W32, XZR, X0, X1)
			b.CSel(W32, X0, X1, X0, less)
		}
		b.MovI(X1, high)
		b.RRR(SUBS, W32, XZR, X0, X1)
		b.CSel(W32, X0, X1, X0, more)
	}
	g.normalize(t)
}

// compareFloats compares the two sides of a comparison of floats and returns the
// condition that holds when it is true. A comparison with a NaN is false, but for
// !=; the instruction sets the flags then so that the conditions below do not
// hold, and their opposites do.
func (g *Gen) compareFloats(e *lower.Binary) Cond {
	g.floats(e.X, e.Y)
	g.Buf.FCmp(width(e.X.Type()), 0, 1)
	switch e.Op {
	case lower.Eq:
		return EQ
	case lower.Ne:
		return NE
	case lower.Lt:
		return MI
	case lower.Le:
		return LS
	case lower.Gt:
		return GT
	}
	return GE
}

// assignFloat stores a float. One that is only moved is copied as bytes.
func (g *Gen) assignFloat(dst lower.Place, src lower.Expr) {
	t := dst.Type()
	switch src := src.(type) {
	case *lower.Load, *lower.Zero:
		g.assignMem(dst, src)
		return
	case *lower.Const:
		m := g.addr(dst)
		g.Buf.MovI(X2, walk.FloatBits(src))
		w := width(t)
		g.Buf.Str(w, X2, g.reach(m, w, X16))
		return
	}
	g.float(src)
	g.storeFloat(dst)
}

// storeFloat stores d0 in a place.
func (g *Gen) storeFloat(dst lower.Place) {
	w := width(dst.Type())
	if m, ok := g.semi(dst, X9); ok {
		g.Buf.FStr(w, 0, g.reach(m, w, X16))
		return
	}
	frame := g.frame
	kept := g.keepFloat()
	m := g.addr(dst)
	g.loadFloat(w, 0, kept)
	g.frame = frame
	g.Buf.FStr(w, 0, g.reach(m, w, X16))
}
