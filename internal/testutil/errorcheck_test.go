package testutil

import (
	"os"
	"path/filepath"
	"testing"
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
