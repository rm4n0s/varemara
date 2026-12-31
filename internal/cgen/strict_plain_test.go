package cgen_test

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/cgen"
	"github.com/rm4n0s/varemara/internal/hosttest"
	"github.com/rm4n0s/varemara/internal/lower"
)

// strictOf returns the strict C of a source text, without the prelude, as it is
// for a build with the sanitizer given.
func strictOf(t *testing.T, src string, s cgen.Sanitizer) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "a.vare")
	if err := os.WriteFile(path, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	return generateAs(t, path, false, cgen.Options{StrictC: true, Sanitizer: s}, lower.Options{TypedSlices: true})
}

// bodyOf returns the statements of the function name in the C, on one line.
func bodyOf(t *testing.T, code, name string) string {
	t.Helper()
	m := regexp.MustCompile(`(?ms)^[^\n;]*\b` + name + `\([^;\n]*\{\n(.*?)^\}`).FindStringSubmatch(code)
	if m == nil {
		t.Fatalf("no function %s in\n%s", name, code)
	}
	return strings.Join(strings.Fields(m[1]), " ")
}

// TestStrictComparisons: a comparison that is the same for every value of its
// variables is written as its result, and every other one as it stands.
// covers: VR-3141
func TestStrictComparisons(t *testing.T) {
	tests := []struct {
		params, expr, want string
	}{
		{"x uint8", "x >= 0", "true"},
		{"x uint8", "0 > x", "false"},
		{"x uint8", "x <= 255", "true"},
		{"x uint8", "255 < x", "false"},
		{"x uint8", "x > 0", "x > (uint8_t)0"},
		{"x uint8", "x < 255", "x < (uint8_t)255"},
		{"x uint8", "x <= 0", "x <= (uint8_t)0"},
		{"x uint8", "x == 255", "x == (uint8_t)255"},
		{"x int8", "x >= -128", "true"},
		{"x int8", "x > 127", "false"},
		{"x int8", "x < -127", "x < (int8_t)-127"},
		{"x uint64", "x < 0", "false"},
		{"x uint64", "x <= 1<<64 - 1", "true"},
		{"x int64", "x >= -1 << 63", "true"},
		{"x int64", "x >= 0", "x >= INT64_C(0)"},
		{"x uint8", "int64(x) < 0", "false"},
		{"x uint8", "int64(x) == 256", "false"},
		{"x int64", "int64(uint8(x)) < 0", "false"},
		{"x uint8", "int64(x) != -1", "true"},
		{"x uint8", "int64(x) > 254", "(int64_t)x > INT64_C(254)"},
		{"x int8", "uint64(x) < 200", "(uint64_t)x < UINT64_C(200)"},
		{"x, y int64", "x == x", "true"},
		{"x, y int64", "x+y > x+y", "false"},
		{"x, y int64", "x == y", "x == y"},
		{"x float64", "x == x", "x == x"},
		{"x float32", "float64(x) == 0.1", "false"},
		{"x float32", "float64(x) != 0.1", "true"},
		{"x float32", "float64(x) == 0.5", "(double)x == 0x1p-01"},
		{"x float32", "float64(x) < 0.1", "(double)x < 0x1.999999999999ap-04"},
		{"x int64", "&x == nil", "false"},
		{"x [3]int64", "&x[1] == nil", "false"},
		{"x struct{ a, b int64 }", "&x.b != nil", "true"},
		{"x *[3]int64", "&x[1] == nil", "(&(*x).a[1]) == NULL"},
		{"x *int64", "x == nil", "x == NULL"},
	}
	for _, tt := range tests {
		t.Run(tt.params+": "+tt.expr, func(t *testing.T) {
			code := strictOf(t, "package main\n\nfunc f("+tt.params+") bool { return "+tt.expr+" }\n", cgen.NoSanitizer)
			body := bodyOf(t, code, "main_f")
			if got := body[strings.LastIndex(body, "return "):]; got != "return "+tt.want+";" {
				t.Errorf("got %s, want %s", got, tt.want)
			}
		})
	}
}

