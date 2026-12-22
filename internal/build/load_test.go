package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/source"
)

func write(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// TestParsePackage reads the files of a package: a test file is not one of
// them, unless it is named alone.
// covers: VR-0002
func TestParsePackage(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "b.vare", "package p\nvar b = a\n")
	single := write(t, dir, "a.vare", "package p\nvar a = 1\n")
	write(t, dir, "a_test.vare", "package p\nfunc TestA() {}\n")
	write(t, dir, "notes.txt", "not a source file\n")
	write(t, dir, "broken.vare", "package p\nvar = \n")
	if err := os.Mkdir(filepath.Join(dir, "sub.vare"), 0o700); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name      string
		path      string
		wantFiles []string
		wantDiags int
	}{
		{"a directory", dir, []string{"a.vare", "b.vare", "broken.vare"}, 1},
		{"a file", single, []string{"a.vare"}, 0},
		{"a test file named alone", filepath.Join(dir, "a_test.vare"), []string{"a_test.vare"}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			set := source.NewSet()
			var diags source.Diagnostics
			files, err := ParsePackage(tt.path, set, &diags)
			if err != nil {
				t.Fatal(err)
			}
			var names []string
			for _, f := range set.Files() {
				names = append(names, filepath.Base(f.Name))
			}
			if strings.Join(names, " ") != strings.Join(tt.wantFiles, " ") {
				t.Errorf("files: %v, want %v", names, tt.wantFiles)
			}
			if len(files) != len(tt.wantFiles) {
				t.Errorf("%d trees, want %d", len(files), len(tt.wantFiles))
			}
			for _, f := range files {
				if f == nil || f.Name.Name != "p" {
					t.Errorf("a tree without the package name p")
				}
			}
			if diags.Len() != tt.wantDiags {
				t.Errorf("%d diagnostics, want %d", diags.Len(), tt.wantDiags)
			}
		})
	}
}

func TestParsePackageErrors(t *testing.T) {
	dir := t.TempDir()
	empty := filepath.Join(dir, "empty")
	if err := os.Mkdir(empty, 0o700); err != nil {
		t.Fatal(err)
	}
	write(t, empty, "only_test.vare", "package p\n")
	notUTF8 := write(t, dir, "latin1.vare", "package p // caf\xe9\n")

	tests := []struct {
		name      string
		path      string
		wantTag   string
		wantRoute string
	}{
		{"a path that does not exist", filepath.Join(dir, "none"), TagPackageReadFailed, "ParsePackage->loader.parse->loader.sources.PackageReadFailed"},
		{"a directory without source files", empty, TagNoSourceFiles, "ParsePackage->loader.parse->loader.sources.NoSourceFiles"},
		{"a file that is not UTF-8", notUTF8, source.TagSourceNotUTF8, "ParsePackage->loader.parse->loader.parseFiles->loader.parseFile->loader.read->ReadFile.SourceNotUTF8"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			set := source.NewSet()
			var diags source.Diagnostics
			_, err := ParsePackage(tt.path, set, &diags)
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
			if appErr.Tag != source.TagSourceNotUTF8 && appErr.Metadata["path"] != tt.path {
				t.Errorf("metadata path = %v, want %s", appErr.Metadata["path"], tt.path)
			}
		})
	}
}
