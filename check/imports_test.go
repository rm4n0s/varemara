// Package check has the tests that go over every part of the validator: that it
// shares no code with the compiler, and what it says of every test program.
package check

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/check/testbuild"
)

const module = "github.com/rm4n0s/varemara/"

// validator says whether a package, by its path under the module, is a part of
// the validator.
func validator(path string) bool {
	return path == "check" || strings.HasPrefix(path, "check/") || path == "cmd/varecheck"
}

// wrongImport returns why a file of the package may not import the path, or "".
func wrongImport(pkg, path string) string {
	inside, ours := strings.CutPrefix(path, module)
	first, _, _ := strings.Cut(path, "/")
	switch {
	case ours && validator(pkg) && !validator(inside):
		return "the validator imports a package of the compiler"
	case ours && !validator(pkg) && validator(inside):
		return "a package of the compiler imports one of the validator"
	case validator(pkg) && !ours && strings.Contains(first, ".") && path != "github.com/rm4n0s/errors":
		return "the validator imports something else than the standard library and rm4n0s/errors"
	case validator(pkg) && path == "C":
		return "the validator links C"
	}
	return ""
}

// TestImports reads the imports of every Go file of the repository, the tests
// included: the validator shares no code with the compiler (SPEC §22.5).
// covers: VR-1981
func TestImports(t *testing.T) {
	root := testbuild.Root(t)
	files, inside := 0, 0
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if name := d.Name(); path != root && (name == "reference" || name == "testdata" || strings.HasPrefix(name, ".")) {
				return filepath.SkipDir
			}
			return nil
		}
		if filepath.Ext(path) != ".go" {
			return nil
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		pkg := filepath.ToSlash(filepath.Dir(rel))
		files++
		if validator(pkg) {
			inside++
		}
		for _, spec := range file.Imports {
			to, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return err
			}
			if why := wrongImport(pkg, to); why != "" {
				t.Errorf("%s imports %s: %s", rel, to, why)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if inside < 5 || files < inside+100 {
		t.Errorf("the test read %d files, %d of them of the validator: it does not find the repository", files, inside)
	}
}

// TestWrongImport shows that the rule of TestImports refuses what it has to.
// covers: VR-1982
func TestWrongImport(t *testing.T) {
	for _, c := range []struct {
		pkg, path string
		wrong     bool
	}{
		{"check/lowered", "strconv", false},
		{"check/lowered", "debug/elf", false},
		{"check/lowered", "github.com/rm4n0s/errors", false},
		{"cmd/varecheck", module + "check/lowered", false},
		{"check/lowered", module + "internal/lower", true},
		{"cmd/varecheck", module + "internal/obj", true},
		{"check", module + "internal/testutil", true},
		{"check/x86", "golang.org/x/arch/x86/x86asm", true},
		{"check/x86", "C", true},
		{"internal/build", module + "check/lowered", true},
		{"cmd/varemara", module + "check/native", true},
		{"internal/build", module + "internal/lower", false},
	} {
		if got := wrongImport(c.pkg, c.path); (got != "") != c.wrong {
			t.Errorf("%s imports %s: %q", c.pkg, c.path, got)
		}
	}
}
