package arm64

import (
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/native/walk"
	"github.com/rm4n0s/varemara/internal/rewrite"
)

// Vectors (SPEC §5.4) are worked out with NEON, which every arm64 processor has. The
// value of an expression is in v0, and of one with 256 bits the upper half in v1. The
// second operand of an operation is in v2 and v3, the third in v4 and v5, and an
// operation may use v6, v7 and the ones from v16 on besides; v8 to v15 belong to the
// caller. An operand that waits for another one waits in the frame. The integer
// registers are those that value may change, and those of a copy.
//
// A register has 128 bits, so an operation on 256 bits is done for each half.

// The registers of the operands.
const (
	vecX VReg = 0
	vecY VReg = 2
	vecZ VReg = 4
)

// vecOf returns the vector type of an expression.
func vecOf(e lower.Expr) *lower.Vec { return e.Type().(*lower.Vec) }

// vecUnits returns the number of registers that a vector of so many bytes takes.
func vecUnits(size int64) VReg { return VReg(size / 16) }

// elemSize returns the size of an element as the instructions name it: 0 for 8 bits,
// 3 for 64.
func elemSize(t lower.Type) uint8 { return uint8(width(t).log()) }

// isFloat reports whether the elements are floats.
func isFloat(t lower.Type) bool { return walk.ClassOf(t) == walk.ClassFloat }

// loadVec loads a vector of so many bytes into r, and the register after it. It may
// change x16.
func (g *Gen) loadVec(r VReg, m Mem, size int64) {
	m = g.spread(m, size, X16)
	if size == 32 {
		g.Buf.FLdp(r, r+1, m)
		return
	}
	g.Buf.FLdr(W128, r, m)
}

// storeVec stores it. It may change x16.
func (g *Gen) storeVec(m Mem, r VReg, size int64) {
	m = g.spread(m, size, X16)
	if size == 32 {
		g.Buf.FStp(r, r+1, m)
		return
	}
	g.Buf.FStr(W128, r, m)
}

// keepVec stores v0 and v1 in the frame until the statement ends.
func (g *Gen) keepVec(size int64) Mem {
	m := inFrame(g.alloc(size, 16))
	g.storeVec(m, vecX, size)
	return m
}

