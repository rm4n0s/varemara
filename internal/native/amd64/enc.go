package amd64

import (
	"encoding/binary"
	"math"

	"github.com/rm4n0s/errors"
)

// FixKind says how the bytes of a Fixup are filled in.
type FixKind uint8

const (
	// Rel32 is a signed number of 32 bits: the address of the symbol, plus
	// the addend, minus the address of the four bytes themselves.
	Rel32 FixKind = iota
	// Abs64 is the address of the symbol plus the addend, in 64 bits.
	Abs64
	// Abs32 is the same in 32 bits, which the address must fit without a
	// sign. Only data of the assembler has it.
	Abs32
)

// Size returns the number of bytes that a fixup of this kind fills in.
func (k FixKind) Size() int {
	if k == Abs64 {
		return 8
	}
	return 4
}

// Fixup is a place in the code that holds zeros until the address of a
// symbol is known. Its meaning is that of a relocation of ELF, whose addend
// is the same number.
type Fixup struct {
	Offset int32 // of the first byte to fill in
	Kind   FixKind
	Branch bool  // a Rel32 of a call or a jump of 64-bit code, which an object file marks as such
	Sym    int32 // the number that the caller gave the symbol
	Addend int64
}

// Apply fills the place of f in code in, where place is the address that the
// byte at f.Offset will have and target is the address of the symbol. It
// reports false, and changes nothing, when the distance or the address does
// not fit.
func (f Fixup) Apply(code []byte, place, target uint64) bool {
	v := target + uint64(f.Addend)
	switch f.Kind {
	case Abs64:
		binary.LittleEndian.PutUint64(code[f.Offset:], v)
		return true
	case Abs32:
		if v > math.MaxUint32 {
			return false
		}
	default:
		v -= place
		if int64(v) != int64(int32(v)) {
			return false
		}
	}
	binary.LittleEndian.PutUint32(code[f.Offset:], uint32(v))
	return true
}

// Label is a place in the code of one Buf, made by NewLabel. The zero Label
// is none.
type Label int32

// labelInfo is what a Buf knows about a label. The jumps to a label that has
// no place yet are a list that lives in the code: the four bytes of each
// hold the position of the one before it, and 0 ends the list, since no jump
// has its distance at position 0.
type labelInfo struct {
	at   int32 // the position of the label, or -1
	last int32 // the position of the distance of the last waiting jump, or 0
}

// Buf collects the bytes of instructions. The zero value is ready to use.
//
// The methods that write one instruction trust their operands: a wrong one
// is a mistake of the code generator, which panics or gives a wrong
// instruction. Encode, which takes what a person wrote, checks them all.
type Buf struct {
	// Code holds the bytes so far.
	Code []byte
	// Fixups are the places that wait for the address of a symbol, in the
	// order of their offsets.
	Fixups []Fixup

	labels  []labelInfo
	waiting int // the number of labels with waiting jumps
	bits32  bool
	avx     bool   // see SetAVX
	vecLen  VecLen // see SetVecLen
	stack   depth
	track   bool       // backs is wanted
	backs   []backJump // the jumps to code in front of them
}

// Len returns the number of bytes so far, which is the position of the next
// instruction.
func (b *Buf) Len() int { return len(b.Code) }

// Reset empties the buffer and keeps its memory.
func (b *Buf) Reset() {
	b.Code = b.Code[:0]
	b.Fixups = b.Fixups[:0]
	b.labels = b.labels[:0]
	b.waiting = 0
}

// SetAVX says whether the methods from here on, and the ones for vectors that
// begin with Vec, Movmsk too, write the forms with a VEX prefix of their
// instructions. They do the same, but that the rest of the ymm register
// becomes zero, and a function that uses ymm registers is slow with the others
// between its instructions. The first operand is the destination too.
func (b *Buf) SetAVX(on bool) { b.avx, b.vecLen = on, L128 }

// SetVecLen says how long the vectors are that those methods work on when
// they write a VEX prefix (SetAVX). Without one it must be L128.
func (b *Buf) SetVecLen(l VecLen) { b.vecLen = l }

// NewLabel returns a label that has no place yet.
func (b *Buf) NewLabel() Label {
	b.labels = append(b.labels, labelInfo{at: -1})
	return Label(len(b.labels))
}

// Bind gives l the place of the next instruction, and fills in the jumps
// that were waiting for it. A label is bound once.
func (b *Buf) Bind(l Label) {
	info := &b.labels[l-1]
	if info.at >= 0 {
		panic("amd64: a label is bound twice")
	}
	at := int32(len(b.Code))
	if info.last != 0 {
		for p := info.last; p != 0; {
			field := b.Code[p : p+4]
			p2 := int32(binary.LittleEndian.Uint32(field))
			binary.LittleEndian.PutUint32(field, uint32(at-(p+4)))
			p = p2
		}
		info.last = 0
		b.waiting--
	}
	info.at = at
}

