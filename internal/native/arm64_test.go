package native

import (
	"bytes"
	"encoding/binary"
	"fmt"
	mathbits "math/bits"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/asm"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/obj"
	"github.com/rm4n0s/varemara/internal/source"
)

// emulator returns the command that runs a program for arm64, with nothing in it
// on such a machine, and false when this machine runs none.
func emulator() ([]string, bool) {
	if runtime.GOOS == "linux" && runtime.GOARCH == "arm64" {
		return nil, true
	}
	qemu, err := exec.LookPath("qemu-aarch64-static")
	return []string{qemu}, err == nil
}

// startARM64 is what imageOf writes for x86-64: it makes a zero context, starts the
// packages, and writes the results from 0 to n-1 to the standard output.
func startARM64(prog *lower.Program, n int) string {
	var inits strings.Builder
	for _, f := range prog.Inits {
		fmt.Fprintf(&inits, "\tmov x0, sp\n\tbl %s\n", f.Symbol)
	}
	room := (int(lower.Sizeof(lower.ContextType))+15)&^15 + 16
	return fmt.Sprintf(`
.global start
start:
	mov x0, %d
.zero:
	str xzr, [sp, -16]!
	str xzr, [sp, 8]
	subs x0, x0, 16
	b.ne .zero
%s	mov x19, 0
.next:
	movz w9, %d
	movk w9, %d, lsl 16
	cmp x19, x9
	b.eq .done
	mov x0, sp
	mov x1, x19
	bl main_result
	str x0, [sp, %d]
	mov w8, 64 // write
	mov w0, 1
	add x1, sp, %d
	mov w2, 8
	svc 0
	add x19, x19, 1
	b .next
.done:
	mov w8, 94 // exit_group
	mov w0, 0
	svc 0
`, room, inits.String(), n&0xffff, n>>16, room-16, room-16)
}

// assembleARM64 returns the object of a source for arm64.
func assembleARM64(t *testing.T, src string) *asm.Object {
	t.Helper()
	set := source.NewSet()
	var diags source.Diagnostics
	o := asm.AssembleFor(asm.ARM64, set.Add(&source.File{Name: "start.s", Content: []byte(src)}), &diags)
	if o == nil {
		t.Fatal(diags.List()[0].Msg)
	}
	return o
}

// imageARM64 compiles the program for arm64, with the start given in assembly.
func imageARM64(t *testing.T, prog *lower.Program, start string) *obj.Image {
	t.Helper()
	img, err := compile(prog, Objects{Runtime: []*asm.Object{assembleARM64(t, start)}}, Options{ARM64: true, Entry: "start"}, 2, nil)
	if err != nil {
		t.Fatal(err)
	}
	return img
}

// runARM64 runs the image and returns what it wrote and its exit code.
func runARM64(t *testing.T, command []string, img *obj.Image) ([]byte, int) {
	t.Helper()
	var buf bytes.Buffer
	if err := obj.WriteExecutable(&buf, img, obj.ExeOptions{}); err != nil {
		t.Fatal(err)
	}
	name := filepath.Join(t.TempDir(), "program")
	if err := os.WriteFile(name, buf.Bytes(), 0o755); err != nil {
		t.Fatal(err)
	}
	words := append(append([]string{"-k", "5", "60"}, command...), name)
	cmd := exec.Command("timeout", words...)
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); cmd.ProcessState == nil {
		t.Fatal(err)
	}
	return out.Bytes(), cmd.ProcessState.ExitCode()
}

// sameOnARM64 compiles the program of results for arm64 too, when this machine can
// run one: the results are those of x86-64, which the test compares with what it
// wants.
func sameOnARM64(t *testing.T, src string, want []int64) {
	t.Helper()
	if _, ok := emulator(); !ok {
		t.Log("there is no qemu-aarch64-static: the program does not run for arm64")
		return
	}
	bad := 0
	for i, got := range resultsARM64(t, lowered(t, src), len(want), "") {
		if w := want[i]; got != w {
			if bad++; bad <= 20 {
				t.Errorf("arm64: the result %d is %d, and on x86-64 %d", i, got, w)
			}
		}
	}
}

