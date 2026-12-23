package amd64

import (
	"encoding/binary"
	"math"
)

// Cond is a condition of a jump, a SETcc or a CMOVcc: the number that the
// processor gives it.
type Cond uint8

// The conditions. B, AE, BE and A compare numbers without a sign and the
// results of the float comparisons; L, GE, LE and G numbers with a sign.
const (
	CondO Cond = iota
	CondNO
	CondB
	CondAE
	CondE
	CondNE
	CondBE
	CondA
	CondS
	CondNS
	CondP
	CondNP
	CondL
	CondGE
	CondLE
	CondG
)

// Not returns the opposite condition.
func (c Cond) Not() Cond { return c ^ 1 }

// ALU is one of the eight operations that share their encodings.
type ALU uint8

// The operations of AluRR and its relatives.
const (
	ADD ALU = iota
	OR
	ADC
	SBB
	AND
	SUB
	XOR
	CMP
)

// Shift is a shift or a rotation.
type Shift uint8

// The operations of ShiftI and ShiftCL.
const (
	ROL Shift = 0
	ROR Shift = 1
	SHL Shift = 4
	SHR Shift = 5
	SAR Shift = 7
)

// SSEOp is an operation on two floats in xmm registers.
type SSEOp uint8

// The operations of SSE and SSEM: the last bytes of their opcodes.
const (
	SSESqrt SSEOp = 0x51
	SSEAdd  SSEOp = 0x58
	SSEMul  SSEOp = 0x59
	SSESub  SSEOp = 0x5c
	SSEDiv  SSEOp = 0x5e
)

// --- moves ---

// MovRR copies the register src to dst. With W32 the upper half of dst
// becomes zero; with W8 and W16 the rest of it stays.
func (b *Buf) MovRR(w Width, dst, src Reg) { b.opRR(0x88+byWidth[w], uint8(src), uint8(dst)) }

// MovRM loads dst from memory. The rest of dst is as with MovRR.
func (b *Buf) MovRM(w Width, dst Reg, m Mem) { b.opM(0x8a+byWidth[w], uint8(dst), m, 0) }

// MovMR stores src in memory.
func (b *Buf) MovMR(w Width, m Mem, src Reg) { b.opM(0x88+byWidth[w], uint8(src), m, 0) }

// MovRI gives the whole of dst the value v, with the shortest mov that does.
// It does not change the flags.
func (b *Buf) MovRI(dst Reg, v int64) {
	if v >= 0 && v <= math.MaxUint32 {
		b.movRI(W32, uint8(dst), v)
		return
	}
	b.movRI(W64, uint8(dst), v)
}

// movRI writes the mov of a number with operands of the width w. A number of
// 64 bits that is not one of 32 with its sign needs eight bytes.
func (b *Buf) movRI(w Width, dst uint8, v int64) {
	switch {
	case w == W8:
		b.opO(0xb0|rm8, dst)
		b.Code = append(b.Code, byte(v))
	case w != W64:
		b.opO(0xb8+wide[w], dst)
		b.imm(w, int32(v))
	case v == int64(int32(v)):
		b.opRR(0xc7|rexW, 0, dst)
		b.imm(W32, int32(v))
	default:
		b.movAbs(dst, v)
	}
}

// movAbs writes the mov with a number of eight bytes.
func (b *Buf) movAbs(dst uint8, v int64) {
	b.opO(0xb8|rexW, dst)
	b.Code = binary.LittleEndian.AppendUint64(b.Code, uint64(v))
}

// MovSym gives dst the address of the symbol sym plus addend, as a number of
// 64 bits in the instruction.
func (b *Buf) MovSym(dst Reg, sym int32, addend int64) {
	b.movAbs(uint8(dst), 0)
	b.Fixups = append(b.Fixups, Fixup{Offset: int32(len(b.Code) - 8), Kind: Abs64, Sym: sym, Addend: addend})
}

