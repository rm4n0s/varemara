package amd64

import (
	"math"

	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/rewrite"
)

// constant returns an integer, a truth value or a pointer as rax holds it.
func constant(c *lower.Const) int64 {
	if t, ok := c.Typ.(*lower.Int); ok && t.Bits < 64 {
		shift := 64 - uint(t.Bits)
		if t.Signed {
			return int64(c.Bits<<shift) >> shift
		}
		return int64(c.Bits << shift >> shift)
	}
	return int64(c.Bits)
}

func fits32(v int64) bool { return v >= math.MinInt32 && v <= math.MaxInt32 }

// simple reports whether simpleTo can work the value out: it is a constant,
// a value in a direct place, or an address there.
func (g *Gen) simple(e lower.Expr) bool {
	if classOf(e.Type()) != classInt {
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
		return g.simple(e.X) && keeps(e.X.Type(), e.To)
	}
	return false
}

// simpleTo puts a simple value into r. It changes no other register, and not
// the flags.
func (g *Gen) simpleTo(r Reg, e lower.Expr) {
	b := &g.Buf
	switch e := e.(type) {
	case *lower.Const:
		b.MovRI(r, constant(e))
	case *lower.Zero:
		b.MovRI(r, 0)
	case *lower.FuncAddr:
		b.Lea(r, MemSym(g.syms.Symbol(e.Fn), 0))
	case *lower.DataAddr:
		b.Lea(r, MemSym(g.syms.Symbol(e.Data), 0))
	case *lower.Load:
		m, _ := g.direct(e.X)
		g.load(e.Type(), r, m)
	case *lower.AddrOf:
		m, _ := g.direct(e.X)
		b.Lea(r, m)
	case *lower.Convert:
		g.simpleTo(r, e.X)
	}
}

// keeps reports whether a value of the type from, in a register, is the same
// 64 bits as a value of the type to.
func keeps(from, to lower.Type) bool {
	if classOf(from) != classInt || classOf(to) != classInt {
		return false
	}
	t, ok := to.(*lower.Int)
	if !ok || t.Bits == 64 {
		return true
	}
	f, ok := from.(*lower.Int)
	if !ok {
		return width(from) == W8 // a truth value is 0 or 1
	}
	if f.Signed == t.Signed {
		return f.Bits <= t.Bits
	}
	return !f.Signed && f.Bits < t.Bits
}

// normalize extends what rax holds, whose low bits are a value of the type t,
// to 64 bits.
func (g *Gen) normalize(t lower.Type) {
	w := width(t)
	switch {
	case w == W64:
	case signed(t):
		g.Buf.MovSX(w, RAX, RAX)
	default:
		g.Buf.MovZX(w, RAX, RAX)
	}
}

// value works out a value of the class classInt into rax. It may change
// rcx, rdx and r11 too, and for floats the registers of those.
func (g *Gen) value(e lower.Expr) {
	if g.simple(e) {
		g.simpleTo(RAX, e)
		return
	}
	b := &g.Buf
	switch e := e.(type) {
	case *lower.Load:
		g.load(e.Type(), RAX, g.addr(e.X))
	case *lower.AddrOf:
		if m := g.addr(e.X); m != MemB(RAX, 0) || !g.applies(rewrite.AddressOfPlace, address) {
			b.Lea(RAX, m)
		}
	case *lower.Unary:
		g.unary(e)
	case *lower.Binary:
		g.binary(e)
	case *lower.Convert:
		g.convert(e)
	case *lower.VecBits:
		g.vecBits(e)
	case *lower.CPUFeatures:
		g.flow.own(&g.Buf, FeaturesFunc)
		g.Buf.CallSym(g.syms.Symbol(FeaturesFunc)) // its code says what it changes
		g.Buf.stack.call(featuresPushes)
	default:
		g.notYet("a value")
	}
}

// xy works out two values: x into rax and y into rcx.
func (g *Gen) xy(x, y lower.Expr) {
	b := &g.Buf
	switch {
	case g.simple(y):
		g.value(x)
		g.simpleTo(RCX, y)
	case g.simple(x):
		g.value(y)
		b.MovRR(W64, RCX, RAX)
		g.simpleTo(RAX, x)
	default:
		g.value(y)
		b.Push(RAX)
		g.value(x)
		b.Pop(RCX)
	}
}

