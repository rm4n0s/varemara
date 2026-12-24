package e2e

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/rm4n0s/varemara/internal/testutil"
)

// fuzzDir holds the packages with a fuzz function that "varemara test -fuzz" runs
// (step 42.11, SPEC §25.4): one directory each.
const fuzzDir = "../../testdata/fuzzrun"

// fuzzOutcome is what one run of the compiler said.
type fuzzOutcome struct {
	stdout, stderr string
	exit           int
	took           time.Duration
}

// fuzzRun runs "varemara test" with the flags in the package dir, as a command of the
// shell would, for limit seconds at most, and returns what it said.
func fuzzRun(t *testing.T, compiler, dir string, limit int, flags ...string) fuzzOutcome {
	t.Helper()
	cmd := testutil.Timed(t, limit, compiler, append(append([]string{"test"}, flags...), ".")...)
	cmd.Dir = dir
	// The programs that the compiler makes and starts are in a directory of the
	// test, so that noneLeft can tell them from those of others.
	cmd.Env = append(testutil.CompilerEnv(compiler), "TMPDIR="+filepath.Dir(dir))
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	start := time.Now()
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	_ = cmd.Wait() // an exit code that is not 0 is an answer
	return fuzzOutcome{stdout.String(), stderr.String(), testutil.ExitCode(cmd.ProcessState), time.Since(start)}
}

// copyPackage copies the package of testdata/fuzzrun/<name> to a directory of the
// test: a run writes its failing inputs into the directory of the package.
func copyPackage(t *testing.T, name string) string {
	t.Helper()
	src := filepath.Join(fuzzDir, name)
	dst := filepath.Join(t.TempDir(), name)
	err := filepath.WalkDir(src, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(dst, rel), 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dst, rel), data, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	return dst
}

// noneLeft fails the test when a process of the run is still there: every program
// that the compiler started is in a directory below the one of the package.
func noneLeft(t *testing.T, dir string) {
	t.Helper()
	out, _ := exec.Command("pgrep", "-f", filepath.Dir(dir)).Output()
	if len(bytes.TrimSpace(out)) > 0 {
		t.Errorf("processes are left after the run in %s: %s", dir, out)
	}
}

// fuzzVariants returns the variants in which a fixture runs: the ones of every
// test program, and the thread sanitizer for a directory with a file tsan.
func fuzzVariants(t *testing.T, dir string) []testutil.Variant {
	t.Helper()
	var list []testutil.Variant
	for _, v := range testutil.Variants(t) {
		if v.For(dir) && !v.Vectors {
			list = append(list, v)
		}
	}
	if len(list) == 0 {
		t.Skip("no variant to build the tests with")
	}
	return list
}

