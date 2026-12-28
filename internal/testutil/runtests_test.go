package testutil

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestMissingLine(t *testing.T) {
	const report = "--- FAIL: TestA (0.00s)\n    a_test.vare:3: one\n    a_test.vare:4: two\r\n--- FAIL: TestB (0.00s)\nFAIL\n"
	tests := []struct {
		name string
		want []string
		miss string
	}{
		{"no lines", nil, ""},
		{"every line", []string{"--- FAIL: TestA (0.00s)", "    a_test.vare:3: one", "    a_test.vare:4: two", "--- FAIL: TestB (0.00s)", "FAIL"}, ""},
		{"some lines, in their order", []string{"    a_test.vare:3: one", "FAIL"}, ""},
		{"a line that is not there", []string{"--- FAIL: TestC (0.00s)"}, "--- FAIL: TestC (0.00s)"},
		{"a part of a line", []string{"a_test.vare:3: one"}, "a_test.vare:3: one"},
		{"two lines in the other order", []string{"FAIL", "--- FAIL: TestA (0.00s)"}, "--- FAIL: TestA (0.00s)"},
		{"a line twice, and once in the report", []string{"FAIL", "FAIL"}, "FAIL"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := missingLine(tt.want, report); got != tt.miss {
				t.Errorf("missingLine = %q, want %q", got, tt.miss)
			}
		})
	}
}

func TestNonEmptyLines(t *testing.T) {
	if got := nonEmptyLines(nil); got != nil {
		t.Errorf("no data: %q, want nil", got)
	}
	got := nonEmptyLines([]byte("one\n\n  two\n   \nthree"))
	if len(got) != 3 || got[0] != "one" || got[1] != "  two" || got[2] != "three" {
		t.Errorf("lines: %q", got)
	}
}

func TestBuildLimit(t *testing.T) {
	tests := []struct {
		dir  string
		want string
	}{
		{"../../std/net/http", "5400"},
		{"../../std/net/http/internal/http2", "5400"},
		{"../../std/html/template", "5400"},
		{"../../examples/http", "5400"},
		{"../../tools/play", "5400"},
		{"../../std/text/template", "1800"},
		{"../../std/net/http/internal", "1800"},
		{"../../testdata/vtest/http", "1800"},
	}
	for _, tt := range tests {
		if got := buildLimit(tt.dir); got != tt.want {
			t.Errorf("buildLimit(%q) = %s, want %s", tt.dir, got, tt.want)
		}
	}
}

func TestTimeLimit(t *testing.T) {
	tests := []struct {
		dir  string
		want string
	}{
		{"../../std/net/http", "3600"},
		{"../../std/net/http/httptest", "1800"},
		{"../../std/net/http/httputil", "1800"},
		{"../../examples/http", "1800"},
		{"../../tools/play", "1800"},
		{"../../std/net/http/internal/http2", "1800"},
		{"../../std/net/http/internal/httpcommon", "1800"},
		{"../../std/net/http/cookiejar", "1800"},
		{"../../std/encoding/xml", "3600"},
		{"../../std/html/template", "1800"},
		{"../../std/vare/routes", "3600"},
		{"../../tools/routes", "3600"},
		{"../../tools/routes/internal/evidence", "1800"},
		{"../../tools/routes/internal/report", "900"},
		{"../../std/vare/types", "900"},
		{"../../std/text/template", "1800"},
		{"../../std/text/template/parse", "900"},
		{"../../std/vare/routes/internal", "900"},
		{"../../std/net/http/httptrace", "900"},
		{"../../std/image/png", "900"},
		{"../../std/internal/http2", "900"},
		{"../../std/net/http/internal", "900"},
		{"../../std/net", "900"},
		{"../../std/crypto/tls", "900"},
		{"../../testdata/vtest/http", "900"},
	}
	for _, tt := range tests {
		if got := timeLimit(tt.dir); got != tt.want {
			t.Errorf("timeLimit(%q) = %s, want %s", tt.dir, got, tt.want)
		}
	}
}