// TestARM64Frames runs functions whose frames and whose jumps need the longer forms
// of the instructions: more than 4 KB of variables, more arguments on the stack than
// a pair of registers reaches, an alignment of 32 bytes, and a loop that is longer
// than a jump on a condition.
// covers native: VR-3338
func TestARM64Frames(t *testing.T) {
	many := func(n int, format, between string) string {
		list := make([]string, n)
		for i := range list {
			list[i] = strings.ReplaceAll(format, "#", fmt.Sprint(i))
		}
		return strings.Join(list, between)
	}
	body := many(40000, "\t\tif x == # { y += x }\n", "") // 1 MB of code and more
	tests := []struct {
		name string
		src  string
		want []int64
	}{
		{"a frame of 3 KB", "func result(i int) int {\n\tvar a [380]int\n\ta[i*100] = 7\n\treturn a[0] + a[100] + len(a)\n}", []int64{387, 387, 380}},
		{"a frame of 40 KB", "func deep(n, k int) int {\n\tvar a [5000]int\n\tfor i := range 5000 { a[i] = i + k }\n\tif n > 0 {\n\t\tx := deep(n-1, k+1)\n\t\ty := deep(0, k)\n\t\treturn x - y + a[n]\n\t}\n\treturn a[4999]\n}\nfunc result(i int) int { return deep(i, 1) }",
			[]int64{5000, 5001 - 5000 + 2, 3 + 1 - 5000 + 3}},
		{"100 arguments", "func f(" + many(100, "a#", ", ") + " int) int { return a0 + a7*10 + a8*100 + a99*1000 }\nfunc result(i int) int { return f(" + many(100, "i+#", ", ") + ") }",
			[]int64{70 + 800 + 99000, 1 + 80 + 900 + 100000}},
		{"the first 4 of 8 bytes behind an index", "type P struct{ a, b int32 }\nfunc result(i int) int {\n\tlist := []P{{1, 2}, {3, 4}, {5, 6}}\n\tlist[i].a += 10\n\treturn int(list[i].a)*10 + int(list[i].b)\n}", []int64{112, 134, 156}},
		{"two sides that both need work", "func result(i int) int { return (i*7 + 100) - (i*i + 3)*(i+1) }", []int64{97, 99, 93}},
		{"a call behind one of a large frame", "func large(n int) int {\n\tvar a [5000]int\n\ta[n] = n\n\treturn a[n]\n}\nfunc small(a, b, c int) int { return c }\nfunc result(i int) int {\n\tx := large(i)\n\treturn small(x, 2, 3) + large(i)\n}", []int64{3, 4, 5}},
		{"a field that lies 2 GB behind the start", "import \"unsafe\"\ntype T struct { a [1 << 31]byte; b, c int }\nfunc result(i int) int {\n\tp := (*T)(unsafe.Pointer(&i))\n\tif i == 0 { return int(uintptr(unsafe.Pointer(&p.b)) - uintptr(unsafe.Pointer(p))) }\n\treturn int(uintptr(unsafe.Pointer(&p.c)) - uintptr(unsafe.Pointer(p)))\n}", []int64{1 << 31, 1<<31 + 8}},
		{"a float for a place that needs work", "func result(i int) int {\n\tvar a [9]float64\n\tvar b [9]float32\n\tp, q := &a, &b\n\tx := float64(i) + 0.5\n\tp[i*2+1] = x*x + 1\n\tq[i+i] = float32(x) * 3\n\treturn int(a[i*2+1]*100) + int(b[i*2]*1000)\n}", []int64{125 + 1500, 325 + 4500, 725 + 7500}},
		{"a struct between two places that both need work", "type P struct{ a, b, c int }\nfunc result(i int) int {\n\tfrom := []P{{1, 2, 3}, {4, 5, 6}, {7, 8, 9}}\n\tvar place [6]P\n\tto := &place\n\tto[i*2+1] = from[2-i]\n\treturn to[i*2+1].a*100 + to[i*2+1].b*10 + to[i*2+1].c + to[i*2].b\n}", []int64{789, 456, 123}},
		{"a jump over 1 MB", "func f(x int) int {\n\ty := 0\n\tif x >= 0 {\n" + body + "\t}\n\treturn y + 1\n}\nfunc result(i int) int { return f(i*39998 - 1) }", []int64{1, 39998}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := resultsARM64(t, lowered(t, "package main\n\n"+tt.src+"\n"), len(tt.want), ""); !slices.Equal(got, tt.want) {
				t.Errorf("got  %d\nwant %d", got, tt.want)
			}
		})
	}
}

// funcOf returns the function of the package main with the name.
func funcOf(t *testing.T, prog *lower.Program, name string) *lower.Func {
	t.Helper()
	for _, f := range prog.Funcs {
		if f.Symbol == "main_"+name {
			return f
		}
	}
	t.Fatalf("the program has no function %s", name)
	return nil
}

