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

// nativeHost reports whether the compiler of this package writes programs for its
// machine natively. TestToldLinux makes it so on every machine.
func nativeHost() bool {
	return runtime.GOOS == "linux" && runtime.GOARCH == "amd64" ||
		runtime.GOOS == "darwin" && runtime.GOARCH == "arm64"
}

// toldLinux distinguishes TestToldLinux's overlay from an actual native build.
func toldLinux() bool { return runtime.GOOS == "linux" && nativeHost() && !testutil.Native() }

// hostBackend returns the backend that builds for the machine of this package:
// the native one where there is one, and otherwise the C backend. A test that needs
// one backend, and not a certain one, names it.
func hostBackend() string {
	if nativeHost() {
		return build.BackendNative
	}
	return build.BackendC
}

// needHost skips a test that runs "varemara test" with the backend of hostBackend
// and the arguments, on a machine that cannot run the program: see needRun.
func needHost(t *testing.T, args ...string) {
	t.Helper()
	call := append([]string{"test", "-backend", hostBackend()}, args...)
	needCC(t, call)
	needRun(t, call)
}

// builtNative skips what builds natively and runs nothing on a machine that the
// native backend does not write programs for. There TestToldLinux runs the test:
// what follows this call must not run a program without hosttest.LinuxAMD64.
func builtNative(t *testing.T) {
	t.Helper()
	if !nativeHost() {
		t.Skipf("this test needs a native host backend, and this machine is %s/%s: TestToldLinux runs this part of the test", runtime.GOOS, runtime.GOARCH)
	}
}

// TestToldLinux runs the tests that builtNative, needRun, needHost and
// destinyBuilt skip on this machine.
func TestToldLinux(t *testing.T) {
	hosttest.ToldLinux(t, []string{"builtNative", "needRun", "needHost", "destinyBuilt"}, ".", "../../internal/build")
}

// needRun skips the test when the command with the arguments, "run" or "test"
// and what follows it, runs a program and this machine cannot run one: the
// native backend does not write programs for it, or std/runtime has no layer for
// its system. The program is built first, by the native backend in TestToldLinux.
func needRun(t *testing.T, args []string) {
	t.Helper()
	opts, _, err := buildFlags(args[0], args[1:])
	if err != nil {
		t.Fatal(err)
	}
	if opts.Backend == build.BackendNative && !testutil.NativeHost() {
		builtNative(t)
	}
	told := toldLinux()
	if told && opts.Backend != build.BackendNative {
		t.Skip("the program is built through C: the test itself does that on this machine")
	}
	if told || !hosttest.HasRuntime(t) {
		if args[0] == "test" {
			buildTests(t, args)
		} else {
			buildInPlace(t, args)
		}
	}
	if told {
		hosttest.LinuxAMD64(t, "the program, which was built and not run,")
	}
	hosttest.NeedRuntime(t)
}

// buildTests builds the program of a call of "varemara test", with its flags,
// and does not run it: of "dir/..." the program of every package that has tests,
// where one with a mistake is left to the test that runs the command.
func buildTests(t *testing.T, args []string) {
	t.Helper()
	opts, fs, err := buildFlags("test", args[1:])
	if err != nil {
		t.Fatal(err)
	}
	if opts.Backend == build.BackendC {
		if opts.CC == "" {
			opts.CC = testutil.AnyCC(t)
		}
		opts.CC = hosttest.OpenCC(t, opts.CC)
	}
	opts.Test = true
	history, err := memHistoryArgs(fs)
	if err != nil {
		t.Fatal(err)
	}
	opts.MemSites = memSites(history)
	if _, err := evidenceArgs(fs, &opts); err != nil {
		t.Fatal(err)
	}
	dirs := []string{fs.Arg(0)}
	root, tree := strings.CutSuffix(fs.Arg(0), "...")
	if tree {
		dirs = nil
		list, err := build.ListPackages(filepath.Clean(root))
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range list {
			if p.HasTests {
				dirs = append(dirs, p.Dir)
			}
		}
	}
	for _, dir := range dirs {
		opts.Dir, opts.Output = dir, filepath.Join(t.TempDir(), "tests")
		var stderr bytes.Buffer
		_, code, err := runBuild(opts, false, &stderr)
		if err != nil {
			t.Fatal(err)
		}
		if tree && code == exitDiagnostics {
			continue
		}
		if code != exitOK || stderr.Len() != 0 {
			t.Fatalf("the tests of %s are not built: exit code %d, stderr:\n%s", dir, code, stderr.String())
		}
	}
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
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("PATH", "")
	t.Setenv("CC", "")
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
			if tt.name != "build" && toldLinux() {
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
	if !ok || !appErr.HasRoute("dispatch->cmdRun->runBuild->Build->Options.compiler->FindCC.CCNotFound") {
		t.Errorf("a program that uses C: %v", err)
	}
}
