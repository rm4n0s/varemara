package obj

import (
	"bytes"
	"debug/pe"
	"encoding/binary"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"
)

// coffSample is sample with the names of Windows for its sections, one name that is
// longer than 8 bytes for a symbol and one for a section.
func coffSample() *Unit {
	u := sample()
	u.Sections[4].Name, u.Sections[4].Writes = ".rdata_far", false
	u.Symbols[4].Name = "main_zeroed"
	return u
}

// coffFile returns the unit as an object file of Windows.
func coffFile(t *testing.T, u *Unit) string {
	t.Helper()
	var buf bytes.Buffer
	if err := WriteCOFF(&buf, u); err != nil {
		t.Fatal(err)
	}
	name := filepath.Join(t.TempDir(), "unit.o")
	if err := os.WriteFile(name, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	return name
}

// openPE opens a file of Windows with Go's package.
func openPE(t *testing.T, name string) *pe.File {
	t.Helper()
	f, err := pe.Open(name)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = f.Close() })
	return f
}

// TestWriteCOFF reads the object file back with Go's package: every section, symbol and
// place, and the addends, which stand in the sections.
// covers native-windows: VR-3448
func TestWriteCOFF(t *testing.T) {
	u := coffSample()
	before := slices.Clone(u.Sections[0].Data)
	f := openPE(t, coffFile(t, u))
	if !bytes.Equal(before, u.Sections[0].Data) {
		t.Error("the writer changed the section that it was given")
	}
	if f.Machine != pe.IMAGE_FILE_MACHINE_AMD64 || f.TimeDateStamp != 0 || f.Characteristics != 0 || f.OptionalHeader != nil {
		t.Errorf("the header is %+v", f.FileHeader)
	}
	var sections []string
	for _, s := range f.Sections {
		sections = append(sections, fmt.Sprintf("%s %d %#x %d", s.Name, s.Size, s.Characteristics, len(s.Relocs)))
	}
	if want := []string{
		".text 63 0x60500020 6", ".rdata 16 0x40400040 0", ".data 8 0xc0400040 0", ".bss 24 0xc0400080 0", ".rdata_far 8 0x40400040 1",
	}; !slices.Equal(sections, want) {
		t.Errorf("the sections are\n%s\nwant\n%s", strings.Join(sections, "\n"), strings.Join(want, "\n"))
	}
	var symbols []string
	for _, s := range f.Symbols {
		symbols = append(symbols, fmt.Sprintf("%s %d %d %#x %d", s.Name, s.Value, s.SectionNumber, s.Type, s.StorageClass))
	}
	if want := []string{
		"add 0 1 0x20 2", "use 8 1 0x20 2", "counter 0 3 0x0 2", "ten 0 2 0x0 3", "main_zeroed 16 4 0x0 3", "pointer 0 5 0x0 3", "twice 0 0 0x0 2",
	}; !slices.Equal(symbols, want) {
		t.Errorf("the symbols are\n%s\nwant\n%s", strings.Join(symbols, "\n"), strings.Join(want, "\n"))
	}
	text, err := f.Sections[0].Data()
	if err != nil {
		t.Fatal(err)
	}
	for i, r := range f.Sections[0].Relocs {
		from := u.Relocs[i]
		if i >= 5 {
			from = u.Relocs[i+1] // the one of the last section stands between them
		}
		if r.VirtualAddress != uint32(from.Offset) || r.SymbolTableIndex != uint32(from.Symbol) || r.Type != imageRelAMD64Rel32 {
			t.Errorf("the place %d is %+v, want %+v", i, r, from)
		}
		if got := int32(binary.LittleEndian.Uint32(text[from.Offset:])); int64(got) != from.Addend+4 {
			t.Errorf("the addend at %d is %d, want %d", from.Offset, got, from.Addend+4)
		}
	}
	far, err := f.Sections[4].Data()
	if err != nil {
		t.Fatal(err)
	}
	if r := f.Sections[4].Relocs[0]; r.Type != imageRelAMD64Addr64 || r.SymbolTableIndex != 3 || binary.LittleEndian.Uint64(far) != 8 {
		t.Errorf("the address is %+v with %x", r, far)
	}
}

