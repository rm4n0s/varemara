package native

import (
	"runtime"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/asm"
	"github.com/rm4n0s/varemara/internal/cpu"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/native/fix"
	"github.com/rm4n0s/varemara/internal/native/walk"
	"github.com/rm4n0s/varemara/internal/obj"
)

// relRO is the section for data that nothing writes but the system, which
// fills in addresses when it loads the program.
const relRO = ".data.rel.ro"

// CompileUnit turns a lowered program into an object file, which a linker
// joins to the C that the program uses (SPEC §14.2, §16.4). The code does not
// depend on where it will be, so the program may be one that the system loads
// anywhere.
//
// The functions and variables of the program are names of the file alone, so
// that they cannot be those of something in C, but for the two that the C part
// of the layer to the system calls: Start and Thread. What the program
// declares with //vare:extern the linker looks for.
//
// assumed is what every function may use besides the instructions of all
// processors, and linking is as for Compile. It fails with the tag
// NativeNotYet.
func CompileUnit(p *lower.Program, assumed cpu.Features, linking func()) (*obj.Unit, error) {
	return CompileUnitWith(p, Options{CPU: assumed, Linking: linking})
}

// CompileUnitWith is CompileUnit with the options that a unit has: ARM64, Darwin, Windows, CPU,
// Debug, Checked, Rules and Linking.
func CompileUnitWith(p *lower.Program, opts Options) (*obj.Unit, error) {
	l := newLinker()
	l.unit = true
	l.setOptions(opts)
	l.number(p)
	objects, _, err := l.addFeatures(p, Objects{}, 0, "")
	if err != nil {
		return nil, err
	}
	if err := l.join(p, objects, runtime.GOMAXPROCS(0), opts.Linking); err != nil {
		return nil, err
	}
	for _, f := range []*lower.Func{p.Start, p.Thread} {
		if f != nil {
			l.symbols[l.ids[f]].global = true
		}
	}
	if id, ok := l.names[walk.FeaturesFunc]; ok {
		l.symbols[id].global = false
	}
	u := l.asUnit()
	if dbg := l.program(); dbg != nil {
		u.AddDebug(dbg, int(obj.Text))
	}
	return u, nil
}

// asUnit is the image as an object file: its sections, the symbols that
// it defines or needs, and what was left open between them.
func (l *linker) asUnit() *obj.Unit {
	u := &obj.Unit{Machine: l.img.Machine, Sections: []obj.UnitSection{
		obj.Text:   {Name: obj.Text.String(), Data: l.img.Text, Align: l.align(obj.Text), Code: true},
		obj.ROData: {Name: obj.ROData.String(), Data: l.img.ROData, Align: l.align(obj.ROData)},
		obj.Data:   {Name: obj.Data.String(), Data: l.img.Data, Align: l.align(obj.Data), Writes: true},
		obj.BSS:    {Name: obj.BSS.String(), Zeros: l.img.BSS, Align: l.align(obj.BSS), Writes: true},
	}}
	if len(l.fixups[obj.ROData]) > 0 && !l.windows { // which writes to every section when it loads a program
		u.Sections[obj.ROData].Name, u.Sections[obj.ROData].Writes = relRO, true
	}

	needed := make([]bool, len(l.symbols))
	for _, list := range l.fixups {
		for _, f := range list {
			needed[f.Sym] = true
		}
	}
	number := make([]int, len(l.symbols))
	for i, s := range l.symbols {
		if !s.defined && !needed[i] {
			continue
		}
		number[i] = len(u.Symbols)
		out := obj.UnitSymbol{Name: s.name, Section: obj.UndefinedSection, Global: s.global}
		if s.defined {
			out.Section, out.Offset, out.Size = int(s.section), s.offset, s.size
		}
		u.Symbols = append(u.Symbols, out)
	}
	for section, list := range l.fixups {
		for _, f := range list {
			u.Relocs = append(u.Relocs, obj.Reloc{Section: section, Offset: f.at + uint64(f.Offset), Kind: relocKind(f.Fixup), Symbol: number[f.Sym], Addend: f.Addend})
		}
	}
	return u
}

