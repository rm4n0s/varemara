package obj

import (
	"bytes"
	"debug/macho"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/hosttest"
)

// machSample is sample with a table of addresses that is read only, a function
// that runs before main and adds 1 to counter, and a page of zeros between
// sections that have bytes.
func machSample() *Unit {
	u := sample()
	u.Sections[1].Name = ".data.first" // so that .rodata is the table
	u.Sections[1].Writes = true
	u.Sections = append(u.Sections,
		UnitSection{Name: ".bss.page", Zeros: 4096, Align: 4096, Writes: true},
		UnitSection{Name: ".rodata", Data: make([]byte, 16), Align: 8},
		UnitSection{Name: ".text.start", Data: []byte{0x48, 0x83, 0x05, 0, 0, 0, 0, 1, 0xc3}, Align: 16, Code: true}, // add qword [rip + counter], 1; ret
		UnitSection{Name: ".init_array", Data: make([]byte, 8), Align: 8, Writes: true})
	u.Symbols = append(u.Symbols,
		UnitSymbol{Name: "table", Section: 6, Size: 16, Global: true},
		UnitSymbol{Name: "start", Section: 7, Size: 9},
		UnitSymbol{Section: 5, OfSection: true})
	u.Relocs = append(u.Relocs,
		Reloc{Section: 6, Offset: 0, Kind: RelocAbs64, Symbol: 0},
		Reloc{Section: 6, Offset: 8, Kind: RelocAbs64, Symbol: 9, Addend: 4088},
		Reloc{Section: 7, Offset: 3, Kind: RelocPC32, Symbol: 2, Addend: -5},
		Reloc{Section: 8, Offset: 0, Kind: RelocAbs64, Symbol: 8})
	return u
}

