package arm64

import (
	"encoding/binary"
	"math"
)

// The methods of this file write one instruction each, but for MovI, which writes
// as many as the number needs. They trust their operands (see Buf). A width is
// W32 or W64 where nothing else is said.

// sf is the bit of an instruction that has 64 bits.
func sf(w Width) uint32 { return uint32(w) >> 3 << 31 }

// An Op3 is an operation on two registers with its result in a third one.
type Op3 uint32

// The operations.
const (
	ADD  Op3 = 0x0b000000
	SUB  Op3 = 0x4b000000
	SUBS Op3 = 0x6b000000 // and the flags
	AND  Op3 = 0x0a000000
	ORR  Op3 = 0x2a000000
	EOR  Op3 = 0x4a000000
	BIC  Op3 = 0x0a200000 // n and not m
	MUL  Op3 = 0x1b007c00
	SDIV Op3 = 0x1ac00c00
	UDIV Op3 = 0x1ac00800
	LSLV Op3 = 0x1ac02000 // shifts by the low bits of m
	LSRV Op3 = 0x1ac02400
	ASRV Op3 = 0x1ac02800
)

// RRR writes d = n op m.
func (b *Buf) RRR(op Op3, w Width, d, n, m Reg) {
	b.word(uint32(op) | sf(w) | m.num()<<16 | n.num()<<5 | d.num())
}

// RRRShift writes d = n op (m shifted by the given bits), for an operation that
// is no multiplication, division or shift.
func (b *Buf) RRRShift(op Op3, w Width, d, n, m Reg, kind ModKind, by uint8) {
	b.word(uint32(op) | sf(w) | uint32(kind)<<22 | m.num()<<16 | uint32(by)<<10 | n.num()<<5 | d.num())
}

// MovR writes d = n, all 64 bits. Neither is SP.
func (b *Buf) MovR(d, n Reg) { b.RRR(ORR, W64, d, XZR, n) }

// MovSP writes d = n, where one of the two is SP.
func (b *Buf) MovSP(d, n Reg) { b.word(0x91000000 | n.num()<<5 | d.num()) }

// Mvn writes d = every bit of n turned.
func (b *Buf) Mvn(w Width, d, n Reg) { b.word(0x2a2003e0 | sf(w) | n.num()<<16 | d.num()) }

// AddI writes d = n + v, and reports false and writes nothing when no single
// instruction does. Both registers may be SP, and none is XZR.
func (b *Buf) AddI(w Width, d, n Reg, v int64) bool {
	op := uint32(0x11000000)
	if v < 0 {
		v, op = -v, 0x51000000
	}
	bits, ok := AddNumber(v)
	if ok {
		b.word(op | sf(w) | bits | n.num()<<5 | d.num())
	}
	return ok
}

// CmpI compares n with v, and reports false and writes nothing when no single
// instruction does.
func (b *Buf) CmpI(w Width, n Reg, v int64) bool {
	op := uint32(0x7100001f)
	if v < 0 {
		v, op = -v, 0x3100001f
	}
	bits, ok := AddNumber(v)
	if ok {
		b.word(op | sf(w) | bits | n.num()<<5)
	}
	return ok
}

// LogicI writes d = n op v for AND, ORR and EOR, and reports false and writes
// nothing when the instruction has no such number.
func (b *Buf) LogicI(op Op3, w Width, d, n Reg, v uint64) bool {
	bits, ok := MaskNumber(v, w)
	if ok {
		b.word(uint32(op)&0x60000000 | 0x12000000 | sf(w) | bits | n.num()<<5 | d.num())
	}
	return ok
}

// MovI writes d = v, all 64 bits, in one to four instructions.
func (b *Buf) MovI(d Reg, v int64) {
	x := uint64(v)
	if x <= math.MaxUint32 {
		// The upper half becomes zero by itself.
		if op, ok := oneMove(x, W32); ok {
			b.word(op | d.num())
			return
		}
	}
	if op, ok := oneMove(x, W64); ok {
		b.word(1<<31 | op | d.num())
		return
	}
	// The pieces of 16 bits that are all zeros, or all ones, whichever are more,
	// come with the first instruction.
	zeros, ones := 0, 0
	for i := range 4 {
		switch x >> (16 * i) & 0xffff {
		case 0:
			zeros++
		case 0xffff:
			ones++
		}
	}
	first, skip := uint32(0xd2800000), uint64(0)
	if ones > zeros {
		first, skip = 0x92800000, 0xffff
	}
	started := false
	for i := range uint32(4) {
		piece := x >> (16 * i) & 0xffff
		if piece == skip {
			continue
		}
		op := uint32(0xf2800000)
		if !started {
			op, started = first, true
			piece ^= skip
		}
		b.word(op | i<<21 | uint32(piece)<<5 | d.num())
	}
}