// TestCOFFNames: the table of the long names stands behind the symbols, starts with its own
// size and ends the file, and a symbol has the place of its name there only when the name is
// longer than 8 bytes.
// covers native-windows: VR-3448
func TestCOFFNames(t *testing.T) {
	u := coffSample()
	u.Symbols[0].Name = "exactly8"
	data, err := os.ReadFile(coffFile(t, u))
	if err != nil {
		t.Fatal(err)
	}
	symbols := data[binary.LittleEndian.Uint32(data[8:]):]
	table := symbols[coffSymbolSize*len(u.Symbols):]
	if size := binary.LittleEndian.Uint32(table); int(size) != len(table) {
		t.Errorf("the table says that it has %d bytes, and has %d", size, len(table))
	}
	// The names stand there without anything between them: the one of the section is the first.
	if want := ".rdata_far\x00main_zeroed\x00"; string(table[4:]) != want {
		t.Errorf("the table has %q, want %q", table[4:], want)
	}
	for i, s := range u.Symbols {
		entry := symbols[coffSymbolSize*i:]
		if len(s.Name) <= coffNameSize {
			if got := string(bytes.TrimRight(entry[:coffNameSize], "\x00")); got != s.Name {
				t.Errorf("the symbol %d is %q, want %q", i, got, s.Name)
			}
			continue
		}
		at := binary.LittleEndian.Uint32(entry[4:])
		if binary.LittleEndian.Uint32(entry) != 0 || at < 4 || !bytes.HasPrefix(table[at:], append([]byte(s.Name), 0)) {
			t.Errorf("the name of the symbol %d is at %d", i, at)
		}
	}
}

// TestReadCOFF compares what llvm-readobj reads in the object file.
// covers native-windows: VR-3448
func TestReadCOFF(t *testing.T) {
	tool, err := exec.LookPath("llvm-readobj")
	if err != nil {
		t.Skip(err)
	}
	out, err := exec.Command(tool, "--file-headers", "--sections", "--symbols", "--relocs", coffFile(t, coffSample())).CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	text := regexp.MustCompile(`\s+`).ReplaceAllString(string(out), " ")
	for _, want := range []string{
		"Format: COFF-x86-64", "Machine: IMAGE_FILE_MACHINE_AMD64 (0x8664)", "SectionCount: 5", "TimeDateStamp: 1970-01-01 00:00:00 (0x0)", "SymbolCount: 7",
		"IMAGE_SCN_ALIGN_16BYTES (0x500000) IMAGE_SCN_CNT_CODE (0x20) IMAGE_SCN_MEM_EXECUTE (0x20000000) IMAGE_SCN_MEM_READ (0x40000000) ]",
		"Name: .rdata_far", "IMAGE_SCN_CNT_UNINITIALIZED_DATA (0x80)",
		"0xC IMAGE_REL_AMD64_REL32 counter (2)", "0x1A IMAGE_REL_AMD64_REL32 main_zeroed (4)", "0x36 IMAGE_REL_AMD64_REL32 twice (6)", "0x0 IMAGE_REL_AMD64_ADDR64 ten (3)",
		"Name: use Value: 8 Section: .text (1) BaseType: Null (0x0) ComplexType: Function (0x2) StorageClass: External (0x2) AuxSymbolCount: 0",
		"Name: twice Value: 0 Section: IMAGE_SYM_UNDEFINED (0)",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("llvm-readobj does not read %q in\n%s", want, out)
		}
	}
}

// mingwLinkers are the ways to link a program for Windows that the machine may have.
var mingwLinkers = [][]string{{"x86_64-w64-mingw32-gcc"}, {"x86_64-w64-mingw32-gcc", "-Wl,--image-base,0x180000000"}, {"clang", "--target=x86_64-w64-mingw32", "-fuse-ld=lld"}}

