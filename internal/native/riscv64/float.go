package riscv64

import (
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/native/walk"
)

// Floats are worked out in fa0, with fa1 for the right side of an operation. Every
// operation is the one of IEEE 754 on its type, rounded by itself (SPEC §7.1):
// a multiplication and an addition are never joined to one instruction, which
// would round once.
//
// A register has 64 bits, and a float of 32 bits stands in the lower half of one
// whose upper half is all ones: anything else there is a NaN for the processor.
// Every instruction that writes such a float sees to it, and a register that waits in
// the frame is kept with all its bits.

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

// simpleFloatTo puts a simple float into r. It may change t2.
func (g *Gen) simpleFloatTo(r FReg, e lower.Expr) {
	switch e := e.(type) {
	case *lower.Const:
		g.floatConst(r, width(e.Typ), walk.FloatBits(e))
	case *lower.Zero:
		g.floatConst(r, width(e.Typ), 0)
	case *lower.Load:
		m, _ := g.direct(e.X)
		g.loadFloat(width(e.Type()), r, m)
	}
}

// floatConst puts the float with the bits given into r. It may change t2.
func (g *Gen) floatConst(r FReg, w Width, bits int64) {
	from := Zero
	if bits != 0 {
		g.Buf.MovI(T2, bits)
		from = T2
	}
	g.Buf.FMovFrom(w, r, from)
}

// loadFloat reads a float from m into r. It may change t2.
func (g *Gen) loadFloat(w Width, r FReg, m Mem) {
	if m.Sym >= 0 {
		g.Buf.FLoadSym(w, r, m.Sym, m.Disp, T2)
		return
	}
	m = g.reach(m, T2)
	g.Buf.FLoad(w, r, m.Base, m.Disp)
}

// storeFloatAt writes the float in r to m. It may change t2.
func (g *Gen) storeFloatAt(w Width, m Mem, r FReg) {
	if m.Sym >= 0 {
		g.Buf.FStoreSym(w, r, m.Sym, m.Disp, T2)
		return
	}
	m = g.reach(m, T2)
	g.Buf.FStore(w, r, m.Base, m.Disp)
}

// keepFloat stores fa0 in the frame until the statement ends.
func (g *Gen) keepFloat() Mem {
	m := inFrame(g.alloc(8, 8))
	g.storeFloatAt(W64, m, FA0)
	return m
}

// float works out a value of the class walk.ClassFloat into fa0. It may change
// every register that value may change, fa1 and ft0.
func (g *Gen) float(e lower.Expr) {
	if g.simpleFloat(e) {
		g.simpleFloatTo(FA0, e)
		return
	}
	b := &g.Buf
	w := width(e.Type())
	switch e := e.(type) {
	case *lower.Load:
		g.loadFloat(w, FA0, g.addr(e.X))
	case *lower.Unary:
		g.float(e.X)
		switch e.Op {
		case lower.Neg:
			b.FRR(FNEG, w, FA0, FA0) // the sign alone is turned: the negation of 0 is -0
		case lower.Sqrt:
			b.FRR(FSQRT, w, FA0, FA0)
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
		b.FRRR(op, w, FA0, FA0, FA1)
	case *lower.Convert:
		g.toFloat(e)
	default:
		g.notYet("a float")
	}
}

// floats works out two floats: x into fa0 and y into fa1.
func (g *Gen) floats(x, y lower.Expr) {
	if g.simpleFloat(y) {
		g.float(x)
		g.simpleFloatTo(FA1, y)
		return
	}
	g.float(y)
	if g.simpleFloat(x) {
		g.Buf.FRR(FMV, W64, FA1, FA0)
		g.simpleFloatTo(FA0, x)
		return
	}
	frame := g.frame
	m := g.keepFloat()
	g.float(x)
	g.loadFloat(W64, FA1, m)
	g.frame = frame
}

// toFloat converts a number to a float.
func (g *Gen) toFloat(e *lower.Convert) {
	from, to := e.X.Type(), width(e.To)
	if walk.ClassOf(from) == walk.ClassFloat {
		g.float(e.X)
		if width(from) != to {
			g.Buf.FCvt(to, FA0, FA0)
		}
		return
	}
	g.value(e.X)
	// The extended value of a smaller type is the number itself.
	g.Buf.IntToF(to, FA0, W64, width(from) < W64 || walk.Signed(from), A0)
}

// toInt converts a float to an integer in a0: the fraction is cut. The
// instruction gives what SPEC §7.1 asks for a float that does not fit 32 or 64
// bits, the nearest value of the type, but the largest one for NaN, for which the
// result is 0. For a smaller type the limits are asked for behind it.
func (g *Gen) toInt(e *lower.Convert) {
	b := &g.Buf
	t, ok := e.To.(*lower.Int)
	if !ok {
		g.notYet("the conversion of a float")
		return
	}
	g.float(e.X)
	from := width(e.X.Type())
	w := max(width(t), W32)
	b.FToInt(w, t.Signed, from, A0, FA0)
	b.FCompare(FEQ, from, T4, FA0, FA0) // 0 for a NaN alone
	b.RRR(SUB, T4, Zero, T4)
	b.RRR(AND, A0, A0, T4)
	switch {
	case w == W64, t.Bits == 32 && t.Signed:
		return // the result is extended already
	case t.Bits < 32 && e.Saturating && t.Signed:
		g.limit(GE, -1<<(t.Bits-1))
		g.limit(LT, 1<<(t.Bits-1))
	case t.Bits < 32 && e.Saturating:
		g.extend(W32, false, A0, A0)
		g.limit(LTU, 1<<t.Bits)
	}
	g.normalize(t)
}

// limit writes a0 = the last number for which the condition holds against end, when
// it does not hold for a0.
func (g *Gen) limit(c Cond, end int64) {
	b := &g.Buf
	last := end
	if c != GE {
		last--
	}
	holds := b.NewLabel()
	b.MovI(A1, end)
	b.Branch(c, A0, A1, holds)
	b.MovI(A0, last)
	b.Bind(holds)
}

// compareFloats writes a0 = 1 when the comparison of floats is true and 0 otherwise,
// or the opposite, which is what it reports. A comparison with a NaN is false, but
// for !=, which is the opposite of ==.
func (g *Gen) compareFloats(e *lower.Binary) (opposite bool) {
	g.floats(e.X, e.Y)
	op, n, m := FEQ, FA0, FA1
	switch e.Op {
	case lower.Lt:
		op = FLT
	case lower.Le:
		op = FLE
	case lower.Gt:
		op, n, m = FLT, FA1, FA0
	case lower.Ge:
		op, n, m = FLE, FA1, FA0
	}
	g.Buf.FCompare(op, width(e.X.Type()), A0, n, m)
	return e.Op == lower.Ne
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
		g.Buf.MovI(A2, walk.FloatBits(src))
		g.storeWidth(width(t), m, A2)
		return
	}
	g.float(src)
	g.storeFloat(dst)
}

// storeFloat stores fa0 in a place.
func (g *Gen) storeFloat(dst lower.Place) {
	w := width(dst.Type())
	if m, ok := g.semi(dst, T0); ok {
		g.storeFloatAt(w, m, FA0)
		return
	}
	frame := g.frame
	kept := g.keepFloat()
	m := g.addr(dst)
	g.loadFloat(W64, FA0, kept)
	g.frame = frame
	g.storeFloatAt(w, m, FA0)
}
