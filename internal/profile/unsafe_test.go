package profile_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/profile"
)

var (
	importsUnsafe = regexp.MustCompile(`(?m)^(import[ \t]+|[ \t]+)(\w+[ \t]+)?"unsafe"$`)
	// The unsafe column follows the five package details. Target columns can precede the rule.
	unsafeRow   = regexp.MustCompile("(?m)^\\| (`[^|\\n]*`) \\|(?:[^|\\n]*\\|){5} (yes|no) \\|(?:[^|\\n]*\\|)* `VL-[0-9]{4}`: [^|\\n]* \\|$")
	unsafeNoRow = regexp.MustCompile(`The packages without a row that import it are ([^.]*)\.`)
	inBackticks = regexp.MustCompile("`([^`]+)`")
)

// TestUnsafeInLibrary: the packages of the library that import unsafe are those of
// the compiler's list, and std/README.md says yes for them and no for every other.
//
// covers: VR-3219
func TestUnsafeInLibrary(t *testing.T) {
	std := filepath.Join("..", "..", "std")
	imports := map[string]bool{} // every package of the library: whether it imports unsafe
	err := filepath.WalkDir(std, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == "testdata" {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(path, ".vare") || strings.HasSuffix(path, "_test.vare") {
			return nil
		}
		text, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(std, filepath.Dir(path))
		if err != nil {
			return err
		}
		name := filepath.ToSlash(rel)
		imports[name] = imports[name] || importsUnsafe.Match(text)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(imports) < 150 {
		t.Fatalf("%d packages in the library, want more than 150", len(imports))
	}
	readme, err := os.ReadFile(filepath.Join(std, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	said := map[string]bool{}
	for _, row := range unsafeRow.FindAllStringSubmatch(string(readme), -1) {
		for _, name := range inBackticks.FindAllStringSubmatch(row[1], -1) {
			said[name[1]] = row[2] == "yes"
		}
	}
	if len(said) < 150 {
		t.Fatalf("%d packages in the table of std/README.md, want more than 150", len(said))
	}
	more := unsafeNoRow.FindSubmatch(readme)
	if more == nil {
		t.Fatal("std/README.md does not say which packages without a row import unsafe")
	}
	for _, name := range inBackticks.FindAllSubmatch(more[1], -1) {
		said[string(name[1])] = true
	}
	names := make([]string, 0, len(imports))
	for name := range imports {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		if got := profile.UnsafeInLibrary(name); got != imports[name] {
			t.Errorf("%s: the list of the compiler says %t, its files %t", name, got, imports[name])
		}
		if said[name] != imports[name] {
			t.Errorf("%s: std/README.md says %t, its files %t", name, said[name], imports[name])
		}
	}
	for name := range said {
		if _, ok := imports[name]; !ok && name != "unsafe" {
			t.Errorf("std/README.md says that %s imports unsafe or not, and it is no package of the library", name)
		}
	}
}
