package main

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// rowName is the first cell of a row of a table of std/README.md, and packageName
// each name in it.
var (
	rowName     = regexp.MustCompile("(?m)^\\| (`[^|]*`) \\|")
	packageName = regexp.MustCompile("`([^`]+)`")
)

// names returns the packages in the first cells of the tables of a text.
func names(text string) map[string]bool {
	found := map[string]bool{}
	for _, row := range rowName.FindAllStringSubmatch(text, -1) {
		for _, name := range packageName.FindAllStringSubmatch(row[1], -1) {
			found[name[1]] = true
		}
	}
	return found
}

// packagesOf returns the directories below root, as import paths, that have a file
// which ends in ext and is no test, without the internal ones, what is under
// testdata, and the directories whose names start with an underscore.
func packagesOf(t *testing.T, root, ext string) map[string]bool {
	t.Helper()
	found := map[string]bool{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		name := d.Name()
		if d.IsDir() {
			if name == "internal" || name == "testdata" || strings.HasPrefix(name, "_") || rel == "cmd" || rel == "vendor" {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(name, ext) && !strings.HasSuffix(name, "_test"+ext) {
			found[filepath.ToSlash(filepath.Dir(rel))] = true
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	delete(found, ".")
	return found
}

// TestREADME: std/README.md has a row for every package of the library, and every
// package of Go is either there or in the list of the ones that are not ported.
func TestREADME(t *testing.T) {
	std := filepath.Join("..", "..", "std")
	data, err := os.ReadFile(filepath.Join(std, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	packages, rest, ok := strings.Cut(string(data), "\n## Not ported\n")
	if !ok {
		t.Fatal("std/README.md has no list of the packages that are not ported")
	}
	rows, notPorted := names(packages), names(rest)
	library := packagesOf(t, std, ".vare")
	for name := range library {
		if !rows[name] {
			t.Errorf("%s has no row in std/README.md", name)
		}
		if notPorted[name] {
			t.Errorf("%s is in the library, and std/README.md says that it is not ported", name)
		}
	}
	for name := range rows {
		if !library[name] && !strings.Contains(name, "internal") {
			t.Errorf("std/README.md has a row for %s, which is not in the library", name)
		}
	}

	goSrc := filepath.Join("..", "..", "reference", "go", "src")
	if _, err := os.Stat(filepath.Join(goSrc, "fmt")); err != nil {
		t.Skip("reference/go is not here (scripts/fetch-reference.sh fetches it): Go's packages cannot be read")
	}
	// The directory may be a link, which WalkDir does not follow.
	goSrc, err = filepath.EvalSymlinks(goSrc)
	if err != nil {
		t.Fatal(err)
	}
	inGo := packagesOf(t, goSrc, ".go")
	for name := range inGo {
		if !rows[name] && !notPorted[name] {
			t.Errorf("Go's package %s is neither in the table of std/README.md nor in its list of packages that are not ported", name)
		}
	}
	for name := range notPorted {
		if !inGo[name] {
			t.Errorf("std/README.md says that %s is not ported, and Go has no such package", name)
		}
	}
}

// outcomesCell is the cell "Outcomes" of a row of the table of the packages: the number of
// outcomes of the package, or "none". Behind it stand the cells of the targets, and the last
// one, which is the rule of the package (SPEC §22.2).
var outcomesCell = regexp.MustCompile("(?m)^\\| `([^`|]+)` \\|.* \\| (none|[0-9]+) \\|(?: [^|]* \\|)* `VL-[0-9]{4}`: [^|]* \\|$")

// libraryRows returns the packages of the table of std/README.md, with the cell of
// outcomes of each row.
func libraryRows(t *testing.T) map[string]string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "std", "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	packages, _, ok := strings.Cut(string(data), "\n## Not ported\n")
	if !ok {
		t.Fatal("std/README.md has no list of the packages that are not ported")
	}
	rows := map[string]string{}
	for _, m := range outcomesCell.FindAllStringSubmatch(packages, -1) {
		rows[m[1]] = m[2]
	}
	if len(rows) < 100 {
		t.Fatalf("%d rows with a column of outcomes in std/README.md, want more than a hundred", len(rows))
	}
	return rows
}

// TestREADMEOutcomes: the column "Outcomes" of std/README.md is the number of
// different outcomes that the grow statements of the package have.
func TestREADMEOutcomes(t *testing.T) {
	std := filepath.Join("..", "..", "std")
	for pkg, cell := range libraryRows(t) {
		t.Run(pkg, func(t *testing.T) {
			var stderr bytes.Buffer
			files, err := parseDir(filepath.Join(std, filepath.FromSlash(pkg)), func(string) bool { return true }, &stderr)
			if err != nil {
				t.Fatalf("%v\n%s", err, stderr.String())
			}
			found := map[string]bool{}
			for _, f := range functions(files, nil) {
				for _, tag := range f.outcomes {
					found[tag] = true
				}
			}
			want := "none"
			if len(found) > 0 {
				want = strconv.Itoa(len(found))
			}
			if cell != want {
				t.Errorf("the column of outcomes of %s is %s, and its files grow %d: %s", pkg, cell, len(found), want)
			}
		})
	}
}

// TestOutcomesOfTheLibrary: "portcheck -outcomes" prints nothing for any package of the
// table of std/README.md (SPEC §17.5): every function that reaches the system grows an outcome or is in the table "Grows nothing" of its PORT.md, and the tables are true.
// covers: VR-1683 VR-1750
func TestOutcomesOfTheLibrary(t *testing.T) {
	std := filepath.Join("..", "..", "std")
	for pkg := range libraryRows(t) {
		t.Run(pkg, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code, err := checkOutcomes(std, pkg, &stdout, &stderr)
			if err != nil || code != exitOK || stdout.Len() != 0 {
				t.Errorf("portcheck -outcomes %s: exit code %d, error %v, it printed:\n%s%s", pkg, code, err, stdout.String(), stderr.String())
			}
		})
	}
}
