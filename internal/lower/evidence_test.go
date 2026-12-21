package lower_test

import (
	"bytes"
	"regexp"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/source"
)

// TestEvidenceProbes lowers testdata/lower/fail with and without
// Options.Evidence (SPEC §28.3): the program without it calls neither probe
// of errors and has neither function, and the one with it hands each error
// that a fail statement made to runtime.evidenceFail, and each error that a
// function with a step returns to runtime.evidenceExit before its step
// leaves the route.
func TestEvidenceProbes(t *testing.T) {
	dump := func(opts lower.Options) string {
		t.Helper()
		prog, _ := loadProgramWith(t, "../../testdata/lower/fail", opts)
		var out bytes.Buffer
		if err := lower.Dump(&out, prog); err != nil {
			t.Fatal(err)
		}
		return out.String()
	}
	plain := dump(lower.Options{})
	for _, name := range []string{"runtime_evidenceFail", "runtime_evidenceExit"} {
		if strings.Contains(plain, name) {
			t.Errorf("the program without evidence has %s", name)
		}
	}
	with := dump(lower.Options{Evidence: true})
	fails := strings.Count(with, "call runtime_evidenceFail(")
	news := strings.Count(with, "= call runtime_newError(")
	if fails == 0 || fails != news {
		t.Errorf("%d calls of evidenceFail for %d errors that fail statements make", fails, news)
	}
	// Each exit is followed by the step taken off the route.
	exit := regexp.MustCompile(`call runtime_evidenceExit\(ctx, [^\n]*\)\n\s*\(\*ctx\)\.route = `)
	if n, all := len(exit.FindAllString(with, -1)), strings.Count(with, "call runtime_evidenceExit("); n == 0 || n != all {
		t.Errorf("%d calls of evidenceExit, %d of them before the step leaves the route:\n%s", all, n, with)
	}
}

// TestEvidenceBuildIsConstant lowers testdata/lower/grow, whose grow
// statements call destiny, which asks runtime.EvidenceBuild before each of
// its probe of a grown leaf: without Options.Evidence the program has no call
// of EvidenceBuild and no probe, since the side of the if statement that
// cannot run is not lowered; with it the probe is there, and no call of
// EvidenceBuild either, which the compiler answers itself. (The probes of a
// copy and of a leaf read back are in functions that this program does not
// reach.)
func TestEvidenceBuildIsConstant(t *testing.T) {
	dump := func(opts lower.Options) string {
		t.Helper()
		prog, _ := loadProgramWith(t, "../../testdata/lower/grow", opts)
		var out bytes.Buffer
		if err := lower.Dump(&out, prog); err != nil {
			t.Fatal(err)
		}
		return out.String()
	}
	plain, with := dump(lower.Options{}), dump(lower.Options{Evidence: true})
	for _, tt := range []struct {
		name        string
		plain, with bool
	}{
		{"call runtime_EvidenceBuild(", false, false},
		{"call runtime_EvidenceGrow(", false, true},
	} {
		if strings.Contains(plain, tt.name) != tt.plain || strings.Contains(with, tt.name) != tt.with {
			t.Errorf("%s: in the plain program %v, want %v; with evidence %v, want %v", tt.name, strings.Contains(plain, tt.name), tt.plain, strings.Contains(with, tt.name), tt.with)
		}
	}
}

// TestEvidenceChecks lowers the tests of testdata/coverage/evidence/checks
// with and without Options.Evidence (SPEC §28.3, step 61.4). With it, each
// check of the route of an error that the test file makes (eight: HasRoute,
// the route cases of a switch, the one of the helper), and the one of the
// helper of package asserts, whose file imports testing (step 64.4), hands the error to
// runtime.evidenceCheckError when it finds its route, and each question of
// destiny that the file asks (nine) has the address of its place in the
// context during the call, and nothing after it. The table has the places of
// both, eighteen. The functions of the package that ask the same have none
// of this, and neither has the program without evidence, nor the helper of
// asserts in a file that does not import testing.
func TestEvidenceChecks(t *testing.T) {
	dump := func(opts lower.Options) string {
		t.Helper()
		set := source.NewSet()
		var diags source.Diagnostics
		pkgs, err := (&build.Config{}).LoadTest("../../testdata/coverage/evidence/checks", set, &diags)
		if err != nil {
			t.Fatal(err)
		}
		if diags.Len() != 0 {
			t.Fatalf("%d diagnostics", diags.Len())
		}
		lowered := make([]lower.Package, len(pkgs))
		for i, p := range pkgs {
			lowered[i] = lower.Package{Path: p.Path, Result: p.Result}
		}
		prog, err := lower.Lower(lowered, set, &diags, opts)
		if err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		if err := lower.Dump(&out, prog); err != nil {
			t.Fatal(err)
		}
		return out.String()
	}
	plain, with := dump(lower.Options{}), dump(lower.Options{Evidence: true})
	checkCall := regexp.MustCompile(`if t_\d+ \{\n\s*call runtime_evidenceCheckError\(ctx, t_\d+, [^\n]*, convert\(ptr, &@runtime_evidence_sites\[\d+\]\)\)\n`)
	query := regexp.MustCompile(`\(\*ctx\)\.caller = convert\(ptr, &@runtime_evidence_sites\[\d+\]\)\n\s*(t_\d+ = )?call destiny_(Tree_HasRoute|Tree_Find|Tree_Only|Tree_Ends|Leaf_HasRoute)\(ctx, [^\n]*\n\s*\(\*ctx\)\.caller = nil\n`)
	for _, tt := range []struct {
		name       string
		re         *regexp.Regexp
		plain, got int
	}{
		{"checks of errors", checkCall, 0, 9},
		{"questions of destiny", query, 0, 9},
		{"places in the table", regexp.MustCompile(`&@runtime_evidence_sites\[`), 0, 18},
		{"tables", regexp.MustCompile(`global runtime_evidence_sites \[18\]`), 0, 1},
	} {
		if n := len(tt.re.FindAllString(plain, -1)); n != tt.plain {
			t.Errorf("%s: %d in the program without evidence, want %d", tt.name, n, tt.plain)
		}
		if n := len(tt.re.FindAllString(with, -1)); n != tt.got {
			t.Errorf("%s: %d with evidence, want %d", tt.name, n, tt.got)
		}
	}
	// The package asks for itself.
	for _, fn := range []string{"Handled", "Counted"} {
		start := strings.Index(with, "func example_org__evidence__checks_"+fn+"(")
		end := strings.Index(with[start:], "\n}\n")
		if start < 0 || end < 0 {
			t.Fatalf("no function %s", fn)
		}
		if body := with[start : start+end]; strings.Contains(body, "runtime_evidence") || strings.Contains(body, "caller") {
			t.Errorf("%s has a probe of a check:\n%s", fn, body)
		}
	}
}
