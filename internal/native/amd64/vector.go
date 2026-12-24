package amd64

import (
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/rewrite"
)

// Vectors (SPEC §5.4) are worked out in the xmm registers. The value of an
// expression is in xmm0, and of one with 256 bits the upper half in xmm1.
// The second operand of an operation is in xmm2 and xmm3, the third in xmm4
// and xmm5, and an operation may use the ones from xmm6 to xmm14 besides. An
// operand that waits for another one waits in the frame. The integer
// registers are those that value may change.
//
// An operation is written for one register, and done for each half. It may
// use what its function may use (SPEC §5.4, //vare:cpu): what SSE2 lacks is
// put together from what it has. With AVX2 one ymm register holds a vector of
// 256 bits, and the operations are the same: most instructions work on the
// two halves of it as on two registers.

// The registers of the operands.
const (
	vecX = X0
	vecY = X2
	vecZ = X4
)

// vecOf returns the vector type of an expression.
func vecOf(e lower.Expr) *lower.Vec { return e.Type().(*lower.Vec) }

// vecUnits returns the number of registers that a vector of the type t takes,
// and sets the length that the instructions after it work on.
func (g *Gen) vecUnits(t *lower.Vec) int {
	return g.vecUnitsOf(lower.Sizeof(t))
}

// vecUnitsOf is vecUnits for a number of bytes.
func (g *Gen) vecUnitsOf(size int64) int {
	switch {
	case size <= 16:
		g.Buf.SetVecLen(L128)
		return 1
	case !g.avx2:
		return 2
	}
	if !g.wide {
		g.needWide = true
	}
	g.Buf.SetVecLen(L256)
	return 1
}

// loadVec loads a vector of so many bytes into r, and the register after it.
func (g *Gen) loadVec(r XReg, m Mem, size int64) {
	for i := range XReg(g.vecUnitsOf(size)) {
		g.Buf.VecXM(MOVUPS, r+i, m.at(int64(i)*16))
	}
}

// storeVec stores it.
func (g *Gen) storeVec(m Mem, r XReg, size int64) {
	for i := range XReg(g.vecUnitsOf(size)) {
		g.Buf.VecMX(MOVUPS, m.at(int64(i)*16), r+i)
	}
}

// keepVec stores xmm0 and xmm1 in the frame until the statement ends.
func (g *Gen) keepVec(size int64) Mem {
	m := MemB(RBP, g.alloc(size, 16))
	g.storeVec(m, vecX, size)
	return m
}

// moveVec copies a vector from one place of the registers to another.
func (g *Gen) moveVec(to, from XReg, size int64) {
	if to == from {
		return
	}
	for i := range XReg(g.vecUnitsOf(size)) {
		g.Buf.VecXX(MOVAPS, to+i, from+i)
	}
}

// readyVec reports whether readyVecTo can work the vector out.
func (g *Gen) readyVec(e lower.Expr) bool {
	switch e := e.(type) {
	case *lower.Zero:
		return true
	case *lower.Load:
		return g.readyPlace(e.X)
	case *lower.VecCast:
		return g.readyVec(e.X)
	case *lower.VecSplat:
		_, ok := e.X.(*lower.Const)
		return ok
	case *lower.VecLit:
		return allConst(e.Elems)
	}
	return false
}

// readyPlace reports whether semi finds the address of the place: it is a
// variable or a large parameter, or a pointer in a direct place leads to it.
func (g *Gen) readyPlace(p lower.Place) bool {
	if _, ok := p.(*lower.LocalRef); ok {
		return true
	}
	if d, ok := p.(*lower.Deref); ok {
		if load, ok := d.Ptr.(*lower.Load); ok {
			p = load.X
		}
	}
	_, ok := g.direct(p)
	return ok
}

// readyVecTo puts a vector that is ready into the registers from r on. It
// changes xmm13, xmm14 and rax besides.
func (g *Gen) readyVecTo(r XReg, e lower.Expr) {
	size := lower.Sizeof(e.Type())
	switch e := e.(type) {
	case *lower.Zero:
		for i := range XReg(g.vecUnitsOf(size)) {
			g.Buf.VecXX(PXOR, r+i, r+i)
		}
	case *lower.Load:
		m, _ := g.semi(e.X, RAX)
		g.loadVec(r, m, size)
	case *lower.VecCast:
		g.readyVecTo(r, e.X)
	case *lower.VecSplat:
		bits := elemBits(e.X.(*lower.Const))
		for n := lower.Sizeof(e.Typ.Elem) * 8; n < 64; n *= 2 {
			bits |= bits << n
		}
		g.vecConst(r, [4]uint64{bits, bits, bits, bits}, size)
	case *lower.VecLit:
		var words [4]uint64
		each := lower.Sizeof(e.Typ.Elem)
		for i, x := range e.Elems {
			at := int64(i) * each
			words[at/8] |= elemBits(x.(*lower.Const)) << (at % 8 * 8)
		}
		g.vecConst(r, words, size)
	}
}

func allConst(list []lower.Expr) bool {
	for _, e := range list {
		if _, ok := e.(*lower.Const); !ok {
			return false
		}
	}
	return true
}

// elemBits returns the bits of a constant element, with zeros above them.
func elemBits(c *lower.Const) uint64 {
	if classOf(c.Typ) == classFloat {
		return uint64(floatBits(c))
	}
	return c.Bits << (64 - 8*width(c.Typ).bytes()) >> (64 - 8*width(c.Typ).bytes())
}

// vecConst puts a constant vector, 8 bytes in each word, into the registers
// from r on. It changes xmm13, xmm14 and rax besides.
func (g *Gen) vecConst(r XReg, words [4]uint64, size int64) {
	same := words[0] == words[1] && words[0] == words[2] && words[0] == words[3]
	units := g.vecUnitsOf(size)
	if size == 32 && units == 1 && !same {
		g.vecUnitsOf(16)
		g.vecWords(r, words[0], words[1])
		g.vecWords(X13, words[2], words[3])
		g.vecUnitsOf(32)
		g.Buf.VexXXXI(VINSERTI128, L256, r, r, X13, 1)
		return
	}
	for i := range units {
		if i == 1 && words[0] == words[2] && words[1] == words[3] {
			g.Buf.VecXX(MOVAPS, r+1, r)
			return
		}
		g.vecWords(r+XReg(i), words[2*i], words[2*i+1])
	}
}

