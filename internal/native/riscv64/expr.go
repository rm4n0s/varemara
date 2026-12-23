package riscv64

import (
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

// simpleTo puts a simple value into r. It changes no other register.
func (g *Gen) simpleTo(r Reg, e lower.Expr) {
	switch e := e.(type) {
	case *lower.Const:
		g.Buf.MovI(r, walk.Constant(e))
	case *lower.Zero:
		g.Buf.MovI(r, 0)
	case *lower.FuncAddr:
		g.Buf.AddrSym(r, g.syms.Symbol(e.Fn), 0)
	case *lower.DataAddr:
		g.Buf.AddrSym(r, g.syms.Symbol(e.Data), 0)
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

// normalize extends what a0 holds, whose low bits are a value of the type t,
// to 64 bits.
func (g *Gen) normalize(t lower.Type) {
	if w := width(t); w != W64 {
		g.extend(w, walk.Signed(t), A0, A0)
	}
}

// value works out a value of the class walk.ClassInt into a0. It may change
// a1, a2 and t2 to t6 too, and for floats fa0, fa1 and ft0.
func (g *Gen) value(e lower.Expr) {
	if g.simple(e) {
		g.simpleTo(A0, e)
		return
	}
	switch e := e.(type) {
	case *lower.Load:
		g.load(e.Type(), A0, g.addr(e.X))
	case *lower.AddrOf:
		g.lea(A0, g.addr(e.X))
	case *lower.Unary:
		g.unary(e)
	case *lower.Binary:
		g.binary(e)
	case *lower.Convert:
		g.convert(e)
	case *lower.CPUFeatures:
		g.Buf.MovI(A0, 0) // none of those that only some processors have
	default:
		g.notYet("a value")
	}
}

// xy works out two values: x into a0 and y into a1.
func (g *Gen) xy(x, y lower.Expr) {
	switch {
	case g.simple(y):
		g.value(x)
		g.simpleTo(A1, y)
	case g.simple(x):
		g.value(y)
		g.Buf.MovR(A1, A0)
		g.simpleTo(A0, x)
	default:
		g.value(y)
		w := g.wait(A0)
		g.value(x)
		g.resume(w, A1)
	}
}

// withNumber writes a0 = a0 op v, and reports false and writes nothing when no
// instruction does.
func (g *Gen) withNumber(op Op3, v int64) bool {
	var with OpI
	switch op {
	case ADD:
		with = ADDI
	case ADDW:
		with = ADDIW
	case SUB, SUBW:
		with, v = ADDI, -v // which is itself for the smallest number, and not Small
		if op == SUBW {
			with = ADDIW
		}
	case AND:
		with = ANDI
	case OR:
		with = ORI
	case XOR:
		with = XORI
	default:
		return false
	}
	if !Small(v) {
		return false
	}
	g.Buf.RRI(with, A0, A0, v)
	return true
}

// arith writes a0 = x op y.
func (g *Gen) arith(op Op3, x, y lower.Expr) {
	if c, ok := y.(*lower.Const); ok {
		g.value(x)
		if g.withNumber(op, walk.Constant(c)) {
			return
		}
		g.simpleTo(A1, y)
	} else {
		g.xy(x, y)
	}
	g.Buf.RRR(op, A0, A0, A1)
}

// ofWords is the bit that makes an Op3 the one on 32 bits, which extends its result
// with the sign.
const ofWords = ADDW ^ ADD

// arithOf is arith for a result that can leave the range of the type t.
func (g *Gen) arithOf(op Op3, t lower.Type, x, y lower.Expr) {
	if inWords(t) {
		g.arith(op|ofWords, x, y)
		return
	}
	g.arith(op, x, y)
	g.normalize(t)
}

func (g *Gen) unary(e *lower.Unary) {
	b := &g.Buf
	t := e.X.Type()
	g.value(e.X)
	switch e.Op {
	case lower.Not:
		b.RRI(XORI, A0, A0, 1)
	case lower.Neg:
		b.RRR(SUB, A0, Zero, A0)
		g.normalize(t)
	case lower.Compl:
		b.RRI(XORI, A0, A0, -1)
		g.normalize(t)
	case lower.BitLen:
		g.bitLen()
	case lower.TrailingZeros:
		// The zeros at the lower end become ones, and nothing else is left. Of 0
		// all bits are.
		b.RRI(ADDI, A1, A0, -1)
		b.RRI(XORI, A0, A0, -1)
		b.RRR(AND, A0, A0, A1)
		g.bitLen()
	default:
		g.notYet("the operation " + e.Op.String())
	}
}

// bitLen writes a0 = the number of bits that a0 needs. No instruction that every
// processor has counts bits: the upper half is asked for, and what is left of the
// number halved each time.
func (g *Gen) bitLen() {
	b := &g.Buf
	b.MovR(A1, Zero)
	for shift := int64(5); shift >= 0; shift-- {
		b.RRI(SRLI, T4, A0, 1<<shift)
		b.RRR(SLTU, T4, Zero, T4) // whether the upper half has something
		if shift > 0 {
			b.RRI(SLLI, T4, T4, shift)
		}
		b.RRR(SRL, A0, A0, T4)
		b.RRR(ADD, A1, A1, T4)
	}
	b.RRR(ADD, A0, A0, A1) // the last bit
}

func (g *Gen) binary(e *lower.Binary) {
	b := &g.Buf
	if e.Op.IsComparison() {
		if walk.ClassOf(e.X.Type()) == walk.ClassFloat {
			if g.compareFloats(e) {
				b.RRI(XORI, A0, A0, 1)
			}
			return
		}
		g.truth(g.compare(e))
		return
	}
	t := e.X.Type()
	switch e.Op {
	case lower.Add:
		g.arithOf(ADD, t, e.X, e.Y)
	case lower.Sub:
		g.arithOf(SUB, t, e.X, e.Y)

	// The bits of two extended values stay extended.
	case lower.And:
		g.arith(AND, e.X, e.Y)
	case lower.Or:
		g.arith(OR, e.X, e.Y)
	case lower.Xor:
		g.arith(XOR, e.X, e.Y)
	case lower.AndNot:
		g.xy(e.X, e.Y)
		b.RRI(XORI, A1, A1, -1)
		b.RRR(AND, A0, A0, A1)

	case lower.Mul:
		if c, ok := e.Y.(*lower.Const); ok {
			g.value(e.X)
			g.times(A0, t, walk.Constant(c))
			g.normalize(t)
		} else {
			g.arithOf(MUL, t, e.X, e.Y)
		}

	case lower.Div, lower.Rem:
		g.divide(e)
	case lower.Shl, lower.Shr:
		g.shift(e)

	case lower.PtrAdd:
		g.ptrAdd(e)
	case lower.MulHigh:
		g.xy(e.X, e.Y)
		b.RRR(MULHU, A0, A0, A1)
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
		g.addTo(A0, A0, n)
		return
	}
	g.xy(e.X, e.Y)
	g.scaled(MemB(A0, 0), size)
}

// divide works out a quotient or a remainder. The divisor is not zero: the
// statements before the division checked it. The smallest value by -1 is itself,
// as the processor says too, and the remainder of that is 0. Both sides are
// divided as numbers of 64 bits: only the smallest value of a smaller type by -1
// leaves its range.
func (g *Gen) divide(e *lower.Binary) {
	t := e.X.Type()
	rem := e.Op == lower.Rem
	signed := walk.Signed(t)
	if c, ok := e.Y.(*lower.Const); ok && !signed {
		if shift, ok := g.ruled(rewrite.DividePower, t, c.Bits); ok && !rem {
			g.value(e.X)
			g.shiftRight(A0, shift)
			return
		}
		if mask, ok := g.ruled(rewrite.RemainderPower, t, c.Bits); ok && rem {
			g.value(e.X)
			if !g.withNumber(AND, int64(mask)) {
				g.Buf.MovI(A1, int64(mask))
				g.Buf.RRR(AND, A0, A0, A1)
			}
			return
		}
	}
	op := DIVU
	switch {
	case signed && rem:
		op = REM
	case signed:
		op = DIV
	case rem:
		op = REMU
	}
	if inWords(t) {
		op |= ofWords // these are faster
	}
	g.xy(e.X, e.Y)
	g.Buf.RRR(op, A0, A0, A1)
	if op == DIV {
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
			// A count of 64 and more gets ones for its low bits: 63.
			b.RRI(SLTIU, T4, A1, 64)
			b.RRI(ADDI, T4, T4, -1)
			b.RRR(OR, A1, A1, T4)
		}
		b.RRR(SRA, A0, A0, A1)
		return
	}
	op := SRL
	if e.Op == lower.Shl {
		op = SLL
	}
	b.RRR(op, A0, A0, A1)
	if e.Wide {
		b.RRI(SLTIU, T4, A1, 64)
		b.RRR(SUB, T4, Zero, T4) // all ones for a count below 64
		b.RRR(AND, A0, A0, T4)
	}
	if e.Op == lower.Shl {
		g.normalize(t)
	}
}

// shiftConst works out a shift by a constant, when there is a rule for it.
func (g *Gen) shiftConst(e *lower.Binary, n uint64) bool {
	t := e.X.Type()
	zero, plain, all := rewrite.ShiftRightZero, rewrite.ShiftRightPlain, rewrite.ShiftRightAll
	op := SRLI
	switch {
	case e.Op == lower.Shl:
		zero, plain, all = rewrite.ShiftLeftZero, rewrite.ShiftLeftPlain, rewrite.ShiftLeftAll
		op = SLLI
	case walk.Signed(t):
		op = SRAI
	}
	if _, ok := g.ruled(zero, t, n); ok {
		g.value(e.X)
		return true
	}
	if _, ok := g.ruled(all, t, n); ok {
		g.Buf.MovI(A0, 0)
		return true
	}
	if _, ok := g.ruled(plain, t, n); !ok {
		if op != SRAI {
			return false
		}
		if n, ok = g.ruled(rewrite.ShiftRightSigns, t, n); !ok {
			return false
		}
	}
	g.value(e.X)
	g.Buf.RRI(op, A0, A0, int64(n))
	if op == SLLI {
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

// A test is a condition that holds for two registers or not.
type test struct {
	cond Cond
	n, m Reg
}

// compare compares the two sides of a comparison of integers, truth values
// or pointers, and returns what holds when it is true. Both sides are extended, so
// all 64 bits of them take part, whatever the type is.
func (g *Gen) compare(e *lower.Binary) test {
	right := A1
	if c, ok := e.Y.(*lower.Const); ok && walk.Constant(c) == 0 {
		g.value(e.X)
		right = Zero
	} else {
		g.xy(e.X, e.Y)
	}
	less, atLeast := LTU, GEU
	if walk.Signed(e.X.Type()) {
		less, atLeast = LT, GE
	}
	switch e.Op {
	case lower.Eq:
		return test{EQ, A0, right}
	case lower.Ne:
		return test{NE, A0, right}
	case lower.Lt:
		return test{less, A0, right}
	case lower.Le:
		return test{atLeast, right, A0}
	case lower.Gt:
		return test{less, right, A0}
	}
	return test{atLeast, A0, right}
}

// truth writes a0 = 1 when the test holds, and 0 otherwise.
func (g *Gen) truth(t test) {
	b := &g.Buf
	switch t.cond {
	case EQ, NE:
		if t.m != Zero {
			b.RRR(XOR, A0, t.n, t.m)
		}
		if t.cond == EQ {
			b.RRI(SLTIU, A0, A0, 1)
		} else {
			b.RRR(SLTU, A0, Zero, A0)
		}
	case LT:
		b.RRR(SLT, A0, t.n, t.m)
	case LTU:
		b.RRR(SLTU, A0, t.n, t.m)
	default:
		g.truth(test{t.cond.Not(), t.n, t.m})
		b.RRI(XORI, A0, A0, 1)
	}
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
				g.goTo(to)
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
	g.jumpTruth(want, to)
}

// jumpTruth goes to the label when a0, a truth value, is want.
func (g *Gen) jumpTruth(want bool, to Label) {
	c := EQ
	if want {
		c = NE
	}
	g.jumpIf(c, A0, Zero, to)
}

// jumpCompare goes to the label when the comparison is want.
func (g *Gen) jumpCompare(e *lower.Binary, want bool, to Label) {
	if walk.ClassOf(e.X.Type()) == walk.ClassFloat {
		opposite := g.compareFloats(e)
		g.jumpTruth(want != opposite, to)
		return
	}
	t := g.compare(e)
	if !want {
		t.cond = t.cond.Not()
	}
	g.jumpIf(t.cond, t.n, t.m, to)
}
