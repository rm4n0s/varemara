package routes

import (
	"strings"

	"github.com/rm4n0s/varemara/internal/source"
)

// A Route is one route of the errors of a function, as EachRoute gives
// it (SPEC §28.1): the functions that are steps of it, from the root, the
// calls that it takes out of each of them, and the tag at its end with
// the function that declares it and the places where that function fails
// with it.
type Route struct {
	// Steps are the functions that the route names, from the root: a
	// function of a package with //vare:nostep is none of them.
	Steps []*Node

	// Calls has, for each step but the last, the places in its body of
	// the calls that the route takes out of it: one place, or several
	// when the body calls the next function at more than one place, or
	// calls it through an interface or a function value at several. When
	// the tag is declared by a function that is no step (Decl is not the
	// last step), the last step has its entry too: the calls that lead to
	// that function.
	Calls [][]source.Pos

	// Decl is the function whose cant list has the tag: the last step,
	// or a function of a package with //vare:nostep below it.
	Decl *Node

	// Tag is the tag that ends the route.
	Tag string

	// Fails are the statements "fail Tag(...)" of Decl with the tag, in
	// the order of the source. A tag that the function only passes on
	// from elsewhere is in no route of it as its own, so Fails is empty
	// only for a function without a body that says where it fails.
	Fails []source.Pos
}

// String returns the route as Routes writes it: the names of the steps,
// joined by "->", a dot and the tag.
func (r *Route) String() string {
	names := make([]string, len(r.Steps))
	for i, n := range r.Steps {
		names[i] = n.Name
	}
	return strings.Join(names, "->") + "." + r.Tag
}

// FailSites returns the places where the function fails with its own tag,
// in the order of the source.
func (n *Node) FailSites(tag string) []source.Pos {
	var out []source.Pos
	for _, f := range n.fails {
		if f.tag == tag {
			out = append(out, f.pos)
		}
	}
	return out
}

// EachRoute calls visit with every route from the function root to a tag
// that it can fail with, in the order of Routes, and returns how the
// search ended. It follows what Routes follows (the same calls, the same
// functions behind an interface and a function value, the same calls
// that a resume block leaves out, the same bound) and gives each route
// as a Route, by its functions and not by its names: two routes that
// Routes writes alike, through two functions of one name in two
// packages, are two routes here. A route that the search reaches by
// more than one way (a function called by its name and through an
// interface, two functions with no step between the same two steps) is
// given once for each way, with the places of that way: the caller merges
// them. The limit counts routes by their functions, as Routes counts
// them by their texts. The Route and its slices belong to EachRoute and
// are changed after visit returns.
func (g *Graph) EachRoute(root *Node, limit int, visit func(*Route)) End {
	s := &eachSearch{g: g, limit: limit, seen: map[string]bool{}, budget: searchBudget(limit), visit: visit}
	s.step(root, nil, nil, nil)
	return s.end
}

// eachSearch is the state of EachRoute.
type eachSearch struct {
	g      *Graph
	limit  int
	seen   map[string]bool // the routes given, by their functions
	budget int             // the steps of the search, each one a call of step
	end    End
	visit  func(*Route)
	r      Route
}

// step goes into the function n: path is the functions on the way from
// the root, steps those of them that are steps, and calls the places of
// the calls out of each of the steps but the last; at is the places of
// the call that leads to n from the last step.
func (s *eachSearch) step(n *Node, path, steps []*Node, calls [][]source.Pos, at ...source.Pos) {
	if s.end != Complete {
		return
	}
	if s.budget--; s.budget < 0 {
		s.end = TooLong
		return
	}
	for _, on := range path {
		if on == n {
			return
		}
	}
	path = append(path[:len(path):len(path)], n)
	if !n.Through {
		if len(steps) > 0 {
			calls = append(calls[:len(calls):len(calls)], at)
		}
		steps = append(steps[:len(steps):len(steps)], n)
	}
	for _, tag := range n.Tags {
		key := s.key(steps, n, tag)
		if !s.seen[key] {
			if len(s.seen) == s.limit {
				s.end = TooMany
				return
			}
			s.seen[key] = true
		}
		s.r = Route{Steps: steps, Calls: calls, Decl: n, Tag: tag, Fails: n.FailSites(tag)}
		if n.Through && len(steps) > 0 {
			s.r.Calls = append(calls[:len(calls):len(calls)], at)
		}
		s.visit(&s.r)
	}
	for _, p := range n.passes {
		if p.resumed {
			continue // its route starts at the place, not here
		}
		// The places of the call: those of this pass when n is a step,
		// those of the call into n when it is no step.
		sites := p.sites
		if n.Through {
			sites = at
		}
		if p.to != nil {
			s.step(p.to, path, steps, calls, sites...)
			continue
		}
		for _, b := range s.g.behind(p) {
			s.step(b, path, steps, calls, sites...)
		}
	}
}

// key returns the identity of a route: its steps, the function that
// declares the tag, and the tag.
func (s *eachSearch) key(steps []*Node, decl *Node, tag string) string {
	var b strings.Builder
	for _, n := range steps {
		b.WriteString(n.Pkg)
		b.WriteByte(0)
		b.WriteString(n.Name)
		b.WriteByte(1)
	}
	b.WriteString(decl.Pkg)
	b.WriteByte(0)
	b.WriteString(decl.Name)
	b.WriteByte(2)
	b.WriteString(tag)
	return b.String()
}
