package main

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"

	"github.com/rm4n0s/varemara/internal/build"
)

func TestFuzzDispatch(t *testing.T) {
	needNative(t)
	for _, tt := range []struct {
		dir, function, want string
		code                int
	}{
		{"fuzzrun/42.11-clean", "FuzzOther", "PASS\nok  \texample.org/clean\n", exitOK},
		{"vtest/42.11-corpus-fail", "FuzzAdd", "FAIL\nFAIL\texample.org/corpusfail\n", exitDiagnostics},
	} {
		t.Run(tt.function, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.CopyFS(dir, os.DirFS("../../testdata/"+tt.dir)); err != nil {
				t.Fatal(err)
			}
			args := []string{"test", "-fuzz", tt.function, "-fuzztime", "2x", "-fuzzseed", "2", dir}
			var out, diagnostics bytes.Buffer
			code, err := dispatch(args, &out, &diagnostics)
			if err != nil || code != tt.code || !strings.HasSuffix(out.String(), tt.want) {
				t.Fatalf("exit %d, %v, output %q, diagnostics %q", code, err, out.String(), diagnostics.String())
			}
			if ran := strings.Contains(out.String(), "fuzz: elapsed:"); ran != (tt.code == exitOK) {
				t.Errorf("unexpected worker status: %s", &out)
			}
			if tt.code != exitOK {
				_, err = dispatch(args, failingWriter{}, io.Discard)
				requireCommandRoute(t, err, "dispatch->cmdTest->testFuzz.OutputWriteFailed")
			}
		})
	}
}

func TestRunnerEnvironment(t *testing.T) {
	t.Setenv("VAREMARA_TEST_INHERIT", "yes")
	runner := build.Runner{Env: []string{"RUNNER=1"}}
	for _, tt := range []struct {
		name    string
		env     []string
		inherit bool
	}{
		{"inherit", nil, true}, {"explicit", []string{"BASE=1"}, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cmd := programCommand(runner, "./test", "dir", nil, tt.env, io.Discard, io.Discard)
			if !slices.Contains(cmd.Env, "RUNNER=1") || slices.Contains(cmd.Env, "VAREMARA_TEST_INHERIT=yes") != tt.inherit {
				t.Error("runner variables or inherited environment missing or unexpected")
			}
			if !tt.inherit && !slices.Equal(cmd.Env, []string{"BASE=1", "RUNNER=1"}) {
				t.Error("wrong explicit environment")
			}
		})
	}
}

func TestProgramExitAndReport(t *testing.T) {
	cmd := exec.Command("go", "version")
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	if got := programExit(cmd, syscall.SIGTERM); got != 128+int(syscall.SIGTERM) {
		t.Errorf("status after signal = %d", got)
	}
	for _, text := range []string{"FAIL\n", "PASS\nok  \tp\nmore\n", "PASS\nok  \tpartial"} {
		if before, path := splitPassed(text); before != text || path != "" {
			t.Errorf("splitPassed(%q) = %q, %q", text, before, path)
		}
	}
}

func TestCommandOutputErrors(t *testing.T) {
	for _, tt := range []struct {
		args  []string
		route string
	}{
		{[]string{"version", "-targets"}, "dispatch->cmdVersion.OutputWriteFailed"},
		{[]string{"build", "-v"}, "dispatch->cmdBuild->sayBackend.OutputWriteFailed"},
		{[]string{"run", "-v", "."}, "dispatch->cmdRun->sayBackend.OutputWriteFailed"},
		{[]string{"dev", "modgraph", vtestData + "42.11-corpus-fail"}, "dispatch->cmdDev->devModGraph.OutputWriteFailed"},
	} {
		t.Run(strings.Join(tt.args, " "), func(t *testing.T) {
			_, err := dispatch(tt.args, failingWriter{}, failingWriter{})
			requireCommandRoute(t, err, tt.route)
		})
	}
}

func TestValidationExitStatus(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 unavailable")
	}
	dir := t.TempDir()
	t.Chdir(dir)
	// A stand-in returns exactly the status it was asked for. Never start a
	// second validation controller inside the tests of the first one.
	putFiles(t, dir, map[string]string{"scripts/validate.py": "import sys\nprint('result')\nsys.exit(int(sys.argv[1]))\n"})
	for _, tt := range []struct {
		arg    string
		status int
	}{{"0", 0}, {"7", 7}} {
		var out bytes.Buffer
		code, err := cmdDev([]string{"validate", tt.arg}, &out, io.Discard)
		if code != tt.status || err != nil || out.String() != "result\n" {
			t.Errorf("validate %s = %d, %v, %q", tt.arg, code, err, out.String())
		}
	}
}

func TestIsolatedTestStartFailure(t *testing.T) {
	dir := t.TempDir()
	// A program that fails to start must abort either phase, listing or
	// running the individual test. Both errors keep their original routes.
	program := filepath.Join(dir, "missing")
	for _, tt := range []struct {
		name, listing string
		want          int
	}{
		{"list", "", 1}, {"run", "package p\n1 TestA\n\x00passed", 2},
	} {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			start := func(args []string, out io.Writer) (int, error) {
				calls++
				if calls == 1 && tt.listing != "" {
					if _, err := io.WriteString(out, tt.listing); err != nil {
						t.Fatal(err)
					}
					return exitOK, nil
				}
				return runProgram(t.Context(), program, dir, args, nil, out, io.Discard)
			}
			code, err := runAlone(start, nil, io.Discard)
			if code != exitError || calls != tt.want {
				t.Fatalf("exit %d, %d calls", code, calls)
			}
			requireCommandRoute(t, err, "runProgram->runProgramWith->start.ProgramStartFailed")
		})
	}
}