// Mov32 writes d = v in two instructions, whatever v is, which Patch32 changes
// afterwards. It returns where they are.
func (b *Buf) Mov32(d Reg, v uint32) int {
	at := len(b.Code)
	b.word(0xd2800000 | d.num())
	b.word(0xf2a00000 | d.num())
	b.Patch32(at, v)
	return at
}

// Patch32 changes the number of a Mov32 at the position.
func (b *Buf) Patch32(at int, v uint32) {
	for i, half := range [...]uint32{v & 0xffff, v >> 16} {
		p := b.Code[at+4*i:]
		binary.LittleEndian.PutUint32(p, binary.LittleEndian.Uint32(p)&^(0xffff<<5)|half<<5)
	}
}

// Msub writes d = a - n*m.
func (b *Buf) Msub(w Width, d, n, m, a Reg) {
	b.word(0x1b008000 | sf(w) | m.num()<<16 | a.num()<<10 | n.num()<<5 | d.num())
}

// Umulh writes d = the upper 64 bits of n*m, as numbers without a sign.
func (b *Buf) Umulh(d, n, m Reg) { b.word(0x9bc07c00 | m.num()<<16 | n.num()<<5 | d.num()) }

// Clz writes d = the number of zeros above the highest one of n.
func (b *Buf) Clz(w Width, d, n Reg) { b.word(0x5ac01000 | sf(w) | n.num()<<5 | d.num()) }

// Rbit writes d = the bits of n in the opposite order.
func (b *Buf) Rbit(w Width, d, n Reg) { b.word(0x5ac00000 | sf(w) | n.num()<<5 | d.num()) }

// Rev writes d = the 8 bytes of n in the opposite order.
func (b *Buf) Rev(d, n Reg) { b.word(0xdac00c00 | n.num()<<5 | d.num()) }

// ShiftI writes d = n shifted by fewer bits than it has: LSL, LSR or ASR.
func (b *Buf) ShiftI(kind ModKind, w Width, d, n Reg, by uint8) {
	size := uint32(w) * 8
	op, from, to := uint32(0x53000000), uint32(by), size-1
	switch kind {
	case LSL:
		from, to = (size-uint32(by))%size, size-1-uint32(by)
	case ASR:
		op = 0x13000000
	}
	b.word(op | sf(w) | sf(w)>>9 | from<<16 | to<<10 | n.num()<<5 | d.num())
}

// Extend writes d = the low bits of n, as many as the width W8, W16 or W32 has,
// extended to 64 bits: with their sign, or with zeros.
func (b *Buf) Extend(from Width, signed bool, d, n Reg) {
	op := uint32(0x53000000)
	switch {
	case signed:
		op = 0x93400000
	case from == W32:
		b.RRR(ORR, W32, d, XZR, n) // the upper half becomes zero by itself
		return
	}
	b.word(op | (uint32(from)*8-1)<<10 | n.num()<<5 | d.num())
}

// CSet writes d = 1 when the condition holds and 0 otherwise.
func (b *Buf) CSet(d Reg, c Cond) { b.word(0x1a9f07e0 | uint32(c.Not())<<12 | d.num()) }

// CSel writes d = n when the condition holds and m otherwise.
func (b *Buf) CSel(w Width, d, n, m Reg, c Cond) {
	b.word(0x1a800000 | sf(w) | m.num()<<16 | uint32(c)<<12 | n.num()<<5 | d.num())
}

// B writes a jump to the label.
func (b *Buf) B(l Label) { b.toLabel(0x14000000, l) }

// BCond writes a jump to the label that is taken when the condition holds.
func (b *Buf) BCond(c Cond, l Label) { b.toLabel(0x54000000|uint32(c), l) }

// Cbz writes a jump that is taken when r is zero, and with not when it is not.
func (b *Buf) Cbz(w Width, r Reg, not bool, l Label) {
	op := uint32(0x34000000)
	if not {
		op = 0x35000000
	}
	b.toLabel(op|sf(w)|r.num(), l)
}

// CallSym writes a call of a function, and JumpSym a jump to one.
func (b *Buf) CallSym(sym int32) { b.fix(0x94000000, Call26, sym, 0) }

// JumpSym is described with CallSym.
func (b *Buf) JumpSym(sym int32) { b.fix(0x14000000, Jump26, sym, 0) }

// CallR writes a call of the function whose address r has.
func (b *Buf) CallR(r Reg) { b.word(0xd63f0000 | r.num()<<5) }