// vecWords puts two words into the register r, and for a ymm register, whose
// four words must be the same, into both halves of it.
func (g *Gen) vecWords(r XReg, lo, hi uint64) {
	b := &g.Buf
	if lo == hi {
		if _, ok := g.Rules.Apply(rewrite.ZeroByXor, address, lo, 0); ok {
			b.VecXX(PXOR, r, r)
			return
		}
		if _, ok := g.Rules.Apply(rewrite.OnesByCompare, address, lo, 0); ok {
			b.VecXX(PCMPEQD, r, r)
			return
		}
	}
	b.MovRI(RAX, int64(lo))
	b.MovdXR(W64, r, RAX)
	if hi == lo {
		g.vecRepeat(3, r)
		return
	}
	if hi != 0 {
		b.MovRI(RAX, int64(hi))
		b.MovdXR(W64, X14, RAX)
		b.VecXX(PUNPCKLQDQ, r, X14)
	}
}

// vecRepeat makes every element of r the first one, which has the size i (see
// vecIndex).
func (g *Gen) vecRepeat(i int, r XReg) {
	b := &g.Buf
	if g.avx2 {
		b.VexXX([4]VecOp{VPBROADCASTB, VPBROADCASTW, VPBROADCASTD, VPBROADCASTQ}[i], b.vecLen, r, r)
		return
	}
	switch i {
	case 0:
		b.VecXX(PUNPCKLBW, r, r)
		b.VecXXI(PSHUFLW, r, r, 0)
		b.VecXX(PUNPCKLQDQ, r, r)
	case 1:
		b.VecXXI(PSHUFLW, r, r, 0)
		b.VecXX(PUNPCKLQDQ, r, r)
	case 2:
		b.VecXXI(PSHUFD, r, r, 0)
	default:
		b.VecXX(PUNPCKLQDQ, r, r)
	}
}

// vecSplatWord makes every 64 bits of r the word.
func (g *Gen) vecSplatWord(r XReg, word uint64) {
	g.vecWords(r, word, word)
}

// vecs works out the operands of an operation, each into its registers.
func (g *Gen) vecs(xs ...lower.Expr) {
	last := -1
	for i, x := range xs {
		if !g.readyVec(x) {
			last = i
		}
	}
	var kept [3]Mem
	for i := range max(last, 0) {
		if !g.readyVec(xs[i]) {
			g.vec(xs[i])
			kept[i] = g.keepVec(lower.Sizeof(xs[i].Type()))
		}
	}
	if last >= 0 {
		g.vec(xs[last])
		g.moveVec(XReg(2*last), vecX, lower.Sizeof(xs[last].Type()))
	}
	for i, x := range xs {
		switch {
		case i == last:
		case g.readyVec(x):
			g.readyVecTo(XReg(2*i), x)
		default:
			g.loadVec(XReg(2*i), kept[i], lower.Sizeof(x.Type()))
		}
	}
}

// vec works out a vector into xmm0, and xmm1 for one of 256 bits.
func (g *Gen) vec(e lower.Expr) {
	if g.readyVec(e) {
		g.readyVecTo(vecX, e)
		return
	}
	switch e := e.(type) {
	case *lower.Load:
		g.loadVec(vecX, g.addr(e.X), lower.Sizeof(e.Type()))
	case *lower.VecCast:
		g.vec(e.X)
	case *lower.VecBinary:
		g.vecs(e.X, e.Y)
		t := vecOf(e.X)
		for i := range XReg(g.vecUnits(t)) {
			g.vecBinary(e.Op, t.Elem, vecX+i, vecY+i)
		}
	case *lower.VecUnary:
		g.vec(e.X)
		t := vecOf(e.X)
		for i := range XReg(g.vecUnits(t)) {
			g.vecUnary(e.Op, t.Elem, vecX+i)
		}
	case *lower.VecShift:
		g.vecShift(e)
	case *lower.VecSplat:
		g.vecSplat(e)
	case *lower.VecLit:
		g.vecLit(e)
	case *lower.VecSelect:
		g.vecs(e.Mask, e.X, e.Y)
		b := &g.Buf
		for i := range XReg(g.vecUnits(vecOf(e.X))) {
			b.VecXX(PAND, vecY+i, vecX+i)
			b.VecXX(PANDN, vecX+i, vecZ+i)
			b.VecXX(POR, vecX+i, vecY+i)
		}
	case *lower.VecPermute:
		g.vecPermute(e)
	case *lower.VecLookup:
		g.vecLookup(e)
	case *lower.VecHalf:
		g.vec(e.X)
		if e.High {
			g.upperHalf()
			g.Buf.VecXX(MOVAPS, vecX, vecX+1)
		}
	case *lower.VecJoin:
		g.vecs(e.X, e.Y)
		g.vecUnitsOf(16)
		g.Buf.VecXX(MOVAPS, vecX+1, vecY)
		g.joinHalves()
	case *lower.VecConvert:
		g.vec(e.X)
		g.vecConvert(e)
	case *lower.VecWiden:
		g.vec(e.X)
		g.vecUnitsOf(16)
		g.vecWiden(e.To.Elem, vecOf(e.X).Elem, vecX, vecX, e.High)
	case *lower.VecLoad:
		g.vecLoad(e)
	case *lower.VecInstr:
		g.vecInstr(e)
	default:
		g.notYet("a vector")
	}
}

// upperHalf puts the upper half of a vector of 256 bits into xmm1, where it is
// without AVX2, for an operation on two halves.
func (g *Gen) upperHalf() {
	if g.avx2 {
		g.vecUnitsOf(32)
		g.Buf.VexExtract128(VEXTRACTI128, vecX+1, vecX, 1)
	}
	g.vecUnitsOf(16)
}

// joinHalves makes one vector of 256 bits of xmm0 and xmm1 after that.
func (g *Gen) joinHalves() {
	if g.vecUnitsOf(32) == 1 {
		g.Buf.VexXXXI(VINSERTI128, L256, vecX, vecX, vecX+1, 1)
	}
}

// assignVec stores a vector that is worked out.
func (g *Gen) assignVec(dst lower.Place, src lower.Expr) {
	size := lower.Sizeof(src.Type())
	g.vec(src)
	if m, ok := g.semi(dst, RCX); ok {
		g.storeVec(m, vecX, size)
		return
	}
	kept := g.keepVec(size)
	m := g.addr(dst)
	g.loadVec(vecX, kept, size)
	g.storeVec(m, vecX, size)
}

// --- operations on each element ---

// The instructions for each size of the elements: 8, 16, 32 and 64 bits.
var (
	vecAdd  = [4]VecOp{PADDB, PADDW, PADDD, PADDQ}
	vecSub  = [4]VecOp{PSUBB, PSUBW, PSUBD, PSUBQ}
	vecEq   = [4]VecOp{PCMPEQB, PCMPEQW, PCMPEQD, PCMPEQQ}
	vecGt   = [4]VecOp{PCMPGTB, PCMPGTW, PCMPGTD, PCMPGTQ}
	vecShl  = [4]VecOp{0, PSLLW, PSLLD, PSLLQ}
	vecShr  = [4]VecOp{0, PSRLW, PSRLD, PSRLQ}
	vecSar  = [4]VecOp{0, PSRAW, PSRAD, 0}
	vecLow  = [4]VecOp{PUNPCKLBW, PUNPCKLWD, PUNPCKLDQ, PUNPCKLQDQ}
	vecHigh = [4]VecOp{PUNPCKHBW, PUNPCKHWD, PUNPCKHDQ, PUNPCKHQDQ}
)

