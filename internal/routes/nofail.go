package routes

import (
	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/types"
)

// A NoFail is a function that has a bare cant and cannot fail.
type NoFail struct {
	Name string     // as a route names it: "f", "T.m"
	Pos  source.Pos // of its name
}

// NoFail returns the declared functions and methods of the package p,
// which is one of those that g was built from, that have a cant without
// tags and whose body has no fail, no try, and no call of a function, a
// method, a method of an interface or a function value whose type has
// cant. A function literal in a body is a function of its own, and none
// that is returned. They are in the order of the files of p and of their
// sources.
//
// A generic function and a method of a generic type are judged by their
// copies: one copy that can fail is enough. What the program has no copy
// of has no types, and neither has a method of a generic type that
// nothing uses: it is returned only when it calls nothing but builtins,
// so that a function is never named for one that can fail.
func (g *Graph) NoFail(p Package) []NoFail {
	// The copies of the generic functions and methods of p, by the place
	// of the name in the declaration that they are copies of.
	copies := map[source.Pos][]*types.Instance{}
	for fn := range g.seen {
		if inst := fn.Instance(); fn.Pkg().Path() == p.Path && inst.Info != nil && inst.Decl.Body != nil {
			at := inst.Decl.Name.Pos()
			copies[at] = append(copies[at], inst)
		}
	}

	var out []NoFail
	for _, file := range p.Files {
		for _, d := range file.Decls {
			decl, ok := d.(*ast.FuncDecl)
			if !ok || decl.Body == nil || decl.Type.Cant == nil || len(decl.Type.Cant.Tags) > 0 {
				continue
			}
			fails := false
			switch {
			case !isGeneric(decl):
				fails = bodyCanFail(decl.Body, p.Info)
			case len(copies[decl.Name.Pos()]) == 0:
				fails = bodyCanFail(decl.Body, nil)
			default:
				for _, inst := range copies[decl.Name.Pos()] {
					fails = fails || bodyCanFail(inst.Decl.Body, inst.Info)
				}
			}
			if !fails {
				out = append(out, NoFail{Name: stepName(decl), Pos: decl.Name.Pos()})
			}
		}
	}
	return out
}

// bodyCanFail reports whether the body of a function, with the types of
// info, has a fail, a try or a call of a function that can fail. info is
// nil for a body that was not checked.
func bodyCanFail(body *ast.BlockStmt, info *types.Info) bool {
	found := false
	ast.Inspect(body, func(x ast.Node) bool {
		switch x := x.(type) {
		case *ast.FuncLit:
			return false // what it does, it does itself
		case *ast.FailStmt, *ast.TryExpr:
			found = true
		case *ast.CallExpr:
			found = found || callCanFail(x, info)
		}
		return !found
	})
	return found
}

// callCanFail reports whether the call e can be one of a function that
// can fail: it is false for a conversion, a builtin, and a function whose
// type has no cant. A call whose function info does not say counts as one
// that can.
func callCanFail(e *ast.CallExpr, info *types.Info) bool {
	fun := unparen(e.Fun)
	if index, ok := fun.(*ast.IndexExpr); ok && isName(unparen(index.X)) {
		fun = unparen(index.X) // "f[int](x)"
	}
	var name *ast.Ident
	switch x := fun.(type) {
	case *ast.Ident:
		name = x
	case *ast.SelectorExpr:
		name = x.Sel
	case *ast.ArrayType, *ast.SliceType, *ast.DynamicArrayType, *ast.MapType:
		return false // a conversion
	}
	if info == nil || info.Types[e.Fun].Type == nil && info.Uses[name] == nil {
		// No types: only a name that the language declares is known.
		if id, ok := fun.(*ast.Ident); ok {
			switch types.Universe.Lookup(id.Name).(type) {
			case *types.Builtin, *types.TypeName:
				return false
			}
		}
		return true
	}
	if tv, ok := info.Types[e.Fun]; ok && tv.IsType() {
		return false // a conversion
	}
	switch obj := info.Uses[name].(type) {
	case *types.Builtin, *types.TypeName:
		return false
	case *types.Func:
		if inst := info.Instances[name]; inst != nil {
			obj = inst
		}
		if sig := obj.Signature(); sig != nil {
			return sig.Cant()
		}
	}
	if sel, ok := fun.(*ast.SelectorExpr); ok {
		if s := info.Selections[sel]; s != nil && s.Method() != nil && s.Method().Signature() != nil {
			return s.Method().Signature().Cant()
		}
	}
	if t := info.TypeOf(e.Fun); t != nil {
		if sig, ok := t.Underlying().(*types.Signature); ok {
			return sig.Cant()
		}
	}
	return true
}