// Ret returns to the address in LR.
func (b *Buf) Ret() { b.word(0xd65f03c0) }

// Udf writes the instruction that no processor has: the program ends with
// SIGILL. Its bytes are zeros.
func (b *Buf) Udf() { b.word(0) }

// Nop writes an instruction that does nothing.
func (b *Buf) Nop() { b.word(nop) }

const nop = 0xd503201f

// Adrp writes d = the address of the page of the symbol, disp bytes behind it,
// and AddLow d = n + the rest of that address.
func (b *Buf) Adrp(d Reg, sym int32, disp int64) { b.fix(0x90000000|d.num(), Page21, sym, disp) }

// AddLow is described with Adrp.
func (b *Buf) AddLow(d, n Reg, sym int32, disp int64) {
	b.fix(0x91000000|n.num()<<5|d.num(), Add12, sym, disp)
}

// Reaches reports whether a load or a store of the width reaches the distance in
// one instruction: a multiple of the width up to 4095 times it, or a distance of
// -256 to 255.
func Reaches(w Width, disp int64) bool {
	return signedFits(disp, 9) || disp >= 0 && disp&int64(w-1) == 0 && disp <= 4095*int64(w)
}

// move writes a load or a store, whose bits are those of the form with a distance
// of 9 bits. An index has no extension.
func (b *Buf) move(op uint32, w Width, r uint32, m Mem) {
	op |= m.Base.num()<<5 | r
	scale := w.log()
	switch {
	case m.Index != NoReg:
		op |= 1<<21 | m.Index.num()<<16 | 3<<13 | 2<<10
		if m.Shift != 0 {
			op |= 1 << 12
		}
	case m.Sym >= 0:
		b.fix(op|1<<24, Mem8+FixKind(scale), m.Sym, m.Disp)
		return
	case m.Mode == Offset && m.Disp >= 0 && m.Disp&int64(w-1) == 0:
		op |= 1<<24 | uint32(m.Disp>>scale)<<10
	default:
		op |= uint32(m.Disp) & 0x1ff << 12
		switch m.Mode {
		case Pre:
			op |= 3 << 10
		case Post:
			op |= 1 << 10
		}
	}
	b.word(op)
}

// Ldr writes r = the W8, W16, W32 or W64 at m, extended to 64 bits with its sign
// or with zeros.
func (b *Buf) Ldr(w Width, signed bool, r Reg, m Mem) {
	op := 0x38400000 | w.log()<<30
	if signed && w != W64 {
		op ^= 3 << 22
	}
	b.move(op, w, r.num(), m)
}

// Str writes the low bits of r to m, W8, W16, W32 or W64.
func (b *Buf) Str(w Width, r Reg, m Mem) { b.move(0x38000000|w.log()<<30, w, r.num(), m) }

// floatMove returns the bits of a load or a store of a register for floats of
// W32, W64 or W128.
func floatMove(w Width) uint32 {
	if w == W128 {
		return 0x3c800000
	}
	return 0x3c000000 | w.log()<<30
}

// FLdr writes r = the W32, W64 or W128 at m; the rest of the register becomes
// zero.
func (b *Buf) FLdr(w Width, r VReg, m Mem) { b.move(floatMove(w)|1<<22, w, uint32(r), m) }

// FStr writes r to m, W32, W64 or W128.
func (b *Buf) FStr(w Width, r VReg, m Mem) { b.move(floatMove(w), w, uint32(r), m) }

// pairMove writes a load or a store of two registers.
func (b *Buf) pairMove(op uint32, w Width, r1, r2 uint32, m Mem) {
	mode := [...]uint32{Offset: 2, Pre: 3, Post: 1}[m.Mode]
	b.word(op | mode<<23 | uint32(m.Disp>>w.log())&0x7f<<15 | r2<<10 | m.Base.num()<<5 | r1)
}

// Ldp writes r1 and r2 = the two W64 at m, whose distance is a multiple of 8 from
// -512 to 504, and Stp writes them there.
func (b *Buf) Ldp(r1, r2 Reg, m Mem) { b.pairMove(0xa8400000, W64, r1.num(), r2.num(), m) }

// Stp is described with Ldp.
func (b *Buf) Stp(r1, r2 Reg, m Mem) { b.pairMove(0xa8000000, W64, r1.num(), r2.num(), m) }

// FLdp writes r1 and r2 = the two W128 at m, whose distance is a multiple of 16
// from -1024 to 1008, and FStp writes them there.
func (b *Buf) FLdp(r1, r2 VReg, m Mem) {
	b.pairMove(0xac400000, W128, uint32(r1), uint32(r2), m)
}

