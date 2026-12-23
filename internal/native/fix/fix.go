// Package fix has the places in machine code and in data that wait for the address
// of a symbol, for every processor of the native backend (SPEC §16.4): the encoders
// make them, the assembler and the linker pass them on, and Apply fills them in.
package fix

import (
	"encoding/binary"
	"math"
)

// Kind says how the bits of a Fixup are filled in. Each is a relocation of the ELF
// supplement of its processor.
type Kind uint8

const (
	// Rel32 is a signed number of 32 bits: the address of the symbol, plus
	// the addend, minus the address of the four bytes themselves. Only x86-64
	// has it.
	Rel32 Kind = iota
	// Abs64 is the address of the symbol plus the addend, in 64 bits.
	Abs64
	// Abs32 is the same in 32 bits, which the address must fit without a
	// sign. Only data of the assembler has it.
	Abs32

	// Call26 is the distance of a bl of arm64 in instructions, in its low 26
	// bits. It reaches 128 MB.
	Call26
	// Jump26 is the same of a b.
	Jump26
	// Page21 is the distance of an adrp in pages of 4096 bytes: 21 bits, of
	// which the two low ones stand in the bits 29 and 30. It reaches 4 GB.
	Page21
	// Add12 is the low 12 bits of the address, in the number of an add.
	Add12
	// Mem8 is the low 12 bits of the address in a load or a store of 8 bits.
	Mem8
	// Mem16 is the same for 16 bits: the address is a multiple of the size.
	Mem16
	// Mem32 is the same for 32 bits.
	Mem32
	// Mem64 is the same for 64 bits.
	Mem64
	// Mem128 is the same for 128 bits.
	Mem128

	// PairCall is the distance of an auipc and a jalr of RISC-V behind it, which
	// call a function or jump to it. The first instruction adds the upper 20 bits
	// of the distance, from its own address, and the second the lower 12, which
	// have a sign. The two reach 2 GB.
	PairCall
	// PairI is the same of an auipc and an instruction with its number where a
	// load and an addi have it.
	PairI
	// PairS is the same with the number where a store has it.
	PairS
)

// Size returns the number of bytes that a fixup of this kind changes.
func (k Kind) Size() int {
	switch k {
	case Abs64, PairCall, PairI, PairS:
		return 8
	}
	return 4
}

// Relative reports whether the kind is a distance that is known without the address
// of the section, when the symbol is in the same one.
func (k Kind) Relative() bool { return k == Rel32 || k == PairCall || k == PairI || k == PairS }

// Fixup is a place in the code that holds zeros until the address of a
// symbol is known. Its meaning is that of a relocation of ELF, whose addend
// is the same number.
type Fixup struct {
	Offset int32 // of the first byte to fill in, or of the instruction
	Kind   Kind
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
	at := code[f.Offset:]
	switch f.Kind {
	case Abs64:
		binary.LittleEndian.PutUint64(at, v)
		return true
	case Abs32:
		if v > math.MaxUint32 {
			return false
		}
		binary.LittleEndian.PutUint32(at, uint32(v))
		return true
	case Rel32:
		v -= place
		if int64(v) != int64(int32(v)) {
			return false
		}
		binary.LittleEndian.PutUint32(at, uint32(v))
		return true
	case PairCall, PairI, PairS:
		d := int64(v - place)
		upper, lower := Split(d)
		if !Fits(d+1<<11, 32) {
			return false
		}
		second := lower << 20
		if f.Kind == PairS {
			second = lower>>5<<25 | lower&31<<7
		}
		binary.LittleEndian.PutUint32(at, binary.LittleEndian.Uint32(at)|upper)
		binary.LittleEndian.PutUint32(at[4:], binary.LittleEndian.Uint32(at[4:])|second)
		return true
	}
	bits, ok := f.bits(v, place)
	if ok {
		binary.LittleEndian.PutUint32(at, binary.LittleEndian.Uint32(at)|bits)
	}
	return ok
}

// bits returns the bits of an instruction of arm64 for the address v.
func (f Fixup) bits(v, place uint64) (uint32, bool) {
	switch f.Kind {
	case Call26, Jump26:
		d := int64(v - place)
		return uint32(d>>2) & (1<<26 - 1), d&3 == 0 && Fits(d>>2, 26)
	case Page21:
		d := int64(v>>12) - int64(place>>12)
		return AdrBits(d), Fits(d, 21)
	case Add12:
		return uint32(v) & 0xfff << 10, true
	}
	scale := uint32(f.Kind - Mem8)
	low := uint32(v) & 0xfff
	return low >> scale << 10, low&(1<<scale-1) == 0
}

// Fits reports whether v is a number of that many bits with a sign.
func Fits(v int64, bits uint) bool { return v >= -1<<(bits-1) && v < 1<<(bits-1) }

// AdrBits returns the 21 bits of the distance of an adr or an adrp of arm64 in
// their places.
func AdrBits(d int64) uint32 { return uint32(d)&3<<29 | uint32(d>>2)&(1<<19-1)<<5 }

// Split returns the distance d as a pair of instructions of RISC-V has it: the bits
// of the auipc in their places, and the 12 bits of the instruction behind it. Those
// have a sign, so the first number is one more when they are negative.
func Split(d int64) (upper, lower uint32) { return uint32(d+1<<11) &^ 0xfff, uint32(d) & 0xfff }