// MovMI stores v in memory. With W64 its sign fills the upper half.
func (b *Buf) MovMI(w Width, m Mem, v int32) {
	b.opM(0xc6+byWidth[w]&^reg8, 0, m, immSize(w))
	b.imm(w, v)
}

// MovZX copies the w bits of src to dst and fills the rest of its 64 bits
// with zeros.
func (b *Buf) MovZX(w Width, dst, src Reg) {
	if w >= W32 {
		b.MovRR(w, dst, src)
		return
	}
	b.opRR(extend(0xb6, W32, w), uint8(dst), uint8(src))
}

// MovZXM is MovZX from memory.
func (b *Buf) MovZXM(w Width, dst Reg, m Mem) {
	if w >= W32 {
		b.MovRM(w, dst, m)
		return
	}
	b.opM(extend(0xb6, W32, w), uint8(dst), m, 0)
}

// MovSX copies the w bits of src to dst and fills the rest of its 64 bits
// with the sign.
func (b *Buf) MovSX(w Width, dst, src Reg) {
	switch w {
	case W64:
		b.MovRR(w, dst, src)
	case W32:
		b.opRR(0x63|rexW, uint8(dst), uint8(src))
	default:
		b.opRR(extend(0xbe, W64, w), uint8(dst), uint8(src))
	}
}

// MovSXM is MovSX from memory.
func (b *Buf) MovSXM(w Width, dst Reg, m Mem) {
	switch w {
	case W64:
		b.MovRM(w, dst, m)
	case W32:
		b.opM(0x63|rexW, uint8(dst), m, 0)
	default:
		b.opM(extend(0xbe, W64, w), uint8(dst), m, 0)
	}
}

// extend returns the opcode of a movzx or movsx from 8 or 16 bits to the
// width to, where op is the one from 8 bits.
func extend(op opcode, to, from Width) opcode {
	if from == W8 {
		return op | op0F | rm8 | wide[to]
	}
	return op | 1 | op0F | wide[to]
}

// Lea gives dst the address of m.
func (b *Buf) Lea(dst Reg, m Mem) { b.opM(0x8d|rexW, uint8(dst), m, 0) }

// Cmov copies src to dst when the condition holds. With W32 the upper half
// of dst becomes zero in both cases. There is no form with W8.
func (b *Buf) Cmov(c Cond, w Width, dst, src Reg) {
	b.opRR(0x40|op0F|opcode(c)|wide[w], uint8(dst), uint8(src))
}

// SetCC sets the low 8 bits of r to 1 when the condition holds, else to 0.
func (b *Buf) SetCC(c Cond, r Reg) { b.opRR(0x90|op0F|rm8|opcode(c), 0, uint8(r)) }

// SetCCM is SetCC for a byte in memory.
func (b *Buf) SetCCM(c Cond, m Mem) { b.opM(0x90|op0F|opcode(c), 0, m, 0) }

// Push puts the 64 bits of r on the stack.
func (b *Buf) Push(r Reg) {
	b.opO(0x50, uint8(r))
	b.stack.push(wordSize)
}

// Pop takes the 64 bits of r from the stack.
func (b *Buf) Pop(r Reg) {
	b.opO(0x58, uint8(r))
	b.stack.now -= wordSize
}

// PushM puts 64 bits of memory on the stack.
func (b *Buf) PushM(m Mem) {
	b.opM(0xff, 6, m, 0)
	b.stack.push(wordSize)
}

// PushI puts v on the stack, as 64 bits with its sign.
func (b *Buf) PushI(v int32) {
	b.stack.push(wordSize)
	if v == int32(int8(v)) {
		b.Code = append(b.Code, 0x6a, byte(v))
		return
	}
	b.Code = append(b.Code, 0x68)
	b.imm(W32, v)
}

// --- integers ---

// AluRR does dst = dst op src, or sets the flags alone for CMP.
func (b *Buf) AluRR(op ALU, w Width, dst, src Reg) {
	b.opRR(opcode(op)<<3+byWidth[w], uint8(src), uint8(dst))
}

