package riscv64

import (
	"encoding/binary"

	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/native/walk"
	"github.com/rm4n0s/varemara/internal/obj/dwarf"
)

// The frame of a function, from the lowest address up:
//
//	sp      the arguments on the stack of the calls that the function makes
//	        the parameters, the variables and what a statement keeps
//	s0-16   what s0 was
//	s0-8    what ra was
//	s0      what sp was, with the arguments that the function got on the stack
//
// That is where the calling convention has the two registers, so whoever follows
// the frames of a program finds those of C and these in the same way. An
// instruction reaches 2 KB of variables below s0.
//
// How large the frame is, is known when the function is written: the instruction
// that makes room for it has the number filled in then. When it does not fit there,
// or a variable needs an alignment above 16, the function is written again with the
// large frame. That one works the room out in a register, and its s0 is a multiple
// of largeAlign: what sp was is kept at s0-24.

// saved is the number of bytes below s0 that hold registers.
const saved = 16

// oldStack is where the large frame keeps what sp was, from s0.
const oldStack = -saved - 8

// largeAlign is what the address in s0 is a multiple of in a large frame.
const largeAlign = 32

// largeLoss is the most that sp loses when it becomes a multiple of largeAlign: it is one
// of 16 before.
const largeLoss = largeAlign - 16

// patches are the places in the code of a function that wait for the size of its
// frame.
type patches struct {
	enter int // the instruction that makes room, or the Mov32 of a large frame
}

// enter writes the start of the function.
func (g *Gen) enter() {
	b := &g.Buf
	g.rule(dwarf.RuleEntry)
	if !g.large {
		g.body = dwarf.RuleFramed
		b.RRI(ADDI, SP, SP, -saved)
		g.rule(dwarf.RuleMoved)
		b.Store(W64, RA, SP, 8)
		b.Store(W64, S0, SP, 0)
		g.rule(dwarf.RulePushed)
		b.RRI(ADDI, S0, SP, saved)
		g.rule(dwarf.RuleFramed)
		g.patches.enter = b.Len()
		b.RRI(ADDI, SP, SP, 0)
		return
	}
	// t3 keeps what sp was for params.
	g.body = dwarf.RuleWide
	b.MovR(T3, SP)
	g.rule(dwarf.RuleSaved)
	b.RRI(ANDI, SP, SP, -largeAlign)
	b.RRI(ADDI, SP, SP, -largeAlign)
	b.Store(W64, RA, SP, largeAlign-8)
	b.Store(W64, S0, SP, largeAlign-16)
	b.Store(W64, T3, SP, largeAlign+oldStack)
	b.RRI(ADDI, S0, SP, largeAlign)
	g.rule(dwarf.RuleWide)
	g.patches.enter = b.Mov32(T2, 0)
	b.RRR(SUB, SP, SP, T2)
	g.alloc(8, 8) // for oldStack
}

// rule notes the rule of the frame that holds from here on.
func (g *Gen) rule(r dwarf.FrameRule) { g.Notes.Rule(g.Buf.Len(), r) }

// arguments is the memory of the arguments that the function got on the stack.
// Until the end of params it is there in a large frame too.
func (g *Gen) arguments() Mem {
	if g.large {
		return MemB(T3, 0)
	}
	return MemB(S0, 0)
}

// leave returns from the function. The registers are read before sp says that
// their place is free, which a signal may then use.
func (g *Gen) leave() {
	b := &g.Buf
	b.Load(W64, false, RA, S0, -8)
	if g.large {
		b.Load(W64, false, T3, S0, oldStack)
	} else {
		b.MovR(T3, S0)
	}
	b.Load(W64, false, S0, S0, -saved)
	g.rule(dwarf.RuleSaved)
	b.MovR(SP, T3)
	g.rule(dwarf.RuleEntry)
	b.Ret()
	g.rule(g.body)
}

// finishFrame fills in the size of the frame.
func (g *Gen) finishFrame() {
	b := &g.Buf
	size := (g.out + g.maxFrame + 15) &^ 15
	g.Stack = walk.Frame{Size: saved + size}
	if g.large {
		g.Stack.Size = largeLoss + largeAlign + size
		b.Patch32(g.patches.enter, uint32(size))
		return
	}
	if !Small(-int64(size)) {
		g.needLarge = true
		return
	}
	p := b.Code[g.patches.enter:]
	binary.LittleEndian.PutUint32(p, binary.LittleEndian.Uint32(p)|uint32(-size)<<20)
}

// alloc gives out a place in the frame and returns where it is, from s0: below it.
func (g *Gen) alloc(size, align int64) int32 {
	if align > 16 && !g.large {
		g.needLarge = true
	}
	// The place starts at a multiple of the alignment from s0.
	end := (int64(saved)+int64(g.frame)+size+align-1)/align*align - saved
	if size > walk.Farthest || end > walk.Farthest {
		g.notYet(walk.LargeFrame)
		return -saved
	}
	g.frame = int32(end)
	g.maxFrame = max(g.maxFrame, g.frame)
	return -saved - g.frame
}

// allocFor returns a place in the frame for a value of the type t.
func (g *Gen) allocFor(t lower.Type) int32 {
	return g.alloc(lower.Sizeof(t), lower.Alignof(t))
}

// inFrame returns the memory at a distance from s0.
func inFrame(off int32) Mem { return MemB(S0, int64(off)) }

