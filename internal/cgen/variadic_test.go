package cgen_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/cgen"
	"github.com/rm4n0s/varemara/internal/lower"
)

// variadicSource calls functions of C with a "...": one that C defines (sum),
// whose arguments show a wrong place, more of them than there are registers,
// and snprintf, which two declarations name with other types behind the "...".
const variadicSource = `package main

import "unsafe"

type Word uint32

//vare:extern
//vare:variadic 1
func sum(kinds *byte, a int32, b int64, c float64, d *int64, e Word, f, g, h, i, j int64, k, l, m, n, o, p, q, r float64) float64

//vare:extern sum
//vare:variadic 1
func none(kinds *byte) float64

//vare:extern snprintf
//vare:variadic 3
func number(buf *byte, n uintptr, format *byte, x int64) int32

//vare:extern snprintf
//vare:variadic 3
func float(buf unsafe.Pointer, n uintptr, format *byte, x float64, s *byte) int32

//vare:export run
func run(kinds, empty, long, both, buf *byte, x int64, small int32) float64 {
	number(buf, 32, long, x)
	float(unsafe.Pointer(unsafe.Add(unsafe.Pointer(buf), 32)), 32, both, 2.5, long)
	f := sum
	first := f(kinds, small-1, x, 0.5, &x, 4000000000, 1, 2, 3, 4, 5, 1, 2, 3, 4, 5, 6, 7, 8)
	return first + sum(kinds, 1, 2, 3, &x, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18) + none(empty)
}
`

// variadicMain is the C beside it. sum adds up what stands behind its "...": an
// int, an int64_t, a double, what a pointer leads to and an unsigned int.
const variadicMain = `#include <stdarg.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
double sum(uint8_t *kinds, ...);
_Noreturn void vr_panic(void);
_Noreturn void vr_panic(void) { abort(); } /* the runtime, which is not here */
double run(uint8_t *kinds, uint8_t *empty, uint8_t *both, uint8_t *s, uint8_t *buf, int64_t x, int32_t small);
double sum(uint8_t *kinds, ...) {
    va_list list;
    double all = 0;
    va_start(list, kinds);
    for (; *kinds != 0; kinds++) {
        switch (*kinds) {
        case 'i': all += va_arg(list, int); break;
        case 'l': all += (double)va_arg(list, int64_t); break;
        case 'd': all += va_arg(list, double); break;
        case 'p': all += (double)*va_arg(list, int64_t *); break;
        default: all += va_arg(list, unsigned);
        }
    }
    va_end(list);
    return all;
}
int main(void) {
    char buf[64] = "";
    double got = run((uint8_t *)"ildpullllldddddddd", (uint8_t *)"", (uint8_t *)"%lld", (uint8_t *)"%.2f %s", (uint8_t *)buf, -5000000000, -6);
    printf("%.1f|%s|%s\n", got, buf, buf + 32);
    return 0;
}
`

// TestVariadicPrototype: a function with //vare:variadic is declared with the
// "..." of C behind its first parameters, in both kinds of C; what a call
// gives there has its type written out in the plain one, since no prototype
// converts it. A function without the directive is declared as it stands.
// covers: VR-0056
func TestVariadicPrototype(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.vare")
	src := variadicSource + `
//vare:extern
func abs(x int32) int32

//vare:export other
func other(x int32) int32 { return abs(x) }
`
	if err := os.WriteFile(path, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		strict bool
		want   []string
	}{
		{false, []string{
			"\ndouble main_sum(uint8_t *kinds, ...) __asm__(\"sum\");\n",
			"\ndouble main_none(uint8_t *kinds, ...) __asm__(\"sum\");\n",
			"\nint32_t main_number(uint8_t *buf, uint64_t n, uint8_t *format, ...) __asm__(\"snprintf\");\n",
			"\nint32_t main_float(void *buf, uint64_t n, uint8_t *format, ...) __asm__(\"snprintf\");\n",
			"\nint32_t main_abs(int32_t x) __asm__(\"abs\");\n",
			"main_number(buf, UINT64_C(32), long_, (int64_t)(x));",
		}},
		{true, []string{
			"\ndouble sum(uint8_t *kinds, ...);\n",
			"\nint32_t snprintf(void *buf, uint64_t n, uint8_t *format, ...);\n",
			"\nint32_t abs(int32_t x);\n",
		}},
	} {
		code := generate(t, path, false, tt.strict)
		for _, want := range tt.want {
			if strings.Count(code, want) != 1 {
				t.Errorf("strict %v: the C has %d times %q, want 1", tt.strict, strings.Count(code, want), want)
			}
		}
		if t.Failed() {
			t.Log(code[strings.Index(code, "/* Functions. */"):])
		}
	}
}

// TestVariadicCalls builds variadicSource with C that reads the arguments, and
// runs it: they are where C looks for them, also on a system that has them
// elsewhere than the arguments of other functions (Apple's arm64).
// covers: VR-0056
func TestVariadicCalls(t *testing.T) {
	needCCs(t)
	const want = "-10999999788.5|-5000000000|2.50 %lld\n"
	for _, strict := range []bool{false, true} {
		dir := t.TempDir()
		source, piece, main := filepath.Join(dir, "a.vare"), filepath.Join(dir, "a.c"), filepath.Join(dir, "main.c")
		if err := os.WriteFile(source, []byte(variadicSource), 0o600); err != nil {
			t.Fatal(err)
		}
		code := generateAs(t, source, false, cgen.Options{StrictC: strict}, lower.Options{TypedSlices: strict, NoBoundsCheck: true})
		if runtime.GOOS == "darwin" {
			// The names of C have a "_" in front in the files of this system,
			// which the backend does not know yet (step 50.2).
			code = strings.ReplaceAll(code, `__asm__("`, `__asm__("_`)
		}
		for file, text := range map[string]string{piece: code, main: variadicMain} {
			if err := os.WriteFile(file, []byte(text), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		for _, cc := range []string{"gcc", "clang"} {
			for _, level := range []string{"-O0", "-O2"} {
				object, program := filepath.Join(dir, "a.o"), filepath.Join(dir, "a")
				if out, err := exec.Command(cc, append(cgen.Flags(strict), level, "-c", "-o", object, piece)...).CombinedOutput(); err != nil {
					t.Fatalf("strict %v, %s %s: %v\n%s\n%s", strict, cc, level, err, out, code[strings.Index(code, "/* Functions. */"):])
				}
				if out, err := exec.Command(cc, "-std=c11", level, "-o", program, main, object).CombinedOutput(); err != nil {
					t.Fatalf("strict %v, %s %s: %v\n%s", strict, cc, level, err, out)
				}
				out, err := exec.Command("timeout", "-k", "5", "20", program).CombinedOutput()
				if err != nil || string(out) != want {
					t.Errorf("strict %v, %s %s: %v, %q, want %q", strict, cc, level, err, out, want)
				}
			}
		}
	}
}
