package e2e

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/testutil"
)

// vtestDir holds the packages with tests written in Varemara, one
// directory each; stdDir is the tree of the standard library.
const (
	vtestDir = "../../testdata/vtest"
	stdDir   = "../../std"
)

// TestVaremaraTests runs "varemara test" on every package of
// testdata/vtest and on every package of the standard library that has
// tests, with gcc and with clang, plain, under the sanitizers and with
// the optimizer (SPEC §15).
func TestVaremaraTests(t *testing.T) {
	entries, err := os.ReadDir(vtestDir)
	if err != nil {
		t.Fatal(err)
	}
	var dirs []string
	for _, entry := range entries {
		if entry.IsDir() {
			dirs = append(dirs, filepath.Join(vtestDir, entry.Name()))
		}
	}
	if len(dirs) == 0 {
		t.Fatalf("no package with tests in %s", vtestDir)
	}
	// The packages of the library that have a test file. They must
	// pass: a package of the library has no want-fail.
	library := map[string]bool{}
	err = filepath.WalkDir(stdDir, func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(path, build.TestSuffix) {
			library[filepath.Dir(path)] = true
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	for dir := range library {
		dirs = append(dirs, dir)
	}
	sort.Strings(dirs)

	variants := testutil.Variants(t)
	if len(variants) == 0 {
		t.Skip("no C compiler is installed: gcc or clang is needed to build the tests")
	}
	compiler := testutil.BuildCompiler(t)
	// The packages run side by side; the group ends when all have.
	t.Run("packages", func(t *testing.T) {
		for _, dir := range dirs {
			name := filepath.Base(dir)
			if library[dir] {
				rel, err := filepath.Rel(stdDir, dir)
				if err != nil {
					t.Fatal(err)
				}
				name = "std/" + filepath.ToSlash(rel)
			}
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				if library[dir] {
					testutil.PassTests(t, compiler, dir, variants)
					return
				}
				testutil.RunTests(t, compiler, dir, variants, *update)
			})
		}
	})
}