// linkCOFF links the unit with a main of C with each of mingwLinkers and gives the program
// to check. It skips the test when none is there.
func linkCOFF(t *testing.T, u *Unit, c string, check func(t *testing.T, f *pe.File)) {
	t.Helper()
	object := coffFile(t, u)
	src := filepath.Join(t.TempDir(), "main.c")
	if err := os.WriteFile(src, []byte(c), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := exec.LookPath(mingwLinkers[0][0]); err != nil {
		t.Skip(err) // clang needs its files
	}
	for _, cc := range mingwLinkers {
		t.Run(strings.Join(cc, " "), func(t *testing.T) {
			for _, tool := range []string{cc[0], "ld.lld"} {
				if _, err := exec.LookPath(tool); err != nil && (tool == cc[0] || cc[0] == "clang") {
					t.Skip(err)
				}
			}
			name := filepath.Join(t.TempDir(), "program.exe")
			if out, err := exec.Command(cc[0], append(slices.Clone(cc[1:]), "-o", name, src, object)...).CombinedOutput(); err != nil {
				t.Fatalf("%v\n%s", err, out)
			}
			check(t, openPE(t, name))
		})
	}
}

// TestLinkCOFF links the object with a main of C and follows every place in the program:
// it leads to its symbol. The programs of internal/e2e run such files.
// covers native-windows: VR-3448
func TestLinkCOFF(t *testing.T) {
	u := coffSample()
	linkCOFF(t, u, "long long twice(long long n) { return 2 * n; }\nlong long use(void);\nint main(void) { return use() != 0; }\n", func(t *testing.T, f *pe.File) {
		base := f.OptionalHeader.(*pe.OptionalHeader64).ImageBase
		address := map[string]uint64{}
		for _, s := range f.Symbols {
			if s.SectionNumber > 0 && (address[s.Name] == 0 || s.StorageClass == coffExternal) {
				address[s.Name] = uint64(f.Sections[s.SectionNumber-1].VirtualAddress) + uint64(s.Value)
			}
		}
		at := func(a uint64, n int) []byte {
			for _, s := range f.Sections {
				if a >= uint64(s.VirtualAddress) && a+uint64(n) <= uint64(s.VirtualAddress)+uint64(s.Size) {
					data, err := s.Data()
					if err != nil {
						t.Fatal(err)
					}
					return data[a-uint64(s.VirtualAddress):][:n]
				}
			}
			t.Fatalf("nothing is at %#x", a)
			return nil
		}
		for _, r := range u.Relocs {
			where := address["add"] + r.Offset
			if r.Section == 4 {
				where = address["pointer"] + r.Offset
			}
			target := address[u.Symbols[r.Symbol].Name]
			if where < 0x1000 || target == 0 {
				t.Fatalf("the program has no symbol for %+v", r)
			}
			if r.Kind == RelocAbs64 {
				if got := binary.LittleEndian.Uint64(at(where, 8)); got != base+target+uint64(r.Addend) {
					t.Errorf("the address at %#x is %#x, want %#x", where, got, base+target+uint64(r.Addend))
				}
				continue
			}
			got := where + uint64(int64(int32(binary.LittleEndian.Uint32(at(where, 4)))))
			if want := target + uint64(r.Addend); got != want {
				t.Errorf("the place at %#x leads to %#x, want %#x (%s)", where, got, want, u.Symbols[r.Symbol].Name)
			}
		}
	})
}

// TestCOFFManyRelocs has sections with as many places as the count in the header holds,
// one fewer, and more: the count stands in the first entry then.
// covers native-windows: VR-3448
func TestCOFFManyRelocs(t *testing.T) {
	for _, n := range []int{coffMostRelocs - 1, coffMostRelocs, 70000} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			u := &Unit{
				Sections: []UnitSection{{Name: ".text", Data: []byte{0xc3}, Code: true}, {Name: ".data", Data: make([]byte, 8*n), Align: 8, Writes: true}},
				Symbols:  []UnitSymbol{{Name: "table", Section: 1, Global: true}, {Name: "f", Section: 0, Global: true}},
			}
			for i := range n {
				u.Relocs = append(u.Relocs, Reloc{Section: 1, Offset: uint64(8 * i), Kind: RelocAbs64, Symbol: 1, Addend: int64(i)})
			}
			name := coffFile(t, u)
			data, err := os.ReadFile(name)
			if err != nil {
				t.Fatal(err)
			}
			// An entry with nothing but the number of all of them comes first, when there are too many for the head of the section.
			first := data[binary.LittleEndian.Uint32(data[20+40+24:]):][:10]
			if want := append(binary.LittleEndian.AppendUint32(nil, uint32(n+1)), 0, 0, 0, 0, 0, 0); n >= coffMostRelocs && !bytes.Equal(first, want) {
				t.Errorf("the first entry is % x, want % x", first, want)
			}
			if tool, err := exec.LookPath("llvm-readobj"); err != nil {
				t.Log(err)
			} else {
				out, err := exec.Command(tool, "--relocs", name).CombinedOutput()
				if got := bytes.Count(out, []byte("IMAGE_REL_AMD64_ADDR64 f (1)")); err != nil || got != n {
					t.Errorf("llvm-readobj reads %d of %d places: %v", got, n, err)
				}
			}
			linkCOFF(t, u, "extern long long table[];\nint main(void) { return table[0] == 0; }\n", func(t *testing.T, f *pe.File) {
				base, code := f.OptionalHeader.(*pe.OptionalHeader64).ImageBase, uint64(0)
				var table []byte
				for _, s := range f.Symbols {
					if s.StorageClass != coffExternal || s.SectionNumber <= 0 {
						continue
					}
					section := f.Sections[s.SectionNumber-1]
					switch s.Name {
					case "f":
						code = base + uint64(section.VirtualAddress) + uint64(s.Value)
					case "table":
						data, err := section.Data()
						if err != nil {
							t.Fatal(err)
						}
						table = data[s.Value:]
					}
				}
				if len(table) < 8*n || code == 0 {
					t.Fatalf("the table has %d bytes, and f is at %#x", len(table), code)
				}
				for i := range n {
					if got := binary.LittleEndian.Uint64(table[8*i:]); got != code+uint64(i) {
						t.Fatalf("the address %d is %#x, want %#x", i, got, code+uint64(i))
					}
				}
			})
		})
	}
}

