package amd64

import (
	"encoding/binary"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/lower"
)

// The generator writes the machine code of one function after the other
// (SPEC §16.4). It is made to be fast, not to write fast code: every
// parameter and variable has a place in the frame of its function, the value
// of an expression is worked out in rax, with rcx, rdx and r11 beside it and
// the stack for what must wait, and nothing stays in a register from one
// statement to the next.
//
// What rax holds is always the whole value: an integer that is smaller than
// 64 bits is extended, with its sign when its type has one and with zeros
// otherwise. An operation that can leave the range of its type is followed
// by an instruction that extends the result again.

// Symbols gives the number of every function, global and piece of data that
// the code names: what a Fixup refers to.
type Symbols interface {
	Symbol(x any) int32 // x is a *lower.Func, a *lower.Global or a *lower.Data
}

// A Gen writes functions into Buf, one after the other.
type Gen struct {
	Buf   Buf
	syms  Symbols
	check *lower.Func // what a Panic calls, or nil

	fn     *lower.Func
	locals map[*lower.Local]*slot
	slots  []slot // the memory behind locals, used again for every function
	blocks []bool // see scan
	labels []openLabel
	cold   []coldPanic

	frame    int32 // the bytes of the frame that are given out, below rbp
	maxFrame int32
	out      int32 // the bytes for arguments on the stack, at the lower end of the frame
	sret     int32 // where the address for a large result is kept, below rbp
	missing  string
}

// A slot is where a parameter or a variable lives.
type slot struct {
	off       int32 // from rbp
	byAddr    bool  // the slot holds the address of the value: a large parameter
	addressed bool  // the program has a pointer to it, or may write to it in parts
	written   bool  // something is assigned to it
	seen      bool
	zero      bool // it may be read before it is written: it starts as zero
	block     int  // the block that its first write stands in
}

type openLabel struct {
	label *lower.Label
	at    Label
}

// A coldPanic is a Panic whose code stands at the end of its function, out of
// the way of the code that runs.
type coldPanic struct {
	at    Label
	panic *lower.Panic
}

// NewGen returns a generator for the functions of a program. check is the
// function of the runtime that a Panic calls; without one a Panic is an
// instruction that the processor refuses.
func NewGen(syms Symbols, check *lower.Func) *Gen {
	return &Gen{syms: syms, check: check, locals: map[*lower.Local]*slot{}}
}

// A class says how a value is handled.
type class uint8

const (
	classNone  class = iota // it has no bytes: nothing is passed or stored
	classInt                // an integer, a truth value or a pointer, in rax
	classFloat              // a float, in xmm0
	classMem                // a struct or an array, handled by its address
)

func classOf(t lower.Type) class {
	switch t.(type) {
	case nil:
		return classNone
	case *lower.Int, *lower.Bool, *lower.Ptr, *lower.FuncPtr:
		return classInt
	case *lower.Float:
		return classFloat
	}
	if lower.Sizeof(t) == 0 {
		return classNone
	}
	return classMem
}

// width returns the width of a value of the class classInt or classFloat.
func width(t lower.Type) Width {
	switch t := t.(type) {
	case *lower.Int:
		return widthOf(t.Bits)
	case *lower.Float:
		return widthOf(t.Bits)
	case *lower.Bool:
		return W8
	}
	return W64
}

func widthOf(bits int) Width {
	switch bits {
	case 8:
		return W8
	case 16:
		return W16
	case 32:
		return W32
	}
	return W64
}

func signed(t lower.Type) bool {
	i, ok := t.(*lower.Int)
	return ok && i.Signed
}

// Func writes the code of f at the end of the buffer. It fails with the tag
// NativeNotYet, and the name of the construct, for what the generator cannot
// do yet.
func (g *Gen) Func(f *lower.Func) error {
	g.fn = f
	g.missing = ""
	g.frame, g.maxFrame, g.out, g.sret = 0, 0, 0, 0
	g.labels = g.labels[:0]
	g.cold = g.cold[:0]
	clear(g.locals)
	if need := len(f.Params) + len(f.Locals); cap(g.slots) < need {
		g.slots = make([]slot, need)
	}
	g.slots = g.slots[:0]
	for _, l := range f.Params {
		g.slots = append(g.slots, slot{seen: true})
		g.locals[l] = &g.slots[len(g.slots)-1]
	}
	for _, l := range f.Locals {
		g.slots = append(g.slots, slot{})
		g.locals[l] = &g.slots[len(g.slots)-1]
	}
	g.scan(f)

	b := &g.Buf
	b.Push(RBP)
	b.MovRR(W64, RBP, RSP)
	// The size of the frame is known at the end.
	b.AluRI(SUB, W64, RSP, 0x7fffffff)
	sizeAt := b.Len() - 4
	g.params()
	g.variables()
	g.stmts(f.Body)
	if n := len(f.Body); n == 0 || !leaves(f.Body[n-1]) {
		b.Leave()
		b.Ret()
	}
	for i := 0; i < len(g.cold); i++ {
		b.Bind(g.cold[i].at)
		g.panicNow(g.cold[i].panic)
	}
	if err := b.FinishLabels(); err != nil {
		return err
	}

	size := (g.maxFrame + g.out + 15) &^ 15
	binary.LittleEndian.PutUint32(b.Code[sizeAt:], uint32(size))
	if g.missing != "" {
		return errors.New(TagNativeNotYet, "the native backend cannot build this program yet", "function", f.Name, "construct", g.missing)
	}
	return nil
}