// TestEmulatedProgram: the program of tests is found behind an emulator, so a slow run
// in one is not taken for a slow build.
func TestEmulatedProgram(t *testing.T) {
	const tests = "/tmp/varemara-test-12/tests"
	list := []struct {
		name, exe string
		args      []string
		want      string
	}{
		{"an emulator", "/usr/bin/qemu-riscv64-static", []string{"/usr/bin/qemu-riscv64-static", tests, "-no-ledger"}, tests},
		{"with an option", "/usr/bin/qemu-aarch64", []string{"qemu-aarch64", "-L", "/sysroot", tests}, tests},
		{"another program in it", "/usr/bin/qemu-riscv64-static", []string{"qemu-riscv64-static", "/tmp/hello"}, "/usr/bin/qemu-riscv64-static"},
		{"no emulator", tests, []string{tests, "-v"}, tests},
		{"a program that names it", "/usr/bin/cat", []string{"cat", tests}, "/usr/bin/cat"},
	}
	for _, tt := range list {
		if got := emulatedProgram(tt.exe, tt.args); got != tt.want {
			t.Errorf("%s: %s, want %s", tt.name, got, tt.want)
		}
	}
}

// fakeCompiler writes a script that stands in for "varemara test": it runs the
// shell command body.
func fakeCompiler(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "varemara")
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

// copiedSleep returns a program that sleeps for the seconds of its argument and
// that runs from another place than its own: the sleep of the system, but on a
// Mac, which kills a copy of a program of its own, one that go builds.
func copiedSleep(t *testing.T) string {
	t.Helper()
	if !onMac {
		sleeper, err := exec.LookPath("sleep")
		if err != nil {
			t.Skip("no sleep")
		}
		return sleeper
	}
	dir := t.TempDir()
	const src = "package main\n\nimport (\n\t\"os\"\n\t\"time\"\n)\n\nfunc main() {\n\td, err := time.ParseDuration(os.Args[1] + \"s\")\n\tif err != nil {\n\t\tpanic(err)\n\t}\n\ttime.Sleep(d)\n}\n"
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	sleeper := filepath.Join(dir, "sleeper")
	if out, err := exec.Command("go", "build", "-o", sleeper, filepath.Join(dir, "main.go")).CombinedOutput(); err != nil {
		t.Fatalf("go build of a program that sleeps: %v\n%s", err, out)
	}
	return sleeper
}

