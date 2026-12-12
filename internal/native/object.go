package native

import (
	"runtime"

	"github.com/rm4n0s/varemara/internal/asm"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/native/amd64"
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
// declares with //vare:extern and no object defines, the linker looks for.
//
// linking is as for Compile. It fails with the tag NativeNotYet.
func CompileUnit(p *lower.Program, objects []*asm.Object, linking func()) (*obj.Unit, error) {
	l := &linker{img: &obj.Image{}, ids: map[any]int32{}, names: map[string]int32{}, unit: true}
	l.number(p)
	if err := l.join(p, objects, runtime.GOMAXPROCS(0), linking); err != nil {
		return nil, err
	}
	for _, f := range []*lower.Func{p.Start, p.Thread} {
		if f != nil {
			l.symbols[l.ids[f]].global = true
		}
	}
	return l.asUnit(), nil
}

// asUnit is the image as an object file: its sections, the symbols that
// it defines or needs, and what was left open between them.
func (l *linker) asUnit() *obj.Unit {
	u := &obj.Unit{Sections: []obj.UnitSection{
		obj.Text:   {Name: obj.Text.String(), Data: l.img.Text, Align: l.align(obj.Text), Code: true},
		obj.ROData: {Name: obj.ROData.String(), Data: l.img.ROData, Align: l.align(obj.ROData)},
		obj.Data:   {Name: obj.Data.String(), Data: l.img.Data, Align: l.align(obj.Data), Writes: true},
		obj.BSS:    {Name: obj.BSS.String(), Zeros: l.img.BSS, Align: l.align(obj.BSS), Writes: true},
	}}
	if len(l.fixups[obj.ROData]) > 0 {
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

func relocKind(f amd64.Fixup) obj.RelocKind {
	switch {
	case f.Kind == amd64.Abs64:
		return obj.RelocAbs64
	case f.Kind == amd64.Abs32:
		return obj.RelocAbs32
	case f.Branch:
		return obj.RelocPLT32
	}
	return obj.RelocPC32
}

// AsmUnit is the object file of one .s file, for a program that a C compiler
// links (SPEC §14.3).
func AsmUnit(o *asm.Object) *obj.Unit {
	u := &obj.Unit{}
	for _, s := range o.Sections {
		out := obj.UnitSection{Name: s.Name, Data: s.Data, Align: uint64(s.Align), Code: s.Code, Writes: !s.Code && s.Name != obj.ROData.String()}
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
		u.Relocs = append(u.Relocs, obj.Reloc{Section: r.Section, Offset: r.Offset, Kind: relocKind(amd64.Fixup{Kind: r.Kind, Branch: r.Branch}), Symbol: r.Symbol, Addend: r.Addend})
	}
	return u
}
