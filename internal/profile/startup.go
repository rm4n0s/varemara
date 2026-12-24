package profile

import (
	"path"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/types"
)

// SP-1 and SP-4 (SPEC §22.8): the system gives memory, and starts threads, only while
// the program starts. What runs while the program starts is known by the source: a
// function with //vare:startup, a function init, the values of the variables of the
// packages, and the first statements of main. A function literal in one of them is a
// function of its own, which may run later, and is no part of the start.

// systemMemory has the functions of the library that give the memory of the system,
// and startsThreads those that start a thread: each by its import path and its name.
var (
	systemMemory  = map[string]bool{"mem.Heap": true, "mem.Pages": true, "runtime.Heap": true, "runtime.Pages": true}
	startsThreads = map[string]bool{"thread.Start": true, "thread.NewPool": true, "runtime.StartThread": true, "runtime.StartThreadFate": true}
)

// sealFunc is the function that ends the start of a program, and sealBuild the one that
// says whether the program has such an end, as every program with the profile has.
const (
	sealFunc  = lower.RuntimePath + ".SealStart"
	sealBuild = lower.RuntimePath + ".SealBuild"
)

// booksInMemory has the functions of the library that no program with the profile names,
// although they give no memory of the system: the notes of a tracking allocator are blocks
// of the allocator under it, so it asks for memory while it gives some, and that is
// recursion (SP-2). It is for the tests of a program, which it is found in.
var booksInMemory = map[string]bool{"mem.NewTracking": true}

// when says what of the start of the program a statement belongs to.
type when int

const (
	later     when = iota // it may run at any time
	mainStart             // one of the first statements of main: it may call a start function
	start                 // the body of a start function: it may name the memory of the system too
)

// startup reports SP-1 and SP-4.
func (c *checker) startup() {
	for _, pkg := range c.prog.Packages {
		if pkg.Info == nil {
			continue
		}
		for _, f := range pkg.Files {
			for _, decl := range f.Decls {
				switch d := decl.(type) {
				case *ast.GenDecl:
					// The variables of the packages get their values before main.
					c.walkStart(d, pkg, start)
				case *ast.FuncDecl:
					if d.Body != nil && c.reached[d.Name.Pos()] {
						c.startupFunc(d, pkg)
					}
				}
			}
		}
	}
	if c.prog.Freestanding && !c.calls(sealFunc) {
		root := c.prog.Packages[len(c.prog.Packages)-1]
		c.report(root.Files[0].Name.Pos(), "1", "no call of runtime.SealStart: the entry function of a freestanding program calls it behind its start functions")
	}
}

// calls reports whether a function of the program calls the one with the name.
func (c *checker) calls(name string) bool {
	for _, n := range c.graph.Nodes {
		for _, call := range n.Calls {
			for _, to := range call.To {
				if to.Func.Name == name {
					return true
				}
			}
		}
	}
	return false
}

// startupFunc looks at the function of the declaration d.
func (c *checker) startupFunc(d *ast.FuncDecl, pkg Package) {
	fn, _ := pkg.Info.Defs[d.Name].(*types.Func)
	switch {
	case fn == nil:
	case d.Recv == nil && d.Name.Name == "init":
		c.walkStart(d.Body, pkg, start)
	case fn.Startup():
		c.walkStart(d.Type, pkg, start)
		// What stands behind the end of the start is no part of it.
		at := start
		for _, s := range d.Body.List {
			c.walkStart(s, pkg, at)
			if c.isSeal(s, pkg.Info) {
				at = later
			}
		}
	case pkg.Path == "main" && d.Recv == nil && d.Name.Name == "main" && !c.prog.Freestanding:
		n := lower.MainStart(d.Body, pkg.Info)
		given := false
		for i, s := range d.Body.List {
			if i >= n {
				c.walkStart(s, pkg, later)
				continue
			}
			c.walkStart(s, pkg, mainStart)
			if a, ok := s.(*ast.AssignStmt); ok {
				for _, lhs := range a.Lhs {
					given = given || lower.IsContextField(lhs, "allocator")
				}
			}
		}
		if !given {
			c.report(d.Name.Pos(), "1", "main leaves the heap as context.allocator after the start: one of its first statements gives the program its allocator")
		}
	default:
		c.walkStart(d.Type, pkg, later) // the default values of the parameters
		c.walkStart(d.Body, pkg, later)
	}
}

