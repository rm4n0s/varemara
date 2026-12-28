package riscv64

import (
	"encoding/binary"
	"math/bits"

	"github.com/rm4n0s/varemara/internal/native/fix"
)

// The methods of this file write one instruction each, but for MovI, which writes
// as many as the number needs, and the ones with a symbol, which write two. They
// trust their operands (see Buf).

// An Op3 is an operation on two registers with its result in a third one. The ones
// that end in W work on the low 32 bits and extend the result with its sign.
type Op3 uint32

// The operations.
const (
	ADD   Op3 = 0x00000033
	SUB   Op3 = 0x40000033
	SLL   Op3 = 0x00001033 // shifts by the low 6 bits of m
	SLT   Op3 = 0x00002033 // 1 when n is smaller, with a sign, and 0 otherwise
	SLTU  Op3 = 0x00003033 // the same without a sign
	XOR   Op3 = 0x00004033
	SRL   Op3 = 0x00005033
	SRA   Op3 = 0x40005033
	OR    Op3 = 0x00006033
	AND   Op3 = 0x00007033
	MUL   Op3 = 0x02000033
	MULHU Op3 = 0x02003033 // the upper 64 bits, without a sign
	DIV   Op3 = 0x02004033
	DIVU  Op3 = 0x02005033
	REM   Op3 = 0x02006033
	REMU  Op3 = 0x02007033
	ADDW  Op3 = 0x0000003b
	SUBW  Op3 = 0x4000003b
	MULW  Op3 = 0x0200003b
	DIVW  Op3 = 0x0200403b
	DIVUW Op3 = 0x0200503b
	REMW  Op3 = 0x0200603b
	REMUW Op3 = 0x0200703b
)

// RRR writes d = n op m.
func (b *Buf) RRR(op Op3, d, n, m Reg) {
	b.word(uint32(op) | uint32(m)<<20 | uint32(n)<<15 | uint32(d)<<7)
}

// An OpI is an operation on a register and a number of 12 bits with a sign, or
// for a shift one that is smaller than the register.
type OpI uint32

// The operations.
const (
	ADDI  OpI = 0x00000013
	SLTI  OpI = 0x00002013
	SLTIU OpI = 0x00003013
	XORI  OpI = 0x00004013
	ORI   OpI = 0x00006013
	ANDI  OpI = 0x00007013
	SLLI  OpI = 0x00001013
	SRLI  OpI = 0x00005013
	SRAI  OpI = 0x40005013
	ADDIW OpI = 0x0000001b
	SLLIW OpI = 0x0000101b
	SRLIW OpI = 0x0000501b
	SRAIW OpI = 0x4000501b
)

// RRI writes d = n op v, where v is Small, or the bits of a shift.
func (b *Buf) RRI(op OpI, d, n Reg, v int64) {
	b.word(uint32(op) | uint32(v)&0xfff<<20 | uint32(n)<<15 | uint32(d)<<7)
}

// Small reports whether v stands in an instruction: 12 bits with a sign.
func Small(v int64) bool { return fix.Fits(v, 12) }

// MovR writes d = n.
func (b *Buf) MovR(d, n Reg) { b.RRI(ADDI, d, n, 0) }

// Lui writes d = upper<<12, a number of 32 bits that is extended with its sign.
func (b *Buf) Lui(d Reg, upper uint32) { b.word(0x37 | upper<<12 | uint32(d)<<7) }

// A numberStep is an instruction of those that make a number: a lui, or an
// operation on what the steps before it made, the first one on zero.
type numberStep struct {
	op OpI // 0 for a lui
	v  int64
}

// A number is the steps that make one of 64 bits: at most a lui, an addiw, and
// three times a shift and an addi.
type number struct {
	steps [8]numberStep
	n     int
}

func (s *number) add(op OpI, v int64) {
	s.steps[s.n] = numberStep{op, v}
	s.n++
}

// low12 returns the low 12 bits of v as a number with a sign.
func low12(v int64) int64 { return v << 52 >> 52 }

