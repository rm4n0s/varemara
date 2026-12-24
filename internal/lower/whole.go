package lower

import (
	"sort"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/types"
)

// reachWhole reaches every function and every method of the package of
// Options.Whole, whether the program calls it or not, and of a generic one the
// instances that the checker made. What stands in the file of Options.WholeUses is
// left out: it is there to name the instances, and is no part of the package.
func (l *lowerer) reachWhole() {
	if l.opts.Whole == "" {
		return
	}
	var list []*Func
	for fn, d := range l.decls {
		if d.pkg.Path == l.opts.Whole && l.set.Position(fn.Pos).File != l.opts.WholeUses {
			list = append(list, fn)
		}
	}
	sort.Slice(list, func(i, j int) bool { return l.decls[list[i]].order < l.decls[list[j]].order })
	for _, fn := range list {
		l.reach(fn)
	}
	for _, pkg := range l.pkgs {
		if pkg.Path == l.opts.Whole {
			l.reachInstances(pkg)
		}
	}
}

// reachInstances reaches the instances of the generic functions of the package, and
// the methods of those of its generic types, as far as the program names them.
func (l *lowerer) reachInstances(pkg Package) {
	var list []*types.Func
	for _, file := range pkg.Result.Files() {
		for _, decl := range file.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if fn, ok := pkg.Result.Info.Defs[d.Name].(*types.Func); ok {
					list = append(list, fn.Instances()...)
				}
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					s, ok := spec.(*ast.TypeSpec)
					if !ok {
						continue
					}
					name, ok := pkg.Result.Info.Defs[s.Name].(*types.TypeName)
					if !ok {
						continue
					}
					for _, named := range name.Instances() {
						for i := 0; i < named.NumMethods(); i++ {
							if m := named.Method(i); m.Instance() != nil && m.Instance().Checked() {
								list = append(list, m)
							}
						}
					}
				}
			}
		}
	}
	for _, fn := range list {
		l.funcOf(fn)
	}
}
