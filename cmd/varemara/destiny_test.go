package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/hosttest"
	"github.com/rm4n0s/varemara/internal/testutil"
)

// gameRecording is a recording of a small game.
const gameRecording = "../../testdata/vtest/10.7-compat/go-game.destiny"

// destinyBuilt skips a test on a machine that cannot run the command. Told that it
// runs on linux/amd64 (TestToldLinux), such a machine builds the program and cannot
// start it: that is checked, with the number of programs in the cache of the user
// afterwards. A machine without the native backend builds it through C, which
// has no cache, for every call; without the runtime it is built and not run.
func destinyBuilt(t *testing.T, cached int) {
	t.Helper()
	if !nativeHost() {
		testutil.AnyCC(t)
		if hosttest.HasRuntime(t) {
			return
		}
		openCC(t)
		var stderr bytes.Buffer
		opts := build.Options{Dir: destinyPath, Library: true, Output: filepath.Join(t.TempDir(), "destiny")}
		if _, code, err := runBuild(opts, false, &stderr); err != nil || code != exitOK || stderr.Len() != 0 {
			t.Fatalf("exit code %d, %v, stderr:\n%s", code, err, stderr.String())
		}
		hosttest.NeedRuntime(t)
	}
	if hosttest.RunsLinuxAMD64() {
		return
	}
	code, err := dispatch([]string{"destiny", "-h"}, &bytes.Buffer{}, &bytes.Buffer{})
	appErr, ok := errors.FromError(err)
	if !ok {
		t.Fatalf("expected *errors.Error, got %T: %v", err, err)
	}
	if code != exitError || !appErr.HasRoute("dispatch->cmdDestiny->runProgram->runProgramWith->start.ProgramStartFailed") {
		t.Errorf("exit code %d, route %s", code, appErr.Route())
	}
	if n := entries(t, filepath.Join(os.Getenv("XDG_CACHE_HOME"), "varemara")); n != cached {
		t.Errorf("%d programs in the cache, want %d", n, cached)
	}
	hosttest.LinuxAMD64(t, "the command, which was built and not run,")
}

// TestDestiny runs the command that reads recordings, which the first call
// builds into the cache. What the command prints for each of its flags is
// tested where it is written (std/destiny/cmd/destiny).
func TestDestiny(t *testing.T) {
	home := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", home)
	destinyBuilt(t, 1)
	cached := 1
	if !nativeHost() {
		cached = 0 // through C every call builds it
	}
	tests := []struct {
		name       string
		args       []string
		wantCode   int
		wantStdout string
		wantStderr string // the start of it
	}{
		{"counts", []string{"-tags", gameRecording}, 0, "       4  LowHealth\n       3  RareDrop\n       2  CommonDrop\n       1  Attacked\n", ""},
		{"its flags are no flags of varemara", []string{"-by", "hp", "-first", "3", gameRecording}, 0, "       1  12\n", ""},
		{"help", []string{"-h"}, 0, "usage: destiny [flags] FILE... [ROUTE]\n", ""},
		{"no such file", []string{"none.destiny"}, 1, "", "destiny: open none.destiny: no such file or directory\n"},
		{"no argument", nil, 1, "", "destiny: usage: destiny [flags] FILE... [ROUTE]\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(append([]string{"destiny"}, tt.args...), &stdout, &stderr)
			if code != tt.wantCode {
				t.Errorf("exit code = %d, want %d", code, tt.wantCode)
			}
			got := stdout.String()
			if tt.name == "help" {
				got = got[:strings.IndexByte(got, '\n')+1]
			}
			if got != tt.wantStdout {
				t.Errorf("stdout:\n%swant:\n%s", got, tt.wantStdout)
			}
			if !strings.HasPrefix(stderr.String(), tt.wantStderr) || tt.wantStderr == "" && stderr.Len() != 0 {
				t.Errorf("stderr:\n%swant:\n%s", stderr.String(), tt.wantStderr)
			}
			if n := entries(t, filepath.Join(home, "varemara")); n != cached {
				t.Errorf("%d programs in the cache, want %d", n, cached)
			}
		})
	}
}

// TestDestinyWithoutCache has no place for a cache: the program is built for
// the call.
func TestDestinyWithoutCache(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_CACHE_HOME", file) // no directory can be made below a file
	destinyBuilt(t, 0)
	var stdout, stderr bytes.Buffer
	if code := run([]string{"destiny", "-never", "Vanished", gameRecording}, &stdout, &stderr); code != 0 || stdout.String() != "Vanished\n" || stderr.Len() != 0 {
		t.Errorf("exit code %d, stdout:\n%sstderr:\n%s", code, stdout.String(), stderr.String())
	}
}

// TestDestinyErrors checks the errors of the compiler by their routes.
// covers: VR-1411
func TestDestinyErrors(t *testing.T) {
	t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "none"))
	code, err := dispatch([]string{"destiny", gameRecording}, &bytes.Buffer{}, &bytes.Buffer{})
	appErr, ok := errors.FromError(err)
	if !ok {
		t.Fatalf("expected *errors.Error, got %T: %v", err, err)
	}
	if code != exitError || !appErr.HasRoute("dispatch->cmdDestiny.WorkDirFailed") {
		t.Errorf("exit code %d, route %s", code, appErr.Route())
	}
}
