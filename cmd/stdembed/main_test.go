package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"
)

// tree copies testdata/tree into a new directory, which the command may
// write into.
func tree(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(filepath.Join("testdata", "tree"))); err != nil {
		t.Fatal(err)
	}
	return dir
}

// TestList checks the lines that the command writes for a small tree: a
// test file, a testdata directory and the documents are not in them.
func TestList(t *testing.T) {
	dir := tree(t)
	var stderr bytes.Buffer
	if code := run([]string{dir}, &stderr); code != 0 {
		t.Fatalf("exit code %d: %s", code, stderr.String())
	}
	got, err := os.ReadFile(filepath.Join(dir, listFile))
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile(filepath.Join("testdata", "want.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("the command wrote:\n%s\nwant:\n%s", got, want)
	}
	// What was written is what -check asks for.
	if code := run([]string{"-check", dir}, &stderr); code != 0 {
		t.Errorf("-check: exit code %d: %s", code, stderr.String())
	}
}

// TestListTools checks the lines that the command writes for a directory that
// is called tools: the package is tools, and the file vare.mod of the module is
// carried too, with the same rules for the other files.
func TestListTools(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "tools")
	if err := os.CopyFS(dir, os.DirFS(filepath.Join("testdata", "tree"))); err != nil {
		t.Fatal(err)
	}
	var stderr bytes.Buffer
	if code := run([]string{dir}, &stderr); code != 0 {
		t.Fatalf("exit code %d: %s", code, stderr.String())
	}
	got, err := os.ReadFile(filepath.Join(dir, listFile))
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile(filepath.Join("testdata", "want-tools.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("the command wrote:\n%s\nwant:\n%s", got, want)
	}
	if code := run([]string{"-check", dir}, &stderr); code != 0 {
		t.Errorf("-check: exit code %d: %s", code, stderr.String())
	}
}

// TestCommandErrors checks every failure of the command by its route.
func TestCommandErrors(t *testing.T) {
	outOfDate := tree(t)
	if err := command([]string{outOfDate}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(outOfDate, "pkg", "new.vare"), []byte("package pkg\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	blocked := tree(t)
	if err := os.Mkdir(filepath.Join(blocked, listFile), 0o755); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name      string
		args      []string
		wantTag   string
		wantRoute string
	}{
		{"no such flag", []string{"-write"}, tagUsage, "command.StdembedUsage"},
		{"two directories", []string{"a", "b"}, tagUsage, "command.StdembedUsage"},
		{"no such directory", []string{filepath.Join(t.TempDir(), "none")}, tagTreeReadFailed, "command->list.LibraryReadFailed"},
		{"no list to check", []string{"-check", tree(t)}, tagListReadFailed, "command.ListReadFailed"},
		{"a list that cannot be written", []string{blocked}, tagListWriteFailed, "command.ListWriteFailed"},
		{"a file that the list does not have", []string{"-check", outOfDate}, tagListOutOfDate, "command.ListOutOfDate"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := command(tt.args)
			appErr, ok := errors.FromError(err)
			if !ok {
				t.Fatalf("expected *errors.Error, got %T: %v", err, err)
			}
			if appErr.Tag != tt.wantTag || !appErr.HasRoute(tt.wantRoute) {
				t.Errorf("unexpected failure: %s", appErr.Route())
			}
		})
	}
}

// TestRunReports checks that an error goes to the standard error output
// with its route, and the exit code.
func TestRunReports(t *testing.T) {
	var stderr bytes.Buffer
	if code := run([]string{"-write"}, &stderr); code != 1 {
		t.Errorf("exit code %d, want 1", code)
	}
	if text := stderr.String(); !strings.HasPrefix(text, "stdembed: ") || !strings.Contains(text, "route: command.StdembedUsage") {
		t.Errorf("stderr: %q", text)
	}
	r, w := io.Pipe()
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
	if code := run([]string{"-write"}, w); code != 2 {
		t.Errorf("a report that cannot be written: exit code %d, want 2", code)
	}
}
