package routes

import (
	"sort"
	"strings"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/types"
)

// What a function can't do (SPEC §16.1, the command cant): its own tags,
// and what the functions can't do that it passes an error on from. A
// function passes on the error of a call that stands under try, and of a
// call whose error reaches a "fail e" or is returned as a result.

// passing collects, in the body of one function, what the function
// passes on.
type passing struct {
	info     *types.Info
	direct   []*ast.CallExpr     // calls under try, in "fail f()" and in "return f()"
	passed   map[*types.Var]bool // the variables whose error leaves the function: "fail e", "return e"
	fromCall []callFlow          // a variable gets the error of a call
	fromVar  [][2]*types.Var     // a variable gets the error of another: to, from
	resumes  [][2]source.Pos     // the blocks of the resume statements of the body
}

type callFlow struct {
	v    *types.Var
	call *ast.CallExpr
}

// isErrorType reports whether t is error, or a type made of it.
func isErrorType(t types.Type) bool {
	if t == nil {
		return false
	}
	b, ok := t.Underlying().(*types.Basic)
	return ok && b.Kind() == types.Error
}

// hasError reports whether t is error, or the results of a call with an
// error among them: "return f()".
func hasError(t types.Type) bool {
	tuple, ok := t.(*types.Tuple)
	if !ok {
		return isErrorType(t)
	}
	for i := 0; i < tuple.Len(); i++ {
		if isErrorType(tuple.At(i).Type()) {
			return true
		}
	}
	return false
}

// varOf returns the variable of the type error that e names, or nil.
func (f *passing) varOf(e ast.Expr) *types.Var {
	id, ok := unparen(e).(*ast.Ident)
	if !ok {
		return nil
	}
	v, _ := f.info.Defs[id].(*types.Var)
	if v == nil {
		v, _ = f.info.Uses[id].(*types.Var)
	}
	if v == nil || !isErrorType(v.Type()) {
		return nil
	}
	return v
}

// results notes the results of the function type typ that have a name
// and the type error: what they hold when the function returns leaves
// it, with a plain "return" too.
func (f *passing) results(typ *ast.FuncType) {
	if typ == nil || typ.Results == nil {
		return
	}
	for _, field := range typ.Results.List {
		for _, name := range field.Names {
			f.out(name)
		}
	}
}

// look notes what the node x says about errors that are passed on.
func (f *passing) look(x ast.Node) {
	switch x := x.(type) {
	case *ast.ResumeStmt:
		if x.Body != nil {
			f.resumes = append(f.resumes, [2]source.Pos{x.Body.Pos(), x.Body.End()})
		}
	case *ast.TryExpr:
		if call, ok := unparen(x.X).(*ast.CallExpr); ok {
			f.direct = append(f.direct, call)
		}
	case *ast.FailStmt:
		if x.X != nil {
			f.out(x.X)
		}
	case *ast.ReturnStmt:
		for _, r := range x.Results {
			if hasError(f.info.TypeOf(r)) {
				f.out(r)
			}
		}
	case *ast.AssignStmt:
		f.assign(x.Lhs, x.Rhs)
	case *ast.ValueSpec:
		lhs := make([]ast.Expr, len(x.Names))
		for i, name := range x.Names {
			lhs[i] = name
		}
		f.assign(lhs, x.Values)
	}
}

// out notes that the error e leaves the function.
func (f *passing) out(e ast.Expr) {
	switch e := unparen(e).(type) {
	case *ast.CallExpr:
		f.direct = append(f.direct, e)
	case *ast.Ident:
		if v := f.varOf(e); v != nil {
			if f.passed == nil {
				f.passed = map[*types.Var]bool{}
			}
			f.passed[v] = true
		}
	}
}

// assign notes which variables get the error of a call, or of another
// variable.
func (f *passing) assign(lhs, rhs []ast.Expr) {
	if len(rhs) == 1 {
		if call, ok := unparen(rhs[0]).(*ast.CallExpr); ok {
			// One call for all the places: every place for an error.
			for _, l := range lhs {
				if v := f.varOf(l); v != nil {
					f.fromCall = append(f.fromCall, callFlow{v, call})
				}
			}
			return
		}
	}
	if len(lhs) != len(rhs) {
		return
	}
	for i, l := range lhs {
		to := f.varOf(l)
		if to == nil {
			continue
		}
		if call, ok := unparen(rhs[i]).(*ast.CallExpr); ok {
			f.fromCall = append(f.fromCall, callFlow{to, call})
		} else if from := f.varOf(rhs[i]); from != nil {
			f.fromVar = append(f.fromVar, [2]*types.Var{to, from})
		}
	}
}

// passOn gives the function cur what the body that f looked at passes
// on, in the order of the source.
func (g *Graph) passOn(cur *Node, f *passing) {
	// An error that moves from one variable to another before it leaves.
	for changed := true; changed; {
		changed = false
		for _, p := range f.fromVar {
			if f.passed[p[0]] && !f.passed[p[1]] {
				f.passed[p[1]] = true
				changed = true
			}
		}
	}
	calls := f.direct
	for _, c := range f.fromCall {
		if f.passed[c.v] {
			calls = append(calls, c.call)
		}
	}
	sort.SliceStable(calls, func(i, j int) bool { return calls[i].Pos() < calls[j].Pos() })
	for _, call := range calls {
		c := g.callee(call, f.info, nil)
		if c == nil {
			continue
		}
		for _, r := range f.resumes {
			if r[0] <= call.Pos() && call.Pos() < r[1] {
				c.resumed = true
			}
		}
		known := false
		for _, have := range cur.passes {
			if have.to == c.to && have.name == c.name && have.resumed == c.resumed {
				known = true
			}
		}
		if !known {
			cur.passes = append(cur.passes, c)
		}
	}
}