// writeMachO writes the unit into a file and returns its name.
func writeMachO(t *testing.T, u *Unit) string {
	t.Helper()
	var buf bytes.Buffer
	if err := WriteMachO(&buf, u); err != nil {
		t.Fatal(err)
	}
	name := filepath.Join(t.TempDir(), "unit.o")
	if err := os.WriteFile(name, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	return name
}

// TestWriteMachO reads the object file for macOS back with Go's package.
func TestWriteMachO(t *testing.T) {
	f, err := macho.Open(writeMachO(t, machSample()))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	if f.Type != macho.TypeObj || f.Cpu != macho.CpuAmd64 || len(f.Loads) != 4 {
		t.Errorf("type %v, processor %v, %d commands", f.Type, f.Cpu, len(f.Loads))
	}
	const code = 0x80000400
	want := []macho.SectionHeader{
		{Seg: "__TEXT", Name: "__text", Size: 63, Align: 4, Nreloc: 6, Flags: code},
		{Seg: "__DATA", Name: "__data.first", Size: 16, Align: 3},
		{Seg: "__DATA", Name: "__data", Size: 8, Align: 3},
		{Seg: "__DATA", Name: "__bss", Size: 24, Align: 3, Flags: sZeroFill},
		{Seg: "__DATA", Name: "__const", Size: 8, Align: 3, Nreloc: 1},
		{Seg: "__DATA", Name: "__bss.page", Size: 4096, Align: 12, Flags: sZeroFill},
		{Seg: "__DATA", Name: "__const", Size: 16, Align: 3, Nreloc: 2},
		{Seg: "__TEXT", Name: "__text.start", Size: 9, Align: 4, Nreloc: 1, Flags: code},
		{Seg: "__DATA", Name: "__mod_init_func", Size: 8, Align: 3, Nreloc: 1, Flags: sModInitFuncs},
	}
	if len(f.Sections) != len(want) {
		t.Fatalf("%d sections, want %d", len(f.Sections), len(want))
	}
	for i, s := range f.Sections {
		got := s.SectionHeader
		if got.Addr%(1<<got.Align) != 0 || (got.Offset == 0) != (got.Flags == sZeroFill) {
			t.Errorf("%s stands at %#x, in the file at %#x", got.Name, got.Addr, got.Offset)
		}
		got.Addr, got.Offset, got.Reloff = 0, 0, 0
		if got != want[i] {
			t.Errorf("section %d: %+v, want %+v", i, got, want[i])
		}
	}
	var names []string
	for _, s := range f.Symtab.Syms {
		names = append(names, s.Name)
	}
	if want := strings.Fields("_ten _zeroed _pointer _start ltmp5 _add _use _counter _table _twice"); !slices.Equal(names, want) {
		t.Errorf("symbols %v, want %v", names, want)
	}
	if d := f.Dysymtab; d.Nlocalsym != 5 || d.Iextdefsym != 5 || d.Nextdefsym != 4 || d.Iundefsym != 9 || d.Nundefsym != 1 {
		t.Errorf("the groups of the symbols: %+v", d.DysymtabCmd)
	}
	zeroed, bss := f.Symtab.Syms[1], f.Sections[3]
	if zeroed.Sect != 4 || zeroed.Value != bss.Addr+16 {
		t.Errorf("_zeroed is %+v, want it 16 bytes into the section 4 at %#x", zeroed, bss.Addr)
	}
}

// TestLinkMachO links the object file with a main of C on a Mac, into a program and
// into a library, and runs it where the Mac runs programs for x86-64: every kind of
// reference is filled in.
func TestLinkMachO(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skipf("the linker of macOS reads the object file, and this machine is %s", runtime.GOOS)
	}
	const c = `
long add(long a, long b);
long use(void);
extern long counter;
extern void *const table[2];
long twice(long n) { return 2 * n; }
int main(void) {
	if (counter != 41) return 1;
	if (add(40, 2) != 42) return 2;
	if (use() != 41 + 10 + 5 + 100 + 14) return 3;
	if (use() != 41 + 10 + 10 + 100 + 14) return 4;
	if (table[0] != (void *)add) return 5;
	if (*(long *)table[1] != 0) return 6;
	return 42;
}
`
	object, dir := writeMachO(t, machSample()), t.TempDir()
	src := filepath.Join(dir, "main.c")
	if err := os.WriteFile(src, []byte(c), 0o644); err != nil {
		t.Fatal(err)
	}
	clang := func(args ...string) {
		t.Helper()
		args = append([]string{"-arch", "x86_64", "-mmacosx-version-min=12.0", "-Wall", "-Werror", "-Wl,-fatal_warnings"}, args...)
		if out, err := exec.Command("clang", args...).CombinedOutput(); err != nil {
			t.Fatalf("clang %v: %v\n%s", args, err, out)
		}
	}
	program, library, user := filepath.Join(dir, "program"), filepath.Join(dir, "libunit.dylib"), filepath.Join(dir, "user")
	clang("-o", program, src, object)
	twice := filepath.Join(dir, "twice.c")
	if err := os.WriteFile(twice, []byte("long twice(long n) { return 2 * n; }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	clang("-dynamiclib", "-o", library, twice, object)
	clang("-o", user, src, library)
	if why := hosttest.NoIntel(t); why != "" {
		t.Skip("the programs were linked and not run: " + why)
	}
	for _, name := range []string{program, user} {
		cmd := hosttest.Timed(t, 20, name)
		out, err := cmd.CombinedOutput()
		if code := cmd.ProcessState.ExitCode(); code != 42 {
			t.Errorf("%s ends with %d (%v), want 42\n%s", filepath.Base(name), code, err, out)
		}
	}
}

// TestWriteMachOZeros: a section whose name only starts as .bss does keeps its bytes,
// and a part of .bss has none.
func TestWriteMachOZeros(t *testing.T) {
	for _, tt := range []struct {
		section UnitSection
		zeros   bool
	}{
		{UnitSection{Name: ".bssdata", Data: []byte{42, 0, 0, 0}, Align: 4, Writes: true}, false},
		{UnitSection{Name: ".bss.stack", Zeros: 4, Align: 4, Writes: true}, true},
		{UnitSection{Name: ".bss", Zeros: 4, Align: 4, Writes: true}, true},
	} {
		t.Run(tt.section.Name, func(t *testing.T) {
			var b bytes.Buffer
			if err := WriteMachO(&b, &Unit{Machine: AMD64, Sections: []UnitSection{tt.section}}); err != nil {
				t.Fatal(err)
			}
			f, err := macho.NewFile(bytes.NewReader(b.Bytes()))
			if err != nil {
				t.Fatal(err)
			}
			got := f.Sections[0]
			if zeros := got.Flags == sZeroFill; zeros != tt.zeros || got.Size != 4 {
				t.Fatalf("the section is %+v, want zeros: %t, and 4 bytes", got.SectionHeader, tt.zeros)
			}
			if tt.zeros {
				return
			}
			if data, err := got.Data(); err != nil || !bytes.Equal(data, tt.section.Data) {
				t.Errorf("the section has %v (%v), want %v", data, err, tt.section.Data)
			}
		})
	}
}

// TestWriteMachOLimit writes a file as long as the limit, and refuses one that is a
// byte longer. The limit of WriteMachO is 4 GB, which no test writes.
func TestWriteMachOLimit(t *testing.T) {
	var whole bytes.Buffer
	if err := WriteMachO(&whole, machSample()); err != nil {
		t.Fatal(err)
	}
	size := uint64(whole.Len())
	var b bytes.Buffer
	if err := writeMachOWithin(&b, machSample(), size, platformMacOS, machMinOS); err != nil || !bytes.Equal(b.Bytes(), whole.Bytes()) {
		t.Errorf("a file of %d bytes, which is the limit: %d bytes, %v", size, b.Len(), err)
	}
	b.Reset()
	err := writeMachOWithin(&b, machSample(), size-1, platformMacOS, machMinOS)
	appErr, ok := errors.FromError(err)
	if !ok {
		t.Fatalf("expected *errors.Error, got %T", err)
	}
	if !appErr.HasRoute("writeMachOWithin.NotInMachO") {
		t.Errorf("unexpected failure path: %s", appErr.Route())
	}
	if appErr.Metadata["size"] != size {
		t.Errorf("metadata %v, want the size %d", appErr.Metadata, size)
	}
	if b.Len() > 0 {
		t.Errorf("%d bytes were written", b.Len())
	}
}

// TestWriteMachOErrors has units that cannot be an object file for macOS, and a
// writer that fails.
func TestWriteMachOErrors(t *testing.T) {
	with := func(change func(u *Unit)) *Unit {
		u := sample()
		change(u)
		return u
	}
	for _, tt := range []struct {
		name       string
		unit       *Unit
		key, value string // of the metadata
	}{
		{"an address of 32 bits", with(func(u *Unit) { u.Relocs[1].Kind = RelocAbs32 }), "symbol", "ten"},
		{"a distance of more than 32 bits", with(func(u *Unit) { u.Relocs[0].Addend = 1 << 31 }), "symbol", "counter"},
		{"a long name", with(func(u *Unit) { u.Sections[2].Name = ".data.of.the.page" }), "section", ".data.of.the.page"},
		{"a section for a debugger", with(func(u *Unit) { u.Sections[1].Debug = true }), "section", ".rodata"},
		{"too many sections", &Unit{Sections: make([]UnitSection, 256)}, "", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var b bytes.Buffer
			err := WriteMachO(&b, tt.unit)
			appErr, ok := errors.FromError(err)
			if !ok {
				t.Fatalf("expected *errors.Error, got %T", err)
			}
			if !appErr.HasRoute("WriteMachO->writeMachOWithin.NotInMachO") {
				t.Errorf("unexpected failure path: %s", appErr.Route())
			}
			if tt.key != "" && appErr.Metadata[tt.key] != tt.value {
				t.Errorf("metadata %v, want %s %s", appErr.Metadata, tt.key, tt.value)
			}
			if b.Len() > 0 {
				t.Errorf("%d bytes were written", b.Len())
			}
		})
	}
	err := WriteMachO(failingWriter{}, sample())
	appErr, ok := errors.FromError(err)
	if !ok {
		t.Fatalf("expected *errors.Error, got %T", err)
	}
	if !appErr.HasRoute("WriteMachO->writeMachOWithin.ObjectWriteFailed") {
		t.Errorf("unexpected failure path: %s", appErr.Route())
	}
}

func TestIOSObject(t *testing.T) {
	err := WriteIOSObject(&bytes.Buffer{}, machSample(), false, 15<<16)
	appErr, ok := errors.FromError(err)
	if !ok {
		t.Fatalf("expected tagged error, got %v", err)
	}
	if !appErr.HasRoute("WriteIOSObject.NotInMachO") {
		t.Errorf("unexpected route: %s", appErr.Route())
	}

	for _, tc := range []struct {
		sim      bool
		platform uint32
	}{{false, 2}, {true, 7}} {
		var b bytes.Buffer
		const deployment = 16<<16 | 2<<8 | 1
		if err := WriteIOSObject(&b, machARM64Sample(), tc.sim, deployment); err != nil {
			t.Fatal(err)
		}
		file, err := macho.NewFile(bytes.NewReader(b.Bytes()))
		if err != nil {
			t.Fatal(err)
		}
		count := 0
		for _, load := range file.Loads {
			raw := load.Raw()
			if file.ByteOrder.Uint32(raw) == lcBuildVersion {
				count++
				if len(raw) < 24 || file.ByteOrder.Uint32(raw[8:]) != tc.platform || file.ByteOrder.Uint32(raw[12:]) != deployment {
					t.Errorf("wrong iOS version command: %x", raw)
				}
			}
		}
		if count != 1 {
			t.Errorf("got %d build commands", count)
		}
	}
}
