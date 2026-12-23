package native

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
	"github.com/rm4n0s/varemara/internal/obj"
	"github.com/rm4n0s/varemara/internal/source"
)

// writeObject writes the unit as an object file and returns its name.
func writeObject(t *testing.T, u *obj.Unit) string {
	t.Helper()
	var buf bytes.Buffer
	if err := obj.WriteObject(&buf, u); err != nil {
		t.Fatal(err)
	}
	name := filepath.Join(t.TempDir(), "unit.o")
	if err := os.WriteFile(name, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	return name
}

// compilers returns the C compilers that the machine has, and skips the test
// when it has none, or cannot run what they build.
func compilers(t *testing.T) []string {
	t.Helper()
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("the code is for Linux on x86-64, and this machine is " + runtime.GOOS + " on " + runtime.GOARCH)
	}
	var list []string
	for _, cc := range []string{"gcc", "clang"} {
		if _, err := exec.LookPath(cc); err == nil {
			list = append(list, cc)
		}
	}
	if len(list) == 0 {
		t.Skip("no C compiler is installed")
	}
	return list
}

// runCrossUnit is linkAndRun for arm64, with the C compiler that the variable
// VAREMARA_CC_ARM64 names, in the emulator. Without them it does nothing.
func runCrossUnit(t *testing.T, c, object string) {
	t.Helper()
	cc := os.Getenv("VAREMARA_CC_ARM64")
	command, ok := onARM64.command()
	if cc == "" || !ok {
		t.Log("VAREMARA_CC_ARM64 is not set, or there is no emulator: the object file for arm64 is not linked")
		return
	}
	dir := t.TempDir()
	src, name := filepath.Join(dir, "main.c"), filepath.Join(dir, "program")
	if err := os.WriteFile(src, []byte(c), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"-pie", "-no-pie"} {
		if out, err := exec.Command(cc, "-Wall", "-Werror", "-fPIE", "-static", mode, "-o", name, src, object).CombinedOutput(); err != nil {
			t.Errorf("%s %s: %v\n%s", cc, mode, err, out)
			continue
		}
		cmd := exec.Command("timeout", append(append([]string{"-k", "5", "60"}, command...), name)...)
		out, _ := cmd.CombinedOutput() // the exit code is in the state
		if code := cmd.ProcessState.ExitCode(); code != 42 {
			t.Errorf("arm64 %s: the program ends with %d, want 42\n%s", mode, code, out)
		}
	}
}

