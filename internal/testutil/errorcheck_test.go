package testutil

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/source"
)

func TestWantedErrors(t *testing.T) {
	src := "package p\n" +
		"var a int = \"s\" // ERROR \"cannot use\"\n" +
		"var b = 1\n" +
		"var c = x // ERROR \"undefined: x\"\n" +
		"var d = \"a\" // a comment with \"quotes\"\n" +
		"var e = y // ERROR \"cannot use \"a\" (untyped string constant) as int\"\n" +
		"var f = z // ERROR without a text\n"
	got := WantedErrors([]byte(src))
	want := map[int]string{
		2: "cannot use",
		4: "undefined: x",
		6: "cannot use \"a\" (untyped string constant) as int",
	}
	if len(got) != len(want) {
		t.Errorf("%d marks, want %d: %v", len(got), len(want), got)
	}
	for line, text := range want {
		if got[line] != text {
			t.Errorf("line %d: %q, want %q", line, got[line], text)
		}
	}
}

// TestErrorCheck runs ErrorCheck on programs whose marks are right. (That
// it fails on wrong marks is seen whenever a test of testdata/errors
// fails; a test cannot ask for a failure of its own *testing.T.)
func TestErrorCheck(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "one.vare")
	src := "package p\n\nvar a int = \"s\" // ERROR \"cannot use \"s\" (untyped string constant) as int value\"\nvar b = a\nvar c = missing // ERROR \"undefined: missing\"\n"
	if err := os.WriteFile(file, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	if marks := ErrorCheck(t, file); marks != 2 {
		t.Errorf("%d marks, want 2", marks)
	}

	// A directory is one package of several files; a syntax error is a
	// diagnostic like any other, and then the checker does not run.
	pkg := filepath.Join(dir, "pkg")
	if err := os.Mkdir(pkg, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pkg, "a.vare"), []byte("package p\n\nvar a = b // ERROR \"undefined: b\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pkg, "c.vare"), []byte("package p\n\nvar c = a\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if marks := ErrorCheck(t, pkg); marks != 1 {
		t.Errorf("%d marks, want 1", marks)
	}

	syntax := filepath.Join(dir, "syntax.vare")
	if err := os.WriteFile(syntax, []byte("package p\n\nvar = 1 // ERROR \"expected 'IDENT', found '='\"\nvar d int = \"not checked\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if marks := ErrorCheck(t, syntax); marks != 1 {
		t.Errorf("%d marks, want 1", marks)
	}
}

// TestCompareLibrary compares the diagnostics of the library with the lines of the file
// "library": each needs the other.
func TestCompareLibrary(t *testing.T) {
	got := []source.Diagnostic{
		{File: "std:a/a.vare", Msg: "profile safety (SP-2): recursion: a.F->a.F"},
		{File: "std:b/b.vare", Msg: "profile safety (SP-6): the error of f() is dropped"},
	}
	a, b := "std:a/a.vare: recursion: a.F->a.F", "std:b/b.vare: the error of f() is dropped"
	tests := []struct {
		name string
		want []string
		n    int
		text string
	}{
		{"every one is named", []string{a, b}, 0, ""},
		{"one is not named", []string{a}, 1, "unexpected diagnostic in the library: std:b/b.vare: profile safety (SP-6)"},
		{"the message of another file", []string{a, "std:a/a.vare: the error of f() is dropped"}, 2, "unexpected diagnostic in the library: std:b/b.vare"},
		{"a line that names none", []string{a, b, "std:c/c.vare: recursion"}, 1, "no diagnostic in the library as the file library says: std:c/c.vare: recursion"},
		{"a line without a message", []string{a, b, "std:c/c.vare"}, 1, "says: std:c/c.vare"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			differ := compareLibrary(tt.want, got)
			if len(differ) != tt.n {
				t.Fatalf("%d differences, want %d: %q", len(differ), tt.n, differ)
			}
			if tt.n > 0 && !strings.Contains(differ[0], tt.text) {
				t.Errorf("%q, want %q in it", differ[0], tt.text)
			}
		})
	}
}

// TestLoadErrors checks the two failures of load by their routes: the file
// "tested" that cannot be read, and a path that is no pattern for Glob.
func TestLoadErrors(t *testing.T) {
	unreadable := t.TempDir()
	if err := os.Mkdir(filepath.Join(unreadable, testedFile), 0o700); err != nil {
		t.Fatal(err)
	}
	badPattern := filepath.Join(t.TempDir(), "dir[")
	if err := os.Mkdir(badPattern, 0o700); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name      string
		path      string
		wantTag   string
		wantRoute string
	}{
		{"the file tested cannot be read", unreadable, tagTestedUnread, "load.TestedUnread"},
		{"the path is no pattern for Glob", badPattern, tagTestedGlobFailed, "load.TestedGlobFailed"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var diags source.Diagnostics
			_, err := load(tt.path, source.NewSet(), &diags)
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
		})
	}
}

// TestProfileErrors checks the failures of the programs that ask for a profile by
// their routes: a vare.mod, a file of flags or one of the library that cannot be read, and a flag that
// the harness does not know.
func TestProfileErrors(t *testing.T) {
	dir := func(names ...string) string {
		dir := t.TempDir()
		for _, name := range names {
			if err := os.Mkdir(filepath.Join(dir, name), 0o700); err != nil {
				t.Fatal(err)
			}
		}
		return dir
	}
	odd := dir()
	if err := os.WriteFile(filepath.Join(odd, flagsFile), []byte("-release\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	profiled := func(path string) error {
		_, _, err := checkBuilt(path)
		return err
	}
	asks := func(path string) error {
		_, err := isBuilt(path)
		return err
	}
	library := func(path string) error {
		_, err := libraryLines(path)
		return err
	}
	tests := []struct {
		name  string
		err   error
		route string
	}{
		{"the vare.mod is a directory", asks(dir(build.ModFile)), "isBuilt.ModuleUnread"},
		{"the file flags is a directory", profiled(dir(flagsFile)), "checkBuilt.FlagsUnread"},
		{"a flag of another kind", profiled(odd), "checkBuilt.UnknownFlag"},
		{"the file library is a directory", library(dir(libraryName)), "libraryLines.LibraryUnread"},
		{"no program", profiled(dir()), "checkBuilt->Build"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			appErr, ok := errors.FromError(tt.err)
			if !ok {
				t.Fatalf("expected *errors.Error, got %T: %v", tt.err, tt.err)
			}
			if !appErr.HasRoute(tt.route) {
				t.Errorf("unexpected failure path: %s", appErr.Route())
			}
		})
	}
}
