package obj

import (
	"bytes"
	"debug/elf"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/hosttest"
)

// sample has a function that adds, one that calls a function of C, reads a
// variable of each kind and follows a pointer that the linker fills in.
//
//	add:    lea rax, [rdi + rsi]
//	        ret
//	use:    push rbx
//	        mov rbx, [rip + counter]      .data, 40
//	        add rbx, [rip + ten]          .rodata, 10: a local symbol
//	        add qword [rip + zeroed], 5   .bss
//	        add rbx, [rip + zeroed]
//	        mov rax, [rip + pointer]      the address of ten + 8, where 100 is
//	        add rbx, [rax]
//	        mov edi, 7
//	        call twice                    14
//	        add rax, rbx
//	        pop rbx
//	        ret
func sample() *Unit {
	text := []byte{
		0x48, 0x8d, 0x04, 0x37, 0xc3, 0xcc, 0xcc, 0xcc, // 0: add
		0x53,                         // 8: use
		0x48, 0x8b, 0x1d, 0, 0, 0, 0, // 9, field at 12
		0x48, 0x03, 0x1d, 0, 0, 0, 0, // 16, field at 19
		0x48, 0x83, 0x05, 0, 0, 0, 0, 5, // 23, field at 26, and a byte behind it
		0x48, 0x03, 0x1d, 0, 0, 0, 0, // 31, field at 34
		0x48, 0x8b, 0x05, 0, 0, 0, 0, // 38, field at 41
		0x48, 0x03, 0x18, // 45
		0xbf, 7, 0, 0, 0, // 48
		0xe8, 0, 0, 0, 0, // 53, field at 54
		0x48, 0x01, 0xd8, 0x5b, 0xc3, // 58
	}
	return &Unit{
		Sections: []UnitSection{
			{Name: ".text", Data: text, Align: 16, Code: true},
			{Name: ".rodata", Data: []byte{10, 0, 0, 0, 0, 0, 0, 0, 100, 0, 0, 0, 0, 0, 0, 0}, Align: 8},
			{Name: ".data", Data: []byte{40, 0, 0, 0, 0, 0, 0, 0}, Align: 8, Writes: true},
			{Name: ".bss", Zeros: 24, Align: 8, Writes: true},
			{Name: ".data.rel.ro", Data: make([]byte, 8), Align: 8, Writes: true},
		},
		Symbols: []UnitSymbol{
			{Name: "add", Section: 0, Offset: 0, Size: 5, Global: true},
			{Name: "use", Section: 0, Offset: 8, Size: 55, Global: true},
			{Name: "counter", Section: 2, Size: 8, Global: true},
			{Name: "ten", Section: 1, Size: 8},
			{Name: "zeroed", Section: 3, Offset: 16, Size: 8},
			{Name: "pointer", Section: 4, Size: 8},
			{Name: "twice", Section: UndefinedSection},
		},
		Relocs: []Reloc{
			{Section: 0, Offset: 12, Kind: RelocPC32, Symbol: 2, Addend: -4},
			{Section: 0, Offset: 19, Kind: RelocPC32, Symbol: 3, Addend: -4},
			{Section: 0, Offset: 26, Kind: RelocPC32, Symbol: 4, Addend: -5},
			{Section: 0, Offset: 34, Kind: RelocPC32, Symbol: 4, Addend: -4},
			{Section: 0, Offset: 41, Kind: RelocPC32, Symbol: 5, Addend: -4},
			{Section: 4, Offset: 0, Kind: RelocAbs64, Symbol: 3, Addend: 8},
			{Section: 0, Offset: 54, Kind: RelocPLT32, Symbol: 6, Addend: -4},
		},
	}
}

