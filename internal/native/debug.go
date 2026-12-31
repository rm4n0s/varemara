package native

import (
	"slices"

	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/obj"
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
	if i < len(u.notes.Sizes) {
		out.Above, out.Size = int64(u.notes.Sizes[i].Above), int64(u.notes.Sizes[i].Size)
	}
	if file, line := l.debug.Position(f.Pos); file != "" {
		out.File, out.Line = l.file(file), line
	}
	lo, hi := 0, u.lineEnds[i]
	flo, fhi := 0, u.frameEnds[i]
	vlo, vhi := 0, u.varEnds[i]
	if i > 0 {
		lo, flo, vlo = u.lineEnds[i-1], u.frameEnds[i-1], u.varEnds[i-1]
	}
	for _, n := range u.notes.Lines[lo:hi] {
		file, line := l.debug.Position(n.Pos)
		if file == "" {
			continue
		}
		row := dwarf.Line{Off: uint64(at + n.Off), File: l.file(file), Line: line, BodyStart: n.BodyStart, Cold: n.Cold}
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
			case prev.File == row.File && prev.Line == row.Line && !row.BodyStart && prev.Cold == row.Cold:
				continue
			}
		}
		out.Lines = append(out.Lines, row)
	}
	for _, n := range u.notes.Frame[flo:fhi] {
		out.Frame = append(out.Frame, dwarf.FrameChange{Off: uint64(at + n.Off), Rule: n.Rule})
	}
	for _, n := range u.notes.Vars[vlo:vhi] {
		v := dwarf.Var{
			Name: n.Debug.Name, Type: l.debugType(n.Debug.Type), Param: n.Debug.Param,
			Off: int64(n.Off), Indirect: n.Indirect, Wide: n.Wide,
		}
		if n.High > n.Low {
			v.Low, v.High = uint64(at+n.Low), uint64(at+n.High)
		}
		out.Vars = append(out.Vars, v)
	}
	l.funcs = append(l.funcs, out)
}

// debugType returns the type of the debug information that stands for t.
func (l *linker) debugType(t *lower.DebugType) *dwarf.Type {
	if t == nil {
		return nil
	}
	if d := l.dtypes[t]; d != nil {
		return d
	}
	if l.dtypes == nil {
		l.dtypes = map[*lower.DebugType]*dwarf.Type{}
	}
	d := &dwarf.Type{Name: t.Name, Size: t.Size, Len: t.Len}
	l.dtypes[t] = d // a type that holds itself through a pointer
	switch t.Kind {
	case lower.DebugBool:
		d.Kind = dwarf.TypeBool
	case lower.DebugInt:
		d.Kind = dwarf.TypeInt
	case lower.DebugUint:
		d.Kind = dwarf.TypeUint
	case lower.DebugFloat:
		d.Kind = dwarf.TypeFloat
	case lower.DebugPointer:
		d.Kind = dwarf.TypePointer
	case lower.DebugStruct:
		d.Kind = dwarf.TypeStruct
	case lower.DebugUnion:
		d.Kind = dwarf.TypeUnion
	case lower.DebugArray:
		d.Kind = dwarf.TypeArray
	case lower.DebugTypedef:
		d.Kind = dwarf.TypeTypedef
	}
	d.Elem = l.debugType(t.Elem)
	for _, f := range t.Fields {
		d.Members = append(d.Members, dwarf.Member{Name: f.Name, Type: l.debugType(f.Type), Off: f.Off})
	}
	return d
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
	p := &dwarf.Program{Darwin: l.darwin, Producer: l.debug.Producer, Name: l.debug.Name, Files: l.sources, Funcs: l.funcs, ARM64: l.arm64, RISCV64: l.riscv64}
	if l.arm64 || l.riscv64 {
		for _, s := range l.symbols {
			if slices.Contains(stackStarts, s.name) && s.defined && s.section == obj.Text {
				p.Starts = append(p.Starts, [2]uint64{s.offset, s.offset + s.size})
			}
		}
	}
	return p
}

// stackStarts are the functions of the runtime in assembly where a stack begins: that of
// the program, and that of a thread.
var stackStarts = []string{"_start", "vr_thread_start"}
