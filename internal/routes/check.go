package routes

import (
	"sort"
	"strings"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/source"
)

// Check checks every route literal of the program against its call graph
// (SPEC §8.6): each step must be able to stand directly below the one
// before it. A route that the program can never take is a mistake of the
// program, a diagnostic; a route that it can take is never refused, so
// where the graph cannot know (a function value, an interface) it has
// the edge. It returns the graph.
func Check(pkgs []Package, diags *source.Diagnostics) *Graph {
	g := Build(pkgs)

	// The literals, in the order of the source: an instance of generic
	// code has its own copy of each, at the same place.
	type literal struct {
		lit   *ast.RouteLit
		steps []string
		tag   string
	}
	var lits []literal
	at := map[source.Pos]bool{}
	for _, info := range g.Infos() {
		for e, r := range info.Routes {
			lit, ok := e.(*ast.RouteLit)
			if !ok || at[lit.Pos()] {
				continue
			}
			at[lit.Pos()] = true
			lits = append(lits, literal{lit, r.Steps, r.Tag})
		}
	}
	sort.Slice(lits, func(i, j int) bool { return lits[i].lit.Pos() < lits[j].lit.Pos() })

	// A route of one step that an expression names, "f.Tag" where a
	// route is expected: the checker let a tag pass that f does not
	// have but a function without a step does (SPEC §12.3). Whether f
	// calls one is known here.
	type named struct {
		tag  *ast.Ident
		step string
	}
	var names []named
	for _, info := range g.Infos() {
		for e, r := range info.Routes {
			sel, ok := e.(*ast.SelectorExpr)
			if !ok || r.Tag == "" || len(r.Steps) != 1 || at[sel.Sel.Pos()] {
				continue
			}
			at[sel.Sel.Pos()] = true
			names = append(names, named{sel.Sel, r.Steps[0]})
		}
	}
	sort.Slice(names, func(i, j int) bool { return names[i].tag.Pos() < names[j].tag.Pos() })
	for _, n := range names {
		if len(g.Nodes(n.step)) > 0 && !g.hasTag(n.step, n.tag.Name) {
			diags.Add(n.tag.Pos(), "route: %s has no tag %s%s", n.step, n.tag.Name, g.tagList(n.step))
		}
	}

	for _, l := range lits {
		if len(l.steps) != len(l.lit.Steps) {
			continue // not what the checker made of it
		}
		ok := true
		for i, name := range l.steps {
			pos := l.lit.Steps[i].Names[0].Pos()
			nodes := g.Nodes(name)
			if len(nodes) == 0 && (len(g.branches[name]) > 0 || i > 0 && g.anyName(l.steps[i-1])) {
				continue // a name that branch gives
			}
			if len(nodes) == 0 {
				// A function literal that its function does not have.
				diags.Add(pos, "route: the program has no function %s", name)
				ok = false
				continue
			}
			if why := noStep(nodes); why != "" {
				diags.Add(pos, "route: %s never stands in a route: %s", name, why)
				ok = false
			}
		}
		if !ok {
			continue
		}
		for i := 1; i < len(l.steps); i++ {
			if !g.Calls(l.steps[i-1], l.steps[i]) {
				diags.Add(l.lit.Steps[i].Names[0].Pos(), "route: %s never calls %s", l.steps[i-1], l.steps[i])
				ok = false
			}
		}
		if !ok || l.tag == "" {
			continue
		}
		// The tag belongs to the last step. The checker looked at the
		// tags of declared functions; a function literal is known here.
		last := l.steps[len(l.steps)-1]
		if !g.hasTag(last, l.tag) {
			names := l.lit.Steps[len(l.lit.Steps)-1].Names
			diags.Add(names[len(names)-1].Pos(), "route: %s has no tag %s%s", last, l.tag, g.tagList(last))
		}
	}
	return g
}

// noStep says why none of the nodes is a step, or "" when one is.
func noStep(nodes []*Node) string {
	why := ""
	for _, n := range nodes {
		if n.NoStep == "" {
			return ""
		}
		// A function of the program before one of the runtime with the
		// same name: it is the one that the route means.
		if why == "" || n.Pkg != RuntimePath {
			why = n.NoStep
		}
	}
	return why
}

// Calls reports whether a step with the name b can stand directly below
// one with the name a. A name that several packages have stands for all
// of them. A name that branch gives stands below the function that gives
// it, and anything that the function calls may stand below the name.
func (g *Graph) Calls(a, b string) bool {
	from := append([]*Node(nil), g.byName[a]...)
	from = append(from, g.branches[a]...)
	for _, n := range from {
		if n.anyName && len(g.byName[b]) == 0 {
			return true
		}
		for _, giver := range g.branches[b] {
			if giver == n {
				return true
			}
		}
		for _, to := range g.byName[b] {
			if n.Calls(to) {
				return true
			}
		}
	}
	return false
}

// anyName reports whether a function with the name given calls branch
// with a name that is not a constant.
func (g *Graph) anyName(name string) bool {
	for _, n := range g.byName[name] {
		if n.anyName {
			return true
		}
	}
	return false
}

// hasTag reports whether a function with the name given has the tag: in
// its cant list, or in that of a function that it calls and that is no
// step, whose error has the route of its caller (SPEC §12.3).
func (g *Graph) hasTag(name, tag string) bool {
	for _, n := range g.byName[name] {
		if hasString(n.Tags, tag) || hasString(n.lent, tag) {
			return true
		}
	}
	return false
}

// tagList writes the tags of the functions with the name given, for a
// message.
func (g *Graph) tagList(name string) string {
	var tags []string
	for _, n := range g.byName[name] {
		tags = append(tags, n.Tags...)
	}
	if len(tags) == 0 {
		return ": it has no tags of its own"
	}
	return ": its cant list has " + strings.Join(tags, ", ")
}
