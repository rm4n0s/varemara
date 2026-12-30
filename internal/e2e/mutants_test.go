package e2e

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/testutil"
)

// scriptLimit is how many seconds a script of scripts may take in a test, against
// one that hangs, which would hold the whole run and stay behind when it ends. The
// tests of a package, which scripts/mutants.sh runs for one change, took more
// than five minutes on a Mac with other work.
const scriptLimit = 1800

// TestMutantsScript runs scripts/mutants.sh for the first change of the writers of
// object files and debug information, and checks what it prints; and that every program
// of cmd/mutants/programs.txt is there.
// covers: VR-2008 VR-2009
func TestMutantsScript(t *testing.T) {
	const script = "../../scripts/mutants.sh"
	programs, err := os.ReadFile("../../cmd/mutants/programs.txt")
	if err != nil {
		t.Fatal(err)
	}
	names := strings.Fields(string(programs))
	if len(names) != 30 {
		t.Errorf("programs.txt has %d programs, want 30", len(names))
	}
	for _, name := range names {
		if _, err := os.Stat(filepath.Join(runDir, name, "main.vare")); err != nil {
			t.Error(err)
		}
	}
	for _, args := range [][]string{{}, {"internal/lower"}, {"internal/asm", "-sample"}, {"internal/asm", "-sample", "x"}, {"internal/asm", "-only"}, {"internal/asm", "-x"}, {"internal/asm", "-test"}, {"internal/asm", "-test", "true", "-record"}} {
		out, err := exec.Command(script, args...).CombinedOutput()
		if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 2 || !bytes.HasPrefix(out, []byte("scripts/mutants.sh <package>")) {
			t.Errorf("%q: %v\n%s", args, err, out)
		}
	}
	if err := exec.Command("git", "rev-parse", "--git-dir").Run(); err != nil {
		t.Skip("the tree is no git repository: the script keeps its verdicts in one")
	}
	var stdout, stderr bytes.Buffer
	// (The systems without systemd-run have no limit.)
	// The tests of a change run without a limit of their own (-timeout 0), so the
	// script gets one here: a run that hangs would stay behind when this test ends.
	cmd := testutil.Timed(t, scriptLimit, script, "internal/obj", "-sample", "100000", "-jobs", "1", "-again", "-memory", "0")
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err = cmd.Run()
	if err != nil && cmd.ProcessState == nil {
		t.Fatal(err)
	}
	if testutil.TimedOut(cmd.ProcessState) {
		t.Fatalf("the script did not end in %d seconds\n%s", scriptLimit, stderr.String())
	}
	if err != nil && cmd.ProcessState.ExitCode() != 1 {
		t.Fatalf("%v\n%s", err, stderr.String())
	}
	if !regexp.MustCompile(`^mutants: 1   killed: [01]   alive: [01]   the same program, by review: [01]\nkilled: [0-9.]+% of [01]( \(floor: \d+%\))?\n$`).MatchString(stdout.String()) {
		t.Errorf("the script prints:\n%s\n%s", stdout.String(), stderr.String())
	}
	// Another command in place of the tests: it says how many it notices, and no
	// floor is asked of it.
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	// Compare whichever file the mutator selected with its original. Only a
	// difference (cmp exit 1) kills the mutant.
	const detectsChange = `if [ -n "$MUTANT_FILE" ]; then
	cmp -s "$MUTANT_FILE" "$VAREMARA_MUTANT_ROOT/$MUTANT_FILE"
	[ "$?" -ne 1 ]
fi`
	for command, want := range map[string]string{
		"true":        "mutants: 1   killed: 0   alive: 1   the same program, by review: 0\nkilled: 0.0% of 1\n",
		detectsChange: "mutants: 1   killed: 1   alive: 0   the same program, by review: 0\nkilled: 100.0% of 1\n",
	} {
		cmd := exec.Command(script, "internal/obj", "-test", command, "-sample", "100000", "-jobs", "1", "-again", "-memory", "0")
		cmd.Env = append(os.Environ(), "VAREMARA_MUTANT_ROOT="+root)
		out, err := cmd.Output()
		if err != nil || string(out) != want {
			t.Errorf("-test %q: %v\n%s", command, err, out)
		}
	}
}