// TestFuzzFindsThePanic: a fuzz function with a panic behind three conditions on the
// input is found within 30 seconds with -fuzzseed 1; the input is made small and written
// to testdata/fuzz/FuzzParse; the next "varemara test" without -fuzz fails with that file; the same seed gives the same file again; and nothing is left.
// covers: VR-2313 VR-2335
func TestFuzzFindsThePanic(t *testing.T) {
	testutil.NeedRuntime(t)
	compiler := testutil.BuildCompiler(t)
	fixture := filepath.Join(fuzzDir, "42.11-panic")
	for _, v := range fuzzVariants(t, fixture) {
		t.Run(v.Name, func(t *testing.T) {
			t.Parallel()
			dir := copyPackage(t, "42.11-panic")
			flags := append(append([]string{}, v.Flags...), "-fuzz", "FuzzParse", "-fuzztime", "30s", "-fuzzseed", "1")
			out := fuzzRun(t, compiler, dir, 400, flags...)
			if out.exit != 1 {
				t.Fatalf("exit code %d, want 1; stdout:\n%s\nstderr:\n%s", out.exit, out.stdout, out.stderr)
			}
			for _, want := range []string{"--- FAIL: FuzzParse (", "panic: index out of range [2] with length 0", "    Failing input written to testdata/fuzz/FuzzParse/", "\nFAIL\nFAIL\texample.org/panic\n"} {
				if !strings.Contains(out.stdout, want) {
					t.Errorf("the output has no %q:\n%s", want, out.stdout)
				}
			}
			files, err := filepath.Glob(filepath.Join(dir, "testdata", "fuzz", "FuzzParse", "*"))
			if err != nil || len(files) != 1 {
				t.Fatalf("the files of the failing inputs: %v, %v", files, err)
			}
			data, err := os.ReadFile(files[0])
			if err != nil {
				t.Fatal(err)
			}
			if string(data) != "go test fuzz v1\nstring(\"FUZ\")\n" {
				t.Errorf("the failing input is %q, want string(\"FUZ\")", data)
			}
			if len(filepath.Base(files[0])) != 8 {
				t.Errorf("the name of the file is %q, want 8 digits of the hash", filepath.Base(files[0]))
			}
			// From now on the file is an input of every run of the tests.
			again := fuzzRun(t, compiler, dir, 400, append(append([]string{}, v.Flags...), "-v")...)
			if again.exit == 0 || !strings.Contains(again.stdout+again.stderr, "panic: index out of range [2] with length 0") || !strings.Contains(again.stdout, "=== RUN   FuzzParse/"+filepath.Base(files[0])+"\n") {
				t.Errorf("the next test: exit code %d, stdout:\n%s\nstderr:\n%s", again.exit, again.stdout, again.stderr)
			}
			// The same seed, the same input: in another copy of the package.
			other := copyPackage(t, "42.11-panic")
			if second := fuzzRun(t, compiler, other, 120, flags...); second.exit != 1 {
				t.Errorf("the second run: exit code %d\n%s", second.exit, second.stdout)
			}
			files2, _ := filepath.Glob(filepath.Join(other, "testdata", "fuzz", "FuzzParse", "*"))
			if len(files2) != 1 || filepath.Base(files2[0]) != filepath.Base(files[0]) {
				t.Errorf("the second run wrote %v, the first %v", files2, files)
			}
			noneLeft(t, dir)
			noneLeft(t, other)
		})
	}
}

// TestFuzzCannotFail: a fuzz function that cannot fail ends with PASS after -fuzztime 2s, with
// the lines of progress; -fuzz that names two functions, or none, is a mistake; and nothing
// is left.
func TestFuzzCannotFail(t *testing.T) {
	testutil.NeedRuntime(t)
	compiler := testutil.BuildCompiler(t)
	fixture := filepath.Join(fuzzDir, "42.11-clean")
	for _, v := range fuzzVariants(t, fixture) {
		t.Run(v.Name, func(t *testing.T) {
			t.Parallel()
			dir := copyPackage(t, "42.11-clean")
			flags := append(append([]string{}, v.Flags...), "-fuzz", "FuzzCount", "-fuzztime", "2s", "-fuzzseed", "5")
			out := fuzzRun(t, compiler, dir, 400, flags...)
			if out.exit != 0 || !strings.HasSuffix(out.stdout, "PASS\nok  \texample.org/clean\n") || !strings.Contains(out.stdout, "fuzz: elapsed: ") || !strings.Contains(out.stdout, ", execs: ") {
				t.Errorf("exit code %d, stdout:\n%s\nstderr:\n%s", out.exit, out.stdout, out.stderr)
			}
			if files, _ := filepath.Glob(filepath.Join(dir, "testdata", "fuzz", "*", "*")); len(files) != 0 {
				t.Errorf("files were written: %v", files)
			}
			// A number of runs ends it too.
			byCount := fuzzRun(t, compiler, dir, 400, append(append([]string{}, v.Flags...), "-fuzz", "FuzzOther", "-fuzztime", "300x", "-fuzzseed", "2")...)
			if byCount.exit != 0 || !strings.Contains(byCount.stdout, "execs: 301 ") && !strings.Contains(byCount.stdout, "execs: 300 ") {
				t.Errorf("300x: exit code %d, stdout:\n%s\nstderr:\n%s", byCount.exit, byCount.stdout, byCount.stderr)
			}
			if v.Native {
				for _, tt := range []struct{ pattern, want string }{{"Fuzz", "matches more than one fuzz function"}, {"Nothing", "no fuzz function"}} {
					bad := fuzzRun(t, compiler, dir, 400, append(append([]string{}, v.Flags...), "-fuzz", tt.pattern, "-fuzztime", "1s")...)
					if bad.exit != 2 || !strings.Contains(bad.stderr, tt.want) {
						t.Errorf("-fuzz %s: exit code %d, stderr:\n%s", tt.pattern, bad.exit, bad.stderr)
					}
				}
			}
			noneLeft(t, dir)
		})
	}
}