// behind returns the functions that a call through an interface or
// through a function value may run, each once.
func (g *Graph) behind(p *pass) []*Node {
	var out []*Node
	seen := map[*Node]bool{}
	add := func(n *Node) {
		if !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	switch {
	case p.iface != nil:
		for _, n := range g.implementers(p.iface, p.name[strings.LastIndex(p.name, ".")+1:]) {
			add(n)
		}
	case p.sig != nil:
		for _, v := range g.values {
			if sig, ok := v.typ.Underlying().(*types.Signature); ok && types.Identical(p.sig, sig) {
				add(v.node)
			}
		}
	}
	return out
}

// Tree draws what the function root can't do, in the drawing of
// destiny's trees: the function; below it its own tags, in brackets and
// in the order of its cant list; then every function that it passes an
// error on from, with its own tree. A call through an interface is the
// method of the interface, with every method behind it below; a call of
// a function value is its type, with every function of that type that
// is a value somewhere. What a resume block passes on stands under a
// line "resume": its errors have the route of the place. A function of
// a package with //vare:nostep has "(no step)" after its name. A
// function that is already on the way from the root is drawn once more,
// with "(recursive)", and not again below.
func (g *Graph) Tree(root *Node) string {
	var sb strings.Builder
	type line struct {
		text  string
		node  *Node   // a function, whose tree follows
		list  []*Node // or the functions behind an interface or a value
		under []line  // or what a resume block passes on
	}
	var draw func(l line, path []*Node, branch, indent string)
	draw = func(l line, path []*Node, branch, indent string) {
		sb.WriteString(branch)
		sb.WriteString(l.text)
		var below []line
		switch {
		case l.node != nil:
			for _, on := range path {
				if on == l.node {
					sb.WriteString(" (recursive)\n")
					return
				}
			}
			if l.node.Through {
				sb.WriteString(" (no step)")
			}
			path = append(path, l.node)
			for _, tag := range l.node.Tags {
				below = append(below, line{text: "[" + tag + "]"})
			}
			for _, p := range l.node.passes {
				var b line
				if p.to != nil {
					b = line{text: p.to.Name, node: p.to}
				} else {
					b = line{text: p.name, list: g.behind(p)}
				}
				if p.resumed {
					// Under the route of a place: a line of its own.
					b = line{text: "resume", under: []line{b}}
				}
				below = append(below, b)
			}
		case l.under != nil:
			below = l.under
		default:
			for _, n := range l.list {
				below = append(below, line{text: n.Name, node: n})
			}
		}
		sb.WriteByte('\n')
		for i, b := range below {
			if i == len(below)-1 {
				draw(b, path, indent+"└── ", indent+"    ")
			} else {
				draw(b, path, indent+"├── ", indent+"│   ")
			}
		}
	}
	draw(line{text: root.Name, node: root}, nil, "", "")
	return strings.TrimSuffix(sb.String(), "\n")
}

// Routes returns every route from the function root to a tag that it
// can fail with, its own or one that it passes on, each once and in the
// order of Tree: the text of a route literal, root->f.Tag. The method
// of an interface and the type of a function value are no steps and
// stand in no route, and neither does a function of a package with
// //vare:nostep: its tags end the route of its caller. What a resume
// block passes on is left out: its route starts where the place was
// made.
func (g *Graph) Routes(root *Node) []string {
	var out []string
	seen := map[string]bool{}
	var visit func(n *Node, path []*Node, names []string)
	visit = func(n *Node, path []*Node, names []string) {
		for _, on := range path {
			if on == n {
				return
			}
		}
		path = append(path, n)
		if !n.Through {
			names = append(names, n.Name)
		}
		for _, tag := range n.Tags {
			r := strings.Join(names, "->") + "." + tag
			if !seen[r] {
				seen[r] = true
				out = append(out, r)
			}
		}
		for _, p := range n.passes {
			if p.resumed {
				continue // its route starts at the place, not here
			}
			if p.to != nil {
				visit(p.to, path, names)
				continue
			}
			for _, b := range g.behind(p) {
				visit(b, path, names)
			}
		}
	}
	visit(root, nil, nil)
	return out
}

// Find returns the functions that name names: "Func" or "Type.Method"
// as a route has it, of every package; or, with a package in front,
// "pkg.Func" or "example.com/bank/pkg.Type.Method", of that package.
// Functions that are no steps are left out.
func (g *Graph) Find(name string) []*Node {
	var out []*Node
	for _, n := range g.byName[name] {
		if n.NoStep == "" {
			out = append(out, n)
		}
	}
	if len(out) > 0 {
		return out
	}
	// A package in front: up to the first "." after the last "/".
	slash := strings.LastIndex(name, "/")
	dot := strings.Index(name[slash+1:], ".")
	if dot < 0 {
		return nil
	}
	pkg, rest := name[:slash+1+dot], name[slash+2+dot:]
	for _, n := range g.byName[rest] {
		if n.NoStep == "" && (n.Pkg == pkg || n.Pkg[strings.LastIndex(n.Pkg, "/")+1:] == pkg) {
			out = append(out, n)
		}
	}
	return out
}
