package cgen_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/cgen"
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

func store(p *T, q *Empty, e Empty) { p.none = e; *q = p.none; p.b = p.b }
func address(p *T) *Empty { return &p.none }
func element(list []Empty, i int) *Empty { return &list[i] }
func read(p *Last) int8 { return p.a }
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

// TestStrictForeign: a function of C has one declaration, under its own name,
// that every use of it fits: pointers to two types are "void *", and one that
// takes any number of arguments is declared so. A local variable does not hide
// the name.
func TestStrictForeign(t *testing.T) {
	code := strictOf(t, `package main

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
`, cgen.NoSanitizer)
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
}

// TestStrictSqrt32: the helper function for the root is right for a float32 too,
// whose root is the one of the float64, rounded: for every one of them from 1 to
// 4, which stand for all, since the root of 4x is twice the one of x.
func TestStrictSqrt32(t *testing.T) {
	needCCs(t)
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
	if out, err := exec.Command("gcc", append(cgen.Flags(true), "-O2", "-o", program, src, "-lm")...).CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if err := exec.Command("timeout", "-k", "5", "120", program).Run(); err != nil {
		t.Errorf("the root of a float32 is wrong: %v", err)
	}
}
