package amd64

import (
	"encoding/binary"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/cpu"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/native/walk"
	"github.com/rm4n0s/varemara/internal/obj/dwarf"
	"github.com/rm4n0s/varemara/internal/rewrite"
	varesource "github.com/rm4n0s/varemara/internal/source"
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

// A Gen writes functions into Buf, one after the other.
type Gen struct {
	Buf Buf
	// Notes, when it is not nil, gets what a debugger needs of each function
	// that is written (SPEC §25.5).
	Notes *Notes
	// Checked makes Func write the shapes of the checked mode (SPEC §22.4,
	// shapes), which have no notes and use no instruction that only some
	// processors have.
	Checked bool

	// Stack is how much stack the function that Func wrote last takes.
	Stack walk.Frame

	// Track makes Func note the calls and the loops of the function, into Flow.
	Track bool
	Flow  walk.Flow

	// Rules is the table of the rewrite rules (SPEC §22.6). With Checked nothing
	// asks it.
	Rules  rewrite.Table
	shapes shapes
	flow   *walk.Tracker // nil without Track
	syms   Symbols
	check  *lower.Func // what a Panic calls, or nil

	assumed cpu.Features // what every function may use (SPEC §5.4, -cpu)

	fn   *lower.Func
	body dwarf.FrameRule // the rule of the frame while the body of the function runs
	// bodyPending says that no statement of the function has started yet: the
	// next place of the source is where its prologue ends (SPEC §25.5).
	bodyPending bool
	vars        walk.Vars
	labels      []openLabel
	cold        []coldPanic
	coldNow     bool // the code being written is a check that stands behind the function

	frame    int32 // the bytes of the frame that are given out, below rbp
	maxFrame int32
	out      int32 // the bytes for arguments on the stack, at the lower end of the frame
	sret     int32 // where the address for a large result is kept, below rbp
	missing  string

	// wide says that the function has vectors of 256 bits: its frame is
	// aligned to 32 bytes. It is found out on the way, and the function is
	// then written once more from the start: most have none.
	wide     bool
	needWide bool

	// What the function may use besides SSE2 (SPEC §5.4). With AVX2 it has
	// the others, and every instruction on an xmm register has a VEX prefix.
	ssse3, sse41, sse42, avx2 bool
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
	from  lower.Stmt // the statement that it is for: the Panic, or the NilCheck that it was made of
}

// NewGen returns a generator for the functions of a program. check is the
// function of the runtime that a Panic calls; without one a Panic is an
// instruction that the processor refuses. assumed is what every function may
// use besides the instructions of all processors.
func NewGen(syms Symbols, check *lower.Func, assumed cpu.Features) *Gen {
	return &Gen{syms: syms, check: check, assumed: assumed, vars: walk.NewVars()}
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

// Func writes the code of f at the end of the buffer. It fails with the tag
// NativeNotYet, and the name of the construct, for what the generator cannot
// do yet.
func (g *Gen) Func(f *lower.Func) error {
	if g.flow = nil; g.Track {
		g.flow = &walk.Tracker{}
	}
	if g.Checked {
		g.Buf.SetAVX(false)
		g.shapes.buf, g.shapes.syms, g.shapes.check = &g.Buf, g.syms, g.check
		g.shapes.flow = g.flow
		err := g.shapes.function(f)
		g.Stack, g.Flow = g.shapes.stack, g.flow.Done(g.Buf.backs)
		return err
	}
	start, fixups := len(g.Buf.Code), len(g.Buf.Fixups)
	lines, frame, vars := g.Notes.Mark()
	g.wide, g.needWide = false, false
	g.write(f)
	if g.needWide {
		g.Buf.Code, g.Buf.Fixups = g.Buf.Code[:start], g.Buf.Fixups[:fixups]
		g.Notes.Cut(lines, frame, vars)
		g.Buf.DropLabels()
		g.wide, g.needWide = true, false
		g.write(f)
	}
	if err := g.Buf.FinishLabels(); err != nil {
		return err
	}
	if g.missing != "" {
		return errors.New(TagNativeNotYet, "the native backend cannot build this program yet", "function", f.Name, "construct", g.missing)
	}
	return nil
}

// write writes the code of f, with the frame that g.wide says. It stops early
// when that has to be another one.
func (g *Gen) write(f *lower.Func) {
	g.fn = f
	g.missing = ""
	firstLine := 0
	if g.Notes != nil {
		firstLine = len(g.Notes.Lines)
	}
	g.flow.Begin(g.Buf.Len())
	g.Buf.TrackBacks(g.flow != nil)
	g.setCPU(f)
	g.frame, g.maxFrame, g.out, g.sret = 0, 0, 0, 0
	g.labels = g.labels[:0]
	g.cold = g.cold[:0]
	g.vars.Scan(f)

	b := &g.Buf
	g.body = dwarf.RuleFramed
	g.bodyPending = false
	g.note(f.Pos)
	g.Notes.Rule(b.Len(), dwarf.RuleEntry)
	b.Push(RBP)
	g.Notes.Rule(b.Len(), dwarf.RulePushed)
	// The size of the frame is known at the end.
	if g.wide {
		// rbp is a multiple of 32, and what rsp was is kept below it.
		g.body = dwarf.RuleWide
		b.MovRR(W64, R11, RSP)
		b.MovRR(W64, RBP, RSP)
		b.AluRI(AND, W64, RBP, -32)
		b.Lea(RSP, MemB(RBP, -0x7fffffff))
		g.Notes.Rule(b.Len(), dwarf.RuleSaved)
	} else {
		b.MovRR(W64, RBP, RSP)
		g.Notes.Rule(b.Len(), dwarf.RuleFramed)
		b.AluRI(SUB, W64, RSP, 0x7fffffff)
	}
	sizeAt := b.Len() - 4
	b.stack = depth{}
	if g.wide {
		b.MovMR(W64, MemB(RBP, g.alloc(8, 8)), R11)
		g.Notes.Rule(b.Len(), dwarf.RuleWide)
	}
	g.params()
	g.variables()
	if g.needWide {
		return
	}
	// What stands behind the prologue is the code that the compiler wrote for
	// the function; a debugger that is asked to stop in it stops at the first
	// statement of the source.
	g.bodyPending = true
	bodyAt := b.Len()
	g.stmts(f.Body)
	if g.bodyPending && g.Notes != nil && f.Pos.IsValid() {
		// A function without a statement of the source, as one that the
		// compiler wrote is: the body starts where the prologue ends, and is
		// on the line of the name.
		g.Notes.Lines = append(g.Notes.Lines, walk.LineNote{Off: bodyAt, Pos: f.Pos, BodyStart: true})
	}
	if n := len(f.Body); n == 0 || !leaves(f.Body[n-1]) {
		g.leave()
	}
	g.Notes.AddVars(f, &g.vars, g.wide, firstLine, b.Len())
	for i := 0; i < len(g.cold); i++ {
		b.Bind(g.cold[i].at)
		g.coldNow = true
		g.note(g.cold[i].panic.Pos())
		g.flow.Statement(g.cold[i].from)
		g.panicNow(g.cold[i].panic)
		g.coldNow = false
	}
	size := (g.maxFrame + g.out + 15) &^ 15
	g.Stack = b.stack.frameOf(size, g.wide)
	g.Flow = g.flow.Done(b.backs)
	if g.wide {
		size = -size
	}
	binary.LittleEndian.PutUint32(b.Code[sizeAt:], uint32(size))
}

// leave returns from the function.
func (g *Gen) leave() {
	b := &g.Buf
	g.clearUpper()
	if g.wide {
		b.MovRM(W64, RSP, MemB(RBP, -8))
		g.Notes.Rule(b.Len(), dwarf.RulePushed)
		b.Pop(RBP)
		b.stack.now += wordSize // it is the push of the prologue
	} else {
		b.Leave()
	}
	g.Notes.Rule(b.Len(), dwarf.RuleEntry)
	b.Ret()
	g.Notes.Rule(b.Len(), g.body)
}

// leaves reports whether nothing runs after the statement s in its function.
func leaves(s lower.Stmt) bool {
	switch s.(type) {
	case *lower.Return, *lower.Panic:
		return true
	}
	return false
}

// setCPU notes what the function may use.
func (g *Gen) setCPU(f *lower.Func) {
	have := f.CPU | g.assumed
	if have != 0 {
		have = have.All()
	}
	g.ssse3, g.sse41, g.sse42, g.avx2 = have.Has(cpu.SSSE3), have.Has(cpu.SSE41), have.Has(cpu.SSE42), have.Has(cpu.AVX2)
	g.Buf.SetAVX(g.avx2)
}

// clearUpper makes the upper halves of the ymm registers zero in a function
// that used them, before other code runs: that may have instructions without a
// VEX prefix, which are slow otherwise.
func (g *Gen) clearUpper() {
	if g.wide && g.avx2 {
		g.Buf.Vzeroupper()
	}
}

// notYet remembers the first construct that the generator cannot do.
func (g *Gen) notYet(what string) {
	if g.missing == "" {
		g.missing = what
	}
}

// alloc gives out a place in the frame and returns where it is, from rbp.
func (g *Gen) alloc(size, align int64) int32 {
	end, ok := walk.InFrame(g.frame, size, align)
	if !ok {
		g.notYet(walk.LargeFrame)
	}
	g.frame = end
	g.maxFrame = max(g.maxFrame, g.frame)
	return -g.frame
}

// allocFor returns a place in the frame for a value of the type t. The frame
// is aligned to 16 bytes, which only a vector of 256 bits exceeds, and what
// has one in it.
func (g *Gen) allocFor(t lower.Type) int32 {
	align := max(lower.Alignof(t), 1)
	if align > 16 && !g.wide {
		g.needWide = true
	}
	return g.alloc(lower.Sizeof(t), align)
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
		s := g.vars.Slots[p]
		c := classOf(p.Type)
		if c == classNone {
			s.Off = g.alloc(0, 1)
			continue
		}
		loc := w.next(c)
		switch {
		case c == classMem:
			s.Off = g.saveParam(loc)
			s.ByAddr = true
		case loc.stack >= 0:
			s.Off = g.stackParam(loc)
		case c == classFloat:
			s.Off = g.allocFor(p.Type)
			b.MovMX(width(p.Type), MemB(RBP, s.Off), loc.xreg)
		default:
			s.Off = g.allocFor(p.Type)
			b.MovMR(width(p.Type), MemB(RBP, s.Off), loc.reg)
		}
	}
	if len(g.fn.Params) <= 1 && result {
		g.sret = g.saveParam(w.next(classMem))
	}
	// A function that changes a large parameter works on a copy of it: what
	// it was given belongs to its caller.
	for _, p := range g.fn.Params {
		s := g.vars.Slots[p]
		if s.ByAddr && (s.Written || s.Addressed) {
			off := g.allocFor(p.Type)
			b.MovRM(W64, RAX, MemB(RBP, s.Off))
			g.copy(MemB(RBP, off), MemB(RAX, 0), lower.Sizeof(p.Type))
			s.Off, s.ByAddr = off, false
		}
	}
}

// saveParam stores an address that came as an argument, and returns where.
func (g *Gen) saveParam(loc argLoc) int32 {
	if loc.stack >= 0 {
		return g.stackParam(loc)
	}
	off := g.alloc(8, 8)
	g.Buf.MovMR(W64, MemB(RBP, off), loc.reg)
	return off
}

// stackParam returns where an argument is that came on the stack. With a wide
// frame its distance from rbp is not known, and it is copied: r11 has what
// rsp was after the first instruction.
func (g *Gen) stackParam(loc argLoc) int32 {
	if !g.wide {
		return 16 + loc.stack
	}
	off := g.alloc(8, 8)
	g.Buf.MovRM(W64, RAX, MemB(R11, 16+loc.stack))
	g.Buf.MovMR(W64, MemB(RBP, off), RAX)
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
		g.zero(MemB(RBP, -g.frame), int64(size))
	}
	for _, l := range g.fn.Locals {
		if s := g.vars.Slots[l]; !s.Zero {
			s.Off = g.allocFor(l.Type)
		}
	}
}

// note notes that a statement at pos starts here. A position that is none is
// no place: the code that the compiler wrote stays with the statement before
// it.
func (g *Gen) note(pos varesource.Pos) {
	if g.Notes == nil || !pos.IsValid() {
		return
	}
	g.Notes.Lines = append(g.Notes.Lines, walk.LineNote{Off: g.Buf.Len(), Pos: pos, BodyStart: g.bodyPending, Cold: g.coldNow})
	g.bodyPending = false
}
