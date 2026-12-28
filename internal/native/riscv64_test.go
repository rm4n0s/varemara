package native

import (
	"encoding/binary"
	"fmt"
	"maps"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/asm"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/obj"
)

// startRISCV64 is emulated.start for RISC-V.
func startRISCV64(prog *lower.Program, n int) string {
	var inits strings.Builder
	for _, f := range prog.Inits {
		fmt.Fprintf(&inits, "\tmv a0, sp\n\tcall %s\n", f.Symbol)
	}
	room := (int(lower.Sizeof(lower.ContextType))+15)&^15 + 16
	return fmt.Sprintf(`
.global start
start:
	andi sp, sp, -32
	addi sp, sp, -16 // a multiple of 16 and not of 32, which a large frame has to give back
	li a0, %d
.zero:
	addi sp, sp, -16
	sd zero, [sp]
	sd zero, [sp + 8]
	addi a0, a0, -16
	bnez a0, .zero
%s	li s1, 0
	li s2, %d
	li s3, 0x5a5a5a5a5a5a5a5a // what every function has to leave alone
	mv s4, sp
	fmv.d.x fs0, s3
.next:
	beq s1, s2, .done
	mv a0, sp
	mv a1, s1
	call main_result
	bne sp, s4, .bad
	fmv.x.d a1, fs0
	bne a1, s3, .bad
	sd a0, [sp + %d]
	li a7, 64 // write
	li a0, 1
	addi a1, sp, %d
	li a2, 8
	ecall
	addi s1, s1, 1
	j .next
.bad:
	li a7, 94
	li a0, 99
	ecall
.done:
	li a7, 94 // exit_group
	li a0, 0
	ecall
`, room, inits.String(), n, room-16, room-16)
}

// TestRISCV64Frames is TestARM64Frames for RISC-V, whose limits are lower: 2 KB of
// variables, a jump on a condition of 4 KB, and one without of 1 MB.
// covers native-riscv64: VR-3406
func TestRISCV64Frames(t *testing.T) { testFrames(t, onRISCV64) }

// TestRISCV64Zero is TestARM64Zero for RISC-V.
func TestRISCV64Zero(t *testing.T) { testZero(t, onRISCV64) }

// TestRISCV64Calls is TestARM64Calls for RISC-V.
func TestRISCV64Calls(t *testing.T) { testCalls(t, onRISCV64) }

// TestRISCV64Bits is TestARM64Bits for RISC-V, which has no instruction for the first
// two of the three.
// covers native-riscv64: VR-3412
func TestRISCV64Bits(t *testing.T) { testBits(t, onRISCV64) }