// relocKinds has the kind of a relocation for each kind of a fixup.
var relocKinds = [...]obj.RelocKind{
	fix.Rel32: obj.RelocPC32, fix.Abs64: obj.RelocAbs64, fix.Abs32: obj.RelocAbs32,
	fix.Call26: obj.RelocCall26, fix.Jump26: obj.RelocJump26, fix.Page21: obj.RelocPage21, fix.Add12: obj.RelocAdd12,
	fix.Mem8: obj.RelocMem8, fix.Mem16: obj.RelocMem16, fix.Mem32: obj.RelocMem32, fix.Mem64: obj.RelocMem64, fix.Mem128: obj.RelocMem128,
	fix.PairCall: obj.RelocPairCall, fix.PairI: obj.RelocPairLoad, fix.PairS: obj.RelocPairStore,
}

func relocKind(f fix.Fixup) obj.RelocKind {
	if f.Kind == fix.Rel32 && f.Branch {
		return obj.RelocPLT32
	}
	return relocKinds[f.Kind]
}

// Join returns the units as one object file: a name that one of them defines
// for other files and another one needs is one symbol. It fails with the tag
// SymbolDefinedTwice.
func Join(units ...*obj.Unit) (*obj.Unit, error) {
	all := &obj.Unit{}
	if len(units) > 0 {
		all.Machine = units[0].Machine
	}
	names := map[string]int{} // the symbols that other files see, or that are not defined yet
	for _, u := range units {
		first := len(all.Sections)
		all.Sections = append(all.Sections, u.Sections...)
		number := make([]int, len(u.Symbols))
		for i, s := range u.Symbols {
			defined := s.Section != obj.UndefinedSection
			if defined {
				s.Section += first
			}
			if at, known := names[s.Name]; known && (s.Global || !defined) {
				number[i] = at
				if !defined {
					continue
				}
				if all.Symbols[at].Section != obj.UndefinedSection {
					return nil, errors.New(TagSymbolDefinedTwice, "two files of the program define the same symbol", "symbol", s.Name)
				}
				all.Symbols[at] = s
				continue
			}
			number[i] = len(all.Symbols)
			if s.Global || !defined {
				names[s.Name] = number[i]
			}
			all.Symbols = append(all.Symbols, s)
		}
		for _, r := range u.Relocs {
			r.Section += first
			r.Symbol = number[r.Symbol]
			all.Relocs = append(all.Relocs, r)
		}
	}
	return all, nil
}

// AsmUnit is the object file of one .s file, for a program that a C compiler
// links (SPEC §14.3).
func AsmUnit(o *asm.Object) *obj.Unit {
	u := &obj.Unit{}
	switch o.Processor {
	case asm.ARM64:
		u.Machine = obj.ARM64
	case asm.RISCV64:
		u.Machine = obj.RISCV64
	}
	for _, s := range o.Sections {
		out := obj.UnitSection{Name: s.Name, Data: s.Data, Align: uint64(s.Align), Code: s.Code, Writes: !s.Code && s.Name != obj.ROData.String() && !obj.IsNote(s.Name)}
		if s.Data == nil {
			out.Zeros = s.Size
		}
		u.Sections = append(u.Sections, out)
	}
	for _, s := range o.Symbols {
		out := obj.UnitSymbol{Name: s.Name, Section: obj.UndefinedSection, Global: s.Global}
		if s.Section != asm.Undefined {
			out.Section, out.Offset, out.Size = s.Section, s.Offset, s.Size
		}
		u.Symbols = append(u.Symbols, out)
	}
	for _, r := range o.Relocs {
		u.Relocs = append(u.Relocs, obj.Reloc{Section: r.Section, Offset: r.Offset, Kind: relocKind(fix.Fixup{Kind: r.Kind, Branch: r.Branch}), Symbol: r.Symbol, Addend: r.Addend})
	}
	return u
}