// TestNotDone: a script that measures something and cannot do it here ends with 77,
// and its last line says why.
func TestNotDone(t *testing.T) {
	tools := t.TempDir()
	write := func(name, text string) {
		if err := os.WriteFile(filepath.Join(tools, name), []byte("#!/bin/sh\n"+text), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	write("systemd-run", "exit 1\n")
	write("go", "echo '=== RUN   TestFaults'; echo '    testbuild.go:7: the native backend is for linux on amd64'; echo '--- SKIP: TestFaults (0.00s)'; echo PASS\n")
	type call struct {
		script string
		args   []string
		want   string
	}
	calls := []call{{"check-faults.sh", nil, "check-faults.sh: not done: the native backend is for linux on amd64\n"}}
	if runtime.GOOS == "linux" {
		calls = append(calls, call{"mutants.sh", []string{"internal/asm"}, "mutants.sh: systemd-run cannot limit the memory of a command here: -memory 0 runs without a limit\n"})
	} else {
		// There the script holds a command to its memory with ulimit, and asks no
		// systemd-run: with the go of this test it would go on.
		t.Logf("mutants.sh is not asked what it says when systemd-run fails: this system is %s, which has none", runtime.GOOS)
	}
	if _, err := exec.LookPath("qemu-aarch64-static"); err != nil {
		calls = append(calls, call{"mutants.sh", []string{"internal/native/arm64"}, "mutants.sh: qemu-aarch64-static is not installed\n"})
	}
	for _, tt := range calls {
		cmd := exec.Command("../../scripts/"+tt.script, tt.args...)
		cmd.Env = append(os.Environ(), "PATH="+tools+string(os.PathListSeparator)+os.Getenv("PATH"))
		out, err := cmd.CombinedOutput()
		if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 77 || string(out) != tt.want {
			t.Errorf("%s: %v\n%s", tt.script, err, out)
		}
	}
}

// TestValidatorAlone runs scripts/validator-alone.sh with a compiler and a validator
// that are small scripts: it tells what varecheck reports from what the compiler
// itself fails at.
func TestValidatorAlone(t *testing.T) {
	const script = "../../scripts/validator-alone.sh"
	for _, args := range [][]string{{}, {"asm"}, {"c", "-log"}, {"c", "-x", "y"}, {"native", "-log", "x", "y"}, {"c", "-right"}} {
		out, err := exec.Command(script, args...).CombinedOutput()
		if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 2 || !bytes.HasPrefix(out, []byte("usage: scripts/validator-alone.sh native|c")) {
			t.Errorf("%q: %v\n%s", args, err, out)
		}
	}
	// The compiler asks the validator -version and then to compare; it fails at the
	// programs that $FAILS matches, and the validator reports those of $REPORTS.
	const tool = `#!/bin/sh
[ "$1" = build ] && [ "$2" = -o ] || exit 1
case $4 in
./cmd/varemara) cat >"$3" <<'X'
#!/bin/sh
for dir; do :; done
echo "$*" >>"$ASKED"
echo "$dir" | grep -q "$FAILS" && { echo "panic: here"; exit 2; }
out=$(mktemp)
echo "$dir" | grep -q "$OTHER" && echo other >"$out"
validator=$(dirname "$0")/varecheck
"$validator" -version | grep -q '^varecheck 1$' || exit 1
"$validator" -lowered "$dir" -c "$out"
rm "$out"
X
;;
./cmd/varecheck) cat >"$3" <<'X'
#!/bin/sh
[ "$1" = -version ] && { echo "varecheck 1"; exit 0; }
echo compared >>"$ASKED.varecheck"
echo "$2" | grep -q "$REPORTS" && { echo "f: not shown"; exit 1; }
exit 0
X
;;
esac
chmod +x "$3"
`
	tools := t.TempDir()
	if err := os.WriteFile(filepath.Join(tools, "go"), []byte(tool), 0o755); err != nil {
		t.Fatal(err)
	}
	const none = "^$"
	right := filepath.Join(t.TempDir(), "right")
	for _, tt := range []struct {
		name, backend, fails, reports, other string
		right                                string // the directory of -right
		code                                 int
		want                                 string
		compared                             int // how often varecheck runs, with the code 0
	}{
		{"nothing is wrong", "native", none, none, none, "", 0, "", 30},
		{"varecheck reports a program", "c", none, "5.2-defer", none, "", 1, "reported\t5.2-defer: f: not shown\n", 0},
		{"the compiler fails at one", "native", "3.5-wrap", none, none, "", 0, "failed\t3.5-wrap: panic: here\n", 29},
		{"varecheck reports one, and the compiler fails at another", "native", "16.3-asm", "9.4-counter", none, "", 1, "reported\t9.4-counter: f: not shown\n", 0},
		{"the right output is kept", "c", none, none, none, right, 0, "", 30},
		{"the same output again", "c", none, none, none, right, 0, "", 0},
		{"another output, and nothing to report", "c", none, none, "3.5-shifts", right, 0, "changed\t3.5-shifts\n", 1},
		{"another output that is reported", "c", none, "3.5-shifts", "3.5-shifts", right, 1, "reported\t3.5-shifts: f: not shown\n", 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			log, asked := filepath.Join(dir, "log"), filepath.Join(dir, "asked")
			args := []string{tt.backend, "-log", log}
			if tt.right != "" {
				args = append(args, "-right", tt.right)
			}
			cmd := exec.Command(script, args...)
			cmd.Env = append(os.Environ(), "PATH="+tools+string(os.PathListSeparator)+os.Getenv("PATH"), "FAILS="+tt.fails, "REPORTS="+tt.reports, "OTHER="+tt.other, "ASKED="+asked)
			out, err := cmd.Output()
			code := 0
			if exit, ok := err.(*exec.ExitError); ok {
				code = exit.ExitCode()
			} else if err != nil {
				t.Fatal(err)
			}
			said, err := os.ReadFile(log)
			if err != nil && !os.IsNotExist(err) {
				t.Fatal(err)
			}
			if code != tt.code || string(out) != tt.want || string(said) != tt.want {
				t.Errorf("exit code %d, want %d\nit prints %q\nthe log has %q\nwant %q", code, tt.code, out, said, tt.want)
			}
			calls, err := os.ReadFile(asked)
			if err != nil {
				t.Fatal(err)
			}
			for call := range strings.Lines(string(calls)) {
				if !strings.HasPrefix(call, "build -checked -backend "+tt.backend+" ") {
					t.Errorf("the compiler is asked %q", call)
				}
			}
			if n := bytes.Count(calls, []byte("\n")); tt.code == 0 && n != 30 {
				t.Errorf("the compiler is asked for %d programs", n)
			}
			compared, err := os.ReadFile(asked + ".varecheck")
			if err != nil && !os.IsNotExist(err) {
				t.Fatal(err)
			}
			if n := bytes.Count(compared, []byte("\n")); tt.code == 0 && n != tt.compared {
				t.Errorf("varecheck compares %d programs, want %d", n, tt.compared)
			}
		})
	}
}
