package obj

import (
	"debug/macho"
	"testing"
)

// TestMachPlaces has the sections that machSample does not have, each alone in an
// object file but for the code behind it, which comes to stand on the next place
// that its alignment lets it have.
func TestMachPlaces(t *testing.T) {
	const word = 8
	for _, tt := range []struct {
		name    string
		section UnitSection
		reloc   bool // an address at the start of the section
		want    macho.SectionHeader
		next    uint64 // the address of the code
	}{
		{"a table without addresses", UnitSection{Name: ".rodata", Data: make([]byte, word), Align: 8}, false,
			macho.SectionHeader{Seg: "__TEXT", Name: "__const", Size: word, Align: 3}, 16},
		{"a table of an address", UnitSection{Name: ".rodata", Data: make([]byte, word), Align: 8}, true,
			macho.SectionHeader{Seg: "__DATA", Name: "__const", Size: word, Align: 3, Nreloc: 1}, 16},
		{"another one that is read only", UnitSection{Name: ".rodata.x", Data: make([]byte, 3), Align: 1}, false,
			macho.SectionHeader{Seg: "__TEXT", Name: "__rodata.x", Size: 3}, 16},
		{"another one with an address", UnitSection{Name: ".rodata.x", Data: make([]byte, word), Align: 8}, true,
			macho.SectionHeader{Seg: "__DATA", Name: "__rodata.x", Size: word, Align: 3, Nreloc: 1}, 16},
		{"variables with an address", UnitSection{Name: ".data", Data: make([]byte, word), Align: 8, Writes: true}, true,
			macho.SectionHeader{Seg: "__DATA", Name: "__data", Size: word, Align: 3, Nreloc: 1}, 16},
		{"zeros with another name", UnitSection{Name: ".stack", Zeros: 1, Align: 1, Writes: true}, false,
			macho.SectionHeader{Seg: "__DATA", Name: "__stack", Size: 1, Flags: sZeroFill}, 0},
		{"one without a byte", UnitSection{Name: ".data", Align: 1, Writes: true}, false,
			macho.SectionHeader{Seg: "__DATA", Name: "__data"}, 0},
		{"zeros that have none", UnitSection{Name: ".bss", Align: 1, Writes: true}, false,
			macho.SectionHeader{Seg: "__DATA", Name: "__bss", Flags: sZeroFill}, 0},
		{"no alignment", UnitSection{Name: ".data", Data: make([]byte, 17), Writes: true}, false,
			macho.SectionHeader{Seg: "__DATA", Name: "__data", Size: 17}, 32},
		{"a name of 16 bytes", UnitSection{Name: ".data.of.a.page", Data: make([]byte, 1), Align: 1, Writes: true}, false,
			macho.SectionHeader{Seg: "__DATA", Name: "__data.of.a.page", Size: 1}, 16},
	} {
		t.Run(tt.name, func(t *testing.T) {
			u := &Unit{
				Sections: []UnitSection{tt.section, {Name: ".text", Data: []byte{0xc3}, Align: 16, Code: true}},
				Symbols:  []UnitSymbol{{Name: "f", Section: 1, Size: 1, Global: true}},
			}
			if tt.reloc {
				u.Relocs = []Reloc{{Section: 0, Kind: RelocAbs64, Symbol: 0}}
			}
			f, err := macho.Open(writeMachO(t, u))
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = f.Close() }()
			got, code := f.Sections[0].SectionHeader, f.Sections[1].SectionHeader
			if (got.Offset == 0) != (tt.want.Flags == sZeroFill) {
				t.Errorf("it stands in the file at %#x", got.Offset)
			}
			got.Addr, got.Offset, got.Reloff = 0, 0, 0
			if got != tt.want {
				t.Errorf("%+v, want %+v", got, tt.want)
			}
			if code.Addr != tt.next || code.Offset%16 != 0 {
				t.Errorf("the code stands at %#x, in the file at %#x, want it at %#x and at a multiple of 16", code.Addr, code.Offset, tt.next)
			}
			if data, err := f.Sections[1].Data(); err != nil || len(data) != 1 || data[0] != 0xc3 {
				t.Errorf("the code is %x (%v)", data, err)
			}
			if syms := f.Symtab.Syms; len(syms) != 1 || syms[0].Name != "_f" || syms[0].Value != tt.next {
				t.Errorf("the symbols: %+v", syms)
			}
		})
	}
}

// TestMachOBehindOddBytes: a relocation stands where the file says, also behind a
// section whose bytes end between two words, and sections with an alignment of 1
// stand one behind the other.
func TestMachOBehindOddBytes(t *testing.T) {
	u := &Unit{
		Sections: []UnitSection{
			{Name: ".data", Data: make([]byte, 8), Align: 8, Writes: true},
			{Name: ".data.a", Data: []byte{1, 2, 3}, Align: 1, Writes: true},
			{Name: ".data.b", Data: []byte{4, 5}, Align: 1, Writes: true},
		},
		Symbols: []UnitSymbol{{Name: "b", Section: 2, Size: 2, Global: true}},
		Relocs:  []Reloc{{Section: 0, Kind: RelocAbs64, Symbol: 0}},
	}
	f, err := macho.Open(writeMachO(t, u))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	if a, b := f.Sections[1], f.Sections[2]; a.Addr != 8 || b.Addr != 11 || a.Align != 0 {
		t.Errorf("the sections stand at %d and %d, want 8 and 11; the alignment is 2^%d", a.Addr, b.Addr, a.Align)
	}
	want := macho.Reloc{Value: 0, Type: relocUnsigned, Len: 3, Extern: true}
	if r := f.Sections[0].Relocs; len(r) != 1 || r[0] != want {
		t.Errorf("the relocations are %+v, want %+v", r, want)
	}
	if syms := f.Symtab.Syms; len(syms) != 1 || syms[0].Name != "_b" || syms[0].Value != 11 {
		t.Errorf("the symbols: %+v", syms)
	}
}

// TestMachOZerosAlone: an object file of zeros only, as of an assembly file that
// has nothing but .bss, has its symbols where its command says.
func TestMachOZerosAlone(t *testing.T) {
	f, err := macho.Open(writeMachO(t, &Unit{
		Sections: []UnitSection{{Name: ".bss", Zeros: 64, Align: 8, Writes: true}},
		Symbols:  []UnitSymbol{{Name: "stack", Section: 0, Offset: 16, Size: 48, Global: true}},
	}))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	if syms := f.Symtab.Syms; len(syms) != 1 || syms[0].Name != "_stack" || syms[0].Sect != 1 || syms[0].Value != 16 {
		t.Errorf("the symbols: %+v", syms)
	}
}

// TestMachOSections: the format has room for 255 sections.
func TestMachOSections(t *testing.T) {
	u := &Unit{Sections: make([]UnitSection, 255)}
	for i := range u.Sections {
		u.Sections[i] = UnitSection{Name: ".data", Data: []byte{byte(i)}, Align: 1, Writes: true}
	}
	f, err := macho.Open(writeMachO(t, u))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	if n := len(f.Sections); n != 255 || f.Sections[254].Addr != 254 {
		t.Errorf("%d sections, want 255", n)
	}
}
