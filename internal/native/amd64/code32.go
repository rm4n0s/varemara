package amd64

import (
	"encoding/binary"
	"math"
)

// The code of the processor's 32-bit mode, in which a boot loader hands over
// a machine: the few instructions that prepare the way to 64 bits. It has no
// REX prefix, so no registers above edi and no operands of 64 bits, its
// addresses are made of 32-bit registers, and nothing is relative to the
// instruction but a jump. Only Encode writes it.

// SetBits32 says whether Encode writes the instructions that follow for the
// 32-bit mode of the processor or, as without it, for the 64-bit one.
func (b *Buf) SetBits32(on bool) { b.bits32 = on }

// Far is the target of a jump to another segment of code: the number of the
// segment's descriptor in its table, as a distance in bytes, and the symbol.
// Only 32-bit code has such a jump.
type Far struct {
	Segment uint16
	Sym     int32
}

// String returns the operand as the assembler reads it.
func (f Far) String() string { return Imm(f.Segment).String() + ":" + Sym(f.Sym).String() }

func (f Far) arg() arg { return arg{kind: argF, v: int64(f.Segment), m: Mem{Sym: f.Sym}} }

// only64 has the instructions without operands that 32-bit code cannot have.
var only64 = map[string]bool{
	"endbr64": true,
	"cqo":     true, "syscall": true, "rep movsq": true, "rep stosq": true,
	"swapgs": true, "iretq": true, "retfq": true, "pushfq": true, "popfq": true,
}

// check32 looks at the operands of 32-bit code.
func check32(a []arg) problem {
	for i, x := range a {
		switch {
		case x.kind == argR && x.w == W64:
			return problem{i, "32-bit code has no registers of 64 bits"}
		case x.kind == argR && (x.n > uint8(RDI) || x.w == W8 && x.n > uint8(RBX)):
			return problem{i, "32-bit code has no such register"}
		case x.kind != argM:
		case x.w == W64:
			return problem{i, "32-bit code has no operands of 64 bits"}
		case x.m.Base != NoReg && x.m.Base > RDI || x.m.Index != NoReg && x.m.Index > RDI:
			return problem{i, "32-bit code has no such register"}
		}
	}
	return problem{}
}

// encode32 is encode for 32-bit code.
func (b *Buf) encode32(name string, in inst, a []arg) problem {
	if bad := check32(a); bad.msg != "" {
		return bad
	}
	shape := shapeOf(a)
	switch in.form {
	case formFixed:
		if only64[name] {
			return problem{-1, "32-bit code has no such instruction"}
		}

	case formMov:
		// The number of a symbol is its address. Between eax and an address
		// without registers there is a shorter form.
		switch {
		case shape == shapeRS && a[0].w == W32:
			b.opO(0xb8, a[0].n)
			b.abs32(int32(a[1].v), 0)
			return problem{}
		case shape == shapeRS:
			return problem{0, "an address has 32 bits"}
		case (shape == shapeRM || shape == shapeMR) && (a[0].w == 0 || a[1].w == 0 || a[0].w == a[1].w):
			op, r, m := opcode(0xa0), a[0], a[1].m
			if shape == shapeMR {
				op, r, m = 0xa2, a[1], a[0].m
			}
			if r.n == uint8(RAX) && m.Base == NoReg && m.Index == NoReg {
				b.opA(op + byWidth[r.w]&^(reg8|rm8))
				b.abs32(m.Sym, m.Disp)
				return problem{}
			}
		}

	case formUnary:
		// inc and dec of a register are one byte here, which is a REX prefix
		// in 64-bit code.
		if in.op == 0xfe && shape == shapeR && a[0].w != W8 {
			b.opO(wide[a[0].w]|0x40|opcode(in.n)<<3, a[0].n)
			return problem{}
		}

	case formPush, formPop:
		if shape == shapeI && a[0].v > math.MaxInt32 && a[0].v <= math.MaxUint32 {
			a[0].v -= 1 << 32
		}
		if shape == shapeR || shape == shapeM {
			if a[0].w == W8 {
				return problem{0, "the stack takes 32 or 16 bits"}
			}
			if a[0].w == W32 {
				a[0].w = 0 // the width of the stack
			}
		}

	case formBranch:
		switch {
		case shape == shapeF && in.op == 0xe9:
			b.Code = append(b.Code, 0xea)
			b.abs32(a[0].m.Sym, 0)
			b.Code = binary.LittleEndian.AppendUint16(b.Code, uint16(a[0].v))
			return problem{}
		case shape == shapeR || shape == shapeM:
			if a[0].w != W32 && (shape == shapeR || a[0].w != 0) {
				return problem{0, "an address has 32 bits"}
			}
			b.opRM(0xff, in.n, a[0], 0)
			return problem{}
		}

	case formAlu, formTest, formImul, formShift, formExtend, formLea, formSet, formLoad, formCount,
		formJcc, formTable, formLtr, formIn, formOut, formInt:
	default:
		return problem{-1, "the assembler has no form of the instruction for 32-bit code"}
	}
	return b.encode(in, a)
}

// abs32 writes the number v in four bytes, or leaves them to the address of
// the symbol sym plus v when there is one.
func (b *Buf) abs32(sym, v int32) {
	if sym >= 0 {
		b.Fixups = append(b.Fixups, Fixup{Offset: int32(len(b.Code)), Kind: Abs32, Sym: sym, Addend: int64(v)})
		v = 0
	}
	b.Code = binary.LittleEndian.AppendUint32(b.Code, uint32(v))
}

// opM32 is opM for 32-bit code. An address may have a symbol and registers.
func (b *Buf) opM32(op opcode, reg uint8, m Mem) {
	if pfx := byte(op >> 16); pfx != 0 {
		b.Code = append(b.Code, pfx)
	}
	if op&op0F != 0 {
		b.Code = append(b.Code, 0x0f)
	}
	b.Code = append(b.Code, byte(op))
	reg = reg & 7 << 3

	if m.Base == NoReg && m.Index == NoReg {
		b.Code = append(b.Code, reg|5)
		b.abs32(m.Sym, m.Disp)
		return
	}
	second := byte(4 << 3) // no index
	if m.Index != NoReg {
		second = byte(m.Index) << 3
		for s := m.Scale; s > 1; s >>= 1 {
			second += 1 << 6
		}
	}
	if m.Base == NoReg {
		b.Code = append(b.Code, reg|4, second|5)
		b.abs32(m.Sym, m.Disp)
		return
	}
	var mode byte
	switch {
	case m.Sym >= 0 || m.Disp < math.MinInt8 || m.Disp > math.MaxInt8:
		mode = 2 << 6
	case m.Disp != 0 || m.Base == RBP:
		mode = 1 << 6
	}
	if m.Index != NoReg || m.Base == RSP {
		b.Code = append(b.Code, mode|reg|4, second|byte(m.Base))
	} else {
		b.Code = append(b.Code, mode|reg|byte(m.Base))
	}
	switch mode {
	case 1 << 6:
		b.Code = append(b.Code, byte(m.Disp))
	case 2 << 6:
		b.abs32(m.Sym, m.Disp)
	}
}
