package e2e

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/rm4n0s/varemara/internal/build"
)

const evidenceScript = "../../scripts/evidence.sh"

// evidence runs the script, and returns its exit code, what it printed and the
// summary that it wrote ("" when it wrote none).
func evidence(t *testing.T, env []string, args ...string) (code int, printed, summary, dir string) {
	t.Helper()
	if err := exec.Command("git", "rev-parse", "HEAD").Run(); err != nil {
		t.Skip("the tree is no git repository: the evidence belongs to a commit")
	}
	dir = filepath.Join(t.TempDir(), "evidence")
	cmd := exec.Command(evidenceScript, append([]string{"-o", dir}, args...)...)
	cmd.Env = append(os.Environ(), env...)
	text, err := cmd.CombinedOutput()
	if cmd.ProcessState == nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "SUMMARY.md"))
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return cmd.ProcessState.ExitCode(), string(text), string(data), dir
}

// evidenceTable is a table with a line for each way that a check can end.
const evidenceTable = `# a comment
fine         1  -                  echo first; echo "the last line of $(basename "$out")"
short        1  -                  echo long
	quick: echo short
	full: 2 echo full
no-tool      1  sh,no-such-tool    echo no
no-file      1  scripts/none.sh    scripts/none.sh
ends-with-77 1  -                  echo "the tool z9 is not installed"; exit 77
fails        1  -                  echo "this | that is wrong"; exit 3
no-end       0.02  -               echo begins; sleep 30
passes       1  -                  go test -v -count=1 $CASES -run '^TestPasses$'
some         1  -                  go test -v -count=1 $CASES -run '^(TestPasses|TestSomeSkipped)$'
skipped      1  -                  go test -v -count=1 $CASES -run '^TestSkipped$'
all-skipped  1  -                  go test -v -count=1 $CASES -run '^TestAllSkipped$'
no-test      1  -                  go test -v -count=1 $CASES -run '^TestNone$'
test-fails   1  -                  go test -v -count=1 $CASES -run '^(TestPasses|TestFails)$'
paths        1  -                  echo "$PWD/x $HOME/y"
no-tests     1  -                  : > "$work/none.json"; scripts/trace.sh -o "$out/TRACE.md" -from "$work/none.json" > /dev/null
`