// leaves reports whether nothing runs after the statement s in its function.
func leaves(s lower.Stmt) bool {
	switch s.(type) {
	case *lower.Return, *lower.Panic:
		return true
	}
	return false
}

// notYet remembers the first construct that the generator cannot do.
func (g *Gen) notYet(what string) {
	if g.missing == "" {
		g.missing = what
	}
}

// alloc gives out a place in the frame and returns where it is, from rbp.
func (g *Gen) alloc(size, align int64) int32 {
	g.frame = int32((int64(g.frame) + size + align - 1) / align * align)
	g.maxFrame = max(g.maxFrame, g.frame)
	return -g.frame
}

// allocFor returns a place in the frame for a value of the type t. The frame
// is aligned to 16 bytes, which no type of the lowered form exceeds.
func (g *Gen) allocFor(t lower.Type) int32 {
	return g.alloc(lower.Sizeof(t), max(lower.Alignof(t), 1))
}

// The registers of the calling convention of the System V ABI, for numbers
// and pointers. The context is the first argument. The address for a large
// result comes next, then the parameters. A struct or an array is passed as
// the address of it.
var intArgs = [...]Reg{RDI, RSI, RDX, RCX, R8, R9}

const floatArgs = 8 // xmm0 to xmm7

// An argLoc is where an argument is when a function starts.
type argLoc struct {
	reg   Reg   // for classInt and classMem, or NoReg
	xreg  XReg  // for classFloat, when reg is NoReg and stack is below 0
	stack int32 // the offset in the area of the arguments on the stack, or -1
}

// An argWalk gives out the places of arguments, in their order.
type argWalk struct {
	ints, floats int
	stack        int32
}

func (w *argWalk) next(c class) argLoc {
	switch {
	case c == classFloat && w.floats < floatArgs:
		w.floats++
		return argLoc{reg: NoReg, xreg: XReg(w.floats - 1), stack: -1}
	case c != classFloat && w.ints < len(intArgs):
		w.ints++
		return argLoc{reg: intArgs[w.ints-1], stack: -1}
	}
	w.stack += 8
	return argLoc{reg: NoReg, stack: w.stack - 8}
}

// params stores what the registers of the arguments hold into the frame.
func (g *Gen) params() {
	b := &g.Buf
	var w argWalk
	result := classOf(g.fn.Result) == classMem
	for i, p := range g.fn.Params {
		if i == 1 && result {
			g.sret = g.saveParam(w.next(classMem))
		}
		s := g.locals[p]
		c := classOf(p.Type)
		if c == classNone {
			s.off = g.alloc(0, 1)
			continue
		}
		loc := w.next(c)
		switch {
		case c == classMem:
			s.off = g.saveParam(loc)
			s.byAddr = true
		case loc.stack >= 0:
			s.off = 16 + loc.stack
		case c == classFloat:
			s.off = g.allocFor(p.Type)
			b.MovMX(width(p.Type), MemB(RBP, s.off), loc.xreg)
		default:
			s.off = g.allocFor(p.Type)
			b.MovMR(width(p.Type), MemB(RBP, s.off), loc.reg)
		}
	}
	if len(g.fn.Params) <= 1 && result {
		g.sret = g.saveParam(w.next(classMem))
	}
	// A function that changes a large parameter works on a copy of it: what
	// it was given belongs to its caller.
	for _, p := range g.fn.Params {
		s := g.locals[p]
		if s.byAddr && (s.written || s.addressed) {
			off := g.allocFor(p.Type)
			b.MovRM(W64, RAX, MemB(RBP, s.off))
			g.copy(MemB(RBP, off), MemB(RAX, 0), lower.Sizeof(p.Type))
			s.off, s.byAddr = off, false
		}
	}
}

// saveParam stores an address that came as an argument, and returns where.
func (g *Gen) saveParam(loc argLoc) int32 {
	if loc.stack >= 0 {
		return 16 + loc.stack
	}
	off := g.alloc(8, 8)
	g.Buf.MovMR(W64, MemB(RBP, off), loc.reg)
	return off
}

// variables gives the variables their places and makes the ones zero that
// may be read before they are written. Those lie side by side, so that they
// are made zero together.
func (g *Gen) variables() {
	start := g.frame
	for _, l := range g.fn.Locals {
		if s := g.locals[l]; s.zero {
			s.off = g.allocFor(l.Type)
		}
	}
	if size := g.frame - start; size > 0 {
		g.zero(MemB(RBP, -g.frame), int64(size))
	}
	for _, l := range g.fn.Locals {
		if s := g.locals[l]; !s.zero {
			s.off = g.allocFor(l.Type)
		}
	}
}

// TagNativeNotYet is the tag of the error of a program that the native
// backend cannot build yet.
const TagNativeNotYet = "NativeNotYet"
