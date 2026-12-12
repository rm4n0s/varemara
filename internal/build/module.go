package build

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/source"
)

// ModFile is the name of the file at the root of a module (SPEC §4.1).
const ModFile = "vare.mod"

// A Module is a tree of directories whose packages share the start of
// their import paths (SPEC §4.1).
type Module struct {
	Path string // the import path of the package in Dir
	Dir  string // the root, as an absolute path
}

// FindModule returns the module that the directory dir belongs to: the
// one of the nearest directory, from dir upwards, that holds a file
// vare.mod. A directory with no such file above it is a module of its
// own with the name of the directory, so that a folder with one program
// needs no vare.mod.
//
// A mistake in the file is a diagnostic in diags, and the module is then
// the directory of the file under its own name. FindModule fails with the
// tag ModuleNotFound when dir is not a directory that can be read, and
// with the tags of source.ReadFile for a vare.mod that cannot be read.
func FindModule(dir string, set *source.Set, diags *source.Diagnostics) (*Module, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, errors.NewErr(TagModuleNotFound, err).SetMetadata("dir", dir)
	}
	info, err := os.Stat(abs)
	if err != nil {
		return nil, errors.NewErr(TagModuleNotFound, err).SetMetadata("dir", dir)
	}
	if !info.IsDir() {
		return nil, errors.New(TagModuleNotFound, "not a directory", "dir", dir)
	}

	for root := abs; ; root = filepath.Dir(root) {
		name := filepath.Join(root, ModFile)
		if _, err := os.Stat(name); err == nil {
			file, err := source.ReadFile(name)
			if err != nil {
				return nil, err
			}
			set.Add(file)
			path := modulePath(file, diags)
			if path == "" {
				path = filepath.Base(root)
			}
			return &Module{Path: path, Dir: root}, nil
		}
		if filepath.Dir(root) == root {
			break
		}
	}
	return &Module{Path: filepath.Base(abs), Dir: abs}, nil
}

// findModule is FindModule, and notes what it looked at for the cache.
func (c *Config) findModule(dir string, set *source.Set, diags *source.Diagnostics) (*Module, error) {
	before := len(set.Files())
	mod, err := FindModule(dir, set, diags)
	if err != nil {
		return nil, err
	}
	if files := set.Files(); len(files) > before {
		c.inputs.module(dir, mod, files[before].Content, true)
	} else {
		c.inputs.module(dir, mod, nil, false)
	}
	return mod, nil
}

// modulePath reads the content of a vare.mod: empty lines, comments that
// start with "//", and one line "module <path>". It returns the path, or
// "" after a diagnostic.
func modulePath(file *source.File, diags *source.Diagnostics) string {
	path := ""
	offset := 0
	for _, line := range strings.SplitAfter(string(file.Content), "\n") {
		pos := file.Pos(offset)
		offset += len(line)
		if i := strings.Index(line, "//"); i >= 0 {
			line = line[:i]
		}
		fields := strings.Fields(line)
		switch {
		case len(fields) == 0:
			continue
		case len(fields) != 2 || fields[0] != "module":
			diags.Add(pos, "expected the line: module <path>")
			return ""
		case path != "":
			diags.Add(pos, "a second module line: a %s has one", ModFile)
			return ""
		case !validImportPath(fields[1]):
			diags.Add(pos, "invalid module path %s", fields[1])
			return ""
		}
		path = fields[1]
	}
	if path == "" {
		diags.Add(file.Pos(0), "no module line: expected the line: module <path>")
	}
	return path
}

// validImportPath reports whether path can be an import path: names of
// letters, digits and the characters "._-~", with "/" between them.
func validImportPath(path string) bool {
	for _, elem := range strings.Split(path, "/") {
		if elem == "" || elem == "." || elem == ".." {
			return false
		}
		for _, r := range elem {
			switch {
			case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
			case r == '.', r == '_', r == '-', r == '~':
			case r > 0x7f:
			default:
				return false
			}
		}
	}
	return true
}

// TagModuleNotFound is the tag of the error of FindModule and of Load for
// a directory that is not there or cannot be read.
const TagModuleNotFound = "ModuleNotFound"
