// Package faults makes wrong code from right code, for the tests of the
// validator: it finds an instruction with the validator's own decoder and writes
// other bytes in its place. Nothing of the compiler is used. Only tests import
// it.
package faults

import (
	"encoding/binary"
	"iter"
	"slices"

	"github.com/rm4n0s/varemara/check/x86"
)

// Fault is a function with one instruction changed.
type Fault struct {
	Kind  string // what was done
	Index int    // the number of the instruction
	Was   string // the instruction
	Is    string // what stands there now
	Code  []byte // all bytes of the function
}

// Kinds are the ways in which an instruction is changed.
func Kinds() []string {
	return []string{"another register", "operands swapped", "another size", "the opposite condition", "another operation",
		"a neighbouring place", "another number", "a jump to a neighbour", "taken out"}
}

// All makes every fault of every instruction of a function. The code starts at
// the address. What does not decode, or decodes to the same instruction, is left
// out: the validator refuses the one at its first step, and the other is no
// fault.
func All(code []byte, addr uint64, insts []x86.Inst) []Fault {
	return slices.Collect(Every(1, code, addr, insts))
}

// Every makes the faults of All one after the other, but only each n-th.
func Every(n int, code []byte, addr uint64, insts []x86.Inst) iter.Seq[Fault] {
	return func(yield func(Fault) bool) { every(n, code, addr, insts, yield) }
}

func every(nth int, code []byte, addr uint64, insts []x86.Inst, yield func(Fault) bool) {
	count, more := 0, true
	for i := range insts {
		if !more {
			return
		}
		inst := &insts[i]
		at := int(inst.Addr - addr)
		old := code[at : at+inst.Len]
		add := func(kind string, change func(b []byte)) {
			b := slices.Clone(old)
			change(b)
			if slices.Equal(b, old) {
				return
			}
			now, err := x86.DecodeAll(b, inst.Addr)
			if err != nil || kind != "taken out" && len(now) != 1 || now[0].String() == inst.String() {
				return
			}
			if count++; !more || (count-1)%nth != 0 {
				return
			}
			whole := slices.Clone(code)
			copy(whole[at:], b)
			more = yield(Fault{Kind: kind, Index: i, Was: inst.String(), Is: now[0].String(), Code: whole})
		}
		one(inst, old, add)
		if (inst.Op == x86.Jmp || inst.Op == x86.Jcc || inst.Op == x86.Call) && inst.ImmLen > 0 {
			// To the instruction behind the one where it leads to, and to the one
			// in front of it.
			to := uint64(inst.Args[0].Imm)
			for n := range insts {
				if insts[n].Addr != to {
					continue
				}
				add("a jump to a neighbour", func(b []byte) { move(b[inst.ImmAt:], inst.ImmLen, int64(insts[n].Len)) })
				if n > 0 {
					add("a jump to a neighbour", func(b []byte) { move(b[inst.ImmAt:], inst.ImmLen, -int64(insts[n-1].Len)) })
				}
			}
			if inst.Op == x86.Call {
				add("a jump to a neighbour", func(b []byte) { move(b[inst.ImmAt:], inst.ImmLen, 1) })
			}
		}
	}
}

// one makes the faults of an instruction that need no other one.
func one(inst *x86.Inst, old []byte, add func(kind string, change func(b []byte))) {
	regs := inst.RegsAt
	op := regs - 1 // the last byte of the number of the instruction
	if regs > 0 {
		for _, bit := range []byte{0x01, 0x02, 0x04, 0x08, 0x10, 0x20} {
			if old[regs]>>6 != 3 && bit < 8 {
				continue // of an address: below
			}
			kind := "another register"
			if bit >= 8 && opcodeInside(old[op]) {
				kind = "another operation"
			}
			add(kind, func(b []byte) { b[regs] ^= bit })
		}
		if old[regs]>>6 != 3 {
			add("another register", func(b []byte) { b[regs] ^= 1 })
			add("another register", func(b []byte) { b[regs] ^= 2 })
		} else {
			add("operands swapped", func(b []byte) {
				b[regs] = b[regs]&0xc0 | b[regs]&7<<3 | b[regs]>>3&7
				if rex := slices.IndexFunc(b[:regs], func(c byte) bool { return c&0xf0 == 0x40 }); rex >= 0 {
					c := b[rex]
					b[rex] = c&^5 | c&1<<2 | c&4>>2
				}
			})
		}
		add("another size", func(b []byte) { b[op] ^= 1 })
		add("another operation", func(b []byte) { b[op] ^= 8 })
		add("another operation", func(b []byte) { b[op] ^= 2 })
	}
	if rex := slices.IndexFunc(old, func(c byte) bool { return c&0xf0 == 0x40 }); rex >= 0 && (regs == 0 || rex < regs) {
		add("another size", func(b []byte) { b[rex] ^= 8 })
		add("another register", func(b []byte) { b[rex] ^= 1 })
	}
	switch inst.Op {
	case x86.Push, x86.Pop:
		add("another register", func(b []byte) { b[len(b)-1] ^= 1 })
		add("another operation", func(b []byte) { b[len(b)-1] ^= 8 })
	case x86.Leave:
		add("another operation", func(b []byte) { b[0] = 0xc3 }) // ret
	case x86.Jcc:
		add("the opposite condition", func(b []byte) { b[inst.ImmAt-1] ^= 1 })
		add("another operation", func(b []byte) { b[inst.ImmAt-1] ^= 2 })
	case x86.Set, x86.Cmov:
		add("the opposite condition", func(b []byte) { b[op] ^= 1 })
	}
	if inst.ImmLen > 0 && inst.Op != x86.Jmp && inst.Op != x86.Jcc && inst.Op != x86.Call {
		kind := "another number"
		for _, a := range inst.Args {
			if a.Kind == x86.Memory && inst.Args[len(inst.Args)-1].Kind != x86.Immediate {
				kind = "a neighbouring place"
			}
		}
		for _, by := range []int64{8, -8, 1} {
			add(kind, func(b []byte) { move(b[inst.ImmAt:], inst.ImmLen, by) })
		}
	}
	// An instruction is taken out by a jump over what is left of it.
	if n := inst.Len; n >= 2 {
		add("taken out", func(b []byte) {
			b[0], b[1] = 0xeb, byte(n-2)
			for i := 2; i < n; i++ {
				b[i] = 0xc3
			}
		})
	}
}

// opcodeInside says whether a part of the operation stands in the byte that
// names the operands.
func opcodeInside(op byte) bool {
	switch op {
	case 0x81, 0x83, 0xc6, 0xc7, 0xd1, 0xd3, 0xf7, 0xff:
		return true
	}
	return false
}

// move adds to a number of 1, 2, 4 or 8 bytes.
func move(b []byte, size int, by int64) {
	switch size {
	case 1:
		b[0] += byte(by)
	case 2:
		binary.LittleEndian.PutUint16(b, binary.LittleEndian.Uint16(b)+uint16(by))
	case 4:
		binary.LittleEndian.PutUint32(b, binary.LittleEndian.Uint32(b)+uint32(by))
	case 8:
		binary.LittleEndian.PutUint64(b, binary.LittleEndian.Uint64(b)+uint64(by))
	}
}