// plain works out the steps for v from its upper end down: what is left of it
// without its low 12 bits is a smaller number, shifted.
func (s *number) plain(v int64) {
	if Small(v) {
		s.add(ADDI, v)
		return
	}
	if fix.Fits(v, 32) {
		s.add(0, (v+1<<11)>>12&0xfffff)
		if low := low12(v); low != 0 {
			// With 32 bits, since the lui of 0x7fffffff gives a negative number.
			s.add(ADDIW, low)
		}
		return
	}
	low := low12(v)
	rest := v - low // which may wrap around, and is then right without its sign
	shift := bits.TrailingZeros64(uint64(rest))
	rest >>= shift
	if !Small(rest) && fix.Fits(rest<<12, 32) {
		rest, shift = rest<<12, shift-12 // a lui alone makes it
	}
	s.plain(rest)
	s.add(SLLI, int64(shift))
	if low != 0 {
		s.add(ADDI, low)
	}
}

// numberOf returns the steps for v. A number with zeros at its upper end may be
// shorter as one with other bits there, which a shift to the right takes away.
func numberOf(v int64) number {
	var best number
	best.plain(v)
	if zeros := bits.LeadingZeros64(uint64(v)); best.n > 2 && zeros > 0 {
		for _, fill := range [...]int64{1<<zeros - 1, 0} {
			var s number
			if s.plain(v<<zeros | fill); s.n+1 < best.n {
				s.add(SRLI, int64(zeros))
				best = s
			}
		}
	}
	return best
}

// MovI writes d = v, all 64 bits, in one to eight instructions.
func (b *Buf) MovI(d Reg, v int64) {
	if Small(v) {
		b.RRI(ADDI, d, Zero, v)
		return
	}
	s := numberOf(v)
	from := Zero
	for _, step := range s.steps[:s.n] {
		if step.op == 0 {
			b.Lui(d, uint32(step.v))
		} else {
			b.RRI(step.op, d, from, step.v)
		}
		from = d
	}
}

// Mov32 writes d = v in two instructions, whatever v is below 1<<31 - 1<<11, which
// Patch32 changes afterwards. It returns where they are.
func (b *Buf) Mov32(d Reg, v uint32) int {
	at := len(b.Code)
	b.Lui(d, 0)
	b.RRI(ADDI, d, d, 0)
	b.Patch32(at, v)
	return at
}

// Patch32 changes the number of a Mov32 at the position.
func (b *Buf) Patch32(at int, v uint32) {
	upper, lower := fix.Split(int64(v))
	p := b.Code[at:]
	binary.LittleEndian.PutUint32(p, binary.LittleEndian.Uint32(p)&0xfff|upper)
	binary.LittleEndian.PutUint32(p[4:], binary.LittleEndian.Uint32(p[4:])&(1<<20-1)|lower<<20)
}

// A Cond is a condition of two registers: the jump on it.
type Cond uint32

// The conditions. The ones with a U compare numbers without a sign.
const (
	EQ  Cond = 0x00000063
	NE  Cond = 0x00001063
	LT  Cond = 0x00004063
	GE  Cond = 0x00005063
	LTU Cond = 0x00006063
	GEU Cond = 0x00007063
)

// Not returns the opposite condition.
func (c Cond) Not() Cond { return c ^ 1<<12 }

// Branch writes a jump to the label that is taken when the condition holds for n
// and m. It reaches 4 KB.
func (b *Buf) Branch(c Cond, n, m Reg, l Label) {
	b.toLabel(l, uint32(c)|uint32(m)<<20|uint32(n)<<15)
}

// J writes a jump to the label, which reaches 1 MB, and JFar one that reaches every
// place and changes the register that it goes through.
func (b *Buf) J(l Label) { b.toLabel(l, opcodeJump) }

// JFar is described with J.
func (b *Buf) JFar(through Reg, l Label) {
	b.toLabel(l, 0x17|uint32(through)<<7, 0x67|uint32(through)<<15)
}

// CallSym writes a call of a function, and JumpSym a jump to one, which changes t1.
func (b *Buf) CallSym(sym int32) { b.pair(0x97, 0x80e7, PairCall, sym, 0) }

// JumpSym is described with CallSym.
func (b *Buf) JumpSym(sym int32) { b.pair(0x317, 0x30067, PairCall, sym, 0) }

// CallR writes a call of the function whose address r has.
func (b *Buf) CallR(r Reg) { b.word(0xe7 | uint32(r)<<15) }

// Ret returns to the address in ra.
func (b *Buf) Ret() { b.word(0x8067) }

