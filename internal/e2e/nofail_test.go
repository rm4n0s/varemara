package e2e

import (
	"io/fs"
	"os"
	pathpkg "path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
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

	// Each package is asked about by itself, so they are asked side by side.
	var mu sync.Mutex // kept, asked
	asked := 0
	t.Run("packages", func(t *testing.T) {
		for _, path := range packages {
			t.Run(path, func(t *testing.T) {
				t.Parallel()
				dir := filepath.Join(root, filepath.FromSlash(path))
				list := noFail(t, dir, "")
				// A shared signature can fail on one target and be a stub
				// on another. Check both bodies before judging a line stale.
				var targets []string
				switch path {
				case "net":
					targets = []string{"linux/amd64", "darwin/arm64", "android/arm64"}
				case "crypto/x509":
					targets = []string{"linux/amd64", "darwin/arm64"}
				case "os/exec", "path/filepath":
					targets = []string{"linux/amd64", "windows/amd64"}
				}
				for _, target := range targets {
					if target != runtime.GOOS+"/"+runtime.GOARCH {
						list = append(list, noFail(t, dir, target)...)
					}
				}
				mu.Lock()
				asked++
				mu.Unlock()
				for _, f := range list {
					key := path + " " + f.name
					mu.Lock()
					_, ok := kept[key]
					if ok {
						kept[key] = true
					}
					mu.Unlock()
					if !ok {
						t.Errorf("%s:%d: %s has cant and cannot fail: take the cant out, or give %q its line in std/nofail.txt", f.at.File, f.at.Line, f.name, key)
					}
				}
			})
		}
	})
	if asked < len(packages) {
		return // a package that was not read, or that -run left out, has not named its functions
	}
	for key, seen := range kept {
		if !seen {
			t.Errorf("std/nofail.txt has a line for %s, which the command does not name", key)
		}
	}
}

// A bareCant is a function that has cant and cannot fail, and where it stands.
type bareCant struct {
	name string
	at   source.Position
}

// noFail returns the functions of the package in dir that have cant and cannot
// fail.
func noFail(t *testing.T, dir, target string) []bareCant {
	t.Helper()
	set := source.NewSet()
	var diags source.Diagnostics
	pkgs, err := (&build.Config{Target: target}).LoadPackage(dir, set, &diags)
	if err != nil {
		t.Fatalf("%s: %v", dir, err)
	}
	if diags.Len() > 0 {
		var sb strings.Builder
		diags.Sort(set)
		if err := diags.Print(&sb, set); err != nil {
			t.Fatal(err)
		}
		t.Fatalf("%s:\n%s", dir, sb.String())
	}
	p := pkgs[len(pkgs)-1]
	var list []bareCant
	for _, f := range build.CallGraph(pkgs).NoFail(routes.Package{Path: p.Path, Files: p.Files, Info: p.Result.Info}) {
		list = append(list, bareCant{name: f.Name, at: set.Position(f.Pos)})
	}
	return list
}
