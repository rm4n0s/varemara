package build

import (
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/rm4n0s/varemara/internal/source"
)

// TestPrefetchNames loads a module with a package whose files are named as
// those of a package of the standard library are in the diagnostics: each
// package gets its own files.
func TestPrefetchNames(t *testing.T) {
	dir := t.TempDir()
	for _, sub := range []string{"text", "std/text"} {
		if err := os.MkdirAll(filepath.Join(dir, sub), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	write(t, dir, ModFile, "module mod\n")
	write(t, dir, "main.vare", "package main\n\nimport (\n\tmine \"mod/text\"\n\tother \"mod/std/text\"\n\t\"text\"\n)\n\nvar a, b, c = mine.Mine, other.Other, text.Library\n\nfunc main() {}\n")
	write(t, filepath.Join(dir, "text"), "text.vare", "package text\n\nconst Mine = 1\n")
	write(t, filepath.Join(dir, "std/text"), "text.vare", "package text\n\nconst Other = 1\n")
	lib := fstest.MapFS{"text/text.vare": {Data: []byte("package text\n\nconst Library = 1\n")}}

	t.Chdir(dir)
	set := source.NewSet()
	var diags source.Diagnostics
	pkgs, err := (&Config{Std: lib}).Load(".", set, &diags)
	if err != nil {
		t.Fatal(err)
	}
	if diags.Len() != 0 {
		t.Fatalf("diagnostics:\n%s", diagnostics(t, set, &diags))
	}
	if len(pkgs) != 4 {
		t.Errorf("%d packages, want 4", len(pkgs))
	}
}

// TestPrefetchMistakes loads a program with a mistake in several files many
// times: the mistakes are the same, in the same order, whichever file was
// parsed first.
func TestPrefetchMistakes(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "sub"), 0o700); err != nil {
		t.Fatal(err)
	}
	write(t, dir, ModFile, "module mod\n")
	write(t, dir, "a.vare", "package main\n\nimport \"mod/sub\"\n\nvar x = = 1\n")
	write(t, dir, "b.vare", "package main\n\nvar y = = 1\n")
	write(t, filepath.Join(dir, "sub"), "c.vare", "package sub\n\nvar z = = 1\n")
	write(t, filepath.Join(dir, "sub"), "d.vare", "package sub\n\nimport \"mod/none\"\n")
	want := ""
	for i := range 20 {
		set := source.NewSet()
		var diags source.Diagnostics
		if _, err := Load(dir, set, &diags); err != nil {
			t.Fatal(err)
		}
		var got string
		for _, d := range diags.List() {
			got += set.Position(d.Pos).String() + ": " + d.Msg + "\n"
		}
		if i == 0 {
			want = got
			if diags.Len() != 4 {
				t.Fatalf("%d diagnostics, want 4:\n%s", diags.Len(), got)
			}
		}
		if got != want {
			t.Fatalf("diagnostics:\n%swant, as the first time:\n%s", got, want)
		}
	}
}