// TestStrictNothing: what has no size is neither a field nor an element of
// strict C, no value of it is read or written, and the fields beside it stay
// where SPEC §21 has them.
// covers: VR-3140
func TestStrictNothing(t *testing.T) {
	code := strictOf(t, `package main

type Empty struct{}
type T struct {
	a    int8
	wide [0]int64
	b    int8
	none Empty
}
type Last struct {
	a    int8
	wide [0]int64
}
type Half struct {
	a    int8
	wide [0]int16
}
type Small struct{ a, b int8 }

func store(p *T, q *Empty, e Empty) { p.none = e; *q = p.none; p.b = p.b }
func address(p *T) *Empty { return &p.none }
func element(list []Empty, i int) *Empty { return &list[i] }
func read(p *Last) int8 { return p.a }
func more(p *Half, q *Small) int8 { return p.a + q.b }
func either(p *Empty, n *int, b bool) {
	if b {
		*n = 1
	} else {
		*p = Empty{}
	}
}
`, cgen.NoSanitizer)
	for _, want := range []string{
		"struct main_T {\n    int8_t a;\n    _Alignas(8) int8_t b;\n};",
		"struct main_Last {\n    _Alignas(8) int8_t a;\n};",
		"struct main_Half {\n    _Alignas(2) int8_t a;\n};",
		"struct main_Small {\n    int8_t a;\n    int8_t b;\n};",
		"struct main_Empty {\n    uint8_t none;\n};\n\n", // and no check of a layout that it does not have
	} {
		if !strings.Contains(code, want) {
			t.Errorf("the C does not have\n%s\nin\n%s", want, code)
		}
	}
	if body := bodyOf(t, code, "main_store"); strings.Contains(body, "=") {
		t.Errorf("main_store stores something: %s", body)
	}
	if got, want := bodyOf(t, code, "main_address"), "(main_Empty *)((uint8_t *)p + INT64_C(9)); /* E-11 */"; !strings.HasSuffix(got, want) {
		t.Errorf("main_address ends with %q, want %q", got, want)
	}
	if body := bodyOf(t, code, "main_element"); strings.Contains(body, "+") {
		t.Errorf("main_element moves a pointer to nothing: %s", body)
	}
	if body := bodyOf(t, code, "main_either"); strings.Contains(body, "else") {
		t.Errorf("main_either has a branch without a statement: %s", body)
	}
}

// TestStrictTwice: a question that stands alone behind the same one is not
// asked again, and one that a read of a register is a part of is. A question
// with one answer is not asked at all when it only looks at variables.
// covers: VR-3141
func TestStrictTwice(t *testing.T) {
	code := strictOf(t, `package main

import "unsafe"

func least(x float64) float64 { return min(x, 0) }
func most(x float64) float64  { return max(x, 0) }
func same(x int, n *int)      { if x == 1 { *n = 2 } else { *n = 2 } }
func reads(p, n *int)         { if *p == 1 { *n = 2 } else { *n = 2 } }
func register(p *uint32, n *int) {
	if unsafe.Load(p) == 0 {
		if unsafe.Load(p) == 0 {
			*n = 1
		}
	}
}
func branches(x int, n *int) {
	if x == 1 {
		if x == 1 {
			*n = 1
		} else {
			*n = 2
		}
	}
}
`, cgen.NoSanitizer)
	for _, tt := range []struct {
		function, part string
		times          int
	}{
		{"main_least", "== 0x0p+00", 1},
		{"main_most", "== 0x0p+00", 0},
		{"main_same", "INT64_C(2)", 1},
		{"main_reads", "INT64_C(2)", 2},
		{"main_register", "volatile", 2},
		{"main_branches", "x == INT64_C(1)", 2},
	} {
		if body := bodyOf(t, code, tt.function); strings.Count(body, tt.part) != tt.times {
			t.Errorf("%s has %q not %d times: %s", tt.function, tt.part, tt.times, body)
		}
	}
}