// AluRM does dst = dst op memory.
func (b *Buf) AluRM(op ALU, w Width, dst Reg, m Mem) {
	b.opM(opcode(op)<<3+2+byWidth[w], uint8(dst), m, 0)
}

// AluMR does memory = memory op src.
func (b *Buf) AluMR(op ALU, w Width, m Mem, src Reg) {
	b.opM(opcode(op)<<3+byWidth[w], uint8(src), m, 0)
}

// AluRI does dst = dst op v. With W64 the sign of v fills the upper half.
func (b *Buf) AluRI(op ALU, w Width, dst Reg, v int32) {
	v = narrow(w, v)
	switch {
	case w != W8 && v == int32(int8(v)):
		b.opRR(0x83|wide[w], uint8(op), uint8(dst))
		w = W8
	case dst == RAX:
		// A shorter form that only al, ax, eax and rax have.
		b.opA(opcode(op)<<3 + 4 + byWidth[w])
	default:
		b.opRR(0x80+byWidth[w]&^reg8, uint8(op), uint8(dst))
	}
	b.imm(w, v)
}

// AluMI does memory = memory op v.
func (b *Buf) AluMI(op ALU, w Width, m Mem, v int32) {
	v = narrow(w, v)
	if w != W8 && v == int32(int8(v)) {
		b.opM(0x83|wide[w], uint8(op), m, 1)
		w = W8
	} else {
		b.opM(0x80+byWidth[w]&^reg8, uint8(op), m, immSize(w))
	}
	b.imm(w, v)
}

// narrow returns the number with a sign that the low w bits of v are, so
// that 0xffff with 16 bits is found to be -1, which has a short form.
func narrow(w Width, v int32) int32 {
	switch w {
	case W8:
		return int32(int8(v))
	case W16:
		return int32(int16(v))
	}
	return v
}

// opA writes the opcode of an instruction that works on rax without naming
// it.
func (b *Buf) opA(op opcode) {
	if pfx := byte(op >> 16); pfx != 0 {
		b.Code = append(b.Code, pfx)
	}
	if op&rexW != 0 {
		b.Code = append(b.Code, 0x48)
	}
	b.Code = append(b.Code, byte(op))
}

// TestRR sets the flags as x and y.
func (b *Buf) TestRR(w Width, x, y Reg) { b.opRR(0x84+byWidth[w], uint8(y), uint8(x)) }

// TestRI sets the flags as x and v.
func (b *Buf) TestRI(w Width, x Reg, v int32) {
	if x == RAX {
		b.opA(0xa8 + byWidth[w])
	} else {
		b.opRR(0xf6+byWidth[w]&^reg8, 0, uint8(x))
	}
	b.imm(w, v)
}

// unary writes an instruction with one operand in a register; digit stands
// in the reg field.
func (b *Buf) unary(op opcode, digit uint8, w Width, r Reg) {
	b.opRR(op+byWidth[w]&^reg8, digit, uint8(r))
}

// Neg does r = -r.
func (b *Buf) Neg(w Width, r Reg) { b.unary(0xf6, 3, w, r) }

// Not does r = ^r.
func (b *Buf) Not(w Width, r Reg) { b.unary(0xf6, 2, w, r) }

// Inc does r = r + 1 and leaves the carry flag as it is.
func (b *Buf) Inc(w Width, r Reg) { b.unary(0xfe, 0, w, r) }

// Dec does r = r - 1 and leaves the carry flag as it is.
func (b *Buf) Dec(w Width, r Reg) { b.unary(0xfe, 1, w, r) }

// Mul multiplies rax by r without a sign: the result is in rdx and rax, or
// in ax with W8.
func (b *Buf) Mul(w Width, r Reg) { b.unary(0xf6, 4, w, r) }

