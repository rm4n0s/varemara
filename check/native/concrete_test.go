package native

import (
	"encoding/binary"
	"fmt"
	"hash/fnv"
	"math/rand/v2"
	"slices"
	"strings"

	"github.com/rm4n0s/varemara/check/lowered"
	"github.com/rm4n0s/varemara/check/meaning"
	"github.com/rm4n0s/varemara/check/x86"
)

// A concrete runs the code of a function with numbers in place of terms, which
// needs none of the steps that make two terms one: what a changed instruction
// does is seen here in another way than the validator sees it. Memory that
// nothing has written holds numbers that depend on the address alone, so that
// every address can be read.
type concrete struct {
	low    *lowered.Program
	img    *Image
	insts  []x86.Inst
	index  map[uint64]int
	s      x86.State
	memory map[uint64]byte
	seed   uint64
	events []string
	calls  uint64
	fault  string
	// trace has a sum for each call and each write outside of the frame, over it and
	// all of those before it. running says that the run was stopped.
	trace   []uint64
	running bool
}

const (
	concreteStack = 0x7ff000000000 + 8 // the stack pointer when the function is called
	concreteSteps = 3000
)

func newConcrete(low *lowered.Program, img *Image, insts []x86.Inst, seed uint64) *concrete {
	c := &concrete{low: low, img: img, insts: insts, index: map[uint64]int{}, memory: map[uint64]byte{}, seed: seed}
	for i := range insts {
		c.index[insts[i].Addr] = i
	}
	rnd := rand.New(rand.NewPCG(seed, 1))
	value := func() uint64 {
		switch rnd.IntN(4) {
		case 0:
			return uint64(rnd.IntN(20))
		case 1:
			return -uint64(rnd.IntN(20))
		default:
			return rnd.Uint64()
		}
	}
	c.s.T = x86.NewTerms()
	for i := range c.s.Regs {
		c.s.Regs[i], c.s.Float[i] = c.s.T.Num(value()), c.s.T.Num(value())
	}
	for i := range c.s.Flags {
		c.s.Flags[i] = c.s.T.Num(uint64(rnd.IntN(2)))
	}
	c.s.Regs[x86.RSP] = c.s.T.Num(concreteStack)
	return c
}

func number(x *x86.Term) uint64 {
	return x86.Value(x, func(*x86.Term, uint64) uint64 { return 0xdead })
}

func (c *concrete) at(addr uint64) byte {
	if b, ok := c.memory[addr]; ok {
		return b
	}
	word := (addr>>3 ^ c.seed) * 0x9e3779b97f4a7c15
	word ^= word >> 29
	if word&3 == 0 {
		word = word >> 2 & 15 // small numbers are often more telling
	}
	return byte(word >> (8 * (addr & 7)))
}

func (c *concrete) read(addr uint64, size int) uint64 {
	var b [8]byte
	for i := range size {
		b[i] = c.at(addr + uint64(i))
	}
	return binary.LittleEndian.Uint64(b[:])
}

func (c *concrete) write(addr, value uint64, size int) {
	for i := range size {
		c.memory[addr+uint64(i)] = byte(value >> (8 * i))
	}
	if outside(addr) {
		c.note(fmt.Appendf(nil, "%x %x %d", addr, value<<(64-8*size), size))
	}
}

// outside says whether an address is none of the frame.
func outside(addr uint64) bool { return addr < concreteStack-1<<20 || addr >= concreteStack }

// note adds something that can be seen from outside to the trace.
func (c *concrete) note(what []byte) {
	h := fnv.New64a()
	if n := len(c.trace); n > 0 {
		_, _ = h.Write(binary.LittleEndian.AppendUint64(nil, c.trace[n-1]))
	}
	_, _ = h.Write(what)
	c.trace = append(c.trace, h.Sum64())
}

func (c *concrete) Load(addr *x86.Term, size int) *x86.Term {
	return c.s.T.Num(c.read(number(addr), size))
}

func (c *concrete) Store(addr, value *x86.Term, size int) { c.write(number(addr), number(value), size) }

func (c *concrete) Atomic(op x86.AtomicOp, addr, value, expected *x86.Term, size int) *x86.Term {
	at, new := number(addr), number(value)
	old := c.read(at, size)
	switch op {
	case x86.AtomicAdd:
		new += old
	case x86.AtomicCAS:
		if old != number(expected) {
			new = old
		}
	}
	c.write(at, new, size)
	return c.s.T.Num(old)
}

func (c *concrete) Copy(to, from, count *x86.Term) {
	for i := range min(number(count), 1<<12) {
		c.write(number(to)+i, uint64(c.at(number(from)+i)), 1)
	}
}

func (c *concrete) Fill(to, value, count *x86.Term) {
	for i := range min(number(count), 1<<12) {
		c.write(number(to)+i, number(value), 1)
	}
}

func (c *concrete) Divide(op x86.TermOp, x, by *x86.Term) {
	if d := number(by); d == 0 || op == x86.SignedQuotient && d == 1<<64-1 && number(x) == 1<<63 {
		c.fault = "the processor refuses a division"
	}
}

func (c *concrete) Wrong(why string) { c.fault = why }

func (c *concrete) event(format string, args ...any) {
	c.events = append(c.events, fmt.Sprintf(format, args...))
	c.note([]byte(c.events[len(c.events)-1]))
}

