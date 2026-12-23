package native

import (
	"encoding/binary"
	"fmt"
	"maps"
	"math"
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
// covers native: VR-3406
func TestRISCV64Frames(t *testing.T) { testFrames(t, onRISCV64) }

// TestRISCV64Zero is TestARM64Zero for RISC-V.
func TestRISCV64Zero(t *testing.T) { testZero(t, onRISCV64) }

// TestRISCV64Calls is TestARM64Calls for RISC-V.
func TestRISCV64Calls(t *testing.T) { testCalls(t, onRISCV64) }

// TestRISCV64Bits is TestARM64Bits for RISC-V, which has no instruction for the first
// two of the three.
// covers native: VR-3412
func TestRISCV64Bits(t *testing.T) { testBits(t, onRISCV64) }

// TestRISCV64Convention calls functions in assembly as those of C are called. The first
// eight floats are in the registers for them, the next ones take the registers for
// integers that are left, and what finds none of either lies on the stack. A number
// of 32 bits without a sign is extended as if it had one.
// covers native: VR-3407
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

// TestRISCV64Widths copies and clears values through pointers, and reads which widths
// the loads and stores have: none is larger than the alignment of the type, since a
// processor may be very slow at an address that is no multiple of the width. The
// emulator does not show it. A long value is looked at first, and copied as words when
// both places allow it.
// covers native: VR-3409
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
// covers native: VR-3408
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