// Unimp writes the instruction that no processor has: the program ends with SIGILL.
func (b *Buf) Unimp() { b.word(0xc0001073) }

// Nop writes an instruction that does nothing.
func (b *Buf) Nop() { b.word(0x13) }

// AddrSym writes d = the address disp bytes behind the symbol.
func (b *Buf) AddrSym(d Reg, sym int32, disp int64) {
	b.pair(0x17|uint32(d)<<7, 0x13|uint32(d)<<15|uint32(d)<<7, PairI, sym, disp)
}

// loadOp returns the bits of a load of the width that extends to 64 bits with the
// sign or with zeros.
func loadOp(w Width, signed bool) uint32 {
	op := 0x03 | w.log()<<12
	if !signed && w != W64 {
		op |= 4 << 12
	}
	return op
}

// Load writes d = the W8, W16, W32 or W64 at base + disp, which is Small, extended
// to 64 bits with its sign or with zeros. LoadSym reads it at a symbol, and Store
// and StoreSym write the low bits of m there; StoreSym goes through a register that
// is not m.
func (b *Buf) Load(w Width, signed bool, d, base Reg, disp int64) {
	b.word(loadOp(w, signed) | uint32(disp)&0xfff<<20 | uint32(base)<<15 | uint32(d)<<7)
}

// LoadSym is described with Load.
func (b *Buf) LoadSym(w Width, signed bool, d Reg, sym int32, disp int64) {
	b.pair(0x17|uint32(d)<<7, loadOp(w, signed)|uint32(d)<<15|uint32(d)<<7, PairI, sym, disp)
}

// Store is described with Load.
func (b *Buf) Store(w Width, m, base Reg, disp int64) {
	b.word(0x23 | w.log()<<12 | storeBits(disp) | uint32(m)<<20 | uint32(base)<<15)
}

// StoreSym is described with Load.
func (b *Buf) StoreSym(w Width, m Reg, sym int32, disp int64, through Reg) {
	b.pair(0x17|uint32(through)<<7, 0x23|w.log()<<12|uint32(m)<<20|uint32(through)<<15, PairS, sym, disp)
}

// FLoad writes d = the float of W32 or W64 at base + disp, as Load does for an
// integer; FLoadSym, FStore and FStoreSym are its relatives.
func (b *Buf) FLoad(w Width, d FReg, base Reg, disp int64) {
	b.word(0x07 | w.log()<<12 | uint32(disp)&0xfff<<20 | uint32(base)<<15 | uint32(d)<<7)
}

// FLoadSym is described with FLoad.
func (b *Buf) FLoadSym(w Width, d FReg, sym int32, disp int64, through Reg) {
	b.pair(0x17|uint32(through)<<7, 0x07|w.log()<<12|uint32(through)<<15|uint32(d)<<7, PairI, sym, disp)
}

// FStore is described with FLoad.
func (b *Buf) FStore(w Width, m FReg, base Reg, disp int64) {
	b.word(0x27 | w.log()<<12 | storeBits(disp) | uint32(m)<<20 | uint32(base)<<15)
}

// FStoreSym is described with FLoad.
func (b *Buf) FStoreSym(w Width, m FReg, sym int32, disp int64, through Reg) {
	b.pair(0x17|uint32(through)<<7, 0x27|w.log()<<12|uint32(m)<<20|uint32(through)<<15, PairS, sym, disp)
}

// An AtomicOp is an operation on memory that no other thread sees in parts. Its
// result is what was there before.
type AtomicOp uint32

// The operations, each of which orders every read and write around it.
const (
	SWAP AtomicOp = 0x0e00002f
	AADD AtomicOp = 0x0600002f
	AAND AtomicOp = 0x6600002f
	AOR  AtomicOp = 0x4600002f
)

// Amo writes d = the W32 or W64 at the address in base, extended with its sign, and
// stores there what the operation makes of it and m.
func (b *Buf) Amo(op AtomicOp, w Width, d, m, base Reg) {
	b.word(uint32(op) | w.log()<<12 | uint32(m)<<20 | uint32(base)<<15 | uint32(d)<<7)
}

