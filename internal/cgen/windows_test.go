package cgen_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/cgen"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/types"
)

// TestShownFunctions: in the C of a shared library for Windows a function has the word dllexport when the list of the
// library has its name, and none does in any other C; strict C says which exception the word is.
//
// covers c: VR-3440
func TestShownFunctions(t *testing.T) {
	const src = "package main\n\n//vare:export tally_add\nfunc add(a, b int32) int32 { return a + b }\n\n//vare:export vr_inside\nfunc inside() {}\n"
	path := filepath.Join(t.TempDir(), "a.vare")
	if err := os.WriteFile(path, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name   string
		strict bool
		shown  []string
		want   string
	}{
		{"shared", false, []string{"tally_add"}, "__declspec(dllexport) int32_t main_add(int32_t a, int32_t b) __asm__(\"tally_add\");"},
		{"shared strict", true, []string{"tally_add"}, "__declspec(dllexport) int32_t tally_add(int32_t a, int32_t b); /* exported, E-23 */"},
		{"static", false, nil, ""},
		{"static strict", true, nil, ""},
	} {
		code := generateFor(t, types.Config{Target: "windows/amd64"}, path, false,
			cgen.Options{Windows: true, Shown: tt.shown, StrictC: tt.strict}, lower.Options{TypedSlices: tt.strict})
		if n := strings.Count(code, "dllexport"); n != len(tt.shown) || !strings.Contains(code, tt.want) || !strings.Contains(code, "vr_inside") {
			t.Errorf("%s: %d words, want %q\n%s", tt.name, n, tt.want, code[strings.Index(code, "/* Functions. */"):])
		}
	}
}

// TestCopiedParameters: a function of a program for Windows copies a parameter with an alignment above 16 into a variable,
// whatever kind of C it is, and one for another system uses the parameter itself.
//
// covers c: VR-3443
func TestCopiedParameters(t *testing.T) {
	const src = "package main\n\nimport \"simd\"\n\ntype pair struct {\n\tid   int\n\twide simd.I64x4\n}\n\nfunc first(x pair, n int) int { return x.id + n }\n\n//vare:export second\nfunc second(p *pair) int { return first(*p, 2) }\n"
	path := filepath.Join(t.TempDir(), "a.vare")
	if err := os.WriteFile(path, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, windows := range []bool{true, false} {
		for _, strict := range []bool{false, true} {
			target := map[bool]string{true: "windows/amd64", false: "linux/amd64"}[windows]
			code := generateFor(t, types.Config{Target: target}, path, false, cgen.Options{Windows: windows, StrictC: strict}, lower.Options{TypedSlices: strict})
			if got := strings.Contains(code, " x = vr_p1;"); got != windows {
				t.Errorf("%s, strict %v: copied is %v\n%s", target, strict, got, code[strings.Index(code, "/* Functions. */"):])
			}
		}
	}
}
