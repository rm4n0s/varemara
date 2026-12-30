package build

import (
	"path/filepath"
	"strings"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/cgen"
	"github.com/rm4n0s/varemara/internal/source"
)

// CProjectSources plans units from the files already selected by the loader.
// A test driver is synthesized separately. The order of pkgs is retained for
// initialization and only the returned inventory is sorted.
func CProjectSources(pkgs []*Package, set *source.Set) ([]cgen.Unit, error) {
	var units []cgen.Unit
	for _, p := range pkgs {
		if p.testMain {
			units = append(units, cgen.Unit{Package: p.Path, File: set.File(p.Files[0].FileStart), Path: "support/test.c", Support: "test driver"})
			continue
		}
		prefix := "main"
		rel := p.Source
		switch {
		case p.Std:
			prefix = "std"
			rel = strings.TrimPrefix(rel, "std/")
		case p.version != "":
			prefix = "deps/" + p.Module + "/" + p.version
			fallthrough
		default:
			if p.Source == p.Module {
				rel = ""
			} else {
				var ok bool
				rel, ok = strings.CutPrefix(p.Source, p.Module+"/")
				if !ok {
					return nil, errors.New(tagUnitOutsideModule, "package has no source path in its module", "package", p.Source, "module", p.Module)
				}
			}
		}
		if rel != "" {
			prefix += "/" + rel
		}
		for _, f := range p.Files {
			file := set.File(f.FileStart)
			if file == nil {
				return nil, errors.New(tagMissingUnitSource, "selected source is absent from the source set", "package", p.Source)
			}
			base := filepath.Base(file.Name)
			units = append(units, cgen.Unit{Package: p.Path, File: file, Origins: cgen.SourceOrigins(f, file), Source: p.Source + "/" + base,
				Path: prefix + "/" + strings.TrimSuffix(base, ".vare") + ".c"})
		}
		if p.outerOf != nil {
			continue // the tested package already owns files in this directory
		}
		files, err := cFiles([]*Package{p})
		if err != nil {
			return nil, err
		}
		for _, file := range files {
			base := filepath.Base(file)
			units = append(units, cgen.Unit{Package: p.Path, Foreign: file, Source: p.Source + "/" + base,
				Path: "foreign/" + prefix + "/" + base})
		}
	}
	if err := cgen.ProjectPaths(units); err != nil {
		return nil, err
	}
	return units, nil
}

const (
	tagUnitOutsideModule = "UnitOutsideModule"
	tagMissingUnitSource = "MissingUnitSource"
)