// Lr writes d = the W32 or W64 at the address in base, extended with its sign, and
// watches the place for the Sc behind it. The reads and writes around it stay on
// their sides of it.
func (b *Buf) Lr(w Width, d, base Reg) {
	b.word(0x1600002f | w.log()<<12 | uint32(base)<<15 | uint32(d)<<7)
}

// Sc writes m to the address in base, unless another thread was there since the Lr:
// status is 0 when it was written. No read or write before it comes behind it.
func (b *Buf) Sc(w Width, status, m, base Reg) {
	b.word(0x1a00002f | w.log()<<12 | uint32(m)<<20 | uint32(base)<<15 | uint32(status)<<7)
}

// Fence lets no access of the set behind start before those of the set before it
// have ended, for every thread.
func (b *Buf) Fence(before, behind Access) {
	b.word(0x0f | uint32(before)<<24 | uint32(behind)<<20)
}

// An FOp is an operation on floats. It rounds as the processor is set to: to the
// nearest.
type FOp uint32

// The operations on two floats, on one, and the ones whose result is an integer: 1
// when the comparison holds, and 0 otherwise, also when one of the two is NaN.
const (
	FADD  FOp = 0x00007053
	FSUB  FOp = 0x08007053
	FMUL  FOp = 0x10007053
	FDIV  FOp = 0x18007053
	FSQRT FOp = 0x58007053
	FMV   FOp = 0x20000053
	FNEG  FOp = 0x20001053
	FEQ   FOp = 0xa0002053
	FLT   FOp = 0xa0001053
	FLE   FOp = 0xa0000053
)

// double is the bit of an instruction on floats of 64 bits.
func double(w Width) uint32 { return uint32(w) >> 3 << 25 }

// FRRR writes d = n op m.
func (b *Buf) FRRR(op FOp, w Width, d, n, m FReg) {
	b.word(uint32(op) | double(w) | uint32(m)<<20 | uint32(n)<<15 | uint32(d)<<7)
}

// FRR writes d = op n, for FSQRT, FMV and FNEG.
func (b *Buf) FRR(op FOp, w Width, d, n FReg) {
	m := n
	if op == FSQRT {
		m = 0
	}
	b.FRRR(op, w, d, n, m)
}

// FCompare writes d = n op m, for FEQ, FLT and FLE.
func (b *Buf) FCompare(op FOp, w Width, d Reg, n, m FReg) { b.FRRR(op, w, FReg(d), n, m) }

// FMovFrom writes the bits of r, W32 or W64, into d.
func (b *Buf) FMovFrom(w Width, d FReg, r Reg) {
	b.word(0xf0000053 | double(w) | uint32(r)<<15 | uint32(d)<<7)
}

// FMovTo writes the bits of n into r. Those of a W32 are extended as if it had a
// sign.
func (b *Buf) FMovTo(w Width, r Reg, n FReg) {
	b.word(0xe0000053 | double(w) | uint32(n)<<15 | uint32(r)<<7)
}

// FCvt writes d = n as a float of the width to, which n does not have.
func (b *Buf) FCvt(to Width, d, n FReg) {
	op := uint32(0x42000053)
	if to == W32 {
		op = 0x40107053
	}
	b.word(op | uint32(n)<<15 | uint32(d)<<7)
}

// intBits are the bits of an instruction for an integer of W32 or W64 with a sign
// or without.
func intBits(w Width, signed bool) uint32 {
	op := uint32(w) >> 3 << 21
	if !signed {
		op |= 1 << 20
	}
	return op
}

// FToInt writes r = the float n of the width from as an integer of the width to,
// with or without a sign: without its fraction, the nearest number that r holds,
// and the largest one for NaN. One of 32 bits is extended as if it had a sign.
func (b *Buf) FToInt(to Width, signed bool, from Width, r Reg, n FReg) {
	b.word(0xc0001053 | intBits(to, signed) | double(from) | uint32(n)<<15 | uint32(r)<<7)
}

// IntToF writes d = the integer r of the width from, with or without a sign, as
// the nearest float of the width to.
func (b *Buf) IntToF(to Width, d FReg, from Width, signed bool, r Reg) {
	op := uint32(0xd0007053)
	if to == W64 && from == W32 {
		op = 0xd0000053 // every one of these has its float
	}
	b.word(op | intBits(from, signed) | double(to) | uint32(r)<<15 | uint32(d)<<7)
}