// TestFuzzKinds: a function with a text, a number, a boolean and bytes; the input that fails is made small in each of them, and written in Go's format.
// covers: VR-2313
func TestFuzzKinds(t *testing.T) {
	testutil.NeedRuntime(t)
	compiler := testutil.BuildCompiler(t)
	fixture := filepath.Join(fuzzDir, "42.11-kinds")
	for _, v := range fuzzVariants(t, fixture) {
		t.Run(v.Name, func(t *testing.T) {
			t.Parallel()
			dir := copyPackage(t, "42.11-kinds")
			flags := append(append([]string{}, v.Flags...), "-fuzz", "FuzzCheck", "-fuzztime", "30s", "-fuzzseed", "1")
			out := fuzzRun(t, compiler, dir, 400, flags...)
			if out.exit != 1 || !strings.Contains(out.stdout, "kinds_test.vare:9: Check(\"!\", 101, true) failed\n") {
				t.Fatalf("exit code %d, stdout:\n%s\nstderr:\n%s", out.exit, out.stdout, out.stderr)
			}
			files, _ := filepath.Glob(filepath.Join(dir, "testdata", "fuzz", "FuzzCheck", "*"))
			if len(files) != 1 {
				t.Fatalf("files: %v", files)
			}
			data, err := os.ReadFile(files[0])
			if err != nil {
				t.Fatal(err)
			}
			if want := "go test fuzz v1\nstring(\"!\")\nint(101)\nbool(true)\n[]byte(\"\")\n"; string(data) != want {
				t.Errorf("the failing input is:\n%s\nwant:\n%s", data, want)
			}
			noneLeft(t, dir)
		})
	}
}

// TestFuzzThreads: the counters of a program whose threads run the same code are added to
// by all of them, and the thread sanitizer sees no race (the directory has a file tsan).
func TestFuzzThreads(t *testing.T) {
	testutil.NeedRuntime(t)
	compiler := testutil.BuildCompiler(t)
	fixture := filepath.Join(fuzzDir, "42.11-threads")
	for _, v := range fuzzVariants(t, fixture) {
		t.Run(v.Name, func(t *testing.T) {
			t.Parallel()
			dir := copyPackage(t, "42.11-threads")
			flags := append(append([]string{}, v.Flags...), "-fuzz", "FuzzSum", "-fuzztime", "3s", "-fuzzseed", "3")
			out := fuzzRun(t, compiler, dir, 180, flags...)
			if out.exit != 0 || !strings.HasSuffix(out.stdout, "PASS\nok  \texample.org/threads\n") || strings.Contains(out.stdout+out.stderr, "ThreadSanitizer") {
				t.Errorf("exit code %d, stdout:\n%s\nstderr:\n%s", out.exit, out.stdout, out.stderr)
			}
			noneLeft(t, dir)
		})
	}
}

// TestFuzzNoisy: a fuzz function that writes more than 64 KB to its standard error output (a
// pipe holds that much) passes after -fuzztime 2s, like one that is silent: the tool reads what
// the worker writes while it runs, so the worker is never stopped by a full pipe and taken for a
// crash, and no failing input is written.
func TestFuzzNoisy(t *testing.T) {
	testutil.NeedRuntime(t)
	compiler := testutil.BuildCompiler(t)
	fixture := filepath.Join(fuzzDir, "42.11-noisy")
	for _, v := range fuzzVariants(t, fixture) {
		t.Run(v.Name, func(t *testing.T) {
			t.Parallel()
			dir := copyPackage(t, "42.11-noisy")
			flags := append(append([]string{}, v.Flags...), "-fuzz", "FuzzNoisy", "-fuzztime", "2s", "-fuzzseed", "1")
			out := fuzzRun(t, compiler, dir, 400, flags...)
			if out.exit != 0 || !strings.HasSuffix(out.stdout, "PASS\nok  \texample.org/noisy\n") || strings.Contains(out.stdout, "did not end in") {
				t.Errorf("exit code %d, stdout:\n%s\nstderr:\n%s", out.exit, out.stdout, out.stderr)
			}
			if files, _ := filepath.Glob(filepath.Join(dir, "testdata", "fuzz", "*", "*")); len(files) != 0 {
				t.Errorf("files were written: %v", files)
			}
			noneLeft(t, dir)
		})
	}
}

