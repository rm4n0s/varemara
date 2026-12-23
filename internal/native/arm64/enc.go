package arm64

import (
	"encoding/binary"
	"math"

	"github.com/rm4n0s/errors"
)

// FixKind says which bits of an instruction, or of data, wait for the address of
// a symbol. Each is a relocation of the ELF supplement for arm64.
type FixKind uint8

const (
	// Abs64 is the address plus the addend, in 64 bits of data.
	Abs64 FixKind = iota
	// Abs32 is the same in 32 bits, which it must fit without a sign.
	Abs32
	// Call26 is the distance of a bl in instructions, in its low 26 bits. It
	// reaches 128 MB.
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
)

// Size returns the number of bytes that a fixup of this kind changes.
func (k FixKind) Size() int {
	if k == Abs64 {
		return 8
	}
	return 4
}

// Fixup is a place in the code whose bits are zero until the address of a
// symbol is known. Its meaning is that of a relocation of ELF, whose addend is
// the same number.
type Fixup struct {
	Offset int32 // of the instruction
	Kind   FixKind
	Sym    int32 // the number that the caller gave the symbol
	Addend int64
}

// Apply fills the place of f in code in, where place is the address that the
// byte at f.Offset will have and target is the address of the symbol. It
// reports false, and changes nothing, when the distance or the address does not
// fit.
func (f Fixup) Apply(code []byte, place, target uint64) bool {
	v := target + uint64(f.Addend)
	at := code[f.Offset:]
	var bits uint32
	switch f.Kind {
	case Abs64:
		binary.LittleEndian.PutUint64(at, v)
		return true
	case Abs32:
		if v > math.MaxUint32 {
			return false
		}
		bits = uint32(v)
	case Call26, Jump26:
		d := int64(v - place)
		if d&3 != 0 || !signedFits(d>>2, 26) {
			return false
		}
		bits = uint32(d>>2) & (1<<26 - 1)
	case Page21:
		d := int64(v>>12) - int64(place>>12)
		if !signedFits(d, 21) {
			return false
		}
		bits = adrBits(d)
	case Add12:
		bits = uint32(v) & 0xfff << 10
	default:
		scale := uint32(f.Kind - Mem8)
		low := uint32(v) & 0xfff
		if low&(1<<scale-1) != 0 {
			return false
		}
		bits = low >> scale << 10
	}
	binary.LittleEndian.PutUint32(at, binary.LittleEndian.Uint32(at)|bits)
	return true
}

// signedFits reports whether v is a number of that many bits with a sign.
func signedFits(v int64, bits uint) bool { return v >= -1<<(bits-1) && v < 1<<(bits-1) }

// adrBits returns the 21 bits of an adr or an adrp in their places.
func adrBits(d int64) uint32 { return uint32(d)&3<<29 | uint32(d>>2)&(1<<19-1)<<5 }

// Label is a place in the code of one Buf, made by NewLabel. The zero Label is
// none.
type Label int32

// labelInfo is what a Buf knows about a label.
type labelInfo struct {
	at   int32 // the position of the label, or -1
	last int32 // the last jump that waits for it, a position in Buf.jumps plus 1, or 0
}

// A jump is an instruction with the distance to a label that has no place yet.
type jump struct {
	at   int32 // the instruction
	next int32 // the one that waited before it, as labelInfo.last
}

// Buf collects instructions. The zero value is ready to use.
//
// The methods that write one instruction trust their operands: a wrong one is a
// mistake of the code generator, which panics or gives a wrong instruction.
// Encode, which takes what a person wrote, checks them all.
type Buf struct {
	// Code holds the bytes so far.
	Code []byte
	// Fixups are the places that wait for the address of a symbol, in the order
	// of their offsets.
	Fixups []Fixup
	// TooFar says that a jump to a label did not reach it: the bits for its
	// distance are not enough. FinishLabels takes it back.
	TooFar bool

	labels  []labelInfo
	jumps   []jump
	waiting int // the number of labels with waiting jumps
}

// Len returns the number of bytes so far, which is the position of the next
// instruction.
func (b *Buf) Len() int { return len(b.Code) }

// Reset empties the buffer and keeps its memory.
func (b *Buf) Reset() {
	b.Code = b.Code[:0]
	b.Fixups = b.Fixups[:0]
	b.DropLabels()
}