// Imul1 multiplies rax by r with a sign: the result is in rdx and rax, or in
// ax with W8.
func (b *Buf) Imul1(w Width, r Reg) { b.unary(0xf6, 5, w, r) }

// Div divides rdx and rax by r without a sign: the quotient is in rax and
// the remainder in rdx. With W8 they are ax, al and ah.
func (b *Buf) Div(w Width, r Reg) { b.unary(0xf6, 6, w, r) }

// Idiv is Div with a sign.
func (b *Buf) Idiv(w Width, r Reg) { b.unary(0xf6, 7, w, r) }

// ImulRR does dst = dst * src. There is no form with W8.
func (b *Buf) ImulRR(w Width, dst, src Reg) {
	b.opRR(0xaf|op0F|wide[w], uint8(dst), uint8(src))
}

// ImulRM does dst = dst * memory.
func (b *Buf) ImulRM(w Width, dst Reg, m Mem) { b.opM(0xaf|op0F|wide[w], uint8(dst), m, 0) }

// ImulRRI does dst = src * v.
func (b *Buf) ImulRRI(w Width, dst, src Reg, v int32) {
	v = narrow(w, v)
	if v == int32(int8(v)) {
		b.opRR(0x6b|wide[w], uint8(dst), uint8(src))
		b.imm(W8, v)
		return
	}
	b.opRR(0x69|wide[w], uint8(dst), uint8(src))
	b.imm(w, v)
}

// imulRMI does dst = memory * v.
func (b *Buf) imulRMI(w Width, dst Reg, m Mem, v int32) {
	v = narrow(w, v)
	if v == int32(int8(v)) {
		b.opM(0x6b|wide[w], uint8(dst), m, 1)
		b.imm(W8, v)
		return
	}
	b.opM(0x69|wide[w], uint8(dst), m, immSize(w))
	b.imm(w, v)
}

// Cdq fills edx with the sign of eax.
func (b *Buf) Cdq() { b.Code = append(b.Code, 0x99) }

// Cqo fills rdx with the sign of rax.
func (b *Buf) Cqo() { b.Code = append(b.Code, 0x48, 0x99) }

// ShiftI shifts r by n. The processor takes n modulo 64, or modulo 32 for
// the narrower widths.
func (b *Buf) ShiftI(op Shift, w Width, r Reg, n uint8) {
	if n == 1 {
		b.unary(0xd0, uint8(op), w, r)
		return
	}
	b.unary(0xc0, uint8(op), w, r)
	b.Code = append(b.Code, n)
}

// ShiftCL shifts r by the number in cl, which is taken as by ShiftI.
func (b *Buf) ShiftCL(op Shift, w Width, r Reg) { b.unary(0xd2, uint8(op), w, r) }

// Bsf gives dst the position of the lowest bit of src that is set. When
// there is none, the zero flag is set and dst has no defined value. There is
// no form with W8.
func (b *Buf) Bsf(w Width, dst, src Reg) { b.opRR(0xbc|op0F|wide[w], uint8(dst), uint8(src)) }

// Bsr is Bsf for the highest bit.
func (b *Buf) Bsr(w Width, dst, src Reg) { b.opRR(0xbd|op0F|wide[w], uint8(dst), uint8(src)) }

// count returns the opcode of an instruction that counts bits, for the width
// w. The byte F3 is a part of the opcode, so the one for 16 bits stands
// before it, and is written here.
func (b *Buf) count(op opcode, w Width) opcode {
	if w == W16 {
		b.Code = append(b.Code, 0x66)
		return op | pfxF3
	}
	return op | pfxF3 | wide[w]
}

// Popcnt gives dst the number of the bits of src that are set. It is an
// instruction of SSE4.2, and has no form with W8, like the next two.
func (b *Buf) Popcnt(w Width, dst, src Reg) {
	b.opRR(b.count(0xb8|op0F, w), uint8(dst), uint8(src))
}

