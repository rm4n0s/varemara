package lower_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/source"
)

// dumpOf lowers the one package src, a piece without a runtime, and returns
// its lowered form as the dump writes it.
func dumpOf(t *testing.T, src string) string {
	t.Helper()
	set := source.NewSet()
	res := checkPackage(t, set, "p.vare", src)
	var diags source.Diagnostics
	prog, err := lower.Lower([]lower.Package{{Path: "p", Result: res}}, set, &diags, lower.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if diags.Len() != 0 {
		t.Fatalf("the lowering has %d diagnostics", diags.Len())
	}
	var out bytes.Buffer
	if err := lower.Dump(&out, prog); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

// TestComplexLowering checks what a complex number is in the lowered form
// (SPEC §24.5, §21): a struct of two floats, with the operations that Go's
// compiler makes for them. A complex64 multiplies in float64 and narrows,
// and divides through the function of the runtime for complex128.
func TestComplexLowering(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want []string // each must be in the function f
		not  []string // none may be
	}{
		{"complex128 +", "func f(a, b complex128) complex128 { return a + b }",
			[]string{"z.re = (a.re + b.re)", "z.im = (a.im + b.im)"}, []string{"convert"}},
		{"complex64 -", "func f(a, b complex64) complex64 { return a - b }",
			[]string{"z.re = (a.re - b.re)", "z.im = (a.im - b.im)"}, []string{"float64"}},
		{"complex128 *", "func f(a, b complex128) complex128 { return a * b }",
			[]string{"z.re = ((a.re * b.re) - (a.im * b.im))", "z.im = ((a.re * b.im) + (a.im * b.re))"}, []string{"convert"}},
		{"complex64 * in float64", "func f(a, b complex64) complex64 { return a * b }",
			[]string{
				"z.re = convert(float32, ((convert(float64, a.re) * convert(float64, b.re)) - (convert(float64, a.im) * convert(float64, b.im))))",
				"z.im = convert(float32, ((convert(float64, a.re) * convert(float64, b.im)) + (convert(float64, a.im) * convert(float64, b.re))))",
			}, nil},
		{"complex128 /", "func f(a, b complex128) complex128 { return a / b }",
			[]string{"= call runtime_complex128div(ctx, a, b)"}, nil},
		{"complex64 / through complex128", "func f(a, b complex64) complex64 { return a / b }",
			[]string{
				"z.re = convert(float64, a.re)", "z_1.im = convert(float64, b.im)",
				"call runtime_complex128div(ctx, z, z_1)", "z_2.re = convert(float32, t.re)",
			}, nil},
		{"==", "func f(a, b complex64) bool { return a == b }",
			[]string{"return ((a.re == b.re) & (a.im == b.im))"}, nil},
		{"!=", "func f(a, b complex128) bool { return a != b }",
			[]string{"return !((a.re == b.re) & (a.im == b.im))"}, nil},
		{"negation", "func f(a complex128) complex128 { return -a }",
			[]string{"z.re = -a.re", "z.im = -a.im"}, nil},
		{"conversions", "func f(a complex64) complex128 { return complex128(a) }",
			[]string{"z.re = convert(float64, a.re)", "z.im = convert(float64, a.im)"}, nil},
		{"complex", "func f(x, y float32) complex64 { return complex(x, y) }",
			[]string{"z.re = x", "z.im = y"}, nil},
		{"complex of a call with two results", "func two() (float64, float64) { return 1, 2 }\nfunc f() complex128 { return complex(two()) }",
			[]string{"call p_two(ctx, &t, &t_1)", "z.re = t", "z.im = t_1"}, nil},
		{"complex64 of a call with two results", "func two() (float32, float32) { return 1, 2 }\nfunc f() complex64 { return complex(two()) }",
			[]string{"call p_two(ctx, &t, &t_1)", "z.re = t", "z.im = t_1"}, []string{"float64"}},
		{"real and imag", "func f(a complex128) (float64, float64) { return real(a), imag(a) }",
			[]string{"a.re", "a.im"}, nil},
		{"a constant", "func f() complex64 { return 0.5 + 1.5i }",
			[]string{"z.re = 0.5", "z.im = 1.5"}, nil},
		{"the zero constant", "func f() complex128 { return 0 }",
			[]string{"return zero(Complex128)"}, nil},
		{"a constant of the size of the parts", "func f() complex64 { return 0.1 + 0.2i }",
			[]string{"z.re = 0.1:float32", "z.im = 0.2:float32"}, nil},
		{"++ adds 1 + 0i", "func f(a *complex128) { *a++ }",
			[]string{"z.re = 1.0", "z.im = 0.0", "z_1.im = (t.im + z.im)"}, nil},
		{"+= and a struct field", "type T struct{ z complex64 }\nfunc f(t *T, d complex64) { t.z += d }",
			[]string{"(t_1.im + d.im)"}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := dumpOf(t, "package p\n\n"+tt.src+"\n")
			i := strings.Index(got, "func p_f(")
			if i < 0 {
				t.Fatalf("no function p_f in:\n%s", got)
			}
			fn := got[i:]
			if j := strings.Index(fn, "\n}\n"); j >= 0 {
				fn = fn[:j]
			}
			for _, want := range tt.want {
				if !strings.Contains(fn, want) {
					t.Errorf("the function has no %q:\n%s", want, fn)
				}
			}
			for _, not := range tt.not {
				if strings.Contains(fn, not) {
					t.Errorf("the function has %q:\n%s", not, fn)
				}
			}
		})
	}
}

