package amd64

// VecLen is the length of the vectors that an instruction with a VEX prefix
// works on. One without the prefix works on 128 bits.
type VecLen uint8

// The lengths.
const (
	L128 VecLen = iota
	L256
)

// The VEX prefix, which AVX and AVX2 bring, says in two or three bytes what
// 66, F2, F3, REX, 0F, 0F38 and 0F3A say before the other instructions, and
// two things more: the length of the vectors, and one more register, so that
// the result need not replace an operand. An instruction on 128 bits makes
// the upper half of its ymm register zero when it has the prefix, and leaves
// it when it has not.

// vex writes the prefix behind p. The bits 2, 1 and 0 of rxb are the fourth
// bits of the registers in the reg field, the index, and the r/m field or
// the base, as in a REX prefix. v is the register that the prefix holds, or
// 0 for none, which is the same to the processor. The prefix has two bytes
// when the opcode stands behind 0F alone, has no rexW, and neither the index
// nor the last register is above 7.
func vex(p []byte, op opcode, l VecLen, rxb byte, v uint8) []byte {
	last := (v^15)<<3 | byte(l)<<2
	switch op & (0xff << 16) {
	case pfx66:
		last |= 1
	case pfxF3:
		last |= 2
	case pfxF2:
		last |= 3
	}
	rxb ^= 7
	if rxb&3 == 3 && op&(op38|op3A|rexW) == 0 {
		return append(p, 0xc5, rxb>>2<<7|last)
	}
	second := rxb << 5
	switch {
	case op&op38 != 0:
		second |= 2
	case op&op3A != 0:
		second |= 3
	default:
		second |= 1
	}
	return append(p, 0xc4, second, byte(op>>9)&1<<7|last)
}

// vexRR writes an instruction with a VEX prefix whose r/m operand is a
// register.
func (b *Buf) vexRR(op opcode, l VecLen, reg, v, rm uint8) {
	p := vex(b.Code, op, l, reg>>3<<2|rm>>3, v)
	b.Code = append(p, byte(op), 0xc0|reg&7<<3|rm&7)
}

// vexM writes one whose r/m operand is in memory. The tail is that of opM.
func (b *Buf) vexM(op opcode, l VecLen, reg, v uint8, m Mem, tail int) {
	rxb := reg >> 3 << 2
	if m.Sym < 0 {
		if m.Index != NoReg {
			rxb |= byte(m.Index) >> 3 << 1
		}
		if m.Base != NoReg {
			rxb |= byte(m.Base) >> 3
		}
	}
	b.address(append(vex(b.Code, op, l, rxb, v), byte(op)), reg, m, tail)
}
