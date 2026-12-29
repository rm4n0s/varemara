package arm64

import (
	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/native/walk"
	"github.com/rm4n0s/varemara/internal/obj/dwarf"
	"github.com/rm4n0s/varemara/internal/rewrite"
	"github.com/rm4n0s/varemara/internal/source"
)

// The generator writes the machine code of one function after the other
// (SPEC §16.4), in the way of the one for x86-64: it is made to be fast, not to
// write fast code. Every parameter and variable has a place in the frame of its
// function, the value of an expression is worked out in x0, and nothing stays in
// a register from one statement to the next.
//
// What x0 holds is always the whole value: an integer that is smaller than
// 64 bits is extended, with its sign when its type has one and with zeros
// otherwise. An operation that can leave the range of its type is followed by an
// instruction that extends the result again.
//
// The registers:
//
//	x0              the value of an expression
//	x1              the right side of an operation, and the index of an address
//	x2              what is stored in a place whose address needs x0 and x1
//	x9, x10         the address of a place that waits while a value is worked out
//	x14, x15        the bytes and the count of a copy, the status of a stlxr
//	x16, x17        an address or a number that does not stand in an instruction
//	x0 to x7        the arguments of a call
//	x29, x30        the frame, and the address to return to
//	d0, d1          a float, and the right side of an operation on floats
//	q16, q17        the bytes of a copy
//
// The others are not used: x18 belongs to the system, and x19 to x28 and d8 to d15
// to the caller.

