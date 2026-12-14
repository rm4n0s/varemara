package lower_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/types"
)

// lowerDiags checks and lowers the one file src, which the checker must
// accept, and returns the diagnostics of the lowering.
func lowerDiags(t *testing.T, src string) []string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "a.vare")
	if err := os.WriteFile(path, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	set := source.NewSet()
	var diags source.Diagnostics
	files, err := build.ParsePackage(path, set, &diags)
	if err != nil {
		t.Fatal(err)
	}
	var res *types.Result
	if diags.Len() == 0 {
		res = types.Check(files, set, &diags)
	}
	if diags.Len() != 0 {
		t.Fatalf("the checker has diagnostics for the test program")
	}
	if _, err := lower.Lower([]lower.Package{{Path: res.Pkg.Name(), Result: res}}, set, &diags, lower.Options{}); err != nil {
		t.Fatal(err)
	}
	diags.Sort(set)
	var out strings.Builder
	if err := diags.Print(&out, set); err != nil {
		t.Fatal(err)
	}
	if out.Len() == 0 {
		return nil
	}
	return strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
}

// TestComplexNotYet checks that a program that uses a complex number at run
// time gets a diagnostic that says so, with a place, and no crash: the
// lowering of complex numbers is step 39.2 (SPEC §24.5).
func TestComplexNotYet(t *testing.T) {
	tests := []struct {
		name string
		src  string
	}{
		{"a variable", "package main\nfunc main() { var z complex128; _ = z }\n"},
		{"a literal", "package main\nfunc main() { z := 2i; _ = z }\n"},
		{"a complex64 parameter", "package main\nfunc f(z complex64) {}\nfunc main() { f(1) }\n"},
		{"the real part", "package main\nfunc f(z complex128) float64 { return real(z) }\nfunc main() { _ = f(1) }\n"},
		{"the imaginary part", "package main\nfunc f(z complex64) float32 { return imag(z) }\nfunc main() { _ = f(1) }\n"},
		{"the builtin complex", "package main\nfunc f(a, b float64) float64 { z := complex(a, b); return real(z) }\nfunc main() { _ = f(1, 2) }\n"},
		{"arithmetic", "package main\nfunc f(a, b complex128) complex128 { return a*b + a/b - a }\nfunc main() { _ = f(1, 2) }\n"},
		{"a comparison", "package main\nfunc f(a, b complex128) bool { return a == b }\nfunc main() { _ = f(1, 2) }\n"},
		{"a conversion", "package main\nfunc f(a complex64) complex128 { return complex128(a) }\nfunc main() { _ = f(1) }\n"},
		{"a struct field", "package main\ntype T struct { z complex128 }\nfunc main() { var t T; _ = t }\n"},
		{"an array", "package main\nfunc main() { var a [2]complex64; _ = a }\n"},
		{"a map key", "package main\nfunc main() { m := map[complex128]int{}; _ = m }\n"},
		{"an interface", "package main\nfunc main() { var a any = 1i; _ = a }\n"},
		{"a constant that is used", "package main\nconst c = 1 + 2i\nfunc main() { var z complex128 = c; _ = z }\n"},
		{"print", "package main\nfunc main() { print(1i) }\n"},
		{"a result", "package main\nfunc f() complex128 { return 1 }\nfunc main() { f() }\n"},
		{"a package variable", "package main\nvar z complex64\nfunc main() { _ = z }\n"},
		{"an increment", "package main\nfunc main() { var z complex128; z++ }\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			diags := lowerDiags(t, tt.src)
			if len(diags) == 0 {
				t.Fatalf("no diagnostic")
			}
			for _, d := range diags {
				if !strings.Contains(d, "a.vare:") || !strings.Contains(d, "complex numbers are not built yet (step 39.2)") {
					t.Errorf("diagnostic %q does not say that complex numbers are not built yet, with a place", d)
				}
			}
		})
	}
}

// TestComplexConstantsOnly checks that complex constants that never reach
// the program are no problem for the lowering: the program works with
// their float parts.
func TestComplexConstantsOnly(t *testing.T) {
	tests := []struct {
		name string
		src  string
	}{
		{"parts of a constant", "package main\nconst c = 1 + 2i\nfunc main() { var x, y float64 = real(c), imag(c); _, _ = x, y }\n"},
		{"complex of constants", "package main\nfunc main() { var x float32 = real(complex(1, 2) * 1i); _ = x }\n"},
		{"an integer from a complex constant", "package main\nfunc main() { var i int = 2 + 0i; _ = i }\n"},
		{"a typed complex constant", "package main\nconst c complex64 = 3i\nfunc main() { var x float32 = imag(c); _ = x }\n"},
		{"a comparison of constants", "package main\nfunc main() { var b bool = 1i == 1i; _ = b }\n"},
		{"unused constants", "package main\nconst c = 1i\nconst d complex128 = c * c\nfunc main() {}\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if diags := lowerDiags(t, tt.src); len(diags) != 0 {
				t.Errorf("diagnostics:\n%s", strings.Join(diags, "\n"))
			}
		})
	}
}
