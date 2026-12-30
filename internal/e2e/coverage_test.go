package e2e

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/testutil"
)

// TestCompilerCoverageFloors catches a missing package before a full coverage run.
func TestCompilerCoverageFloors(t *testing.T) {
	data, err := os.ReadFile("../../docs/qualification/coverage-floor.tsv")
	if err != nil {
		t.Fatal(err)
	}
	floors := make(map[string]string)
	for line := range strings.Lines(string(data)) {
		fields := strings.Split(strings.TrimSuffix(line, "\n"), "\t")
		if len(fields) >= 2 {
			floors[fields[0]] = fields[1]
		}
	}
	cmd := exec.Command("go", "list", "-f", "{{.ImportPath}}", "./cmd/...", "./internal/...", "./check/...")
	cmd.Dir = "../.."
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range strings.Fields(string(out)) {
		name := strings.TrimPrefix(path, "github.com/rm4n0s/varemara/")
		if floors[name] == "" {
			t.Errorf("%s has no statement floor in docs/qualification/coverage-floor.tsv", name)
		}
	}
}

// TestCoverageScript runs scripts/coverage.sh (step 27.7) on the small module
// of scripts/testdata/coverage: packages whose tests run half of them
// (internal/half, internal/parser, and cmd/whole, whose main no test runs),
// all of it (internal/lexer), and none of it (internal/untested, which has no
// test). A floor that holds ends with 0 and names the package that is two
// points above its floor and the one of SPEC P47 under 90; one that does not
// ends with 1, as a package without a floor does; -write-floors writes the
// floors from what was measured, 90 for a package of SPEC P47 that reaches
// it and the share rounded down for the others, and never lowers a floor;
// -counters keeps the counters and -from adds them up again without a test;
// a test that fails and a usage that is wrong end with 2.
// covers: VR-1944 VR-1945 VR-1946
func TestCoverageScript(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go is not installed: scripts/coverage.sh was not run")
	}
	repo, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	module := filepath.Join(repo, "scripts", "testdata", "coverage")
	tmp := t.TempDir()
	// Exercise the fixture inside a checkout, as when TMPDIR is on the workspace disk.
	if out, err := exec.Command("git", "init", "--quiet", "--template=", tmp).CombinedOutput(); err != nil {
		t.Fatalf("initialize the parent repository: %v\n%s", err, out)
	}
	write := func(name, text string) string {
		path := filepath.Join(tmp, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	script := func(t *testing.T, args ...string) (string, int) {
		t.Helper()
		cmd := testutil.Timed(t, scriptLimit, "bash", append([]string{"scripts/coverage.sh"}, args...)...)
		cmd.Dir = repo
		// The copied module must use TMPDIR even inside a checkout.
		cmd.Env = append(os.Environ(), "GOFLAGS=-count=1", "TMPDIR="+tmp, "GIT_CEILING_DIRECTORIES="+tmp)
		out, err := cmd.CombinedOutput()
		code := 0
		if err != nil {
			exit, ok := err.(*exec.ExitError)
			if !ok {
				t.Fatalf("coverage.sh: %v\n%s", err, out)
			}
			code = exit.ExitCode()
		}
		return string(out), code
	}
	const holds = "package\tfloor\ncmd/whole\t48\ninternal/half\t50\ninternal/lexer\t90\ninternal/parser\t50\ninternal/untested\t0\n"
	table := "package                                    share  floor\n" +
		"cmd/whole                                  50.0%     48  two points above its floor: it can be raised\n" +
		"internal/half                              50.0%     50\n" +
		"internal/lexer                            100.0%     90  two points above its floor: it can be raised\n" +
		"internal/parser                            50.0%     50  under the 90 of SPEC P47\n" +
		"internal/untested                           0.0%      0\n"
	// A copy of the module with a test that fails.
	failing := filepath.Join(tmp, "failing")
	if err := os.CopyFS(failing, os.DirFS(module)); err != nil {
		t.Fatal(err)
	}
	write("failing/internal/half/fail_test.go", "package half\n\nimport \"testing\"\n\nfunc TestFails(t *testing.T) { t.Error(\"it fails\") }\n")
	counters := filepath.Join(tmp, "counters")
	tests := []struct {
		name string
		args []string
		code int
		want []string // lines of the output, or the whole output when it is one string ending the table
		file string   // the floors that the run leaves, when it writes them
	}{
		{"floors that hold", []string{"-module", module, "-floor", write("holds.tsv", holds)}, 0, []string{table}, ""},
		{"a floor that does not hold", []string{"-module", module, "-floor", write("low.tsv", strings.Replace(holds, "internal/half\t50", "internal/half\t60", 1))}, 1,
			[]string{"internal/half                              50.0%     60  below its floor\n"}, ""},
		{"a package without a floor", []string{"-module", module, "-floor", write("none.tsv", strings.Replace(holds, "cmd/whole\t48\n", "", 1))}, 1,
			[]string{"cmd/whole                                  50.0%      -  no floor\n"}, ""},
		{"write the floors", []string{"-module", module, "-floor", filepath.Join(tmp, "written.tsv"), "-write-floors"}, 0,
			[]string{"internal/lexer                            100.0%     90  two points above its floor: it can be raised\n"},
			"package\tstatements\tdecisions\tconditions\ncmd/whole\t50\t\t\ninternal/half\t50\t\t\ninternal/lexer\t90\t\t\ninternal/parser\t50\t\t\ninternal/untested\t0\t\t\n"},
		{"a floor only goes up, and the library keeps its lines", []string{"-module", module, "-floor", write("up.tsv", "package\tstatements\tdecisions\tconditions\ninternal/half\t60\t\t\ninternal/parser\t40\t\t\nstd/strings\t80\t70\t60\n"), "-write-floors"}, 1,
			[]string{"internal/half                              50.0%     60  below its floor\n", "internal/parser                            50.0%     50  under the 90 of SPEC P47\n"},
			"package\tstatements\tdecisions\tconditions\ncmd/whole\t50\t\t\ninternal/half\t60\t\t\ninternal/lexer\t90\t\t\ninternal/parser\t50\t\t\ninternal/untested\t0\t\t\nstd/strings\t80\t70\t60\n"},
		{"keep the counters", []string{"-module", module, "-floor", write("keep.tsv", holds), "-counters", counters}, 0, []string{table}, ""},
		{"add up kept counters", []string{"-module", module, "-floor", write("from.tsv", holds), "-from", counters}, 0, []string{table}, ""},
		{"counters in a directory that is not empty", []string{"-module", module, "-floor", write("full.tsv", holds), "-counters", counters}, 2,
			[]string{"is not empty\n"}, ""},
		{"a test that fails", []string{"-module", failing, "-floor", write("fails.tsv", holds)}, 2,
			[]string{"--- FAIL: TestFails", "coverage.sh: a test failed (the whole output is in " + filepath.Join(tmp, "coverage-test.txt") + ")"}, ""},
		{"the output of go test as JSON", []string{"-module", module, "-floor", write("json.tsv", holds), "-json", filepath.Join(tmp, "test.json")}, 0, []string{table}, ""},
		{"-json with -from", []string{"-json", filepath.Join(tmp, "x.json"), "-from", counters}, 2, []string{"coverage.sh [-module DIR]"}, ""},
		{"usage", []string{"-nothing"}, 2, []string{"coverage.sh [-module DIR]"}, ""},
		{"-counters with -from", []string{"-counters", counters, "-from", counters}, 2, []string{"coverage.sh [-module DIR]"}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, code := script(t, tt.args...)
			if code != tt.code {
				t.Errorf("exit code %d, want %d:\n%s", code, tt.code, out)
			}
			for _, w := range tt.want {
				if !strings.Contains(out, w) {
					t.Errorf("no %q in:\n%s", w, out)
				}
			}
			if tt.file == "" {
				return
			}
			got, err := os.ReadFile(tt.args[3])
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tt.file {
				t.Errorf("the floors:\n%s\nwant:\n%s", got, tt.file)
			}
		})
	}
	t.Run("add up counters from separate processes", func(t *testing.T) {
		from := filepath.Join(tmp, "separate")
		first := filepath.Join(from, "varemara-coverage.first")
		second := filepath.Join(from, "varemara-coverage.second")
		for _, dir := range []string{first, second} {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				t.Fatal(err)
			}
		}
		files, err := os.ReadDir(counters)
		if err != nil {
			t.Fatal(err)
		}
		for _, file := range files {
			name := file.Name()
			source := filepath.Join(counters, name)
			switch {
			case strings.HasPrefix(name, "covmeta."):
				for _, dir := range []string{first, second} {
					if err := os.Link(source, filepath.Join(dir, name)); err != nil {
						t.Fatal(err)
					}
				}
			case strings.HasPrefix(name, "covcounters."):
				if err := os.Link(source, filepath.Join(second, name)); err != nil {
					t.Fatal(err)
				}
			}
		}
		out, code := script(t, "-module", module, "-floor", write("separate.tsv", holds), "-from", from)
		if code != 0 || !strings.Contains(out, table) {
			t.Errorf("exit code %d, want the combined coverage table:\n%s", code, out)
		}
	})
	if _, err := os.Stat(filepath.Join(counters, "test.txt")); err != nil {
		t.Errorf("-counters kept no output of go test: %v", err)
	}
	if data, err := os.ReadFile(filepath.Join(tmp, "test.json")); err != nil || !strings.Contains(string(data), `"Action":"pass","Package":"example.org/cover/internal/half","Test":"TestDouble"`) {
		t.Errorf("-json kept no output of go test -json: %v\n%s", err, data)
	}
}
