package obj

import (
	"bytes"
	"debug/elf"
	"encoding/binary"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/asm"
	"github.com/rm4n0s/varemara/internal/native/fix"
	"github.com/rm4n0s/varemara/internal/source"
)

// assembleARM64 returns the object of a source for arm64.
func assembleARM64(t *testing.T, src string) *asm.Object {
	t.Helper()
	set := source.NewSet()
	var diags source.Diagnostics
	o := asm.AssembleFor(asm.ARM64, set.Add(&source.File{Name: "a.s", Content: []byte(src)}), &diags)
	for _, d := range diags.List() {
		t.Errorf("%s: %s", set.Position(d.Pos), d.Msg)
	}
	if o == nil {
		t.FailNow()
	}
	return o
}

// helloARM64 does what hello does, for arm64: it writes a text of the read-only
// data, adds to a variable of the data and to one of the zeroed memory, and ends
// with their sum.
const helloARM64 = `
.global _start
_start:
	mov w8, 64 // write
	mov w0, 1
	adrp x1, greeting
	add x1, x1, :lo12:greeting
	mov w2, 19
	svc 0
	adrp x1, counter
	ldr w0, [x1, :lo12:counter]
	add w0, w0, 1
	str w0, [x1, :lo12:counter]
	adrp x2, zeroed + 4 // of its bytes 4 to 8
	ldr w3, [x2, :lo12:zeroed + 4]
	add w3, w3, 2
	str w3, [x2, :lo12:zeroed + 4]
	bl sum
	mov w8, 94 // exit_group
	svc 0
	udf 0
.section .text.sum
sum:
	adrp x9, counter
	ldr w0, [x9, :lo12:counter]
	adrp x9, zeroed
	add x9, x9, :lo12:zeroed
	ldr w1, [x9, 4]
	add w0, w0, w1
	ret
.rodata
greeting: .ascii "hello from .rodata\n"
.data
counter: .long 39
.bss
	.zero 1048576
	.align 16
zeroed: .zero 16
`

// imageARM64 joins the sections of one object into an image, with the addresses
// filled in, which is as much of a linker as the test needs.
func imageARM64(t *testing.T, o *asm.Object, opts ExeOptions) *Image {
	t.Helper()
	img := &Image{Machine: map[string]Machine{asm.ARM64: ARM64, asm.RISCV64: RISCV64}[o.Processor]}
	places := make([]Section, len(o.Sections))
	starts := make([]uint64, len(o.Sections))
	for i, s := range o.Sections {
		into := map[string]Section{".text": Text, ".text.sum": Text, ".rodata": ROData, ".data": Data, ".bss": BSS}[s.Name]
		places[i] = into
		if into == BSS {
			img.BSS = s.Size
			continue
		}
		data := [...]*[]byte{Text: &img.Text, ROData: &img.ROData, Data: &img.Data}[into]
		starts[i] = uint64(len(*data))
		*data = append(*data, s.Data...)
	}
	for _, s := range o.Symbols {
		img.Symbols = append(img.Symbols, Symbol{Name: s.Name, Section: places[s.Section], Offset: starts[s.Section] + s.Offset, Size: s.Size})
	}
	l := LayoutOf(img, opts)
	for _, r := range o.Relocs {
		at := starts[r.Section] + r.Offset
		data := [...][]byte{Text: img.Text, ROData: img.ROData, Data: img.Data}[places[r.Section]]
		s := img.Symbols[r.Symbol]
		f := fix.Fixup{Offset: int32(at), Kind: r.Kind, Branch: r.Branch, Addend: r.Addend}
		if !f.Apply(data, l.Addr(places[r.Section], at), l.Addr(s.Section, s.Offset)) {
			t.Fatalf("the address of %s does not fit", s.Name)
		}
	}
	return img
}

// emulator returns the command that runs a program for arm64, with nothing in it
// on such a machine.
func emulator(t *testing.T) []string {
	t.Helper()
	if runtime.GOOS == "linux" && runtime.GOARCH == "arm64" {
		return nil
	}
	qemu, err := exec.LookPath("qemu-aarch64-static")
	if err != nil {
		t.Skip("qemu-aarch64-static is not installed")
	}
	return []string{qemu}
}

