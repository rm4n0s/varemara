package e2e

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/testutil"
)

// TestCoverageStdScript runs scripts/coverage-std.sh (step 27.11) on the small
// module of scripts/testdata/coverage-std: a package whose test shows both
// conditions of its decision to decide alone (100% of everything), one whose
// test never takes a branch (66.7% of the statements, none of its decision and
// its condition), and one without tests, which has no line. Floors that hold
// end with 0 and name the package two points above one; a floor that does not
// hold ends with 1; -write-floors writes the three shares rounded down and a
// point lower, keeps the lines of other packages, and never lowers a floor.
// With -runs 2 the floors are those of one run; outputs of two runs that lay
// apart (-from) give the lower shares and floors lowered by the distance too,
// a package that is not in every run ends with 2, and so does a usage that is
// wrong.
// covers: VR-1945 VR-1946
func TestCoverageStdScript(t *testing.T) {
	compiler := testutil.BuildCompiler(t)
	repo, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(repo, "scripts", "testdata", "coverage-std")
	tmp := t.TempDir()
	floor := func(name, text string) string {
		path := filepath.Join(tmp, name)
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	const head = "package\tstatements\tdecisions\tconditions\n"
	const holds = head + "internal/lexer\t90\t\t\nstd/lib/pick\t60\t0\t0\nstd/lib/sign\t100\t100\t100\n"
	// Two runs that a package's tests took apart: the shares are the lowest,
	// and the floors are lowered by how far the runs lay apart.
	runs := filepath.Join(tmp, "runs")
	apart := filepath.Join(tmp, "apart")
	for dir, texts := range map[string][]string{
		runs: {
			"PASS\ncoverage: 80.0% of statements, 50.0% of decisions, 40.0% of conditions (MC/DC)\nok  \tlib/a\n",
			"PASS\ncoverage: 77.5% of statements, 50.0% of decisions, 42.0% of conditions (MC/DC)\nok  \tlib/a\n",
		},
		apart: {
			"PASS\ncoverage: 80.0% of statements, 50.0% of decisions, 40.0% of conditions (MC/DC)\nok  \tlib/a\n",
			"PASS\ncoverage: 80.0% of statements, 50.0% of decisions, 40.0% of conditions (MC/DC)\nok  \tlib/b\n",
		},
	} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		for i, text := range texts {
			if err := os.WriteFile(filepath.Join(dir, "test-"+string(rune('1'+i))+".txt"), []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	tests := []struct {
		name, floor string
		write       bool
		code        int
		want        []string
		file        string
		more        []string
	}{
		{"floors that hold", holds, false, 0, []string{
			"std/lib/pick                            66.7% (floor  60)     0.0% (floor   0)     0.0% (floor   0)  two points above a floor: it can be raised\n",
			"std/lib/sign                           100.0% (floor 100)   100.0% (floor 100)   100.0% (floor 100)\n"}, "", nil},
		{"a floor that does not hold", strings.Replace(holds, "pick\t60\t0\t0", "pick\t60\t10\t0", 1), false, 1, []string{"(floor  10)     0.0% (floor   0)  below a floor\n"}, "", nil},
		{"a package without a floor", head + "std/lib/sign\t100\t100\t100\n", false, 1, []string{"(floor   -)  no floor\n"}, "", nil},
		{"write the floors", head + "internal/lexer\t90\t\t\n", true, 0, nil, head + "internal/lexer\t90\t\t\nstd/lib/pick\t65\t0\t0\nstd/lib/sign\t99\t99\t99\n", nil},
		{"a floor only goes up", strings.Replace(holds, "pick\t60\t0\t0", "pick\t70\t0\t0", 1), true, 1, nil, head + "internal/lexer\t90\t\t\nstd/lib/pick\t70\t0\t0\nstd/lib/sign\t100\t100\t100\n", nil},
		{"two runs that agree", head + "internal/lexer\t90\t\t\n", true, 0, nil, head + "internal/lexer\t90\t\t\nstd/lib/pick\t65\t0\t0\nstd/lib/sign\t99\t99\t99\n", []string{"-runs", "2"}},
		{"runs that lay apart", head, true, 0, []string{"std/lib/a                               77.5% (floor  73)    50.0% (floor  49)    40.0% (floor  37)  two points above a floor: it can be raised\n"}, head + "std/lib/a\t73\t49\t37\n", []string{"-from", runs}},
		{"a package missing from a run", head, false, 2, []string{"std/lib/a is not in every run"}, "", []string{"-from", apart}},
		{"-keep with -from", head, false, 2, []string{"scripts/coverage-std.sh [-root DIR]"}, "", []string{"-keep", runs, "-from", runs}},
		{"no number of runs", head, false, 2, []string{"scripts/coverage-std.sh [-root DIR]"}, "", []string{"-runs", "0"}},
	}
	for i, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.code != 2 && !slices.Contains(tt.more, "-from") {
				testutil.NeedRuntime(t) // the script runs the tests of the packages
			}
			path := floor("floor"+string(rune('0'+i))+".tsv", tt.floor)
			args := []string{"scripts/coverage-std.sh", "-root", root, "-floor", path}
			if tt.write {
				args = append(args, "-write-floors")
			}
			args = append(args, tt.more...)
			cmd := testutil.Timed(t, scriptLimit, "bash", args...)
			cmd.Dir = repo
			cmd.Env = append(testutil.CompilerEnv(compiler), "VAREMARA="+compiler, "TMPDIR="+tmp)
			out, err := cmd.CombinedOutput()
			code := 0
			if err != nil {
				exit, ok := err.(*exec.ExitError)
				if !ok {
					t.Fatalf("coverage-std.sh: %v\n%s", err, out)
				}
				code = exit.ExitCode()
			}
			if code != tt.code {
				t.Errorf("exit code %d, want %d:\n%s", code, tt.code, out)
			}
			for _, w := range tt.want {
				if !strings.Contains(string(out), w) {
					t.Errorf("no %q in:\n%s", w, out)
				}
			}
			if tt.file != "" {
				got, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				if string(got) != tt.file {
					t.Errorf("the floors:\n%s\nwant:\n%s", got, tt.file)
				}
			}
		})
	}
}
