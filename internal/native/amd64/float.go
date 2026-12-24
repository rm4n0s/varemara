package amd64

import (
	"math"

	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/rewrite"
)

// Floats are worked out in xmm0, with xmm1 for the right side of an
// operation. A float that waits for another waits on the stack, as an
// integer does. Every operation is the one of IEEE 754 on its type, rounded
// by itself (SPEC §7.1): the instructions of SSE2 are just that.

// floatBits returns the bits of a float constant in memory.
func floatBits(c *lower.Const) int64 {
	if width(c.Typ) == W32 {
		return int64(math.Float32bits(float32(c.Float)))
	}
	return int64(math.Float64bits(c.Float))
}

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

// simpleFloatTo puts a simple float into r. It may change rax.
func (g *Gen) simpleFloatTo(r XReg, e lower.Expr) {
	switch e := e.(type) {
	case *lower.Const:
		g.floatConst(r, RAX, width(e.Typ), floatBits(e))
	case *lower.Zero:
		g.Buf.XorX(r, r)
	case *lower.Load:
		m, _ := g.direct(e.X)
		g.Buf.MovXM(width(e.Type()), r, m)
	}
}

// floatConst puts the bits of a float into r, by way of the register tmp.
func (g *Gen) floatConst(r XReg, tmp Reg, w Width, bits int64) {
	if _, ok := g.Rules.Apply(rewrite.ZeroByXor, address, uint64(bits), 0); ok {
		g.Buf.XorX(r, r)
		return
	}
	g.Buf.MovRI(tmp, bits)
	g.Buf.MovdXR(w, r, tmp)
}

// float works out a value of the class classFloat into xmm0. It may change
// every register that value may change, and xmm1.
func (g *Gen) float(e lower.Expr) {
	if g.simpleFloat(e) {
		g.simpleFloatTo(0, e)
		return
	}
	b := &g.Buf
	w := width(e.Type())
	switch e := e.(type) {
	case *lower.Load:
		b.MovXM(w, 0, g.addr(e.X))
	case *lower.Unary:
		g.float(e.X)
		switch e.Op {
		case lower.Neg:
			// The sign alone is turned: the negation of 0 is -0.
			sign := int64(math.MinInt64)
			if w == W32 {
				sign = 1 << 31
			}
			g.floatConst(1, RAX, w, sign)
			b.XorX(0, 1)
		case lower.Sqrt:
			b.SSE(SSESqrt, w, 0, 0)
		default:
			g.notYet("the operation " + e.Op.String())
		}
	case *lower.Binary:
		var op SSEOp
		switch e.Op {
		case lower.Add:
			op = SSEAdd
		case lower.Sub:
			op = SSESub
		case lower.Mul:
			op = SSEMul
		case lower.Div:
			op = SSEDiv
		default:
			g.notYet("the operation " + e.Op.String())
		}
		g.floats(e.X, e.Y)
		b.SSE(op, w, 0, 1)
	case *lower.Convert:
		g.toFloat(e)
	default:
		g.notYet("a float")
	}
}

// floats works out two floats: x into xmm0 and y into xmm1.
func (g *Gen) floats(x, y lower.Expr) {
	if g.simpleFloat(y) {
		g.float(x)
		g.simpleFloatTo(1, y)
		return
	}
	b := &g.Buf
	g.float(y)
	if g.simpleFloat(x) {
		b.MovXX(1, 0)
		g.simpleFloatTo(0, x)
		return
	}
	b.MovdRX(W64, RAX, 0)
	b.Push(RAX)
	g.float(x)
	b.Pop(RAX)
	b.MovdXR(W64, 1, RAX)
}

// toFloat converts a number to a float.
func (g *Gen) toFloat(e *lower.Convert) {
	b := &g.Buf
	from, to := e.X.Type(), width(e.To)
	if classOf(from) == classFloat {
		g.float(e.X)
		if width(from) != to {
			b.CvtFloat(to, 0, 0)
		}
		return
	}
	g.value(e.X)
	// The extended value of a smaller type is the number itself.
	g.intToFloat(to, width(from) < W64 || signed(from))
}

// intToFloat converts the 64 bits in rax to a float of the width to in xmm0.
// It may change rcx.
func (g *Gen) intToFloat(to Width, signed bool) {
	b := &g.Buf
	if signed {
		b.CvtIntFloat(to, 0, W64, RAX)
		return
	}
	// The instruction takes a number with a sign. One that has the highest
	// bit set is halved, and doubled afterwards; the bit that the halving
	// drops is kept in the lowest one, where it decides the rounding.
	large, done := b.NewLabel(), b.NewLabel()
	b.TestRR(W64, RAX, RAX)
	b.Jcc(CondS, large)
	b.CvtIntFloat(to, 0, W64, RAX)
	b.Jmp(done)
	b.Bind(large)
	b.MovRR(W64, RCX, RAX)
	b.ShiftI(SHR, W64, RCX, 1)
	b.AluRI(AND, W32, RAX, 1)
	b.AluRR(OR, W64, RCX, RAX)
	b.CvtIntFloat(to, 0, W64, RCX)
	b.SSE(SSEAdd, to, 0, 0)
	b.Bind(done)
}

