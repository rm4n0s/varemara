package build

import (
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"
)

// names returns the names of what a directory has.
func names(t *testing.T, dir string) string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var list []string
	for _, e := range entries {
		list = append(list, e.Name())
	}
	return strings.Join(list, " ")
}

// TestWriteFile: a file gets its name when it is whole; after an error the one
// from before is as it was, and nothing else is left. Each error names the file
// that was asked for, and not the temporary one.
// covers: VR-2111
func TestWriteFile(t *testing.T) {
	const tag = "TestWriteFailed"
	whole := func(w io.Writer) error {
		_, err := io.WriteString(w, "new")
		return err
	}
	half := func(w io.Writer) error {
		if _, err := io.WriteString(w, "ne"); err != nil {
			return err
		}
		return io.ErrShortWrite
	}
	for _, tt := range []struct {
		name  string
		setup func(t *testing.T, dir string)
		write func(io.Writer) error
		file  string
		after string // the names in the directory
		text  string // what the file has
		route string
		says  string
	}{
		{"a new file", nil, whole, "file", "file", "new", "", ""},
		{"a file from before", func(t *testing.T, dir string) { write(t, dir, "file", "old") }, whole, "file", "file", "new", "", ""},
		{"half a file", nil, half, "file", "", "", "WriteFile->Output.create." + tag, "short write"},
		{"half a file, and one from before", func(t *testing.T, dir string) { write(t, dir, "file", "old") }, half, "file", "file", "old", "WriteFile->Output.create." + tag, "short write"},
		{"an error with a tag of its own", nil, func(io.Writer) error { return errors.New("Other", "other") }, "file", "", "", ".Other", "other"},
		{"a file that nobody may write to", func(t *testing.T, dir string) {
			if os.Geteuid() == 0 {
				t.Skip("nothing is forbidden to root")
			}
			write(t, dir, "file", "old")
			if err := os.Chmod(filepath.Join(dir, "file"), 0o444); err != nil {
				t.Fatal(err)
			}
		}, whole, "file", "file", "old", "WriteFile." + tag, "permission denied"},
		{"no such directory", nil, whole, "none/file", "", "", "WriteFile->Output.create." + tag, "none/file: no such file or directory"},
		{"a directory with the name", func(t *testing.T, dir string) { write(t, dir, "file/in", "old") }, whole, "file", "file", "", "WriteFile->Output.Commit." + tag, "file"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			if tt.setup != nil {
				if err := os.MkdirAll(filepath.Join(dir, filepath.Dir("file/in")), 0o755); err != nil {
					t.Fatal(err)
				}
				if !strings.Contains(tt.name, "directory") {
					if err := os.Remove(filepath.Join(dir, "file")); err != nil {
						t.Fatal(err)
					}
				}
				tt.setup(t, dir)
			}
			file := filepath.Join(dir, tt.file)
			err := WriteFile(tag, file, 0o644, tt.write)
			if got := names(t, dir); got != tt.after {
				t.Errorf("the directory has %q, want %q", got, tt.after)
			}
			if tt.text != "" {
				if text, err := os.ReadFile(file); err != nil || string(text) != tt.text {
					t.Errorf("the file has %q (%v), want %q", text, err, tt.text)
				}
			}
			if tt.route == "" {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			appErr, ok := errors.FromError(err)
			if !ok {
				t.Fatalf("expected *errors.Error, got %T: %v", err, err)
			}
			if !appErr.HasRoute(tt.route) {
				t.Errorf("unexpected failure path: %s", appErr.Route())
			}
			if !strings.Contains(err.Error(), tt.says) || strings.Contains(err.Error(), unfinishedPrefix) {
				t.Errorf("the error says %q, want %q", err, tt.says)
			}
			if tt.route != ".Other" && appErr.Metadata["file"] != file {
				t.Errorf("the error names the file %v", appErr.Metadata["file"])
			}
		})
	}
}

// TestOutput: what is no file is written where it is and is not taken away; a
// second writer at one temporary name is refused.
func TestOutput(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("there is no /dev/null")
	}
	null := NewOutput(os.DevNull)
	if null.Temp != os.DevNull {
		t.Errorf("%s is written at %s", os.DevNull, null.Temp)
	}
	if err := null.create("X", 0o755, func(w io.Writer) error {
		_, err := io.WriteString(w, "nothing")
		return err
	}); err != nil {
		t.Error(err)
	}
	if err := null.Commit("X"); err != nil {
		t.Error(err)
	}
	null.Discard()
	if info, err := os.Stat(os.DevNull); err != nil || info.Mode().IsRegular() {
		t.Fatalf("%s is gone", os.DevNull)
	}

	dir := t.TempDir()
	out := NewOutput(filepath.Join(dir, "file"))
	file, err := out.Create("X")
	if err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Error(err)
	}
	_, err = out.Create("X")
	appErr, ok := errors.FromError(err)
	if !ok {
		t.Fatalf("expected *errors.Error, got %T: %v", err, err)
	}
	if !appErr.HasRoute("Output.Create.X") {
		t.Errorf("unexpected failure path: %s", appErr.Route())
	}
	if got := names(t, dir); !strings.HasPrefix(got, unfinishedPrefix) || strings.Contains(got, " ") {
		t.Errorf("the directory has %q", got)
	}
	out.Discard()
	if got := names(t, dir); got != "" {
		t.Errorf("the directory has %q", got)
	}
}
