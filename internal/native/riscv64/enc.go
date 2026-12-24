package riscv64

import (
	"encoding/binary"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/native/fix"
	"github.com/rm4n0s/varemara/internal/native/walk"
)

// FixKind says which bits of an instruction, or of data, wait for the address of
// a symbol.
type FixKind = fix.Kind

// The kinds of this processor. The last three are pairs of instructions: an auipc,
// and behind it the one that adds the rest of the distance.
const (
	Abs64    = fix.Abs64
	Abs32    = fix.Abs32
	PairCall = fix.PairCall
	PairI    = fix.PairI
	PairS    = fix.PairS
)

// Fixup is a place in the code whose bits are zero until the address of a symbol
// is known.
type Fixup = fix.Fixup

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

	track bool            // backs is wanted
	backs []walk.BackJump // the jumps to code in front of them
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

// pair writes an auipc and the instruction behind it, which wait for the address of
// a symbol together.
func (b *Buf) pair(first, second uint32, kind FixKind, sym int32, addend int64) {
	b.Fixups = append(b.Fixups, Fixup{Offset: int32(len(b.Code)), Kind: kind, Sym: sym, Addend: addend})
	b.word(first)
	b.word(second)
}

// TrackBacks forgets the jumps back that it noted, and says whether it notes those that
// come.
func (b *Buf) TrackBacks(on bool) { b.track, b.backs = on, b.backs[:0] }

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
		panic("riscv64: a label is bound twice")
	}
	info.at = int32(len(b.Code))
	if info.last == 0 {
		return
	}
	for n := info.last; n != 0; {
		j := b.jumps[n-1]
		b.reach(j.at, info.at)
		n = j.next
	}
	info.last = 0
	b.waiting--
}

// The bits of an instruction that say what it is, for the ones with a label.
const (
	opcodeMask   = 0x7f
	opcodeBranch = 0x63
	opcodeJump   = 0x6f
)

// reach fills in the distance of the jump at the position at to the position to.
func (b *Buf) reach(at, to int32) {
	d := int64(to - at)
	p := b.Code[at:]
	op := binary.LittleEndian.Uint32(p)
	ok := d&3 == 0 // else data in the code: no jump reaches it
	switch op & opcodeMask {
	case opcodeBranch:
		ok = ok && fix.Fits(d, 13)
		op |= branchBits(d)
	case opcodeJump:
		ok = ok && fix.Fits(d, 21)
		op |= jumpBits(d)
	default: // the auipc of a JFar, which reaches everything
		upper, lower := fix.Split(d)
		op |= upper
		binary.LittleEndian.PutUint32(p[4:], binary.LittleEndian.Uint32(p[4:])|lower<<20)
	}
	if !ok {
		b.TooFar = true
		return
	}
	binary.LittleEndian.PutUint32(p, op)
}

// branchBits returns the 13 bits of the distance of a jump on a condition in their
// places: the lowest is not there, since it is zero.
func branchBits(d int64) uint32 {
	x := uint32(d)
	return x>>12&1<<31 | x>>5&0x3f<<25 | x>>1&0xf<<8 | x>>11&1<<7
}

// jumpBits returns the 21 bits of the distance of a jal in their places.
func jumpBits(d int64) uint32 {
	x := uint32(d)
	return x>>20&1<<31 | x>>1&0x3ff<<21 | x>>11&1<<20 | x>>12&0xff<<12
}

// toLabel writes an instruction with the distance to a label, or two when the
// first is an auipc.
func (b *Buf) toLabel(l Label, ops ...uint32) {
	info := &b.labels[l-1]
	at := int32(len(b.Code))
	for _, op := range ops {
		b.word(op)
	}
	if info.at >= 0 {
		b.reach(at, info.at)
		if b.track {
			b.backs = append(b.backs, walk.BackJump{At: at, To: info.at})
		}
		return
	}
	if info.last == 0 {
		b.waiting++
	}
	b.jumps = append(b.jumps, jump{at: at, next: info.last})
	info.last = int32(len(b.jumps))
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
