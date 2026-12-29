package arm64

import (
	"encoding/binary"

	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/native/walk"
	"github.com/rm4n0s/varemara/internal/obj/dwarf"
)

// The frame of a function, from the lowest address up:
//
//	sp      the arguments on the stack of the calls that the function makes
//	x29     what x29 and x30 were
//	x29+16  the parameters, the variables and what a statement keeps
//	        what sp was, with the arguments that the function got on the stack
//
// The lower bits of a distance from x29 are never negative, so an instruction
// reaches 32 KB of variables. How large the frame is, is known when the function
// is written: the instructions at its start and at each return have the number
// filled in then. When it does not fit there, or a variable needs an alignment
// above 16, the function is written again with the large frame, whose start works
// it out in registers and keeps what sp was at x29+16.

// saved is the number of bytes at x29 that hold registers.
const saved = 16

// patches are the places in the code of a function that wait for the size of its
// frame.
type patches struct {
	enter int   // the first instruction of the function, or of the two Mov32 of a large frame
	out   int   // the second Mov32
	leave []int // each add to sp
}

// enter writes the start of the function. x17 is what sp was when the function got
// arguments on the stack, or has the large frame.
func (g *Gen) enter() {
	b := &g.Buf
	g.patches.leave = g.patches.leave[:0]
	g.rule(dwarf.RuleEntry)
	if !g.large {
		g.body = dwarf.RuleFramed
		if g.stackParams() {
			b.MovSP(X17, SP)
		}
		g.patches.enter = b.Len()
		b.AddI(W64, SP, SP, -saved)
		g.rule(dwarf.RuleMoved)
		b.Stp(FP, LR, MemB(SP, 0))
		g.rule(dwarf.RulePushed)
		b.MovSP(FP, SP)
		g.rule(dwarf.RuleFramed)
		return
	}
	g.body = dwarf.RuleWide
	b.MovSP(X17, SP)
	g.rule(dwarf.RuleSaved)
	g.patches.enter = b.Mov32(X16, 0)
	b.RRR(SUB, W64, X16, X17, X16)
	b.LogicI(AND, W64, X16, X16, ^uint64(largeAlign-1))
	b.MovSP(SP, X16)
	g.patches.out = b.Mov32(X15, 0)
	b.RRR(ADD, W64, X15, X16, X15)
	b.Stp(FP, LR, MemB(X15, 0))
	b.Str(W64, X17, MemB(X15, int64(g.alloc(8, 8))))
	b.MovR(FP, X15)
	g.rule(dwarf.RuleWide)
}

// rule notes the rule of the frame that holds from here on.
func (g *Gen) rule(r dwarf.FrameRule) { g.Notes.Rule(g.Buf.Len(), r) }

// largeAlign is what the address in x29 is a multiple of in a large frame.
const largeAlign = 32

// leave returns from the function.
func (g *Gen) leave() {
	b := &g.Buf
	if g.large {
		b.Ldr(W64, false, X17, MemB(FP, saved))
		b.Ldp(FP, LR, MemB(FP, 0))
		g.rule(dwarf.RuleSaved)
		b.MovSP(SP, X17)
	} else {
		b.Ldp(FP, LR, MemB(FP, 0))
		g.rule(dwarf.RuleMoved)
		g.patches.leave = append(g.patches.leave, b.Len())
		b.AddI(W64, SP, SP, saved)
	}
	g.rule(dwarf.RuleEntry)
	b.Ret()
	g.rule(g.body)
}

// size returns the size of the frame of a function whose frame is not a large one.
func (g *Gen) size() int32 { return (g.out + saved + g.maxFrame + 15) &^ 15 }

// finishFrame fills in the size of the frame.
func (g *Gen) finishFrame() {
	b := &g.Buf
	if g.large {
		g.out = (g.out + largeAlign - 1) &^ (largeAlign - 1)
		size := g.out + saved + g.maxFrame
		b.Patch32(g.patches.enter, uint32(size))
		b.Patch32(g.patches.out, uint32(g.out))
		// sp was a multiple of 16 and is one of largeAlign.
		g.Stack = walk.Frame{Size: (size + largeAlign - 1) &^ 15, Pushed: g.pushed}
		return
	}
	size := g.size()
	if size > 4095 || g.out > 504 {
		g.needLarge = true
		return
	}
	g.Stack = walk.Frame{Size: size, Pushed: g.pushed}
	add := func(at int, bits uint32) {
		binary.LittleEndian.PutUint32(b.Code[at:], binary.LittleEndian.Uint32(b.Code[at:])+bits)
	}
	add(g.patches.enter, uint32(size-saved)<<10)
	add(g.patches.enter+4, uint32(g.out/8)<<15)
	add(g.patches.enter+8, uint32(g.out)<<10)
	for _, at := range g.patches.leave {
		add(at, uint32(size-saved)<<10)
	}
}