// toInt converts a float to an integer in rax: the fraction is cut. When the
// value may not fit, the result is the nearest value of the type, and 0 for
// NaN (SPEC §7.1).
func (g *Gen) toInt(e *lower.Convert) {
	b := &g.Buf
	t, ok := e.To.(*lower.Int)
	if !ok {
		g.notYet("the conversion of a float")
		return
	}
	g.float(e.X)
	if width(e.X.Type()) == W32 {
		b.CvtFloat(W64, 0, 0) // exact
	}
	done := b.NewLabel()
	if e.Saturating {
		// The limits as float64: the largest int64 and uint64 are rounded up
		// to the power of two there, which does not fit, so "or equal" is
		// right for every type.
		low, high := int64(0), int64(-1) // as rax holds them
		lowFloat, highFloat := 0.0, math.Ldexp(1, t.Bits)
		if t.Signed {
			low, high = -1<<(t.Bits-1), 1<<(t.Bits-1)-1
			lowFloat, highFloat = -math.Ldexp(1, t.Bits-1), math.Ldexp(1, t.Bits-1)
		} else if t.Bits < 64 {
			high = 1<<t.Bits - 1
		}
		if t.Bits < 64 {
			highFloat--
		}
		b.MovRI(RAX, 0)
		b.Ucomi(W64, 0, 0)
		b.Jcc(CondP, done)
		g.floatConst(1, RCX, W64, int64(math.Float64bits(lowFloat)))
		b.MovRI(RAX, low)
		b.Ucomi(W64, 1, 0)
		b.Jcc(CondAE, done)
		g.floatConst(1, RCX, W64, int64(math.Float64bits(highFloat)))
		b.MovRI(RAX, high)
		b.Ucomi(W64, 0, 1)
		b.Jcc(CondAE, done)
	}
	if t.Signed || t.Bits < 64 {
		b.CvtFloatInt(W64, W64, RAX, 0)
		b.Bind(done)
		return
	}
	// A uint64 from 2^63 on: that much less is converted, and the highest
	// bit set afterwards.
	large := b.NewLabel()
	g.floatConst(1, RCX, W64, int64(math.Float64bits(math.Ldexp(1, 63))))
	b.Ucomi(W64, 0, 1)
	b.Jcc(CondAE, large)
	b.CvtFloatInt(W64, W64, RAX, 0)
	b.Jmp(done)
	b.Bind(large)
	b.SSE(SSESub, W64, 0, 1)
	b.CvtFloatInt(W64, W64, RAX, 0)
	b.MovRI(RCX, math.MinInt64)
	b.AluRR(XOR, W64, RAX, RCX)
	b.Bind(done)
}

// A comparison of floats sets the flags as one of numbers without a sign
// does, and for a NaN as if the left side were below and equal and "parity"
// besides. "Above" is false then, so the orders are all asked as "above",
// with the sides changed where they must be.

// compareOrder compares the sides of Lt, Le, Gt or Ge and returns the
// condition that holds when it is true. Its opposite holds when it is not,
// also for a NaN.
func (g *Gen) compareOrder(e *lower.Binary) Cond {
	g.floats(e.X, e.Y)
	w := width(e.X.Type())
	if e.Op == lower.Lt || e.Op == lower.Le {
		g.Buf.Ucomi(w, 1, 0)
	} else {
		g.Buf.Ucomi(w, 0, 1)
	}
	if e.Op == lower.Lt || e.Op == lower.Gt {
		return CondA
	}
	return CondAE
}

// compareFloats makes rax the truth of a comparison of floats.
func (g *Gen) compareFloats(e *lower.Binary) {
	b := &g.Buf
	if e.Op != lower.Eq && e.Op != lower.Ne {
		g.setCond(g.compareOrder(e))
		return
	}
	g.floats(e.X, e.Y)
	b.Ucomi(width(e.X.Type()), 0, 1)
	if e.Op == lower.Eq {
		b.SetCC(CondE, RAX)
		b.SetCC(CondNP, RCX)
		b.AluRR(AND, W32, RAX, RCX)
	} else {
		b.SetCC(CondNE, RAX)
		b.SetCC(CondP, RCX)
		b.AluRR(OR, W32, RAX, RCX)
	}
	b.MovZX(W8, RAX, RAX)
}

// jumpFloats goes to the label when the comparison of floats is want.
func (g *Gen) jumpFloats(e *lower.Binary, want bool, to Label) {
	b := &g.Buf
	if e.Op != lower.Eq && e.Op != lower.Ne {
		c := g.compareOrder(e)
		if !want {
			c = c.Not()
		}
		b.Jcc(c, to)
		return
	}
	g.floats(e.X, e.Y)
	b.Ucomi(width(e.X.Type()), 0, 1)
	if (e.Op == lower.Eq) != want {
		b.Jcc(CondNE, to)
		b.Jcc(CondP, to)
		return
	}
	different := b.NewLabel()
	b.Jcc(CondP, different)
	b.Jcc(CondE, to)
	b.Bind(different)
}

// assignFloat stores a float. One that is only moved is copied as bytes.
func (g *Gen) assignFloat(dst lower.Place, src lower.Expr) {
	b := &g.Buf
	t := dst.Type()
	switch src := src.(type) {
	case *lower.Load, *lower.Zero:
		g.assignMem(dst, src)
		return
	case *lower.Const:
		m := g.addr(dst)
		b.MovRI(RDX, floatBits(src))
		b.MovMR(width(t), m, RDX)
		return
	}
	g.float(src)
	g.storeFloat(dst)
}

// storeFloat stores xmm0 in a place.
func (g *Gen) storeFloat(dst lower.Place) {
	b := &g.Buf
	w := width(dst.Type())
	if m, ok := g.semi(dst, RCX); ok {
		b.MovMX(w, m, 0)
		return
	}
	b.MovdRX(W64, RAX, 0)
	b.Push(RAX)
	m := g.addr(dst)
	b.Pop(RDX)
	b.MovMR(w, m, RDX)
}
