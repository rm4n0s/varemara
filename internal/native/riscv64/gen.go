package riscv64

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
// function, the value of an expression is worked out in a0, and nothing stays in
// a register from one statement to the next.
//
// What a0 holds is always the whole value: an integer that is smaller than
// 64 bits is extended, with its sign when its type has one and with zeros
// otherwise. An operation that can leave the range of its type is followed by the
// instructions that extend the result again. The processor has no flags: a
// comparison is a jump with two registers, or an instruction that gives 0 or 1.
//
// The registers:
//
//	a0            the value of an expression
//	a1            the right side of an operation, and the index of an address
//	a2            what is stored in a place whose address needs a0 and a1
//	t0, t1        the address of a place that waits while a value is worked out
//	t2, t3        an address or a number that does not stand in an instruction
//	t4, t5, t6    the bytes and the end of a copy, and short work inside of one operation
//	t6            what a jump goes through that reaches every place
//	a0 to a7      the arguments of a call
//	s0, ra, sp    the frame, the address to return to, and the stack
//	fa0, fa1      a float, and the right side of an operation on floats
//	fa0 to fa7    the arguments of a call that are floats
//	ft0           a float on its way to another place
//
// The others are not used: gp and tp belong to the C library, and s1 to s11 and
// fs0 to fs11 to the caller.

// A Gen writes functions into Buf, one after the other.
type Gen struct {
	Buf Buf
	// Rules is the table of the rewrite rules (SPEC §22.6).
	Rules rewrite.Table
	// Notes, when it is not nil, gets what a debugger needs of each function
	// (SPEC §25.5). The code is the same with it and without.
	Notes *walk.Notes

	// Stack is how much stack the function that Func wrote last takes.
	Stack walk.Frame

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

	frame    int32 // the bytes of the frame that are given out, below the two saved registers
	maxFrame int32
	out      int32 // the bytes for arguments on the stack, at the lower end of the frame
	sret     int32 // where the address for a large result is kept
	missing  string

	// large says that the function has the other frame (frame.go), and jumps how
	// far its jumps go. Both are found out on the way, and the function is then
	// written once more from the start: most need neither.
	large, needLarge bool
	jumps            reach

	patches patches

	body dwarf.FrameRule // the rule of the frame while the body of the function runs
	// bodyPending says that no statement of the function has started yet: the next one
	// is where a debugger stops that is asked to stop in the function.
	bodyPending bool
	coldNow     bool // the code being written is a check that stands behind the function
}

// A reach is how the jumps of a function are written, from the shortest to the
// longest.
type reach uint8

const (
	near    reach = iota // a jump on a condition goes to its label: 4 KB
	farther              // it jumps over one without a condition: 1 MB
	farthest
)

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
	lines, frame, vars := g.Notes.Mark()
	g.large, g.jumps = false, near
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
		again := g.needLarge && !g.large || b.TooFar && g.jumps < farthest
		if !again {
			if g.Notes != nil {
				g.Notes.Sizes = append(g.Notes.Sizes, walk.FrameSize{Size: saved})
			}
			return b.FinishLabels()
		}
		g.large = g.large || g.needLarge
		if b.TooFar {
			g.jumps++
		}
		b.Code, b.Fixups = b.Code[:start], b.Fixups[:fixups]
		b.DropLabels()
		g.Notes.Cut(lines, frame, vars)
	}
}

// write writes the code of f, with the frame that g.large says and the jumps that
// g.jumps says.
func (g *Gen) write(f *lower.Func) {
	g.fn = f
	g.flow.Begin(g.Buf.Len())
	g.Buf.TrackBacks(g.flow != nil)
	g.frame, g.maxFrame, g.out, g.sret = 0, 0, 0, 0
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

// inWords reports whether the instructions that end in W are those for the type:
// they work on 32 bits and extend the result with its sign.
func inWords(t lower.Type) bool { return width(t) == W32 && walk.Signed(t) }

// extend writes r = the low bits of r, all of them or those of W8, W16 or W32, extended to
// 64 bits with their sign or with zeros.
func (g *Gen) extend(w Width, signed bool, r Reg) {
	b := &g.Buf
	switch {
	case w == W64:
	case w == W32 && signed:
		b.RRI(ADDIW, r, r, 0)
	case w == W8 && !signed:
		b.RRI(ANDI, r, r, 0xff)
	default:
		op := SRLI
		if signed {
			op = SRAI
		}
		bits := 64 - 8*int64(w)
		b.RRI(SLLI, r, r, bits)
		b.RRI(op, r, r, bits)
	}
}

// goTo goes to the label. It may change t6.
func (g *Gen) goTo(to Label) {
	if g.jumps == farthest {
		g.Buf.JFar(T6, to)
		return
	}
	g.Buf.J(to)
}

// jumpIf goes to the label when the condition holds for n and m. It may change t6.
func (g *Gen) jumpIf(c Cond, n, m Reg, to Label) {
	if g.jumps == near {
		g.Buf.Branch(c, n, m, to)
		return
	}
	over := g.Buf.NewLabel()
	g.Buf.Branch(c.Not(), n, m, over)
	g.goTo(to)
	g.Buf.Bind(over)
}
