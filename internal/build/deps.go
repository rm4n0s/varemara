package build

import (
	"os"
	"path/filepath"

	modpkg "github.com/rm4n0s/varemara/internal/mod"
	"github.com/rm4n0s/varemara/internal/source"
)

// The modules that a program needs (SPEC §25.7, step 44.1). A build reads them from
// the disk: the directory of modules, the directory of a line replace of the
// program's vare.mod, or the directory vendor of the program, and checks what it
// reads against vare.sum. It never starts git and never uses the network.

// A deps is the modules of a build besides the program's own.
type deps struct {
	list    []modpkg.Module        // the program's module first, then the others, by path
	sum     *modpkg.Sum            // the lines of vare.sum
	checked map[string]checkResult // by module path: a module is checked once, when a package of it is first imported
}

type checkResult struct {
	version string // selected module version, or local for a replacement
	hash    string
	err     error
}

// loadDeps returns the modules that the vare.mod of mod needs, or nil when it asks
// for none (no line require and no line replace): a program that uses no module
// does not read anything of this. The directory of modules is c.ModDir, or the one
// of the user. The file vare.sum next to the vare.mod is read when there is
// one, and a line of it that is wrong is a diagnostic. A requirement that cannot
// be read fails with the tags of modpkg.Resolve.
func (c *Config) loadDeps(mod *Module, set *source.Set, diags *source.Diagnostics) (*deps, error) {
	if mod.File == nil || len(mod.File.Require) == 0 && len(mod.File.Replace) == 0 {
		return nil, nil
	}
	dir := c.ModDir
	if dir == "" {
		var err error
		if dir, err = modpkg.CacheDir(); err != nil {
			return nil, err
		}
	}
	list, err := modpkg.Resolve(mod.Dir, mod.File, dir, func(name string, content []byte) {
		if content == nil {
			c.inputs.add(inputMissing, name, "")
		} else {
			c.inputs.file(name, content)
		}
	})
	if err != nil {
		return nil, err
	}
	for _, m := range list {
		if m.Version != "" && !m.Replaced && !m.Vendored {
			// A directory vendor/<path> that is there later is where the
			// module is read from then: the build looked for it.
			c.inputs.add(inputMissing, filepath.Join(mod.Dir, modpkg.VendorDir, filepath.FromSlash(m.Path)), "")
		}
	}
	d := &deps{list: list, sum: modpkg.NewSum(), checked: map[string]checkResult{}}
	name := filepath.Join(mod.Dir, modpkg.SumFileName)
	if _, err := os.Stat(name); err == nil {
		file, err := source.ReadFile(name)
		if err != nil {
			return nil, err
		}
		c.inputs.file(name, file.Content)
		set.Add(file)
		sum, errs := modpkg.ParseSum(file.Content)
		for _, e := range errs {
			diags.Add(file.Pos(e.Offset), "%s", e.Msg)
		}
		d.sum = sum
	}
	if c.inputs != nil {
		c.inputs.modules, c.inputs.sum = list[1:], d.sum
	}
	return d, nil
}

// owner returns the module that owns the package with the import path given, and
// the directory of the package in it, after the module has been checked (Check):
// a module is checked once, when the first of its packages is wanted, and the error
// of the check is the one that every later import of it gets. ok is false for an
// import path that no module of the build owns.
func (d *deps) owner(importPath string) (dir, module string, ok bool, err error) {
	if d == nil {
		return "", "", false, nil
	}
	m, rest, found := modpkg.Owner(d.list, importPath)
	if !found {
		return "", "", false, nil
	}
	res, done := d.checked[m.Path]
	if !done {
		res.hash, res.err = modpkg.Check(m, d.sum)
		res.version = m.Version
		if m.Replaced {
			res.version = "local"
		}
		d.checked[m.Path] = res
	}
	if res.err != nil {
		return "", m.Path, true, res.err
	}
	return filepath.Join(m.Dir, filepath.FromSlash(rest)), m.Path, true, nil
}

// A ModuleInfo is a module of a build as "varemara dev modgraph" prints it, for the
// tools (SPEC §25.7, §25.11).
type ModuleInfo struct {
	Path    string `json:"path"`
	Version string `json:"version"` // "" for the module of the program
	Dir     string `json:"dir"`     // the directory that the build reads, or where the module belongs when it is missing
	Hash    string `json:"hash"`    // the hash of the files on the disk (modpkg.HashDir); "" for the program's module, for a replaced module and for a missing one
	Missing bool   `json:"missing"` // the module is not on the machine
}

// ModuleList returns the modules of the build of the program in dir: its own
// module first, and then the others at the version that the build takes, by
// path (modpkg.Resolve). A module that is not on the machine is no error: it is
// Missing, and the list may lack what its own vare.mod would have added. A mistake
// in the vare.mod of the program, or in vare.sum, is in diags and the list is
// nil.
func (c *Config) ModuleList(dir string, set *source.Set, diags *source.Diagnostics) ([]ModuleInfo, error) {
	mod, err := c.findModule(dir, set, diags)
	if err != nil {
		return nil, err
	}
	d, err := c.loadDeps(mod, set, diags)
	if err != nil {
		return nil, err
	}
	if diags.Len() > 0 {
		return nil, nil
	}
	list := []ModuleInfo{{Path: mod.Path, Dir: mod.Dir}}
	if d == nil {
		return list, nil
	}
	for _, m := range d.list[1:] {
		info := ModuleInfo{Path: m.Path, Version: m.Version, Dir: m.Dir, Missing: m.Missing}
		if !m.Missing && !m.Replaced {
			if info.Hash, err = modpkg.HashDir(m.Dir); err != nil {
				return nil, err
			}
		}
		list = append(list, info)
	}
	return list, nil
}