// alloc gives out a place in the frame and returns where it is, from x29.
func (g *Gen) alloc(size, align int64) int32 {
	if align > 16 && !g.large {
		g.needLarge = true
	}
	// The place starts at a multiple of the alignment from x29, and not from the
	// first byte behind the registers.
	at := (int64(saved)+int64(g.frame)+align-1)/align*align - saved
	if size > walk.Farthest || at+size > walk.Farthest {
		g.notYet(walk.LargeFrame)
		return saved
	}
	g.frame = int32(at + size)
	g.maxFrame = max(g.maxFrame, g.frame)
	return saved + int32(at)
}

// allocFor returns a place in the frame for a value of the type t.
func (g *Gen) allocFor(t lower.Type) int32 {
	return g.alloc(lower.Sizeof(t), max(lower.Alignof(t), 1))
}

// inFrame returns the memory at a distance from x29.
func inFrame(off int32) Mem { return MemB(FP, int64(off)) }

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

// The registers of the calling convention of Arm (AAPCS64): x0 to x7 for numbers
// and pointers, and q0 to q7 for floats. The context is the first argument. The
// address for a large result comes next, then the parameters. A struct or an
// array is passed as the address of it. So no function of Varemara passes or
// returns a struct in the ways of C, and x8, which has the address of a large
// result there, is never used.
const (
	intArgs   = 8
	floatArgs = 8
)

// An argLoc is where an argument is when a function starts.
type argLoc struct {
	reg   Reg   // for an integer and an address, or NoReg
	freg  VReg  // for a float, when reg is NoReg and stack is below 0
	stack int32 // the offset in the area of the arguments on the stack, or -1
}

// An argWalk gives out the places of arguments, in their order.
type argWalk struct {
	darwin       bool
	ints, floats int
	stack        int32
}

func (w *argWalk) next(c walk.Class, t lower.Type) argLoc {
	switch {
	case c == walk.ClassFloat && w.floats < floatArgs:
		w.floats++
		return argLoc{reg: NoReg, freg: VReg(w.floats - 1), stack: -1}
	case c != walk.ClassFloat && w.ints < intArgs:
		w.ints++
		return argLoc{reg: X0 + Reg(w.ints-1), stack: -1}
	}
	if w.darwin && c != walk.ClassMem {
		return w.onStack(int32(lower.Sizeof(t)))
	}
	return w.onStack(8)
}

// eachParam calls f for every argument that the function gets, in their order:
// with nil for the address of a large result.
func (g *Gen) eachParam(f func(p *lower.Local, loc argLoc)) {
	w := argWalk{darwin: g.Darwin}
	result := walk.ClassOf(g.fn.Result) == walk.ClassMem
	for i, p := range g.fn.Params {
		if i == 1 && result {
			f(nil, w.next(walk.ClassMem, nil))
		}
		if c := walk.ClassOf(p.Type); c == walk.ClassNone {
			f(p, argLoc{reg: NoReg, stack: -1})
		} else {
			f(p, w.next(c, p.Type))
		}
	}
	if len(g.fn.Params) <= 1 && result {
		f(nil, w.next(walk.ClassMem, nil))
	}
}

// stackParams reports whether the function gets arguments on the stack.
func (g *Gen) stackParams() bool {
	if len(g.fn.Params) < intArgs {
		return false
	}
	any := false
	g.eachParam(func(_ *lower.Local, loc argLoc) { any = any || loc.stack >= 0 })
	return any
}

// params stores the arguments into the frame.
func (g *Gen) params() {
	b := &g.Buf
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
		case loc.stack >= 0 && g.Darwin:
			s.Off = g.allocFor(p.Type)
			g.load(p.Type, X15, MemB(X17, int64(loc.stack)))
			g.store(p.Type, inFrame(s.Off), X15)
		case loc.stack >= 0:
			s.Off = g.saveParam(loc) // the low bytes are the value
		case c == walk.ClassFloat:
			s.Off = g.allocFor(p.Type)
			b.FStr(width(p.Type), loc.freg, g.reach(inFrame(s.Off), width(p.Type), X16))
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
			g.load(lower.Uint64Type, X0, inFrame(s.Off))
			g.copy(inFrame(off), MemB(X0, 0), lower.Sizeof(p.Type))
			s.Off, s.ByAddr = off, false
		}
	}
}

// saveParam stores the 64 bits of an argument, and returns where.
func (g *Gen) saveParam(loc argLoc) int32 {
	off := g.alloc(8, 8)
	r := loc.reg
	if loc.stack >= 0 {
		r = X15
		g.load(lower.Uint64Type, r, MemB(X17, int64(loc.stack)))
	}
	g.store(lower.Uint64Type, inFrame(off), r)
	return off
}

// variables gives the variables their places and makes the ones zero that
// may be read before they are written. Those lie side by side, so that they
// are made zero together.
func (g *Gen) variables() {
	start := g.frame
	for _, l := range g.fn.Locals {
		if s := g.vars.Slots[l]; s.Zero {
			s.Off = g.allocFor(l.Type)
		}
	}
	if size := g.frame - start; size > 0 {
		g.zero(inFrame(saved+start), int64(size))
	}
	for _, l := range g.fn.Locals {
		if s := g.vars.Slots[l]; !s.Zero {
			s.Off = g.allocFor(l.Type)
		}
	}
}
