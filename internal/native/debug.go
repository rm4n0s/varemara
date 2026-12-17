package native

import (
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/obj/dwarf"
	"github.com/rm4n0s/varemara/internal/source"
)

// A Debug asks for what a debugger reads: the lines, the functions and the
// frames (SPEC §25.5).
type Debug struct {
	// Producer is what wrote the program, for the information to say.
	Producer string
	// Name is the file of the package main, which names the unit; or "".
	Name string
	// Position says where a position of the lowered program is in the source:
	// the file as the program names it (SPEC §9.3, the same wherever the
	// compiler ran) and the line. A position that is in no file gives "".
	Position func(source.Pos) (file string, line int)
}

// note makes the entry of the function number i of the unit, which stands at
// the offset at of the section .text, for the debug information.
func (l *linker) note(u *unit, i int, f *lower.Func, at int) {
	out := dwarf.Func{
		Name: f.Name, File: -1,
		Low: uint64(at + u.starts[i]), High: uint64(at + u.ends[i]),
	}
	if file, line := l.debug.Position(f.Pos); file != "" {
		out.File, out.Line = l.file(file), line
	}
	lo, hi := 0, u.lineEnds[i]
	flo, fhi := 0, u.frameEnds[i]
	if i > 0 {
		lo, flo = u.lineEnds[i-1], u.frameEnds[i-1]
	}
	for _, n := range u.notes.Lines[lo:hi] {
		file, line := l.debug.Position(n.Pos)
		if file == "" {
			continue
		}
		row := dwarf.Line{Off: uint64(at + n.Off), File: l.file(file), Line: line, BodyStart: n.BodyStart}
		// Two statements at the same place are the second one, and a
		// statement on the line of the one before it adds nothing, but for
		// the one where the prologue ends.
		if k := len(out.Lines) - 1; k >= 0 {
			prev := &out.Lines[k]
			switch {
			case prev.Off == row.Off:
				row.BodyStart = row.BodyStart || prev.BodyStart
				*prev = row
				continue
			case prev.File == row.File && prev.Line == row.Line && !row.BodyStart:
				continue
			}
		}
		out.Lines = append(out.Lines, row)
	}
	for _, n := range u.notes.Frame[flo:fhi] {
		out.Frame = append(out.Frame, dwarf.FrameChange{Off: uint64(at + n.Off), Rule: n.Rule})
	}
	l.funcs = append(l.funcs, out)
}

// file returns the number of a file of the source in the table of the program.
func (l *linker) file(name string) int {
	if at, ok := l.files[name]; ok {
		return at
	}
	if l.files == nil {
		l.files = map[string]int{}
	}
	l.files[name] = len(l.sources)
	l.sources = append(l.sources, name)
	return l.files[name]
}

// program returns what the debuggers are told, or nil when the build has none.
func (l *linker) program() *dwarf.Program {
	if l.debug == nil {
		return nil
	}
	return &dwarf.Program{Producer: l.debug.Producer, Name: l.debug.Name, Files: l.sources, Funcs: l.funcs}
}