// TestRISCV64Convention calls functions in assembly as those of C are called. The first
// eight floats are in the registers for them, the next ones take the registers for
// integers that are left, and what finds none of either lies on the stack. A number
// of 32 bits without a sign is extended as if it had one.
// covers native-riscv64: VR-3407
func TestRISCV64Convention(t *testing.T) {
	prog := lowered(t, `package main

//vare:extern
func weigh(a, b int, x0, x1, x2, x3, x4, x5, x6, x7 float64, x8 float64, c int32, x9 float32, d, e int, f int, x10 float64, x11 float32) int

//vare:extern
func same(a, b uint32, c int, d, e, f, g uint32, h uint32) int

//vare:extern
func large() uint32

func callee(a, b, c, d, e, f, g, h uint32, x float32) uint32 { return h + uint32(x) }

func result(i int) int {
	switch i {
	case 0, 1:
		return weigh(1+i, 1, 1, 0, 0, 0, 0, 0, 0, 1, 1, 1, 1, 0, 1, 1, 1, 1)
	case 2:
		n := uint32(1) << 31
		return same(n, n+uint32(i), 0, 0, 0, 0, 0, n+uint32(i)*3)
	case 3:
		return int(large())
	}
	return int(callee(1, 2, 3, 4, 5, 6, 7, 1<<31, 5))
}
`)
	got := onRISCV64.results(t, prog, 5, `
.global weigh
weigh: // the context is no argument of a function of C
	fcvt.l.d t0, fa0
	slli t0, t0, 2
	add a0, a0, t0
	slli a1, a1, 1
	add a0, a0, a1
	fcvt.l.d t0, fa7
	slli t0, t0, 3
	add a0, a0, t0
	fmv.d.x ft0, a2 // x8
	fcvt.l.d t0, ft0
	slli t0, t0, 4
	add a0, a0, t0
	slli a3, a3, 5 // c
	add a0, a0, a3
	fmv.w.x ft0, a4 // x9
	fcvt.l.s t0, ft0
	slli t0, t0, 6
	add a0, a0, t0
	slli a6, a6, 7 // e
	add a0, a0, a6
	slli a7, a7, 8 // f
	add a0, a0, a7
	fld ft0, [sp] // x10
	fcvt.l.d t0, ft0
	slli t0, t0, 9
	add a0, a0, t0
	flw ft0, [sp + 8] // x11
	fcvt.l.s t0, ft0
	slli t0, t0, 10
	add a0, a0, t0
	ret
.global same
same: // 1 when the first, the second and the last are extended with their sign
	sext.w t0, a0
	bne t0, a0, .no
	sext.w t0, a1
	bne t0, a1, .no
	sext.w t0, a7
	bne t0, a7, .no
	li a0, 1
	ret
.no:
	li a0, 0
	ret
.global large
large:
	lui a0, 0x80000
	ret
`)
	if want := []int64{2047, 2048, 1, 1 << 31, 1<<31 + 5}; !slices.Equal(got, want) {
		t.Errorf("got %d, want %d", got, want)
	}

	// What a function gives back is extended with the sign too.
	prog = lowered(t, "package main\n\nfunc large(i int) uint32 { return 1<<31 + uint32(i) }\n\nfunc result(i int) int { return i }\n")
	command, ok := onRISCV64.command()
	if !ok {
		t.Skip("qemu-riscv64-static is not installed")
	}
	check := strings.Replace(startRISCV64(prog, 1), "call main_result", "call main_large", 1)
	out, _ := onRISCV64.run(t, command, onRISCV64.image(t, prog, check))
	if len(out) != 8 || int64(binary.LittleEndian.Uint64(out)) != math.MinInt32 {
		t.Errorf("the function gives % x", out)
	}
}