// TestRunARM64 runs a program in assembly alone, at two places in memory.
func TestRunARM64(t *testing.T) {
	qemu := emulator(t)
	for _, opts := range []ExeOptions{{}, {Base: 0x10000000}} {
		name := writeExe(t, imageARM64(t, assembleARM64(t, helloARM64), opts), opts)
		if out, code := runARM64(t, qemu, name); out != "hello from .rodata\n" || code != 42 {
			t.Errorf("wrote %q and ended with %d, want 42", out, code)
		}
	}
}

// runARM64 runs the program and returns what it wrote and its exit code.
func runARM64(t *testing.T, qemu []string, name string) (string, int) {
	t.Helper()
	words := append(append([]string{"-k", "5", "20"}, qemu...), name)
	cmd := exec.Command("timeout", words...)
	var out, errs bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errs
	if err := cmd.Run(); cmd.ProcessState == nil {
		t.Fatal(err)
	}
	if errs.Len() > 0 {
		t.Logf("%q: %s", words, errs.String())
	}
	return out.String(), cmd.ProcessState.ExitCode()
}

// TestELFARM64 checks the segments: their places in the file and in memory are
// equal modulo 64 KB, no two of them share a page of that size, and the file is
// not larger for it.
// covers native-arm64: VR-3334
func TestELFARM64(t *testing.T) {
	img := imageARM64(t, assembleARM64(t, helloARM64), ExeOptions{})
	name := writeExe(t, img, ExeOptions{})
	f, err := elf.Open(name)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	l := LayoutOf(img, ExeOptions{})
	if f.Type != elf.ET_EXEC || f.Machine != elf.EM_AARCH64 || f.Entry != l.Addr(Text, 0) {
		t.Errorf("the header is %v, %v, entry %#x", f.Type, f.Machine, f.Entry)
	}
	var flags []elf.ProgFlag
	last := uint64(0) // the page behind the last segment
	for _, p := range f.Progs {
		if p.Type != elf.PT_LOAD {
			continue
		}
		flags = append(flags, p.Flags)
		if p.Align != 65536 || p.Vaddr%65536 != p.Off%65536 {
			t.Errorf("a segment at %#x is at %#x in the file, with the alignment %d", p.Vaddr, p.Off, p.Align)
		}
		if p.Vaddr/65536 < last {
			t.Errorf("a segment at %#x shares a page with the one before", p.Vaddr)
		}
		last = (p.Vaddr+p.Memsz-1)/65536 + 1
	}
	if !slices.Equal(flags, []elf.ProgFlag{elf.PF_R | elf.PF_X, elf.PF_R, elf.PF_R | elf.PF_W}) {
		t.Errorf("the segments have the rights %v", flags)
	}
	for sec, want := range map[Section][]byte{Text: img.Text, ROData: img.ROData, Data: img.Data} {
		s := f.Section(sec.String())
		if got, err := s.Data(); err != nil || !bytes.Equal(got, want) || s.Addr != l.Addr(sec, 0) || s.Addr%64 != 0 {
			t.Errorf("%v has %d bytes at %#x (%v), want %d at %#x", sec, len(got), s.Addr, err, len(want), l.Addr(sec, 0))
		}
	}
	if info, err := os.Stat(name); err != nil || info.Size() > 8192 {
		t.Errorf("the file has %d bytes (%v), want no more than two small pages", info.Size(), err)
	}
}

// TestLayoutARM64 checks the addresses for sections around the size of a page.
func TestLayoutARM64(t *testing.T) {
	for _, sizes := range [][3]int{{0, 0, 0}, {1, 1, 1}, {4096, 4096, 4096}, {61440, 64, 1}, {61441, 65536, 65537}, {200000, 0, 70000}} {
		img := &Image{Machine: ARM64, Text: make([]byte, sizes[0]), ROData: make([]byte, sizes[1]), Data: make([]byte, sizes[2]), BSS: 10}
		l := LayoutOf(img, ExeOptions{})
		for s := Text; s <= Data; s++ {
			if l.start[s]%65536 != l.file[s]%65536 || l.start[s]%64 != 0 {
				t.Errorf("%v: %v is at %#x in memory and at %#x in the file", sizes, s, l.start[s], l.file[s])
			}
			if s == Text {
				continue
			}
			if l.file[s] < l.file[s-1]+l.size[s-1] || l.file[s] > l.file[s-1]+l.size[s-1]+64 {
				t.Errorf("%v: %v is at %#x in the file, behind %#x and %d bytes", sizes, s, l.file[s], l.file[s-1], l.size[s-1])
			}
			if l.size[s-1] > 0 && l.start[s]/65536 <= (l.start[s-1]+l.size[s-1]-1)/65536 {
				t.Errorf("%v: %v at %#x shares a page with the section before", sizes, s, l.start[s])
			}
		}
		if l.start[BSS] < l.start[Data]+l.size[Data] {
			t.Errorf("%v: .bss lies in .data", sizes)
		}
	}
}