// resultsARM64 returns the n results of the program, whose start may have more
// assembly behind it.
func resultsARM64(t *testing.T, prog *lower.Program, n int, more string) []int64 {
	t.Helper()
	command, ok := emulator()
	if !ok {
		t.Skip("qemu-aarch64-static is not installed")
	}
	out, code := runARM64(t, command, imageARM64(t, prog, startARM64(prog, n)+more))
	if code != 0 || len(out) != 8*n {
		t.Fatalf("the program ended with %d after %d of %d results", code, len(out)/8, n)
	}
	list := make([]int64, n)
	for i := range list {
		list[i] = int64(binary.LittleEndian.Uint64(out[8*i:]))
	}
	return list
}

// TestARM64Zero reads a variable that nothing was written to, on a stack that was
// used before: every byte of it is zero.
func TestARM64Zero(t *testing.T) {
	const size = 203
	prog := lowered(t, `package main

func dirty() int {
	var a [600]byte
	for i := range 600 {
		a[i] = 255
	}
	return int(a[7])
}

func clean(i int) int { return 1 }

func result(i int) int { return dirty() + clean(i) }
`)
	f := funcOf(t, prog, "clean")
	a := &lower.Local{Name: "a", Type: &lower.Array{Elem: lower.Uint8Type, Len: size}}
	f.Locals = []*lower.Local{a}
	at := &lower.IndexOf{X: &lower.LocalRef{Local: a}, Index: &lower.Load{X: &lower.LocalRef{Local: f.Params[1]}}}
	f.Body = []lower.Stmt{&lower.Return{Value: &lower.Convert{To: lower.IntType, X: &lower.Load{X: at}}}}
	for i, got := range resultsARM64(t, prog, size, "") {
		if got != 255 {
			t.Errorf("the byte %d is %d", i, got-255)
		}
	}
}

// TestARM64Calls has what the lowered form may ask of a call and the lowering does not
// ask today: a large result that nobody takes, whose place is no variable, and a
// function whose address needs work before the arguments do.
func TestARM64Calls(t *testing.T) {
	prog := lowered(t, `package main

type large struct{ a [40]int }

func fill(i int) large {
	var l large
	for j := range 40 {
		l.a[j] = -1
	}
	return l
}

func add(a, b int) int { return a + b }

func result(i int) int {
	a, b := i+5, i+7
	p, q := &a, &b
	l := fill(i)
	_ = l
	return add(*p**q+a+b, i*3)
}
`)
	f, add := funcOf(t, prog, "result"), funcOf(t, prog, "add")
	pointer := &lower.Local{Name: "pointer", Type: add.Type()}
	f.Locals = append(f.Locals, pointer)
	calls := 0
	for _, s := range f.Body {
		call, ok := s.(*lower.CallStmt)
		if !ok {
			continue
		}
		calls++
		if call.Fn.(*lower.FuncAddr).Fn == add {
			call.Fn = &lower.Load{X: &lower.Deref{Ptr: &lower.Binary{Op: lower.PtrAdd,
				X: &lower.AddrOf{X: &lower.LocalRef{Local: pointer}}, Y: &lower.Const{Typ: lower.IntType}}}}
		} else {
			call.Dst = nil
		}
	}
	if calls < 2 {
		t.Fatalf("the function has %d calls, want 2 and more", calls)
	}
	f.Body = append([]lower.Stmt{&lower.Assign{Dst: &lower.LocalRef{Local: pointer}, Src: &lower.FuncAddr{Fn: add}}}, f.Body...)
	if got, want := resultsARM64(t, prog, 3, ""), []int64{47, 65, 85}; !slices.Equal(got, want) {
		t.Errorf("got  %d\nwant %d", got, want)
	}
}

// TestARM64Convention calls a function in assembly with ten numbers and ten floats:
// the first eight of each are in registers, and the others on the stack in their
// order.
// covers native: VR-3337
func TestARM64Convention(t *testing.T) {
	prog := lowered(t, `package main

//vare:extern
func weigh(a, b, c, d, e, f, g, h int, x0, x1, x2, x3, x4, x5, x6, x7 float64, i int32, x8 float64, j int, x9 float32) int

func result(i int) int {
	return weigh(1+i, 0, 0, 0, 0, 0, 0, 1, 1, 0, 0, 0, 0, 0, 0, 1, 1, 1, 1, 1)
}
`)
	got := resultsARM64(t, prog, 2, `
.global weigh
weigh:
	fcvtzs x9, d0
	add x0, x0, x9, lsl 2
	add x0, x0, x7, lsl 1
	fcvtzs x9, d7
	add x0, x0, x9, lsl 3
	ldr w9, [sp]
	add x0, x0, x9, lsl 4
	ldr d16, [sp, 8]
	fcvtzs x9, d16
	add x0, x0, x9, lsl 5
	ldr x9, [sp, 16]
	add x0, x0, x9, lsl 6
	ldr s16, [sp, 24]
	fcvtzs x9, s16
	add x0, x0, x9, lsl 7
	ret
`)
	if !slices.Equal(got, []int64{255, 256}) {
		t.Errorf("got %d, want 255 and 256", got)
	}
}

