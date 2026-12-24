package profile

import (
	"slices"
	"strconv"
	"strings"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/types"
)

// SP-3, SP-6, SP-7, SP-8 and SP-11 (SPEC §22.8): what the source of a program says by
// itself. Only the functions that the program reaches are looked at, and what gives
// the variables of its packages their values; an import counts in every package that
// goes into the program. SP-5 is a flag, which the build looks at.

// maxConditions is the most conditions that a decision has: the most of which the
// coverage of conditions can be measured (SPEC §22.3).
const maxConditions = lower.MaxConditions

// reflectCalls has the methods of reflect.Value that call a function which only the
// running program knows.
var reflectCalls = map[string]bool{"Call": true, "CallSlice": true}

// callFunc is the function of the runtime that makes the call for them, and reflectCall
// the one in assembly that it calls: nobody can say how much stack that takes, so SP-11
// takes the place of SP-3 there.
const (
	callFunc    = lower.RuntimePath + ".CallFunc"
	reflectCall = "vr_reflect_call"
)

// source reports the rules that the source says by itself.
func (c *checker) source() {
	for _, pkg := range c.prog.Packages {
		if pkg.Info == nil {
			continue
		}
		for _, f := range pkg.Files {
			c.unsafeImports(f, pkg)
			for _, decl := range f.Decls {
				if d, ok := decl.(*ast.FuncDecl); ok && !c.reached[d.Name.Pos()] {
					continue
				}
				c.sourceNode(decl, pkg.Info)
			}
		}
	}
}

// hookPrefix is the start of the names of the functions that a program without an
// operating system supplies to the runtime (SPEC §13.1).
const hookPrefix = "vr_os_"

// bodyless reports SP-3: a function without a body that the program calls says how much
// stack it uses. One that the program supplies to the runtime is declared there, and is
// reported at the package main when nothing says it.
func (c *checker) bodyless() {
	written := writtenStacks(c.prog.Packages)
	exported := map[string]bool{}
	for _, fn := range c.prog.Lowered.Funcs {
		exported[fn.Export] = true
	}
	for _, n := range c.graph.Nodes {
		extern := n.Func.Extern
		if _, said := written[extern]; extern == "" || said || exported[extern] || extern == reflectCall {
			continue
		}
		pos, name := n.Func.Pos, n.Name
		if strings.HasPrefix(extern, hookPrefix) && !c.shown(pos) {
			pos, name = c.prog.Packages[len(c.prog.Packages)-1].Files[0].Name.Pos(), extern
		}
		if c.known(pos) {
			c.report(pos, "3", "%s has no body and no //vare:stack", name)
		}
	}
}

// unsafeImports reports the import of unsafe in a file of a package that no line
// "unsafe" of the program's vare.mod names, and that the list of the library does not
// have.
func (c *checker) unsafeImports(f *ast.File, pkg Package) {
	allowed := slices.Contains(c.prog.Unsafe, pkg.Source)
	if pkg.Std {
		allowed = allowed || UnsafeInLibrary(pkg.Path)
	}
	if allowed {
		return
	}
	for _, spec := range f.Imports {
		if p, err := strconv.Unquote(spec.Path.Value); err != nil || p != types.Unsafe.Path() || !c.known(spec.Pos()) {
			continue
		}
		c.report(spec.Pos(), "7", "%s imports unsafe, and no line \"unsafe %s\" of the program's vare.mod allows it", pkg.Source, pkg.Source)
	}
}

// sourceNode looks at a declaration of the program.
func (c *checker) sourceNode(node ast.Node, info *types.Info) {
	inside := map[ast.Expr]bool{} // the parts of a decision that was looked at whole
	ast.Inspect(node, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			c.dropped(n.Lhs, n.Rhs, info)
		case *ast.ValueSpec:
			names := make([]ast.Expr, len(n.Names))
			for i, name := range n.Names {
				names[i] = name
			}
			c.dropped(names, n.Values, info)
		case *ast.SelectorExpr:
			c.reflected(n, info)
		case ast.Expr:
			c.decision(n, inside)
		}
		return true
	})
}

// dropped reports the error of a call that lhs, the places of an assignment, take as _.
func (c *checker) dropped(lhs, rhs []ast.Expr, info *types.Info) {
	for i, e := range rhs {
		call, ok := unparen(e).(*ast.CallExpr)
		if !ok || !info.ErrorCalls[call] {
			continue
		}
		// The error is the last value of the call: the last place, or the place of
		// the call when every value of the assignment has one of its own.
		at := i
		if len(rhs) == 1 {
			at = len(lhs) - 1
		}
		if name, ok := unparen(lhs[at]).(*ast.Ident); ok && name.Name == "_" && c.known(call.Pos()) {
			c.report(name.Pos(), "6", "the error of %s is dropped", types.ExprString(call.Fun))
		}
	}
}

// decision reports an expression of && and || that has too many conditions, once,
// at the whole of it.
func (c *checker) decision(e ast.Expr, inside map[ast.Expr]bool) {
	conditions := lower.Conditions(e)
	if len(conditions) == 1 || inside[unparen(e)] {
		return
	}
	ast.Inspect(e, func(n ast.Node) bool {
		part, ok := n.(ast.Expr)
		if !ok || slices.Contains(conditions, part) {
			return false // a condition may have a decision of its own in it
		}
		inside[part] = true
		return true
	})
	if len(conditions) > maxConditions && c.known(e.Pos()) {
		c.report(e.Pos(), "8", "a decision of %d conditions: its coverage is measured up to %d", len(conditions), maxConditions)
	}
}

// reflected reports the use of a method of reflect.Value that makes a call, and of the
// function of the runtime that makes it: the call itself, or the method as a value,
// which is called later.
func (c *checker) reflected(sel *ast.SelectorExpr, info *types.Info) {
	fn, ok := info.Uses[sel.Sel].(*types.Func)
	if !ok || fn.Pkg() == nil {
		return
	}
	method := reflectCalls[fn.Name()] && fn.Pkg().Path() == "reflect" && fn.Signature().Recv() != nil
	if !method && fullName(fn) != callFunc {
		return
	}
	if c.known(sel.Sel.Pos()) {
		c.report(sel.Sel.Pos(), "11", "call through reflect: the compiler cannot know what is called")
	}
}