// TestEvidenceScript runs scripts/evidence.sh over a table of its own, with a check
// for each way that one can end, and reads the summary.
// covers: VR-2108 VR-3284 VR-3285
func TestEvidenceScript(t *testing.T) {
	table := filepath.Join(t.TempDir(), "table")
	if err := os.WriteFile(table, []byte(evidenceTable), 0o644); err != nil {
		t.Fatal(err)
	}
	env := []string{"EVIDENCE_TEST_TABLE=" + table, "CASES=./scripts/testdata/evidence/cases"}
	code, printed, summary, dir := evidence(t, env)
	if code != 1 {
		t.Errorf("exit code %d, want 1, since checks failed\n%s", code, printed)
	}
	// What was not done stands before the table of every check.
	left, rows, found := strings.Cut(summary, "\n## Every check\n")
	if !found || !strings.Contains(left, "\n## Not done\n") {
		t.Fatalf("the summary has not its parts:\n%s\n%s", printed, summary)
	}
	for _, want := range []string{
		"- Checks: 15; passed: 5; failed: 4; not done: 6\n",
		"| no-tool | all of it | no-such-tool is not installed |\n",
		"| no-file | all of it | scripts/none.sh is not in this version |\n",
		"| ends-with-77 | all of it | the tool z9 is not installed |\n",
		"| some | 2 cases, `TestSomeSkipped/two` the first | the tool z9 \\| z8 is not installed |\n",
		"| some | `TestSomeSkipped/four` | it does not say why |\n",
		"| skipped | all of it | the tool z9 is not installed |\n",
		"| all-skipped | all of it | the tool z9 is not installed |\n",
		"| no-test | all of it | there is no such test |\n",
	} {
		if !strings.Contains(left, want) {
			t.Errorf("before the table of every check there is no %q", want)
		}
	}
	for _, want := range []string{
		"| fine | passed | the last line of evidence | ",
		"| short | passed | long | ",
		"| no-tool | not done | no-such-tool is not installed |  |\n",
		"| ends-with-77 | not done | the tool z9 is not installed | ",
		"| fails | failed | exit code 3: this \\| that is wrong | ",
		"| no-end | failed | it did not end within 0.02 minutes | ",
		"| passes | passed | cases that passed: 1 | ",
		"| some | passed | cases that passed: 2 | ",
		"| all-skipped | not done | the tool z9 is not installed | ",
		"| test-fails | failed | exit code 1: TestFails | ",
		"| paths | passed | ./x ~/y | ",
		"| no-tests | failed | exit code 1: ",
	} {
		if !strings.Contains(rows, want) {
			t.Errorf("in the table of every check there is no %q", want)
		}
	}
	if t.Failed() {
		t.Logf("the script prints:\n%s\nthe summary:\n%s", printed, summary)
	}
	for file, want := range map[string]string{
		"fails.txt": "$ echo \"this | that is wrong\"; exit 3\n\nthis | that is wrong\n\nexit code 3, ",
		"TOOLS.txt": "\nthis file: sha256 ",
		"TRACE.md":  "VR-2108",
	} {
		if data, err := os.ReadFile(filepath.Join(dir, file)); err != nil || !strings.Contains(string(data), want) {
			t.Errorf("%s has no %q (%v):\n%s", file, want, err, data)
		}
	}

	// The two other ways, some of the checks, and a check that is made to fail.
	for _, tt := range []struct {
		name string
		env  []string
		args []string
		exit int
		want []string
	}{
		{"quick", nil, []string{"-quick", "-only", "fine short"}, 0,
			[]string{"| short | passed | short |", "**This is no evidence:** it was made with `-quick`", "| fails | all of it | left out with -only |", "passed: 2; failed: 0; not done: 13\n"}},
		{"full", nil, []string{"-full", "-only", "short"}, 0, []string{"| short | passed | full |", "scripts/evidence.sh -full -only \"short\""}},
		{"one that must fail", []string{"EVIDENCE_TEST_FAIL=fine"}, []string{"-only", "fine short"}, 1,
			[]string{"| fine | failed | exit code 1: EVIDENCE_TEST_FAIL is set", "| short | passed | long |", "a variable for the test of the script was set"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			code, printed, summary, _ := evidence(t, append(slices.Clone(env), tt.env...), tt.args...)
			if code != tt.exit {
				t.Errorf("exit code %d, want %d\n%s", code, tt.exit, printed)
			}
			for _, want := range tt.want {
				if !strings.Contains(summary, want) {
					t.Errorf("the summary has no %q:\n%s", want, summary)
				}
			}
		})
	}

	t.Run("a wrong call", func(t *testing.T) {
		there := t.TempDir()
		for _, tt := range []struct {
			args []string
			want string
		}{
			{[]string{"-fast"}, "scripts/evidence.sh [-full"},
			{[]string{"-quick", "-full"}, "scripts/evidence.sh [-full"},
			{[]string{"-only"}, "scripts/evidence.sh [-full"},
			{[]string{"-only", "fine none"}, "there is no check none"},
			{[]string{"-o", there}, "is there already"},
		} {
			cmd := exec.Command(evidenceScript, tt.args...)
			cmd.Env = append(os.Environ(), env...)
			out, err := cmd.CombinedOutput()
			if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != 2 || !strings.Contains(string(out), tt.want) {
				t.Errorf("%q: %v\n%s\nwant %q", tt.args, err, out, tt.want)
			}
		}
	})

	t.Run("a signal", func(t *testing.T) {
		mark := filepath.Join(t.TempDir(), "mark")
		text := "waits 5 - echo $$ > " + mark + "; exec sleep 100\nafter 5 - echo no\n"
		table := filepath.Join(t.TempDir(), "table")
		if err := os.WriteFile(table, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		dir := filepath.Join(t.TempDir(), "evidence")
		cmd := exec.Command(evidenceScript, "-o", dir)
		cmd.Env = append(os.Environ(), "EVIDENCE_TEST_TABLE="+table)
		var printed bytes.Buffer
		cmd.Stdout, cmd.Stderr = &printed, &printed
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		for end := time.Now().Add(5 * time.Minute); ; time.Sleep(50 * time.Millisecond) {
			if data, err := os.ReadFile(mark); err == nil && len(data) > 1 {
				break
			}
			if time.Now().After(end) {
				t.Error("the check did not begin")
				break
			}
		}
		sent := time.Now()
		if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
			t.Fatal(err)
		}
		err := cmd.Wait()
		if took := time.Since(sent); took > 50*time.Second {
			t.Errorf("the script ran on for %v", took)
		}
		if code := cmd.ProcessState.ExitCode(); code != 128+15 {
			t.Errorf("exit code %d (%v), want 143\n%s", code, err, printed.String())
		}
		summary, err := os.ReadFile(filepath.Join(dir, "SUMMARY.md"))
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{"| waits | all of it | the run was stopped |", "| after | all of it | the run was stopped |", "passed: 0; failed: 0; not done: 2\n"} {
			if !strings.Contains(string(summary), want) {
				t.Errorf("the summary has no %q:\n%s", want, summary)
			}
		}
		pid, err := os.ReadFile(mark)
		if err != nil {
			t.Fatal(err)
		}
		if err := exec.Command("kill", "-0", strings.TrimSpace(string(pid))).Run(); err == nil {
			t.Errorf("the process %s of the check runs on", pid)
		}
	})
}

