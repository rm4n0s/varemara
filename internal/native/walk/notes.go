package walk

import (
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/obj/dwarf"
	"github.com/rm4n0s/varemara/internal/source"
)

// Notes are what a debugger needs of the code that a generator wrote
// (SPEC §25.5), by the offsets of the code in its buffer: the place in the
// source of each statement, and how the frame of the caller is found.
type Notes struct {
	Lines []LineNote
	Frame []FrameNote
	Vars  []VarNote
	// Sizes has the sizes of the frame of each function, one behind the other, for a
	// processor where they are not the same for all; it is empty for x86-64.
	Sizes []FrameSize
}

// A FrameSize says where the address of the frame of a function is: Above the register
// of the frame, and Size above the stack pointer behind the prologue. Both are 0 for a
// frame that keeps the old stack pointer.
type FrameSize struct{ Above, Size int32 }

// A VarNote says where a parameter or a variable of the source lives, and
// where in the code its name is visible (SPEC §25.5).
type VarNote struct {
	Debug *lower.VarDebug
	// Off is where its place in the frame is, from the register of the frame. Indirect says that the
	// place holds the address of the value, as for a parameter that is a
	// struct (SPEC §16.4).
	Off      int32
	Indirect bool
	// Wide says that the frame of the function is aligned to 32 bytes: its
	// places are known from the register of the frame only, not from the address of the frame.
	Wide bool
	// Low and High are the first byte of the code where the name is visible
	// and the one behind its last, or both 0 for the whole function.
	Low, High int
}

// A LineNote says that the instruction at Off starts a statement of the source
// at Pos. BodyStart is the first instruction after the prologue.
type LineNote struct {
	Off       int
	Pos       source.Pos
	BodyStart bool
	// Cold marks the code of a check that stands behind the function.
	Cold bool
}

// A FrameNote says that the rule holds from Off on.
type FrameNote struct {
	Off  int
	Rule dwarf.FrameRule
}

// Mark returns how much there is of each note now. It is safe on nil.
func (n *Notes) Mark() (lines, frame, vars int) {
	if n == nil {
		return 0, 0, 0
	}
	return len(n.Lines), len(n.Frame), len(n.Vars)
}

// Cut forgets the notes after the marks: the code that they were for is gone.
func (n *Notes) Cut(lines, frame, vars int) {
	if n != nil {
		n.Lines, n.Frame, n.Vars = n.Lines[:lines], n.Frame[:frame], n.Vars[:vars]
	}
}

// AddVars notes the places of the parameters and the variables that the
// source declared, once the function is written: bodyEnd is the end of its
// code, not counting the checks that stand behind it, and firstLine is where
// the places of its statements start among the notes. A name is visible where
// the statements of its scope are: from the first one that stands at or
// after its declaration to the first one behind the end of its block, and the
// code that the compiler wrote between them. A name whose scope has no
// statement is not noted: nothing can stop there.
func (n *Notes) AddVars(f *lower.Func, vars *Vars, wide bool, firstLine, bodyEnd int) {
	if n == nil {
		return
	}
	lines := n.Lines[firstLine:]
	note := func(l *lower.Local) {
		d := l.Debug
		s := vars.Slots[l]
		if d == nil || s == nil || lower.Sizeof(l.Type) == 0 {
			return
		}
		v := VarNote{Debug: d, Off: s.Off, Indirect: s.ByAddr, Wide: wide}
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
			v.Low, v.High = lines[first].Off, bodyEnd
			for _, line := range lines[first+1:] {
				if line.Pos > d.To {
					v.High = min(line.Off, bodyEnd)
					break
				}
			}
			if v.High <= v.Low {
				return
			}
		}
		n.Vars = append(n.Vars, v)
	}
	for _, l := range f.Params {
		note(l)
	}
	for _, l := range f.Locals {
		note(l)
	}
}

// Rule notes the frame rule that holds from off. It is safe on nil.
func (n *Notes) Rule(off int, r dwarf.FrameRule) {
	if n != nil {
		n.Frame = append(n.Frame, FrameNote{off, r})
	}
}
