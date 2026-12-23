package main

import (
	"bufio"
	"bytes"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/testutil"
)

// TestRunLeavesNothingAtASignal: a command that makes a directory among the
// temporary files removes it also when a signal ends the compiler, while the
// program that it started runs and while it still builds, and the signal ends
// the compiler as it did before (QUESTIONS 1707 and 1713).
// covers: VR-3183 VR-3190
func TestRunLeavesNothingAtASignal(t *testing.T) {
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("the native backend writes programs for linux/amd64 alone")
	}
	compiler := testutil.BuildCompiler(t)
	dir := t.TempDir()
	put := func(name, text string) {
		t.Helper()
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	const sleeps = "package sleeps\n\nimport (\n\t\"testing\"\n\t\"time\"\n)\n\nfunc TestSleep(t *testing.T) {\n\tprintln(\"runs\")\n\ttime.Sleep(60 * time.Second)\n}\n"
	put("program/main.vare", "package main\n\nimport \"time\"\n\nfunc main() {\n\tprintln(\"runs\")\n\ttime.Sleep(60 * time.Second)\n}\n")
	put("one/sleeps_test.vare", sleeps)
	put("tree/vare.mod", "module example.org/tree\n")
	put("tree/a/sleeps_test.vare", sleeps)
	put("tree/b/sleeps_test.vare", sleeps)
	program, one, tree := filepath.Join(dir, "program"), filepath.Join(dir, "one"), filepath.Join(dir, "tree")
	_, ccErr := build.FindCC("")

	for _, tt := range []struct {
		name   string
		args   []string
		signal syscall.Signal
		// When the signal is sent: after the line "runs" of the program that
		// the command started, or (wait) when the directory of temporary
		// files has count entries whose name starts with wait, at any depth.
		wait  string
		count int
		c     bool // the command needs a C compiler
		fresh bool // with a cache of its own, so that the command builds
	}{
		{"run, interrupted from the keyboard", []string{"run", "-backend", "native", program}, syscall.SIGINT, "", 0, false, false},
		{"run, asked to end", []string{"run", "-backend", "native", program}, syscall.SIGTERM, "", 0, false, false},
		{"run, the terminal has gone", []string{"run", "-backend", "native", program}, syscall.SIGHUP, "", 0, false, false},
		{"run, while the C compiler works", []string{"run", "-backend", "c", program}, syscall.SIGTERM, "program.c", 1, true, false},
		{"build, while the C compiler works", []string{"build", "-backend", "c", "-o", filepath.Join(dir, "built"), program}, syscall.SIGINT, "program.c", 1, true, false},
		{"test, while a test runs", []string{"test", "-backend", "native", one}, syscall.SIGTERM, "", 0, false, false},
		{"test, while the C compiler works", []string{"test", "-backend", "c", one}, syscall.SIGTERM, "program.c", 1, true, false},
		{"test of a tree, while two tests run", []string{"test", "-backend", "native", tree + "/..."}, syscall.SIGINT, "tests", 2, false, false},
		{"test -fuzz, while it builds", []string{"test", "-backend", "native", "-fuzz", "FuzzCount", "-fuzztime", "120s", "../../testdata/fuzzrun/42.11-clean"}, syscall.SIGTERM, "varemara-fuzz-", 1, false, false},
		{"destiny, while it builds", []string{"destiny", gameRecording}, syscall.SIGTERM, "varemara-destiny-", 1, false, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if tt.c && ccErr != nil {
				t.Skip("no C compiler is installed")
			}
			temporary := t.TempDir()
			cmd := exec.Command(compiler, tt.args...)
			cmd.Env = append(testutil.CompilerEnv(compiler), "TMPDIR="+temporary)
			if tt.fresh {
				cmd.Env = append(cmd.Env, "XDG_CACHE_HOME="+t.TempDir())
			}
			// A group of its own, as a shell gives a command: the signal goes
			// to the compiler and to what it started, and to nothing of the test.
			cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
			var stderr *bufio.Reader
			if tt.wait == "" {
				pipe, err := cmd.StderrPipe()
				if err != nil {
					t.Fatal(err)
				}
				stderr = bufio.NewReader(pipe)
			}
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			ready := ""
			if tt.wait == "" {
				line, err := stderr.ReadString('\n')
				if err != nil || line != "runs\n" {
					ready = "the program printed " + strings.TrimSpace(line) + ", not its first line"
				}
			} else if !waitForEntries(temporary, tt.wait, tt.count, 10*time.Minute) {
				ready = "the directory of temporary files never had " + tt.wait
			}
			if err := syscall.Kill(-cmd.Process.Pid, tt.signal); err != nil {
				t.Fatal(err)
			}
			_ = cmd.Wait() // it fails for a command that a signal ended
			if ready != "" {
				t.Fatal(ready)
			}
			status, ok := cmd.ProcessState.Sys().(syscall.WaitStatus)
			if !ok || !status.Signaled() || status.Signal() != tt.signal {
				t.Errorf("the compiler ended with %v, not by the signal %v", cmd.ProcessState, tt.signal)
			}
			left, err := os.ReadDir(temporary)
			if err != nil {
				t.Fatal(err)
			}
			for _, entry := range left {
				t.Errorf("left in the directory of temporary files: %s", entry.Name())
			}
		})
	}
}

// waitForEntries waits until dir has count entries whose name starts with
// prefix, at any depth, and reports whether it had them within the limit.
func waitForEntries(dir, prefix string, count int, limit time.Duration) bool {
	for end := time.Now().Add(limit); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		found := 0
		// A directory that is removed while it is walked is no mistake here.
		_ = filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
			if err == nil && strings.HasPrefix(d.Name(), prefix) {
				found++
			}
			return nil
		})
		if found >= count {
			return true
		}
	}
	return false
}

// TestBuildWorkDirectory: a build through C makes its directories in one of the
// command, which a signal removes, and fails when there is no place for it; a
// native build makes none and needs none.
func TestBuildWorkDirectory(t *testing.T) {
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("the native backend writes programs for linux/amd64 alone")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "main.vare"), []byte("package main\n\nfunc main() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name      string
		backend   string
		wantRoute string // "" for a build that works
	}{
		{"through C", "c", "dispatch->cmdBuild.WorkDirFailed"},
		{"native", "native", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "no-such-tmp"))
			code, err := dispatch([]string{"build", "-backend", tt.backend, "-o", filepath.Join(t.TempDir(), "program"), dir}, &bytes.Buffer{}, &bytes.Buffer{})
			if tt.wantRoute == "" {
				if err != nil || code != exitOK {
					t.Errorf("exit code %d, err %v", code, err)
				}
				return
			}
			appErr, ok := errors.FromError(err)
			if !ok {
				t.Fatalf("expected *errors.Error, got %T: %v", err, err)
			}
			if appErr.Tag != build.TagWorkDirFailed || !appErr.HasRoute(tt.wantRoute) {
				t.Errorf("tag %s, unexpected failure path: %s", appErr.Tag, appErr.Route())
			}
		})
	}
}
