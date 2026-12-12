package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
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
