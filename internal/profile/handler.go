package profile

import (
	"strings"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/token"
	"github.com/rm4n0s/varemara/internal/types"
)

// The panic handler (SPEC §22.10): SP-9, that there is one, and what the compiler
// checks of it in every program that has one, with a profile or without. That it is one
// function, with the right type and in the right package, and that nothing calls it, is
// checked with the types (internal/types, directive.go).

// noHandler reports SP-9. A program without an operating system always needs a
// handler, and has its own diagnostic (CheckHandler).
func (c *checker) noHandler() {
	if c.prog.Lowered.Handler != nil || c.prog.Freestanding {
		return
	}
	root := c.prog.Packages[len(c.prog.Packages)-1]
	pos := root.Files[0].Name.Pos()
	for _, f := range root.Files {
		for _, decl := range f.Decls {
			if d, ok := decl.(*ast.FuncDecl); ok && d.Recv == nil && d.Name.Name == "main" {
				pos = d.Name.Pos()
			}
		}
	}
	c.report(pos, "9", "the program has no panic handler: a function func(p *runtime.Panic) with //vare:panic in the package main")
}

// CheckHandler checks the panic handler of the program, whether it has a profile or
// not: that a program without an operating system has one, that the handler never
// returns, and that it asks for no memory. The program is lowered with
// lower.Options.Links.
func CheckHandler(p Program, diags *source.Diagnostics) {
	root := p.Packages[len(p.Packages)-1]
	if p.Lowered.Handler == nil {
		if p.Freestanding {
			diags.Add(root.Files[0].Name.Pos(), "a freestanding program needs a function with //vare:panic: it says what happens when the program cannot go on (SPEC §22.10)")
		}
		return
	}
	c := newChecker(p, diags)
	for _, f := range root.Files {
		for _, decl := range f.Decls {
			if d, ok := decl.(*ast.FuncDecl); ok && d.Name.Pos() == p.Lowered.Handler.Pos {
				c.neverReturns(d, root.Info)
			}
		}
	}
	c.noMemory()
}

// neverReturns reports the returns of the handler d, and its end when a way through it
// gets there.
func (c *checker) neverReturns(d *ast.FuncDecl, info *types.Info) {
	ast.Inspect(d.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ReturnStmt:
			c.diags.Add(n.Pos(), "the panic handler %s returns: there is nothing to go back to (SPEC §22.10)", d.Name.Name)
		}
		return true
	})
	if !endless(d.Body.List, info) {
		c.diags.Add(d.Body.Rbrace, "the panic handler %s comes to its end: every way through it ends in \"for { }\" without a break, or in a call of a function with //vare:noreturn, such as runtime.Exit (SPEC §22.10)", d.Name.Name)
	}
}

// endless reports whether the program never comes behind the statements of the list.
func endless(list []ast.Stmt, info *types.Info) bool {
	for i := len(list) - 1; i >= 0; i-- {
		if _, empty := list[i].(*ast.EmptyStmt); !empty {
			return endlessStmt(list[i], "", info)
		}
	}
	return false
}

// endlessStmt reports whether the program never comes behind s, which has the label
// given, or "".
func endlessStmt(s ast.Stmt, label string, info *types.Info) bool {
	switch s := s.(type) {
	case *ast.LabeledStmt:
		return endlessStmt(s.Stmt, s.Label.Name, info)
	case *ast.ExprStmt:
		call, ok := unparen(s.X).(*ast.CallExpr)
		if !ok {
			return false
		}
		name := nameOf(call.Fun)
		if name == nil {
			return false
		}
		fn, ok := info.Uses[name].(*types.Func)
		return ok && fn.NoReturn()
	case *ast.BlockStmt:
		return endless(s.List, info)
	case *ast.IfStmt:
		return s.Else != nil && endless(s.Body.List, info) && endlessStmt(s.Else, "", info)
	case *ast.SwitchStmt:
		return endlessSwitch(s.Body, label, info)
	case *ast.TypeSwitchStmt:
		return endlessSwitch(s.Body, label, info)
	case *ast.ForStmt:
		return s.Cond == nil && !types.HasBreak(s.Body, label)
	}
	return false
}

