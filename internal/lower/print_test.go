package lower_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/source"
)

// TestFloatPrinter checks the lowering of a float that print or println
// writes (SPEC §4.4): a call of strconv.printFloat of the package
// internal/strconv with the float as a float64 and the bits of its type,
// which a piece without that package has without a body; a package
// whose function has another signature is an error of the compiler, and so is a program with a runtime and without the function.
// covers: VR-1587
func TestFloatPrinter(t *testing.T) {
	const src = "package p\n\ntype Celsius float32\n\nfunc show(x float32, y float64, c Celsius) {\n\tprintln(x, y, c, 0.5)\n}\n"
	// A program: with a runtime, only what main reaches is lowered.
	const program = "package main\n\nfunc show(x float32, y float64) {\n\tprintln(x, y)\n}\n\nfunc main() { show(1, 2) }\n"
	type pkg struct{ path, src string }
	lowered := func(t *testing.T, last pkg, more ...pkg) (string, error) {
		t.Helper()
		set := source.NewSet()
		var pkgs []lower.Package
		for _, m := range append(more, last) {
			pkgs = append(pkgs, lower.Package{Path: m.path, Result: checkPackage(t, set, strings.ReplaceAll(m.path, "/", "_")+".vare", m.src)})
		}
		var diags source.Diagnostics
		prog, err := lower.Lower(pkgs, set, &diags, lower.Options{})
		if err != nil {
			return "", err
		}
		if diags.Len() != 0 {
			t.Fatalf("the lowering has %d diagnostics", diags.Len())
		}
		var out bytes.Buffer
		if err := lower.Dump(&out, prog); err != nil {
			t.Fatal(err)
		}
		return out.String(), nil
	}
	calls := []string{
		"\tcall internal__strconv_printFloat(ctx, convert(float64, x), 32)\n",
		"\tcall internal__strconv_printFloat(ctx, y, 64)\n",
		"\tcall internal__strconv_printFloat(ctx, convert(float64, c), 32)\n",
		"\tcall internal__strconv_printFloat(ctx, 0.5, 64)\n",
	}

	t.Run("a piece without the package", func(t *testing.T) {
		got, err := lowered(t, pkg{"p", src})
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range append(calls, "func internal__strconv_printFloat(ctx *Context, v float64, bitSize int64)\n") {
			if !strings.Contains(got, want) {
				t.Errorf("the program has no %q:\n%s", want, got)
			}
		}
		if strings.Contains(got, "runtime_printFloat") {
			t.Errorf("the program calls a function of the runtime for a float:\n%s", got)
		}
	})

	t.Run("with the package", func(t *testing.T) {
		got, err := lowered(t, pkg{"p", src},
			pkg{lower.StrconvPath, "package strconv\n\nvar written int\n\nfunc printFloat(v float64, bitSize int) { written += bitSize }\n"})
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range append(calls, "func internal__strconv_printFloat(ctx *Context, v float64, bitSize int64) {\n") {
			if !strings.Contains(got, want) {
				t.Errorf("the program has no %q:\n%s", want, got)
			}
		}
		if n := strings.Count(got, "func internal__strconv_printFloat("); n != 1 {
			t.Errorf("the function is declared %d times, want once:\n%s", n, got)
		}
	})

	// A package internal/strconv that is not the one the lowering is
	// written for, and a program with a runtime and without the package.
	mismatches := []struct {
		name    string
		strconv string // the package, or "" for none
		runtime bool
		wantMsg string
	}{
		{"one parameter", "package strconv\n\nfunc printFloat(v float64) {}\n", false,
			"a function of the package internal/strconv does not have the signature that the compiler calls it with"},
		{"a result", "package strconv\n\nfunc printFloat(v float64, bitSize int) int { return 0 }\n", false,
			"a function of the package internal/strconv does not have the signature that the compiler calls it with"},
		{"a float32", "package strconv\n\nfunc printFloat(v float32, bitSize int) {}\n", false,
			"a function of the package internal/strconv does not have the signature that the compiler calls it with"},
		{"a program without the package", "", true,
			"the program prints a float and has no function of the package internal/strconv that writes it"},
		{"a program whose package has no such function", "package strconv\n\nfunc PrintFloat(v float64, bitSize int) {}\n", true,
			"the program prints a float and has no function of the package internal/strconv that writes it"},
	}
	for _, tt := range mismatches {
		t.Run(tt.name, func(t *testing.T) {
			last := pkg{"p", src}
			var more []pkg
			if tt.runtime {
				last = pkg{"main", program}
				more = append(more, pkg{"runtime", smallRuntime})
			}
			if tt.strconv != "" {
				more = append(more, pkg{lower.StrconvPath, tt.strconv})
			}
			_, err := lowered(t, last, more...)
			appErr, ok := errors.FromError(err)
			if !ok {
				t.Fatalf("expected *errors.Error, got %T: %v", err, err)
			}
			if appErr.Tag != lower.TagRuntimeMismatch {
				t.Errorf("tag = %q, want %q", appErr.Tag, lower.TagRuntimeMismatch)
			}
			if !appErr.HasRoute("Lower->") || !appErr.HasRoute("lowerer.print->lowerer.floatPrinter.RuntimeMismatch") {
				t.Errorf("unexpected failure path: %s", appErr.Route())
			}
			if appErr.Message != tt.wantMsg {
				t.Errorf("message = %q, want %q", appErr.Message, tt.wantMsg)
			}
			if appErr.Metadata["function"] != "internal/strconv.printFloat" {
				t.Errorf("metadata = %v, want the function internal/strconv.printFloat", appErr.Metadata)
			}
			if want, _ := appErr.Metadata["want"].(string); want != "func(*Context, float64, int64)" {
				t.Errorf("metadata = %v, want the signature func(*Context, float64, int64)", appErr.Metadata)
			}
		})
	}
}