// vecIndex returns the place of an element type in these tables.
func vecIndex(t lower.Type) int {
	switch width(t) {
	case W8:
		return 0
	case W16:
		return 1
	case W32:
		return 2
	}
	return 3
}

// vecNot turns every bit of d. It changes xmm6.
func (g *Gen) vecNot(d XReg) {
	g.Buf.VecXX(PCMPEQD, X6, X6)
	g.Buf.VecXX(PXOR, d, X6)
}

// vecBinary does d = d op y for elements of the type t. It may change y, and
// the registers from xmm6 on.
func (g *Gen) vecBinary(op lower.Op, t lower.Type, d, y XReg) {
	b := &g.Buf
	if op.IsComparison() {
		if classOf(t) == classFloat {
			g.vecCompareFloats(op, t, d, y)
		} else {
			g.vecCompare(op, t, d, y)
		}
		return
	}
	i := vecIndex(t)
	if classOf(t) == classFloat {
		single := i == 2
		pick := func(ps, pd VecOp) {
			if single {
				pd = ps
			}
			b.VecXX(pd, d, y)
		}
		switch op {
		case lower.Add:
			pick(ADDPS, ADDPD)
		case lower.Sub:
			pick(SUBPS, SUBPD)
		case lower.Mul:
			pick(MULPS, MULPD)
		case lower.Div:
			pick(DIVPS, DIVPD)
		default:
			g.notYet("the operation " + op.String() + " on vectors")
		}
		return
	}
	switch op {
	case lower.Add:
		b.VecXX(vecAdd[i], d, y)
	case lower.Sub:
		b.VecXX(vecSub[i], d, y)
	case lower.Mul:
		g.vecMul(i, d, y)
	case lower.And:
		b.VecXX(PAND, d, y)
	case lower.Or:
		b.VecXX(POR, d, y)
	case lower.Xor:
		b.VecXX(PXOR, d, y)
	case lower.AndNot:
		b.VecXX(PANDN, y, d)
		b.VecXX(MOVAPS, d, y)
	case lower.AddSat, lower.SubSat:
		ops := [2][2][2]VecOp{{{PADDUSB, PADDUSW}, {PADDSB, PADDSW}}, {{PSUBUSB, PSUBUSW}, {PSUBSB, PSUBSW}}}
		sub, sign := 0, 0
		if op == lower.SubSat {
			sub = 1
		}
		if signed(t) {
			sign = 1
		}
		if i > 1 {
			g.notYet("the operation " + op.String() + " on vectors of this type")
			return
		}
		b.VecXX(ops[sub][sign][i], d, y)
	default:
		g.notYet("the operation " + op.String() + " on vectors")
	}
}

// vecMul does d = d * y for integers of the size i.
func (g *Gen) vecMul(i int, d, y XReg) {
	b := &g.Buf
	switch i {
	case 0:
		// As numbers of 16 bits, the bytes with an odd number and the ones
		// with an even number: the low 8 bits of a product depend on the low
		// 8 bits of what is multiplied.
		b.VecXX(MOVAPS, X6, d)
		b.VecXX(MOVAPS, X7, y)
		b.VecShiftI(PSRLW, X6, 8)
		b.VecShiftI(PSRLW, X7, 8)
		b.VecXX(PMULLW, X6, X7)
		b.VecShiftI(PSLLW, X6, 8)
		b.VecXX(PMULLW, d, y)
		b.VecShiftI(PSLLW, d, 8)
		b.VecShiftI(PSRLW, d, 8)
		b.VecXX(POR, d, X6)
	case 1:
		b.VecXX(PMULLW, d, y)
	case 2:
		if g.sse41 {
			b.VecXX(PMULLD, d, y)
			return
		}
		// Two products of 64 bits at a time.
		b.VecXX(MOVAPS, X6, d)
		b.VecXX(MOVAPS, X7, y)
		b.VecShiftI(PSRLQ, X6, 32)
		b.VecShiftI(PSRLQ, X7, 32)
		b.VecXX(PMULUDQ, X6, X7)
		b.VecXX(PMULUDQ, d, y)
		b.VecXXI(PSHUFD, d, d, 0x08)
		b.VecXXI(PSHUFD, X6, X6, 0x08)
		b.VecXX(PUNPCKLDQ, d, X6)
	default:
		// The low halves, and above them the two products of a low and a high
		// one.
		b.VecXX(MOVAPS, X6, d)
		b.VecShiftI(PSRLQ, X6, 32)
		b.VecXX(PMULUDQ, X6, y)
		b.VecXX(MOVAPS, X7, y)
		b.VecShiftI(PSRLQ, X7, 32)
		b.VecXX(PMULUDQ, X7, d)
		b.VecXX(PADDQ, X6, X7)
		b.VecShiftI(PSLLQ, X6, 32)
		b.VecXX(PMULUDQ, d, y)
		b.VecXX(PADDQ, d, X6)
	}
}

// vecCompare makes d the mask of a comparison of integers.
func (g *Gen) vecCompare(op lower.Op, t lower.Type, d, y XReg) {
	b := &g.Buf
	i := vecIndex(t)
	if op == lower.Eq || op == lower.Ne {
		if i == 3 && !g.sse41 {
			b.VecXX(PCMPEQD, d, y)
			b.VecXXI(PSHUFD, X6, d, 0xb1) // both halves of an element
			b.VecXX(PAND, d, X6)
		} else {
			b.VecXX(vecEq[i], d, y)
		}
		if op == lower.Ne {
			g.vecNot(d)
		}
		return
	}
	// The processor has "greater" for numbers with a sign. Others are moved so
	// that the smallest becomes the smallest one with a sign.
	var bias uint64
	long := i == 3 && !g.sse42 // without the instruction
	switch {
	case !signed(t) && i == 3 && !long:
		bias = 1 << 63
	case !signed(t):
		bias = [4]uint64{0x8080808080808080, 0x8000800080008000, 0x8000000080000000, 0x8000000080000000}[i]
	case long:
		bias = 0x80000000 // the lower half of an element has no sign
	}
	if bias != 0 {
		g.vecSplatWord(X7, bias)
		b.VecXX(PXOR, d, X7)
		b.VecXX(PXOR, y, X7)
	}
	x := d
	if op == lower.Lt || op == lower.Ge {
		x, y = y, d
	}
	if long {
		// The upper halves decide, and the lower ones when those are equal.
		b.VecXX(MOVAPS, X6, x)
		b.VecXX(PCMPGTD, X6, y)
		b.VecXX(PCMPEQD, x, y)
		b.VecXXI(PSHUFD, x, x, 0xf5)
		b.VecXXI(PSHUFD, X7, X6, 0xa0)
		b.VecXX(PAND, x, X7)
		b.VecXXI(PSHUFD, X6, X6, 0xf5)
		b.VecXX(POR, x, X6)
	} else {
		b.VecXX(vecGt[i], x, y)
	}
	if x != d {
		b.VecXX(MOVAPS, d, x)
	}
	if op == lower.Le || op == lower.Ge {
		g.vecNot(d)
	}
}