// everyReloc has every kind of relocation of arm64 but the one of data.
const everyReloc = `
.global use
use:
	stp x29, x30, [sp, -16]!
	bl twice
	adrp x1, bytes
	add x2, x1, :lo12:bytes
	ldrb w3, [x1, :lo12:bytes + 1]
	ldrh w4, [x1, :lo12:bytes + 2]
	ldr w5, [x1, :lo12:bytes + 4]
	ldr x6, [x1, :lo12:bytes + 8]
	ldr q7, [x1, :lo12:bytes + 16]
	add x0, x0, x3
	add x0, x0, x4
	add x0, x0, x5
	add x0, x0, x6
	fmov x7, d7
	add x0, x0, x7
	ldrb w2, [x2]
	add x0, x0, x2
	adrp x1, pointer
	ldr x1, [x1, :lo12:pointer]
	ldr x1, [x1]
	add x0, x0, x1
	ldp x29, x30, [sp], 16
	b last
.data
	.align 16
bytes:
	.byte 1, 2
	.word 300
	.long 70000
	.quad 5000000000
	.quad 7, 0
pointer: .quad bytes + 8
`

// unitARM64 turns an object of the assembler into a Unit.
func unitARM64(o *asm.Object) *Unit {
	u := &Unit{Machine: ARM64}
	for _, s := range o.Sections {
		u.Sections = append(u.Sections, UnitSection{Name: s.Name, Data: s.Data, Zeros: 0, Align: uint64(s.Align), Code: s.Code, Writes: s.Name == ".data"})
	}
	for _, s := range o.Symbols {
		section := s.Section
		if section == asm.Undefined {
			section = UndefinedSection
		}
		u.Symbols = append(u.Symbols, UnitSymbol{Name: s.Name, Section: section, Offset: s.Offset, Size: s.Size, Global: s.Global})
	}
	kinds := map[fix.Kind]RelocKind{
		fix.Abs64: RelocAbs64, fix.Abs32: RelocAbs32, fix.Call26: RelocCall26, fix.Jump26: RelocJump26, fix.Page21: RelocPage21, fix.Add12: RelocAdd12,
		fix.Mem8: RelocMem8, fix.Mem16: RelocMem16, fix.Mem32: RelocMem32, fix.Mem64: RelocMem64, fix.Mem128: RelocMem128,
	}
	for _, r := range o.Relocs {
		u.Relocs = append(u.Relocs, Reloc{Section: r.Section, Offset: r.Offset, Kind: kinds[r.Kind], Symbol: r.Symbol, Addend: r.Addend})
	}
	return u
}

// relocLines returns the relocations of a file, each with its place, its type and
// what it points at: a name, or a place of a section for a name of the file.
func relocLines(t *testing.T, name string) []string {
	t.Helper()
	f, err := elf.Open(name)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	if f.Type != elf.ET_REL || f.Machine != elf.EM_AARCH64 {
		t.Errorf("%s: %v for %v", name, f.Type, f.Machine)
	}
	syms, err := f.Symbols()
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for _, s := range f.Sections {
		if s.Type != elf.SHT_RELA {
			continue
		}
		data, err := s.Data()
		if err != nil {
			t.Fatal(err)
		}
		for ; len(data) >= relaSize; data = data[relaSize:] {
			info, add := binary.LittleEndian.Uint64(data[8:]), int64(binary.LittleEndian.Uint64(data[16:]))
			sym := syms[info>>32-1]
			to := sym.Name
			if sym.Section != elf.SHN_UNDEF {
				to, add = f.Sections[sym.Section].Name, add+int64(sym.Value)
			}
			lines = append(lines, fmt.Sprintf("%s+%#x %v %s%+d", f.Sections[s.Info].Name, binary.LittleEndian.Uint64(data), elf.R_AARCH64(info&0xffffffff), to, add))
		}
	}
	slices.Sort(lines)
	return lines
}

