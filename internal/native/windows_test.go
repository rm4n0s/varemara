package native

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/asm"
	"github.com/rm4n0s/varemara/internal/cpu"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/native/amd64"
	"github.com/rm4n0s/varemara/internal/obj"
	"github.com/rm4n0s/varemara/internal/source"
)

// The code with the calling convention of Windows runs on Linux too: only the system
// calls of a program are another matter, and the ones here stand in the entry that
// imageOf writes. So the convention is tested without a file for Windows.

// keptByWindows are the registers that a function keeps on Windows, but for rbx, which
// the entry of imageOf uses, rbp and the xmm registers.
var keptByWindows = []amd64.Reg{amd64.RDI, amd64.RSI, amd64.R12, amd64.R13, amd64.R14, amd64.R15}

// changedRegister is the exit code of a program in which a function changed one.
const changedRegister = 99

// sameForWindows compiles the program of results with the calling convention of Windows
// and compares what it gives with what it gave.
func sameForWindows(t *testing.T, src string, want []int64) {
	t.Helper()
	got := resultsWindows(t, lowered(t, src), len(want), 0)
	bad := 0
	for i := range got {
		if got[i] != want[i] {
			if bad++; bad <= 20 {
				t.Errorf("in the way of Windows: the result %d is %d, and in that of Linux %d", i, got[i], want[i])
			}
		}
	}
}

// resultsWindows returns the n results of the program with the calling convention of
// Windows, on a processor with the features given.
func resultsWindows(t *testing.T, prog *lower.Program, n int, assumed cpu.Features) []int64 {
	t.Helper()
	return resultsOfWindows(t, imageOf(t, prog, n, Options{Windows: true, CPU: assumed}), n)
}

// resultsOfWindows runs the image of a program with that convention.
func resultsOfWindows(t *testing.T, img *obj.Image, n int) []int64 {
	t.Helper()
	out, _, code := run(t, img)
	if code == changedRegister {
		t.Fatal("in the way of Windows: a function did not keep a register that belongs to its caller")
	}
	if code != 0 || len(out) != 8*n {
		t.Fatalf("in the way of Windows: the program ended with %d after %d of %d results", code, len(out)/8, n)
	}
	list := make([]int64, n)
	for i := range list {
		list[i] = int64(binary.LittleEndian.Uint64(out[8*i:]))
	}
	return list
}

// TestWindowsFrames runs functions with the calling convention of Windows whose frames
// are around a page, where they begin to be taken page after page, and larger ones: with
// arguments on the stack, which are found behind such a frame, and one that calls itself.
// covers native-windows: VR-3445 VR-3446 VR-3447
func TestWindowsFrames(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want []int64
	}{
		{"around a page", `
func a(k int) int { var v [500]int; v[k*499] = k + 7; return v[0] + v[499] + v[250] }
func b(k int) int { var v [506]int; v[k*505] = k + 7; return v[0] + v[505] + a(k) }
func c(k int) int { var v [508]int; v[k*507] = k + 7; return v[0] + v[507] + b(k) }
func d(k int) int { var v [512]int; v[k*511] = k + 7; return v[0] + v[511] + c(k) }
func e(k int) int { var v [1024]int; v[k*1023] = k + 7; return v[0] + v[1023] + d(k) }
func result(i int) int { return e(i) }`, []int64{35, 40}},
		{"64 KB, with arguments on the stack", `
func many(a, b, c int, x float64, d, e int, y float32, p [4]int) int {
	var v [8192]int
	v[a] = b*10 + c
	return v[a]*1000 + int(x*2) + d*3 + e*5 + int(y*4) + p[3] + v[a+1]
}
func result(i int) int { return many(i*4000, i, 2, 0.5, 3, 4, 0.25, [4]int{0, 0, 0, i}) }`, []int64{2031, 12032, 22033}},
		{"calls itself", `
func deep(n, k int) int {
	var a [5000]int
	for i := range 5000 { a[i] = i + k }
	if n > 0 {
		x := deep(n-1, k+1)
		y := deep(0, k)
		return x - y + a[n]
	}
	return a[4999]
}
func result(i int) int { return deep(i, 1) }`, []int64{5000, 5001 - 5000 + 2, 3 + 1 - 5000 + 3}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := resultsWindows(t, lowered(t, "package main\n"+tt.src+"\n"), len(tt.want), 0); !slices.Equal(got, tt.want) {
				t.Errorf("got  %d\nwant %d", got, tt.want)
			}
		})
	}
}