// moveVec copies a vector from one place of the registers to another.
func (g *Gen) moveVec(to, from VReg, size int64) {
	if to == from {
		return
	}
	for i := range vecUnits(size) {
		g.Buf.VMov(to+i, from+i)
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

// readyPlace reports whether semi finds the address of the place: it is a variable
// or a large parameter, or a pointer in a direct place leads to it.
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

// readyVecTo puts a vector that is ready into the registers from r on. It changes x9
// and x16 besides.
func (g *Gen) readyVecTo(r VReg, e lower.Expr) {
	size := lower.Sizeof(e.Type())
	switch e := e.(type) {
	case *lower.Zero:
		g.vecConst(r, [4]uint64{}, size)
	case *lower.Load:
		m, _ := g.semi(e.X, X9)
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
	if isFloat(c.Typ) {
		return uint64(walk.FloatBits(c))
	}
	return c.Bits << (64 - 8*uint(width(c.Typ))) >> (64 - 8*uint(width(c.Typ)))
}

// vecConst puts a constant vector, 8 bytes in each word, into the registers from r
// on. It changes x16 besides.
func (g *Gen) vecConst(r VReg, words [4]uint64, size int64) {
	g.vecWords(r, words[0], words[1])
	switch {
	case size == 16:
	case words[0] == words[2] && words[1] == words[3]:
		g.Buf.VMov(r+1, r)
	default:
		g.vecWords(r+1, words[2], words[3])
	}
}

// vecWords puts two words into the register r. It may change x16.
func (g *Gen) vecWords(r VReg, lo, hi uint64) {
	b := &g.Buf
	if low := lo & 0xff; hi == lo && lo == low*0x0101010101010101 {
		b.VMovI(r, uint8(low))
		return
	}
	b.MovI(X16, int64(lo))
	if hi == lo {
		b.VDup(3, r, X16)
		return
	}
	b.FMovFrom(W64, r, X16) // with zeros above it
	if hi != 0 {
		b.MovI(X16, int64(hi))
		b.VIns(3, r, 1, X16)
	}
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
		g.moveVec(VReg(2*last), vecX, lower.Sizeof(xs[last].Type()))
	}
	for i, x := range xs {
		switch {
		case i == last:
		case g.readyVec(x):
			g.readyVecTo(VReg(2*i), x)
		default:
			g.loadVec(VReg(2*i), kept[i], lower.Sizeof(x.Type()))
		}
	}
}

// vec works out a vector into v0, and v1 for one of 256 bits.
func (g *Gen) vec(e lower.Expr) {
	if g.readyVec(e) {
		g.readyVecTo(vecX, e)
		return
	}
	b := &g.Buf
	size := lower.Sizeof(e.Type())
	switch e := e.(type) {
	case *lower.Load:
		g.loadVec(vecX, g.addr(e.X), size)
	case *lower.VecCast:
		g.vec(e.X)
	case *lower.VecBinary:
		g.vecs(e.X, e.Y)
		for i := range vecUnits(size) {
			g.vecBinary(e.Op, vecOf(e.X).Elem, vecX+i, vecY+i)
		}
	case *lower.VecUnary:
		g.vec(e.X)
		for i := range vecUnits(size) {
			g.vecUnary(e.Op, vecOf(e.X).Elem, vecX+i)
		}
	case *lower.VecShift:
		g.vecShift(e)
	case *lower.VecSplat:
		g.vecSplat(e)
	case *lower.VecLit:
		g.vecLit(e)
	case *lower.VecSelect:
		g.vecs(e.Mask, e.X, e.Y)
		for i := range vecUnits(size) {
			b.VRRR(VBSL, 0, vecX+i, vecY+i, vecZ+i)
		}
	case *lower.VecPermute:
		g.vecPermute(e)
	case *lower.VecLookup:
		g.vecs(e.X, e.Index)
		// The bits between the highest one and the lowest four do not count, and
		// with the highest one the number is no byte of the table.
		b.VMovI(6, 0x8f)
		for i := range vecUnits(size) {
			b.VRRR(VAND, 0, vecY+i, vecY+i, 6)
			b.VTbl(vecX+i, vecX+i, 1, vecY+i)
		}
	case *lower.VecHalf:
		g.vec(e.X)
		if e.High {
			b.VMov(vecX, vecX+1)
		}
	case *lower.VecJoin:
		g.vecs(e.X, e.Y)
		b.VMov(vecX+1, vecY)
	case *lower.VecConvert:
		g.vec(e.X)
		g.vecConvert(e)
	case *lower.VecWiden:
		g.vec(e.X)
		g.vecWiden(e.To.Elem, vecOf(e.X).Elem, vecX, vecX, e.High)
	case *lower.VecLoad:
		g.vecLoad(e)
	case *lower.VecInstr:
		g.vecInstr(e)
	default:
		g.notYet("a vector")
	}
}

// assignVec stores a vector that is worked out.
func (g *Gen) assignVec(dst lower.Place, src lower.Expr) {
	size := lower.Sizeof(src.Type())
	g.vec(src)
	if m, ok := g.semi(dst, X9); ok {
		g.storeVec(m, vecX, size)
		return
	}
	kept := g.keepVec(size)
	m := g.addr(dst)
	g.lea(X0, m)
	g.loadVec(vecX, kept, size)
	g.storeVec(MemB(X0, 0), vecX, size)
}

// --- operations on each element ---

// vecNot turns every bit of d.
func (g *Gen) vecNot(d VReg) { g.Buf.VRR(VMVN, 0, d, d) }

// vecBinary does d = d op y for elements of the type t.
func (g *Gen) vecBinary(op lower.Op, t lower.Type, d, y VReg) {
	b := &g.Buf
	size := elemSize(t)
	if op.IsComparison() {
		g.vecCompare(op, t, d, y)
		return
	}
	var do VOp
	if isFloat(t) {
		switch op {
		case lower.Add:
			do = FVADD
		case lower.Sub:
			do = FVSUB
		case lower.Mul:
			do = FVMUL
		case lower.Div:
			do = FVDIV
		default:
			g.notYet("the operation " + op.String() + " on vectors")
		}
		b.VRRR(do, size, d, d, y)
		return
	}
	switch op {
	case lower.Add:
		do = VADD
	case lower.Sub:
		do = VSUB
	case lower.Mul:
		if size == 3 {
			g.vecMul64(d, y)
			return
		}
		do = VMUL
	case lower.And:
		do, size = VAND, 0
	case lower.Or:
		do, size = VORR, 0
	case lower.Xor:
		do, size = VEOR, 0
	case lower.AndNot:
		do, size = VBIC, 0
	case lower.AddSat:
		do = UQADD
		if walk.Signed(t) {
			do = SQADD
		}
	case lower.SubSat:
		do = UQSUB
		if walk.Signed(t) {
			do = SQSUB
		}
	default:
		g.notYet("the operation " + op.String() + " on vectors")
	}
	b.VRRR(do, size, d, d, y)
}

// vecMul64 does d = d * y for integers of 64 bits, which no instruction multiplies:
// the product of the low halves, and above it the two of a low and a high one. It
// changes v6, v7 and v16.
func (g *Gen) vecMul64(d, y VReg) {
	b := &g.Buf
	b.VRR(REV64, 2, 6, y) // the halves of each element exchanged
	b.VRRR(VMUL, 2, 6, 6, d)
	b.VRRR(VADDP, 2, 6, 6, 6)
	b.VMovI(7, 0)
	b.VRRR(ZIP1, 2, 6, 7, 6) // times 2^32
	b.VRR(XTN, 2, 7, d)
	b.VRR(XTN, 2, 16, y)
	b.VRRR(UMULL, 2, d, 7, 16)
	b.VRRR(VADD, 3, d, d, 6)
}

// vecCompare makes d the mask of a comparison. For a NaN only "not equal" holds
// (SPEC §7.1), and so do the instructions.
func (g *Gen) vecCompare(op lower.Op, t lower.Type, d, y VReg) {
	eq, gt, ge := CMEQ, CMHI, CMHS
	switch {
	case isFloat(t):
		eq, gt, ge = FCMEQ, FCMGT, FCMGE
	case walk.Signed(t):
		gt, ge = CMGT, CMGE
	}
	do, x := eq, d
	switch op {
	case lower.Lt:
		do, x, y = gt, y, d
	case lower.Le:
		do, x, y = ge, y, d
	case lower.Gt:
		do = gt
	case lower.Ge:
		do = ge
	}
	g.Buf.VRRR(do, elemSize(t), d, x, y)
	if op == lower.Ne {
		g.vecNot(d)
	}
}

// vecUnary does d = op d.
func (g *Gen) vecUnary(op lower.Op, t lower.Type, d VReg) {
	switch {
	case op == lower.Compl:
		g.vecNot(d)
	case op == lower.Neg && isFloat(t):
		g.Buf.VRR(FVNEG, elemSize(t), d, d)
	case op == lower.Neg:
		g.Buf.VRR(VNEG, elemSize(t), d, d)
	case op == lower.Sqrt:
		g.Buf.VRR(FVSQRT, elemSize(t), d, d)
	default:
		g.notYet("the operation " + op.String() + " on vectors")
	}
}

// vecShift works out a shift of every element.
func (g *Gen) vecShift(e *lower.VecShift) {
	b := &g.Buf
	t := vecOf(e.X)
	size, units := elemSize(t.Elem), vecUnits(lower.Sizeof(t))
	signed := walk.Signed(t.Elem)
	if c, ok := e.Count.(*lower.Const); ok {
		if op, by, ok := g.vecShiftConst(e.Op, t.Elem, c.Bits); ok {
			g.vec(e.X)
			for i := range units {
				switch op {
				case noShift:
				case VEOR:
					b.VMovI(vecX+i, 0)
				default:
					b.VShiftI(op, size, vecX+i, vecX+i, by)
				}
			}
			return
		}
	}

	if g.simple(e.Count) {
		g.vec(e.X)
		g.simpleTo(X0, e.Count)
	} else {
		g.value(e.Count)
		w := g.keep(X0)
		g.vec(e.X)
		g.load(lower.Uint64Type, X0, w)
	}
	// The instruction takes the count from the lowest byte of each element, as a
	// number with a sign, and does what SPEC §7.1 asks for with one of the width or
	// more: zeros, or copies of the sign.
	if e.Wide {
		b.MovI(X1, 64)
		b.CmpI(W64, X0, 64)
		b.CSel(W64, X0, X0, X1, LO)
	}
	if e.Op == lower.Shr {
		b.RRR(SUB, W64, X0, XZR, X0)
	}
	b.VDup(size, 6, X0)
	do := USHL
	if e.Op == lower.Shr && signed {
		do = SSHL
	}
	for i := range units {
		b.VRRR(do, size, vecX+i, vecX+i, 6)
	}
}

// noShift is what vecShiftConst returns for a shift that changes nothing.
const noShift VOp = 0

// vecShiftConst returns the instruction and its count for a shift of every element by
// the constant n, when there is a rule for it: VEOR when nothing is left.
func (g *Gen) vecShiftConst(op lower.Op, elem lower.Type, n uint64) (VOp, uint8, bool) {
	zero, plain, all := rewrite.ShiftRightZero, rewrite.ShiftRightPlain, rewrite.ShiftRightAll
	do := USHR
	switch {
	case op == lower.Shl:
		zero, plain, all = rewrite.ShiftLeftZero, rewrite.ShiftLeftPlain, rewrite.ShiftLeftAll
		do = VSHL
	case walk.Signed(elem):
		do = SSHR
	}
	if _, ok := g.ruled(zero, elem, n); ok {
		return noShift, 0, true
	}
	if _, ok := g.ruled(plain, elem, n); ok {
		return do, uint8(n), n != 0 || do == VSHL // no instruction shifts to the right by 0
	}
	if _, ok := g.ruled(all, elem, n); ok {
		return VEOR, 0, true
	}
	d, ok := g.ruled(rewrite.ShiftRightSigns, elem, n)
	return do, uint8(d), ok && do == SSHR
}

// --- making vectors ---

// vecSplat makes every element the number X.
func (g *Gen) vecSplat(e *lower.VecSplat) {
	b := &g.Buf
	size := elemSize(e.Typ.Elem)
	if isFloat(e.Typ.Elem) {
		g.float(e.X)
		b.VDupElem(size, vecX, vecX, 0)
	} else {
		g.value(e.X)
		b.VDup(size, vecX, X0)
	}
	if lower.Sizeof(e.Typ) == 32 {
		b.VMov(vecX+1, vecX)
	}
}

// vecLit works out a vector from its elements, which meet in the frame.
func (g *Gen) vecLit(e *lower.VecLit) {
	size := lower.Sizeof(e.Typ)
	each := lower.Sizeof(e.Typ.Elem)
	m := inFrame(g.alloc(size, 16))
	for i, x := range e.Elems {
		at := m.at(int64(i) * each)
		w := width(x.Type())
		switch c, ok := x.(*lower.Const); {
		case ok:
			g.Buf.MovI(X0, int64(elemBits(c)))
			g.Buf.Str(w, X0, g.reach(at, w, X16))
		case isFloat(x.Type()):
			g.float(x)
			g.Buf.FStr(w, 0, g.reach(at, w, X16))
		default:
			g.value(x)
			g.Buf.Str(w, X0, g.reach(at, w, X16))
		}
	}
	g.loadVec(vecX, m, size)
}

// --- memory ---

// vecLoad loads a vector from any address. With a number of elements it reads those
// alone, by way of the frame.
func (g *Gen) vecLoad(e *lower.VecLoad) {
	size := lower.Sizeof(e.Typ)
	if e.Len == nil {
		g.value(e.Ptr)
		g.loadVec(vecX, MemB(X0, 0), size)
		return
	}
	m := inFrame(g.alloc(size, 16))
	g.zero(m, size)
	g.xy(e.Ptr, e.Len)
	g.vecPart(e.Typ, m, true)
	g.loadVec(vecX, m, size)
}

// vecStore stores a vector at any address, or as many of its elements as the
// statement says.
func (g *Gen) vecStore(s *lower.VecStore) {
	t := vecOf(s.X)
	size := lower.Sizeof(t)
	if s.Len == nil {
		if g.simple(s.Ptr) {
			g.vec(s.X)
			g.simpleTo(X0, s.Ptr)
		} else {
			g.value(s.Ptr)
			kept := g.keep(X0)
			g.vec(s.X)
			g.load(lower.Uint64Type, X0, kept)
		}
		g.storeVec(MemB(X0, 0), vecX, size)
		return
	}
	g.vec(s.X)
	m := g.keepVec(size)
	g.xy(s.Ptr, s.Len)
	g.vecPart(t, m, false)
}

// vecPart copies the first x1 elements of a vector of the type t between the memory
// at x0 and the frame at m: 32, 16, 8 bytes and so on, each when the number of bytes
// has that bit. It changes x0 to x2, x14, x17, v0 and v1.
func (g *Gen) vecPart(t *lower.Vec, m Mem, load bool) {
	b := &g.Buf
	each := lower.Sizeof(t.Elem)
	g.times(X1, lower.IntType, each)
	g.lea(X2, m)
	src, dst := X2, X0
	if load {
		src, dst = X0, X2
	}
	for n := lower.Sizeof(t); n >= each; n /= 2 {
		next := b.NewLabel()
		b.LogicI(AND, W32, X17, X1, uint64(n))
		g.jumpZero(W32, X17, false, next)
		from, to := MemB(src, n), MemB(dst, n)
		from.Mode, to.Mode = Post, Post
		switch n {
		case 32:
			b.FLdp(0, 1, from)
			b.FStp(0, 1, to)
		case 16:
			b.FLdr(W128, 0, from)
			b.FStr(W128, 0, to)
		default:
			b.Ldr(Width(n), false, X14, from)
			b.Str(Width(n), X14, to)
		}
		b.Bind(next)
	}
}

// --- masks ---

// vecBits makes x0 the number with one bit for each element of a mask: the elements
// become bytes, each of them keeps the bit of its place, and three times the sums of
// neighbours leave one byte for eight elements.
func (g *Gen) vecBits(e *lower.VecBits) {
	b := &g.Buf
	t := vecOf(e.X)
	g.vec(e.X)
	units := vecUnits(lower.Sizeof(t))
	for size := elemSize(t.Elem); size > 0; size-- {
		b.VRR(XTN, size-1, vecX, vecX)
		if units == 2 {
			b.VRR(XTN|upper, size-1, vecX, vecX+1)
			units = 1
		}
	}
	g.vecWords(6, 0x8040201008040201, 0x8040201008040201)
	for i := range units {
		b.VRRR(VAND, 0, vecX+i, vecX+i, 6)
	}
	b.VRRR(VADDP, 0, vecX, vecX, vecX+units-1)
	b.VRRR(VADDP, 0, vecX, vecX, vecX)
	b.VRRR(VADDP, 0, vecX, vecX, vecX)
	b.VUmov(elemSize(e.Type()), X0, vecX, 0)
}

// --- rearranging ---

// vecPermute puts the elements of a vector in another order.
func (g *Gen) vecPermute(e *lower.VecPermute) {
	b := &g.Buf
	t := vecOf(e.X)
	size, each := lower.Sizeof(t), int(lower.Sizeof(t.Elem))
	g.vec(e.X)
	if by := rotation(e.Index); by >= 0 {
		g.vecRotate(size, uint8(by*each))
		return
	}
	// The bytes of the result by their numbers in v0 and v1.
	units := vecUnits(size)
	for h := range units {
		var words [2]uint64
		for i := range 16 {
			at := e.Index[(16*int(h)+i)/each]*each + i%each
			words[i/8] |= uint64(at) << (8 * (i % 8))
		}
		g.vecWords(vecY+h, words[0], words[1])
	}
	for h := range units {
		b.VTbl(vecY+h, vecX, uint8(units), vecY+h)
	}
	g.moveVec(vecX, vecY, size)
}

// rotation returns by how many places the elements move to the front, when the
// indexes say just that, or -1.
func rotation(index []int) int {
	by := index[0]
	for i, at := range index {
		if at != (i+by)%len(index) {
			return -1
		}
	}
	return by
}

// vecRotate moves the bytes of a vector of so many by some to the front, and the
// first ones behind the others.
func (g *Gen) vecRotate(size int64, by uint8) {
	b := &g.Buf
	if size == 16 {
		b.VExt(vecX, vecX, vecX, by)
		return
	}
	first, second := vecX, vecX+1
	if by >= 16 {
		first, second, by = second, first, by-16
	}
	b.VExt(vecY, first, second, by)
	b.VExt(vecY+1, second, first, by)
	g.moveVec(vecX, vecY, size)
}

// --- converting ---

// vecWiden makes d the first or the second half of the elements of s, each converted
// to the type to, which is twice as large.
func (g *Gen) vecWiden(to, from lower.Type, d, s VReg, high bool) {
	b := &g.Buf
	half := VOp(0)
	if high {
		half = upper
	}
	if isFloat(from) {
		b.VRR(FCVTL|half, 3, d, s)
		return
	}
	do, toFloat := USHLL, UCVTF
	if walk.Signed(from) {
		do, toFloat = SSHLL, SCVTF
	}
	b.VShiftI(do|half, elemSize(from), d, s, 0)
	if isFloat(to) {
		b.VRR(toFloat, 3, d, d)
	}
}

// vecConvert converts the elements in v0 and v1 (lower.VecConvert).
func (g *Gen) vecConvert(e *lower.VecConvert) {
	b := &g.Buf
	from, to := vecOf(e.X), e.To
	size := elemSize(to.Elem)
	switch f, t := lower.Sizeof(from), lower.Sizeof(to); {
	case f < t:
		g.vecWiden(to.Elem, from.Elem, vecX+1, vecX, true)
		g.vecWiden(to.Elem, from.Elem, vecX, vecX, false)
	case f == t:
		var do VOp
		switch toFloat, fromFloat := isFloat(to.Elem), isFloat(from.Elem); {
		case toFloat == fromFloat: // from one integer to another: the bits stay
			return
		case fromFloat:
			do = FCVTZS
		case walk.Signed(from.Elem):
			do = SCVTF
		default:
			do = UCVTF
		}
		for i := range vecUnits(t) {
			b.VRR(do, size, vecX+i, vecX+i)
		}
	case !isFloat(from.Elem) && isFloat(to.Elem):
		// Four integers of 64 bits to float32: each by itself, since the way through a
		// float64 would round twice.
		for i := range uint8(4) {
			b.VUmov(3, X0, vecX+VReg(i/2), i%2)
			b.IntToF(W32, 7, W64, walk.Signed(from.Elem), X0)
			b.VInsElem(2, 6, i, 7, 0)
		}
		b.VMov(vecX, 6)
	default:
		do := XTN
		switch {
		case isFloat(to.Elem):
			do, size = FCVTN, 3
		case isFloat(from.Elem): // every value fits
			for i := range VReg(2) {
				b.VRR(FCVTZS, 3, vecX+i, vecX+i)
			}
		case e.Saturate:
			do = SQXTN
		}
		b.VRR(do, size, vecX, vecX)
		b.VRR(do|upper, size, vecX, vecX+1)
	}
}

// --- cryptography ---

// vecInstr writes one of the operations for cryptography, which have the names of
// their functions in the package simd. A round of AES there ends with the key, as an
// instruction of x86-64 does; one of arm64 begins with it, so it gets a key of zeros
// here, and the real one comes behind it.
func (g *Gen) vecInstr(e *lower.VecInstr) {
	b := &g.Buf
	g.vecs(e.Args...)
	round := func(do, mix VOp) {
		b.VMovI(6, 0)
		b.VRR(do, 0, vecX, 6)
		if mix != 0 {
			b.VRR(mix, 0, vecX, vecX)
		}
		b.VRRR(VEOR, 0, vecX, vecX, vecY)
	}
	switch e.Name {
	case "AESEnc":
		round(AESE, AESMC)
	case "AESEncLast":
		round(AESE, 0)
	case "AESDec":
		round(AESD, AESIMC)
	case "AESDecLast":
		round(AESD, 0)
	case "CLMul":
		// The instruction takes the lower halves of both, or the upper ones.
		do := PMULL
		switch e.Choice {
		case 1:
			b.VExt(vecX, vecX, vecX, 8)
		case 2:
			b.VExt(vecY, vecY, vecY, 8)
		case 3:
			do = PMULL2
		}
		b.VRRR(do, 0, vecX, vecX, vecY)
	default:
		g.notYet("the instruction " + e.Name)
	}
}