// call notes a call with its arguments, and gives the results that some
// function might give. Behind it nobody knows what the registers hold.
func (c *concrete) call(target uint64) {
	rsp := number(c.s.Regs[x86.RSP])
	c.event("call %#x, the stack at %d", target, rsp%16)
	for _, f := range c.low.Functions {
		if at, ok := c.img.Address(meaning.Symbol(f)); !ok || at != target {
			continue
		}
		for _, w := range words(f.Type) {
			v := number(c.s.Regs[w.reg])
			switch {
			case w.stack >= 0:
				v = c.read(rsp+8*uint64(w.stack), 8)
			case w.float:
				v = number(c.s.Float[w.reg])
			}
			if w.param >= 0 && w.typ.Aggregate() {
				for i := range w.typ.Size() {
					c.event("byte %#x", c.at(v+uint64(i)))
				}
			} else {
				c.event("argument %#x", v)
			}
		}
		break
	}
	c.calls++
	junk := func(n uint64) *x86.Term { return c.s.T.Num((c.seed ^ c.calls<<8 ^ n) * 0x9e3779b97f4a7c15) }
	for _, r := range []x86.Reg{x86.RAX, x86.RCX, x86.RDX, x86.RSI, x86.RDI, x86.R8, x86.R9, x86.R10, x86.R11} {
		c.s.Regs[r] = junk(uint64(r))
	}
	for i := range c.s.Float {
		c.s.Float[i] = junk(uint64(i) + 16)
	}
}

// run runs the function to its end, or for so many steps. What can be seen of it
// is what it left in the memory outside its own frame, the calls, and what it
// returned. A jump that is always taken is no step: code that takes
// one more on its way does the same, and of a loop that does not end just as much
// is seen. More of them behind each other than the function has instructions go
// round for ever.
func (c *concrete) run(f *lowered.Function, limit int) string {
	pc := 0
	ended := "still running"
	for steps, inRow := 0, 0; steps < limit && inRow <= len(c.insts); {
		if pc >= len(c.insts) {
			ended = "behind the end"
			break
		}
		inst := &c.insts[pc]
		pc++
		if inst.Op == x86.Jmp {
			inRow++
		} else {
			steps, inRow = steps+1, 0
		}
		to, jumps := uint64(0), false
		switch inst.Op {
		case x86.Jmp:
			to, jumps = uint64(inst.Args[0].Imm), true
		case x86.Jcc:
			to, jumps = uint64(inst.Args[0].Imm), number(c.s.Condition(inst.Cond)) != 0
		case x86.Call:
			target := uint64(inst.Args[0].Imm)
			if inst.Args[0].Kind != x86.Code {
				target = number(c.s.Regs[inst.Args[0].Reg])
			}
			c.call(target)
		case x86.Ret:
			c.event("return to %#x with the stack at %#x", c.read(number(c.s.Regs[x86.RSP]), 8), number(c.s.Regs[x86.RSP]))
			for _, r := range []x86.Reg{x86.RBP, x86.RBX, x86.R12, x86.R13, x86.R14, x86.R15} {
				c.event("%s %#x", r.Name(8), number(c.s.Regs[r]))
			}
			if f.Result.Float() {
				c.event("result %#x", number(c.s.Float[0]))
			} else if !f.Result.Aggregate() && f.Result.Kind != lowered.Void {
				c.event("result %#x", number(c.s.Regs[x86.RAX]))
			}
			pc, ended = len(c.insts), "returned"
		case x86.Ud2:
			pc, ended = len(c.insts), "stopped"
		default:
			c.s.Step(inst, c)
			for i := range c.s.Regs {
				c.s.Regs[i], c.s.Float[i] = c.s.T.Num(number(c.s.Regs[i])), c.s.T.Num(number(c.s.Float[i]))
			}
			for i := range c.s.Flags {
				c.s.Flags[i] = c.s.T.Num(number(c.s.Flags[i]))
			}
		}
		if c.fault != "" {
			ended = c.fault
			break
		}
		if jumps {
			i, ok := c.index[to]
			if !ok {
				ended = "jumped to nothing"
				break
			}
			pc = i
		}
		if pc == len(c.insts) && ended != "still running" {
			break
		}
	}
	c.running = ended == "still running"
	trace := c.trace
	defer func() { c.trace = trace }() // without what follows
	c.event("%s", ended)
	var left []uint64
	for addr := range c.memory {
		if outside(addr) {
			left = append(left, addr)
		}
	}
	slices.Sort(left)
	for _, addr := range left {
		c.event("%#x: %#x", addr, c.memory[addr])
	}
	return strings.Join(c.events, "\n")
}

// sameWhenRun says whether a function does the same with other code for some
// random registers and memories.
//
// Two runs that end are the same when all that is seen of them is. Of two that are
// stopped, the code that needs fewer instructions for a turn of its loop has come
// further: what was seen of one has to be the start of what was seen of the other,
// and no less than half of it, since a turn that writes or calls and has one
// instruction less than the other one has at least half of its instructions. Where
// that does not hold, or one run ends and the other was stopped, both get more time:
// a loop may end, and what is seen may come behind it.
func sameWhenRun(low *lowered.Program, img *Image, f *lowered.Function, code, other []byte, addr uint64) bool {
	a, err := x86.DecodeAll(code, addr)
	if err != nil {
		return false
	}
	b, err := x86.DecodeAll(other, addr)
	if err != nil {
		return false
	}
	for seed := range uint64(12) {
		same := false
		for steps := concreteSteps; steps <= 9*concreteSteps && !same; steps *= 3 {
			x, y := newConcrete(low, img, a, seed), newConcrete(low, img, b, seed)
			seenX, seenY := x.run(f, steps), y.run(f, steps)
			switch {
			case x.running && y.running:
				short, long := x.trace, y.trace
				if len(short) > len(long) {
					short, long = long, short
				}
				n := len(short)
				if n > 0 && short[n-1] != long[n-1] {
					return false
				}
				same = 2*n+1 >= len(long)
			case !x.running && !y.running:
				if seenX != seenY {
					return false
				}
				same = true
			}
		}
		if !same {
			return false
		}
	}
	return true
}