// vecCompareFloats makes d the mask of a comparison of floats. Only "not
// equal" holds for a NaN (SPEC §7.1).
func (g *Gen) vecCompareFloats(op lower.Op, t lower.Type, d, y XReg) {
	b := &g.Buf
	cmp := CMPPD
	if width(t) == W32 {
		cmp = CMPPS
	}
	switch op {
	case lower.Eq:
		b.VecXXI(cmp, d, y, CmpEQ)
	case lower.Ne:
		b.VecXXI(cmp, d, y, CmpNEQ)
	case lower.Lt:
		b.VecXXI(cmp, d, y, CmpLT)
	case lower.Le:
		b.VecXXI(cmp, d, y, CmpLE)
	case lower.Gt:
		b.VecXXI(cmp, y, d, CmpLT)
		b.VecXX(MOVAPS, d, y)
	default:
		b.VecXXI(cmp, y, d, CmpLE)
		b.VecXX(MOVAPS, d, y)
	}
}

// vecUnary does d = op d.
func (g *Gen) vecUnary(op lower.Op, t lower.Type, d XReg) {
	b := &g.Buf
	i := vecIndex(t)
	float := classOf(t) == classFloat
	switch {
	case op == lower.Compl:
		g.vecNot(d)
	case op == lower.Neg && float:
		b.VecXX(PCMPEQD, X6, X6)
		b.VecShiftI(vecShl[i], X6, uint8(8*width(t).bytes()-1))
		b.VecXX(PXOR, d, X6)
	case op == lower.Neg:
		b.VecXX(PXOR, X6, X6)
		b.VecXX(vecSub[i], X6, d)
		b.VecXX(MOVAPS, d, X6)
	case op == lower.Sqrt && i == 2:
		b.VecXX(SQRTPS, d, d)
	case op == lower.Sqrt:
		b.VecXX(SQRTPD, d, d)
	default:
		g.notYet("the operation " + op.String() + " on vectors")
	}
}

// A vecCount is the number of bits of a shift: in the instruction, or in xmm8.
type vecCount struct {
	constant bool
	n        uint8
}

// vecShiftBy shifts the elements of r, with one of the instructions for it.
func (g *Gen) vecShiftBy(op VecOp, r XReg, by vecCount) {
	if by.constant {
		g.Buf.VecShiftI(op, r, by.n)
	} else {
		g.Buf.VecXX(op, r, X8)
	}
}

// vecShift works out a shift of every element. The instructions do what SPEC
// §7.1 asks for with a count of the width or more: zeros, or copies of the
// sign. There are none for bytes, and none for 64 bits with a sign.
func (g *Gen) vecShift(e *lower.VecShift) {
	b := &g.Buf
	t := vecOf(e.X)
	i := vecIndex(t.Elem)
	sign := signed(t.Elem) && e.Op == lower.Shr
	var by vecCount
	if c, ok := e.Count.(*lower.Const); ok {
		by.n, by.constant = g.vecShiftConst(e.Op, t.Elem, c.Bits)
	}
	if by.constant {
		g.vec(e.X)
	} else {
		if g.simple(e.Count) {
			g.vec(e.X)
			g.simpleTo(RAX, e.Count)
		} else {
			g.value(e.Count)
			kept := g.keep(RAX)
			g.vec(e.X)
			b.MovRM(W64, RAX, kept)
		}
		if sign && i == 3 && e.Wide {
			b.MovRI(RCX, 63)
			b.AluRR(CMP, W64, RAX, RCX)
			b.Cmov(CondA, W64, RAX, RCX)
		}
		b.MovdXR(W64, X8, RAX)
	}
	for u := range XReg(g.vecUnits(t)) {
		d := vecX + u
		switch {
		case i == 0:
			g.vecShiftBytes(e.Op, sign, d, by)
		case i == 3 && sign:
			// As a number without a sign; then the place of the sign, which
			// was shifted too, tells what stands above it.
			b.VecXX(PCMPEQD, X6, X6)
			b.VecShiftI(PSLLQ, X6, 63)
			g.vecShiftBy(PSRLQ, X6, by)
			g.vecShiftBy(PSRLQ, d, by)
			b.VecXX(PXOR, d, X6)
			b.VecXX(PSUBQ, d, X6)
		case e.Op == lower.Shl:
			g.vecShiftBy(vecShl[i], d, by)
		case sign:
			g.vecShiftBy(vecSar[i], d, by)
		default:
			g.vecShiftBy(vecShr[i], d, by)
		}
	}
}

// vecShiftConst returns the count for the instructions of a shift of every
// element by the constant n, when there is a rule for it. Those with a count of
// 255 leave zeros.
func (g *Gen) vecShiftConst(op lower.Op, elem lower.Type, n uint64) (uint8, bool) {
	plain, all := rewrite.ShiftRightPlain, rewrite.ShiftRightAll
	if op == lower.Shl {
		plain, all = rewrite.ShiftLeftPlain, rewrite.ShiftLeftAll
	}
	if _, ok := g.ruled(plain, elem, n); ok {
		return uint8(n), true
	}
	if _, ok := g.ruled(all, elem, n); ok {
		return 255, true
	}
	d, ok := g.ruled(rewrite.ShiftRightSigns, elem, n)
	return uint8(d), ok && op == lower.Shr
}

// vecShiftBytes shifts the bytes of d: those with an odd number and those with
// an even number for themselves, in elements of 16 bits.
func (g *Gen) vecShiftBytes(op lower.Op, sign bool, d XReg, by vecCount) {
	b := &g.Buf
	b.VecXX(PCMPEQD, X7, X7)
	b.VecShiftI(PSLLW, X7, 8) // the odd bytes
	b.VecXX(MOVAPS, X6, d)
	switch {
	case op == lower.Shl:
		g.vecShiftBy(PSLLW, X6, by)
		b.VecXX(PAND, d, X7)
		g.vecShiftBy(PSLLW, d, by)
		b.VecXX(PANDN, X7, X6)
		b.VecXX(POR, d, X7)
	case sign:
		g.vecShiftBy(PSRAW, X6, by)
		b.VecXX(PAND, X6, X7)
		b.VecShiftI(PSLLW, d, 8)
		g.vecShiftBy(PSRAW, d, by)
		b.VecShiftI(PSRLW, d, 8)
		b.VecXX(POR, d, X6)
	default:
		g.vecShiftBy(PSRLW, X6, by)
		b.VecXX(PAND, X6, X7)
		b.VecXX(PANDN, X7, d)
		g.vecShiftBy(PSRLW, X7, by)
		b.VecXX(MOVAPS, d, X7)
		b.VecXX(POR, d, X6)
	}
}