// TestHungRunIsReported: a run whose program of tests is still going at the limit
// of the run is killed, with the exit code 124, and what it says tells which test
// program was running and what each of its threads waited for; a build that is
// still going at its limit is killed with the report that there was no test
// program yet; a run that ends keeps its exit code and has no report. It is the
// harness's answer to the runs of 2026-12-17 that were killed at 600 s with no
// output (QUESTIONS 570).
func TestHungRunIsReported(t *testing.T) {
	sleeper := copiedSleep(t)
	// The program of tests: a copy of sleep as <varemara-test-*>/tests, as the
	// compiler makes it, which the compiler waits for. The script takes the
	// directory for the program from its last argument, the package.
	program := func(build, run string) string {
		return fakeCompiler(t, `for a; do last="$a"; done; sleep `+build+`; d="$last"/varemara-test-x; mkdir -p "$d"; cp `+sleeper+` "$d/tests"; "$d/tests" `+run+` & wait`)
	}
	tests := []struct {
		name     string
		compiler string
		build    time.Duration // the limit of the build
		run      time.Duration // the limit of the run
		exit     int
		took     [2]time.Duration // the least and the most that the call may take
		want     []string
		not      []string
	}{
		{"hung test program", program("0", "1000"), time.Minute, 2 * time.Second, 124, [2]time.Duration{2 * time.Second, 120 * time.Second},
			[]string{"still running the program after 2s", "test program", "threads", "state and wait", "s of user time", "Load of the machine"}, nil},
		// The build takes longer than the limit of the run, as one under load
		// does: the program is then killed after the time of the run, not before.
		{"slow build, then a hung program", program("5", "1000"), time.Minute, 2 * time.Second, 124, [2]time.Duration{7 * time.Second, 120 * time.Second},
			[]string{"still running the program after 2s", "test program"}, []string{"building"}},
		{"slow build, then a program that ends", program("5", "1"), time.Minute, 2 * time.Second, 0, [2]time.Duration{6 * time.Second, 120 * time.Second}, nil, nil},
		{"hung build", fakeCompiler(t, `sleep 1000 & wait`), time.Second, time.Minute, 124, [2]time.Duration{time.Second, 120 * time.Second},
			[]string{"still building the program after 1s", "no test program"}, []string{"test program 1", "threads"}},
		{"ends", fakeCompiler(t, "exit 3"), 10 * time.Second, 10 * time.Second, 3, [2]time.Duration{0, 10 * time.Second}, nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			work, err := filepath.EvalSymlinks(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			programDir := filepath.Join(work, "varemara-test-x")
			start := time.Now()
			got := testPackageWithin(t, tt.compiler, work, Variant{Name: "fake"}, tt.build, tt.run)
			if got.Exit != tt.exit {
				t.Errorf("exit code %d, want %d; standard error output:\n%s", got.Exit, tt.exit, got.Stderr)
			}
			if took := time.Since(start); took < tt.took[0] || took > tt.took[1] {
				t.Errorf("took %v, want between %v and %v", took, tt.took[0], tt.took[1])
			}
			if tt.want == nil && len(got.Stderr) != 0 {
				t.Errorf("a run that ends has a report:\n%s", got.Stderr)
			}
			for _, w := range tt.want {
				if !strings.Contains(string(got.Stderr), w) {
					t.Errorf("the report has no %q:\n%s", w, got.Stderr)
				}
			}
			for _, w := range tt.not {
				if strings.Contains(string(got.Stderr), w) {
					t.Errorf("the report has %q:\n%s", w, got.Stderr)
				}
			}
			stack := "thread(s) with this stack"
			if why := NoAttach(); why != "" {
				stack = why // the report says why it has none
			}
			if strings.HasPrefix(tt.name, "hung test") && (have("gdb") || onMac && have("sample")) && !strings.Contains(string(got.Stderr), stack) {
				t.Errorf("gdb, or sample on a Mac, is installed and the report has no %q:\n%s", stack, got.Stderr)
			}
			// Check only processes from this fixture's directory.
			for _, p := range processes(0) {
				if filepath.Dir(p.exe) == programDir {
					t.Errorf("process %d is still there: %s", p.pid, p.exe)
				}
			}
			// Nor its directory, which the harness removes when it kills the run.
			if tt.exit == 124 {
				if _, err := os.Stat(programDir); tt.name != "hung build" && err == nil {
					t.Errorf("the directory of the program is still there")
				}
			}
		})
	}
}

func TestGroupStacks(t *testing.T) {
	dump := `Thread 3 (Thread 0x7f1 (LWP 12) "tests"):
#0  0x00007f in futex_wait () from /lib64/libc.so.6
#1  0x0000a1 in main_TestX () at x.vare:5

Thread 2 (Thread 0x7f2 (LWP 11) "tests"):
#0  0x00007e in futex_wait () from /lib64/libc.so.6
#1  0x0000b2 in main_TestX () at x.vare:5

Thread 1 (Thread 0x7f3 (LWP 10) "tests"):
#0  0x00007d in nanosleep () from /lib64/libc.so.6
`
	got := groupStacks(dump)
	for _, w := range []string{"2 thread(s) with this stack", "1 thread(s) with this stack", "#1 main_TestX () at x.vare:5"} {
		if !strings.Contains(got, w) {
			t.Errorf("no %q in\n%s", w, got)
		}
	}
	if strings.Index(got, "2 thread(s)") > strings.Index(got, "1 thread(s)") {
		t.Errorf("the larger group is not first:\n%s", got)
	}
}