// TestWriteObjectARM64 writes an object file with every relocation of arm64: it
// has those that llvm-mc writes for the same source, and llvm-readelf reads it
// without a complaint.
func TestWriteObjectARM64(t *testing.T) {
	name := writeUnit(t, unitARM64(assembleARM64(t, everyReloc)))
	got := relocLines(t, name)
	want := []string{
		".data+0x20 R_AARCH64_ABS64 .data+8",
		".text+0x10 R_AARCH64_LDST8_ABS_LO12_NC .data+1",
		".text+0x14 R_AARCH64_LDST16_ABS_LO12_NC .data+2",
		".text+0x18 R_AARCH64_LDST32_ABS_LO12_NC .data+4",
		".text+0x1c R_AARCH64_LDST64_ABS_LO12_NC .data+8",
		".text+0x20 R_AARCH64_LDST128_ABS_LO12_NC .data+16",
		".text+0x4 R_AARCH64_CALL26 twice+0",
		".text+0x44 R_AARCH64_ADR_PREL_PG_HI21 .data+32",
		".text+0x48 R_AARCH64_LDST64_ABS_LO12_NC .data+32",
		".text+0x58 R_AARCH64_JUMP26 last+0",
		".text+0x8 R_AARCH64_ADR_PREL_PG_HI21 .data+0",
		".text+0xc R_AARCH64_ADD_ABS_LO12_NC .data+0",
	}
	if !slices.Equal(got, want) {
		t.Errorf("relocations:\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if testing.Short() {
		return
	}
	if readelf, err := exec.LookPath("llvm-readelf"); err != nil {
		t.Log("llvm-readelf is not installed")
	} else if out, err := exec.Command(readelf, "-hSrs", name).CombinedOutput(); err != nil || strings.Contains(string(out), "warning") ||
		!strings.Contains(string(out), "AArch64") || strings.Count(string(out), "R_AARCH64_") != len(want) {
		t.Errorf("llvm-readelf: %v\n%s", err, out)
	}
	mc, err := exec.LookPath("llvm-mc")
	if err != nil {
		t.Skip("llvm-mc is not installed")
	}
	dir := t.TempDir()
	in, out := filepath.Join(dir, "a.s"), filepath.Join(dir, "a.o")
	src := strings.NewReplacer(".word", ".hword", ".align", ".balign").Replace(everyReloc)
	if err := os.WriteFile(in, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	if msg, err := exec.Command(mc, "--triple=aarch64", "-filetype=obj", "-o", out, in).CombinedOutput(); err != nil {
		t.Fatalf("llvm-mc: %v\n%s", err, msg)
	}
	if mcs := relocLines(t, out); !slices.Equal(got, mcs) {
		t.Errorf("relocations:\n%s\nllvm-mc has\n%s", strings.Join(got, "\n"), strings.Join(mcs, "\n"))
	}
}

// TestLinkObjectARM64 links the object with another one, with every linker for
// arm64 that the machine has, and runs the program: every kind of reference is
// filled in.
// covers native-arm64: VR-1172
func TestLinkObjectARM64(t *testing.T) {
	qemu := emulator(t)
	object := writeUnit(t, unitARM64(assembleARM64(t, everyReloc)))
	other := writeUnit(t, unitARM64(assembleARM64(t, `
.global _start, twice, last
_start:
	mov x0, 7
	bl use
	udf 0 // use ends in last, which does not come back
twice:
	add x0, x0, x0
	ret
last:
	ldr x1, .want
	cmp x0, x1
	cset w0, eq
	add w0, w0, 41
	mov w8, 94 // exit_group
	svc 0
	.align 8
.want: .quad 10000070324 // 14 + 2 + 300 + 70000 + 5000000000 + 7 + 1 + 5000000000
`)))
	linked := false
	for _, ld := range []string{"ld.lld", "aarch64-linux-gnu-ld"} {
		path, err := exec.LookPath(ld)
		if err != nil {
			continue
		}
		linked = true
		name := filepath.Join(t.TempDir(), "program")
		if out, err := exec.Command(path, "-static", "--fatal-warnings", "-o", name, other, object).CombinedOutput(); err != nil {
			t.Errorf("%s: %v\n%s", ld, err, out)
			continue
		}
		if _, code := runARM64(t, qemu, name); code != 42 {
			t.Errorf("%s: the program ends with %d, want 42", ld, code)
		}
	}
	if !linked {
		t.Skip("no linker for arm64 is installed")
	}
}