// linkAndRun links the objects with the C given and runs the program, as one
// that the system loads anywhere and as one that it does not. It must end
// with 42.
func linkAndRun(t *testing.T, c string, objects ...string) {
	t.Helper()
	src := filepath.Join(t.TempDir(), "main.c")
	if err := os.WriteFile(src, []byte(c), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, cc := range compilers(t) {
		for _, mode := range []string{"-pie", "-no-pie"} {
			name := filepath.Join(t.TempDir(), "program")
			args := append([]string{"-Wall", "-Werror", "-fPIE", mode, "-Wl,--fatal-warnings", "-o", name, src}, objects...)
			if out, err := exec.Command(cc, append(args, "-lm")...).CombinedOutput(); err != nil {
				t.Errorf("%s %s: %v\n%s", cc, mode, err, out)
				continue
			}
			cmd := exec.Command("timeout", "-k", "5", "20", name)
			out, _ := cmd.CombinedOutput() // the exit code is in the state
			if code := cmd.ProcessState.ExitCode(); code != 42 {
				t.Errorf("%s %s: the program ends with %d, want 42\n%s", cc, mode, code, out)
			}
		}
	}
}

// TestCompileUnit links a program that calls C with that C: numbers of every
// kind as parameters and results, more of them than the registers hold, a
// constant of a glue file, the address of a function of C, and variables with
// addresses in them. C calls a function with registers whose upper bits are not those
// of the numbers in them.
// covers native-arm64: VR-1483 VR-3346
func TestCompileUnit(t *testing.T) {
	const program = `package main

//vare:export c_take
func take(a int8, b uint16, c int32, d uint8, e, f, g, h, i, j int8) int64 {
	if d != 1 {
		return 0
	}
	return int64(a) + int64(b) + int64(c) + int64(i) + int64(j)
}

//vare:extern c_mix
func mix(a int8, b uint16, c int32, d int64, x float32, y float64, e uint8, f int16, g int32, h int64) int64

//vare:extern c_half
func half(x float64) float64

//vare:extern c_small
func small(n int64) int8

//vare:extern c_wide
func wide(n int64) uint32

//vare:extern c_table
func table(p *[4]int64) int64

type named struct {
	name  string
	value *int64
}

var numbers = [4]int64{1, 2, 3, 4}

var three int64 = 3

var third = named{"third", &three}

var list = [...]string{"a", "bc", "def"}

var pick = [...]func(x float64) float64{twice}

func twice(x float64) float64 { return x * 2 }

func result(i int) int {
	switch i {
	case 0:
		return int(mix(-1, 2, -3, 4, 1.5, 2.25, 7, -8, 9, -10))
	case 1:
		return int(half(5) * 100)
	case 2:
		return int(small(300)) // 44 as an int8
	case 3:
		return int(wide(-1) >> 31) // the upper half of rax is not the result
	case 4:
		return int(table(&numbers))
	case 5:
		return int(*third.value) + len(third.name)
	case 6:
		return len(list[0]) + len(list[1]) + len(list[2])
	case 7:
		return int(pick[0](21))
	}
	return 0
}
`
	object := func(arm64 bool) string {
		prog := lowered(t, program)
		for _, f := range prog.Funcs {
			if f.Symbol == "main_result" {
				prog.Start = f // a symbol that C sees
			}
		}
		if len(prog.Inits) != 1 {
			t.Fatalf("%d functions that give the variables their values, want 1", len(prog.Inits))
		}
		prog.Thread = prog.Inits[0] // the same: C calls it first
		u, err := CompileUnitWith(prog, Options{ARM64: arm64})
		if err != nil {
			t.Fatal(err)
		}
		return writeObject(t, u)
	}
	const c = `
#include <stdint.h>
#include <stdio.h>
int64_t main_result(void *ctx, int64_t i);
void main_init(void *ctx);
int64_t c_mix(int8_t a, uint16_t b, int32_t c, int64_t d, float x, double y, uint8_t e, int16_t f, int32_t g, int64_t h) {
	if (a != -1 || b != 2 || c != -3 || d != 4 || x != 1.5f || y != 2.25 || e != 7 || f != -8 || g != 9 || h != -10) return 0;
	return -77;
}
double c_half(double x) { return x / 2; }
int8_t c_small(int64_t n) { return (int8_t)n; }
#ifdef __x86_64__
uint32_t c_wide(int64_t n) { __asm__ volatile("" : "+a"(n)); return (uint32_t)n; }
#else
uint32_t c_wide(int64_t n) { register int64_t r __asm__("x0") = n; __asm__ volatile("" : "+r"(r)); return (uint32_t)r; }
#endif
int64_t c_take(int64_t a, int64_t b, int64_t c, int64_t d, int64_t e, int64_t f, int64_t g, int64_t h, int64_t i, int64_t j);
int64_t c_table(int64_t *p) { p[3] += 10; return p[0] + p[1] + p[2] + p[3]; }
int main(void) {
	void *ctx[16] = {0};
	main_init(ctx);
	static const int64_t want[] = {-77, 250, 44, 1, 20, 8, 6, 42};
	for (int i = 0; i < 8; i++) {
		int64_t got = main_result(ctx, i);
		if (got != want[i]) { printf("%d: %ld, want %ld\n", i, (long)got, (long)want[i]); return i + 1; }
	}
	int64_t got = c_take(0x7ff, 0x70002, 0x5fffffffd, 0x301, 0, 0, 0, 0, 0x1ff, 0x20a);
	if (got != -1 + 2 - 3 - 1 + 10) { printf("take: %ld\n", (long)got); return 20; }
	return 42;
}
`
	runCrossUnit(t, c, object(true))
	linkAndRun(t, c, object(false))
}

// TestUnitSymbols has the functions of a program as names of the file alone:
// a function of C with such a name is another one.
func TestUnitSymbols(t *testing.T) {
	prog := lowered(t, "package main\n\nvar counter int\n\nfunc add(a, b int) int { counter++; return a + b }\n\nfunc result(i int) int { return add(i, 1) + counter }\n")
	u, err := CompileUnit(prog, 0, nil)
	if err != nil {
		t.Fatal(err)
	}
	names := 0
	for _, s := range u.Symbols {
		if s.Name == "main_add" || s.Name == "main_counter" || s.Name == "main_result" {
			names++
			if s.Global || s.Section == obj.UndefinedSection {
				t.Errorf("%s: %+v", s.Name, s)
			}
		}
	}
	if names != 3 {
		t.Errorf("%d of the 3 names", names)
	}
}

// TestAsmUnit assembles the same code with the assembler of Varemara and with
// as, and compares the places that are left open: their kinds, their symbols
// and how far from the symbol they point.
func TestAsmUnit(t *testing.T) {
	as, err := exec.LookPath("as")
	if err != nil {
		t.Skip("there is no assembler as")
	}
	const ours = `.text
.global entry
entry:
	call other
	jmp elsewhere
	lea rax, [rel table]
	mov rcx, qword [rel table + 8]
	add dword [rel counter], 5
	ret
other:
	jmp entry
.data
.global counter
counter:
	.quad 7
.section .tables
table:
	.quad entry
	.quad counter + 4
	.quad outside
`
	const theirs = `.intel_syntax noprefix
.text
.global entry
entry:
	call other
	jmp elsewhere
	lea rax, [rip + table]
	mov rcx, qword ptr [rip + table + 8]
	add dword ptr [rip + counter], 5
	ret
other:
	jmp entry
.data
.global counter
counter:
	.quad 7
.section .tables, "aw"
table:
	.quad entry
	.quad counter + 4
	.quad outside
`
	set := source.NewSet()
	var diags source.Diagnostics
	o := asm.Assemble(set.Add(&source.File{Name: "unit.s", Content: []byte(ours)}), &diags)
	if diags.Len() > 0 {
		t.Fatalf("%v", diags.List())
	}
	mine := writeObject(t, AsmUnit(o))
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "unit.s"), []byte(theirs), 0o644); err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(dir, "unit.o")
	if out, err := exec.Command(as, "-o", other, filepath.Join(dir, "unit.s")).CombinedOutput(); err != nil {
		t.Fatalf("as: %v\n%s", err, out)
	}
	got, want := openPlaces(t, mine), openPlaces(t, other)
	if !slices.Equal(got, want) {
		t.Errorf("left open:\n%s\nby as:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if len(want) < 7 {
		t.Errorf("as leaves %d places open: the test does not see them", len(want))
	}
}