// An operand is the right side of an operation whose left side is in rax: a
// number in the instruction, a value in memory, or rcx.
type operand struct {
	kind uint8 // inReg, inImm or inMem
	imm  int32
	mem  Mem
}

const (
	inReg = iota
	inImm
	inMem
)

// operands works out x into rax and returns where y is, for an operation of
// the width w. Memory is read only when it holds as many bits as the
// operation works on.
func (g *Gen) operands(x, y lower.Expr, w Width) operand {
	switch y := y.(type) {
	case *lower.Const:
		v := constant(y)
		if w == W32 {
			v = int64(int32(v)) // the low bits are what counts
		}
		if fits32(v) {
			g.value(x)
			return operand{kind: inImm, imm: int32(v)}
		}
	case *lower.Load:
		if m, ok := g.direct(y.X); ok && width(y.Type()) == w {
			g.value(x)
			return operand{kind: inMem, mem: m}
		}
	}
	g.xy(x, y)
	return operand{}
}

func (g *Gen) alu(op ALU, w Width, o operand) {
	switch o.kind {
	case inImm:
		g.Buf.AluRI(op, w, RAX, o.imm)
	case inMem:
		g.Buf.AluRM(op, w, RAX, o.mem)
	default:
		g.Buf.AluRR(op, w, RAX, RCX)
	}
}

// opWidth is the width of the arithmetic on a type: the processor works on 32
// bits as fast as on fewer, and a result is extended afterwards.
func opWidth(t lower.Type) Width {
	if width(t) == W64 {
		return W64
	}
	return W32
}

func (g *Gen) unary(e *lower.Unary) {
	b := &g.Buf
	t := e.X.Type()
	g.value(e.X)
	switch e.Op {
	case lower.Not:
		b.AluRI(XOR, W32, RAX, 1)
	case lower.Neg:
		b.Neg(opWidth(t), RAX)
		g.normalize(t)
	case lower.Compl:
		b.Not(W64, RAX)
		g.normalize(t)
	case lower.BitLen:
		// The instruction gives the number of the highest bit, and only
		// the flag for 0.
		b.MovRI(RCX, -1)
		b.Bsr(W64, RAX, RAX)
		b.Cmov(CondE, W64, RAX, RCX)
		b.AluRI(ADD, W64, RAX, 1)
	case lower.TrailingZeros:
		b.MovRI(RCX, 64)
		b.Bsf(W64, RAX, RAX)
		b.Cmov(CondE, W64, RAX, RCX)
	default:
		g.notYet("the operation " + e.Op.String())
	}
}

