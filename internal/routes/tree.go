package routes

import (
	"math"
	"slices"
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
	info      *types.Info
	direct    []*ast.CallExpr     // calls under try, in "fail f()" and in "return f()"
	passed    map[*types.Var]bool // the variables whose error leaves the function: "fail e", "return e"
	fromCall  []callFlow          // a variable gets the error of a call
	fromVar   [][2]*types.Var     // a variable gets the error of another: to, from
	resumes   [][2]source.Pos     // the blocks of the resume statements of the body
	fails     []tagSite           // the statements "fail Tag(...)" of the body, in the order of the source
	growStmts []tagSite           // the statements "grow Tag(...)" of the body, in the order of the source
}

// A tagSite is a statement of a body that makes an error or an outcome
// with a tag of the function's own list.
type tagSite struct {
	tag string
	pos source.Pos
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
		if x.Call != nil && x.Call.Tag != nil {
			f.fails = append(f.fails, tagSite{x.Call.Tag.Name, x.Pos()})
		}
	case *ast.GrowStmt:
		if x.Call != nil && x.Call.Tag != nil {
			f.growStmts = append(f.growStmts, tagSite{x.Call.Tag.Name, x.Pos()})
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
	for _, t := range f.fails {
		if !slices.Contains(cur.fails, t) {
			cur.fails = append(cur.fails, t)
		}
	}
	for _, t := range f.growStmts {
		if !slices.Contains(cur.growAt, t) {
			cur.growAt = append(cur.growAt, t)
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
		if c == nil || !mayPassOn(call, f.info) {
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
				if !slices.Contains(have.sites, call.Pos()) {
					have.sites = append(have.sites, call.Pos())
				}
			}
		}
		if !known {
			c.sites = []source.Pos{call.Pos()}
			cur.passes = append(cur.passes, c)
		}
	}
}

// mayPassOn reports whether the call can give the function that makes it
// an error: what it calls can fail, or has a result of the type error. It
// is false for a method that cannot fail which generic code writes as a
// call that can (SPEC §5.3).
func mayPassOn(call *ast.CallExpr, info *types.Info) bool {
	t := info.TypeOf(call.Fun)
	if t == nil {
		return true
	}
	sig, ok := t.Underlying().(*types.Signature)
	if !ok || sig.Cant() {
		return true
	}
	for i := 0; i < sig.Results().Len(); i++ {
		if isErrorType(sig.Results().At(i).Type()) {
			return true
		}
	}
	return false
}

// cant reports whether the method with the name given of the interface
// can fail.
func cant(iface *types.Interface, method string) bool {
	for i := 0; i < iface.NumMethods(); i++ {
		if m := iface.Method(i); m.Name() == method {
			return m.Signature() != nil && m.Signature().Cant()
		}
	}
	return false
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
		method := p.name[strings.LastIndex(p.name, ".")+1:]
		canFail := cant(p.iface, method)
		for _, n := range g.implementers(p.iface, method) {
			// A method that cannot fail satisfies a method that can
			// (SPEC §6): there is nothing that it cannot do.
			if canFail && n.noCant && len(n.passes) == 0 {
				continue
			}
			add(n)
		}
	case p.sig != nil:
		return g.valuesOf(p.sig).list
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
// with "(recursive)", and not again below. A function that passes an
// error on from others and was drawn before, somewhere else in the tree,
// is drawn once more with "(drawn above)", and not again below, as for
// GrowsTree: the drawing is as long as the call graph, and not as long
// as the number of ways through it.
func (g *Graph) Tree(root *Node) string {
	var sb strings.Builder
	type line struct {
		text  string
		node  *Node   // a function, whose tree follows
		list  []*Node // or the functions behind an interface or a value
		under []line  // or what a resume block passes on
	}
	drawn := map[*Node]bool{}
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
			if len(l.node.passes) > 0 && drawn[l.node] {
				sb.WriteString(" (drawn above)\n")
				return
			}
			drawn[l.node] = true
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
//
// The number of routes doubles with each layer of calls that two
// functions share, so the list stops at limit routes: the end is
// TooMany when there are more than that, and the routes returned are
// then only the first limit of them. The search itself is bounded too, by a
// number of steps that is a multiple of the limit (TooLong).
func (g *Graph) Routes(root *Node, limit int) (out []string, end End) {
	seen := map[string]bool{}
	budget := searchBudget(limit) // the steps of the search, each one a call of visit
	var visit func(n *Node, path []*Node, names []string)
	visit = func(n *Node, path []*Node, names []string) {
		if end != Complete {
			return
		}
		if budget--; budget < 0 {
			end = TooLong
			return
		}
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
				if len(out) == limit {
					end = TooMany
					return
				}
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
	return out, end
}

// What a function grows (SPEC §16.1, the command grows): its own
// outcomes, and those of every function that may stand below it in a
// route, by any call. An outcome is not passed on as an error is: a
// leaf grows wherever the route goes, so the tree is the one of the
// calls.

// outcomes returns the outcomes whose leaves have a route that ends with
// this function: those of its grows list, and behind them, in the order of
// their names, those of the functions that it calls and that are no steps
// (SPEC §12.3).
func (n *Node) outcomes() []string {
	out := n.Grows[:len(n.Grows):len(n.Grows)]
	lent := append([]string(nil), n.lentOut...)
	sort.Strings(lent)
	for _, tag := range lent {
		if !hasString(out, tag) {
			out = append(out, tag)
		}
	}
	return out
}

// growers returns the functions that have an outcome, or that a route
// to one goes through.
func (g *Graph) growers() map[*Node]bool {
	callers := map[*Node][]*Node{}
	readers := map[*funcSet][]*Node{}
	var todo []*Node
	reach := map[*Node]bool{}
	for _, n := range g.list {
		for b := range n.calls {
			callers[b] = append(callers[b], n)
		}
		for _, s := range n.sets {
			readers[s] = append(readers[s], n)
		}
		if len(n.Grows) > 0 || len(n.lentOut) > 0 {
			reach[n] = true
			todo = append(todo, n)
		}
	}
	found := func(callers []*Node) {
		for _, c := range callers {
			if !reach[c] {
				reach[c] = true
				todo = append(todo, c)
			}
		}
	}
	for len(todo) > 0 {
		n := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		found(callers[n])
		for s, calling := range readers {
			if s.has[n] {
				found(calling)
				delete(readers, s)
			}
		}
	}
	return reach
}

// grown returns the steps that may stand directly below n in a route
// and that lead to an outcome: first those that the body of n names, in
// the order of the source, then the others (a function behind an
// interface or a function value, what a function without a step calls,
// what a resume block calls under a place of n), in the order of the
// program. A function that is no step is left out: what it calls is
// called by its callers.
func (g *Graph) grown(n *Node, reach map[*Node]bool, index map[*Node]int) []*Node {
	var out []*Node
	named := map[*Node]bool{}
	for _, b := range n.order {
		named[b] = true
		if reach[b] && b.NoStep == "" {
			out = append(out, b)
		}
	}
	first := len(out)
	also := func(b *Node) {
		if !named[b] && reach[b] && b.NoStep == "" {
			named[b] = true
			out = append(out, b)
		}
	}
	for b := range n.calls {
		also(b)
	}
	for _, s := range n.sets {
		for _, b := range s.list {
			also(b)
		}
	}
	rest := out[first:]
	sort.Slice(rest, func(i, j int) bool { return index[rest[i]] < index[rest[j]] })
	return out
}

// growth returns what growers and indexes return, worked out once for
// the graph, which does not change after Build: every search of outcomes
// needs both, and a walk of all the functions of a program asks for them
// once for each.
func (g *Graph) growth() (map[*Node]bool, map[*Node]int) {
	g.growthOnce.Do(func() {
		g.reach, g.index = g.growers(), g.indexes()
	})
	return g.reach, g.index
}

// indexes numbers the functions of the program in the order they were
// made: that of the packages, and of the source of each.
func (g *Graph) indexes() map[*Node]int {
	index := make(map[*Node]int, len(g.list))
	for i, n := range g.list {
		index[n] = i
	}
	return index
}

// branchNote says, for a function that names its step with branch (SPEC
// §8.3), which names it gives: in a route they stand where the function
// would.
func branchNote(n *Node) string {
	switch {
	case len(n.names) > 0 && n.anyName:
		return " (branch: " + strings.Join(n.names, ", ") + ", or any name)"
	case len(n.names) > 0:
		return " (branch: " + strings.Join(n.names, ", ") + ")"
	case n.anyName:
		return " (branch: any name)"
	}
	return ""
}

// End says how a search for the routes of a function ended.
type End int

const (
	// Complete means that the list has every route.
	Complete End = iota
	// TooMany means that there are more routes than the limit: the list has
	// the first limit of them.
	TooMany
	// TooLong means that the search used the steps that the limit allows
	// before it was done, which a function whose calls come back to each
	// other can need without having many routes: the list has what was found.
	TooLong
)

// searchBudget returns the steps of a search for the routes of a function
// with a limit of routes: a multiple of the limit, and never more than a
// number can hold.
func searchBudget(limit int) int {
	const perRoute, base = 200, 10000
	if limit > (math.MaxInt-base)/perRoute {
		return math.MaxInt
	}
	return perRoute*limit + base
}

// GrowsTree draws what the function root grows, as Tree draws what it
// can't do: the function; below it its own outcomes, in brackets and in
// the order of its grows list; then every function that may stand
// directly below it in a route and that grows something or leads to a
// function that does, with its own tree. What grows nothing is left
// out, so a function without outcomes below it is its name alone. A
// function that names its step with branch has the names after it. A
// function that is already on the way from the root is drawn once
// more, with "(recursive)", and not again below. A function with
// functions below it that was drawn before, somewhere else in the tree,
// is drawn once more with "(drawn above)", and not again below: a
// function that many others call is drawn in full once, so that the
// drawing is as long as the call graph and not as long as the number of
// ways through it, which doubles with each layer of calls.
//
// The tree is the one of the call graph that the route literals are
// checked against (Check): behind a call of a function value stands
// every function of that type that is a value somewhere, and below a
// function that keeps a place with here() stands whatever a resume
// block calls.
func (g *Graph) GrowsTree(root *Node) string {
	reach, index := g.growth()
	var sb strings.Builder
	drawn := map[*Node]bool{}
	var draw func(n *Node, path []*Node, branch, indent string)
	draw = func(n *Node, path []*Node, branch, indent string) {
		sb.WriteString(branch)
		sb.WriteString(n.Name)
		for _, on := range path {
			if on == n {
				sb.WriteString(" (recursive)\n")
				return
			}
		}
		sb.WriteString(branchNote(n))
		below := g.grown(n, reach, index)
		if len(below) > 0 && drawn[n] {
			sb.WriteString(" (drawn above)\n")
			return
		}
		drawn[n] = true
		sb.WriteByte('\n')
		path = append(path, n)
		outcomes := n.outcomes()
		for i, tag := range outcomes {
			if i == len(outcomes)-1 && len(below) == 0 {
				sb.WriteString(indent + "└── [" + tag + "]\n")
			} else {
				sb.WriteString(indent + "├── [" + tag + "]\n")
			}
		}
		for i, b := range below {
			if i == len(below)-1 {
				draw(b, path, indent+"└── ", indent+"    ")
			} else {
				draw(b, path, indent+"├── ", indent+"│   ")
			}
		}
	}
	draw(root, nil, "", "")
	return strings.TrimSuffix(sb.String(), "\n")
}

// GrowsRoutes returns every route from the function root to an outcome
// that grows below it, its own included, each once and in the order of
// GrowsTree: the text of a route literal, root->f.Tag. A function that
// names its step with branch stands in parentheses, "(Orc.run)": in the
// route of a leaf its names stand there, and with more than one name
// more than one step (SPEC §8.3). A function is on a route once: the
// routes of a function that calls itself are those of its first call.
//
// The number of routes doubles with each layer of calls that two
// functions share, so the list stops at limit routes: the end is
// TooMany when there are more than that, and the routes returned are
// then only the first limit of them. The search itself is bounded too, by a
// number of steps that is a multiple of the limit (TooLong).
func (g *Graph) GrowsRoutes(root *Node, limit int) (out []string, end End) {
	reach, index := g.growth()
	seen := map[string]bool{}
	budget := searchBudget(limit) // the steps of the search, each one a call of visit
	var visit func(n *Node, path []*Node, names []string)
	visit = func(n *Node, path []*Node, names []string) {
		if end != Complete {
			return
		}
		if budget--; budget < 0 {
			end = TooLong
			return
		}
		for _, on := range path {
			if on == n {
				return
			}
		}
		path = append(path, n)
		name := n.Name
		if branchNote(n) != "" {
			name = "(" + name + ")"
		}
		names = append(names[:len(names):len(names)], name)
		for _, tag := range n.outcomes() {
			r := strings.Join(names, "->") + "." + tag
			if !seen[r] {
				if len(out) == limit {
					end = TooMany
					return
				}
				seen[r] = true
				out = append(out, r)
			}
		}
		for _, b := range g.grown(n, reach, index) {
			visit(b, path, names)
		}
	}
	visit(root, nil, nil)
	return out, end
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