// TestFuzzQuiet: a fuzz function whose code prints to its standard output with no end of line
// passes after -fuzztime 2s: what the worker answers is not joined to that text, and no failing
// input is written.
func TestFuzzQuiet(t *testing.T) {
	testutil.NeedRuntime(t)
	compiler := testutil.BuildCompiler(t)
	fixture := filepath.Join(fuzzDir, "42.11-quiet")
	for _, v := range fuzzVariants(t, fixture) {
		t.Run(v.Name, func(t *testing.T) {
			t.Parallel()
			dir := copyPackage(t, "42.11-quiet")
			flags := append(append([]string{}, v.Flags...), "-fuzz", "FuzzQuiet", "-fuzztime", "2s", "-fuzzseed", "1")
			out := fuzzRun(t, compiler, dir, 400, flags...)
			if out.exit != 0 || !strings.HasSuffix(out.stdout, "PASS\nok  \texample.org/quiet\n") || strings.Contains(out.stdout, "did not end in") {
				t.Errorf("exit code %d, stdout:\n%s\nstderr:\n%s", out.exit, out.stdout, out.stderr)
			}
			if files, _ := filepath.Glob(filepath.Join(dir, "testdata", "fuzz", "*", "*")); len(files) != 0 {
				t.Errorf("files were written: %v", files)
			}
			noneLeft(t, dir)
		})
	}
}

// TestFuzzToolRace: the tests of tools/fuzz that start threads (the timer of an input calls
// expired on a thread of its own while the tool points it at the next process) run under the
// thread sanitizer, which reports no race.
func TestFuzzToolRace(t *testing.T) {
	const cc = "clang"
	testutil.NeedRuntime(t)
	testutil.NeedThreadSanitizer(t, cc)
	compiler := testutil.BuildCompiler(t)
	cmd := testutil.Timed(t, 300, compiler, "test", "-backend", "c", "-cc", cc, "-sanitize-threads", "-run", "TestWatchedRace", filepath.Join("..", "..", "tools", "fuzz"))
	cmd.Env = testutil.CompilerEnv(compiler)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	out := stdout.String() + stderr.String()
	if err != nil || !strings.Contains(stdout.String(), "PASS\nok  \t") || strings.Contains(out, "ThreadSanitizer") {
		t.Errorf("the tests under the thread sanitizer: %v\n%s", err, out)
	}
}

// pgrepLines returns the flag that asks pgrep for the processes whose command
// line has a text, each with its number and that line. The -a of Linux means the
// ancestors of pgrep on a Mac, where -l does this.
func pgrepLines() string {
	if runtime.GOOS == "darwin" {
		return "-lf"
	}
	return "-af"
}

// TestPids: a process is found by a word of its command line, with its number in
// front, and is not found when it has ended.
func TestPids(t *testing.T) {
	word := filepath.Base(filepath.Dir(t.TempDir())) + "-word"
	cmd := exec.Command("sh", "-c", "read line; exit 0", word)
	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	found := pids(word)
	if err := in.Close(); err != nil {
		t.Error(err)
	}
	if err := cmd.Wait(); err != nil {
		t.Error(err)
	}
	if len(found) != 1 || !strings.HasPrefix(found[0], strconv.Itoa(cmd.Process.Pid)+" ") || !strings.Contains(found[0], word) {
		t.Errorf("process %d with the word %s: found %q", cmd.Process.Pid, word, found)
	}
	if left := pids(word); len(left) > 0 {
		t.Errorf("the process has ended, and there is %q", left)
	}
}