// A waiting is a value that waits in the frame while another one is worked out.
type waiting struct {
	at    Mem
	frame int32 // of the generator before it
}

// wait stores a register in the frame until resume.
func (g *Gen) wait(r Reg) waiting {
	w := waiting{frame: g.frame}
	w.at = g.keep(r)
	return w
}

// resume brings back into r what waits. What waited last comes back first.
func (g *Gen) resume(w waiting, r Reg) {
	g.load(lower.Uint64Type, r, w.at)
	g.frame = w.frame
}

// keep stores a register in the frame until the statement ends.
func (g *Gen) keep(r Reg) Mem {
	m := inFrame(g.alloc(8, 8))
	g.store(lower.Uint64Type, m, r)
	return m
}

// The registers of the calling convention (lp64d): a0 to a7 for numbers and
// pointers, and fa0 to fa7 for floats; a float that finds none of these left takes
// one of the others. The context is the first argument. The address for a large
// result comes next, then the parameters. A struct or an array is passed as the
// address of it. So no function of Varemara passes or returns a struct in the ways
// of C.
//
// A number of 32 bits is extended with its sign there, also when its type has none:
// whoever calls does it for an argument, and the function for its result. A
// function of Varemara does not count on it, but one of C may.
const (
	intArgs   = 8
	floatArgs = 8
)

// An argLoc is where an argument is when a function starts.
type argLoc struct {
	reg   Reg   // an integer register, or Zero
	freg  FReg  // for a float, when reg is Zero and stack is below 0
	stack int32 // the offset in the area of the arguments on the stack, or -1
}

// An argWalk gives out the places of arguments, in their order.
type argWalk struct {
	ints, floats int
	stack        int32
}

func (w *argWalk) next(c walk.Class) argLoc {
	switch {
	case c == walk.ClassFloat && w.floats < floatArgs:
		w.floats++
		return argLoc{freg: FA0 + FReg(w.floats-1), stack: -1}
	case w.ints < intArgs:
		w.ints++
		return argLoc{reg: A0 + Reg(w.ints-1), stack: -1}
	}
	w.stack += 8
	return argLoc{stack: w.stack - 8}
}

// eachParam calls f for every argument that the function gets, in their order:
// with nil for the address of a large result.
func (g *Gen) eachParam(f func(p *lower.Local, loc argLoc)) {
	var w argWalk
	result := walk.ClassOf(g.fn.Result) == walk.ClassMem
	for i, p := range g.fn.Params {
		if i == 1 && result {
			f(nil, w.next(walk.ClassMem))
		}
		if c := walk.ClassOf(p.Type); c == walk.ClassNone {
			f(p, argLoc{})
		} else {
			f(p, w.next(c))
		}
	}
	if len(g.fn.Params) <= 1 && result {
		f(nil, w.next(walk.ClassMem))
	}
}

// params stores the arguments into the frame.
func (g *Gen) params() {
	g.eachParam(func(p *lower.Local, loc argLoc) {
		if p == nil {
			g.sret = g.saveParam(loc)
			return
		}
		s := g.vars.Slots[p]
		switch c := walk.ClassOf(p.Type); {
		case c == walk.ClassNone:
			s.Off = g.alloc(0, 1)
		case c == walk.ClassMem:
			s.Off = g.saveParam(loc)
			s.ByAddr = true
		case loc.stack >= 0:
			s.Off = g.saveParam(loc) // the low bytes are the value
		case loc.reg == Zero:
			s.Off = g.allocFor(p.Type)
			g.storeFloatAt(width(p.Type), inFrame(s.Off), loc.freg)
		default:
			s.Off = g.allocFor(p.Type)
			g.store(p.Type, inFrame(s.Off), loc.reg)
		}
	})
	// A function that changes a large parameter works on a copy of it: what
	// it was given belongs to its caller.
	for _, p := range g.fn.Params {
		s := g.vars.Slots[p]
		if s.ByAddr && (s.Written || s.Addressed) {
			off := g.allocFor(p.Type)
			g.load(lower.Uint64Type, A0, inFrame(s.Off))
			g.copy(inFrame(off), MemB(A0, 0), p.Type)
			s.Off, s.ByAddr = off, false
		}
	}
}

// saveParam stores the 64 bits of an argument, and returns where.
func (g *Gen) saveParam(loc argLoc) int32 {
	off := g.alloc(8, 8)
	r := loc.reg
	if loc.stack >= 0 {
		r = T4
		g.load(lower.Uint64Type, r, g.arguments().at(int64(loc.stack)))
	}
	g.store(lower.Uint64Type, inFrame(off), r)
	return off
}

// variables gives the variables their places and makes the ones zero that
// may be read before they are written. Those lie side by side, so that they
// are made zero together.
func (g *Gen) variables() {
	start := g.alloc(0, 8)
	for _, l := range g.fn.Locals {
		if s := g.vars.Slots[l]; s.Zero {
			s.Off = g.allocFor(l.Type)
		}
	}
	if end := g.alloc(0, 8); end != start {
		g.zero(inFrame(end), int64(start-end), 8)
	}
	for _, l := range g.fn.Locals {
		if s := g.vars.Slots[l]; !s.Zero {
			s.Off = g.allocFor(l.Type)
		}
	}
}
