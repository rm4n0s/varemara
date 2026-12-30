package main

import (
	"bytes"
	stdErrors "errors"
	"runtime"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/source"
)

func TestRun(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantCode   int
		wantStdout string
		wantStderr []string // parts that the standard error output must contain
	}{
		{"version", []string{"version"}, exitOK, "varemara 0.17.2-alpha.2\nbackends and their targets:\n  native: linux/amd64, linux/arm64, android/arm64, windows/amd64, linux/riscv64, freestanding/amd64\n  c (through gcc or clang): " + runtime.GOOS + "/" + runtime.GOARCH + ", freestanding/amd64\n", nil},
		{"version with another word", []string{"version", "x"}, exitError, "", []string{"varemara: usage: varemara version [-v | -targets]\n  route: dispatch->cmdVersion.VersionUsage\n"}},
		// The directory of this test has no source file of Varemara.
		{"build", []string{"build"}, exitError, "", []string{"varemara: no source files in the directory", "route: dispatch->cmdBuild->runBuild->Build->loadFor->Config.LoadProgram->Config.load->loader.parse->loader.sources.NoSourceFiles"}},
		{"run", []string{"run"}, exitError, "", []string{"varemara: no source files in the directory", "route: dispatch->cmdRun->runBuild->Build->loadFor->Config.LoadProgram->Config.load->loader.parse->loader.sources.NoSourceFiles"}},
		{"test", []string{"test"}, exitError, "", []string{"varemara: no source files in the directory", "route: dispatch->cmdTest->testPackage->runBuild->Build->loadFor->Config.LoadTest->loader.parse->loader.sources.NoSourceFiles"}},
		// The directory of this test has no source file of Varemara.
		{"cant", []string{"cant", "F"}, exitError, "", []string{"varemara: no source files in the directory", "route: dispatch->cmdCant->loadCant->Load->Config.Load->Config.load->loader.parse->loader.sources.NoSourceFiles"}},
		{"grows", []string{"grows", "F"}, exitError, "", []string{"varemara: no source files in the directory", "route: dispatch->cmdGrows->Load->Config.Load->Config.load->loader.parse->loader.sources.NoSourceFiles"}},
		{"unknown", []string{"frobnicate"}, exitError, "", []string{"varemara: unknown command\n  route: dispatch.UnknownCommand\n  command: frobnicate\n"}},
		{"none", nil, exitError, "", []string{"varemara: no command given", "route: dispatch.UnknownCommand"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(tt.args, &stdout, &stderr)
			if code != tt.wantCode {
				t.Errorf("exit code = %d, want %d", code, tt.wantCode)
			}
			if stdout.String() != tt.wantStdout {
				t.Errorf("stdout = %q, want %q", stdout.String(), tt.wantStdout)
			}
			for _, part := range tt.wantStderr {
				if !strings.Contains(stderr.String(), part) {
					t.Errorf("stderr = %q, want it to contain %q", stderr.String(), part)
				}
			}
			if tt.wantStderr == nil && stderr.Len() != 0 {
				t.Errorf("stderr = %q, want it empty", stderr.String())
			}
		})
	}
}

func TestDispatchRoutes(t *testing.T) {
	tests := []struct {
		name      string
		args      []string
		wantTag   string
		wantRoute string
		wantMeta  map[string]any
	}{
		{"dev without arguments", []string{"dev"}, tagDevUsage, "dispatch->cmdDev.DevUsage", nil},
		{"dev without a file", []string{"dev", "ast"}, tagDevUsage, "dispatch->cmdDev.DevUsage", nil},
		{"dev with an unknown subcommand", []string{"dev", "types", "x.vare"}, tagDevUsage, "dispatch->cmdDev.DevUsage", map[string]any{"subcommand": "types"}},
		{"dev with a file that does not exist", []string{"dev", "ast", "testdata/no-such-file.vare"}, source.TagSourceReadFailed, "dispatch->cmdDev->ReadFile.SourceReadFailed", map[string]any{"file": "testdata/no-such-file.vare"}},
		{"unknown command", []string{"frobnicate"}, tagUnknownCommand, "dispatch.UnknownCommand", map[string]any{"command": "frobnicate"}},
		{"no command", nil, tagUnknownCommand, "dispatch.UnknownCommand", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code, err := dispatch(tt.args, &stdout, &stderr)
			if code != exitError {
				t.Errorf("exit code = %d, want %d", code, exitError)
			}
			appErr, ok := errors.FromError(err)
			if !ok {
				t.Fatalf("expected *errors.Error, got %T: %v", err, err)
			}
			if appErr.Tag != tt.wantTag {
				t.Errorf("tag = %q, want %q", appErr.Tag, tt.wantTag)
			}
			if !appErr.HasRoute(tt.wantRoute) {
				t.Errorf("unexpected failure path: %s", appErr.Route())
			}
			for k, v := range tt.wantMeta {
				if appErr.Metadata[k] != v {
					t.Errorf("metadata[%q] = %v, want %v", k, appErr.Metadata[k], v)
				}
			}
		})
	}
}

// TestVersionTargets: "varemara version -targets" has a line for every target, in the order of SPEC §23.1.
// covers: VR-3293
func TestVersionTargets(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"version", "-targets"}, &stdout, &stderr); code != exitOK || stderr.Len() != 0 {
		t.Fatalf("exit code %d, stderr %q", code, stderr.String())
	}
	lines := strings.Split(strings.TrimSuffix(stdout.String(), "\n"), "\n")
	targets := build.Targets()
	if len(lines) != len(targets) {
		t.Fatalf("%d lines for %d targets:\n%s", len(lines), len(targets), stdout.String())
	}
	for i, line := range lines {
		if !strings.HasPrefix(line, targets[i]+": ") {
			t.Errorf("line %d is %q, want the target %s", i+1, line, targets[i])
		}
	}
}

// failingWriter fails every write.
type failingWriter struct{}

var errWrite = stdErrors.New("write failed")

func (failingWriter) Write([]byte) (int, error) { return 0, errWrite }

// covers: VR-1363
func TestVersionWriteFailure(t *testing.T) {
	_, err := dispatch([]string{"version"}, failingWriter{}, failingWriter{})
	appErr, ok := errors.FromError(err)
	if !ok {
		t.Fatalf("expected *errors.Error, got %T: %v", err, err)
	}
	if !appErr.HasRoute("dispatch->cmdVersion.OutputWriteFailed") {
		t.Errorf("unexpected failure path: %s", appErr.Route())
	}
	if !errors.Is(err, errWrite) {
		t.Errorf("the writer's error is not the cause: %v", err)
	}
}