// --- making vectors ---

// vecSplat makes every element the number X.
func (g *Gen) vecSplat(e *lower.VecSplat) {
	b := &g.Buf
	if classOf(e.Typ.Elem) == classFloat {
		g.float(e.X)
	} else {
		g.value(e.X)
		b.MovdXR(W64, vecX, RAX)
	}
	units := g.vecUnits(e.Typ)
	g.vecRepeat(vecIndex(e.Typ.Elem), vecX)
	if units == 2 {
		b.VecXX(MOVAPS, vecX+1, vecX)
	}
}

// vecLit works out a vector from its elements, which meet in the frame.
func (g *Gen) vecLit(e *lower.VecLit) {
	b := &g.Buf
	size := lower.Sizeof(e.Typ)
	each := lower.Sizeof(e.Typ.Elem)
	m := MemB(RBP, g.alloc(size, 16))
	for i, x := range e.Elems {
		at := m.at(int64(i) * each)
		w := width(x.Type())
		switch c, ok := x.(*lower.Const); {
		case ok && (w != W64 || fits32(int64(elemBits(c)))):
			b.MovMI(w, at, int32(elemBits(c)))
		case ok:
			b.MovRI(RAX, int64(elemBits(c)))
			b.MovMR(w, at, RAX)
		case classOf(x.Type()) == classFloat:
			g.float(x)
			b.MovMX(w, at, 0)
		default:
			g.value(x)
			b.MovMR(w, at, RAX)
		}
	}
	g.loadVec(vecX, m, size)
}

// --- memory ---

// vecLoad loads a vector from any address. With a number of elements it reads
// those alone, by way of the frame.
func (g *Gen) vecLoad(e *lower.VecLoad) {
	size := lower.Sizeof(e.Typ)
	if e.Len == nil {
		g.value(e.Ptr)
		g.loadVec(vecX, MemB(RAX, 0), size)
		return
	}
	m := MemB(RBP, g.alloc(size, 16))
	g.xy(e.Ptr, e.Len)
	for i := range g.vecUnitsOf(size) {
		if i == 0 {
			g.Buf.VecXX(PXOR, vecX, vecX)
		}
		g.Buf.VecMX(MOVUPS, m.at(int64(i)*16), vecX)
	}
	g.vecPart(e.Typ, m, true)
	g.loadVec(vecX, m, size)
}

// vecStore stores a vector at any address, or as many of its elements as the
// statement says.
func (g *Gen) vecStore(s *lower.VecStore) {
	b := &g.Buf
	t := vecOf(s.X)
	size := lower.Sizeof(t)
	if s.Len == nil {
		if g.simple(s.Ptr) {
			g.vec(s.X)
			g.simpleTo(RAX, s.Ptr)
		} else {
			g.value(s.Ptr)
			kept := g.keep(RAX)
			g.vec(s.X)
			b.MovRM(W64, RAX, kept)
		}
		g.storeVec(MemB(RAX, 0), vecX, size)
		return
	}
	g.vec(s.X)
	m := g.keepVec(size)
	g.xy(s.Ptr, s.Len)
	g.vecPart(t, m, false)
}

// vecPart copies the first rcx elements of a vector of the type t between the
// memory at rax and the frame at m: 32, 16, 8 bytes and so on, each when the
// number of bytes has that bit. It changes rdx, r11 and xmm0.
func (g *Gen) vecPart(t *lower.Vec, m Mem, load bool) {
	b := &g.Buf
	each := lower.Sizeof(t.Elem)
	g.times(RCX, lower.IntType, each)
	b.Lea(RDX, m)
	outside, inside := MemB(RAX, 0), MemB(RDX, 0)
	src, dst := inside, outside
	if load {
		src, dst = outside, inside
	}
	g.vecUnitsOf(16)
	for n := lower.Sizeof(t); n >= each; n /= 2 {
		next := b.NewLabel()
		b.TestRI(W32, RCX, int32(n))
		b.Jcc(CondE, next)
		if n >= 16 {
			for at := int64(0); at < n; at += 16 {
				b.VecXM(MOVUPS, vecX, src.at(at))
				b.VecMX(MOVUPS, dst.at(at), vecX)
			}
		} else {
			w := Width(n)
			if w < W32 {
				b.MovZXM(w, R11, src)
			} else {
				b.MovRM(w, R11, src)
			}
			b.MovMR(w, dst, R11)
		}
		if n > each {
			b.AluRI(ADD, W64, RAX, int32(n))
			b.AluRI(ADD, W64, RDX, int32(n))
		}
		b.Bind(next)
	}
}

// --- masks ---

// vecBits makes rax the number with one bit for each element of a mask.
func (g *Gen) vecBits(e *lower.VecBits) {
	b := &g.Buf
	t := vecOf(e.X)
	g.vec(e.X)
	i := vecIndex(t.Elem)
	if i == 1 && lower.Sizeof(t) == 32 {
		g.upperHalf()
		b.VecXX(PACKSSWB, vecX, vecX+1)
		b.Movmsk(W8, RAX, vecX)
		return
	}
	units := g.vecUnits(t)
	if i == 1 { // as bytes, which keep the sign
		b.VecXX(PACKSSWB, vecX, vecX)
		b.Movmsk(W8, RAX, vecX)
		b.MovZX(W8, RAX, RAX)
		return
	}
	w := [4]Width{W8, 0, W32, W64}[i]
	if units == 2 {
		b.Movmsk(w, RCX, vecX+1)
		b.ShiftI(SHL, W32, RCX, uint8(t.N/2))
	}
	b.Movmsk(w, RAX, vecX)
	if units == 2 {
		b.AluRR(OR, W32, RAX, RCX)
	}
}

// --- rearranging ---