// Tzcnt gives dst the number of zeros below the lowest bit of src that is
// set, and the width in bits when there is none. A processor without BMI1
// does Bsf instead.
func (b *Buf) Tzcnt(w Width, dst, src Reg) {
	b.opRR(b.count(0xbc|op0F, w), uint8(dst), uint8(src))
}

// Lzcnt is Tzcnt for the zeros above the highest bit. A processor without
// the instruction does Bsr instead, whose result is another number.
func (b *Buf) Lzcnt(w Width, dst, src Reg) {
	b.opRR(b.count(0xbd|op0F, w), uint8(dst), uint8(src))
}

// --- calls and jumps ---

// Jmp jumps to a label.
func (b *Buf) Jmp(l Label) { b.branch(0xe9, 0xeb, l) }

// Jcc jumps to a label when the condition holds.
func (b *Buf) Jcc(c Cond, l Label) { b.branch(0x80|op0F|opcode(c), 0x70|byte(c), l) }

// CallLabel calls the code at a label.
func (b *Buf) CallLabel(l Label) { b.branch(0xe8, 0, l) }

// CallSym calls the function sym.
func (b *Buf) CallSym(sym int32) { b.branchSym(0xe8, sym) }

// JmpSym jumps to the function sym.
func (b *Buf) JmpSym(sym int32) { b.branchSym(0xe9, sym) }

// CallR calls the function whose address is in r.
func (b *Buf) CallR(r Reg) { b.opRR(0xff, 2, uint8(r)) }

// CallM calls the function whose address is in memory.
func (b *Buf) CallM(m Mem) { b.opM(0xff, 2, m, 0) }

// JmpR jumps to the address in r.
func (b *Buf) JmpR(r Reg) { b.opRR(0xff, 4, uint8(r)) }

// Ret returns from a function.
func (b *Buf) Ret() { b.Code = append(b.Code, 0xc3) }

// Leave does mov rsp, rbp and pop rbp.
func (b *Buf) Leave() { b.Code = append(b.Code, 0xc9) }

// Syscall calls the kernel. It destroys rcx and r11.
func (b *Buf) Syscall() { b.Code = append(b.Code, 0x0f, 0x05) }

// Int3 is a breakpoint.
func (b *Buf) Int3() { b.Code = append(b.Code, 0xcc) }

// Ud2 is an instruction that the processor refuses.
func (b *Buf) Ud2() { b.Code = append(b.Code, 0x0f, 0x0b) }

// Nop writes n bytes that do nothing, each of them an instruction.
func (b *Buf) Nop(n int) {
	for ; n > 0; n-- {
		b.Code = append(b.Code, 0x90)
	}
}

// --- several threads ---

// Xchg exchanges r and memory, at once for every other processor.
func (b *Buf) Xchg(w Width, m Mem, r Reg) { b.opM(0x86+byWidth[w], uint8(r), m, 0) }

// lock puts the prefix that makes an instruction happen at once for every
// other processor before the last one, which starts at the position at. GNU
// as writes it behind the prefix for 16 bits.
func (b *Buf) lock(at int) {
	if b.Code[at] == 0x66 {
		at++
	}
	b.Code = append(b.Code, 0)
	copy(b.Code[at+1:], b.Code[at:])
	b.Code[at] = 0xf0
	if n := len(b.Fixups); n > 0 && int(b.Fixups[n-1].Offset) >= at {
		b.Fixups[n-1].Offset++
	}
}

// LockXadd adds r to memory and gives r what was there before, at once for
// every other processor.
func (b *Buf) LockXadd(w Width, m Mem, r Reg) {
	at := len(b.Code)
	b.opM(0xc0|op0F+byWidth[w], uint8(r), m, 0)
	b.lock(at)
}

// LockCmpxchg compares rax with memory: when they are equal it stores r
// there and sets the zero flag, else it loads memory into rax, at once for
// every other processor.
func (b *Buf) LockCmpxchg(w Width, m Mem, r Reg) {
	at := len(b.Code)
	b.opM(0xb0|op0F+byWidth[w], uint8(r), m, 0)
	b.lock(at)
}

