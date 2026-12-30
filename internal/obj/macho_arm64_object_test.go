package obj

import (
	"bytes"
	"debug/macho"
	"encoding/binary"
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

// machARM64Sample is a unit for arm64 with every reference that the assembler writes
// for it, with and without a number that is added. The function sum adds the numbers
// at counter, bytes+9, +10, +12, +16 and +8, stores the sum at page+4104, which is
// another page than the one of page, calls twice, which another file has, and ends in
// last, which adds 1.
func machARM64Sample() *Unit {
	const (
		text = iota
		data
		zeros
		cold
		table
	)
	const (
		counter = iota
		numbers
		last
		sum
		page
		twice
		pointers
	)
	u := &Unit{Machine: ARM64}
	var code []byte
	word := func(w uint32) { code = binary.LittleEndian.AppendUint32(code, w) }
	refer := func(w uint32, kind RelocKind, symbol int, addend int64) {
		u.Relocs = append(u.Relocs, Reloc{Section: text, Offset: uint64(len(code)), Kind: kind, Symbol: symbol, Addend: addend})
		word(w)
	}
	const adrp, add = 0x90000009, 0x8b0a0000 // adrp x9, ...; add x0, x0, x10
	word(0xa9bf7bfd)                         // stp x29, x30, [sp, -16]!
	refer(adrp, RelocPage21, counter, 0)
	refer(0xf9400120, RelocMem64, counter, 0) // ldr x0, [x9, ...]
	refer(adrp, RelocPage21, numbers, 8)
	refer(0x3940012a, RelocMem8, numbers, 9) // ldrb w10, [x9, ...]
	word(add)
	refer(0x7940012a, RelocMem16, numbers, 10) // ldrh w10, [x9, ...]
	word(add)
	refer(0xb940012a, RelocMem32, numbers, 12) // ldr w10, [x9, ...]
	word(add)
	refer(0x3dc00120, RelocMem128, numbers, 16) // ldr q0, [x9, ...]
	word(0x9e66000a)                            // fmov x10, d0
	word(add)
	refer(0x91000129, RelocAdd12, numbers, 8) // add x9, x9, ...
	word(0x3940012a)                          // ldrb w10, [x9]
	word(add)
	refer(adrp, RelocPage21, page, 4104)
	refer(0xf9000120, RelocMem64, page, 4104) // str x0, [x9, ...]
	refer(0x94000000, RelocCall26, twice, 0)  // bl
	word(0xa8c17bfd)                          // ldp x29, x30, [sp], 16
	refer(0x14000000, RelocJump26, last, 0)   // b

	bytes := make([]byte, 32)
	bytes[8], bytes[9] = 1, 2
	binary.LittleEndian.PutUint16(bytes[10:], 300)
	binary.LittleEndian.PutUint32(bytes[12:], 70000)
	binary.LittleEndian.PutUint64(bytes[16:], 1<<40)
	u.Sections = []UnitSection{
		{Name: ".text", Data: code, Align: 4, Code: true},
		{Name: ".data", Data: append(bytes, 41, 0, 0, 0, 0, 0, 0, 0), Align: 16, Writes: true},
		{Name: ".bss", Zeros: 8192, Align: 4096, Writes: true},
		{Name: ".text.cold", Data: []byte{0x00, 0x04, 0x00, 0x91, 0xc0, 0x03, 0x5f, 0xd6}, Align: 4, Code: true}, // add x0, x0, 1; ret
		{Name: ".data.rel.ro", Data: make([]byte, 16), Align: 8, Writes: true},
	}
	u.Symbols = []UnitSymbol{
		{Name: "counter", Section: data, Offset: 32, Size: 8, Global: true},
		{Name: "bytes", Section: data, Size: 32},
		{Name: "last", Section: cold, Size: 8},
		{Name: "sum", Section: text, Size: uint64(len(code)), Global: true},
		{Name: "page", Section: zeros, Size: 8192, Global: true},
		{Name: "twice", Section: UndefinedSection},
		{Name: "pointers", Section: table, Size: 16, Global: true},
	}
	u.Relocs = append(u.Relocs,
		Reloc{Section: table, Offset: 0, Kind: RelocAbs64, Symbol: sum},
		Reloc{Section: table, Offset: 8, Kind: RelocAbs64, Symbol: page, Addend: 4104})
	return u
}

// TestWriteMachOARM64 reads the object file for arm64 back with Go's package: a number
// that is added to the address in an instruction stands in an entry of its own in front
// of the one of the symbol, and the one of a table in the place itself.
func TestWriteMachOARM64(t *testing.T) {
	f, err := macho.Open(writeMachO(t, machARM64Sample()))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	if f.Type != macho.TypeObj || f.Cpu != macho.CpuArm64 || f.SubCpu != 0 {
		t.Errorf("type %v, processor %v, %d", f.Type, f.Cpu, f.SubCpu)
	}
	// The symbols are the local ones, then sum and the others that other files see.
	const numbers, last, counter, page, twice = 0, 1, 2, 4, 6
	addend := func(at, n uint32) macho.Reloc {
		return macho.Reloc{Addr: at, Value: n, Type: armAddend, Len: 2}
	}
	symbol := func(at, n uint32, kind uint8) macho.Reloc {
		return macho.Reloc{Addr: at, Value: n, Type: kind, Len: 2, Pcrel: kind != armPageOff12, Extern: true}
	}
	want := []macho.Reloc{
		symbol(4, counter, armPage21), symbol(8, counter, armPageOff12),
		addend(12, 8), symbol(12, numbers, armPage21),
		addend(16, 9), symbol(16, numbers, armPageOff12),
		addend(24, 10), symbol(24, numbers, armPageOff12),
		addend(32, 12), symbol(32, numbers, armPageOff12),
		addend(40, 16), symbol(40, numbers, armPageOff12),
		addend(52, 8), symbol(52, numbers, armPageOff12),
		addend(64, 4104), symbol(64, page, armPage21),
		addend(68, 4104), symbol(68, page, armPageOff12),
		symbol(72, twice, armBranch26), symbol(80, last, armBranch26),
	}
	if got := f.Sections[0].Relocs; !slices.Equal(got, want) {
		t.Errorf("the relocations of the code are\n%+v, want\n%+v", got, want)
	}
	if code, err := f.Sections[0].Data(); err != nil || !bytes.Equal(code, machARM64Sample().Sections[0].Data) {
		t.Errorf("the code is %x (%v)", code, err)
	}
	if table, err := f.Sections[4].Data(); err != nil || binary.LittleEndian.Uint64(table[8:]) != 4104 || len(f.Sections[4].Relocs) != 2 {
		t.Errorf("the table is %x with %d relocations (%v)", table, len(f.Sections[4].Relocs), err)
	}
	var names []string
	for _, s := range f.Symtab.Syms {
		names = append(names, s.Name)
	}
	if want := strings.Fields("_bytes _last _counter _sum _page _pointers _twice"); !slices.Equal(names, want) {
		t.Errorf("symbols %v, want %v", names, want)
	}
}

// TestLinkMachOARM64 links the object file for arm64 with a main of C on a Mac, into a
// program and into a library, and runs it on Apple's processor: every kind of
// reference is filled in.
func TestLinkMachOARM64(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skipf("the linker of macOS reads the object file, and this machine is %s", runtime.GOOS)
	}
	const c = `
long sum(void);
extern long counter, page[1024];
extern void *const pointers[2];
int main(void) {
	long all = 41 + 1 + 2 + 300 + 70000 + (1L << 40);
	if (counter != 41) return 1;
	if (sum() != 2 * all + 1) return 2;
	if (page[513] != all || page[512] != 0 || page[1] != 0) return 3;
	if (pointers[0] != (void *)sum) return 4;
	if (pointers[1] != (void *)&page[513]) return 5;
	return 42;
}
`
	object, dir := writeMachO(t, machARM64Sample()), t.TempDir()
	src, twice := filepath.Join(dir, "main.c"), filepath.Join(dir, "twice.c")
	for name, text := range map[string]string{src: c, twice: "long twice(long n);\nlong twice(long n) { return 2 * n; }\n"} {
		if err := os.WriteFile(name, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	clang := func(args ...string) {
		t.Helper()
		args = append([]string{"-arch", "arm64", "-mmacosx-version-min=12.0", "-Wall", "-Werror", "-Wl,-fatal_warnings"}, args...)
		if out, err := exec.Command("clang", args...).CombinedOutput(); err != nil {
			t.Fatalf("clang %v: %v\n%s", args, err, out)
		}
	}
	program, library, user := filepath.Join(dir, "program"), filepath.Join(dir, "libunit.dylib"), filepath.Join(dir, "user")
	clang("-o", program, src, twice, object)
	clang("-dynamiclib", "-o", library, twice, object)
	clang("-o", user, src, library)
	if runtime.GOARCH != "arm64" {
		t.Skip("the programs were linked and not run: a Mac with an Intel processor runs none for arm64")
	}
	for _, name := range []string{program, user} {
		cmd := hosttest.Timed(t, 20, name)
		out, err := cmd.CombinedOutput()
		if code := cmd.ProcessState.ExitCode(); code != 42 {
			t.Errorf("%s ends with %d (%v), want 42\n%s", filepath.Base(name), code, err, out)
		}
	}
}

// TestMachOARM64Limits: an entry of a number has 24 bits for it, and the data of a
// program for macOS has no address of 32 bits and, here, no distance.
func TestMachOARM64Limits(t *testing.T) {
	for _, tt := range []struct {
		name  string
		reloc Reloc
		entry uint32 // what the entry of the number has, when the reference is one
		ok    bool
	}{
		{"the largest number", Reloc{Kind: RelocPage21, Addend: 1<<23 - 1}, 1<<23 - 1, true},
		{"one more", Reloc{Kind: RelocPage21, Addend: 1 << 23}, 0, false},
		{"the smallest number", Reloc{Kind: RelocAdd12, Addend: -1 << 23}, 1 << 23, true},
		{"one less", Reloc{Kind: RelocAdd12, Addend: -1<<23 - 1}, 0, false},
		{"a number below 0", Reloc{Kind: RelocMem8, Addend: -1}, 1<<24 - 1, true},
		{"an address of 32 bits", Reloc{Kind: RelocAbs32}, 0, false},
		{"a distance", Reloc{Kind: RelocPC32}, 0, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var b bytes.Buffer
			err := WriteMachO(&b, &Unit{
				Machine:  ARM64,
				Sections: []UnitSection{{Name: ".text", Data: make([]byte, 4), Align: 4, Code: true}},
				Symbols:  []UnitSymbol{{Name: "f", Size: 4, Global: true}},
				Relocs:   []Reloc{tt.reloc},
			})
			if !tt.ok {
				appErr, ok := errors.FromError(err)
				if !ok {
					t.Fatalf("expected *errors.Error, got %T", err)
				}
				if !appErr.HasRoute("WriteMachO->writeMachOWithin.NotInMachO") || appErr.Metadata["symbol"] != "f" {
					t.Errorf("unexpected failure path: %s, metadata %v", appErr.Route(), appErr.Metadata)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			f, err := macho.NewFile(bytes.NewReader(b.Bytes()))
			if err != nil {
				t.Fatal(err)
			}
			if r := f.Sections[0].Relocs; len(r) != 2 || r[0].Type != armAddend || r[0].Value != tt.entry {
				t.Errorf("the relocations are %+v, want the number %#x first", r, tt.entry)
			}
		})
	}
}

// TestMachOOtherMachine: macOS runs on two processors alone.
func TestMachOOtherMachine(t *testing.T) {
	err := WriteMachO(&bytes.Buffer{}, &Unit{Machine: ARM64 + 1})
	appErr, ok := errors.FromError(err)
	if !ok {
		t.Fatalf("expected *errors.Error, got %T", err)
	}
	if !appErr.HasRoute("WriteMachO->writeMachOWithin.NotInMachO") || appErr.Metadata["machine"] == nil {
		t.Errorf("unexpected failure path: %s, metadata %v", appErr.Route(), appErr.Metadata)
	}
}

// TestMachOARM64Import takes the address of a function in libSystem. A
// plain ADRP and ADD cannot name a function in a different image.
func TestMachOARM64Import(t *testing.T) {
	var code []byte
	for _, ins := range []uint32{0x90000009, 0x91000120, 0xd65f03c0} { // adrp x9; add x0, x9; ret
		code = binary.LittleEndian.AppendUint32(code, ins)
	}
	u := &Unit{
		Machine:  ARM64,
		Sections: []UnitSection{{Name: ".text", Data: code, Align: 4, Code: true}},
		Symbols:  []UnitSymbol{{Name: "address", Section: 0, Size: 12, Global: true}, {Name: "getpid", Section: UndefinedSection}},
		Relocs:   []Reloc{{Kind: RelocPage21, Symbol: 1}, {Kind: RelocAdd12, Symbol: 1, Offset: 4}},
	}
	object := writeMachO(t, u)
	f, err := macho.Open(object)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := f.Close(); err != nil {
			t.Error(err)
		}
	}()
	text := f.Section("__text")
	data, err := text.Data()
	if err != nil {
		t.Fatal(err)
	}
	if len(text.Relocs) != 2 || text.Relocs[0].Type != 5 || text.Relocs[1].Type != 6 || binary.LittleEndian.Uint32(data[4:]) != 0xf9400120 {
		t.Errorf("want ADRP and LDR through the GOT, got %x with %+v", data, text.Relocs)
	}
	if binary.LittleEndian.Uint32(code[4:]) != 0x91000120 || u.Relocs[1].Kind != RelocAdd12 {
		t.Fatal("writing the object changed the input")
	}
	if runtime.GOOS == "darwin" && runtime.GOARCH == "arm64" {
		bin := filepath.Join(t.TempDir(), "program")
		cmd := hosttest.Timed(t, 30, hosttest.OpenCC(t, "clang"), object, "-x", "c", "-", "-o", bin)
		cmd.Stdin = strings.NewReader("#include <unistd.h>\nextern pid_t (*address(void))(void);\nint main(void) { return address() != getpid; }\n")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("link: %v\n%s", err, out)
		}
		if err := hosttest.Timed(t, 30, bin).Run(); err != nil {
			t.Fatal(err)
		}
	}
}

// Debug addresses refer to sections by their one-based number. Offsets
// between debug sections stay local to the object and need no relocation.
func TestMachODebugRelocations(t *testing.T) {
	u := &Unit{
		Machine: ARM64,
		Sections: []UnitSection{
			{Name: ".rodata", Data: make([]byte, 12), Align: 8},
			{Name: ".text", Data: make([]byte, 16), Code: true, Align: 16},
			{Name: ".debug_abbrev", Data: make([]byte, 8), Debug: true},
			{Name: ".debug_info", Data: make([]byte, 16), Debug: true},
		},
		Symbols: []UnitSymbol{{Section: 1, OfSection: true}, {Section: 2, OfSection: true}},
		Relocs: []Reloc{
			{Section: 3, Kind: RelocAbs32, Symbol: 1, Addend: 3},
			{Section: 3, Offset: 8, Kind: RelocAbs64, Symbol: 0, Addend: 4},
		},
	}
	binary.LittleEndian.PutUint32(u.Sections[3].Data, 3)
	var b bytes.Buffer
	if err := WriteMachO(&b, u); err != nil {
		t.Fatal(err)
	}
	f, err := macho.NewFile(bytes.NewReader(b.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	info := f.Section("__debug_info")
	if info == nil || info.Seg != "__DWARF" || info.Flags != 0x02000000 {
		t.Fatalf("debug info section: %+v", info)
	}
	if want := []macho.Reloc{{Addr: 8, Value: 2, Len: 3}}; !slices.Equal(info.Relocs, want) {
		t.Errorf("debug relocations %+v, want %+v", info.Relocs, want)
	}
	data, err := info.Data()
	if err != nil {
		t.Fatal(err)
	}
	if binary.LittleEndian.Uint32(data) != 3 || binary.LittleEndian.Uint64(data[8:]) != 16+4 {
		t.Errorf("debug offsets %x, want local offset 3 and code address 20", data)
	}
}

// An address pair must use the same imported symbol and base register.
// The destination register can differ from the base.
func TestMachImportPairs(t *testing.T) {
	symbols := []UnitSymbol{{Section: UndefinedSection}, {Section: UndefinedSection}, {Section: 0}}
	page := Reloc{Kind: RelocPage21}
	low := Reloc{Kind: RelocAdd12, Offset: 4}
	const add = 0x91000123 // add x3, x9, #0
	for _, tt := range []struct {
		name        string
		high, low   Reloc
		instruction uint32
		convert     bool
	}{
		{"import", page, low, add, true},
		{"different register", page, low, 0x91000143, false},
		{"different symbol", page, Reloc{Kind: RelocAdd12, Offset: 4, Symbol: 1}, add, false},
		{"local", Reloc{Kind: RelocPage21, Symbol: 2}, Reloc{Kind: RelocAdd12, Offset: 4, Symbol: 2}, add, false},
		{"another high relocation", Reloc{Kind: RelocCall26}, low, add, false},
		{"another low relocation", page, Reloc{Kind: RelocCall26, Offset: 4}, add, false},
		{"nonadjacent", page, Reloc{Kind: RelocAdd12, Offset: 8}, add, false},
		{"page addend", Reloc{Kind: RelocPage21, Addend: 1}, low, add, false},
		{"low addend", page, Reloc{Kind: RelocAdd12, Offset: 4, Addend: 1}, add, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			s := machSection{data: make([]byte, 12), relocs: []Reloc{tt.high, tt.low}}
			binary.LittleEndian.PutUint32(s.data, 0x90000009) // adrp x9
			binary.LittleEndian.PutUint32(s.data[tt.low.Offset:], tt.instruction)
			want := slices.Clone(s.data)
			relocs := slices.Clone(s.relocs)
			if tt.convert {
				binary.LittleEndian.PutUint32(want[4:], 0xf9400123) // ldr x3, [x9]
				relocs[0].Kind, relocs[1].Kind = machGOTPage, machGOTOffset
			}
			machImports(&s, symbols)
			if !bytes.Equal(s.data, want) || !slices.Equal(s.relocs, relocs) {
				t.Errorf("got %x %+v, want %x %+v", s.data, s.relocs, want, relocs)
			}
		})
	}
}