// word writes an instruction.
func (b *Buf) word(op uint32) { b.Code = binary.LittleEndian.AppendUint32(b.Code, op) }

// fix writes an instruction with a place for the address of a symbol.
func (b *Buf) fix(op uint32, kind FixKind, sym int32, addend int64) {
	b.Fixups = append(b.Fixups, Fixup{Offset: int32(len(b.Code)), Kind: kind, Sym: sym, Addend: addend})
	b.word(op)
}

// NewLabel returns a label that has no place yet.
func (b *Buf) NewLabel() Label {
	b.labels = append(b.labels, labelInfo{at: -1})
	return Label(len(b.labels))
}

// Bind gives l the place of the next instruction, and fills in the jumps that
// were waiting for it. A label is bound once.
func (b *Buf) Bind(l Label) {
	info := &b.labels[l-1]
	if info.at >= 0 {
		panic("arm64: a label is bound twice")
	}
	info.at = int32(len(b.Code))
	if info.last == 0 {
		return
	}
	for n := info.last; n != 0; {
		j := b.jumps[n-1]
		op := binary.LittleEndian.Uint32(b.Code[j.at:])
		bits, ok := distance(op, int64(info.at-j.at))
		if !ok {
			b.TooFar = true
		}
		binary.LittleEndian.PutUint32(b.Code[j.at:], op|bits)
		n = j.next
	}
	info.last = 0
	b.waiting--
}

// distance returns the bits for the distance d in the instruction op, whose bits
// for it are zero, and whether they are enough.
func distance(op uint32, d int64) (uint32, bool) {
	words := d >> 2
	switch {
	case op&0x1f000000 == 0x10000000: // adr, which counts bytes
		return adrBits(d), signedFits(d, 21)
	case d&3 != 0:
		return 0, false // data in the code: no jump reaches it
	case op&0x7c000000 == 0x14000000: // b, bl
		return uint32(words) & (1<<26 - 1), signedFits(words, 26)
	case op&0x7e000000 == 0x36000000: // tbz, tbnz
		return uint32(words) & (1<<14 - 1) << 5, signedFits(words, 14)
	}
	return uint32(words) & (1<<19 - 1) << 5, signedFits(words, 19)
}

// toLabel writes an instruction with the distance to a label.
func (b *Buf) toLabel(op uint32, l Label) {
	info := &b.labels[l-1]
	at := int32(len(b.Code))
	if info.at >= 0 {
		bits, ok := distance(op, int64(info.at-at))
		if !ok {
			b.TooFar = true
		}
		b.word(op | bits)
		return
	}
	if info.last == 0 {
		b.waiting++
	}
	b.jumps = append(b.jumps, jump{at: at, next: info.last})
	info.last = int32(len(b.jumps))
	b.word(op)
}

// DropLabels forgets the labels made so far, with the jumps that wait for them:
// the code that had them is gone.
func (b *Buf) DropLabels() {
	b.labels, b.jumps = b.labels[:0], b.jumps[:0]
	b.waiting, b.TooFar = 0, false
}

// FinishLabels ends the use of the labels made so far: the next NewLabel starts
// from the first number again. It fails with the tag UnboundLabel when a jump
// goes to a label that never got its place, and with LabelTooFar when one did
// not reach it. Calling it at the end of each function keeps the tables small.
func (b *Buf) FinishLabels() error {
	if b.waiting > 0 {
		for i, info := range b.labels {
			if info.last != 0 {
				return errors.New(TagUnboundLabel, "a jump goes to a label that has no place", "label", i+1, "offset", int(b.jumps[info.last-1].at))
			}
		}
	}
	far := b.TooFar
	b.DropLabels()
	if far {
		return errors.New(TagLabelTooFar, "a jump does not reach its label")
	}
	return nil
}

const (
	// TagUnboundLabel is the tag of the error that FinishLabels returns when a
	// jump goes to a label that was never bound.
	TagUnboundLabel = "UnboundLabel"
	// TagLabelTooFar is the tag of the error that FinishLabels returns when a
	// jump has too few bits for the distance to its label.
	TagLabelTooFar = "LabelTooFar"
)
