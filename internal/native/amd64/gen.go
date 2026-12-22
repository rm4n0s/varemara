package amd64

import (
	"encoding/binary"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/cpu"
	"github.com/rm4n0s/varemara/internal/lower"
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

// Symbols gives the number of every function, global and piece of data that
// the code names: what a Fixup refers to.
type Symbols interface {
	Symbol(x any) int32 // x is a *lower.Func, a *lower.Global, a *lower.Data or FeaturesFunc
}

// FeaturesFunc is the name of the function that returns what the processor has
// (lower.CPUFeatures). The program brings it with it when a function asks.
const FeaturesFunc = "vr_cpu_features"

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
	Stack Frame

	// Track makes Func note the calls and the loops of the function, into Flow.
	Track bool
	Flow  Flow

	// Rules is the table of the rewrite rules (SPEC §22.6). With Checked nothing
	// asks it.
	Rules  rewrite.Table
	shapes shapes
	flow   *tracker // nil without Track
	syms   Symbols
	check  *lower.Func // what a Panic calls, or nil

	assumed cpu.Features // what every function may use (SPEC §5.4, -cpu)

	fn   *lower.Func
	body dwarf.FrameRule // the rule of the frame while the body of the function runs
	// bodyPending says that no statement of the function has started yet: the
	// next place of the source is where its prologue ends (SPEC §25.5).
	bodyPending bool
	locals      map[*lower.Local]*slot
	slots       []slot // the memory behind locals, used again for every function
	blocks      []bool // see scan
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
	from  lower.Stmt // the statement that it is for: the Panic, or the NilCheck that it was made of
}

// NewGen returns a generator for the functions of a program. check is the
// function of the runtime that a Panic calls; without one a Panic is an
// instruction that the processor refuses. assumed is what every function may
// use besides the instructions of all processors.
func NewGen(syms Symbols, check *lower.Func, assumed cpu.Features) *Gen {
	return &Gen{syms: syms, check: check, assumed: assumed, locals: map[*lower.Local]*slot{}}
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
	if g.flow = nil; g.Track {
		g.flow = &tracker{}
	}
	if g.Checked {
		g.Buf.SetAVX(false)
		g.shapes.buf, g.shapes.syms, g.shapes.check = &g.Buf, g.syms, g.check
		g.shapes.flow = g.flow
		err := g.shapes.function(f)
		g.Stack, g.Flow = g.shapes.stack, g.flow.done(&g.Buf)
		return err
	}
	start, fixups := len(g.Buf.Code), len(g.Buf.Fixups)
	lines, frame, vars := g.Notes.mark()
	g.wide, g.needWide = false, false
	g.write(f)
	if g.needWide {
		g.Buf.Code, g.Buf.Fixups = g.Buf.Code[:start], g.Buf.Fixups[:fixups]
		g.Notes.cut(lines, frame, vars)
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
	g.flow.begin(&g.Buf)
	g.setCPU(f)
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
	g.body = dwarf.RuleFramed
	g.bodyPending = false
	g.note(f.Pos)
	g.Notes.rule(b.Len(), dwarf.RuleEntry)
	b.Push(RBP)
	g.Notes.rule(b.Len(), dwarf.RulePushed)
	// The size of the frame is known at the end.
	if g.wide {
		// rbp is a multiple of 32, and what rsp was is kept below it.
		g.body = dwarf.RuleWide
		b.MovRR(W64, R11, RSP)
		b.MovRR(W64, RBP, RSP)
		b.AluRI(AND, W64, RBP, -32)
		b.Lea(RSP, MemB(RBP, -0x7fffffff))
		g.Notes.rule(b.Len(), dwarf.RuleSaved)
	} else {
		b.MovRR(W64, RBP, RSP)
		g.Notes.rule(b.Len(), dwarf.RuleFramed)
		b.AluRI(SUB, W64, RSP, 0x7fffffff)
	}
	sizeAt := b.Len() - 4
	b.stack = depth{}
	if g.wide {
		b.MovMR(W64, MemB(RBP, g.alloc(8, 8)), R11)
		g.Notes.rule(b.Len(), dwarf.RuleWide)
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
		g.Notes.Lines = append(g.Notes.Lines, LineNote{Off: bodyAt, Pos: f.Pos, BodyStart: true})
	}
	if n := len(f.Body); n == 0 || !leaves(f.Body[n-1]) {
		g.leave()
	}
	g.noteVars(f, firstLine, b.Len())
	for i := 0; i < len(g.cold); i++ {
		b.Bind(g.cold[i].at)
		g.coldNow = true
		g.note(g.cold[i].panic.Pos())
		g.flow.statement(g.cold[i].from)
		g.panicNow(g.cold[i].panic)
		g.coldNow = false
	}
	size := (g.maxFrame + g.out + 15) &^ 15
	g.Stack = b.stack.frameOf(size, g.wide)
	g.Flow = g.flow.done(b)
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
		g.Notes.rule(b.Len(), dwarf.RulePushed)
		b.Pop(RBP)
		b.stack.now += wordSize // it is the push of the prologue
	} else {
		b.Leave()
	}
	g.Notes.rule(b.Len(), dwarf.RuleEntry)
	b.Ret()
	g.Notes.rule(b.Len(), g.body)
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
	end, ok := inFrame(g.frame, size, align)
	if !ok {
		g.notYet(largeFrame)
	}
	g.frame = end
	g.maxFrame = max(g.maxFrame, g.frame)
	return -g.frame
}

