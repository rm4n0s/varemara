package build

import (
	stderrors "errors"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/types"
)

// Asset is a single input snapshot for an embedded package variable.
// Path is relative to the declaring file. Data must not be modified.
type Asset = lower.Asset

func (ld *loader) selectAssets(p *Package) {
	if len(p.Result.Info.Embeds) == 0 {
		return
	}
	files := os.DirFS(p.Dir)
	base := ""
	if p.Std && !p.Tested && p.outerOf == nil {
		files, base = ld.std, p.Dir+"/"
	}
	for _, g := range p.Result.Info.Embeds {
		name := g.Specs[0].(*ast.ValueSpec).Names[0]
		obj := p.Result.Info.Defs[name].(*types.Var)
		start := len(p.Assets)
		for _, d := range g.Directives {
			if d.Name != "embed" {
				continue
			}
			dir := p.Dir
			if base != "" && ld.stdDir != "" {
				dir = filepath.Join(ld.stdDir, filepath.FromSlash(p.Dir))
			}
			key := fileKey{std: base != "" && ld.stdDir == "", name: filepath.Join(dir, d.Args)}
			data, problem := ld.readAsset(key, files, base, d.Args)
			if problem != "" {
				ld.diags.Add(d.Pos(), "cannot embed %q: %s", d.Args, problem)
				continue
			}
			if base != "" && ld.stdDir == "" {
				ld.inputs.stdFile(base+d.Args, data)
			} else {
				ld.inputs.asset(dir, d.Args, data)
			}
			p.Assets = append(p.Assets, Asset{Var: obj, Path: d.Args, Data: data})
		}
		group := p.Assets[start:]
		sort.Slice(group, func(i, j int) bool { return group[i].Path < group[j].Path })
	}
}

// Check each component before opening the file. Lstat is essential at
// intermediate directories too. A missing module marker is the only
// lookup failure that permits descent.
func (ld *loader) readAsset(key fileKey, files fs.FS, base, name string) ([]byte, string) {
	if !fs.ValidPath(name) {
		return nil, "invalid path"
	}
	for i := 0; ; {
		end := strings.IndexByte(name[i:], '/')
		if end < 0 {
			break
		}
		i += end
		info, err := fs.Lstat(files, base+name[:i])
		if err != nil || !info.IsDir() {
			return nil, "expected a directory without symlinks"
		}
		if _, err := fs.Lstat(files, base+name[:i]+"/vare.mod"); !stderrors.Is(err, fs.ErrNotExist) {
			return nil, "path crosses a module boundary"
		}
		i++
	}
	// Even an already selected file may be reached from a different
	// directory. Check module boundaries on each path to the snapshot.
	if data, ok := ld.assets[key]; ok {
		return data, ""
	}
	info, err := fs.Lstat(files, base+name)
	if err != nil || !info.Mode().IsRegular() {
		return nil, "expected a regular file without symlinks"
	}
	data, err := fs.ReadFile(files, base+name)
	if err != nil {
		return nil, "cannot read file"
	}
	if ld.assets == nil {
		ld.assets = make(map[fileKey][]byte)
	}
	ld.assets[key] = data
	return data, ""
}