// TestRISCV64Unit links an object file with C, as TestCompileUnit does for x86-64, with
// the C compiler that VAREMARA_CC_RISCV64 names, and runs the program in the emulator:
// each side calls the other with numbers of every kind, more of them than the registers
// hold, and with registers whose upper bits C does not promise.
// covers native-riscv64: VR-1172 VR-1483 VR-3416
func TestRISCV64Unit(t *testing.T) {
	cc := os.Getenv("VAREMARA_CC_RISCV64")
	command, ok := onRISCV64.command()
	if cc == "" || !ok {
		t.Skip("VAREMARA_CC_RISCV64 names no cross compiler, or there is no emulator")
	}
	prog := lowered(t, `package main

import "unsafe"

//vare:extern c_mix
func mix(a int8, b uint16, c uint32, d int64, x float32, y float64, e uint8, f int16, g int32, h int64, i uint32, z float32) int64

//vare:extern c_floats
func floats(a, b, c, d, e, f, g, h float64, i float64, j float32, k int64) float64

//vare:extern c_wide
func wide(n int64) uint32

//vare:extern c_small
func small(n int64) int8

//vare:extern c_back
func back(f unsafe.Pointer, n int64) int64

//vare:extern c_table
func table(p *int) int

//vare:export v_take
func take(a int8, b uint16, c uint32, d uint8, e, f, g, h, i, j int8, x float32) uint32 {
	if d != 1 {
		return 0
	}
	return uint32(int64(a)+int64(b)+int64(i)+int64(j)) + c + uint32(x)
}

var numbers = [4]int{1, 2, 3, 4}
var second = &numbers[1]

func result(i int) int {
	switch i {
	case 0:
		return int(mix(-1, 65535, 1<<31, -4, 1.5, 2.5, 255, -7, -8, 9, 1<<31+1, 0.5))
	case 1:
		return int(floats(1, 2, 3, 4, 5, 6, 7, 8, 9, 10.5, 11) * 2)
	case 2:
		return int(wide(1<<40 + 1<<31 + 5))
	case 3:
		return int(small(0x1ff))
	case 4:
		return int(back(unsafe.FuncAddr(take), 7))
	case 5:
		*second = 20
		return table(&numbers[0]) + numbers[3]
	}
	return 0
}
`)
	for _, f := range prog.Funcs {
		if f.Symbol == "main_result" {
			prog.Start = f // a symbol that C sees
		}
	}
	prog.Thread = prog.Inits[0] // the same: C calls it first
	u, err := CompileUnitWith(prog, Options{RISCV64: true})
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	object, src, name := writeObject(t, u), filepath.Join(dir, "main.c"), filepath.Join(dir, "program")
	if err := os.WriteFile(src, []byte(`
#include <stdint.h>
#include <stdio.h>
int64_t main_result(void *ctx, int64_t i);
void main_init(void *ctx);
int64_t c_mix(int8_t a, uint16_t b, uint32_t c, int64_t d, float x, double y, uint8_t e, int16_t f, int32_t g, int64_t h, uint32_t i, float z) {
	return a + b + (int64_t)c + d + (int64_t)(x * 10) + (int64_t)(y * 100) + e + f + g + h + (int64_t)i + (int64_t)(z * 1000);
}
double c_floats(double a, double b, double c, double d, double e, double f, double g, double h, double i, float j, int64_t k) {
	return a + b + c + d + e + f + g + h + i + j + (double)k;
}
uint32_t c_wide(int64_t n) { return (uint32_t)n; }
int8_t c_small(int64_t n) { return (int8_t)n; }
int64_t c_table(int64_t *p) { p[3] += 10; return p[0] + p[1] + p[2] + p[3]; }
typedef uint32_t (*taker)(int64_t, int64_t, int64_t, int64_t, int64_t, int64_t, int64_t, int64_t, int64_t, int64_t, float);
int64_t c_back(taker f, int64_t n) { return f(0x7ff, 0x70002, 0x580000003, 1, 0, 0, 0, 0, 0x1ff, 0x20a, 2.5f) + n; }
int main(void) {
	void *ctx[16] = {0};
	int64_t want[] = {-1 + 65535 + 2147483648 - 4 + 15 + 250 + 255 - 7 - 8 + 9 + 2147483649 + 500, 133, 2147483653, -1,
		(uint32_t)(-1 + 2 + -1 + 10 + 0x80000003u + 2) + 7ll, 1 + 20 + 3 + 14 + 14};
	main_init(ctx);
	for (int i = 0; i < 6; i++) {
		int64_t got = main_result(ctx, i);
		if (got != want[i]) { printf("%d: %ld, want %ld\n", i, (long)got, (long)want[i]); return i + 1; }
	}
	return 42;
}
`), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, flags := range [][]string{{"-O0", "-pie"}, {"-O2", "-no-pie"}} {
		args := append(append([]string{"-Wall", "-fPIE", "-static"}, flags...), "-o", name, src, object)
		if out, err := exec.Command(cc, args...).CombinedOutput(); err != nil {
			t.Fatalf("%s %v: %v\n%s", cc, args, err, out)
		}
		cmd := exec.Command("timeout", append(append([]string{"-k", "5", "60"}, command...), name)...)
		out, _ := cmd.CombinedOutput() // the exit code is in the state
		if code := cmd.ProcessState.ExitCode(); code != 42 {
			t.Errorf("%v: the program ends with %d, want 42\n%s", flags, code, out)
		}
	}
}

// TestRISCV64Widths copies and clears values through pointers, and reads which widths
// the loads and stores have: none is larger than the alignment of the type, since a
// processor may be very slow at an address that is no multiple of the width. The
// emulator does not show it. A long value is looked at first, and copied as words when
// both places allow it.
// covers native-riscv64: VR-3409
func TestRISCV64Widths(t *testing.T) {
	for _, tt := range []struct {
		of, widths string
		asks       bool
	}{
		{"[3]byte", "1", false}, {"[16]byte", "1", false}, {"[40]byte", "1 8", true}, {"[37]byte", "1 4 8", true},
		{"[5]uint16", "2", false}, {"[16]uint16", "2", false}, {"[17]uint16", "2 8", true}, {"struct{ a uint16; b [3]byte }", "2", false},
		{"[3]uint32", "4", false}, {"[17]float32", "4 8", true},
		{"[4]uint64", "8", false}, {"[100]uint64", "8", false}, {"struct{ a uint64; b [3]byte }", "8", false},
	} {
		prog := lowered(t, "package main\n\ntype T "+tt.of+"\n\nfunc copied(p, q *T) { *p = *q }\n\nfunc cleared(p *T) { *p = T{} }\n\nfunc result(i int) int {\n\tvar a, b T\n\tcopied(&a, &b)\n\tcleared(&a)\n\treturn i\n}\n")
		img := onRISCV64.image(t, prog, startRISCV64(prog, 1))
		for _, name := range []string{"main_copied", "main_cleared"} {
			widths, asks := map[int]bool{}, false
			for _, word := range wordsOf(t, img, name) {
				base := word >> 15 & 31
				switch word & 0x7f {
				case 0x03, 0x23, 0x07, 0x27: // the loads and the stores
					if base != 8 && base != 2 { // s0 and sp: the frame
						widths[1<<(word>>12&3)] = true
					}
				case 0x13:
					asks = asks || word>>12&7 == 7 && word>>20 == 7 // andi with 7
				}
			}
			var list []string
			for _, w := range slices.Sorted(maps.Keys(widths)) {
				list = append(list, fmt.Sprint(w))
			}
			if got := strings.Join(list, " "); got != tt.widths || asks != tt.asks {
				t.Errorf("%s of a %s: the widths are %s, want %s; it asks for the address: %v", name, tt.of, got, tt.widths, asks)
			}
		}
	}
}

// TestRISCV64Aligned gives a variable the type that a vector of 256 bits has on this
// processor, a struct at a multiple of 32: it is there whatever the stack was like.
// covers native-riscv64: VR-0357
func TestRISCV64Aligned(t *testing.T) {
	prog := lowered(t, `package main

import "unsafe"

type Wide struct{ a [4]int }

func where(n int) int {
	var v Wide
	v.a[n] = n
	return int(uintptr(unsafe.Pointer(&v))%32)*10 + v.a[n]
}

// deeper has a frame of another size, so the stack moves by 16 bytes and by 32.
func deeper(n int, more [2]int) int {
	if n == 0 { return more[1] }
	return deeper(n-1, [2]int{0, where(n)}) + where(n)
}

func result(i int) int { return where(i) + deeper(i, [2]int{}) }
`)
	for _, l := range funcOf(t, prog, "where").Locals {
		if s, ok := l.Type.(*lower.Struct); ok {
			s.Vec = &lower.Vec{Elem: lower.Int64Type, N: 4}
		}
	}
	if got, want := onRISCV64.results(t, prog, 4, ""), []int64{0, 3, 6, 10}; !slices.Equal(got, want) {
		t.Errorf("got %d, want %d", got, want)
	}
}

// TestRISCV64FrameSize: a frame has the two registers, a place of 8 bytes for each variable
// and for each value that the function keeps, and nothing else, up to a multiple of 16. The
// first function needs four places and the second five.
func TestRISCV64FrameSize(t *testing.T) {
	prog := lowered(t, `package main

func two(n int) int {
	a := n
	return a
}

func three(n int) int {
	a, b := n, n+1
	return a + b
}

func result(i int) int { return two(i) + three(i) }
`)
	img := onRISCV64.image(t, prog, startRISCV64(prog, 1))
	for name, want := range map[string]int{"main_two": 16 + 32, "main_three": 16 + 48} {
		takes := 0
		for _, word := range wordsOf(t, img, name) {
			if word&0xfffff == 0x10113 { // addi sp, sp
				takes -= int(int32(word) >> 20)
			}
		}
		if takes != want {
			t.Errorf("%s takes %d bytes of the stack, want %d", name, takes, want)
		}
	}
}

// TestRISCV64NilCheck puts the check of a pointer in front of a function that reads
// nothing: without a runtime a nil pointer ends the program at the instruction that is none.
func TestRISCV64NilCheck(t *testing.T) {
	command, ok := onRISCV64.command()
	if !ok {
		t.Skip(onRISCV64.qemu + " is not installed")
	}
	prog := lowered(t, `package main

func look(p *int, n int) int { return n }

func result(i int) int {
	if i == 2 { return look(nil, i) }
	return look(&i, i)
}
`)
	look := funcOf(t, prog, "look")
	p := look.Params[slices.IndexFunc(look.Params, func(l *lower.Local) bool { return l.Name == "p" })]
	look.Body = slices.Insert(look.Body, 0, lower.Stmt(&lower.NilCheck{Ptr: &lower.Load{X: &lower.LocalRef{Local: p}}}))
	for n, ends := range map[int]bool{2: true, 3: false} { // the third call has the nil pointer
		if _, code := onRISCV64.run(t, command, onRISCV64.image(t, prog, startRISCV64(prog, n))); (code == 0) != ends {
			t.Errorf("the program with %d calls ends with %d", n, code)
		}
	}
}

// TestRISCV64ConstantCond: a condition that is known is not asked in the program. The
// function has no jump on a condition, whichever way it goes.
func TestRISCV64ConstantCond(t *testing.T) {
	prog := lowered(t, `package main

func never(n int) int { return n }

func always(n int) int { return n }

func result(i int) int { return never(i)*10 + always(i) }
`)
	for name, bits := range map[string]uint64{"never": 0, "always": 1} {
		f := funcOf(t, prog, name)
		seven := &lower.Return{Value: &lower.Const{Typ: lower.Int64Type, Bits: 7}}
		f.Body = slices.Insert(f.Body, 0, lower.Stmt(&lower.If{Cond: &lower.Const{Typ: lower.BoolType, Bits: bits}, Then: []lower.Stmt{seven}}))
	}
	img := onRISCV64.image(t, prog, startRISCV64(prog, 1))
	for _, name := range []string{"main_never", "main_always"} {
		for i, word := range wordsOf(t, img, name) {
			if word&0x7f == 0x63 { // beq, bne, blt, bge, bltu, bgeu
				t.Errorf("%s: instruction %d is a jump on a condition: %#08x", name, i, word)
			}
		}
	}
	if got, want := onRISCV64.results(t, prog, 3, ""), []int64{7, 17, 27}; !slices.Equal(got, want) {
		t.Errorf("got %d, want %d", got, want)
	}
}

// wordsOf returns the instructions of the function.
func wordsOf(t *testing.T, img *obj.Image, name string) []uint32 {
	t.Helper()
	i := slices.IndexFunc(img.Symbols, func(s obj.Symbol) bool { return s.Name == name })
	if i < 0 {
		t.Fatalf("the image has no function %s", name)
	}
	var list []uint32
	for s, at := img.Symbols[i], uint64(0); at < s.Size; at += 4 {
		list = append(list, binary.LittleEndian.Uint32(img.Text[s.Offset+at:]))
	}
	return list
}

// TestRISCV64Errors checks the errors of a program that the backend cannot build for
// RISC-V.
func TestRISCV64Errors(t *testing.T) {
	large := &lower.Program{Funcs: []*lower.Func{{Symbol: "start", Name: "main.start", HasBody: true,
		Locals: []*lower.Local{{Name: "a", Type: &lower.Array{Elem: lower.Uint8Type, Len: 4<<30 + 64}}}}}}
	stray := &lower.Program{Funcs: []*lower.Func{
		{Symbol: "start", Name: "main.start", HasBody: true, Body: []lower.Stmt{&lower.Break{Label: &lower.Label{Name: "L"}}}}}}
	// What is called lies behind 2 GB of variables.
	for name, tt := range map[string]struct {
		prog  *lower.Program
		start string
		route string
	}{
		"a large frame":       {large, "", "linker.code.func1->unit.write->Gen.Func.NativeNotYet"},
		"a construct":         {stray, "", "linker.code.func1->unit.write->Gen.Func.NativeNotYet"},
		"a place beyond 2 GB": {&lower.Program{}, ".global start\nstart: la a0, far\n", "Compile->compile->linker.resolve.ImageTooLarge"},
	} {
		var objects Objects
		if tt.start != "" {
			gigabyte := onRISCV64.assemble(t, ".bss\n.zero 1073741824\n")
			objects.Program = []*asm.Object{onRISCV64.assemble(t, tt.start), gigabyte, gigabyte, onRISCV64.assemble(t, ".global far\n.bss\nfar: .zero 8\n")}
		}
		_, err := Compile(tt.prog, objects, onRISCV64.options)
		appErr, ok := errors.FromError(err)
		if !ok {
			t.Fatalf("%s: expected *errors.Error, got %T", name, err)
		}
		if !appErr.HasRoute(tt.route) {
			t.Errorf("%s: unexpected failure path: %s", name, appErr.Route())
		}
	}
}

// TestRISCV64Atomics is TestARM64Atomics for RISC-V.
// covers native-riscv64: VR-3408
func TestRISCV64Atomics(t *testing.T) {
	testAtomics(t, onRISCV64, orderedRISCV64, func(op lower.AtomicOp, typeName string) string {
		part := typeName == "int8" || typeName == "uint16"
		switch op {
		case lower.AtomicLoad:
			return "fence(rw,rw) fence(r,rw)"
		case lower.AtomicStore:
			return "fence(rw,w) fence(rw,rw)"
		case lower.RegisterLoad, lower.RegisterStore:
			return ""
		case lower.AtomicSwap, lower.AtomicAdd, lower.AtomicAnd, lower.AtomicOr:
			if !part {
				return map[lower.AtomicOp]string{lower.AtomicSwap: "amoswap", lower.AtomicAdd: "amoadd", lower.AtomicAnd: "amoand", lower.AtomicOr: "amoor"}[op] + ".aqrl"
			}
		}
		return "lr.aqrl sc.rl again"
	})
}

// orderedRISCV64 returns the names of the instructions of the function that watch a
// place or keep an order: the fences and the ones of the extension A, with "again"
// behind an sc whose failure the next instruction answers with a jump back.
func orderedRISCV64(t *testing.T, img *obj.Image, name string) string {
	t.Helper()
	set := func(bits uint32) string {
		return []string{"", "w", "r", "rw"}[bits&3]
	}
	var found []string
	words := wordsOf(t, img, name)
	for i, word := range words {
		switch word & 0x7f {
		case 0x0f:
			found = append(found, "fence("+set(word>>24)+","+set(word>>20)+")")
		case 0x2f:
			name := map[uint32]string{0: "amoadd", 1: "amoswap", 2: "lr", 3: "sc", 8: "amoor", 12: "amoand"}[word>>27]
			found = append(found, name+[]string{"", ".rl", ".aq", ".aqrl"}[word>>25&3])
			// bne rd, zero, with a distance below 0
			if next := words[i+1]; name == "sc" && next&0x1f0707f == 0x1063 && next>>15&31 == word>>7&31 && next>>31 == 1 {
				found = append(found, "again")
			}
		}
	}
	return strings.Join(found, " ")
}
