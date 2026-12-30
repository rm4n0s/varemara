package obj

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	vdwarf "github.com/rm4n0s/varemara/internal/obj/dwarf"
)

var update = flag.Bool("update", false, "rewrite the golden files")

// dump writes the bytes of a file, 16 on a line. A line of zeros is left out.
func dump(b []byte) string {
	var out strings.Builder
	for i := 0; i < len(b); i += 16 {
		line := b[i:min(i+16, len(b))]
		if len(bytes.Trim(line, "\x00")) > 0 {
			fmt.Fprintf(&out, "%05x  % x\n", i, line)
		}
	}
	fmt.Fprintf(&out, "%05x\n", len(b))
	return out.String()
}

// TestGolden compares every byte of files with golden ones. The other tests read
// the files with Go's packages, with readelf and with llvm-readobj, which pass over
// the fields that they do not use.
func TestGolden(t *testing.T) {
	debug := func(low, high uint64) *vdwarf.Program {
		return &vdwarf.Program{
			Producer: "varemara test", Name: "m/main.vare", Files: []string{"m/main.vare"},
			Funcs: []vdwarf.Func{{
				Name: "use", File: 0, Line: 5, Low: low, High: high,
				Lines: []vdwarf.Line{{Off: low, File: 0, Line: 5}, {Off: low + 1, File: 0, Line: 6, BodyStart: true}},
				Frame: []vdwarf.FrameChange{{Off: low, Rule: vdwarf.RuleEntry}, {Off: low + 1, Rule: vdwarf.RulePushed}},
			}},
		}
	}
	note := []byte{4, 0, 0, 0, 4, 0, 0, 0, 18, 0, 0, 0, 'X', 'e', 'n', 0, 0, 0, 0x10, 0}

	unit := sample()
	unit.Sections = append(unit.Sections, UnitSection{Name: ".note.pvh", Data: note, Align: 4}, UnitSection{Name: ".bss.page", Zeros: 4096, Align: 4096, Writes: true}, UnitSection{Name: ".text.cold", Data: exit42, Code: true})
	unit.Relocs = append(unit.Relocs, Reloc{Section: 5, Offset: 16, Kind: RelocAbs32, Symbol: 0})
	unit.AddDebug(debug(8, 63), 0)

	// Sections without bytes, and one whose length leaves the table of the symbols at
	// an odd place; and a function that is far from the start.
	zeros := &Unit{Sections: []UnitSection{
		{Name: ".text", Data: exit42, Code: true}, {Name: ".zeros", Zeros: 1, Writes: true}, {Name: ".bss.none", Writes: true}, {Name: ".empty"}, {Name: ".rodata", Data: []byte{1, 2, 3}},
	}, Symbols: []UnitSymbol{{Name: "start", Size: 12, Global: true}}}
	far := &Unit{Sections: []UnitSection{{Name: ".text", Data: exit42, Code: true}}, Symbols: []UnitSymbol{{Name: "start", Size: 12, Global: true}}}
	far.AddDebug(debug(0x12345678, 0x12345684), 0)

	img := hello(ExeOptions{})
	img.Debug = debug(8, 73)
	noted := &Image{Text: append([]byte{0xcc}, exit42...), Entry: 1, ROData: append(bytes.Clone(note), 1, 2, 3), Notes: uint64(len(note)), Data: []byte{1}, BSS: 8192, Align: 4096}

	// The same units and a program for Windows; a name of exactly 8 bytes stands where it is, and a file can have no
	// data at all.
	bare := &Unit{Sections: []UnitSection{{Name: ".bss", Zeros: 5, Align: 4, Writes: true}}, Symbols: []UnitSymbol{{Name: "eight_ch", Global: true}}}
	windows := peImage()
	windows.Text, windows.Debug = windows.Text[:73], debug(8, 73)
	small := &Image{Text: exit42, BSS: 1}

	files := map[string]func(*bytes.Buffer) error{
		"object":      func(b *bytes.Buffer) error { return WriteObject(b, unit) },
		"zeros":       func(b *bytes.Buffer) error { return WriteObject(b, zeros) },
		"far":         func(b *bytes.Buffer) error { return WriteObject(b, far) },
		"executable":  func(b *bytes.Buffer) error { return WriteExecutable(b, img, ExeOptions{}) },
		"notes":       func(b *bytes.Buffer) error { return WriteExecutable(b, noted, ExeOptions{Base: 0x100000}) },
		"coff":        func(b *bytes.Buffer) error { return WriteCOFF(b, unit) },
		"coff_zeros":  func(b *bytes.Buffer) error { return WriteCOFF(b, zeros) },
		"coff_bare":   func(b *bytes.Buffer) error { return WriteCOFF(b, bare) },
		"pe":          func(b *bytes.Buffer) error { return WritePE(b, windows, peOptions) },
		"pe_small":    func(b *bytes.Buffer) error { return WritePE(b, small, ExeOptions{Windows: true, Stack: 1 << 16}) },
		"macho":       func(b *bytes.Buffer) error { return WriteMachO(b, machSample()) },
		"macho-arm64": func(b *bytes.Buffer) error { return WriteMachO(b, machARM64Sample()) },
	}
	for name, write := range files {
		var b bytes.Buffer
		if err := write(&b); err != nil {
			t.Fatal(err)
		}
		got, file := dump(b.Bytes()), filepath.Join("testdata", name+".golden")
		if *update {
			if err := os.WriteFile(file, []byte(got), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		want, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("%v (run the test with -update to write it)", err)
		}
		if got != string(want) {
			t.Errorf("%s differs; got\n%s", file, got)
		}
	}
}
