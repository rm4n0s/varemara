package build

import (
	"os"
	"path/filepath"

	"github.com/rm4n0s/errors"

	modpkg "github.com/rm4n0s/varemara/internal/mod"
	"github.com/rm4n0s/varemara/internal/source"
)

// ModFile is the name of the file at the root of a module (SPEC §4.1).
const ModFile = modpkg.FileName

// A Module is a tree of directories whose packages share the start of
// their import paths (SPEC §4.1).
type Module struct {
	Path string // the import path of the package in Dir
	Dir  string // the root, as an absolute path

	File *modpkg.File // what its vare.mod says; nil for a module with no vare.mod or one with a line that is wrong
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
			parsed := readModFile(file, diags)
			if parsed == nil {
				return &Module{Path: filepath.Base(root), Dir: root}, nil
			}
			return &Module{Path: parsed.Module, Dir: root, File: parsed}, nil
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

// readModFile reads a vare.mod (internal/mod): every line that is wrong is a
// diagnostic at the start of that line, and the result is nil then, so that the
// module is the directory of the file under its own name.
func readModFile(file *source.File, diags *source.Diagnostics) *modpkg.File {
	parsed, errs := modpkg.ParseModFile(file.Content)
	for _, e := range errs {
		diags.Add(file.Pos(e.Offset), "%s", e.Msg)
	}
	if len(errs) > 0 {
		return nil
	}
	return parsed
}

// validImportPath reports whether path can be an import path: names of
// letters, digits and the characters "._-~", with "/" between them.
func validImportPath(path string) bool { return modpkg.ValidPath(path) }

// TagModuleNotFound is the tag of the error of FindModule and of Load for
// a directory that is not there or cannot be read.
const TagModuleNotFound = "ModuleNotFound"