// TestEvidenceTable reads the table of scripts/evidence.sh, the three ways of it: the
// scripts, files and tests that a line names are there.
// covers: VR-2108
func TestEvidenceTable(t *testing.T) {
	word := regexp.MustCompile(`\bTest\w+`)
	pkg := regexp.MustCompile(` \./((?:internal|check|cmd)/?[\w/]*)`)
	script := regexp.MustCompile(`\bscripts/[\w.-]+\.sh\b`)
	for _, way := range []string{"", "-quick", "-full"} {
		args := []string{"-list"}
		if way != "" {
			args = append(args, way)
		}
		out, err := exec.Command(evidenceScript, args...).CombinedOutput()
		if err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		var missing []string
		mac := runtime.GOOS == "darwin" && runtime.GOARCH == "arm64"
		seen := make(map[string]bool)
		lines := strings.Split(strings.TrimSpace(string(out)), "\n")
		if len(lines) < 25 {
			t.Errorf("%q: the table has %d checks", args, len(lines))
		}
		for _, line := range lines {
			field := strings.SplitN(line, "\t", 4)
			if len(field) != 4 {
				t.Fatalf("a line of -list: %q", line)
			}
			name, why, command := field[0], field[2], field[3]
			if seen[name] {
				t.Errorf("%q: duplicate evidence row %s", args, name)
			}
			seen[name] = true
			switch name {
			case "coverage-std":
				if strings.Contains(command, "-floor docs/qualification/coverage-floor-darwin-arm64.tsv") != mac {
					t.Errorf("%s: wrong coverage floors for this host: %s", way, command)
				}
			case "macos-native":
				if !strings.Contains(command, "test -backend native std/") || !mac && why == "ready" {
					t.Errorf("%s: unexpected native Mac check: %s", way, line)
				}
			}
			if strings.HasSuffix(why, " is not in this version") {
				missing = append(missing, name)
				continue
			}
			for _, path := range script.FindAllString(command, -1) {
				if _, err := os.Stat(filepath.Join("../..", path)); err != nil {
					t.Errorf("%s: %v", name, err)
				}
			}
			if !strings.Contains(command, "go test") {
				continue
			}
			var tests strings.Builder
			for _, m := range pkg.FindAllStringSubmatch(command, -1) {
				files, err := filepath.Glob(filepath.Join("../..", m[1], "*_test.go"))
				if err != nil || len(files) == 0 {
					t.Errorf("%s: the package ./%s has no tests (%v)", name, m[1], err)
				}
				for _, file := range files {
					text, err := os.ReadFile(file)
					if err != nil {
						t.Fatal(err)
					}
					tests.Write(text)
				}
			}
			for _, test := range word.FindAllString(command, -1) {
				if !strings.Contains(tests.String(), "\nfunc "+test) {
					t.Errorf("%s: there is no test %s", name, test)
				}
			}
		}
		for _, target := range build.Targets() {
			if !seen["target-"+strings.ReplaceAll(target, "/", "-")] {
				t.Errorf("%q: no evidence row for %s", args, target)
			}
		}
		for _, required := range []string{"macos-native", "macos-c", "macos-intel", "coverage-std"} {
			if !seen[required] {
				t.Errorf("%q: missing %s", args, required)
			}
		}
		if len(missing) > 0 {
			t.Errorf("%q: the table names what is not there: %v", args, missing)
		}
	}
}

