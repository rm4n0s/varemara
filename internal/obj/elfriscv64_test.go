package obj

import (
	"debug/elf"
	"encoding/binary"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/asm"
	"github.com/rm4n0s/varemara/internal/native/fix"
	"github.com/rm4n0s/varemara/internal/source"
)

// assembleRISCV64 returns the object of a source for RISC-V.
func assembleRISCV64(t *testing.T, src string) *asm.Object {
	t.Helper()
	set := source.NewSet()
	var diags source.Diagnostics
	o := asm.AssembleFor(asm.RISCV64, set.Add(&source.File{Name: "a.s", Content: []byte(src)}), &diags)
	for _, d := range diags.List() {
		t.Errorf("%s: %s", set.Position(d.Pos), d.Msg)
	}
	if o == nil {
		t.FailNow()
	}
	return o
}

// helloRISCV64 does what helloARM64 does, for RISC-V.
const helloRISCV64 = `
.global _start
_start:
	li a7, 64 // write
	li a0, 1
	la a1, greeting
	li a2, 19
	ecall
	lw t0, [rel counter]
	addiw t0, t0, 1
	sw t0, [rel counter], t1
	lw t0, [rel zeroed + 4]
	addiw t0, t0, 2
	sw t0, [rel zeroed + 4], t1
	call sum
	li a7, 94 // exit_group
	ecall
	unimp
.section .text.sum
sum:
	lw a0, [rel counter]
	la t0, zeroed
	lw t1, [t0 + 4]
	add a0, a0, t1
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

// emulatorRISCV64 returns the command that runs a program for RISC-V, with nothing in
// it on such a machine.
func emulatorRISCV64(t *testing.T) []string {
	t.Helper()
	if runtime.GOOS == "linux" && runtime.GOARCH == "riscv64" {
		return nil
	}
	qemu, err := exec.LookPath("qemu-riscv64-static")
	if err != nil {
		t.Skip("qemu-riscv64-static is not installed")
	}
	return []string{qemu}
}

// TestRunRISCV64 runs a program in assembly alone, at two places in memory, and
// checks what its file says of itself.
// covers native-riscv64: VR-3405
func TestRunRISCV64(t *testing.T) {
	qemu := emulatorRISCV64(t)
	for _, opts := range []ExeOptions{{}, {Base: 0x10000000}} {
		img := imageARM64(t, assembleRISCV64(t, helloRISCV64), opts) // the sections are joined in the same way
		name := writeExe(t, img, opts)
		if out, code := runARM64(t, qemu, name); out != "hello from .rodata\n" || code != 42 {
			t.Errorf("wrote %q and ended with %d, want 42", out, code)
		}
		checkHeaderRISCV64(t, name, elf.ET_EXEC)
	}
}

// checkHeaderRISCV64 checks the kind of the file, the processor, and the flags, which
// say that floats of 64 bits are passed in registers, and that no instruction has 16
// bits.
func checkHeaderRISCV64(t *testing.T, name string, kind elf.Type) {
	t.Helper()
	f, err := elf.Open(name)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	if flags := binary.LittleEndian.Uint32(data[48:]); f.Type != kind || f.Machine != elf.EM_RISCV || flags != 4 {
		t.Errorf("the header is %v, %v, with the flags %#x", f.Type, f.Machine, flags)
	}
}

// everyRelocRISCV64 has every kind of relocation of RISC-V but the one of data.
const everyRelocRISCV64 = `
.global use
use:
	addi sp, sp, -16
	sd ra, [sp]
	call twice
	la t0, bytes
	lbu t1, [rel bytes + 1]
	add a0, a0, t1
	lbu t1, [t0]
	add a0, a0, t1
	ld t2, [rel far + 5000]
	add a0, a0, t2
	sd a0, [rel far - 8], t3
	ld t2, [rel pointer]
	ld t2, [t2 - 8]
	fmv.d.x fa0, t2
	fsd fa0, [rel far], t3
	fld fa1, [rel far], t3
	fmv.x.d a0, fa1
	ld ra, [sp]
	addi sp, sp, 16
	tail last
