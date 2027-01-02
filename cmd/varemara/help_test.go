package main

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"
)

// covers: VR-3585
func TestHelpFlags(t *testing.T) {
	t.Chdir(t.TempDir())
	commands := []string{"build", "run", "test", "transpile", "cant", "grows", "cover", "destiny", "stack", "manifest", "version", "dev"}
	for _, tool := range tools {
		if !tool.internal {
			commands = append(commands, tool.name)
		}
	}
	for _, flag := range []string{"--help", "-help", "-h"} {
		t.Run(flag, func(t *testing.T) {
			var out, diag bytes.Buffer
			if code := run([]string{flag}, &out, &diag); code != 0 || diag.Len() != 0 || !strings.HasPrefix(out.String(), "Usage: varemara ") || !strings.HasSuffix(out.String(), "\n") {
				t.Fatalf("status %d, stdout %q, stderr %q", code, out.String(), diag.String())
			}
			for _, cmd := range commands {
				if !strings.Contains(out.String(), "\n  "+cmd+" ") {
					t.Errorf("missing %s", cmd)
				}
			}
			for _, example := range []string{"varemara build -release -lto", "varemara run . --", "varemara --version"} {
				if !strings.Contains(out.String(), example) {
					t.Errorf("missing %s", example)
				}
			}
			for _, tc := range []struct {
				args  []string
				out   io.Writer
				route string
			}{
				{[]string{flag, "extra"}, io.Discard, "dispatch->printHelp.HelpUsage"},
				{[]string{flag}, failingWriter{}, "dispatch->printHelp.OutputWriteFailed"},
			} {
				_, err := dispatch(tc.args, tc.out, io.Discard)
				app, ok := errors.FromError(err)
				if !ok {
					t.Fatalf("expected tagged error, got %v", err)
				}
				if !app.HasRoute(tc.route) {
					t.Errorf("unexpected route %s", app.Route())
				}
			}
		})
	}
}
