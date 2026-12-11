package build

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/parser"
	"github.com/rm4n0s/varemara/internal/source"
)

// SourceExt is the ending of a source file (SPEC §4.1).
const SourceExt = ".vare"

// TestSuffix is the ending of a test file (SPEC §4.1).
const TestSuffix = "_test" + SourceExt

// ParsePackage parses the source files of one package and returns their
// syntax trees. path is a source file, which is then the whole package, or
// a directory, whose files that end in .vare and not in _test.vare are the
// package, in the order of their names. The files are added to set and
// their syntax errors to diags.
//
// It fails with the tag PackageReadFailed when the path cannot be read,
// with NoSourceFiles when a directory has no source file, and with the
// tags of source.ReadFile for a file.
func ParsePackage(path string, set *source.Set, diags *source.Diagnostics) ([]*ast.File, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, errors.NewErr(TagPackageReadFailed, err).SetMetadata("path", path)
	}

	names := []string{path}
	if info.IsDir() {
		entries, err := os.ReadDir(path)
		if err != nil {
			return nil, errors.NewErr(TagPackageReadFailed, err).SetMetadata("path", path)
		}
		names = names[:0]
		for _, entry := range entries {
			name := entry.Name()
			if entry.IsDir() || !strings.HasSuffix(name, SourceExt) || strings.HasSuffix(name, TestSuffix) {
				continue
			}
			names = append(names, filepath.Join(path, name))
		}
		sort.Strings(names)
		if len(names) == 0 {
			return nil, errors.New(TagNoSourceFiles, "no source files in the directory", "path", path)
		}
	}

	var files []*ast.File
	for _, name := range names {
		file, err := source.ReadFile(name)
		if err != nil {
			return nil, err
		}
		set.Add(file)
		files = append(files, parser.ParseFile(file, diags))
	}
	return files, nil
}

const (
	// TagPackageReadFailed is the tag of the error that ParsePackage
	// returns when its path cannot be read.
	TagPackageReadFailed = "PackageReadFailed"
	// TagNoSourceFiles is the tag of the error that ParsePackage returns
	// for a directory without a source file.
	TagNoSourceFiles = "NoSourceFiles"
)
