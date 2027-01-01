package build

import (
	stderrors "errors"
	"io/fs"
	"os"
	"sort"
	"strings"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/types"
)

// Asset is a single input snapshot for an embedded package variable.
// Path is relative to the declaring file. Data must not be modified.
type Asset struct {
	Var  *types.Var
	Path string
	Data []byte
}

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
			data, problem := readAsset(files, base, d.Args)
			if problem != "" {
				ld.diags.Add(d.Pos(), "cannot embed %q: %s", d.Args, problem)
				continue
			}
			p.Assets = append(p.Assets, Asset{obj, d.Args, data})
		}
		group := p.Assets[start:]
		sort.Slice(group, func(i, j int) bool { return group[i].Path < group[j].Path })
	}
}

// Check each component before opening the file. Lstat is essential at
// intermediate directories too. A missing module marker is the only
// lookup failure that permits descent.
func readAsset(files fs.FS, base, name string) ([]byte, string) {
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
	info, err := fs.Lstat(files, base+name)
	if err != nil || !info.Mode().IsRegular() {
		return nil, "expected a regular file without symlinks"
	}
	data, err := fs.ReadFile(files, base+name)
	if err != nil {
		return nil, "cannot read file"
	}
	return data, ""
}
