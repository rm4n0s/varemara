package c

import (
	"slices"

	"github.com/rm4n0s/varemara/check/lowered"
)

// Declaration order is that of the lowered arrays. Names are the C
// spelling supplied for each identity, never the source of ownership.
type placementIndex struct {
	files                map[string]string
	outside              map[string]bool
	owner                map[string]string
	shared               map[string]bool
	functions, variables []string
	invalid              bool
	target               string
}

func placement(p *lowered.Program, layout *lowered.CLayout, names []string) *placementIndex {
	x := &placementIndex{target: p.Target, files: map[string]string{headPath: "", typesPath: "", sharedPath: "", entryPath: ""}, outside: map[string]bool{}, owner: map[string]string{panicName: entryPath}, shared: map[string]bool{panicName: true}}
	sources := map[int]string{}
	for _, s := range layout.Sources {
		sources[s.File] = s.Path
		x.files[s.Path] = ""
	}
	for _, path := range layout.Other {
		x.files[path] = ""
		x.outside[path] = true
	}
	if p.Thread != nil {
		x.files[threadPath] = ""
	}
	spelling := map[any]string{}
	declare := func(obj any, file string, external bool) string {
		name := names[0]
		names = names[1:]
		spelling[obj] = name
		if file != "" {
			if x.owner[name] != "" {
				x.invalid = true
			}
			x.owner[name] = file
			x.files[file] = ""
		}
		if external {
			x.shared[name] = true
		}
		return name
	}
	for _, d := range p.Data {
		x.variables = append(x.variables, declare(d, metaPath, false))
	}
	for i, g := range p.Globals {
		owner := sources[layout.Globals[i]]
		if g.Extern != "" {
			owner = ""
		} else if owner == "" {
			owner = metaPath
		}
		x.variables = append(x.variables, declare(g, owner, g.Extern != "" || len(g.Names)+len(g.EndNames) > 0))
	}
	exports := map[string]bool{}
	for _, f := range p.Functions {
		if f.Export != "" {
			exports[f.Export] = true
		}
	}
	seen := map[string]bool{}
	for _, f := range p.Functions {
		owner := ""
		if f.HasBody {
			owner = sources[f.Pos.File]
			if owner == "" {
				owner = helpersPath
			}
		}
		name := declare(f, owner, !f.HasBody || f.Export != "")
		if !f.HasBody && exports[f.Extern] {
			continue
		}
		if !seen[name] {
			x.functions = append(x.functions, name)
		}
		seen[name] = true
	}
	use := func(file string, obj any) {
		if n := spelling[obj]; n != "" && x.owner[n] != file {
			x.shared[n] = true
		}
	}
	for _, f := range []*lowered.Function{p.Start, p.Check, p.Thread, p.AsanReport} {
		use(entryPath, f)
	}
	var visit func(string, *lowered.Expr)
	visit = func(file string, e *lowered.Expr) {
		if e == nil {
			return
		}
		use(file, e.Func)
		use(file, e.Data)
		use(file, e.Global)
		visit(file, e.X)
		visit(file, e.Y)
		for _, v := range e.List {
			visit(file, v)
		}
	}
	var block func(string, []*lowered.Stmt)
	block = func(file string, stmts []*lowered.Stmt) {
		for _, s := range stmts {
			visit(file, s.Place)
			visit(file, s.Value)
			for _, v := range s.Args {
				visit(file, v)
			}
			block(file, s.Body)
			block(file, s.Else)
		}
	}
	for _, g := range p.Globals {
		visit(x.owner[spelling[g]], g.Value)
	}
	for _, f := range p.Functions {
		block(x.owner[spelling[f]], f.Body)
	}
	return x
}

// A package's project names are unambiguous in the whole program.
// Compare in lowered order after resolving declarations across each file.
func (x *placementIndex) resolve(f *file, decls map[string]*prototype, variables map[string]*variable) bool {
	for _, name := range slices.Concat([]string{panicName}, x.functions) {
		d := decls[name]
		if d == nil {
			return false
		}
		f.prototypes = append(f.prototypes, d)
		delete(decls, name)
	}
	for _, name := range x.variables {
		v := variables[name]
		if v == nil {
			return false
		}
		f.variables = append(f.variables, v)
		delete(variables, name)
	}
	return len(decls)+len(variables) == 0
}
