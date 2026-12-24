package build

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/source"
)

// A ListedPackage is a package that ListPackages found.
type ListedPackage struct {
	Dir      string // the directory, below the one that was asked for
	Path     string // the import path, as a program writes it
	HasTests bool   // the package has a file that ends in _test.vare
}

// ListPackages returns the packages in the directory root and below it, in
// the order of their directories: what the pattern "root/..." names. A
// package is a directory with a file that ends in .vare. A directory is left
// out with all that is below it when its name starts with a dot or an
// underscore or is testdata, as the go command does, and when it is a
// module of its own, with a file vare.mod. The root itself is never left out.
//
// ListPackages fails with the tags of FindModule, and with
// PackageReadFailed when a directory cannot be read.
func ListPackages(root string) ([]ListedPackage, error) {
	// A mistake in the vare.mod is told when a package is built.
	mod, err := FindModule(root, &source.Set{}, &source.Diagnostics{})
	if err != nil {
		return nil, err
	}
	library := isStdModule(mod)
	_, err = os.Stat(filepath.Join(mod.Dir, ModFile))
	loose := err != nil // no vare.mod: every directory is a module of its own
	var list []ListedPackage
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			return nil
		}
		if path != root {
			name := d.Name()
			if strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") || name == "testdata" {
				return filepath.SkipDir
			}
			if _, err := os.Stat(filepath.Join(path, ModFile)); err == nil {
				return filepath.SkipDir
			}
		}
		entries, err := os.ReadDir(path)
		if err != nil {
			return err
		}
		p := ListedPackage{Dir: path, Path: mod.Path}
		found := false
		for _, e := range entries {
			if !e.IsDir() && !isHidden(e.Name()) && strings.HasSuffix(e.Name(), ".vare") {
				found = true
				p.HasTests = p.HasTests || strings.HasSuffix(e.Name(), "_test.vare")
			}
		}
		if !found {
			return nil
		}
		abs, err := filepath.Abs(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(mod.Dir, abs)
		if err != nil {
			return err
		}
		if rel = filepath.ToSlash(rel); rel != "." {
			p.Path = mod.Path + "/" + rel
			switch {
			case library:
				p.Path = rel
			case loose:
				p.Path = filepath.Base(abs)
			}
		}
		list = append(list, p)
		return nil
	})
	if err != nil {
		return nil, errors.NewErr(TagPackageReadFailed, err).SetMetadata("dir", root)
	}
	return list, nil
}
