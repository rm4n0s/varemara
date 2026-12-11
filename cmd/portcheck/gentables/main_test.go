package main

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"
)

var update = flag.Bool("update", false, "write the golden file of testdata again")

const data = "../../../testdata/portcheck/gentables/"

// TestGentables converts a small tables.go that has a declaration of
// every kind that Go's has, and compares the result with the golden
// file: a table as a variable and its names as addresses of it, the
// maps as arrays sorted by the bytes of their names (Go's Properties is
// not in that order), CaseRanges as one variable, and the rest byte for
// byte.
func TestGentables(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"-go", data + "src", "-version", "0.0.0"}, &stdout, &stderr)
	if code != 0 || stderr.Len() != 0 {
		t.Fatalf("exit code %d, stderr:\n%s", code, stderr.String())
	}
	golden := data + "tables.vare"
	if *update {
		if err := os.WriteFile(golden, stdout.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(stdout.Bytes(), want) {
		t.Errorf("output:\n%swant:\n%s", stdout.String(), want)
	}

	// With -o the same text goes to a file.
	out := filepath.Join(t.TempDir(), "tables.vare")
	stdout.Reset()
	if code := run([]string{"-go", data + "src", "-version", "0.0.0", "-o", out}, &stdout, &stderr); code != 0 || stdout.Len() != 0 || stderr.Len() != 0 {
		t.Fatalf("exit code %d, stdout %q, stderr:\n%s", code, stdout.String(), stderr.String())
	}
	if got, err := os.ReadFile(out); err != nil || !bytes.Equal(got, want) {
		t.Errorf("the file of -o is not the golden file (%v)", err)
	}
}

// TestTablesOfTheLibrary makes std/unicode/tables.vare again from Go's
// source and compares: the file that is committed is what the command
// writes, and nobody edited it.
func TestTablesOfTheLibrary(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	goSrc := filepath.Join(root, "reference", "go", "src")
	if _, err := os.Stat(goSrc); err != nil {
		t.Skip("reference/go is not here (scripts/fetch-reference.sh fetches it): Go's tables cannot be read")
	}
	var stdout, stderr bytes.Buffer
	if code := run([]string{"-go", goSrc}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit code %d, stderr:\n%s", code, stderr.String())
	}
	want, err := os.ReadFile(filepath.Join(root, "std", "unicode", "tables.vare"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(stdout.Bytes(), want) {
		t.Errorf("std/unicode/tables.vare is not what gentables writes now: run \"go run ./cmd/portcheck/gentables -o std/unicode/tables.vare\" and read the difference")
	}
	// No table is left that the program would have to build when it
	// starts: no address of a literal, and no map.
	for _, built := range []string{"&RangeTable{", "map["} {
		if bytes.Contains(stdout.Bytes(), []byte(built)) {
			t.Errorf("the tables have %q", built)
		}
	}
}

// failingWriter is a writer that always fails.
type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, os.ErrClosed }

// TestGentablesErrors checks the errors that the command can end with,
// by their routes.
func TestGentablesErrors(t *testing.T) {
	// tables writes a tables.go with the text given and returns the
	// directory to name with -go.
	tables := func(text string) string {
		dir := t.TempDir()
		if err := os.MkdirAll(filepath.Join(dir, "unicode"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "unicode", "tables.go"), []byte("package unicode\n\n"+text), 0o644); err != nil {
			t.Fatal(err)
		}
		return dir
	}
	tests := []struct {
		name      string
		args      []string
		stdout    interface{ Write([]byte) (int, error) }
		wantTag   string
		wantRoute string
		wantMeta  map[string]any
	}{
		{"an argument that is no flag", []string{"unicode"}, &bytes.Buffer{}, tagUsage, "generate.GentablesUsage", nil},
		{"a flag that does not exist", []string{"-check"}, &bytes.Buffer{}, tagUsage, "generate.GentablesUsage", nil},
		{"no tables.go", []string{"-go", t.TempDir()}, &bytes.Buffer{}, tagTablesReadFailed, "generate.TablesReadFailed", nil},
		{"a tables.go with a syntax error", []string{"-go", tables("var x = {\n")}, &bytes.Buffer{}, tagTablesParseFailed, "generate->convert.TablesParseFailed", nil},
		{"a function", []string{"-go", tables("func f() {}\n")}, &bytes.Buffer{}, tagTablesUnknown, "generate->convert.TablesUnknown", map[string]any{"line": 3}},
		{"a variable with two names", []string{"-go", tables("var a, b = 1, 2\n")}, &bytes.Buffer{}, tagTablesUnknown, "generate->convert.TablesUnknown", nil},
		{"a variable whose value is a number", []string{"-go", tables("var n = 1\n")}, &bytes.Buffer{}, tagTablesUnknown, "generate->convert.TablesUnknown", map[string]any{"name": "n"}},
		{"the address of something that is no literal", []string{"-go", tables("var p = &q\n")}, &bytes.Buffer{}, tagTablesUnknown, "generate->convert.TablesUnknown", map[string]any{"name": "p"}},
		{"a slice after a name for another one", []string{"-go", tables("var A = _A\nvar _B = []int{1}\n")}, &bytes.Buffer{}, tagTablesUnknown, "generate->convert.TablesUnknown", map[string]any{"name": "_B", "want": "_A"}},
		{"a block with a line that names no table", []string{"-go", tables("var (\n\tA = 1\n)\n")}, &bytes.Buffer{}, tagTablesUnknown, "generate->convert->block.TablesUnknown", nil},
		{"a map with an element without a key", []string{"-go", tables("var M = map[string]*RangeTable{A}\n")}, &bytes.Buffer{}, tagTablesUnknown, "generate->convert->table.TablesUnknown", map[string]any{"name": "M"}},
		{"a map with a key that is no string", []string{"-go", tables("var M = map[string]*RangeTable{k: A}\n")}, &bytes.Buffer{}, tagTablesUnknown, "generate->convert->table.TablesUnknown", nil},
		{"a map with a value that is no name", []string{"-go", tables("var M = map[string]*RangeTable{\"a\": f()}\n")}, &bytes.Buffer{}, tagTablesUnknown, "generate->convert->table.TablesUnknown", nil},
		{"a map with a key twice", []string{"-go", tables("var M = map[string]*RangeTable{\"a\": A, \"a\": B}\n")}, &bytes.Buffer{}, tagTablesUnknown, "generate->convert->table.TablesUnknown", map[string]any{"key": "\"a\""}},
		{"the text cannot be written", []string{"-go", data + "src"}, failingWriter{}, tagOutputWriteFailed, "generate.OutputWriteFailed", nil},
		{"the file cannot be written", []string{"-go", data + "src", "-o", filepath.Join(t.TempDir(), "none", "tables.vare")}, &bytes.Buffer{}, tagOutputWriteFailed, "generate.OutputWriteFailed", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := generate(tt.args, tt.stdout)
			appErr, isApp := errors.FromError(err)
			if !isApp {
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

	t.Run("an error is printed with its route, and the exit code is 1", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run([]string{"-go", t.TempDir()}, &stdout, &stderr)
		if code != 1 || stdout.Len() != 0 || !strings.Contains(stderr.String(), "gentables: ") || !strings.Contains(stderr.String(), "  route: generate.TablesReadFailed\n") {
			t.Errorf("exit code %d, stdout %q, stderr:\n%s", code, stdout.String(), stderr.String())
		}
	})
}
