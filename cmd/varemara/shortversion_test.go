package main

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"
)

// covers: VR-3584
func TestShortVersion(t *testing.T) {
	for _, v := range []string{"0.25.0", "0.26.0-alpha.20270101223330"} {
		if got := versionLine(v); got != "varemara "+v+"\n" {
			t.Errorf("version line %q", got)
		}
	}
	t.Chdir(t.TempDir())
	var full bytes.Buffer
	if err := cmdVersion(nil, &full); err != nil {
		t.Fatal(err)
	}
	line, _, _ := strings.Cut(full.String(), "\n")
	for _, flag := range []string{"--version", "-version"} {
		t.Run(flag, func(t *testing.T) {
			var out, diag bytes.Buffer
			if code := run([]string{flag}, &out, &diag); code != 0 || out.String() != line+"\n" || diag.Len() != 0 {
				t.Fatalf("status %d, stdout %q, stderr %q", code, out.String(), diag.String())
			}
			for _, tc := range []struct {
				args  []string
				w     io.Writer
				route string
			}{
				{[]string{flag, "-v"}, io.Discard, "dispatch->shortVersion.VersionUsage"},
				{[]string{flag}, failingWriter{}, "dispatch->shortVersion.OutputWriteFailed"},
			} {
				_, err := dispatch(tc.args, tc.w, io.Discard)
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

// covers: VR-3584 VR-3585
func TestVersionArgument(t *testing.T) {
	needRun(t, []string{"run"})
	dir := t.TempDir()
	t.Chdir(dir)
	for name, text := range map[string]string{"vare.mod": "module example.org/flag\n", "main.vare": "package main\nimport \"os\"\nfunc main(){println(os.Args[1])}\n"} {
		if err := os.WriteFile(name, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, arg := range []string{"--version", "--help", "-help", "-h"} {
		var out, diag bytes.Buffer
		if code := run([]string{"run", ".", "--", arg}, &out, &diag); code != 0 || diag.String() != arg+"\n" || out.Len() != 0 {
			t.Fatalf("%s: status %d, stdout %q, stderr %q", arg, code, out.String(), diag.String())
		}
	}
}
