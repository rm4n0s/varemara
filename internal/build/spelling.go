package build

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

// ignoresCase reports whether the file system of the machine takes a name whose
// letters have another case than those of the file, as macOS and Windows do
// unless they are told otherwise.
func ignoresCase() bool { return runtime.GOOS == "darwin" || runtime.GOOS == "windows" }

// spelled reports whether the directory dir of the package importPath of the
// module modPath has the letters of the import path on the disk too. Where a file
// system ignores the case, "mod/Lower" would be a second package of the files of
// "mod/lower", and a program would build there and nowhere else. A directory that
// cannot be listed is taken as it is named.
func spelled(dir, importPath, modPath string) bool {
	if !ignoresCase() {
		return true
	}
	rest := strings.Trim(strings.TrimPrefix(importPath, modPath), "/")
	for rest != "" {
		// The parent of "lower" is ".", as in "varemara build ."; Split gives "" for it.
		parent, name := filepath.Dir(dir), filepath.Base(dir)
		entries, err := os.ReadDir(parent)
		if err == nil && !slices.ContainsFunc(entries, func(e os.DirEntry) bool { return e.Name() == name }) {
			return false
		}
		dir = parent
		rest = rest[:max(strings.LastIndexByte(rest, '/'), 0)]
	}
	return true
}