// isSeal reports whether the statement is a call of runtime.SealStart.
func (c *checker) isSeal(s ast.Stmt, info *types.Info) bool {
	e, ok := s.(*ast.ExprStmt)
	if !ok {
		return false
	}
	call, ok := e.X.(*ast.CallExpr)
	if !ok {
		return false
	}
	name := nameOf(call.Fun)
	return name != nil && fullName(info.Uses[name]) == sealFunc
}

// unparen returns the expression without the parentheses around it.
func unparen(e ast.Expr) ast.Expr {
	for {
		paren, ok := e.(*ast.ParenExpr)
		if !ok {
			return e
		}
		e = paren.X
	}
}

// nameOf returns the identifier that an expression ends with, f or p.f, or nil.
func nameOf(e ast.Expr) *ast.Ident {
	switch e := unparen(e).(type) {
	case *ast.Ident:
		return e
	case *ast.SelectorExpr:
		return e.Sel
	}
	return nil
}

// fullName returns the import path and the name of a function that is no method,
// mem.Heap, or "" for anything else.
func fullName(obj types.Object) string {
	fn, ok := obj.(*types.Func)
	if !ok || fn.Pkg() == nil || fn.Signature() == nil || fn.Signature().Recv() != nil {
		return ""
	}
	return fn.Pkg().Path() + "." + fn.Name()
}

// walkStart looks at every name of the node, which runs at the time given.
func (c *checker) walkStart(node ast.Node, pkg Package, at when) {
	called := map[*ast.Ident]bool{} // the names that a call has as its function
	ast.Inspect(node, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			if at != later {
				c.walkStart(n.Type, pkg, later)
				c.walkStart(n.Body, pkg, later)
				return false
			}
		case *ast.IfStmt:
			if call, ok := unparen(n.Cond).(*ast.CallExpr); ok {
				if name := nameOf(call.Fun); name != nil && fullName(pkg.Info.Uses[name]) == sealBuild {
					c.walkStart(n.Body, pkg, at)
					return false // the other side is not in the program
				}
			}
		case *ast.CallExpr:
			if name := nameOf(n.Fun); name != nil {
				called[name] = true
			}
		case *ast.Ident:
			if fn, ok := pkg.Info.Uses[n].(*types.Func); ok {
				c.startName(n.Pos(), fn, pkg, at, called[n])
			}
		}
		return true
	})
}

// startName looks at one name of the function fn, which stands at pos in code that
// runs at the time given. called says that the name is the function of a call.
func (c *checker) startName(pos source.Pos, fn *types.Func, pkg Package, at when, called bool) {
	if !c.known(pos) {
		return
	}
	full := fullName(fn)
	shown := path.Base(full) // mem.Heap; the name alone in the package itself
	if fn.Pkg() != nil && fn.Pkg().Path() == pkg.Path {
		shown = fn.Name()
	}
	switch {
	case booksInMemory[full]:
		c.report(pos, "2", "%s is named: a tracking allocator asks for memory while it gives some, which is recursion; it is for tests", shown)
	case systemMemory[full]:
		if at != start {
			c.report(pos, "1", "%s is named outside a start function", shown)
		}
	case startsThreads[full]:
		if at == later {
			c.report(pos, "4", "%s is named outside the start of the program", shown)
		}
	case !fn.Startup():
	case !called:
		if fn.Export() == "" {
			c.report(pos, "1", "the start function %s is used as a value: nothing says when it is called", shown)
		}
	case at == later:
		c.report(pos, "1", "the start function %s is called outside the start of the program", shown)
	}
}