// pids returns the processes whose command line has the text, one line each.
func pids(text string) []string {
	out, _ := exec.Command("pgrep", pgrepLines(), text).Output()
	var lines []string
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

// notBuilding returns the lines of pids without the processes of a build through C:
// the C compiler, and what it starts, read the files of a varemara-build-* directory.
func notBuilding(lines []string) []string {
	return slices.DeleteFunc(slices.Clone(lines), func(line string) bool { return strings.Contains(line, "/varemara-build-") })
}

// TestNotBuilding: the tool and its worker are told from a C compiler that writes the
// program of the tests into the directory of the same run.
func TestNotBuilding(t *testing.T) {
	const tool, worker = "10 /cache/bin/fuzz -dir /t/003/varemara-fuzz-1", "11 /t/003/varemara-fuzz-1/tests -worker"
	lines := []string{
		"8 clang -O0 -o /t/003/varemara-fuzz-1/tests /t/003/varemara-build-2/program.c", tool,
		"9 /usr/bin/clang -cc1 -o /t/003/program-1.o /t/003/varemara-build-2/program.c", worker,
	}
	if got, want := notBuilding(lines), []string{tool, worker}; !slices.Equal(got, want) {
		t.Errorf("the processes that build nothing are %q, want %q", got, want)
	}
	if got := notBuilding(lines[:1]); len(got) > 0 {
		t.Errorf("a C compiler counts as a process of the run: %q", got)
	}
}

// TestFuzzSignal: a SIGTERM to "varemara test -fuzz" in the middle of a run ends the tool and its worker too (they are a process group of their own, which the compiler ends), the compiler
// exits with 143 (128 plus the signal), and the directory /tmp/varemara-fuzz-* that it made is gone.
// covers: VR-2333
func TestFuzzSignal(t *testing.T) {
	testutil.NeedRuntime(t)
	compiler := testutil.BuildCompiler(t)
	fixture := filepath.Join(fuzzDir, "42.11-clean")
	v := fuzzVariants(t, fixture)[0]
	dir := copyPackage(t, "42.11-clean")
	tmp := filepath.Dir(dir)
	args := append(append([]string{"test"}, v.Flags...), "-fuzz", "FuzzCount", "-fuzztime", "120s", "-fuzzseed", "5", ".")
	cmd := exec.Command(compiler, args...)
	cmd.Dir = dir
	cmd.Env = append(testutil.CompilerEnv(compiler), "TMPDIR="+tmp)
	// Files, not pipes: a tool that is left holds a pipe open, and Wait would wait for it too.
	outFile, err := os.Create(filepath.Join(t.TempDir(), "stdout"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = outFile.Close() }()
	cmd.Stdout, cmd.Stderr = outFile, outFile
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	output := func() string {
		data, _ := os.ReadFile(outFile.Name())
		return string(data)
	}
	finished := make(chan struct{})
	go func() {
		_ = cmd.Wait()
		close(finished)
	}()
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		for _, line := range pids(tmp) {
			if pid, _, ok := strings.Cut(line, " "); ok {
				_ = exec.Command("kill", "-KILL", pid).Run()
			}
		}
	})
	// The tool and its worker run: both have the directory of the run in their command lines,
	// and so does the C compiler that builds the program of the tests before.
	deadline := time.Now().Add(90 * time.Second)
	for len(notBuilding(pids(tmp))) < 2 {
		select {
		case <-finished:
			t.Fatalf("the run ended before the signal:\n%s", output())
		default:
		}
		if time.Now().After(deadline) {
			t.Fatalf("no tool and no worker after 90 s: %v", pids(tmp))
		}
		time.Sleep(100 * time.Millisecond)
	}
	if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	select {
	case <-finished:
	case <-time.After(20 * time.Second):
		t.Errorf("the compiler did not end 20 s after SIGTERM")
	}
	if code := cmd.ProcessState.ExitCode(); code != 143 {
		t.Errorf("exit code %d, want 143:\n%s", code, output())
	}
	if left := pids(tmp); len(left) > 0 {
		t.Errorf("processes are left after SIGTERM: %q", left)
	}
	if dirs, _ := filepath.Glob(filepath.Join(tmp, "varemara-fuzz-*")); len(dirs) > 0 {
		t.Errorf("the work directory is left: %v", dirs)
	}
}