// LockAlu is AluMR at once for every other processor. CMP has no such form.
func (b *Buf) LockAlu(op ALU, w Width, m Mem, r Reg) {
	at := len(b.Code)
	b.AluMR(op, w, m, r)
	b.lock(at)
}

// Mfence lets no load or store pass it in either direction.
func (b *Buf) Mfence() { b.Code = append(b.Code, 0x0f, 0xae, 0xf0) }

// Pause tells the processor that the program waits in a loop.
func (b *Buf) Pause() { b.Code = append(b.Code, 0xf3, 0x90) }

// --- blocks of memory ---

// RepMovsb copies rcx bytes from rsi to rdi.
func (b *Buf) RepMovsb() { b.Code = append(b.Code, 0xf3, 0xa4) }

// RepMovsq copies rcx times 8 bytes from rsi to rdi.
func (b *Buf) RepMovsq() { b.Code = append(b.Code, 0xf3, 0x48, 0xa5) }

// RepStosb stores al in rcx bytes from rdi on.
func (b *Buf) RepStosb() { b.Code = append(b.Code, 0xf3, 0xaa) }

// RepStosq stores rax rcx times from rdi on.
func (b *Buf) RepStosq() { b.Code = append(b.Code, 0xf3, 0x48, 0xab) }

// --- floats ---

// scalar is what to add to an opcode for a float32 (W32) and a float64
// (W64) in the low part of an xmm register.
var scalar = [9]opcode{W32: op0F | pfxF3, W64: op0F | pfxF2}

// packed is the same for the instructions that work on the whole register or
// compare.
var packed = [9]opcode{W32: op0F, W64: op0F | pfx66}

// MovXX copies the whole of src to dst (movaps).
func (b *Buf) MovXX(dst, src XReg) {
	b.written |= 1 << dst
	if b.avx {
		b.VexMov(L128, dst, src)
		return
	}
	b.opRR(0x28|op0F, uint8(dst), uint8(src))
}

// MovXM loads a float and makes the rest of dst zero.
func (b *Buf) MovXM(w Width, dst XReg, m Mem) {
	b.written |= 1 << dst
	if b.avx {
		b.vexM(0x10|scalar[w], L128, uint8(dst), 0, m, 0)
		return
	}
	b.opM(0x10|scalar[w], uint8(dst), m, 0)
}

// MovMX stores the float in the low part of src.
func (b *Buf) MovMX(w Width, m Mem, src XReg) {
	if b.avx {
		b.vexM(0x11|scalar[w], L128, uint8(src), 0, m, 0)
		return
	}
	b.opM(0x11|scalar[w], uint8(src), m, 0)
}

// MovupsXM loads 16 bytes from any address.
func (b *Buf) MovupsXM(dst XReg, m Mem) {
	b.written |= 1 << dst
	if b.avx {
		b.VexXM(MOVUPS, L128, dst, m)
		return
	}
	b.opM(0x10|op0F, uint8(dst), m, 0)
}

// MovupsMX stores 16 bytes at any address.
func (b *Buf) MovupsMX(m Mem, src XReg) {
	if b.avx {
		b.VexMX(MOVUPS, L128, m, src)
		return
	}
	b.opM(0x11|op0F, uint8(src), m, 0)
}

// MovdXR copies the 32 or 64 bits of src to the low part of dst and makes
// the rest of it zero.
func (b *Buf) MovdXR(w Width, dst XReg, src Reg) {
	b.written |= 1 << dst
	if b.avx {
		b.VexMovdXR(w, dst, src)
		return
	}
	b.opRR(0x6e|op0F|pfx66|wide[w], uint8(dst), uint8(src))
}

