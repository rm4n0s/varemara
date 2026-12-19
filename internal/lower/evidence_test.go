package lower_test

import (
	"bytes"
	"regexp"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/lower"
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
