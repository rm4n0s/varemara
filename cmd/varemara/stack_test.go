package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/profile"
	"github.com/rm4n0s/varemara/internal/testutil"
)

const stackData = runData + "31.5-stack"

// needsNative skips the test on a machine for which the native backend writes nothing.
func needsNative(t *testing.T) {
	t.Helper()
	if !testutil.Native() {
		t.Skip("the native backend writes no program for this machine")
	}
}

// TestStack: "varemara stack" prints a line for main, for each thread and for each
// exported function, with the path that is known to be the deepest, and writes nothing.
//
// covers: VR-1366 VR-2033 VR-2035 VR-2040 VR-3244
func TestStack(t *testing.T) {
	needsNative(t)
	const toHandler = "runtime.panicCheck->runtime.raise->runtime.callHandler->onPanic"
	entries := []struct {
		name, path  string
		least, most int // what the arrays of the path need, and what is surely too much
	}{
		{"main", "main->first->second->third->" + toHandler, 1000 + 2000 + 4000 + 700, 16000},
		{"thread idle", "runtime.threadMain->thread.run", 0, 8000}, // what the library does behind it needs more than the function
		{"thread work", "work", 6000, 14000},
		{"stack_entry", "entry->" + toHandler, 500 + 700, 8000},
	}
	for _, flags := range [][]string{nil, {"-checked"}, {"-profile", profile.Safety}} {
		t.Run(strings.Join(flags, " "), func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code, err := dispatch(append(append([]string{"stack", "-backend", "native"}, flags...), stackData), &stdout, &stderr)
			if err != nil || code != exitOK || stderr.Len() > 0 {
				t.Fatalf("exit code %d, %v, stderr:\n%s", code, err, stderr.String())
			}
			out := stdout.String()
			for _, e := range entries {
				m := regexp.MustCompile(`(?m)^` + e.name + ` +([0-9]+)   (.*)$`).FindStringSubmatch(out)
				if m == nil {
					t.Errorf("no line for %s in\n%s", e.name, out)
					continue
				}
				if n, err := strconv.Atoi(m[1]); err != nil || n < e.least || n > e.most {
					t.Errorf("%s needs %s bytes, want a number from %d to %d", e.name, m[1], e.least, e.most)
				}
				if m[2] != e.path && !strings.HasPrefix(m[2], e.path+"->") {
					t.Errorf("the deepest path of %s is %s, want %s", e.name, m[2], e.path)
				}
			}
			frames := "frames: as the native backend writes them\n"
			if len(flags) > 0 && flags[0] == "-checked" {
				frames = "frames: as the native backend writes them, in the checked mode\n"
			}
			if !strings.Contains(out, frames) {
				t.Errorf("the report does not say %q:\n%s", frames, out)
			}
		})
	}
	if _, err := os.Stat("31.5-stack"); err == nil {
		t.Error("the command wrote a program")
	}
}

// TestStackThroughC: the report of a program that is built through C says which C
// compiler gave the numbers, and with which flags.
//
// covers c: VR-2036 VR-2037 VR-3381
func TestStackThroughC(t *testing.T) {
	for _, tt := range []struct {
		cc    string
		says  string // what the first line of the version has
		flags []string
		want  []string // flags of the C compiler
	}{
		{"gcc", "gcc", nil, []string{"-std=c11", "-O0", "-fno-ipa-icf", "-Wl,-z,now"}},
		{"gcc", "gcc", []string{"-release"}, []string{"-O2", "-fno-ipa-icf"}},
		{"gcc", "gcc", []string{"-release", "-strict-c"}, []string{"-O2", "-pedantic-errors"}}, // every function is static: some are gone
		{"clang", "clang version ", []string{"-release"}, []string{"-O2", "-Wl,-z,now"}},
		{"clang", "clang version ", []string{"-target", "wasip1/wasm32"}, []string{"-O0"}},
	} {
		t.Run(tt.cc+strings.Join(tt.flags, " "), func(t *testing.T) {
			testutil.NeedCC(t, tt.cc)
			if slices.Contains(tt.flags, "wasip1/wasm32") {
				if _, err := exec.LookPath("wasm-ld"); err != nil {
					t.Skip("the stack report for wasip1/wasm32 needs wasm-ld")
				}
			}
			if at := slices.Index(tt.want, "-Wl,-z,now"); at >= 0 && runtime.GOOS == "darwin" {
				tt.want[at] = "-Wl,-fixup_chains" // the flag of Apple's linker for the same
			}
			var stdout, stderr bytes.Buffer
			code, err := dispatch(append(append([]string{"stack", "-cc", tt.cc}, tt.flags...), stackData), &stdout, &stderr)
			if err != nil || code != exitOK || stderr.Len() > 0 {
				t.Fatalf("exit code %d, %v, stderr:\n%s", code, err, stderr.String())
			}
			m := regexp.MustCompile(`(?m)^main +([0-9]+)   main->`).FindStringSubmatch(stdout.String())
			if m == nil {
				t.Errorf("main has no number:\n%s", stdout.String())
			} else if n, err := strconv.Atoi(m[1]); err != nil || n < 4000 || n > 30000 {
				t.Errorf("main needs %s bytes, want a number from 4000 to 30000", m[1])
			}
			_, frames, _ := strings.Cut(stdout.String(), "\nframes: ")
			frames, _, _ = strings.Cut(frames, "\n")
			if !strings.HasPrefix(frames, "as the C compiler reports them: ") || !strings.Contains(frames, tt.says) {
				t.Errorf("the report does not name the C compiler: %s", frames)
			}
			for _, flag := range append(tt.want, "-fstack-usage") {
				if !strings.Contains(frames+" ", " "+flag+" ") {
					t.Errorf("the report does not name the flag %s: %s", flag, frames)
				}
			}
			if strings.Contains(frames, "-prefix-map") {
				t.Errorf("the report has a directory of this machine: %s", frames)
			}
		})
	}
}