func endlessSwitch(body *ast.BlockStmt, label string, info *types.Info) bool {
	hasDefault := false
	for _, s := range body.List {
		clause, ok := s.(*ast.CaseClause)
		if !ok || types.HasBreak(clause, label) {
			return false
		}
		hasDefault = hasDefault || clause.List == nil
		if n := len(clause.Body); n > 0 {
			if b, ok := clause.Body[n-1].(*ast.BranchStmt); ok && b.Tok == token.Fallthrough {
				continue // the next clause says it
			}
		}
		if !endless(clause.Body, info) {
			return false
		}
	}
	return hasDefault
}

// noMemory reports the places from which the handler can ask an allocator for memory:
// each at the last call of the way there that stands in a file of the program.
func (c *checker) noMemory() {
	handler := c.graph.Node(c.prog.Lowered.Handler)
	taking := c.takeAllocators()
	asks := c.askingRuntime()
	from := map[*Node]*Node{handler: nil}
	said := map[source.Pos]bool{}
	at := map[*Node]source.Pos{} // the last call in a file of the program on the way to the node
	say := func(pos source.Pos, n *Node, what string) {
		if !c.shown(pos) {
			pos = at[n]
		}
		if said[pos] {
			return
		}
		said[pos] = true
		var way []*Node
		for m := n; m != nil; m = from[m] {
			way = append([]*Node{m}, way...)
		}
		c.diags.Add(pos, "the panic handler %s %s: %s (SPEC §22.10)", handler.Name, what, pathString(way))
	}
	queue := []*Node{handler}
	for len(queue) > 0 {
		n := queue[0]
		queue = queue[1:]
		for _, call := range n.Calls {
			if call.Stmt != nil && c.asksAllocator(call.Stmt) {
				say(call.At, n, "asks for memory")
				continue
			}
			for _, to := range call.To {
				if asks[to] {
					say(call.At, n, "asks for memory")
					continue
				}
				if _, seen := from[to]; seen {
					continue
				}
				from[to] = n
				if at[to] = call.At; !c.shown(call.At) {
					at[to] = at[n]
				}
				if taking[to.Func.Pos] {
					say(call.At, to, "calls a function that takes a mem.Allocator")
					continue
				}
				queue = append(queue, to)
			}
		}
	}
}

// asksAllocator reports whether the call asks a mem.Allocator for memory.
func (c *checker) asksAllocator(s *lower.CallStmt) bool {
	key := c.prog.Lowered.Allocator
	return key != "" && (s.Through == key+".Alloc" || s.Through == key+".Resize")
}

// askingRuntime returns the functions of the runtime that ask an allocator for memory,
// or call one that does: those behind new, make, append, clone, here, an element of a
// map that is assigned, and the error of a fail.
func (c *checker) askingRuntime() map[*Node]bool {
	asks := map[*Node]bool{}
	for changed := true; changed; {
		changed = false
		for _, n := range c.graph.Nodes {
			if asks[n] || !strings.HasPrefix(n.Func.Name, lower.RuntimePath+".") {
				continue
			}
			for _, call := range n.Calls {
				found := call.Stmt != nil && c.asksAllocator(call.Stmt)
				for _, to := range call.To {
					found = found || asks[to]
				}
				if found {
					asks[n], changed = true, true
					break
				}
			}
		}
	}
	return asks
}

// takeAllocators returns where the names of the functions stand that have a parameter
// of the type mem.Allocator, those of the runtime left out: there it is the
// parameter of what new, make and free are.
func (c *checker) takeAllocators() map[source.Pos]bool {
	taking := map[source.Pos]bool{}
	for _, pkg := range c.prog.Packages {
		if pkg.Info == nil || pkg.Path == lower.RuntimePath {
			continue
		}
		for _, f := range pkg.Files {
			for _, decl := range f.Decls {
				d, ok := decl.(*ast.FuncDecl)
				if !ok || !c.reached[d.Name.Pos()] {
					continue
				}
				fn, ok := pkg.Info.Defs[d.Name].(*types.Func)
				if !ok || fn.Signature() == nil {
					continue
				}
				params := fn.Signature().Params()
				for i := range params.Len() {
					if isAllocator(params.At(i).Type()) {
						taking[d.Name.Pos()] = true
					}
				}
			}
		}
	}
	return taking
}

// isAllocator reports whether t is mem.Allocator, which the runtime declares.
func isAllocator(t types.Type) bool {
	named, ok := t.(*types.Named)
	return ok && named.Obj().Name() == "Allocator" && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == lower.RuntimePath
}
