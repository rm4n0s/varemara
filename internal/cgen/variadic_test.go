package cgen_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/cgen"
	"github.com/rm4n0s/varemara/internal/hosttest"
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
// "..." of C behind its first parameters, in every kind of C; what a call
// gives there has its type written out in the plain one, since no prototype
// converts it, and so has a nil in all of them, since NULL may be a 0 in C, which is
// no pointer there. A function without the directive is declared as it stands, but in
// strict C for one that is known to have a "...".
// covers: VR-0056
func TestVariadicPrototype(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.vare")
	src := variadicSource + `
//vare:extern
func abs(x int32) int32

//vare:extern
func dprintf(fd int32, format *byte, x int32) int32

//vare:extern
//vare:variadic 2
func execl(path, arg *byte, end *byte) int32

//vare:export other
func other(x int32) int32 { return abs(x) + dprintf(x, nil, x) + execl(nil, nil, nil) }
`
	if err := os.WriteFile(path, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	strict := []string{
		"\ndouble sum(uint8_t *kinds, ...);\n",
		"\nint32_t snprintf(void *buf, uint64_t n, uint8_t *format, ...);\n",
		"\nint32_t abs(int32_t x);\n",
		"\nint32_t dprintf(int32_t fd, uint8_t *format, ...);\n",
	}
	for _, tt := range []struct {
		strict, checked bool
		want            []string
	}{
		{false, false, []string{
			"\ndouble main_sum(uint8_t *kinds, ...) __asm__(\"sum\");\n",
			"\ndouble main_none(uint8_t *kinds, ...) __asm__(\"sum\");\n",
			"\nint32_t main_number(uint8_t *buf, uint64_t n, uint8_t *format, ...) __asm__(\"snprintf\");\n",
			"\nint32_t main_float(void *buf, uint64_t n, uint8_t *format, ...) __asm__(\"snprintf\");\n",
			"\nint32_t main_abs(int32_t x) __asm__(\"abs\");\n",
			"\nint32_t main_dprintf(int32_t fd, uint8_t *format, int32_t x) __asm__(\"dprintf\");\n",
			"main_number(buf, UINT64_C(32), long_, (int64_t)(x));",
			"main_execl(NULL, NULL, (uint8_t *)(NULL));",
		}},
		{true, false, append(slices.Clone(strict), " execl(NULL, NULL, (uint8_t *)(NULL));")},
		{true, true, append(slices.Clone(strict), " execl(NULL, NULL, (uint8_t *)NULL);")},
	} {
		code := generateAs(t, path, false, cgen.Options{StrictC: tt.strict, Checked: tt.checked}, lower.Options{TypedSlices: tt.strict, NoSIMD: tt.checked})
		for _, want := range tt.want {
			if strings.Count(code, want) != 1 {
				t.Errorf("strict %v, checked %v: the C has %d times %q, want 1", tt.strict, tt.checked, strings.Count(code, want), want)
			}
		}
		if t.Failed() {
			t.Log(code[strings.Index(code, "/* Functions. */"):])
		}
	}
}

// TestVariadicCalls builds variadicSource with C that reads the arguments, and
// runs it: they are where C looks for them, also on a system that has them
// elsewhere than the arguments of other functions (Apple's arm64). A Mac with
// Apple's translator runs it for its Intel processors too.
// covers: VR-0056
func TestVariadicCalls(t *testing.T) {
	kinds := [][]string{{"-O0"}, {"-O2"}}
	if runsIntel(t) {
		kinds = append(kinds, []string{"-O0", "-arch", "x86_64"}, []string{"-O2", "-arch", "x86_64"})
	}
	runWithC(t, variadicSource, variadicMain, kinds, "-10999999788.5|-5000000000|2.50 %lld\n")
}

// deferredSource calls snprintf in the ways that keep the arguments or the
// function until later: a defer, a defer in a loop, a field of a struct, and a
// function literal that captures what it passes. Constants without a type stand
// behind the "..." as an int64 and a float64.
const deferredSource = `package main

import "unsafe"

//vare:extern snprintf
//vare:variadic 3
func put(buf *byte, n uintptr, format *byte, a int32, b int64, c float64, s unsafe.Pointer) int32

type holder struct {
	put func(buf *byte, n uintptr, format *byte, a int32, b int64, c float64, s unsafe.Pointer) int32
}

func line(buf *byte, i int) *byte { return (*byte)(unsafe.Add(unsafe.Pointer(buf), 64*i)) }

//vare:export run
func run(buf, format, s *byte, k int32) {
	defer put(buf, 64, format, k, 7, 3, unsafe.Pointer(s))
	for i := range 2 {
		defer put(line(buf, i+1), 64, format, k+int32(i), int64(k)*1000000000, float64(k)/4, unsafe.Pointer(s))
	}
	h := holder{put}
	h.put(line(buf, 3), 64, format, 3, -5000000000, 0.5, unsafe.Pointer(s))
	func() { put(line(buf, 4), 64, format, k-7, -1, 1, unsafe.Pointer(s)) }()
	k = 100 // the calls that wait have the value of before
}
`

// deferredMain is the C beside it.
const deferredMain = `#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
_Noreturn void vr_panic(void);
_Noreturn void vr_panic(void) { abort(); } /* the runtime, which is not here */
void run(uint8_t *buf, uint8_t *format, uint8_t *s, int32_t k);
int main(void) {
    static char buf[5 * 64];
    run((uint8_t *)buf, (uint8_t *)"%d %lld %.2f %s", (uint8_t *)"w", 6);
    for (int i = 0; i < 5; i++) {
        printf("%s\n", buf + 64 * i);
    }
    return 0;
}
`

// TestVariadicLater: a call of a function of C with a "..." that is deferred,
// or made through a function value, passes what is behind the "..." where C
// looks for it, as a call that stands alone does (TestVariadicCalls).
// covers: VR-0056
func TestVariadicLater(t *testing.T) {
	kinds := [][]string{{"-O0"}, {"-O2"}}
	if runsIntel(t) {
		kinds = append(kinds, []string{"-O0", "-arch", "x86_64"}, []string{"-O2", "-arch", "x86_64"})
	}
	runWithC(t, deferredSource, deferredMain, kinds, "6 7 3.00 w\n6 6000000000 1.50 w\n7 6000000000 1.50 w\n3 -5000000000 0.50 w\n-1 -1 1.00 w\n")
}

// runsIntel reports whether this is a Mac with Apple's processor that runs
// programs for the one of Intel too.
func runsIntel(t *testing.T) bool {
	t.Helper()
	if runtime.GOOS != "darwin" || runtime.GOARCH != "arm64" {
		return false
	}
	why := hosttest.NoIntel(t)
	if why != "" {
		t.Logf("not run for x86-64: %s", why)
	}
	return why == ""
}

// runWithC writes the C of a file of Varemara in the three ways, builds each
// with a file of C that has the function main, with every C compiler and with
// each of the kinds of flags, and compares what the program prints.
func runWithC(t *testing.T, vare, mainC string, kinds [][]string, want string) {
	t.Helper()
	ccs := needCCs(t)
	opts := cgen.Options{SymbolPrefix: hostPrefix()}
	for _, mode := range []string{"plain", "strict", "checked"} {
		strict := mode != "plain"
		opts.StrictC, opts.Checked = strict, mode == "checked"
		flags := cgen.Flags(strict)
		if opts.Checked {
			flags = append(flags, cgen.CheckedWarnings()...)
		}
		dir := t.TempDir()
		source, piece, main := filepath.Join(dir, "a.vare"), filepath.Join(dir, "a.c"), filepath.Join(dir, "main.c")
		if err := os.WriteFile(source, []byte(vare), 0o600); err != nil {
			t.Fatal(err)
		}
		code := generateAs(t, source, false, opts, lower.Options{TypedSlices: strict, NoSIMD: opts.Checked, NoBoundsCheck: true})
		for file, text := range map[string]string{piece: code, main: mainC} {
			if err := os.WriteFile(file, []byte(text), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		for _, cc := range ccs {
			for _, kind := range kinds {
				object, program := filepath.Join(dir, "a.o"), filepath.Join(dir, "a")
				if out, err := exec.Command(cc, append(append(slices.Clone(flags), kind...), "-c", "-o", object, piece)...).CombinedOutput(); err != nil {
					t.Fatalf("%s, %s %s: %v\n%s\n%s", mode, cc, kind, err, out, code[strings.Index(code, "/* Functions. */"):])
				}
				if out, err := exec.Command(cc, append([]string{"-std=c11", "-o", program, main, object}, kind...)...).CombinedOutput(); err != nil {
					t.Fatalf("%s, %s %s: %v\n%s", mode, cc, kind, err, out)
				}
				out, err := hosttest.Timed(t, 20, program).CombinedOutput()
				if err != nil || string(out) != want {
					t.Errorf("%s, %s %s: %v, %q, want %q", mode, cc, kind, err, out, want)
				}
			}
		}
	}
}

// TestSymbolPrefix: the names that the C gives to the linker itself have in
// front of them what the object files of the system have there; the names that
// the C compiler makes of C's own have nothing, and strict C has no others.
func TestSymbolPrefix(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.vare")
	const src = `package main

//vare:extern labs
func abs(x int64) int64

//vare:export twice
func double(x int64) int64 { return abs(x) + abs(x) }
`
	if err := os.WriteFile(path, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, prefix := range []string{"", "_"} {
		code := generateAs(t, path, false, cgen.Options{SymbolPrefix: prefix}, lower.Options{})
		for _, want := range []string{
			"int64_t main_abs(int64_t x) __asm__(\"" + prefix + "labs\");\n",
			"int64_t main_double(int64_t x) __asm__(\"" + prefix + "twice\");\n",
		} {
			if !strings.Contains(code, want) {
				t.Errorf("the prefix %q: no %q in\n%s", prefix, want, code)
			}
		}
		strict := generateAs(t, path, false, cgen.Options{SymbolPrefix: prefix, StrictC: true}, lower.Options{TypedSlices: true})
		if !strings.Contains(strict, "\nint64_t labs(int64_t x);\n") || strings.Contains(strict, "__asm__") {
			t.Errorf("the prefix %q: strict C has another name than labs in\n%s", prefix, strict)
		}

		// A variable of C; and more names of the address of a variable, and of
		// the address behind it.
		data := &lower.Global{Symbol: "data", Type: lower.Int64Type, Names: []string{"start"}, EndNames: []string{"stop"}}
		limit := &lower.Global{Symbol: "limit", Extern: "limit", Type: lower.Int64Type}
		var out strings.Builder
		if err := cgen.Generate(&out, &lower.Program{Globals: []*lower.Global{data, limit}}, cgen.Options{SymbolPrefix: prefix}); err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{
			`extern int64_t limit __asm__("%limit");`,
			`__asm__(".globl %start\012\011.set %start, %data");`,
			`__asm__(".globl %stop\012\011.set %stop, %data + 8");`,
		} {
			want = strings.ReplaceAll(want, "%", prefix)
			if !strings.Contains(out.String(), want) {
				t.Errorf("the prefix %q: no %q in\n%s", prefix, want, out.String())
			}
		}
	}
}