// TestStackDiagnostics: a program with a mistake, and one that needs more than the
// limit, have a diagnostic and the exit code of one.
//
// covers: VR-1366 VR-1402
func TestStackDiagnostics(t *testing.T) {
	needsNative(t)
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"a mistake", []string{"stack", "../../testdata/errors/31.5-bodyless"}, "function main is undeclared"},
		{"build with a limit", []string{"build", "-backend", "native", "-stack-limit", "5000", "-o", filepath.Join(t.TempDir(), "x"), stackData}, "-stack-limit 5000: main can need "},
		{"run with a limit", []string{"run", "-backend", "native", "-stack-limit", "5000", stackData}, "-stack-limit 5000: main can need "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code, err := dispatch(tt.args, &stdout, &stderr)
			if err != nil || code != exitDiagnostics || stdout.Len() > 0 {
				t.Errorf("exit code %d, %v, stdout %q", code, err, stdout.String())
			}
			if !strings.Contains(stderr.String(), tt.want) {
				t.Errorf("stderr has no %q:\n%s", tt.want, stderr.String())
			}
		})
	}
}

// TestFlowFlag: build writes the file of -flow, whose format is in FLOW.md. Nothing of the
// program comes from the cache then.
//
// covers: VR-1403
func TestFlowFlag(t *testing.T) {
	needsNative(t)
	dir := t.TempDir()
	t.Setenv("VAREMARA_CACHE", filepath.Join(dir, "cache"))
	for _, name := range []string{"first.json", "second.json"} {
		file := filepath.Join(dir, name)
		var stdout, stderr bytes.Buffer
		code, err := dispatch([]string{"build", "-flow", file, "-o", filepath.Join(dir, "x"), buildData + "flow"}, &stdout, &stderr)
		if err != nil || code != exitOK || stdout.Len()+stderr.Len() > 0 {
			t.Fatalf("exit code %d, %v, output %q %q", code, err, stdout.String(), stderr.String())
		}
		text, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(string(text), "{\n \"flow\": 1,") || !strings.Contains(string(text), `"main.counts"`) {
			t.Errorf("%s is\n%.300s", name, text)
		}
	}
}

// TestStackErrors: what the command does not take.
func TestStackErrors(t *testing.T) {
	tests := []struct {
		name  string
		args  []string
		tag   string
		route string
	}{
		{"two directories", []string{"stack", "a", "b"}, tagBuildUsage, "dispatch->cmdStack.BuildUsage"},
		{"a flag of build", []string{"stack", "-o", "x", stackData}, tagBuildUsage, "dispatch->cmdStack->buildFlags.BuildUsage"},
		{"a limit that is no number", []string{"build", "-stack-limit", "4k", stackData}, tagStackLimit, "dispatch->cmdBuild->buildFlags->stackLimit.StackLimit"},
		{"a limit of nothing", []string{"run", "-stack-limit", "0", stackData}, tagStackLimit, "dispatch->cmdRun->buildFlags->stackLimit.StackLimit"},
		{"a limit for the tests", []string{"test", "-stack-limit", "5000", stackData}, tagBuildUsage, "dispatch->cmdTest->buildFlags.BuildUsage"},
		{"the file of -flow for run", []string{"run", "-flow", "x.json", stackData}, tagBuildUsage, "dispatch->cmdRun->buildFlags.BuildUsage"},
		{"a sanitizer", []string{"stack", "-sanitize", stackData}, tagStackSanitized, "dispatch->cmdStack->buildFlags.StackSanitized"},
		{"a limit with a sanitizer", []string{"build", "-sanitize-threads", "-stack-limit", "5000", stackData}, tagStackSanitized, "dispatch->cmdBuild->buildFlags.StackSanitized"},
		{"no such directory", []string{"stack", "testdata/no-such-directory"}, build.TagModuleNotFound, "dispatch->cmdStack->Build->"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code, err := dispatch(tt.args, &stdout, &stderr)
			appErr, ok := errors.FromError(err)
			if code != exitError || !ok {
				t.Fatalf("exit code %d, error %T: %v", code, err, err)
			}
			if appErr.Tag != tt.tag || !appErr.HasRoute(tt.route) {
				t.Errorf("unexpected failure path: %s", appErr.Route())
			}
		})
	}
	needsNative(t)
	code, err := dispatch([]string{"stack", "-backend", "native", stackData}, failingWriter{}, &bytes.Buffer{})
	appErr, ok := errors.FromError(err)
	if code != exitError || !ok || !appErr.HasRoute("cmdStack->StackReport.Print.StackPrintFailed") {
		t.Errorf("exit code %d, error %v", code, err)
	}
}
