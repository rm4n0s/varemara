package mod

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/rm4n0s/errors"
)

// A Module is a module of a build: the program's own, or one that it needs.
type Module struct {
	Path     string
	Version  string // "" for the module of the program
	Dir      string // the directory that the build reads, or that it would read: where the module belongs
	Missing  bool   // the directory is not there
	Replaced bool   // Dir is the directory of a line "replace"
	Vendored bool   // Dir is a directory below "vendor" in the program's module
}

// VendorDir is the name of the directory of the program's module that holds the
// modules of the program, a directory for each path (SPEC §25.7).
const VendorDir = "vendor"

// Resolve returns the modules of a build: the module of the program first, and
// then every module that it needs, each at the highest version that any of them
// asks for (Go's Minimal Version Selection, BuildList), sorted by path.
//
// root is the directory of the program's module and file its vare.mod; modDir is
// the directory of modules (CacheDir). The lines "replace" of file say where the
// directory of a module is, and so does a directory vendor/<path> of root that
// is there; any other module is modDir/<path>@<version>. Where each module is,
// and so what it needs, is read from its vare.mod, and a module that is not on the
// machine needs nothing here: it is Missing, and the list may then lack what its
// own vare.mod would have added. Its Dir is where it belongs. The lines replace of a module other than the
// program's are not read, as in Go.
//
// It fails with ModuleFileMissing for a directory that has no vare.mod,
// BadModFile for one that cannot be read, and ModulePathMismatch for one whose
// line module is another path than the one that asked for it.
//
// Each function of notes is told every file that the choice depends on: the
// vare.mod of each module that was asked for, with its content, and nil for the
// one of a module that is not on the machine.
func Resolve(root string, file *File, modDir string, notes ...func(name string, content []byte)) ([]Module, error) {
	r := &diskReqs{root: root, file: file, modDir: modDir, where: map[Version]Module{}, notes: notes}
	main := Version{Path: file.Module}
	list, err := BuildList([]Version{main}, r)
	if err != nil {
		return nil, err
	}
	out := make([]Module, 0, len(list))
	for _, v := range list {
		if v == main {
			out = append(out, Module{Path: v.Path, Dir: root})
			continue
		}
		out = append(out, r.locate(v))
	}
	return out, nil
}

// diskReqs is the graph of requirements that the files on the disk make.
type diskReqs struct {
	root, modDir string
	file         *File
	where        map[Version]Module
	notes        []func(name string, content []byte)
}

func (r *diskReqs) note(name string, content []byte) {
	for _, note := range r.notes {
		note(name, content)
	}
}

// locate returns where the module at the version is, and notes it.
func (r *diskReqs) locate(v Version) Module {
	if m, ok := r.where[v]; ok {
		return m
	}
	m := Module{Path: v.Path, Version: v.Version}
	switch dir, replaced := r.file.Replacement(v.Path); {
	case replaced:
		if !filepath.IsAbs(dir) {
			dir = filepath.Join(r.root, filepath.FromSlash(dir))
		}
		m.Dir, m.Replaced = dir, true
	case isDir(filepath.Join(r.root, VendorDir, filepath.FromSlash(v.Path))):
		m.Dir, m.Vendored = filepath.Join(r.root, VendorDir, filepath.FromSlash(v.Path)), true
	default:
		m.Dir = ModuleDir(r.modDir, v.Path, v.Version)
	}
	m.Missing = !isDir(m.Dir)
	r.where[v] = m
	return m
}

func isDir(dir string) bool {
	info, err := os.Stat(dir)
	return err == nil && info.IsDir()
}

// Required returns what the module m asks for: the lines require of the
// program's vare.mod, or of the vare.mod in the directory of the module.
func (r *diskReqs) Required(m Version) ([]Version, error) {
	if m.Version == "" && m.Path == r.file.Module {
		return requireList(r.file), nil
	}
	loc := r.locate(m)
	name := filepath.Join(loc.Dir, FileName)
	if loc.Missing {
		r.note(name, nil)
		return nil, nil
	}
	content, err := os.ReadFile(name)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, errors.New(TagModuleFileMissing, fmt.Sprintf("the module %s has no %s: a module is a directory with a %s at its top", m, FileName, FileName), "module", m.Path, "version", m.Version, "dir", loc.Dir)
		}
		return nil, errors.NewErr(TagBadModFile, err).SetMetadata("module", m.Path, "version", m.Version, "file", name)
	}
	r.note(name, content)
	f, errs := ParseModFile(content)
	if len(errs) > 0 {
		return nil, errors.New(TagBadModFile, fmt.Sprintf("%s:%d: %s", name, errs[0].Line, errs[0].Msg), "module", m.Path, "version", m.Version, "file", name, "line", errs[0].Line)
	}
	if f.Module != m.Path {
		return nil, errors.New(TagModulePathMismatch, fmt.Sprintf("the module %s is asked for by that path, and its %s says %s", m, FileName, f.Module), "module", m.Path, "version", m.Version, "file", name, "says", f.Module)
	}
	return requireList(f), nil
}

