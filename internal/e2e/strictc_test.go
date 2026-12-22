package e2e

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sync"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/testutil"
)

// strictDocs is the directory of RULES.tsv and EXCEPTIONS.md (SPEC §22.11).
const strictDocs = "../../docs/qualification/strict-c"

// TestStrictC holds the C that -strict-c writes for every test program and
// every example to the rules SC-1 to SC-12 (SPEC §22.11): a subtest for each
// rule. The subtest of a rule with a check that is still open in RULES.tsv is
// skipped with the word "open", so what the test prints with -v is the list of
// what is not done yet.
func TestStrictC(t *testing.T) {
	rules, err := testutil.ReadRules(filepath.Join(strictDocs, "RULES.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	exceptions, err := testutil.ReadExceptions(filepath.Join(strictDocs, "EXCEPTIONS.md"))
	if err != nil {
		t.Fatal(err)
	}
	checks := map[string]strictCheck{}
	for rule, check := range strictChecks() {
		if !rules.Open(rule) {
			checks[rule] = check
		}
	}
	found, programs := strictFindings(t, checks, exceptions)
	for _, rule := range testutil.StrictRules() {
		t.Run(rule, func(t *testing.T) {
			if rules.Open(rule) {
				t.Skip("open")
			}
			if checks[rule] == nil {
				t.Fatalf("%s is kept in RULES.tsv, and no check of it is written", rule)
			}
			for i, f := range found[rule] {
				if i == 20 {
					t.Errorf("and %d more", len(found[rule])-i)
					break
				}
				t.Error(f)
			}
			t.Logf("the C of %d programs", programs)
		})
	}
}

// strictChecks returns the check of each rule that a test reads in the C; the
// steps of M28 add theirs.
func strictChecks() map[string]strictCheck {
	alone := func(check func([]testutil.CToken) []testutil.Finding) strictCheck {
		return func(files []testutil.CFile, i int) []testutil.Finding { return check(files[i].Tokens) }
	}
	return map[string]strictCheck{
		"SC-2":  alone(testutil.CheckArithmetic),
		"SC-3":  alone(testutil.CheckReturns),
		"SC-4":  alone(testutil.CheckJumps),
		"SC-5":  alone(testutil.CheckBraces),
		"SC-6":  alone(testutil.CheckPointers),
		"SC-7":  alone(testutil.CheckConversions),
		"SC-9":  testutil.CheckDeclarations,
		"SC-10": alone(testutil.CheckResults),
		"SC-12": testutil.CheckNames,
	}
}

// A strictCheck looks at the file with the index i of the C of a program.
type strictCheck func(files []testutil.CFile, i int) []testutil.Finding

// writtenC has the files of C that the backend writes. What else -keep leaves
// belongs to the program or to the C that it uses (SPEC §14.2).
var writtenC = map[string]bool{"program.c": true, "threads.c": true, "crypto.c": true}

// noCompile is a C compiler that leaves the program alone: the C of a test
// program is read here, and TestRun compiles it. What the build asks of the
// headers that a program uses goes to gcc.
const noCompile = `#!/bin/sh
out= last= ours=
for a in "$@"; do
	case $last in -o) out=$a ;; esac
	case $a in *program.c|*threads.c|*crypto.c|*program.o|*threads.o|*crypto.o) ours=1 ;; esac
	last=$a
done
[ -n "$ours" ] || exec gcc "$@"
[ -z "$out" ] || : > "$out"
`

// strictFindings writes every program of testdata/run and every example with
// -strict-c, runs the checks over its C, and returns what each found, sorted,
// with the number of programs. A line that names an exception from the rule is
// passed over.
func strictFindings(t *testing.T, checks map[string]strictCheck, exceptions *testutil.Exceptions) (map[string][]string, int) {
	t.Helper()
	testutil.NeedCC(t, "gcc")
	compiler := testutil.BuildCompiler(t)
	cc := filepath.Join(t.TempDir(), "cc")
	if err := os.WriteFile(cc, []byte(noCompile), 0o755); err != nil {
		t.Fatal(err)
	}
	var dirs []string
	for _, root := range []string{runDir, examplesDir} {
		mains, err := filepath.Glob(filepath.Join(root, "*", "*.vare"))
		if err != nil {
			t.Fatal(err)
		}
		for _, main := range mains {
			dir := filepath.Dir(main)
			if _, err := os.Stat(filepath.Join(dir, "run.sh")); err != nil && !slices.Contains(dirs, dir) {
				dirs = append(dirs, dir)
			}
		}
	}
	found := map[string][]string{}
	var mu sync.Mutex
	// The programs are written side by side; the group ends when all are.
	t.Run("programs", func(t *testing.T) {
		for _, dir := range dirs {
			t.Run(filepath.Base(dir), func(t *testing.T) {
				t.Parallel()
				keep := t.TempDir()
				out, err := exec.Command("timeout", "-k", "5", "300", compiler, "build", "-strict-c", "-no-cache", "-cc", cc, "-keep", keep, "-o", filepath.Join(t.TempDir(), "program"), dir).CombinedOutput()
				if err != nil {
					t.Fatalf("build: %v\n%s", err, out)
				}
				files, err := testutil.ReadC(keep)
				if err != nil {
					t.Fatal(err)
				}
				files = slices.DeleteFunc(files, func(f testutil.CFile) bool { return !writtenC[f.Name] })
				for i, f := range files {
					for rule, check := range checks {
						excused, _ := exceptions.Excused(f.Tokens, rule)
						for _, x := range check(files, i) {
							if excused[x.Line] {
								continue
							}
							mu.Lock()
							found[rule] = append(found[rule], fmt.Sprintf("%s: %s:%d: %s", filepath.Base(dir), f.Name, x.Line, x.Text))
							mu.Unlock()
						}
					}
				}
			})
		}
	})
	for _, list := range found {
		slices.Sort(list)
	}
	return found, len(dirs)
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

// TestStrictRelease: strict C is also built with the optimizer, by gcc and by
// clang, in a program with a file crypto.c, which has helper functions of its
// own, and in one that takes the arithmetic to its limits; it prints what it
// prints otherwise. (TestRun builds every program as strict C without the
// optimizer.)
func TestStrictRelease(t *testing.T) {
	compiler := testutil.BuildCompiler(t)
	for _, name := range []string{"21.10-rsa", "28.3-limits"} {
		for _, cc := range []string{"gcc", "clang"} {
			t.Run(name+"/"+cc, func(t *testing.T) {
				testutil.NeedCC(t, cc)
				t.Parallel()
				dir := filepath.Join(runDir, name)
				program := filepath.Join(t.TempDir(), "program")
				if out, err := exec.Command("timeout", "-k", "5", "300", compiler, "build", "-strict-c", "-release", "-no-cache", "-cc", cc, "-o", program, dir).CombinedOutput(); err != nil {
					t.Fatalf("build: %v\n%s", err, out)
				}
				got, err := exec.Command("timeout", "-k", "5", "60", program).Output()
				if err != nil {
					t.Fatal(err)
				}
				want, err := os.ReadFile(filepath.Join(dir, "want.txt"))
				if err != nil {
					t.Fatal(err)
				}
				if string(got) != string(want) {
					t.Errorf("the program prints something else than want.txt:\n%.2000s", got)
				}
			})
		}
	}
}