.data
	.align 8
bytes:
	.byte 1, 2
	.align 8
	.zero 4096
	.quad 0
far:
	.zero 5000
	.quad 300
pointer: .quad far
`

// unitRISCV64 turns an object of the assembler into a Unit.
func unitRISCV64(o *asm.Object) *Unit {
	u := &Unit{Machine: RISCV64}
	for _, s := range o.Sections {
		u.Sections = append(u.Sections, UnitSection{Name: s.Name, Data: s.Data, Align: uint64(s.Align), Code: s.Code, Writes: s.Name == ".data"})
	}
	for _, s := range o.Symbols {
		section := s.Section
		if section == asm.Undefined {
			section = UndefinedSection
		}
		u.Symbols = append(u.Symbols, UnitSymbol{Name: s.Name, Section: section, Offset: s.Offset, Size: s.Size, Global: s.Global})
	}
	kinds := map[fix.Kind]RelocKind{fix.Abs64: RelocAbs64, fix.PairCall: RelocPairCall, fix.PairI: RelocPairLoad, fix.PairS: RelocPairStore}
	for _, r := range o.Relocs {
		u.Relocs = append(u.Relocs, Reloc{Section: r.Section, Offset: r.Offset, Kind: kinds[r.Kind], Symbol: r.Symbol, Addend: r.Addend})
	}
	return u
}

// relocLinesRISCV64 returns the relocations of a file, each with its place, its type
// and what it points at: a name, or a place of a section for a name of the file.
func relocLinesRISCV64(t *testing.T, name string) []string {
	t.Helper()
	f, err := elf.Open(name)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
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
			lines = append(lines, fmt.Sprintf("%s+%#04x %v %s%+d", f.Sections[s.Info].Name, binary.LittleEndian.Uint64(data), elf.R_RISCV(info&0xffffffff), to, add))
		}
	}
	slices.Sort(lines)
	return lines
}

// placesRISCV64 returns the names of the local symbols in the code of an object file
// that are not its start: the instructions that the second relocation of a pair names.
func placesRISCV64(t *testing.T, name string) []string {
	t.Helper()
	f, err := elf.Open(name)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	syms, err := f.Symbols()
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, s := range syms {
		if elf.ST_BIND(s.Info) == elf.STB_LOCAL && elf.ST_TYPE(s.Info) != elf.STT_SECTION && int(s.Section) < len(f.Sections) && f.Sections[s.Section].Name == ".text" {
			names = append(names, s.Name)
		}
	}
	return names
}

// TestWriteObjectRISCV64 writes an object file with every relocation of RISC-V: it
// has those that llvm-mc writes for the same source, llvm-readelf reads it without a
// complaint, and none of them lets a linker shorten the code.
// covers native-riscv64: VR-3405
func TestWriteObjectRISCV64(t *testing.T) {
	name := writeUnit(t, unitRISCV64(assembleRISCV64(t, everyRelocRISCV64)))
	checkHeaderRISCV64(t, name, elf.ET_REL)
	got := relocLinesRISCV64(t, name)
	want := []string{
		".data+0x23a0 R_RISCV_64 .data+4112",
		".text+0x0008 R_RISCV_CALL_PLT twice+0",
		".text+0x0010 R_RISCV_PCREL_HI20 .data+0",
		".text+0x0014 R_RISCV_PCREL_LO12_I .text+16",
		".text+0x0018 R_RISCV_PCREL_HI20 .data+1",
		".text+0x001c R_RISCV_PCREL_LO12_I .text+24",
		".text+0x002c R_RISCV_PCREL_HI20 .data+9112",
		".text+0x0030 R_RISCV_PCREL_LO12_I .text+44",
		".text+0x0038 R_RISCV_PCREL_HI20 .data+4104",
		".text+0x003c R_RISCV_PCREL_LO12_S .text+56",
		".text+0x0040 R_RISCV_PCREL_HI20 .data+9120",
		".text+0x0044 R_RISCV_PCREL_LO12_I .text+64",
		".text+0x0050 R_RISCV_PCREL_HI20 .data+4112",
		".text+0x0054 R_RISCV_PCREL_LO12_S .text+80",
		".text+0x0058 R_RISCV_PCREL_HI20 .data+4112",
		".text+0x005c R_RISCV_PCREL_LO12_I .text+88",
		".text+0x006c R_RISCV_CALL_PLT last+0",
	}
	if !slices.Equal(got, want) {
		t.Errorf("relocations:\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if names := placesRISCV64(t, name); len(names) != 7 || slices.ContainsFunc(names, func(s string) bool { return s != pairName }) {
		t.Errorf("the instructions that a relocation names are %q, want %q for 7 of them", names, pairName)
	}
	if testing.Short() {
		return
	}
	if readelf, err := exec.LookPath("llvm-readelf"); err != nil {
		t.Log("llvm-readelf is not installed")
	} else if out, err := exec.Command(readelf, "-hSrs", name).CombinedOutput(); err != nil || strings.Contains(string(out), "warning") ||
		!strings.Contains(string(out), "RISC-V") || !strings.Contains(string(out), "double-float ABI") || strings.Count(string(out), "R_RISCV_") != len(want) {
		t.Errorf("llvm-readelf: %v\n%s", err, out)
	}
	mc, err := exec.LookPath("llvm-mc")
	if err != nil {
		t.Skip("llvm-mc is not installed")
	}
	dir := t.TempDir()
	in, out := filepath.Join(dir, "a.s"), filepath.Join(dir, "a.o")
	src := strings.NewReplacer(".align", ".balign", "la t0", "lla t0").Replace(everyRelocRISCV64)
	src = regexp.MustCompile(`\[rel ([^\]]*)\]`).ReplaceAllString(src, "$1")
	src = regexp.MustCompile(`\[(\w+)([^\]]*)\]`).ReplaceAllString(src, "0$2($1)")
	if err := os.WriteFile(in, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	if msg, err := exec.Command(mc, "--triple=riscv64", "-mattr=+m,+a,+f,+d", "-filetype=obj", "-o", out, in).CombinedOutput(); err != nil {
		t.Fatalf("llvm-mc: %v\n%s", err, msg)
	}
	if mcs := relocLinesRISCV64(t, out); !slices.Equal(got, mcs) {
		t.Errorf("relocations:\n%s\nllvm-mc has\n%s", strings.Join(got, "\n"), strings.Join(mcs, "\n"))
	}
}

// TestLinkObjectRISCV64 links the object with another one and runs the program: every
// kind of reference is filled in. As a program that the system loads anywhere it is
// linked and not run, since nothing in it does what a loader does.
func TestLinkObjectRISCV64(t *testing.T) {
	qemu := emulatorRISCV64(t)
	object := writeUnit(t, unitRISCV64(assembleRISCV64(t, everyRelocRISCV64)))
	other := writeUnit(t, unitRISCV64(assembleRISCV64(t, `
.global _start, twice, last
_start:
	li a0, 7
	call use
	unimp // use ends in last, which does not come back
twice:
	add a0, a0, a0
	ret
last:
	li t0, 317 // 14 + 2 + 1 + 300
	sub a0, a0, t0
	seqz a0, a0
	addi a0, a0, 41
	li a7, 94 // exit_group
	ecall
`)))
	path, err := exec.LookPath("ld.lld")
	if err != nil {
		t.Skip("ld.lld, the linker of LLVM, is not installed")
	}
	for _, flags := range [][]string{{"-static"}, {"-pie", "--no-dynamic-linker", "-z", "notext"}} {
		name := filepath.Join(t.TempDir(), "program")
		if out, err := exec.Command(path, append(flags, "--fatal-warnings", "-o", name, other, object)...).CombinedOutput(); err != nil {
			t.Errorf("%v: %v\n%s", flags, err, out)
			continue
		}
		if flags[0] == "-pie" {
			continue
		}
		if _, code := runARM64(t, qemu, name); code != 42 {
			t.Errorf("the program ends with %d, want 42", code)
		}
	}
}
