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

func TestTimeLimit(t *testing.T) {
	tests := []struct {
		dir  string
		want string
	}{
		{"../../std/net/http", "600"},
		{"../../std/net/http/httptest", "600"},
		{"../../std/net/http/httputil", "600"},
		{"../../examples/http", "600"},
		{"../../std/net/http/internal/http2", "600"},
		{"../../std/net/http/internal/httpcommon", "600"},
		{"../../std/net/http/cookiejar", "600"},
		{"../../std/encoding/xml", "600"},
		{"../../std/html/template", "600"},
		{"../../std/text/template", "300"},
		{"../../std/net/http/httptrace", "300"},
		{"../../std/image/png", "300"},
		{"../../std/internal/http2", "300"},
		{"../../std/net/http/internal", "300"},
		{"../../std/net", "300"},
		{"../../std/crypto/tls", "300"},
		{"../../testdata/vtest/http", "300"},
	}
	for _, tt := range tests {
		if got := timeLimit(tt.dir); got != tt.want {
			t.Errorf("timeLimit(%q) = %s, want %s", tt.dir, got, tt.want)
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

// TestHungRunIsReported: a run that is still going at its limit is killed, with the
// exit code 124, and what it says tells which test program was running and what
// each of its threads waited for, or that there was no test program yet; a run that
// ends keeps its exit code and has no report. It is the harness's answer to the
// runs of 2026-12-17 that were killed at 600 s with no output (QUESTIONS 570).
func TestHungRunIsReported(t *testing.T) {
	sleeper, err := exec.LookPath("sleep")
	if err != nil {
		t.Skip("no sleep")
	}
	work := t.TempDir()
	// The program of tests: a copy of sleep as <varemara-test-*>/tests, as the
	// compiler makes it, which the compiler waits for.
	program := fakeCompiler(t, `for a; do last="$a"; done; d="$last"/varemara-test-x; mkdir -p "$d"; cp `+sleeper+` "$d/tests"; "$d/tests" 1000 & wait`)
	built := fakeCompiler(t, `sleep 1000 & wait`)
	// The script takes the directory for the program from its last argument, the package.
	tests := []struct {
		name     string
		compiler string
		limit    time.Duration
		exit     int
		want     []string
	}{
		{"hung test program", program, 2 * time.Second, 124, []string{"did not end within 2s", "test program", "threads", "state and wait", "s of user time", "Load of the machine"}},
		{"no program yet", built, time.Second, 124, []string{"did not end within 1s", "no test program"}},
		{"ends", fakeCompiler(t, "exit 3"), 10 * time.Second, 3, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			start := time.Now()
			got := testPackageWithin(t, tt.compiler, work, Variant{Name: "fake"}, tt.limit)
			if got.Exit != tt.exit {
				t.Errorf("exit code %d, want %d; standard error output:\n%s", got.Exit, tt.exit, got.Stderr)
			}
			if time.Since(start) > tt.limit+90*time.Second {
				t.Errorf("took %v", time.Since(start))
			}
			if tt.want == nil && len(got.Stderr) != 0 {
				t.Errorf("a run that ends has a report:\n%s", got.Stderr)
			}
			for _, w := range tt.want {
				if !strings.Contains(string(got.Stderr), w) {
					t.Errorf("the report has no %q:\n%s", w, got.Stderr)
				}
			}
			if tt.name == "hung test program" && have("gdb") && !strings.Contains(string(got.Stderr), "thread(s) with this stack") {
				t.Errorf("gdb is installed and the report has no stack:\n%s", got.Stderr)
			}
			// Nothing of the run is left.
			for _, p := range processes() {
				if strings.Contains(p.exe, "varemara-test-x") {
					t.Errorf("process %d is still there: %s", p.pid, p.exe)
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