// MovdRX copies the low 32 or 64 bits of src to dst. With W32 the upper half
// of dst becomes zero.
func (b *Buf) MovdRX(w Width, dst Reg, src XReg) {
	if b.avx {
		b.VexMovdRX(w, dst, src)
		return
	}
	b.opRR(0x7e|op0F|pfx66|wide[w], uint8(src), uint8(dst))
}

// SSE does dst = dst op src, and dst = the root of src for SSESqrt.
func (b *Buf) SSE(op SSEOp, w Width, dst, src XReg) {
	b.written |= 1 << dst
	if b.avx {
		b.vexRR(opcode(op)|scalar[w], L128, uint8(dst), uint8(dst), uint8(src))
		return
	}
	b.opRR(opcode(op)|scalar[w], uint8(dst), uint8(src))
}

// SSEM is SSE with the second operand in memory.
func (b *Buf) SSEM(op SSEOp, w Width, dst XReg, m Mem) {
	b.written |= 1 << dst
	if b.avx {
		b.vexM(opcode(op)|scalar[w], L128, uint8(dst), uint8(dst), m, 0)
		return
	}
	b.opM(opcode(op)|scalar[w], uint8(dst), m, 0)
}

// Ucomi compares x with y and sets the flags as a comparison of numbers
// without a sign does (CondB, CondA, CondE); CondP holds when one of them is
// not a number, and then CondB and CondE hold too.
func (b *Buf) Ucomi(w Width, x, y XReg) {
	if b.avx {
		b.vexRR(0x2e|packed[w], L128, uint8(x), 0, uint8(y))
		return
	}
	b.opRR(0x2e|packed[w], uint8(x), uint8(y))
}

// CvtIntFloat converts the integer of the width iw (W32 or W64, with a sign)
// in src to a float of the width w.
func (b *Buf) CvtIntFloat(w Width, dst XReg, iw Width, src Reg) {
	b.written |= 1 << dst
	if b.avx {
		b.VexCvtIntFloat(w, dst, dst, iw, src)
		return
	}
	b.opRR(0x2a|scalar[w]|wide[iw], uint8(dst), uint8(src))
}

// CvtFloatInt converts the float of the width w in src to an integer of the
// width iw (W32 or W64, with a sign), cutting off what is behind the point.
// A number that does not fit gives the integer with only its top bit set.
func (b *Buf) CvtFloatInt(w, iw Width, dst Reg, src XReg) {
	if b.avx {
		b.VexCvtFloatInt(w, iw, dst, src)
		return
	}
	b.opRR(0x2c|scalar[w]|wide[iw], uint8(dst), uint8(src))
}

// CvtFloat converts the float in src, which has the other width, to one of
// the width to.
func (b *Buf) CvtFloat(to Width, dst, src XReg) {
	b.written |= 1 << dst
	if b.avx {
		b.vexRR(0x5a|scalar[W32+W64-to], L128, uint8(dst), uint8(src), uint8(src))
		return
	}
	b.opRR(0x5a|scalar[W32+W64-to], uint8(dst), uint8(src))
}

// XorX does dst = dst ^ src on all 128 bits (xorps).
func (b *Buf) XorX(dst, src XReg) {
	b.written |= 1 << dst
	if b.avx {
		b.VexXXX(XORPS, L128, dst, dst, src)
		return
	}
	b.opRR(0x57|op0F, uint8(dst), uint8(src))
}

// XorpsM does dst = dst ^ memory on all 128 bits. The address is a multiple
// of 16.
func (b *Buf) XorpsM(dst XReg, m Mem) {
	b.written |= 1 << dst
	if b.avx {
		b.VexXXM(XORPS, L128, dst, dst, m)
		return
	}
	b.opM(0x57|op0F, uint8(dst), m, 0)
}

// AndX does dst = dst & src on all 128 bits (andps).
func (b *Buf) AndX(dst, src XReg) {
	b.written |= 1 << dst
	if b.avx {
		b.VexXXX(ANDPS, L128, dst, dst, src)
		return
	}
	b.opRR(0x54|op0F, uint8(dst), uint8(src))
}