// A Gen writes functions into Buf, one after the other.
type Gen struct {
	// Darwin selects the Apple arm64 calling convention.
	Darwin bool
	Buf    Buf
	// Rules is the table of the rewrite rules (SPEC §22.6).
	Rules rewrite.Table
	// Notes, when it is not nil, gets what a debugger needs of each function
	// (SPEC §25.5). The code is the same with it and without.
	Notes *walk.Notes

	// Stack is how much stack the function that Func wrote last takes.
	Stack walk.Frame
	// FeaturesStack is how much of it the function walk.FeaturesFunc takes.
	FeaturesStack int32

	// Track makes Func note the calls and the loops of the function, into Flow.
	Track bool
	Flow  walk.Flow
	flow  *walk.Tracker // nil without Track

	syms  walk.Symbols
	check *lower.Func // what a Panic calls, or nil

	fn     *lower.Func
	vars   walk.Vars
	labels []openLabel
	cold   []coldPanic

	frame    int32 // the bytes of the frame that are given out, above the two saved registers
	maxFrame int32
	out      int32 // the bytes for arguments on the stack, at the lower end of the frame
	sret     int32 // where the address for a large result is kept
	pushed   int32 // the bytes below the frame that a function takes which is none of the program
	missing  string

	// large says that the function has the other frame (frame.go), and far that a
	// jump on a condition jumps over one without, which reaches farther. Both are
	// found out on the way, and the function is then written once more from the
	// start: most need neither.
	large, needLarge bool
	far              bool

	patches patches

	body dwarf.FrameRule // the rule of the frame while the body of the function runs
	// bodyPending says that no statement of the function has started yet: the next one
	// is where a debugger stops that is asked to stop in the function.
	bodyPending bool
	coldNow     bool // the code being written is a check that stands behind the function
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
// instruction that the processor refuses.
func NewGen(syms walk.Symbols, check *lower.Func) *Gen {
	return &Gen{syms: syms, check: check, vars: walk.NewVars()}
}

// Func writes the code of f at the end of the buffer. It fails with the tag
// NativeNotYet, and the name of the construct, for what the generator cannot
// do yet.
func (g *Gen) Func(f *lower.Func) error {
	b := &g.Buf
	start, fixups := len(b.Code), len(b.Fixups)
	g.large, g.far = false, false
	lines, frame, vars := g.Notes.Mark()
	if g.flow = nil; g.Track {
		g.flow = &walk.Tracker{}
	}
	for {
		g.needLarge, g.missing = false, ""
		g.write(f)
		if g.missing != "" {
			b.DropLabels()
			return errors.New(walk.TagNativeNotYet, "the native backend cannot build this program yet", "function", f.Name, "construct", g.missing)
		}
		again := g.needLarge && !g.large || b.TooFar && !g.far
		if !again {
			g.noteSize()
			return b.FinishLabels()
		}
		g.large, g.far = g.large || g.needLarge, g.far || b.TooFar
		b.Code, b.Fixups = b.Code[:start], b.Fixups[:fixups]
		b.DropLabels()
		g.Notes.Cut(lines, frame, vars)
	}
}

// write writes the code of f, with the frame that g.large says. It stops early
// when that has to be another one.
func (g *Gen) write(f *lower.Func) {
	g.fn = f
	g.flow.Begin(g.Buf.Len())
	g.Buf.TrackBacks(g.flow != nil)
	g.frame, g.maxFrame, g.out, g.sret, g.pushed = 0, 0, 0, 0, 0
	g.labels, g.cold = g.labels[:0], g.cold[:0]
	g.vars.Scan(f)
	firstLine, _, _ := g.Notes.Mark()

	g.bodyPending = false
	g.note(f.Pos)
	g.enter()
	g.params()
	g.variables()
	// What stands behind the prologue is the code that the compiler wrote for the
	// function: a debugger that is asked to stop in it stops at the first statement of
	// the source, or where the prologue ends when there is none.
	g.bodyPending = true
	bodyAt := g.Buf.Len()
	g.stmts(f.Body)
	if g.bodyPending && g.Notes != nil && f.Pos.IsValid() {
		g.Notes.Lines = append(g.Notes.Lines, walk.LineNote{Off: bodyAt, Pos: f.Pos, BodyStart: true})
	}
	if n := len(f.Body); n == 0 || !leaves(f.Body[n-1]) {
		g.leave()
	}
	g.Notes.AddVars(f, &g.vars, g.large, firstLine, g.Buf.Len())
	for i := 0; i < len(g.cold); i++ {
		g.Buf.Bind(g.cold[i].at)
		g.flow.Statement(g.cold[i].from)
		g.coldNow = true
		g.note(g.cold[i].panic.Pos())
		g.panicNow(g.cold[i].panic)
		g.coldNow = false
	}
	g.finishFrame()
	g.Flow = g.flow.Done(g.Buf.backs)
}

// note notes that a statement at pos starts here. A position that is none is no place:
// the code that the compiler wrote stays with the statement before it.
func (g *Gen) note(pos source.Pos) {
	if g.Notes == nil || !pos.IsValid() {
		return
	}
	g.Notes.Lines = append(g.Notes.Lines, walk.LineNote{Off: g.Buf.Len(), Pos: pos, BodyStart: g.bodyPending, Cold: g.coldNow})
	g.bodyPending = false
}

// noteSize notes the sizes of the frame of the function that is written.
func (g *Gen) noteSize() {
	if g.Notes == nil {
		return
	}
	var s walk.FrameSize
	if !g.large {
		s = walk.FrameSize{Above: g.size() - g.out, Size: g.size()}
	}
	g.Notes.Sizes = append(g.Notes.Sizes, s)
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

// width returns the width of a value of the class walk.ClassInt or walk.ClassFloat.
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

// opWidth is the width of the arithmetic on a type: the processor works on 32
// bits and on 64, and a smaller result is extended afterwards.
func opWidth(t lower.Type) Width {
	if width(t) == W64 {
		return W64
	}
	return W32
}

// jumpIf goes to the label when the condition holds.
func (g *Gen) jumpIf(c Cond, to Label) {
	if !g.far {
		g.Buf.BCond(c, to)
		return
	}
	over := g.Buf.NewLabel()
	g.Buf.BCond(c.Not(), over)
	g.Buf.B(to)
	g.Buf.Bind(over)
}

// jumpZero goes to the label when r is zero, and with not when it is not.
func (g *Gen) jumpZero(w Width, r Reg, not bool, to Label) {
	if !g.far {
		g.Buf.Cbz(w, r, not, to)
		return
	}
	over := g.Buf.NewLabel()
	g.Buf.Cbz(w, r, !not, over)
	g.Buf.B(to)
	g.Buf.Bind(over)
}