// openPlaces lists the relocations of an object file: the section, the kind
// and the symbol with the addend. as names a place in a section where the
// symbol is one of the file alone, so such a symbol is written as its section
// and its offset. A jump inside a section, which as leaves open for a global
// symbol and we do as well, is there twice or not at all.
func openPlaces(t *testing.T, name string) []string {
	t.Helper()
	f, err := elf.Open(name)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	symbols, err := f.Symbols()
	if err != nil {
		t.Fatal(err)
	}
	var list []string
	for _, s := range f.Sections {
		if s.Type != elf.SHT_RELA {
			continue
		}
		data, err := s.Data()
		if err != nil {
			t.Fatal(err)
		}
		for ; len(data) >= 24; data = data[24:] {
			info := binary.LittleEndian.Uint64(data[8:])
			addend := int64(binary.LittleEndian.Uint64(data[16:]))
			sym := symbols[info>>32-1]
			to := sym.Name
			if elf.ST_BIND(sym.Info) == elf.STB_LOCAL {
				to = f.Sections[sym.Section].Name
				addend += int64(sym.Value)
				if to == s.Name[len(".rela"):] {
					continue
				}
			}
			list = append(list, fmt.Sprintf("%s %s %s%+d", s.Name, elf.R_X86_64(info&0xffffffff), to, addend))
		}
	}
	slices.Sort(list)
	return list
}