// withProduct returns the program of src with the body of its function product, which has
// two pointers to numbers of 8 bits: the first n numbers of the second become the
// products of both. The language writes vectors in the package simd, which stands on the
// library.
func withProduct(t *testing.T, src string, n int) *lower.Program {
	t.Helper()
	prog := lowered(t, src)
	f := funcOf(t, prog, "product")
	number := lower.Uint8Type
	vector := &lower.Vec{Elem: number, N: n}
	load := func(l *lower.Local) *lower.VecLoad {
		return &lower.VecLoad{Typ: vector, Ptr: &lower.Load{X: &lower.LocalRef{Local: l}}}
	}
	x, y := f.Params[len(f.Params)-2], f.Params[len(f.Params)-1]
	f.Body = []lower.Stmt{&lower.VecStore{Ptr: load(y).Ptr, X: &lower.VecBinary{Op: lower.Mul, X: load(x), Y: load(y)}}}
	return prog
}

// TestWindowsVectors multiplies vectors of 16 and of 32 numbers of 8 bits, which takes xmm
// registers that belong to the caller, with a frame for 256 bits and without.
// covers native-windows: VR-3446
func TestWindowsVectors(t *testing.T) {
	const src = `package main

func product(x, y *uint8) {}

func result(i int) int {
	var a, b [32]uint8
	for k := range 32 {
		a[k] = uint8(k*3 + i)
		b[k] = uint8(k + 5)
	}
	product(&a[0], &b[0])
	sum := 0
	for k := range 32 { sum = sum*31 + int(b[k]) }
	return sum
}
`
	want := func(n, i int) int64 {
		sum := int64(0)
		for k := range 32 {
			v := uint8(k + 5)
			if k < n {
				v *= uint8(k*3 + i)
			}
			sum = sum*31 + int64(v)
		}
		return sum
	}
	have, err := cpu.Host()
	if err != nil {
		t.Log(err)
	}
	for _, tt := range []struct {
		name    string
		n       int
		assumed cpu.Features
	}{{"16", 16, 0}, {"32 in halves", 32, 0}, {"16 with AVX2", 16, cpu.AVX2}, {"32 with AVX2", 32, cpu.AVX2}} {
		t.Run(tt.name, func(t *testing.T) {
			if !have.Has(tt.assumed) {
				t.Skip("the processor has no AVX2")
			}
			got := resultsWindows(t, withProduct(t, src, tt.n), 3, tt.assumed.All())
			if w := []int64{want(tt.n, 0), want(tt.n, 1), want(tt.n, 2)}; !slices.Equal(got, w) {
				t.Errorf("got  %d\nwant %d", got, w)
			}
		})
	}
}