// TestARM64Bits runs the operations that stand for functions of math/bits, which no
// program without the library has: they are put into the lowered form here.
func TestARM64Bits(t *testing.T) {
	values := []uint64{0, 1, 2, 3, 0x80, 0xffff, 1 << 31, 1<<32 + 6, 1 << 63, 1<<64 - 1, 0x123456789abcdef0}
	var list []string
	var want []int64
	for _, v := range values {
		list = append(list, fmt.Sprint(v))
		high, _ := mathbits.Mul64(v, v^0xaaaa5555aaaa5555)
		want = append(want, int64(mathbits.Len64(v)), int64(mathbits.TrailingZeros64(v)), int64(high))
	}
	params := func(f *lower.Func) []lower.Expr {
		var list []lower.Expr
		for _, p := range f.Params[1:] {
			list = append(list, &lower.Load{X: &lower.LocalRef{Local: p}})
		}
		return list
	}
	prog := lowered(t, `package main

var values = [...]uint64{`+strings.Join(list, ", ")+`}

func length(x uint64) uint64 { return x }
func zeros(x uint64) uint64 { return x }
func high(x, y uint64) uint64 { return x }

func result(i int) int64 {
	v := values[i/3]
	switch i % 3 {
	case 0:
		return int64(length(v))
	case 1:
		return int64(zeros(v))
	}
	return int64(high(v, v^0xaaaa5555aaaa5555))
}
`)
	put := func(name string, value func(p []lower.Expr) lower.Expr) {
		f := funcOf(t, prog, name)
		f.Body = []lower.Stmt{&lower.Return{Value: value(params(f))}}
	}
	put("length", func(p []lower.Expr) lower.Expr { return &lower.Unary{Op: lower.BitLen, X: p[0]} })
	put("zeros", func(p []lower.Expr) lower.Expr { return &lower.Unary{Op: lower.TrailingZeros, X: p[0]} })
	put("high", func(p []lower.Expr) lower.Expr { return &lower.Binary{Op: lower.MulHigh, X: p[0], Y: p[1]} })
	got := resultsARM64(t, prog, len(want), "")
	for i, w := range want {
		if got[i] != w {
			t.Errorf("operation %d of %#x is %d, want %d", i%3, values[i/3], got[i], w)
		}
	}
}

// TestARM64Errors checks the errors of a program that the backend cannot build for
// arm64.
// covers native: VR-3340
func TestARM64Errors(t *testing.T) {
	large := &lower.Program{Funcs: []*lower.Func{{Symbol: "start", Name: "main.start", HasBody: true,
		Locals: []*lower.Local{{Name: "a", Type: &lower.Array{Elem: lower.Uint8Type, Len: 4<<30 + 64}}}}}}
	stray := &lower.Program{Funcs: []*lower.Func{
		{Symbol: "start", Name: "main.start", HasBody: true, Body: []lower.Stmt{&lower.Break{Label: &lower.Label{Name: "L"}}}}}}
	// What is called lies behind 130 MB of constants.
	far := &lower.Program{Globals: []*lower.Global{{Symbol: "g", Type: &lower.Array{Elem: lower.Uint8Type, Len: 130 << 20}, ReadOnly: true}}}
	for name, tt := range map[string]struct {
		prog  *lower.Program
		start string
		route string
	}{
		"a large frame":        {large, "", "linker.code.func1->unit.write->Gen.Func.NativeNotYet"},
		"a construct":          {stray, "", "linker.code.func1->unit.write->Gen.Func.NativeNotYet"},
		"a call beyond 128 MB": {far, ".global start\nstart: bl far\n.data\nfar: .long 0\n", "Compile->compile->linker.resolve.ImageTooLarge"},
	} {
		var objects Objects
		if tt.start != "" {
			objects.Runtime = []*asm.Object{assembleARM64(t, tt.start)}
		}
		_, err := Compile(tt.prog, objects, Options{ARM64: true, Entry: "start"})
		appErr, ok := errors.FromError(err)
		if !ok {
			t.Fatalf("%s: expected *errors.Error, got %T", name, err)
		}
		if !appErr.HasRoute(tt.route) {
			t.Errorf("%s: unexpected failure path: %s", name, appErr.Route())
		}
	}
}