func (g *Gen) binary(e *lower.Binary) {
	b := &g.Buf
	if e.Op.IsComparison() {
		if classOf(e.X.Type()) == classFloat {
			g.compareFloats(e)
			return
		}
		c := g.compare(e)
		g.setCond(c)
		return
	}
	t := e.X.Type()
	w := opWidth(t)
	switch e.Op {
	case lower.Add:
		g.alu(ADD, w, g.operands(e.X, e.Y, w))
		g.normalize(t)
	case lower.Sub:
		g.alu(SUB, w, g.operands(e.X, e.Y, w))
		g.normalize(t)

	// The bits of two extended values stay extended, when all 64 of them
	// take part.
	case lower.And:
		g.alu(AND, W64, g.operands(e.X, e.Y, W64))
	case lower.Or:
		g.alu(OR, W64, g.operands(e.X, e.Y, W64))
	case lower.Xor:
		g.alu(XOR, W64, g.operands(e.X, e.Y, W64))
	case lower.AndNot:
		g.xy(e.X, e.Y)
		b.Not(W64, RCX)
		b.AluRR(AND, W64, RAX, RCX)

	case lower.Mul:
		if c, ok := e.Y.(*lower.Const); ok {
			g.value(e.X)
			g.times(RAX, t, constant(c))
			g.normalize(t)
			return
		}
		if o := g.operands(e.X, e.Y, w); o.kind == inMem {
			b.ImulRM(w, RAX, o.mem)
		} else {
			b.ImulRR(w, RAX, RCX)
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
		b.Mul(W64, RCX)
		b.MovRR(W64, RAX, RDX)
	default:
		g.notYet("the operation " + e.Op.String())
	}
}

func (g *Gen) ptrAdd(e *lower.Binary) {
	b := &g.Buf
	size := int64(1)
	if p := e.X.Type().(*lower.Ptr); p.Elem != nil {
		size = lower.Sizeof(p.Elem)
	}
	if n, ok := g.distance(e.Y, size); ok && fits32(n) {
		g.value(e.X)
		if n != 0 {
			b.AluRI(ADD, W64, RAX, int32(n))
		}
		return
	}
	g.xy(e.X, e.Y)
	if m := g.scaled(MemB(RAX, 0), RCX, size); m != MemB(RAX, 0) {
		b.Lea(RAX, m)
	}
}

// divide works out a quotient or a remainder. The divisor is not zero: the
// statements before the division checked it. The processor refuses the
// smallest value by -1, so a divisor that may be -1 takes a way of its own:
// the quotient is the negation, which wraps around, and the remainder is 0.
func (g *Gen) divide(e *lower.Binary) {
	b := &g.Buf
	t := e.X.Type()
	w := opWidth(t)
	rem := e.Op == lower.Rem
	c, constantY := e.Y.(*lower.Const)
	if !signed(t) {
		if constantY {
			if shift, ok := g.ruled(rewrite.DividePower, t, c.Bits); ok && !rem {
				g.value(e.X)
				g.shiftRight(RAX, shift)
				return
			}
			if mask, ok := g.ruled(rewrite.RemainderPower, t, c.Bits); ok && rem {
				g.value(e.X)
				if mask <= math.MaxInt32 {
					b.AluRI(AND, W64, RAX, int32(mask))
				} else {
					b.MovRI(RCX, int64(mask))
					b.AluRR(AND, W64, RAX, RCX)
				}
				return
			}
		}
		g.xy(e.X, e.Y)
		b.AluRR(XOR, W32, RDX, RDX)
		b.Div(w, RCX)
		if rem {
			b.MovRR(W64, RAX, RDX)
		}
		return // both are smaller than what was divided: they stay extended
	}

	g.xy(e.X, e.Y)
	var special, done Label
	mayBeMinus1 := true
	if constantY {
		plain := rewrite.DividePlain
		if rem {
			plain = rewrite.RemainderPlain
		}
		_, ok := g.ruled(plain, t, c.Bits)
		mayBeMinus1 = !ok
	}
	if mayBeMinus1 {
		special, done = b.NewLabel(), b.NewLabel()
		b.AluRI(CMP, W64, RCX, -1)
		b.Jcc(CondE, special)
	}
	if w == W64 {
		b.Cqo()
	} else {
		b.Cdq()
	}
	b.Idiv(w, RCX)
	if rem {
		b.MovRR(W64, RAX, RDX)
	}
	if mayBeMinus1 {
		b.Jmp(done)
		b.Bind(special)
		if rem {
			b.MovRI(RAX, 0)
		} else {
			b.Neg(w, RAX)
		}
		b.Bind(done)
	}
	g.normalize(t)
}

// shift works out a shift by any count (SPEC §7.1): a count of the width or
// more gives 0, or -1 for a negative number shifted right. The processor
// looks at the low six bits of the count alone. The shift itself is done on
// all 64 bits, so only a count of 64 and more needs care.
func (g *Gen) shift(e *lower.Binary) {
	b := &g.Buf
	t := e.X.Type()
	sign := signed(t)
	if c, ok := e.Y.(*lower.Const); ok && g.shiftConst(e, c.Bits) {
		return
	}

	g.xy(e.X, e.Y)
	if e.Op == lower.Shr && sign {
		if e.Wide {
			b.MovRI(RDX, 63)
			b.AluRR(CMP, W64, RCX, RDX)
			b.Cmov(CondA, W64, RCX, RDX)
		}
		b.ShiftCL(SAR, W64, RAX)
		return
	}
	op := SHR
	if e.Op == lower.Shl {
		op = SHL
	}
	b.ShiftCL(op, W64, RAX)
	if e.Wide {
		// rdx is all ones for a count below 64, and zero otherwise.
		b.AluRI(CMP, W64, RCX, 64)
		b.AluRR(SBB, W64, RDX, RDX)
		b.AluRR(AND, W64, RAX, RDX)
	}
	if e.Op == lower.Shl {
		g.normalize(t)
	}
}

// shiftConst works out a shift by a constant, when there is a rule for it.
func (g *Gen) shiftConst(e *lower.Binary, n uint64) bool {
	t := e.X.Type()
	zero, plain, all := rewrite.ShiftRightZero, rewrite.ShiftRightPlain, rewrite.ShiftRightAll
	op := SHR
	switch {
	case e.Op == lower.Shl:
		zero, plain, all = rewrite.ShiftLeftZero, rewrite.ShiftLeftPlain, rewrite.ShiftLeftAll
		op = SHL
	case signed(t):
		op = SAR
	}
	if _, ok := g.ruled(zero, t, n); ok {
		g.value(e.X)
		return true
	}
	if _, ok := g.ruled(all, t, n); ok {
		g.Buf.MovRI(RAX, 0)
		return true
	}
	if _, ok := g.ruled(plain, t, n); !ok {
		if op != SAR {
			return false
		}
		if n, ok = g.ruled(rewrite.ShiftRightSigns, t, n); !ok {
			return false
		}
	}
	g.value(e.X)
	g.Buf.ShiftI(op, W64, RAX, uint8(n))
	if op == SHL {
		g.normalize(t)
	}
	return true
}

func (g *Gen) convert(e *lower.Convert) {
	from := e.X.Type()
	if classOf(from) == classFloat {
		g.toInt(e)
		return
	}
	g.value(e.X)
	if !keeps(from, e.To) {
		g.normalize(e.To)
	}
}

// setCond makes rax 1 when the condition holds and 0 otherwise.
func (g *Gen) setCond(c Cond) {
	g.Buf.SetCC(c, RAX)
	g.Buf.MovZX(W8, RAX, RAX)
}

// compare compares the two sides of a comparison of integers, truth values
// or pointers, and returns the condition that holds when it is true.
func (g *Gen) compare(e *lower.Binary) Cond {
	t := e.X.Type()
	w := opWidth(t)
	o := g.operands(e.X, e.Y, w)
	byZero := false
	if o.kind == inImm {
		_, byZero = g.Rules.Apply(rewrite.CompareZero, compared(e), uint64(o.imm), 0)
	}
	if byZero {
		g.Buf.TestRR(w, RAX, RAX)
	} else {
		g.alu(CMP, w, o)
	}
	sign := signed(t)
	switch e.Op {
	case lower.Eq:
		return CondE
	case lower.Ne:
		return CondNE
	case lower.Lt:
		if sign {
			return CondL
		}
		return CondB
	case lower.Le:
		if sign {
			return CondLE
		}
		return CondBE
	case lower.Gt:
		if sign {
			return CondG
		}
		return CondA
	}
	if sign {
		return CondGE
	}
	return CondAE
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
		if _, ok := g.Rules.Apply(rule, condition, e.Bits, 0); ok {
			if (e.Bits != 0) == want {
				b.Jmp(to)
			}
			return
		}
	case *lower.Unary:
		if e.Op == lower.Not && g.applies(rewrite.IfNot, condition) {
			g.jump(e.X, !want, to)
			return
		}
	case *lower.Load:
		if m, ok := g.direct(e.X); ok {
			b.AluMI(CMP, W8, m, 0)
			b.Jcc(truth(want), to)
			return
		}
	case *lower.Binary:
		_, isBool := e.X.Type().(*lower.Bool)
		switch {
		case e.Op.IsComparison() && !g.applies(rewrite.IfCompare, compared(e)):
		case e.Op.IsComparison() && classOf(e.X.Type()) == classFloat:
			g.jumpFloats(e, want, to)
			return
		case e.Op.IsComparison() && (want || g.applies(rewrite.NotCompare, compared(e))):
			c := g.compare(e)
			if !want {
				c = c.Not()
			}
			b.Jcc(c, to)
			return
		// Both sides of an And and of an Or can be worked out, and the
		// second need not be when the first decides.
		case !isBool || e.Op != lower.And && e.Op != lower.Or:
		case e.Op == lower.And && !g.applies(rewrite.IfAnd, condition), e.Op == lower.Or && !g.applies(rewrite.IfOr, condition):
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
	b.TestRR(W32, RAX, RAX)
	b.Jcc(truth(want), to)
}

// truth is the condition after a comparison of a truth value with 0.
func truth(want bool) Cond {
	if want {
		return CondNE
	}
	return CondE
}
