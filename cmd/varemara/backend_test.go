package main

import (
	"bytes"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/hosttest"
	"github.com/rm4n0s/varemara/internal/testutil"
)

// onlyNative skips the test on a machine that the native backend does not
// write programs for.
func onlyNative(t *testing.T) {
	t.Helper()
	if !testutil.Native() {
		t.Skipf("the native backend writes programs for linux/amd64, and this machine is %s/%s", runtime.GOOS, runtime.GOARCH)
	}
}

// nativeHost reports whether the compiler of this package writes programs for its
// machine natively. TestToldLinux makes it so on every machine.
func nativeHost() bool { return runtime.GOOS == "linux" && runtime.GOARCH == "amd64" }

// builtNative skips what builds natively and runs nothing on a machine that the
// native backend does not write programs for. There TestToldLinux runs the test:
// what follows this call must not run a program without hosttest.LinuxAMD64.
func builtNative(t *testing.T) {
	t.Helper()
	if !nativeHost() {
		t.Skipf("the native backend writes programs for linux/amd64, and this machine is %s/%s: TestToldLinux runs this part of the test", runtime.GOOS, runtime.GOARCH)
	}
}

// TestToldLinux runs the tests that builtNative skips on this machine.
func TestToldLinux(t *testing.T) {
	hosttest.ToldLinux(t, []string{"builtNative"}, ".", "../../internal/build")
}

// needRun skips the test when the command with the arguments runs a program and
// this machine cannot run one: the native backend does not write programs for
// it, or std/runtime has no layer for its system. What "run" would build with the
// arguments is built there first.
func needRun(t *testing.T, args []string) {
	t.Helper()
	for i, a := range args {
		if a == build.BackendNative && i > 0 && args[i-1] == "-backend" {
			onlyNative(t)
		}
	}
	if args[0] == "run" && !hosttest.HasRuntime(t) {
		buildInPlace(t, args)
	}
	testutil.NeedRuntime(t)
}

// buildInPlace builds the program of a call of "varemara run", with its flags,
// through a C compiler of hosttest.OpenCC, and does not run it.
func buildInPlace(t *testing.T, args []string) {
	t.Helper()
	openCC(t)
	call := []string{"build", "-o", filepath.Join(t.TempDir(), "x")}
	for i, a := range args[1:] {
		if a == "--" {
			break // the rest is for the program
		}
		if args[i] == "-cc" {
			a = hosttest.OpenCC(t, a)
		}
		call = append(call, a)
	}
	if code, stdout, stderr := runCommand(call...); code != exitOK || stdout != "" || stderr != "" {
		t.Fatalf("%q: exit code %d, stdout:\n%sstderr:\n%s", call, code, stdout, stderr)
	}
}

// openCC makes the C compiler that the commands find the one of
// hosttest.OpenCC, for a test that builds programs and need not run them.
func openCC(t *testing.T) {
	t.Helper()
	cc := testutil.AnyCC(t)
	if open := hosttest.OpenCC(t, cc); open != cc {
		t.Setenv("CC", open)
	}
}

// needCC skips the test when the arguments of a command name a C compiler, or
// the backend that uses one, and it is not installed.
func needCC(t *testing.T, args []string) {
	t.Helper()
	for i, a := range args {
		switch {
		case a == "gcc" || a == "clang":
			testutil.NeedCC(t, a)
		case a == "-sanitize", a == "-release", a == "-sanitize-threads", a == build.BackendC && i > 0 && args[i-1] == "-backend":
			testutil.NeedCC(t)
		case a == "--":
			return
		}
	}
}

// TestDefaultBackend asks with -v which backend builds a program: without
// the flag -backend it is the native one, and the other one for what a C compiler does.
// covers: VR-1375 VR-1377 VR-1391
func TestDefaultBackend(t *testing.T) {
	// For a machine that the native backend does not know it is the C backend.
	host := build.BackendC
	if nativeHost() {
		host = build.BackendNative
	}
	tests := []struct {
		flags string
		want  string
	}{
		{"", host},
		{"-no-bounds-check", host},
		{"-target " + runtime.GOOS + "/" + runtime.GOARCH, host},
		{"-backend native", build.BackendNative},
		{"-backend native -cc gcc", build.BackendNative},
		{"-backend c", build.BackendC},
		{"-release", build.BackendC},
		{"-sanitize", build.BackendC},
		{"-sanitize-threads", build.BackendC},
		{"-cc gcc", build.BackendC},
		{"-target freestanding/amd64 -entry kmain", build.BackendNative},
		{"-target freestanding/amd64 -release", build.BackendC},
	}
	for _, tt := range tests {
		t.Run(tt.flags, func(t *testing.T) {
			if strings.HasPrefix(tt.flags, "-backend native") {
				builtNative(t)
			}
			// The program has a mistake, so that no C compiler is run.
			args := append([]string{"build", "-v", "-o", filepath.Join(t.TempDir(), "x")}, strings.Fields(tt.flags)...)
			var stdout, stderr bytes.Buffer
			code, err := dispatch(append(args, buildData+"tests-signature"), &stdout, &stderr)
			if err != nil || code != exitDiagnostics {
				t.Fatalf("exit code %d, %v\n%s", code, err, stderr.String())
			}
			if first, _, _ := strings.Cut(stderr.String(), "\n"); first != "backend: "+tt.want {
				t.Errorf("stderr starts with %q, want the backend %s", first, tt.want)
			}
		})
	}
}

// TestWithoutCCompiler builds, runs and tests programs on a machine that has
// no C compiler, and no other program either: the native backend needs none.
func TestWithoutCCompiler(t *testing.T) {
	builtNative(t)
	t.Setenv("PATH", "")
	tests := []struct {
		name string
		args []string
		want string // the end of the standard output
	}{
		{"build", []string{"build", "-o", filepath.Join(t.TempDir(), "x"), "../../testdata/run/3.4-hello"}, ""},
		{"run", []string{"run", "../../examples/challenge"}, "\n"},
		{"test", []string{"test", "../../std/strconv"}, "ok  \tstrconv\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.name != "build" {
				hosttest.LinuxAMD64(t, "the program that the command runs")
			}
			var stdout, stderr bytes.Buffer
			if code, err := dispatch(tt.args, &stdout, &stderr); code != exitOK || err != nil {
				t.Fatalf("exit code %d, %v\n%s%s", code, err, stdout.String(), stderr.String())
			}
			if !strings.HasSuffix(stdout.String(), tt.want) {
				t.Errorf("stdout ends with\n%s\nwant %q", stdout.String(), tt.want)
			}
		})
	}

	// A program that uses C says what is missing.
	var stdout, stderr bytes.Buffer
	_, err := dispatch([]string{"run", "../../testdata/run/17.2-callback"}, &stdout, &stderr)
	appErr, ok := errors.FromError(err)
	if !ok || !appErr.HasRoute("dispatch->cmdRun->runBuild->Build->FindCC.CCNotFound") {
		t.Errorf("a program that uses C: %v", err)
	}
}
