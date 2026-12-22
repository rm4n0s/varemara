package e2e

import (
	"io/fs"
	"os"
	pathpkg "path"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/routes"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/std"
)

// TestNoBareCant holds the library to SPEC §6: a function of it that
// cannot fail has no cant, unless std/nofail.txt says why it keeps it. It
// does what "varemara dev nofail" does for every package of std. A line of
// the file for a function that the command does not name any more fails too.
// covers: VR-2284
func TestNoBareCant(t *testing.T) {
	root := filepath.Join("..", "..", "std")

	// The lines of the file: the import path, the name, the reason.
	data, err := os.ReadFile(filepath.Join(root, "nofail.txt"))
	if err != nil {
		t.Fatal(err)
	}
	kept := map[string]bool{}
	for i, line := range strings.Split(string(data), "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.SplitN(line, " ", 3)
		if len(fields) < 3 || strings.TrimSpace(fields[2]) == "" {
			t.Fatalf("std/nofail.txt:%d: a line is the import path, the name and the reason", i+1)
		}
		kept[fields[0]+" "+fields[1]] = false
	}

	// The packages: every directory of the library with a source file.
	// Those of the table of std/README.md are among them, and the ones
	// behind internal/, which have the types of the hashes.
	var packages []string
	err = fs.WalkDir(std.FS, ".", func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(path, ".vare") && !strings.HasSuffix(path, "_test.vare") {
			if dir := pathpkg.Dir(path); len(packages) == 0 || packages[len(packages)-1] != dir {
				packages = append(packages, dir)
			}
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(packages)
	packages = slices.Compact(packages)

	for _, path := range packages {
		set := source.NewSet()
		var diags source.Diagnostics
		pkgs, err := (&build.Config{}).LoadPackage(filepath.Join(root, filepath.FromSlash(path)), set, &diags)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		if diags.Len() > 0 {
			var sb strings.Builder
			diags.Sort(set)
			if err := diags.Print(&sb, set); err != nil {
				t.Fatal(err)
			}
			t.Fatalf("%s:\n%s", path, sb.String())
		}
		p := pkgs[len(pkgs)-1]
		for _, f := range build.CallGraph(pkgs).NoFail(routes.Package{Path: p.Path, Files: p.Files, Info: p.Result.Info}) {
			key := path + " " + f.Name
			if _, ok := kept[key]; !ok {
				at := set.Position(f.Pos)
				t.Errorf("%s:%d: %s has cant and cannot fail: take the cant out, or give %q its line in std/nofail.txt", at.File, at.Line, f.Name, key)
				continue
			}
			kept[key] = true
		}
	}
	for key, seen := range kept {
		if !seen {
			t.Errorf("std/nofail.txt has a line for %s, which the command does not name", key)
		}
	}
}