// largeFrame is the construct that no stack has the room for.
const largeFrame = "a function with more than 1 GB of variables"

// inFrame returns where a place of the frame ends, below rbp, when the frame
// has the given bytes already, and false when that is too far for an
// instruction.
func inFrame(frame int32, size, align int64) (int32, bool) {
	if size > farthest || int64(frame)+size+align > farthest {
		return frame, false
	}
	return int32((int64(frame) + size + align - 1) / align * align), true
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
			s.off = g.stackParam(loc)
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

// Notes are what a debugger needs of the code that a generator wrote
// (SPEC §25.5), by the offsets of the code in its buffer: the place in the
// source of each statement, and how the frame of the caller is found.
type Notes struct {
	Lines []LineNote
	Frame []FrameNote
	Vars  []VarNote
}

// A VarNote says where a parameter or a variable of the source lives, and
// where in the code its name is visible (SPEC §25.5).
type VarNote struct {
	Debug *lower.VarDebug
	// Off is where its place in the frame is, from rbp. Indirect says that the
	// place holds the address of the value, as for a parameter that is a
	// struct (SPEC §16.4).
	Off      int32
	Indirect bool
	// Wide says that the frame of the function is aligned to 32 bytes: its
	// places are known from rbp only, not from the address of the frame.
	Wide bool
	// Low and High are the first byte of the code where the name is visible
	// and the one behind its last, or both 0 for the whole function.
	Low, High int
}

// A LineNote says that the instruction at Off starts a statement of the source
// at Pos. BodyStart is the first instruction after the prologue.
type LineNote struct {
	Off       int
	Pos       varesource.Pos
	BodyStart bool
	// Cold marks the code of a check that stands behind the function.
	Cold bool
}

// A FrameNote says that the rule holds from Off on.
type FrameNote struct {
	Off  int
	Rule dwarf.FrameRule
}

// mark returns how much there is of each note now. It is safe on nil.
func (n *Notes) mark() (lines, frame, vars int) {
	if n == nil {
		return 0, 0, 0
	}
	return len(n.Lines), len(n.Frame), len(n.Vars)
}

// cut forgets the notes after the marks: the code that they were for is gone.
func (n *Notes) cut(lines, frame, vars int) {
	if n != nil {
		n.Lines, n.Frame, n.Vars = n.Lines[:lines], n.Frame[:frame], n.Vars[:vars]
	}
}

// noteVars notes the places of the parameters and the variables that the
// source declared, once the function is written: bodyEnd is the end of its
// code, not counting the checks that stand behind it, and firstLine is where
// the places of its statements start among the notes. A name is visible where
// the statements of its scope are: from the first one that stands at or
// after its declaration to the first one behind the end of its block, and the
// code that the compiler wrote between them. A name whose scope has no
// statement is not noted: nothing can stop there.
func (g *Gen) noteVars(f *lower.Func, firstLine, bodyEnd int) {
	if g.Notes == nil {
		return
	}
	lines := g.Notes.Lines[firstLine:]
	note := func(l *lower.Local) {
		d := l.Debug
		s := g.locals[l]
		if d == nil || s == nil || lower.Sizeof(l.Type) == 0 {
			return
		}
		n := VarNote{Debug: d, Off: s.off, Indirect: s.byAddr, Wide: g.wide}
		if d.From.IsValid() {
			first := -1
			for i, line := range lines {
				if line.Pos >= d.From && line.Pos <= d.To && line.Off < bodyEnd {
					first = i
					break
				}
			}
			if first < 0 {
				return
			}
			n.Low, n.High = lines[first].Off, bodyEnd
			for _, line := range lines[first+1:] {
				if line.Pos > d.To {
					n.High = min(line.Off, bodyEnd)
					break
				}
			}
			if n.High <= n.Low {
				return
			}
		}
		g.Notes.Vars = append(g.Notes.Vars, n)
	}
	for _, l := range f.Params {
		note(l)
	}
	for _, l := range f.Locals {
		note(l)
	}
}

// note notes that a statement at pos starts here. A position that is none is
// no place: the code that the compiler wrote stays with the statement before
// it.
func (g *Gen) note(pos varesource.Pos) {
	if g.Notes == nil || !pos.IsValid() {
		return
	}
	g.Notes.Lines = append(g.Notes.Lines, LineNote{Off: g.Buf.Len(), Pos: pos, BodyStart: g.bodyPending, Cold: g.coldNow})
	g.bodyPending = false
}

// rule notes the frame rule that holds from off. It is safe on nil.
func (n *Notes) rule(off int, r dwarf.FrameRule) {
	if n != nil {
		n.Frame = append(n.Frame, FrameNote{off, r})
	}
}