// TestComplexTypes checks the two structs: a program has the one that it
// uses, once, before the struct that has one in a field, and two fields of
// two floats of the size of the type.
func TestComplexTypes(t *testing.T) {
	got := dumpOf(t, "package p\n\ntype T struct {\n\tn int\n\tz complex64\n}\n\nvar v T\nvar w [2]complex64\n")
	if n := strings.Count(got, "type Complex64 struct {\n\tre float32\n\tim float32\n}\n"); n != 1 {
		t.Errorf("the program has the struct Complex64 %d times, want once:\n%s", n, got)
	}
	if strings.Contains(got, "type Complex128") {
		t.Errorf("the program has a struct for complex128 that it does not use:\n%s", got)
	}
	if strings.Index(got, "type Complex64") > strings.Index(got, "type p_T") {
		t.Errorf("the struct Complex64 stands after the struct that has one:\n%s", got)
	}
	// The layout is the one of two floats (SPEC §21).
	for _, tt := range []struct {
		t           lower.Type
		size, align int64
	}{{lower.Complex64Type, 8, 4}, {lower.Complex128Type, 16, 8}} {
		if got := lower.Sizeof(tt.t); got != tt.size {
			t.Errorf("Sizeof(%s) = %d, want %d", tt.t, got, tt.size)
		}
		if got := lower.Alignof(tt.t); got != tt.align {
			t.Errorf("Alignof(%s) = %d, want %d", tt.t, got, tt.align)
		}
	}
}

// TestComplexHash checks the function Hash of a complex key: the real part
// and the imaginary part, each as a float, combined as the fields of a
// struct are.
func TestComplexHash(t *testing.T) {
	got := dumpOf(t, "package p\n\nfunc f() any {\n\tm := map[complex64]int{}\n\tm[1] = 2\n\treturn m\n}\n")
	i := strings.Index(got, "func type_1_hash(")
	if i < 0 {
		t.Fatalf("no function Hash of complex64 in:\n%s", got)
	}
	fn := got[i:]
	if j := strings.Index(fn, "\n}\n"); j >= 0 {
		fn = fn[:j]
	}
	if !strings.Contains(got, "8:uint64, 4:uint64, 29:uint8") {
		t.Errorf("the description of complex64 has not the size 8, the alignment 4 and the kind 29:\n%s", got)
	}
	for _, want := range []string{"runtime_hashFloat(ctx, convert(float64, (*convert(*Complex64, p)).re))", "runtime_hashFloat(ctx, convert(float64, (*convert(*Complex64, p)).im))"} {
		if !strings.Contains(fn, want) {
			t.Errorf("the function Hash has no %q:\n%s", want, fn)
		}
	}
	if strings.Count(fn, "= call runtime_hashFloat") != 2 || strings.Count(fn, "= call runtime_hashCombine") != 2 {
		t.Errorf("the function Hash does not hash two floats and combine twice:\n%s", fn)
	}
}