// TestCOFFDebug: a number of 32 bits in what a debugger reads is a place in another such
// section, and not an address; llvm-dwarfdump finds nothing wrong with the whole.
// covers native-windows: VR-3448
func TestCOFFDebug(t *testing.T) {
	u := coffSample()
	u.AddDebug(debugProgram(), 0)
	name := coffFile(t, u)
	f := openPE(t, name)
	places := 0
	for _, s := range f.Sections {
		if strings.HasPrefix(s.Name, ".debug_") && s.Characteristics != 0x42100040 {
			t.Errorf("%s has the flags %#x", s.Name, s.Characteristics)
		}
		for _, r := range s.Relocs {
			if r.Type == imageRelAMD64Secrel {
				places++
				if to := f.Symbols[r.SymbolTableIndex]; !strings.HasPrefix(to.Name, ".debug_") || to.StorageClass != coffStatic || to.Type != 0 {
					t.Errorf("a place of %s refers to %+v", s.Name, to)
				}
			}
		}
	}
	if places == 0 {
		t.Error("no place refers to another section")
	}
	tool, err := exec.LookPath("llvm-dwarfdump")
	if err != nil {
		t.Skip(err)
	}
	if out, err := exec.Command(tool, "--verify", name).CombinedOutput(); err != nil {
		t.Errorf("%v\n%s", err, out)
	}
}

// TestWriteCOFFError has a writer that fails.
func TestWriteCOFFError(t *testing.T) {
	err := WriteCOFF(failingWriter{}, coffSample())
	appErr, ok := errors.FromError(err)
	if !ok {
		t.Fatalf("expected *errors.Error, got %T", err)
	}
	if !appErr.HasRoute("WriteCOFF.ObjectWriteFailed") {
		t.Errorf("unexpected failure path: %s", appErr.Route())
	}
}