// TestEvidenceQuick runs a few checks of the real table in their short form, with a
// tool hidden from the path and with one that is made to fail. The others are what
// go test runs already, under the names of their tests, and a run of all of them is in
// the proof of step 33.3.
// covers: VR-2108
func TestEvidenceQuick(t *testing.T) {
	if os.Getenv("VAREMARA_EVIDENCE") != "" {
		t.Skip("scripts/evidence.sh runs this test, and does not run inside of itself")
	}
	const hidden = "golangci-lint"
	env := []string{"EVIDENCE_TEST_FAIL=format", "PATH=" + pathWithout(t, hidden)}
	code, printed, summary, dir := evidence(t, env, "-quick", "-only", "format vet lint rewrites")
	if code != 1 {
		t.Errorf("exit code %d, want 1\n%s", code, printed)
	}
	for _, want := range []string{
		"| lint | all of it | " + hidden + " is not installed |\n",
		"| ddc | all of it | left out with -only |\n",
		"| format | failed | exit code 1: EVIDENCE_TEST_FAIL is set",
		"| lint | not done | " + hidden + " is not installed |",
		"| vet | passed |",
		"| rewrites | passed | cases that passed: ",
	} {
		if !strings.Contains(summary, want) {
			t.Errorf("the summary has no %q", want)
		}
	}
	tools, err := os.ReadFile(filepath.Join(dir, "TOOLS.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(tools), "\n"+hidden+": not installed\n") || !regexp.MustCompile(`(?m)^go: go version go1\.`).Match(tools) {
		t.Errorf("TOOLS.txt:\n%s", tools)
	}
	if runtime.GOOS == "darwin" && bytes.Contains(tools, []byte(":  (")) {
		t.Errorf("a tool of this Mac stands in TOOLS.txt without its version:\n%s", tools)
	}
	if t.Failed() {
		t.Logf("the script prints:\n%s\nthe summary:\n%s", printed, summary)
	}
}

// TestScriptsWithoutTheirTools: a script of the evidence whose tool is not installed
// ends with 77 and says which, and one that found something wrong with 1 all the same.
// covers: VR-1913 VR-1914 VR-3284 VR-3358
func TestScriptsWithoutTheirTools(t *testing.T) {
	dir := t.TempDir()
	write := func(name, text string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	run := func(result string) string {
		return `{"Time":"","Action":"` + result + `","Package":"e2e","Test":"TestRun/programs/3.5-wrap/gcc-strict","Elapsed":1}` + "\n"
	}
	// What the test of the programs writes when it comes to its end.
	const ended = `{"Action":"pass","Package":"e2e","Test":"TestRun","Elapsed":1}` + "\n"
	same, differs := write("same.json", run("pass")+ended), write("differs.json", run("fail")+ended)
	skipped := write("skipped.txt", "--- PASS: TestEveryProgram (1.00s)\n=== NAME  TestEveryC\n    testbuild.go:87: gcc is not installed\n--- SKIP: TestEveryC (0.00s)\n")
	failed := write("failed.txt", "--- FAIL: TestEveryProgram (1.00s)\n    testbuild.go:87: gcc is not installed\n--- SKIP: TestEveryC (0.00s)\n")
	for _, tt := range []struct {
		name, hidden string
		script       string
		args         []string
		exit         int
		want         string // the end of what it prints
	}{
		{"smith", "gcc", "smith.sh", []string{"-programs", "1", "-ways", "native gcc"}, 77, "smith.sh: gcc is not installed (-ways names the ways to take)\n"},
		{"smith for arm64", "qemu-aarch64-static", "smith.sh", []string{"-programs", "1", "-ways", "native native-arm64"}, 77, "smith.sh: qemu-aarch64-static is not installed (-ways names the ways to take)\n"},
		{"the changes of the generator for arm64", "qemu-aarch64-static", "mutants.sh", []string{"internal/native/arm64"}, 77, "mutants.sh: qemu-aarch64-static is not installed\n"},
		{"smith for RISC-V", "qemu-riscv64-static", "smith.sh", []string{"-programs", "1", "-ways", "native native-riscv64"}, 77, "smith.sh: qemu-riscv64-static is not installed (-ways names the ways to take)\n"},
		{"the changes of the generator for RISC-V", "qemu-riscv64-static", "mutants.sh", []string{"internal/native/riscv64"}, 77, "mutants.sh: qemu-riscv64-static is not installed\n"},
		{"strict C", "clang-tidy", "strict-c.sh", []string{"-from", same}, 77, "strict-c.sh: not all of it was done: not installed: clang-tidy\n"},
		{"strict C with a difference", "clang-tidy", "strict-c.sh", []string{"-from", differs}, 1, "clang-tidy is not installed: the C was not read by it\n"},
		{"the validator", "gcc", "validation.sh", []string{"-from", skipped}, 77, "validation.sh: not done: gcc is not installed\n"},
		{"the validator with a failure", "gcc", "validation.sh", []string{"-from", failed}, 1, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			for _, tool := range []string{"gcc", "clang", "clang-tidy"} {
				if _, err := exec.LookPath(tool); err != nil && tool != tt.hidden {
					t.Skipf("%s is not installed: another tool than the one of the test is missing", tool)
				}
			}
			cmd := exec.Command(filepath.Join("../../scripts", tt.script), tt.args...)
			path := pathWithout(t, tt.hidden)
			if tt.script == "mutants.sh" && tt.hidden == "qemu-aarch64-static" {
				// Apple silicon runs these mutants directly. Simulate the
				// Linux host that needs the missing emulator on every machine.
				bin := t.TempDir()
				const goEnv = "#!/bin/sh\ncase \"$1 $2\" in\n'env GOHOSTOS') echo linux ;;\n'env GOHOSTARCH') echo amd64 ;;\n*) exit 2 ;;\nesac\n"
				if err := os.WriteFile(filepath.Join(bin, "go"), []byte(goEnv), 0o755); err != nil {
					t.Fatal(err)
				}
				path = bin + string(os.PathListSeparator) + path
			}
			cmd.Env = append(os.Environ(), "PATH="+path)
			out, err := cmd.CombinedOutput()
			if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != tt.exit || !strings.HasSuffix(string(out), tt.want) {
				t.Errorf("%v, want the exit code %d and at the end %q\n%s", err, tt.exit, tt.want, out)
			}
		})
	}
}

// pathWithout returns the path without the tool: a directory that has it is replaced by
// one with links to the other files of it.
func pathWithout(t *testing.T, tool string) string {
	t.Helper()
	var dirs []string
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		if _, err := os.Stat(filepath.Join(dir, tool)); err != nil {
			dirs = append(dirs, dir)
			continue
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		links := t.TempDir()
		for _, entry := range entries {
			if entry.Name() == tool {
				continue
			}
			if err := os.Symlink(filepath.Join(dir, entry.Name()), filepath.Join(links, entry.Name())); err != nil {
				t.Fatal(err)
			}
		}
		dirs = append(dirs, links)
	}
	return strings.Join(dirs, string(os.PathListSeparator))
}
