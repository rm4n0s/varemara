package parser

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/source"
)

// FuzzParseFile gives the parser any bytes: it must end, without a panic,
// return a tree that can be walked, and never give two diagnostics for one
// position. The seeds are the test files of the parser and of the lexer.
func FuzzParseFile(f *testing.F) {
	for _, pattern := range []string{"../../testdata/parser/*.vare", "../../testdata/lexer/*.vare"} {
		files, err := filepath.Glob(pattern)
		if err != nil {
			f.Fatal(err)
		}
		if len(files) == 0 {
			f.Fatalf("no file matches %s", pattern)
		}
		for _, path := range files {
			src, err := os.ReadFile(path)
			if err != nil {
				f.Fatal(err)
			}
			f.Add(src)
		}
	}
	f.Fuzz(func(t *testing.T, src []byte) {
		set := source.NewSet()
		file := set.Add(&source.File{Name: "fuzz.vare", Content: src})
		var diags source.Diagnostics
		tree := ParseFile(file, &diags)
		if tree == nil {
			t.Fatal("no tree")
		}
		if tree.Name == nil {
			t.Fatal("a tree without a package name")
		}
		ast.Inspect(tree, func(ast.Node) bool { return true })

		diags.Sort(set) // removes equal diagnostics
		list := diags.List()
		for i := 1; i < len(list); i++ {
			if list[i].Pos == list[i-1].Pos {
				t.Fatalf("two diagnostics at %s: %q and %q", set.Position(list[i].Pos), list[i-1].Msg, list[i].Msg)
			}
		}
	})
}