// vecPermute puts the elements of a vector in another order.
func (g *Gen) vecPermute(e *lower.VecPermute) {
	b := &g.Buf
	t := vecOf(e.X)
	size, each := lower.Sizeof(t), lower.Sizeof(t.Elem)
	g.vec(e.X)
	units := g.vecUnits(t)
	switch {
	case size == 16 && each >= 4:
		b.VecXXI(PSHUFD, vecX, vecX, shuffle(e.Index, each, 0))
		return
	case units == 1 && each == 8:
		b.VexXXI(VPERMQ, L256, vecX, vecX, shuffle(e.Index, 4, 0))
		return
	case units == 1 && size == 32 && rotation(e.Index) < 0:
		g.vecPermuteWide(e.Index, each)
		return
	}
	if by := rotation(e.Index); by >= 0 {
		g.vecRotate(size, uint8(int64(by)*each))
		return
	}
	if units == 2 && each == 8 {
		// Each half from any two elements.
		b.VecXX(MOVAPS, vecY, vecX)
		b.VecXX(MOVAPS, vecY+1, vecX+1)
		for h := range 2 {
			i, j := e.Index[2*h], e.Index[2*h+1]
			d := XReg(X6) + XReg(h)
			b.VecXX(MOVAPS, d, vecY+XReg(i/2))
			b.VecXXI(SHUFPD, d, vecY+XReg(j/2), uint8(i&1|j&1<<1))
		}
		g.moveVec(vecX, X6, size)
		return
	}
	// Each half out of one half, when the instructions have the order.
	n := t.N / units
	ok := true
	for h := range units {
		ok = ok && g.vecShuffled(e.Index[h*n:(h+1)*n], each) != nil
	}
	if ok {
		for h := range units {
			part := e.Index[h*n : (h+1)*n]
			src, d := vecX+XReg(part[0]/n), X6+XReg(h)
			for k, s := range g.vecShuffled(part, each) {
				if k > 0 {
					src = d
				}
				b.VecXXI(s.op, d, src, s.n)
			}
		}
		g.moveVec(vecX, X6, size)
		return
	}
	if g.ssse3 {
		g.vecPermuteBytes(e.Index, each, units)
		return
	}
	// One after the other, in the frame.
	from := g.keepVec(size)
	to := MemB(RBP, g.alloc(size, 16))
	w := Width(each)
	for i, at := range e.Index {
		if w < W32 {
			b.MovZXM(w, RAX, from.at(int64(at)*each))
		} else {
			b.MovRM(w, RAX, from.at(int64(at)*each))
		}
		b.MovMR(w, to.at(int64(i)*each), RAX)
	}
	g.loadVec(vecX, to, size)
}

// vecPermuteWide is vecPermute for elements of up to 32 bits in a ymm
// register.
func (g *Gen) vecPermuteWide(index []int, each int64) {
	b := &g.Buf
	if each == 4 {
		var words [4]uint64
		for i, at := range index {
			words[i/2] |= uint64(at) << (32 * (i % 2))
		}
		g.vecConst(vecY, words, 32)
		g.vecUnitsOf(32)
		b.VexXXX(VPERMD, L256, vecX, vecY, vecX)
		return
	}
	// PSHUFB takes the bytes of each half out of the same half, or makes them
	// zero: once for the elements that stay in their half, and once for the
	// others with the halves exchanged.
	var own, other [4]uint64
	crosses := false
	for i := range 32 {
		from := index[i/int(each)]*int(each) + i%int(each)
		at := uint64(from%16) << (8 * (i % 8))
		none := uint64(0x80) << (8 * (i % 8))
		if from/16 == i/16 {
			own[i/8] |= at
			other[i/8] |= none
		} else {
			own[i/8] |= none
			other[i/8] |= at
			crosses = true
		}
	}
	if crosses {
		b.VexXXI(VPERMQ, L256, vecZ, vecX, 0x4e)
		g.vecConst(vecY, other, 32)
		g.vecUnitsOf(32)
		b.VecXX(PSHUFB, vecZ, vecY)
	}
	g.vecConst(vecY, own, 32)
	g.vecUnitsOf(32)
	b.VecXX(PSHUFB, vecX, vecY)
	if crosses {
		b.VecXX(POR, vecX, vecZ)
	}
}

// vecPermuteBytes is vecPermute with the PSHUFB of SSSE3, for elements of any
// size in one register or two.
func (g *Gen) vecPermuteBytes(index []int, each int64, units int) {
	b := &g.Buf
	for h := range units {
		d := X6 + XReg(h)
		for from := range units {
			// The bytes that come from this register, and zeros for the others.
			var words [2]uint64
			for i := range 16 {
				at := index[(16*h+i)/int(each)]*int(each) + i%int(each)
				n := uint64(0x80)
				if at/16 == from {
					n = uint64(at % 16)
				}
				words[i/8] |= n << (8 * (i % 8))
			}
			g.vecWords(vecY, words[0], words[1])
			if from == 0 {
				b.VecXX(MOVAPS, d, vecX)
				b.VecXX(PSHUFB, d, vecY)
			} else {
				b.VecXX(MOVAPS, X8, vecX+1)
				b.VecXX(PSHUFB, X8, vecY)
				b.VecXX(POR, d, X8)
			}
		}
	}
	for h := range XReg(units) {
		b.VecXX(MOVAPS, vecX+h, X6+h)
	}
}

// shuffle returns the number of a PSHUFD for elements of 4 or 8 bytes, whose
// indexes start at first.
func shuffle(index []int, each int64, first int) uint8 {
	var n uint8
	for i, at := range index {
		at -= first
		if each == 8 {
			n |= uint8(2*at|(2*at+1)<<2) << (4 * i)
		} else {
			n |= uint8(at) << (2 * i)
		}
	}
	return n
}

// rotation returns by how many places the elements move to the front, when
// the indexes say just that, or -1.
func rotation(index []int) int {
	by := index[0]
	for i, at := range index {
		if at != (i+by)%len(index) {
			return -1
		}
	}
	return by
}

// vecRotate moves the bytes of a vector of so many by some to the front, and
// the first ones behind the others.
func (g *Gen) vecRotate(size int64, by uint8) {
	b := &g.Buf
	if g.vecUnitsOf(size) == 1 && size == 32 {
		// With the halves exchanged in xmm2, what stands behind each half.
		b.VexXXI(VPERMQ, L256, vecY, vecX, 0x4e)
		if by >= 16 {
			b.VexXXXI(PALIGNR, L256, vecX, vecX, vecY, by-16)
		} else {
			b.VexXXXI(PALIGNR, L256, vecX, vecY, vecX, by)
		}
		return
	}
	if size == 16 {
		if by != 0 {
			b.VecXX(MOVAPS, vecY, vecX)
			b.VecShiftI(PSRLDQ, vecX, by)
			b.VecShiftI(PSLLDQ, vecY, 16-by)
			b.VecXX(POR, vecX, vecY)
		}
		return
	}
	if by >= 16 {
		b.VecXX(MOVAPS, X6, vecX)
		b.VecXX(MOVAPS, vecX, vecX+1)
		b.VecXX(MOVAPS, vecX+1, X6)
		by -= 16
	}
	if by == 0 {
		return
	}
	b.VecXX(MOVAPS, vecY, vecX)
	b.VecXX(MOVAPS, vecY+1, vecX+1)
	for h := range XReg(2) {
		b.VecShiftI(PSRLDQ, vecX+h, by)
		b.VecShiftI(PSLLDQ, vecY+1-h, 16-by)
		b.VecXX(POR, vecX+h, vecY+1-h)
	}
}

