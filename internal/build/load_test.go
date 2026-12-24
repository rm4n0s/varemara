package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/hosttest"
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

// TestHiddenFiles: a file whose name starts with a dot belongs to no package,
// whatever its ending. macOS writes the attributes of a file into one beside it on
// a disk that keeps none (AppleDouble), and Emacs marks a file that it changes with
// a link that leads nowhere.
// covers: VR-0001
func TestHiddenFiles(t *testing.T) {
	needCC(t)
	const attributes = "\x00\x05\x16\x07\x00\x02\x00\x00Mac OS X        \xff"
	files := map[string]string{
		"main_test.vare":  "package main\n\nimport \"testing\"\n\nfunc TestTwice(t *testing.T) {}\n",
		"empty/._no.vare": attributes,
	}
	for name, text := range twiceProgram {
		files[name] = text
	}
	for _, name := range []string{"._main.vare", "._main_test.vare", "._twice.c", "._twice.h", "._x_amd64.s", "._x.s"} {
		files[name] = attributes
	}
	dir := writeTree(t, files)
	if err := os.Symlink("somebody@somewhere.1234", filepath.Join(dir, ".#main.vare")); err != nil {
		t.Fatal(err)
	}

	cc, err := FindCC("")
	if err != nil {
		t.Fatal(err)
	}
	res, err := Build(Options{Dir: dir, Output: filepath.Join(t.TempDir(), "program"), CC: hosttest.OpenCC(t, cc), Backend: BackendC})
	if err != nil {
		t.Fatal(err)
	}
	if res.Diags.Len() > 0 {
		t.Errorf("diagnostics: %v", res.Diags)
	}
	var diags source.Diagnostics
	if _, err := (&Config{}).LoadTest(dir, source.NewSet(), &diags); err != nil || diags.Len() > 0 {
		t.Errorf("the package with its tests: %v %v", err, &diags)
	}
	list, err := ListPackages(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].Dir != dir || !list[0].HasTests {
		t.Errorf("the packages are %+v, want the one in %s alone, with tests", list, dir)
	}
	if err := os.Remove(filepath.Join(dir, "main_test.vare")); err != nil {
		t.Fatal(err)
	}
	if list, err = ListPackages(dir); err != nil || len(list) != 1 || list[0].HasTests {
		t.Errorf("without the test file: %+v %v, want one package without tests", list, err)
	}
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