// DropLabels forgets the labels made so far, with the jumps that wait for
// them: the code that had them is gone.
func (b *Buf) DropLabels() {
	b.labels = b.labels[:0]
	b.waiting = 0
}

// FinishLabels ends the use of the labels made so far: the next NewLabel
// starts from the first number again. Every jump was filled in when its
// label was bound; FinishLabels fails with the tag UnboundLabel when a jump
// goes to a label that never was. Calling it at the end of each function
// keeps the table of labels small.
func (b *Buf) FinishLabels() error {
	if b.waiting > 0 {
		for i, info := range b.labels {
			if info.last != 0 {
				return errors.New(TagUnboundLabel, "a jump goes to a label that has no place", "label", i+1, "offset", int(info.last))
			}
		}
	}
	b.labels = b.labels[:0]
	return nil
}

// branch writes a call or a jump to a label: the opcode long with a distance
// of 32 bits, or, when the label has its place already and is near enough,
// the opcode short with one of 8 bits. A short of 0 says that there is none.
func (b *Buf) branch(long opcode, short byte, l Label) {
	info := &b.labels[l-1]
	if b.track && info.at >= 0 && short != 0 { // a call of a label has no short form
		b.backs = append(b.backs, backJump{int32(len(b.Code)), info.at})
	}
	if info.at >= 0 && short != 0 {
		if d := int(info.at) - (len(b.Code) + 2); d >= math.MinInt8 {
			b.Code = append(b.Code, short, byte(d))
			return
		}
	}
	if long&op0F != 0 {
		b.Code = append(b.Code, 0x0f)
	}
	b.Code = append(b.Code, byte(long))
	p := int32(len(b.Code))
	v := info.at - (p + 4)
	if info.at < 0 {
		v = info.last
		if v == 0 {
			b.waiting++
		}
		info.last = p
	}
	b.Code = binary.LittleEndian.AppendUint32(b.Code, uint32(v))
}

// branchSym writes a call or a jump to a symbol.
func (b *Buf) branchSym(long opcode, sym int32) {
	if long&op0F != 0 {
		b.Code = append(b.Code, 0x0f)
	}
	b.Code = append(b.Code, byte(long), 0, 0, 0, 0)
	b.Fixups = append(b.Fixups, Fixup{Offset: int32(len(b.Code) - 4), Kind: Rel32, Branch: !b.bits32, Sym: sym, Addend: -4})
}

// opcode is an opcode with everything else about the instruction that does
// not depend on the operands: the last byte of the opcode in the bits 0 to
// 7, the flags below, and the byte that stands before the instruction (66,
// F2 or F3), or 0, in the bits 16 to 23.
type opcode uint32

const (
	op0F opcode = 1 << 8  // the byte 0F stands before the opcode
	rexW opcode = 1 << 9  // the operands have 64 bits
	reg8 opcode = 1 << 10 // the reg field names a register of 8 bits
	rm8  opcode = 1 << 11 // the r/m field names a register of 8 bits
	op38 opcode = 1 << 12 // the byte 38 stands between 0F and the opcode
	op3A opcode = 1 << 13 // the byte 3A stands there

	pfx66 opcode = 0x66 << 16
	pfxF2 opcode = 0xf2 << 16
	pfxF3 opcode = 0xf3 << 16
)

// byWidth is what to add to the opcode for operands of 8 bits to have the
// one for each width.
var byWidth = [9]opcode{W8: reg8 | rm8, W16: pfx66 | 1, W32: 1, W64: rexW | 1}

// wide is the same for an instruction that has no form with 8 bits: the
// opcode stays as it is.
var wide = [9]opcode{W16: pfx66, W64: rexW}

// third returns the byte between 0F and the opcode of an instruction with
// op38 or op3A.
func third(op opcode) byte {
	if op&op38 != 0 {
		return 0x38
	}
	return 0x3a
}

// opRR writes an instruction whose r/m operand is a register.
func (b *Buf) opRR(op opcode, reg, rm uint8) {
	p := b.Code
	if pfx := byte(op >> 16); pfx != 0 {
		p = append(p, pfx)
	}
	rex := byte(op>>9)&1<<3 | reg>>3<<2 | rm>>3
	if rex != 0 || op&reg8 != 0 && reg >= 4 || op&rm8 != 0 && rm >= 4 {
		// Without the prefix the numbers 4 to 7 are ah, ch, dh and bh.
		p = append(p, 0x40|rex)
	}
	if op&op0F != 0 {
		p = append(p, 0x0f)
		if op&(op38|op3A) != 0 {
			p = append(p, third(op))
		}
	}
	b.Code = append(p, byte(op), 0xc0|reg&7<<3|rm&7)
}