// A vecStep is an instruction with a number that rearranges a register.
type vecStep struct {
	op VecOp
	n  uint8
}

// vecShuffled returns the instructions that make one half of a vector of the
// elements with the indexes given, or nil when they come from both halves or
// there are no few instructions for the order.
func (g *Gen) vecShuffled(index []int, each int64) []vecStep {
	n := len(index)
	first := index[0] / n * n
	for _, at := range index {
		if at < first || at >= first+n {
			return nil
		}
	}
	if each >= 4 {
		return []vecStep{{PSHUFD, shuffle(index, each, first)}}
	}
	if each == 1 {
		return nil
	}
	// 16 bits: the four elements of each 64 bits out of 64 bits.
	var steps []vecStep
	low, high := index[0]-first, index[4]-first
	if low >= 4 || high < 4 {
		pick := func(from int) uint8 { // PSHUFD brings the 64 bits to their place
			if from >= 4 {
				return 0b1110
			}
			return 0b0100
		}
		steps = append(steps, vecStep{PSHUFD, pick(low) | pick(high)<<4})
	}
	var numbers [2]uint8
	for i, at := range index {
		half := i / 4
		from := [2]int{low, high}[half]
		if (at-first)/4 != from/4 {
			return nil
		}
		numbers[half] |= uint8((at-first)%4) << (2 * (i % 4))
	}
	return append(steps, vecStep{PSHUFLW, numbers[0]}, vecStep{PSHUFHW, numbers[1]})
}

// vecLookup takes the bytes of a table that the indexes name. Without SSSE3
// there is no instruction for it: they are taken one after the other, in the frame.
func (g *Gen) vecLookup(e *lower.VecLookup) {
	b := &g.Buf
	size := lower.Sizeof(e.Type())
	g.vecs(e.X, e.Index)
	if g.ssse3 {
		for i := range XReg(g.vecUnitsOf(size)) {
			b.VecXX(PSHUFB, vecX+i, vecY+i)
		}
		return
	}
	table := g.keepVec(size)
	index := MemB(RBP, g.alloc(size, 16))
	g.storeVec(index, vecY, size)
	again := b.NewLabel()
	b.MovRI(RCX, size-1)
	b.Bind(again)
	b.MovSXM(W8, RDX, MemBI(index.Base, RCX, 1, index.Disp))
	b.MovRR(W32, RAX, RDX)
	b.AluRI(AND, W32, RAX, 15)
	if size == 32 { // in the same half as the index
		b.MovRR(W32, R11, RCX)
		b.AluRI(AND, W32, R11, 16)
		b.AluRR(OR, W32, RAX, R11)
	}
	b.MovZXM(W8, RAX, MemBI(table.Base, RAX, 1, table.Disp))
	b.ShiftI(SAR, W32, RDX, 31) // all ones when the highest bit is set
	b.Not(W32, RDX)
	b.AluRR(AND, W32, RAX, RDX)
	b.MovMR(W8, MemBI(index.Base, RCX, 1, index.Disp), RAX)
	b.AluRI(SUB, W32, RCX, 1)
	b.Jcc(CondNS, again)
	g.loadVec(vecX, index, size)
}

// --- converting ---

// vecWiden makes d the first or the second half of the elements of s, each
// converted to the type to, which is twice as large. It changes xmm6.
func (g *Gen) vecWiden(to, from lower.Type, d, s XReg, high bool) {
	b := &g.Buf
	i := vecIndex(from)
	if classOf(from) == classFloat {
		if high {
			b.VecXXI(PSHUFD, d, s, 0xee)
			s = d
		}
		b.VecXX(CVTPS2PD, d, s)
		return
	}
	if classOf(to) == classFloat { // a float64 out of 32 bits
		if high {
			b.VecXXI(PSHUFD, d, s, 0xee)
			s = d
		}
		if signed(from) {
			b.VecXX(CVTDQ2PD, d, s)
			return
		}
		// The number as the last bits of 2^52 + x, less 2^52.
		if d != s {
			b.VecXX(MOVAPS, d, s)
		}
		g.vecSplatWord(X6, 0x4330000043300000)
		b.VecXX(PUNPCKLDQ, d, X6)
		g.vecSplatWord(X6, 0x4330000000000000)
		b.VecXX(SUBPD, d, X6)
		return
	}
	punpck := vecLow[i]
	if high {
		punpck = vecHigh[i]
	}
	if d != s {
		b.VecXX(MOVAPS, d, s)
	}
	switch {
	case !signed(from):
		b.VecXX(PXOR, X6, X6)
		b.VecXX(punpck, d, X6)
	case i == 2: // the sign of each element goes above it
		b.VecXX(MOVAPS, X6, d)
		b.VecShiftI(PSRAD, X6, 31)
		b.VecXX(punpck, d, X6)
	default: // each element twice, and shifted to its place with its sign
		b.VecXX(punpck, d, d)
		b.VecShiftI(vecSar[i+1], d, uint8(8<<i))
	}
}

// vecConvert converts the elements in xmm0 and xmm1 (lower.VecConvert).
func (g *Gen) vecConvert(e *lower.VecConvert) {
	from, to := vecOf(e.X), e.To
	switch f, t := lower.Sizeof(from), lower.Sizeof(to); {
	case f == t:
		for i := range XReg(g.vecUnits(to)) {
			g.vecConvertSame(to.Elem, from.Elem, vecX+i)
		}
	case f < t:
		if op := widenWide(to.Elem, from.Elem); g.avx2 && op != 0 {
			g.vecUnitsOf(32)
			g.Buf.VexXX(op, L256, vecX, vecX)
			return
		}
		g.vecUnitsOf(16)
		g.vecWiden(to.Elem, from.Elem, vecX+1, vecX, true)
		g.vecWiden(to.Elem, from.Elem, vecX, vecX, false)
		g.joinHalves()
	default:
		g.upperHalf()
		g.vecNarrow(to, from, e.Saturate)
	}
}

// widenWide returns the instruction that converts the elements of an xmm
// register to ones twice as large in a ymm register, or 0.
func widenWide(to, from lower.Type) VecOp {
	i := vecIndex(from)
	switch {
	case classOf(from) == classFloat:
		return CVTPS2PD
	case classOf(to) == classFloat && signed(from):
		return CVTDQ2PD
	case classOf(to) == classFloat:
		return 0
	case signed(from):
		return [3]VecOp{PMOVSXBW, PMOVSXWD, PMOVSXDQ}[i]
	}
	return [3]VecOp{PMOVZXBW, PMOVZXWD, PMOVZXDQ}[i]
}