// TestCallByAddress makes calls by the address of a function with the assembly of the
// runtime for the package reflect, in the convention of each system: from no word behind the
// context to twelve, of both classes, with a result in each register, a call in a call, and
// a stack that is a multiple of 16.
// covers native: VR-1488 VR-1489
// covers native-windows: VR-3450
func TestCallByAddress(t *testing.T) {
	const src = `package main

import "unsafe"

type frame struct {
	fn unsafe.Pointer
	shape, n uintptr
	words, classes unsafe.Pointer
	ret, retf uint64
}

//vare:extern vr_reflect_call
func reflectCall(ctx unsafe.Pointer, fr *frame)

//vare:extern t_stack
func stack(ctx unsafe.Pointer) int

//vare:export t_none
func none(ctx unsafe.Pointer) int { return *(*int)(ctx) }

//vare:export t_one
func one(ctx unsafe.Pointer, a int) int { return a * 2 }

//vare:export t_two
func two(ctx unsafe.Pointer, a float64, b int8) float64 { return a + float64(b) }

//vare:export t_three
func three(ctx unsafe.Pointer, a int, x float32, b uint16) float32 { return float32(a) + x*2 + float32(b) }

//vare:export t_four
func four(ctx unsafe.Pointer, a, b int, x float64, c int) int { return a + b*10 + int(x*2)*100 + c*1000 }

//vare:export t_twelve
func twelve(ctx unsafe.Pointer, a int, x float64, b int, y float64, c int, z float64, d, e int, u, v float32, f int, p *int) int {
	return a + int(x)*2 + b*3 + int(y)*5 + c*7 + int(z)*11 + d*13 + e*17 + int(u)*19 + int(v)*23 + f*29 + *p*31
}

//vare:export t_again
func again(ctx unsafe.Pointer, n int) int {
	if n == 0 { return 100 }
	var w words
	w.add(uint64(n-1), 0)
	return int(w.call(unsafe.FuncAddr(again)).ret) + n
}

type words struct {
	list [12]uint64
	classes [12]uint8
	n int
}

func (w *words) add(v uint64, class uint8) {
	w.list[w.n], w.classes[w.n] = v, class
	w.n++
}

func (w *words) call(fn unsafe.Pointer) frame {
	fr := frame{fn: fn, n: uintptr(w.n), words: unsafe.Pointer(&w.list), classes: unsafe.Pointer(&w.classes)}
	seen := 77
	reflectCall(unsafe.Pointer(&seen), &fr)
	return fr
}

func bits(x float64) uint64 { return *(*uint64)(unsafe.Pointer(&x)) }
func bits32(x float32) uint64 { return uint64(*(*uint32)(unsafe.Pointer(&x))) }

func result(i int) int {
	var w words
	switch i {
	case 0: return int(w.call(unsafe.FuncAddr(none)).ret)
	case 1:
		w.add(21, 0)
		return int(w.call(unsafe.FuncAddr(one)).ret)
	case 2:
		w.add(bits(1.5), 1); w.add(^uint64(0), 0)
		r := w.call(unsafe.FuncAddr(two))
		return int(*(*float64)(unsafe.Pointer(&r.retf)) * 100)
	case 3:
		w.add(1, 0); w.add(bits32(2.5), 1); w.add(3, 0)
		r := w.call(unsafe.FuncAddr(three))
		return int(*(*float32)(unsafe.Pointer(&r.retf)) * 100)
	case 4:
		w.add(1, 0); w.add(2, 0); w.add(bits(1.5), 1); w.add(4, 0)
		return int(w.call(unsafe.FuncAddr(four)).ret)
	case 5:
		n := 12
		w.add(1, 0); w.add(bits(2), 1); w.add(3, 0); w.add(bits(4), 1); w.add(5, 0); w.add(bits(6), 1)
		w.add(7, 0); w.add(8, 0); w.add(bits32(9), 1); w.add(bits32(10), 1); w.add(11, 0); w.add(uint64(uintptr(unsafe.Pointer(&n))), 0)
		return int(w.call(unsafe.FuncAddr(twelve)).ret)
	case 6:
		w.add(5, 0)
		return int(w.call(unsafe.FuncAddr(again)).ret)
	}
	for k := 0; k < i-7; k++ { w.add(0, 0) }
	return int(w.call(unsafe.FuncAddr(stack)).ret)
}
`
	want := []int64{77, 42, 50, 900, 4321, 1 + 4 + 9 + 20 + 35 + 66 + 91 + 136 + 171 + 230 + 319 + 372, 100 + 15}
	want = append(want, make([]int64, 13)...) // the stack is a multiple of 16 with 0 to 12 words
	for _, tt := range []struct {
		name, file string
		opts       Options
	}{{"Linux", "call_amd64.s", Options{}}, {"Windows", "reflect_windows_amd64.s", Options{Windows: true}}} {
		t.Run(tt.name, func(t *testing.T) {
			text, err := os.ReadFile("../../std/runtime/" + tt.file)
			if err != nil {
				t.Fatal(err)
			}
			set := source.NewSet()
			var diags source.Diagnostics
			assembled := asm.Assemble(set.Add(&source.File{Name: tt.file, Content: append(text, "\n.global t_stack\nt_stack:\n\tlea rax, [rsp + 8]\n\tand eax, 15\n\tret\n"...)}), &diags)
			if assembled == nil {
				t.Fatal(diags.List()[0].Msg)
			}
			img := imageWith(t, lowered(t, src), Objects{Runtime: []*asm.Object{assembled}}, len(want), tt.opts)
			var got []int64
			if tt.opts.Windows {
				got = resultsOfWindows(t, img, len(want))
			} else {
				out, _, code := run(t, img)
				if code != 0 || len(out) != 8*len(want) {
					t.Fatalf("the program ended with %d after %d results", code, len(out)/8)
				}
				for i := range want {
					got = append(got, int64(binary.LittleEndian.Uint64(out[8*i:])))
				}
			}
			if !slices.Equal(got, want) {
				t.Errorf("got  %d\nwant %d", got, want)
			}
		})
	}
}

