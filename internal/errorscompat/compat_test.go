package errorscompat

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// gen runs the program of the directory gen with the arguments given,
// and returns what it printed. The Go package that it is built against
// is the one of reference/errors, and nothing is fetched.
func gen(t *testing.T, args ...string) []byte {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", append([]string{"run", "."}, args...)...)
	cmd.Dir = "gen"
	cmd.Env = append(os.Environ(), "GOFLAGS=-mod=mod", "GOPROXY=off")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go run . %s: %v\n%s", strings.Join(args, " "), err, stderr.String())
	}
	return out
}

// part returns what stands in text between the line head and the line
// after it that starts with "== ", or the end.
func part(t *testing.T, text, head string) string {
	t.Helper()
	_, rest, ok := strings.Cut(text, head+"\n")
	if !ok {
		t.Fatalf("want.txt has no line %q", head)
	}
	if at := strings.Index(rest, "\n== "); at >= 0 {
		return rest[:at+1]
	}
	return rest
}

// TestErrors checks both directions with the Go package itself. The
// program testdata/run/26.7-compat, whose golden output the end-to-end
// tests compare, reads the errors that the Go package wrote and writes
// errors of its own, and prints what each answers. Here the Go package
// writes its errors again, which must be the committed ones, and reads
// both kinds: what it answers must be what the program printed.
func TestErrors(t *testing.T) {
	root := filepath.Join("..", "..")
	if _, err := os.Stat(filepath.Join(root, "reference", "errors", "go.mod")); err != nil {
		t.Skip("reference/errors is not here (scripts/fetch-reference.sh fetches it): the Go package cannot be asked")
	}
	program := filepath.Join(root, "testdata", "run", "26.7-compat")
	dir := t.TempDir()
	gen(t, "make", dir)

	want, err := os.ReadFile(filepath.Join(program, "want.txt"))
	if err != nil {
		t.Fatal(err)
	}
	written := filepath.Join(dir, "varemara.jsonl")
	if err := os.WriteFile(written, []byte(part(t, string(want), "== written")), 0o644); err != nil {
		t.Fatal(err)
	}

	t.Run("the Go package writes the errors that are committed", func(t *testing.T) {
		got, err := os.ReadFile(filepath.Join(dir, "go_errors.vare"))
		if err != nil {
			t.Fatal(err)
		}
		committed, err := os.ReadFile(filepath.Join(program, "go_errors.vare"))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, committed) {
			t.Errorf("go_errors.vare is not what the Go package writes now: run \"go run . make ../../../testdata/run/26.7-compat\" in internal/errorscompat/gen and read the difference:\n%s", got)
		}
	})

	tests := []struct {
		name, lines, head string
	}{
		{"the Go package reads what Varemara writes", written, "== the answers to what was written"},
		{"Varemara answers as the Go package for what that one writes", filepath.Join(dir, "go_errors.jsonl"), "== the answers to what Go wrote"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path, err := filepath.Abs(tt.lines)
			if err != nil {
				t.Fatal(err)
			}
			got := string(gen(t, "read", path))
			expect := part(t, string(want), tt.head)
			if got == expect {
				return
			}
			g, w := strings.Split(got, "\n"), strings.Split(expect, "\n")
			for i := range min(len(g), len(w)) {
				if g[i] != w[i] {
					t.Fatalf("line %d of the answers: the Go package says %q, Varemara %q", i+1, g[i], w[i])
				}
			}
			t.Fatalf("the Go package gives %d lines of answers, Varemara %d", len(g), len(w))
		})
	}
}