// vecConvertSame converts elements to a type of the same size.
func (g *Gen) vecConvertSame(to, from lower.Type, d XReg) {
	b := &g.Buf
	toFloat, fromFloat := classOf(to) == classFloat, classOf(from) == classFloat
	switch {
	case toFloat == fromFloat: // from one integer to another: the bits stay
	case fromFloat && width(from) == W32:
		b.VecXX(CVTTPS2DQ, d, d)
	case fromFloat:
		g.notYet("the conversion of a vector of float64")
	case width(from) == W32 && signed(from):
		b.VecXX(CVTDQ2PS, d, d)
	case width(from) == W32:
		// The upper 16 bits and the lower ones are exact as floats, and so is
		// the first times 2^16: only the sum is rounded.
		b.VecXX(MOVAPS, X6, d)
		b.VecShiftI(PSLLD, X6, 16)
		b.VecShiftI(PSRLD, X6, 16)
		b.VecShiftI(PSRLD, d, 16)
		b.VecXX(CVTDQ2PS, X6, X6)
		b.VecXX(CVTDQ2PS, d, d)
		g.vecSplatWord(X7, 0x4780000047800000) // 2^16
		b.VecXX(MULPS, d, X7)
		b.VecXX(ADDPS, d, X6)
	default:
		// The upper 32 bits as the last bits of 2^84 + hi*2^32 and the lower
		// ones as those of 2^52 + lo. Both powers are taken from the first,
		// which is exact, and the sum is rounded once. A number with a sign is
		// made one without by adding 2^63, which is taken away too.
		high, less := uint64(0x4530000000000000), uint64(0x4530000000100000)
		if signed(from) {
			high, less = 0x4530000080000000, 0x4530000080100000
		}
		b.VecXX(MOVAPS, X6, d)
		b.VecShiftI(PSRLQ, X6, 32)
		g.vecSplatWord(X7, high)
		b.VecXX(PXOR, X6, X7)
		g.vecSplatWord(X7, less)
		b.VecXX(SUBPD, X6, X7)
		b.VecShiftI(PSLLQ, d, 32)
		b.VecShiftI(PSRLQ, d, 32)
		g.vecSplatWord(X7, 0x4330000000000000)
		b.VecXX(POR, d, X7)
		b.VecXX(ADDPD, d, X6)
	}
}

// vecNarrow converts the elements in xmm0 and xmm1 to a type of half the
// size, into xmm0.
func (g *Gen) vecNarrow(to, from *lower.Vec, saturate bool) {
	b := &g.Buf
	const lo, hi = vecX, vecX + 1
	toFloat, fromFloat := classOf(to.Elem) == classFloat, classOf(from.Elem) == classFloat
	both := func(op VecOp) { // and the halves together
		b.VecXX(op, lo, lo)
		b.VecXX(op, hi, hi)
		b.VecXX(PUNPCKLQDQ, lo, hi)
	}
	switch i := vecIndex(from.Elem); {
	case fromFloat && toFloat:
		both(CVTPD2PS)
	case fromFloat:
		both(CVTTPD2DQ)
	case toFloat:
		g.vecIntsToFloats(from.Elem)
	case saturate && i == 1:
		b.VecXX(PACKSSWB, lo, hi)
	case saturate:
		b.VecXX(PACKSSDW, lo, hi)
	case i == 1:
		for r := range XReg(2) {
			b.VecShiftI(PSLLW, lo+r, 8)
			b.VecShiftI(PSRLW, lo+r, 8)
		}
		b.VecXX(PACKUSWB, lo, hi)
	case i == 2: // as numbers with a sign, which the packing keeps
		for r := range XReg(2) {
			b.VecShiftI(PSLLD, lo+r, 16)
			b.VecShiftI(PSRAD, lo+r, 16)
		}
		b.VecXX(PACKSSDW, lo, hi)
	default:
		b.VecXXI(SHUFPS, lo, hi, 0x88)
	}
}

// vecIntsToFloats converts four integers of 64 bits to float32, which no
// instruction does: each by itself, since the way through a float64 would
// round twice.
func (g *Gen) vecIntsToFloats(from lower.Type) {
	b := &g.Buf
	ints := MemB(RBP, g.alloc(32, 16))
	b.VecMX(MOVUPS, ints, vecX)
	b.VecMX(MOVUPS, ints.at(16), vecX+1)
	floats := MemB(RBP, g.alloc(16, 16))
	for i := range int64(4) {
		b.MovRM(W64, RAX, ints.at(8*i))
		g.intToFloat(W32, signed(from))
		b.MovMX(W32, floats.at(4*i), 0)
	}
	b.VecXM(MOVUPS, vecX, floats)
}

// --- cryptography ---

// vecInstr writes one of the instructions for cryptography, which have the
// names of their functions in the package simd.
func (g *Gen) vecInstr(e *lower.VecInstr) {
	b := &g.Buf
	g.vecs(e.Args...)
	g.vecUnitsOf(16)
	switch e.Name {
	case "AESEnc":
		b.VecXX(AESENC, vecX, vecY)
		return
	case "AESEncLast":
		b.VecXX(AESENCLAST, vecX, vecY)
		return
	case "AESDec":
		b.VecXX(AESDEC, vecX, vecY)
		return
	case "AESDecLast":
		b.VecXX(AESDECLAST, vecX, vecY)
		return
	case "CLMul":
		b.VecXXI(PCLMULQDQ, vecX, vecY, uint8(e.Choice&1|e.Choice>>1<<4))
		return
	}

	// The SHA instructions have no form with a VEX prefix.
	g.clearUpper()
	b.SetAVX(false)
	switch e.Name {
	case "SHA1Rounds4":
		b.VecXXI(SHA1RNDS4, vecX, vecY, uint8(e.Choice))
	case "SHA1NextE":
		b.VecXX(SHA1NEXTE, vecX, vecY)
	case "SHA1Msg1":
		b.VecXX(SHA1MSG1, vecX, vecY)
	case "SHA1Msg2":
		b.VecXX(SHA1MSG2, vecX, vecY)
	case "SHA256Msg1":
		b.VecXX(SHA256MSG1, vecX, vecY)
	case "SHA256Msg2":
		b.VecXX(SHA256MSG2, vecX, vecY)
	case "SHA256Rounds2": // whose third operand is always xmm0
		b.VecXX(MOVAPS, X6, vecX)
		b.VecXX(MOVAPS, X0, vecZ)
		b.VecXX(SHA256RNDS2, X6, vecY)
		b.VecXX(MOVAPS, vecX, X6)
	default:
		g.notYet("the instruction " + e.Name)
	}
	b.SetAVX(g.avx2)
}