// goldenFuncs are the functions of the golden files: every way in which an argument is
// passed, values that are copied with and without an instruction that repeats, a frame of
// 64 KB, the largest that is less than a page and the smallest that is one, and vectors.
const goldenFuncs = `package main

type Large struct{ a [20]int }

func mixed(a int, x float64, b int32, y float32, c uint8, z float64) float64 {
	return float64(a) + x + float64(b) + float64(y) + float64(c) + z
}

func calls(p *int) int { return int(mixed(*p, 0.5, 2, 1.5, 3, 2.5)) }

func change(x Large) Large {
	x.a[1] = 7
	return x
}

func deep(i int) int {
	var a [8192]int
	a[i] = i
	return a[i+1]
}

func almost(i int) int {
	var a [507]int
	return a[0]
}

func page(i int) int {
	var a [509]int
	return a[0]
}

type Small struct{ a [3]int }

func copied(x Small) Small { return x }

func product(x, y *uint8) {}

func result(i int) int {
	return calls(&i) + change(Large{}).a[i] + deep(i) + almost(i) + page(i) + copied(Small{}).a[i]
}
`

// TestCallingConventions compares the code of goldenFuncs in the convention of each system
// with what llvm-objdump read in it when the golden file was written, by the bytes where
// the machine has no llvm-objdump. The file of Linux says that nothing changes there.
// covers native: VR-1477
// covers native-windows: VR-3445 VR-3446 VR-3447
func TestCallingConventions(t *testing.T) {
	for _, windows := range []bool{false, true} {
		name := "abi_linux"
		if windows {
			name = "abi_win64"
		}
		t.Run(name, func(t *testing.T) {
			unit, err := CompileUnitWith(withProduct(t, goldenFuncs, 16), Options{Windows: windows})
			if err != nil {
				t.Fatal(err)
			}
			var file bytes.Buffer
			if err := obj.WriteObject(&file, unit); err != nil {
				t.Fatal(err)
			}
			golden := filepath.Join("testdata", name+".golden")
			read, readErr := disassembled(t, file.Bytes())
			if *update {
				if readErr != nil {
					t.Fatal(readErr)
				}
				if err := os.WriteFile(golden, []byte(read), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			want, err := os.ReadFile(golden)
			if err != nil {
				t.Fatalf("%v (run the test with -update to write it)", err)
			}
			var code []byte
			for _, line := range strings.Split(string(want), "\n") {
				if m := codeLine.FindStringSubmatch(line); m != nil {
					code = append(code, unhex(t, m[1])...)
				}
			}
			if !bytes.Equal(code, unit.Sections[obj.Text].Data) {
				t.Errorf("the code is not that of %s:\n%s", golden, read)
			}
			if readErr != nil {
				t.Skipf("the bytes are the same, and nothing reads them here: %v", readErr)
			}
			if read != string(want) {
				t.Errorf("llvm-objdump reads the code otherwise than %s says:\n%s", golden, read)
			}
		})
	}
}

// codeLine is a line of an instruction as llvm-objdump writes it: its offset, its bytes,
// and its text behind a tab.
var codeLine = regexp.MustCompile(`^ *[0-9a-f]+: ((?:[0-9a-f]{2}[ \t])+)`)

// unhex returns the bytes of a list such as "48 89 e5 ".
func unhex(t *testing.T, text string) []byte {
	t.Helper()
	code, err := hex.DecodeString(strings.Join(strings.Fields(text), ""))
	if err != nil {
		t.Fatal(err)
	}
	return code
}

// disassembled returns what llvm-objdump reads in the code of an object file.
func disassembled(t *testing.T, file []byte) (string, error) {
	t.Helper()
	tool, err := exec.LookPath("llvm-objdump")
	if err != nil {
		return "", err
	}
	name := filepath.Join(t.TempDir(), "functions.o")
	if err := os.WriteFile(name, file, 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command(tool, "-d", "-r", "-M", "intel", name).Output()
	if err != nil {
		t.Fatal(err)
	}
	// In front of the code stands the name of the file.
	_, text, _ := strings.Cut(string(out), "Disassembly of section .text:\n\n")
	return text, nil
}
