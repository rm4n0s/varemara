package main

import (
	"bytes"
	stdErrors "errors"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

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
		{"version", []string{"version"}, exitOK, "varemara " + version + "\n", nil},
		{"build", []string{"build"}, exitError, "", []string{"varemara: build is not implemented yet", "route: dispatch->cmdBuild.NotImplemented"}},
		{"run", []string{"run"}, exitError, "", []string{"varemara: run is not implemented yet", "route: dispatch->cmdRun.NotImplemented"}},
		{"test", []string{"test"}, exitError, "", []string{"varemara: test is not implemented yet", "route: dispatch->cmdTest.NotImplemented"}},
		{"cant", []string{"cant", "F"}, exitError, "", []string{"varemara: cant is not implemented yet", "route: dispatch->cmdCant.NotImplemented"}},
		{"grows", []string{"grows", "F"}, exitError, "", []string{"varemara: grows is not implemented yet", "route: dispatch->cmdGrows.NotImplemented"}},
		{"unknown", []string{"frobnicate"}, exitError, "", []string{"varemara: unknown command", "route: dispatch.UnknownCommand"}},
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
		{"build", []string{"build"}, tagNotImplemented, "dispatch->cmdBuild.NotImplemented", map[string]any{"command": "build"}},
		{"run", []string{"run"}, tagNotImplemented, "dispatch->cmdRun.NotImplemented", map[string]any{"command": "run"}},
		{"test", []string{"test"}, tagNotImplemented, "dispatch->cmdTest.NotImplemented", map[string]any{"command": "test"}},
		{"cant", []string{"cant"}, tagNotImplemented, "dispatch->cmdCant.NotImplemented", map[string]any{"command": "cant"}},
		{"grows", []string{"grows"}, tagNotImplemented, "dispatch->cmdGrows.NotImplemented", map[string]any{"command": "grows"}},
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

// failingWriter fails every write.
type failingWriter struct{}

var errWrite = stdErrors.New("write failed")

func (failingWriter) Write([]byte) (int, error) { return 0, errWrite }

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