func requireList(f *File) []Version {
	list := make([]Version, len(f.Require))
	for i, r := range f.Require {
		list[i] = Version{Path: r.Path, Version: r.Version}
	}
	return list
}

// Max returns the higher of two versions of a module: the version "" of the
// module of the program is higher than any, and "none" lower than any.
func (r *diskReqs) Max(_, v1, v2 string) string {
	if v1 == "none" || v2 == "" {
		return v2
	}
	if v2 == "none" || v1 == "" {
		return v1
	}
	if CompareVersions(v1, v2) < 0 {
		return v2
	}
	return v1
}

// Check checks the module m, which a build reads files from, against the file
// vare.sum: it must be on the machine and have a line, and its hash must be
// that of the line. A module of a line replace has none (SPEC §25.7), and its directory must be there. A vendored
// module is checked as any other. It returns the hash that it worked out, "" for a
// replaced module.
//
// It fails with ModuleNotOnMachine, ModuleNotInSum or HashMismatch, whose
// messages say what to run, and with the tags of HashDir.
func Check(m Module, sum *Sum) (string, error) {
	if m.Replaced {
		if m.Missing {
			return "", errors.New(TagReplaceDirMissing, fmt.Sprintf("the directory %s that replaces the module %s is not there", m.Dir, m.Path), "module", m.Path, "dir", m.Dir)
		}
		return "", nil
	}
	if m.Missing {
		return "", errors.New(TagModuleNotOnMachine, fmt.Sprintf("module %s %s is not on this machine: run varemara mod download", m.Path, m.Version), "module", m.Path, "version", m.Version)
	}
	want, ok := sum.Lookup(m.Path, m.Version)
	if !ok {
		return "", errors.New(TagModuleNotInSum, fmt.Sprintf("module %s %s is not in %s: run varemara mod tidy", m.Path, m.Version, SumFileName), "module", m.Path, "version", m.Version)
	}
	got, err := HashDir(m.Dir)
	if err != nil {
		return "", err
	}
	if got != want {
		return "", errors.New(TagHashMismatch, fmt.Sprintf("module %s %s: the files on the disk have the hash %s and %s has %s", m.Path, m.Version, got, SumFileName, want), "module", m.Path, "version", m.Version, "dir", m.Dir, "got", got, "want", want)
	}
	return got, nil
}

// Owner returns the module of the list that owns the package with the import
// path: the one whose path is the import path or starts it, up to a "/", the
// longest of them. The first module of the list, the program's own, is not asked.
// It also returns the path of the package below the module, with "/" and no
// "/" at the ends ("" for the module itself).
func Owner(list []Module, importPath string) (m Module, rest string, ok bool) {
	for _, c := range list {
		if c.Version == "" {
			continue
		}
		r, found := strings.CutPrefix(importPath, c.Path)
		if !found || r != "" && r[0] != '/' {
			continue
		}
		if !ok || len(c.Path) > len(m.Path) {
			m, rest, ok = c, strings.TrimPrefix(r, "/"), true
		}
	}
	return m, rest, ok
}

// The tags of the errors of the modules of a build.
const (
	// TagModuleFileMissing is the tag of the error of Resolve for a module whose
	// directory has no vare.mod.
	TagModuleFileMissing = "ModuleFileMissing"
	// TagBadModFile is the tag of the error of Resolve for the vare.mod of a module
	// that cannot be read or has a line that is wrong.
	TagBadModFile = "BadModFile"
	// TagModulePathMismatch is the tag of the error of Resolve for a module whose
	// vare.mod says another path than the one that asked for it.
	TagModulePathMismatch = "ModulePathMismatch"
	// TagModuleNotOnMachine is the tag of the error of Check for a module that is not
	// in the directory of modules.
	TagModuleNotOnMachine = "ModuleNotOnMachine"
	// TagModuleNotInSum is the tag of the error of Check for a module that has no
	// line in vare.sum.
	TagModuleNotInSum = "ModuleNotInSum"
	// TagReplaceDirMissing is the tag of the error of Check for a module whose
	// line replace names a directory that is not there.
	TagReplaceDirMissing = "ReplaceDirMissing"
	// TagHashMismatch is the tag of the error of Check for a module whose files
	// have another hash than the line of vare.sum.
	TagHashMismatch = "HashMismatch"
)