// TestStrictForeign: a function of C has one declaration, under its own name,
// that every use of it fits: pointers to two types are "void *", and one that
// takes any number of arguments is declared so. A local variable does not hide
// the name.
// covers: VR-3137
func TestStrictForeign(t *testing.T) {
	const src = `package main

import "unsafe"

//vare:extern strchr
func one(s *byte, c int32) *byte

//vare:extern strchr
func other(s unsafe.Pointer, c uint32) unsafe.Pointer

//vare:extern fcntl
func flags(fd, what, value int32) int32

//vare:export c_name
func exported(x int32) int32 {
	f(nil)
	return g() + x
}

func f(s *byte) (*byte, unsafe.Pointer) {
	strchr := s
	return one(strchr, 1), other(unsafe.Pointer(s), 2)
}

func g() int32 { return flags(1, 2, 3) }

//vare:extern _setjmp
func save(buf unsafe.Pointer) int32

//vare:export twice_c
func twice(buf unsafe.Pointer, n int32) int32 {
	if save(buf) != 0 {
		return n
	}
	return text("a")
}

//vare:export once_c
func once(n int32) int32 {
	if n != 0 {
		return n
	}
	return text("b")
}

func text(s string) int32 { return int32(len(s)) }
`
	code := strictOf(t, src, cgen.NoSanitizer)
	for want, n := range map[string]int{
		"\nvoid *strchr(void *s, int32_t c);\n": 1,
		"strchr(":                               3,
		" = (uint8_t *)strchr((void *)strchr_, (int32_t)1); /* E-4 */": 1,
		" = strchr((void *)s, vr_s32((uint32_t)2));":                   1, // another type of number
		"\nint32_t fcntl(int32_t fd, int32_t what, ...);\n":            1,
		"\nint32_t c_name(int32_t x); /* exported */\n":                1,
		"__asm__": 0,
	} {
		if got := strings.Count(code, want); got != n {
			t.Errorf("the C has %d times %q, want %d", got, want, n)
		}
	}
	if t.Failed() {
		t.Log(code[strings.Index(code, "/* Functions. */"):])
	}

	// Scalar locals and the strict flow's result and flag survive the jump.
	body := bodyOf(t, code, "twice_c")
	for _, decl := range []string{"vr_ctx *volatile ctx", "int32_t volatile t", "int32_t volatile t_1", "int32_t volatile result", "bool volatile done", "vr_ctx empty"} {
		if !strings.Contains(body, decl+" =") {
			t.Errorf("twice_c is missing %q in %s", decl, body)
		}
	}
	if body := bodyOf(t, code, "once_c"); strings.Contains(body, "volatile") {
		t.Errorf("once_c has a variable that is volatile: %s", body)
	}
	// The checked mode has the same declarations, and says each conversion.
	path := filepath.Join(t.TempDir(), "a.vare")
	if err := os.WriteFile(path, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	checked := generateAs(t, path, false, cgen.Options{StrictC: true, Checked: true}, lower.Options{TypedSlices: true})
	compare(t, "../../testdata/cgen/checked_foreign.c", checked[strings.Index(checked, "/* Functions. */"):])
}

// TestStrictSqrt32: the helper function for the root is right for a float32 too,
// whose root is the one of the float64, rounded: for every one of them from 1 to
// 4, which stand for all, since the root of 4x is twice the one of x.
// covers: VR-1548
func TestStrictSqrt32(t *testing.T) {
	if testing.Short() {
		t.Skip("-short: millions of numbers take a while")
	}
	ccs := needCCs(t)
	dir := t.TempDir()
	src := filepath.Join(dir, "sqrt.c")
	text := "#include <stdbool.h>\n#include <stddef.h>\n#include <stdint.h>\nfloat sqrtf(float x);\n" + cgen.StrictHelpers("vr_sqrt") + `
int main(void) {
    union { uint32_t u; float f; } v = {0x3f800000};
    int32_t wrong = 0;
    while (v.u <= 0x40800000) {
        wrong += (float)vr_sqrt((double)v.f) != sqrtf(v.f);
        v.u++;
    }
    return wrong != 0;
}
`
	if err := os.WriteFile(src, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	program := filepath.Join(dir, "sqrt")
	if out, err := exec.Command(ccs[0], append(cgen.Flags(true), "-O2", "-o", program, src, "-lm")...).CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if err := hosttest.Timed(t, 120, program).Run(); err != nil {
		t.Errorf("the root of a float32 is wrong: %v", err)
	}
}

// TestStrictNever: a function without a result that no way comes back from says
// so, and no other does.
// covers: VR-3142
func TestStrictNever(t *testing.T) {
	code := strictOf(t, `package main

//vare:extern
func abort()

func stop()               { abort() }
func stopLate(x int)      { for i := range x { _ = i }; stop() }
func both(b bool)         { if b { stop() } else { panic("no") } }
func loop(p *int)         { for { *p = *p + 1 } }
func inner(p *int)        { for { for { if *p > 3 { break }; *p = *p + 1 }; *p = 0 } }
func again(n int)         { if n == 0 { stop() }; again(n - 1) }

func result() int         { stop(); return 1 }
func one(b bool)          { if b { stop() } }
func leaves(p *int)       { for { if *p > 3 { break }; *p = *p + 1 } }
func returns(b bool)      { if b { return }; stop() }
func through(f func())    { f() }
func out(p *int) {
outer:
	for { for { if *p > 3 { break outer } } }
}
`, cgen.NoSanitizer)
	for name, never := range map[string]bool{
		"stop": true, "stopLate": true, "both": true, "loop": true, "inner": true,
		"result": false, "one": false, "leaves": false, "returns": false, "through": false, "out": false, "again": false,
	} {
		line := regexp.MustCompile(`(?m)^.*\bmain_` + name + `\(.*;$`).FindString(code)
		if line == "" || strings.Contains(line, "_Noreturn ") != never {
			t.Errorf("%s never returns: want %v, the C declares it as %q", name, never, line)
		}
	}
	if !strings.Contains(code, "\n_Noreturn void abort(void);\n") {
		t.Error("abort is not declared as a function that never returns")
	}
}

// TestStrictPlain: what strict C does not have is taken out in every place where an
// expression stands: the address of what a pointer leads to is the pointer, a value
// without a size is a zero one, and what has no size has the address of what it is a
// part of.
// covers: VR-3140
func TestStrictPlain(t *testing.T) {
	i64 := lower.Int64Type
	empty := &lower.Struct{Name: "main_Empty"}
	tail := &lower.Struct{Name: "main_Tail", Fields: []lower.Field{{Name: "a", Type: lower.Int8Type}, {Name: "none", Type: empty}}}
	head := &lower.Struct{Name: "main_Head", Fields: []lower.Field{{Name: "none", Type: empty}, {Name: "a", Type: lower.Int8Type}}}
	local := func(name string, typ lower.Type) *lower.Local { return &lower.Local{Name: name, Type: typ} }
	ctx, x, v, e, n, i := context(), local("x", &lower.Ptr{Elem: i64}), local("v", i64), local("e", empty), local("n", lower.UintType), local("i", i64)
	list, last, first, to := local("list", &lower.Ptr{Elem: &lower.Array{Len: 3, Elem: empty}}), local("last", &lower.Ptr{Elem: tail}), local("first", &lower.Ptr{Elem: head}), local("to", &lower.Ptr{Elem: empty})
	behind := func(p *lower.Local) lower.Place { return &lower.Deref{Ptr: contents(p)} }
	again := &lower.AddrOf{X: behind(x)} // which is x
	yes := local("yes", lower.BoolType)
	isNil := func(p lower.Expr) lower.Stmt {
		return &lower.Assign{Dst: &lower.LocalRef{Local: yes}, Src: &lower.Binary{Op: lower.Eq, X: p, Y: &lower.Const{Typ: p.Type()}}}
	}
	when := func(v *lower.Local, then ...lower.Stmt) lower.Stmt { return &lower.If{Cond: contents(v), Then: then} }
	set := func(dst lower.Place, src lower.Expr) lower.Stmt { return &lower.Assign{Dst: dst, Src: src} }
	whole := &lower.Func{Symbol: "main_g", Name: "main.g", Result: i64, Params: []*lower.Local{ctx, x, e}}
	hollow := &lower.Func{Symbol: "main_h", Name: "main.h", Result: empty, Params: []*lower.Local{ctx}}
	for _, tt := range []struct {
		name string
		s    lower.Stmt
		want string
	}{
		{"what a call returns", &lower.CallStmt{Dst: &lower.Deref{Ptr: again}, Fn: &lower.FuncAddr{Fn: whole}, Args: []lower.Expr{contents(ctx), again, contents(e)}}, "*x = main_g(ctx, x, (main_Empty){0});"},
		{"nothing that a call returns", &lower.CallStmt{Dst: &lower.LocalRef{Local: e}, Fn: &lower.FuncAddr{Fn: hollow}, Args: []lower.Expr{contents(ctx)}}, "(void)main_h(ctx);"},
		{"an atomic operation", &lower.Atomic{Op: lower.AtomicSwap, Dst: &lower.Deref{Ptr: again}, Addr: again, Args: []lower.Expr{&lower.Load{X: &lower.Deref{Ptr: again}}}}, "*x = atomic_exchange((_Atomic(int64_t) *)x, *x);"},
		{"an atomic store", &lower.Atomic{Op: lower.AtomicStore, Addr: again, Args: []lower.Expr{contents(v)}}, "atomic_store((_Atomic(int64_t) *)x, v);"},
		{"a conversion", set(&lower.LocalRef{Local: n}, &lower.Convert{To: lower.UintType, X: again}), "n = (uint64_t)x;"},
		{"an element without a size", set(&lower.LocalRef{Local: to}, &lower.AddrOf{X: &lower.IndexOf{X: behind(list), Index: contents(i)}}), "to = (main_Empty *)list;"},
		{"a field without a size at the end", set(&lower.LocalRef{Local: to}, &lower.AddrOf{X: &lower.FieldOf{X: behind(last), Index: 1}}), "to = (main_Empty *)((uint8_t *)last + INT64_C(1));"},
		{"the address of a function", isNil(&lower.FuncAddr{Fn: whole}), "yes = false;"},
		{"the address of bytes", isNil(&lower.DataAddr{Data: &lower.Data{Symbol: "text", Bytes: []byte("a")}}), "yes = false;"},
		{"the address of a function as another pointer", isNil(&lower.Convert{To: lower.RawPtr, X: &lower.FuncAddr{Fn: whole}}), "yes = false;"},
		{"another pointer", isNil(&lower.Convert{To: lower.RawPtr, X: contents(x)}), "yes = (void *)x == NULL;"},
		{"a condition of nothing", when(yes, set(&lower.LocalRef{Local: e}, &lower.Zero{Typ: empty})), "if (yes) { }"},
		{"a question that stands twice", when(yes, when(yes, set(behind(x), contents(v)))), "if (yes) { *x = v; }"},
		{"a question that stands twice, with more behind it", when(yes, when(yes, set(behind(x), contents(v))), set(behind(x), contents(i))), "if (yes) { if (yes) { *x = v; } *x = i; }"},
		{"a field without a size at the start", set(&lower.LocalRef{Local: to}, &lower.AddrOf{X: &lower.FieldOf{X: behind(first), Index: 0}}), "to = (main_Empty *)first;"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := &lower.Func{Symbol: "main_f", Name: "main.f", HasBody: true, Params: []*lower.Local{ctx, x, v, e, n, i, list, last, first, to, yes}, Body: []lower.Stmt{tt.s}}
			var out bytes.Buffer
			if err := cgen.Generate(&out, &lower.Program{Types: append(lower.BuiltinStructs(), empty, tail, head), Funcs: []*lower.Func{whole, hollow, f}}, cgen.Options{StrictC: true}); err != nil {
				t.Fatal(err)
			}
			body := regexp.MustCompile(`\(void\)\w+; |/\*.*?\*/ ?`).ReplaceAllString(bodyOf(t, out.String(), "main_f")+" ", "")
			if body = strings.TrimSpace(body); body != tt.want {
				t.Errorf("the statement is\n%s\nwant\n%s", body, tt.want)
			}
		})
	}
}

// TestStrictVariadic: a function of the C library that takes any number of arguments
// is declared with the ones that it always has.
// covers: VR-3137
func TestStrictVariadic(t *testing.T) {
	for name, fixed := range map[string]int{ // from the manual pages
		"open": 2, "openat": 3, "fcntl": 2, "ioctl": 2, "prctl": 1, "syscall": 1, "execl": 2, "execlp": 2, "printf": 1, "fprintf": 2,
		"dprintf": 2, "sprintf": 2, "snprintf": 3, "scanf": 1, "fscanf": 2, "sscanf": 2, "close": 4,
		"sem_open": 2, "shm_open": 2, "mq_open": 2, "semctl": 3, "syslog": 2, "ulimit": 1, "wprintf": 1, "swprintf": 3, "strfmon": 3,
	} {
		f := &lower.Func{Symbol: "main_f", Name: "main.f", Extern: name, Result: lower.Int32Type}
		params := make([]string, 4)
		for i := range params {
			params[i] = fmt.Sprintf("int32_t p%d", i)
			f.Params = append(f.Params, &lower.Local{Name: fmt.Sprintf("p%d", i), Type: lower.Int32Type})
		}
		want := "int32_t " + name + "(" + strings.Join(params[:fixed], ", ") + ", ...);\n"
		if name == "close" {
			want = "int32_t close(" + strings.Join(params, ", ") + ");\n"
		}
		var out bytes.Buffer
		if err := cgen.Generate(&out, &lower.Program{Types: lower.BuiltinStructs(), Funcs: []*lower.Func{f}}, cgen.Options{StrictC: true}); err != nil {
			t.Fatal(err)
		}
		if _, code, _ := strings.Cut(out.String(), "/* Functions. */\n"); !strings.HasPrefix(code, want) {
			t.Errorf("the declaration is %q, want %q", code, want)
		}
	}
}

// TestStrictDeclarations: strict C has one declaration of each function of C, whatever the
// packages say about it, and the calls give and get what that one has.
// covers: VR-3137
func TestStrictDeclarations(t *testing.T) {
	i64, u8, i32 := lower.Int64Type, lower.Uint8Type, lower.Int32Type
	ptr := func(elem lower.Type) lower.Type { return &lower.Ptr{Elem: elem} }
	outside := func(name string, result lower.Type, params ...lower.Type) *lower.Func {
		f := &lower.Func{Symbol: "main_" + name, Name: "main." + name, Extern: name, Result: result}
		for i, typ := range params {
			f.Params = append(f.Params, &lower.Local{Name: string(rune('a' + i)), Type: typ})
		}
		return f
	}
	exported := func(name string, result lower.Type, params ...lower.Type) *lower.Func {
		f := outside(name, result, params...)
		f.Extern, f.Export, f.HasBody = "", name, true
		f.Body = []lower.Stmt{&lower.Return{Value: &lower.Zero{Typ: result}}}
		return f
	}
	uncalled := map[*lower.Func]bool{}
	nobodyCalls := func(f *lower.Func) *lower.Func {
		uncalled[f] = true
		return f
	}
	for _, tt := range []struct {
		name  string
		funcs []*lower.Func
		decls []string // every line with the name, but for the calls
		calls []string
	}{
		{"one", []*lower.Func{outside("near", ptr(i64), ptr(i64), i64)},
			[]string{"int64_t *near(int64_t *a, int64_t b);"},
			[]string{"r0 = near(x0, x1);"}},
		{"two that are the same", []*lower.Func{outside("near", ptr(i64), ptr(i64)), outside("near", ptr(i64), ptr(i64))},
			[]string{"int64_t *near(int64_t *a);"},
			[]string{"r0 = near(x0);", "r1 = near(y0);"}},
		{"pointers to two types", []*lower.Func{outside("near", ptr(i64), ptr(i64), i64), outside("near", ptr(u8), ptr(u8), i64)},
			[]string{"void *near(void *a, int64_t b);"},
			[]string{"r0 = (int64_t *)near((void *)x0, x1); /* E-4 */", "r1 = (uint8_t *)near((void *)y0, y1); /* E-4 */"}},
		{"a number of another size", []*lower.Func{outside("near", i64, i64), outside("near", i32, i32)},
			[]string{"int64_t near(int64_t a);"},
			[]string{"r0 = near(x0);", "r1 = vr_s32((uint32_t)near((int64_t)y0));"}},
		{"a number without a sign", []*lower.Func{outside("near", i64), outside("near", lower.UintType)},
			[]string{"int64_t near(void);"},
			[]string{"r0 = near();", "r1 = (uint64_t)near();"}},
		{"any pointer from the program itself", []*lower.Func{exported("near", ptr(i64)), outside("near", lower.RawPtr)},
			[]string{"int64_t *near(void); /* exported */", "int64_t *near(void) {"},
			[]string{"r0 = near();", "r1 = (void *)near();"}},
		{"more parameters in the second", []*lower.Func{outside("near", i64, i64), outside("near", i64, i64, i32)},
			[]string{"int64_t near(int64_t a, ...);"},
			[]string{"r0 = near(x0);", "r1 = near(y0, y1);"}},
		{"fewer parameters in the second", []*lower.Func{outside("near", i64, i64, i32), outside("near", i64, i64)},
			[]string{"int64_t near(int64_t a, ...);"},
			[]string{"r0 = near(x0, x1);", "r1 = near(y0);"}},
		{"no parameter in the first alone", []*lower.Func{outside("near", i64), outside("near", i64, i64)}, // C11 has no word for it, and the C compiler refuses the second call
			[]string{"int64_t near(void);"},
			[]string{"r0 = near();", "r1 = near(y0);"}},
		{"three", []*lower.Func{outside("near", i64, i64, i32, i32), outside("near", i64, i64, i32), outside("near", i64, i64, i32, i32)},
			[]string{"int64_t near(int64_t a, int32_t b, ...);"},
			[]string{"r0 = near(x0, x1, x2);", "r1 = near(y0, y1);", "r2 = near(z0, z1, z2);"}},
		{"no parameters in the first", []*lower.Func{outside("near", i64), outside("near", i64)},
			[]string{"int64_t near(void);"},
			[]string{"r0 = near();", "r1 = near();"}},
		{"one that nobody calls", []*lower.Func{outside("near", ptr(i64), ptr(i64)), nobodyCalls(outside("near", ptr(u8), ptr(u8)))},
			[]string{"int64_t *near(int64_t *a);"},
			[]string{"r0 = near(x0);"}},
		{"a variadic one with what is fixed", []*lower.Func{outside("open", i32, ptr(u8), i32)},
			[]string{"int32_t open(uint8_t *a, int32_t b, ...);"},
			[]string{"r0 = open(x0, x1);"}},
		{"a variadic one with less", []*lower.Func{outside("open", i32, ptr(u8))},
			[]string{"int32_t open(uint8_t *a);"},
			[]string{"r0 = open(x0);"}},
		{"a variadic one that others give more", []*lower.Func{outside("printf", i32, ptr(u8), i32), outside("printf", i32, ptr(u8), i32, i32)},
			[]string{"int32_t printf(uint8_t *a, ...);"},
			[]string{"r0 = printf(x0, x1);", "r1 = printf(y0, y1, y2);"}},
		{"one that the program has itself", []*lower.Func{exported("near", ptr(i64), ptr(i64)), outside("near", ptr(u8), ptr(u8))},
			[]string{"int64_t *near(int64_t *a); /* exported */", "int64_t *near(int64_t *a) {"},
			[]string{"r0 = near(x0);", "r1 = (uint8_t *)near((int64_t *)y0); /* E-4 */"}},
		{"one that the program has itself, later", []*lower.Func{outside("near", ptr(u8), ptr(u8)), exported("near", ptr(i64), ptr(i64))},
			[]string{"int64_t *near(int64_t *a); /* exported */", "int64_t *near(int64_t *a) {"},
			[]string{"r0 = (uint8_t *)near((int64_t *)x0); /* E-4 */", "r1 = near(y0);"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			caller := &lower.Func{Symbol: "main_g", Name: "main.g", Export: "for_c", HasBody: true}
			for i, f := range tt.funcs {
				if uncalled[f] {
					continue
				}
				var args []lower.Expr
				for k, p := range f.Params {
					l := &lower.Local{Name: fmt.Sprintf("%c%d", 'x'+i, k), Type: p.Type}
					caller.Params = append(caller.Params, l)
					args = append(args, contents(l))
				}
				r := &lower.Local{Name: fmt.Sprintf("r%d", i), Type: f.Result}
				caller.Locals = append(caller.Locals, r)
				caller.Body = append(caller.Body, &lower.CallStmt{Dst: &lower.LocalRef{Local: r}, Fn: &lower.FuncAddr{Fn: f}, Args: args})
			}
			var out bytes.Buffer
			prog := &lower.Program{Types: lower.BuiltinStructs(), Funcs: append(tt.funcs, caller)}
			if err := cgen.Generate(&out, prog, cgen.Options{StrictC: true}); err != nil {
				t.Fatal(err)
			}
			_, code, _ := strings.Cut(out.String(), "/* Functions. */\n")
			var decls, calls []string
			for line := range strings.Lines(code) {
				line = strings.TrimSpace(line)
				name := tt.funcs[0].Extern + tt.funcs[0].Export + "("
				switch {
				case !strings.Contains(line, name):
				case strings.Contains(line, " = "):
					calls = append(calls, line)
				default:
					decls = append(decls, line)
				}
			}
			if !slices.Equal(decls, tt.decls) {
				t.Errorf("declared as\n%s\nwant\n%s", strings.Join(decls, "\n"), strings.Join(tt.decls, "\n"))
			}
			if !slices.Equal(calls, tt.calls) {
				t.Errorf("called as\n%s\nwant\n%s\nin\n%s", strings.Join(calls, "\n"), strings.Join(tt.calls, "\n"), code)
			}
		})
	}
}

// TestStrictDeclaredInParts: when a program is written as two files, the one that
// does not have a function for C declares it as it is called there.
// covers: VR-3137
func TestStrictDeclaredInParts(t *testing.T) {
	near := &lower.Func{Symbol: "main_near", Name: "main.near", Export: "near", HasBody: true, Params: []*lower.Local{{Name: "a", Type: lower.Int64Type}}, Body: []lower.Stmt{&lower.Return{}}}
	other := &lower.Func{Symbol: "sha_near", Name: "crypto/sha.near", Extern: "near", Params: near.Params}
	block := &lower.Func{Symbol: "sha_block", Name: "crypto/sha.block", HasBody: true, Params: []*lower.Local{context()}, Body: []lower.Stmt{
		&lower.CallStmt{Fn: &lower.FuncAddr{Fn: other}, Args: []lower.Expr{number(1)}}, &lower.Return{}}}
	call := &lower.Func{Symbol: "main_call", Name: "main.call", Export: "for_c", HasBody: true, Body: []lower.Stmt{
		&lower.CallStmt{Fn: &lower.FuncAddr{Fn: block}, Args: []lower.Expr{&lower.Zero{Typ: lower.ContextPtr}}}, &lower.Return{}}}
	for part, want := range map[cgen.Part]string{cgen.Main: "\nvoid near(int64_t a); /* exported */\n", cgen.Crypto: "\nvoid near(int64_t a);\n"} {
		var out bytes.Buffer
		if err := cgen.Generate(&out, &lower.Program{Types: lower.BuiltinStructs(), Funcs: []*lower.Func{near, other, block, call}}, cgen.Options{StrictC: true, Part: part}); err != nil {
			t.Fatal(err)
		}
		if n := strings.Count(out.String(), want); n != 1 {
			t.Errorf("part %d has %d times %q:\n%s", part, n, want, out.String()[strings.Index(out.String(), "/* Functions. */"):])
		}
	}
}