// opO writes an instruction that has its register in the last three bits of
// the opcode.
func (b *Buf) opO(op opcode, reg uint8) {
	p := b.Code
	if pfx := byte(op >> 16); pfx != 0 {
		p = append(p, pfx)
	}
	rex := byte(op>>9)&1<<3 | reg>>3
	if rex != 0 || op&rm8 != 0 && reg >= 4 {
		p = append(p, 0x40|rex)
	}
	if op&op0F != 0 {
		p = append(p, 0x0f)
	}
	b.Code = append(p, byte(op)|reg&7)
}

// opM writes an instruction whose r/m operand is in memory. The caller
// writes tail more bytes after it, which a distance from the end of the
// instruction has to count.
func (b *Buf) opM(op opcode, reg uint8, m Mem, tail int) {
	if b.bits32 {
		b.opM32(op, reg, m)
		return
	}
	p := b.Code
	if pfx := byte(op >> 16); pfx != 0 {
		p = append(p, pfx)
	}
	rex := byte(op>>9)&1<<3 | reg>>3<<2
	if m.Sym < 0 {
		if m.Index != NoReg {
			rex |= byte(m.Index) >> 3 << 1
		}
		if m.Base != NoReg {
			rex |= byte(m.Base) >> 3
		}
	}
	if rex != 0 || op&reg8 != 0 && reg >= 4 {
		p = append(p, 0x40|rex)
	}
	if op&op0F != 0 {
		p = append(p, 0x0f)
		if op&(op38|op3A) != 0 {
			p = append(p, third(op))
		}
	}
	b.address(append(p, byte(op)), reg, m, tail)
}

// address writes the operand m in memory, and reg, the other operand or a
// part of the opcode, behind p, which is the code of the buffer with the
// instruction up to its opcode. The tail is that of opM.
func (b *Buf) address(p []byte, reg uint8, m Mem, tail int) {
	reg = reg & 7 << 3
	if m.Sym >= 0 {
		if m.Base != NoReg || m.Index != NoReg {
			panic("amd64: an operand has a symbol and a register")
		}
		b.Code = append(p, reg|5, 0, 0, 0, 0)
		b.Fixups = append(b.Fixups, Fixup{
			Offset: int32(len(b.Code) - 4),
			Kind:   Rel32,
			Sym:    m.Sym,
			Addend: int64(m.Disp) - 4 - int64(tail),
		})
		return
	}

	index := byte(4) // no index
	var scale byte
	if m.Index != NoReg {
		switch m.Scale {
		case 1:
		case 2:
			scale = 1 << 6
		case 4:
			scale = 2 << 6
		case 8:
			scale = 3 << 6
		default:
			panic("amd64: the scale of an index is not 1, 2, 4 or 8")
		}
		if m.Index == RSP {
			panic("amd64: rsp is used as an index")
		}
		index = byte(m.Index) & 7
	}
	if m.Base == NoReg {
		// The base 5 without a displacement in the mode means none, and a
		// displacement of 32 bits. Without the second byte the same code
		// means an address relative to the instruction.
		p = append(p, reg|4, scale|index<<3|5)
		b.Code = binary.LittleEndian.AppendUint32(p, uint32(m.Disp))
		return
	}
	base := byte(m.Base) & 7
	var mode byte
	switch {
	case m.Disp == 0 && base != 5: // rbp and r13 always have a displacement
	case m.Disp == int32(int8(m.Disp)):
		mode = 1 << 6
	default:
		mode = 2 << 6
	}
	if m.Index != NoReg || base == 4 { // rsp and r12 need the second byte
		p = append(p, mode|reg|4, scale|index<<3|base)
	} else {
		p = append(p, mode|reg|base)
	}
	switch mode {
	case 1 << 6:
		p = append(p, byte(m.Disp))
	case 2 << 6:
		p = binary.LittleEndian.AppendUint32(p, uint32(m.Disp))
	}
	b.Code = p
}

// immSize returns the number of bytes of a number in an instruction with
// operands of the width w: there is no number of 64 bits but in a mov.
func immSize(w Width) int {
	if w == W64 {
		return 4
	}
	return int(w)
}

// imm writes the number v in immSize(w) bytes.
func (b *Buf) imm(w Width, v int32) {
	switch w {
	case W8:
		b.Code = append(b.Code, byte(v))
	case W16:
		b.Code = append(b.Code, byte(v), byte(v>>8))
	default:
		b.Code = binary.LittleEndian.AppendUint32(b.Code, uint32(v))
	}
}

// TagUnboundLabel is the tag of the error that FinishLabels returns when a
// jump goes to a label that was never bound.
const TagUnboundLabel = "UnboundLabel"
