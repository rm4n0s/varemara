package testutil

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// TestTimed runs programs under the command timeout, where it is installed, and
// as on a machine without it: what a program prints and ends with is its own, and
// one that takes too long is ended with the process that it started.
func TestTimed(t *testing.T) {
	for name, tool := range map[string]string{"with timeout": timeoutTool, "without timeout": "no-such-timeout"} {
		t.Run(name, func(t *testing.T) {
			if _, err := exec.LookPath(tool); err != nil && tool == timeoutTool {
				t.Skip("the command timeout is not installed: the programs of the tests run without it here")
			}
			t.Parallel()
			cmd := timed(t, tool, 60, "sh", []string{"-c", `echo "$1"; exit 3`, "sh", "one  two"})
			out, _ := cmd.Output() // the exit code is looked at
			if code := cmd.ProcessState.ExitCode(); string(out) != "one  two\n" || code != 3 || TimedOut(cmd.ProcessState) {
				t.Errorf("a program that ends with 3: %q, exit code %d, timed out: %t", out, code, TimedOut(cmd.ProcessState))
			}

			cmd = timed(t, tool, 60, "sh", []string{"-c", "kill -TERM $$"})
			if err := cmd.Run(); err == nil || ExitCode(cmd.ProcessState) != 143 || TimedOut(cmd.ProcessState) {
				t.Errorf("a program that a signal ends: %v, exit code %d, timed out: %t", err, ExitCode(cmd.ProcessState), TimedOut(cmd.ProcessState))
			}

			file := filepath.Join(t.TempDir(), "child")
			cmd = timed(t, tool, 1, "sh", []string{"-c", `sleep 60 & echo $! > "$1"; wait`, "sh", file})
			start := time.Now()
			if err := cmd.Run(); err == nil || !TimedOut(cmd.ProcessState) {
				t.Errorf("a program that takes too long: %v, timed out: %t", err, TimedOut(cmd.ProcessState))
			}
			if took := time.Since(start); took > 40*time.Second {
				t.Errorf("a program with a limit of 1 s was ended after %v", took)
			}
			text, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			child, err := strconv.Atoi(strings.TrimSpace(string(text)))
			if err != nil {
				t.Fatal(err)
			}
			// What a program that was ended used of the processor is known, also when
			// timeout stands between (lateText).
			cmd = timed(t, tool, 3, "sh", []string{"-c", "while :; do :; done"})
			if err := cmd.Run(); err == nil || !TimedOut(cmd.ProcessState) || cmd.ProcessState.UserTime() < 10*time.Millisecond {
				t.Errorf("a loop without an end: %v, timed out: %t, %v of the processor", err, TimedOut(cmd.ProcessState), cmd.ProcessState.UserTime())
			}
			// The system may take a moment to bury it.
			for deadline := time.Now().Add(20 * time.Second); syscall.Kill(child, 0) == nil; time.Sleep(20 * time.Millisecond) {
				if time.Now().After(deadline) {
					t.Fatalf("the process %d that the program started still runs", child)
				}
			}
		})
	}
}

// TestLeftBehind: a process that the limit does not reach, as one in a group of
// its own, holds the output of the program open, and neither a command of Timed
// nor a run of the tests of a package waits for it.
func TestLeftBehind(t *testing.T) {
	// With -m a shell gives what it starts in the background its own group.
	left := func(t *testing.T) (script string) {
		file := filepath.Join(t.TempDir(), "child")
		t.Cleanup(func() {
			text, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			child, err := strconv.Atoi(strings.TrimSpace(string(text)))
			if err != nil {
				t.Fatal(err)
			}
			if err := syscall.Kill(child, syscall.SIGKILL); err != nil {
				t.Errorf("the process that the program left is gone, so the test shows nothing: %v", err)
			}
		})
		return `set -m; sleep 300 & echo $! > '` + file + `'; echo said; `
	}
	soon := func(t *testing.T, start time.Time) {
		if took := time.Since(start); took > 60*time.Second {
			t.Errorf("the output was read for %v", took)
		}
	}
	for name, tool := range map[string]string{"with timeout": timeoutTool, "without timeout": "no-such-timeout"} {
		t.Run(name, func(t *testing.T) {
			if _, err := exec.LookPath(tool); err != nil && tool == timeoutTool {
				t.Skip("the command timeout is not installed: the programs of the tests run without it here")
			}
			t.Parallel()
			start := time.Now()
			cmd := timed(t, tool, 1, "sh", []string{"-c", left(t) + "exec sleep 300"})
			if out, err := cmd.CombinedOutput(); err == nil || !TimedOut(cmd.ProcessState) || string(out) != "said\n" {
				t.Errorf("%v, timed out: %t, output %q", err, TimedOut(cmd.ProcessState), out)
			}
			soon(t, start)
		})
	}
	t.Run("tests of a package", func(t *testing.T) {
		t.Parallel()
		start := time.Now()
		got := testPackageWithin(t, fakeCompiler(t, left(t)+"exec sleep 300"), t.TempDir(), Variant{Name: "fake"}, time.Second, time.Minute)
		if got.Exit != timedOutExit || string(got.Output) != "said\n" {
			t.Errorf("exit code %d, output %q", got.Exit, got.Output)
		}
		soon(t, start)
	})
}