// FStp is described with FLdp.
func (b *Buf) FStp(r1, r2 VReg, m Mem) {
	b.pairMove(0xac000000, W128, uint32(r1), uint32(r2), m)
}

// Ldaxr writes r = the W8, W16, W32 or W64 at the address in base, extended with
// zeros, and watches the place for the Stlxr behind it. No read or write behind
// it comes before it.
func (b *Buf) Ldaxr(w Width, r, base Reg) {
	b.word(0x085ffc00 | w.log()<<30 | base.num()<<5 | r.num())
}

// Stlxr writes r to the address in base, unless another thread was there since
// the Ldaxr: status is 0 when it was written. No read or write before it comes
// behind it.
func (b *Buf) Stlxr(w Width, status, r, base Reg) {
	b.word(0x0800fc00 | w.log()<<30 | status.num()<<16 | base.num()<<5 | r.num())
}

// Ldar and Stlr are a load and a store of W8, W16, W32 or W64 that every thread
// sees in one order.
func (b *Buf) Ldar(w Width, r, base Reg) {
	b.word(0x08dffc00 | w.log()<<30 | base.num()<<5 | r.num())
}

// Stlr is described with Ldar.
func (b *Buf) Stlr(w Width, r, base Reg) {
	b.word(0x089ffc00 | w.log()<<30 | base.num()<<5 | r.num())
}

// An FOp is an operation on floats.
type FOp uint32

// The operations on two floats, and then those on one.
const (
	FADD  FOp = 0x1e202800
	FSUB  FOp = 0x1e203800
	FMUL  FOp = 0x1e200800
	FDIV  FOp = 0x1e201800
	FNEG  FOp = 0x1e214000
	FSQRT FOp = 0x1e21c000
	FMOV  FOp = 0x1e204000
)

// double is the bit of an instruction on floats of 64 bits.
func double(w Width) uint32 { return uint32(w) >> 3 << 22 }

// FRRR writes d = n op m.
func (b *Buf) FRRR(op FOp, w Width, d, n, m VReg) {
	b.word(uint32(op) | double(w) | uint32(m)<<16 | uint32(n)<<5 | uint32(d))
}

// FRR writes d = op n.
func (b *Buf) FRR(op FOp, w Width, d, n VReg) {
	b.word(uint32(op) | double(w) | uint32(n)<<5 | uint32(d))
}

// FMovI writes d = v, and reports false and writes nothing when the instruction
// has no such float.
func (b *Buf) FMovI(w Width, d VReg, v float64) bool {
	bits, ok := FloatNumber(v)
	if ok {
		b.word(0x1e201000 | double(w) | bits<<13 | uint32(d))
	}
	return ok
}

// FMovFrom writes the bits of r, W32 or W64, into d; the rest of d becomes zero.
func (b *Buf) FMovFrom(w Width, d VReg, r Reg) {
	b.word(0x1e270000 | sf(w) | double(w) | r.num()<<5 | uint32(d))
}

// FMovTo writes the bits of n into r. With W32 the upper half of r becomes zero.
func (b *Buf) FMovTo(w Width, r Reg, n VReg) {
	b.word(0x1e260000 | sf(w) | double(w) | uint32(n)<<5 | r.num())
}

// FCmp compares n with m (see Cond).
func (b *Buf) FCmp(w Width, n, m VReg) {
	b.word(0x1e202000 | double(w) | uint32(m)<<16 | uint32(n)<<5)
}

// FCvt writes d = n as a float of the width to, which n does not have.
func (b *Buf) FCvt(to Width, d, n VReg) {
	op := uint32(0x1e22c000)
	if to == W32 {
		op = 0x1e624000
	}
	b.word(op | uint32(n)<<5 | uint32(d))
}

// FToInt writes r = the float n of the width from as an integer of the width to,
// with or without a sign: without its fraction, the nearest number that r holds,
// and 0 for NaN.
func (b *Buf) FToInt(to Width, signed bool, from Width, r Reg, n VReg) {
	op := uint32(0x1e390000)
	if signed {
		op = 0x1e380000
	}
	b.word(op | sf(to) | double(from) | uint32(n)<<5 | r.num())
}

// IntToF writes d = the integer r of the width from, with or without a sign, as
// the nearest float of the width to.
func (b *Buf) IntToF(to Width, d VReg, from Width, signed bool, r Reg) {
	op := uint32(0x1e230000)
	if signed {
		op = 0x1e220000
	}
	b.word(op | sf(from) | double(to) | r.num()<<5 | uint32(d))
}