func writeUnit(t *testing.T, u *Unit) string {
	t.Helper()
	var buf bytes.Buffer
	if err := WriteObject(&buf, u); err != nil {
		t.Fatal(err)
	}
	name := filepath.Join(t.TempDir(), "unit.o")
	if err := os.WriteFile(name, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	return name
}

// TestWriteObject reads the object file back with Go's package.
func TestWriteObject(t *testing.T) {
	f, err := elf.Open(writeUnit(t, sample()))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	if f.Type != elf.ET_REL || f.Machine != elf.EM_X86_64 || f.Entry != 0 || len(f.Progs) != 0 {
		t.Errorf("type %v, machine %v, entry %d, %d segments", f.Type, f.Machine, f.Entry, len(f.Progs))
	}
	sections := []struct {
		name  string
		kind  elf.SectionType
		flags elf.SectionFlag
		size  uint64
		align uint64
	}{
		{".text", elf.SHT_PROGBITS, elf.SHF_ALLOC | elf.SHF_EXECINSTR, 63, 16},
		{".rodata", elf.SHT_PROGBITS, elf.SHF_ALLOC, 16, 8},
		{".data", elf.SHT_PROGBITS, elf.SHF_ALLOC | elf.SHF_WRITE, 8, 8},
		{".bss", elf.SHT_NOBITS, elf.SHF_ALLOC | elf.SHF_WRITE, 24, 8},
		{".data.rel.ro", elf.SHT_PROGBITS, elf.SHF_ALLOC | elf.SHF_WRITE, 8, 8},
		{".note.GNU-stack", elf.SHT_PROGBITS, 0, 0, 1},
		{".rela.text", elf.SHT_RELA, elf.SHF_INFO_LINK, 6 * relaSize, 8},
		{".rela.data.rel.ro", elf.SHT_RELA, elf.SHF_INFO_LINK, relaSize, 8},
	}
	for _, want := range sections {
		s := f.Section(want.name)
		if s == nil {
			t.Errorf("no section %s", want.name)
			continue
		}
		if s.Type != want.kind || s.Flags != want.flags || s.Size != want.size || s.Addralign != want.align || s.Offset%want.align != 0 {
			t.Errorf("%s: %+v, want %+v", want.name, s.SectionHeader, want)
		}
	}
	symbols, err := f.Symbols()
	if err != nil {
		t.Fatal(err)
	}
	globals := false
	found := map[string]elf.Symbol{}
	for _, s := range symbols {
		found[s.Name] = s
		global := elf.ST_BIND(s.Info) == elf.STB_GLOBAL
		if globals && !global {
			t.Errorf("the local symbol %s stands behind a global one", s.Name)
		}
		globals = globals || global
	}
	if len(symbols) != 7 || found["twice"].Section != elf.SHN_UNDEF || elf.ST_TYPE(found["use"].Info) != elf.STT_FUNC ||
		found["use"].Value != 8 || elf.ST_BIND(found["ten"].Info) != elf.STB_LOCAL || elf.ST_TYPE(found["ten"].Info) != elf.STT_OBJECT {
		t.Errorf("symbols: %+v", symbols)
	}
}

// TestLinkObject links the object with a main of C, with every C compiler
// that the machine has, and runs the program: every kind of reference is filled in.
// covers: VR-1172
func TestLinkObject(t *testing.T) {
	const c = `
long add(long a, long b);
long use(void);
extern long counter;
long twice(long n) { return 2 * n; }
int main(void) {
	if (add(40, 2) != 42) return 1;
	if (use() != 40 + 10 + 5 + 100 + 14) return 2;
	counter = 50;
	if (use() != 50 + 10 + 10 + 100 + 14) return 3;
	return 42;
}
`
	object := writeUnit(t, sample())
	hosttest.LinuxAMD64(t, "the object file that a C compiler links here")
	src := filepath.Join(t.TempDir(), "main.c")
	if err := os.WriteFile(src, []byte(c), 0o644); err != nil {
		t.Fatal(err)
	}
	linked := false
	for _, cc := range []string{"gcc", "clang"} {
		if _, err := exec.LookPath(cc); err != nil {
			continue
		}
		linked = true
		// As a program that can be loaded anywhere, which is the default of
		// most systems, and as one that cannot.
		for _, mode := range []string{"-pie", "-no-pie"} {
			name := filepath.Join(t.TempDir(), "program")
			out, err := exec.Command(cc, "-Wall", "-Werror", "-fPIE", mode, "-Wl,--fatal-warnings", "-o", name, src, object).CombinedOutput()
			if err != nil {
				t.Errorf("%s %s: %v\n%s", cc, mode, err, out)
				continue
			}
			if _, code := runExe(t, name); code != 42 {
				t.Errorf("%s %s: the program ends with %d, want 42", cc, mode, code)
			}
		}
	}
	if !linked {
		t.Skip("no C compiler is installed")
	}
}

// TestWriteObjectError has a writer that fails.
func TestWriteObjectError(t *testing.T) {
	err := WriteObject(failingWriter{}, sample())
	appErr, ok := errors.FromError(err)
	if !ok {
		t.Fatalf("expected *errors.Error, got %T", err)
	}
	if !appErr.HasRoute("WriteObject.ObjectWriteFailed") {
		t.Errorf("unexpected failure path: %s", appErr.Route())
	}
}

// TestSectionsOfZeros: .bss and its parts have no bytes in an object file, and a
// section whose name only starts like it keeps its bytes.
// covers: VR-1218
func TestSectionsOfZeros(t *testing.T) {
	tests := []struct {
		name string
		zero bool
	}{
		{".bss", true}, {".bss.stack", true}, {".bssdata", false}, {".bss_x", false}, {".data", false}, {".sbss", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := UnitSection{Name: tt.name, Align: 8, Writes: true}
			if tt.zero {
				s.Zeros = 16
			} else {
				s.Data = []byte{1, 2, 3, 4}
			}
			var out bytes.Buffer
			if err := WriteObject(&out, &Unit{Sections: []UnitSection{s}}); err != nil {
				t.Fatal(err)
			}
			f, err := elf.NewFile(bytes.NewReader(out.Bytes()))
			if err != nil {
				t.Fatal(err)
			}
			got := f.Section(tt.name)
			if got == nil || (got.Type == elf.SHT_NOBITS) != tt.zero || got.Size != max(s.Zeros, uint64(len(s.Data))) {
				t.Errorf("the section is %+v", got)
			}
			if IsBSS(tt.name) != tt.zero {
				t.Errorf("IsBSS(%q) = %v", tt.name, !tt.zero)
			}
		})
	}
}
