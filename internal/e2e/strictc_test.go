package e2e

import (
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/testutil"
)

// strictDocs is the directory of RULES.tsv and EXCEPTIONS.md (SPEC §22.11).
const strictDocs = "../../docs/qualification/strict-c"

// TestStrictC holds the C that -strict-c writes to the rules SC-1 to SC-12
// (SPEC §22.11): a subtest for each rule. The subtest of a rule with a check
// that is still open in RULES.tsv is skipped with the word "open", so what the
// test prints with -v is the list of what is not done yet. A rule that is
// kept is checked by strictCheck; the steps of M28 write those checks.
func TestStrictC(t *testing.T) {
	rules, err := testutil.ReadRules(filepath.Join(strictDocs, "RULES.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := testutil.ReadExceptions(filepath.Join(strictDocs, "EXCEPTIONS.md")); err != nil {
		t.Fatal(err)
	}
	for _, rule := range testutil.StrictRules() {
		t.Run(rule, func(t *testing.T) {
			if rules.Open(rule) {
				t.Skip("open")
			}
			check := strictCheck(rule)
			if check == nil {
				t.Fatalf("%s is kept in RULES.tsv, and no check of it is written", rule)
			}
			check(t)
		})
	}
}

// strictCheck returns the check of a rule that a test reads in the C, or nil
// while none is written.
func strictCheck(rule string) func(t *testing.T) {
	checks := map[string]func(t *testing.T){}
	return checks[rule]
}

// TestReadStrictC: the C that -strict-c and -keep leave of a program with
// vectors and of one with threads is read by testutil.ReadC, every
// token of it, and has the function main of the program.
func TestReadStrictC(t *testing.T) {
	testutil.NeedCC(t, "gcc")
	compiler := testutil.BuildCompiler(t)
	for _, dir := range []string{filepath.Join(examplesDir, "simd-sum"), filepath.Join(examplesDir, "threads")} {
		t.Run(filepath.Base(dir), func(t *testing.T) {
			t.Parallel()
			keep := t.TempDir()
			out, err := exec.Command("timeout", "-k", "5", "300", compiler, "build", "-strict-c", "-cc", "gcc", "-keep", keep, "-o", filepath.Join(t.TempDir(), "program"), dir).CombinedOutput()
			if err != nil {
				t.Fatalf("build: %v\n%s", err, out)
			}
			files, err := testutil.ReadC(keep)
			if appErr, ok := errors.FromError(err); ok {
				t.Fatalf("%s: %v", appErr.Message, appErr.Metadata)
			} else if err != nil {
				t.Fatal(err)
			}
			found := false
			for _, f := range files {
				for i, tok := range f.Tokens[:len(f.Tokens)-1] {
					found = found || tok.Kind == testutil.CIdent && tok.Text == "main_main" && f.Tokens[i+1].Text == "("
				}
			}
			if !found {
				t.Errorf("the C has no function main_main")
			}
		})
	}
}
