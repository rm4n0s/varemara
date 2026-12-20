package routes

import (
	"sort"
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

	// Kinds has, for each place of Calls, how the call goes there: by
	// the name of the function, through an interface, a function value,
	// and so on. A route with a kind other than EdgeCall and
	// EdgeLiteral is a candidate of the graph (SPEC §28.1): a call
	// through an interface or a value may run another function.
	Kinds [][]EdgeKind

	// Decl is the function whose cant list has the tag: the last step,
	// or a function of a package with //vare:nostep below it.
	Decl *Node

	// Tag is the tag that ends the route; empty for a route that Walk
	// gives to Recursion or Unresolved.
	Tag string

	// Callee is, for a route that Walk gives to Unresolved, the method
	// of the interface ("Reader.Read") or the type of the function
	// value that the last call calls, which nothing stands behind.
	Callee string

	// Fails are the statements "fail Tag(...)" of Decl with the tag, in
	// the order of the source. A tag that the function only passes on
	// from elsewhere is in no route of it as its own, so Fails is empty
	// only for a function without a body that says where it fails. For
	// a route of outcomes (EachGrowsRoute) they are the statements
	// "grow Tag(...)".
	Fails []source.Pos
}

// An EdgeKind says how a function stands below another in a route.
type EdgeKind int

// The kinds of an edge.
const (
	// EdgeCall is a call of the function by its name.
	EdgeCall EdgeKind = iota
	// EdgeLiteral is a function literal in the body.
	EdgeLiteral
	// EdgeValue is a function used as a value, or a call of a function
	// value: every function of its type that is a value somewhere.
	EdgeValue
	// EdgeInterface is a call of a method of an interface: every method
	// that can stand behind it.
	EdgeInterface
	// EdgeThrough is a call of a function of a package with
	// //vare:nostep, below which the function stands.
	EdgeThrough
	// EdgeResume is a call in a resume block: it stands below every
	// function that keeps a place (SPEC §8.4).
	EdgeResume
)

// edgeNames are the names of the kinds of an edge.
var edgeNames = [...]string{"call", "literal", "value", "interface", "through", "resume"}

// String returns the name of the kind: "interface".
func (k EdgeKind) String() string {
	if k < EdgeCall || k > EdgeResume {
		return "unknown"
	}
	return edgeNames[k]
}

// An edgeSite is a place of an edge in the body of a function.
type edgeSite struct {
	pos  source.Pos
	kind EdgeKind
}

// addAt notes places of the edge from n to b, each once, and reports
// whether one was new.
func (n *Node) addAt(b *Node, sites ...edgeSite) bool {
	if n.at == nil {
		n.at = map[*Node][]edgeSite{}
	}
	added := false
	for _, e := range sites {
		if !hasEdgeSite(n.at[b], e) {
			n.at[b] = append(n.at[b], e)
			added = true
		}
	}
	return added
}

// addSetAt notes places of the calls of the function values of s, each
// once, and reports whether one was new.
func (n *Node) addSetAt(s *funcSet, sites ...edgeSite) bool {
	if n.setAt == nil {
		n.setAt = map[*funcSet][]edgeSite{}
	}
	added := false
	for _, e := range sites {
		if !hasEdgeSite(n.setAt[s], e) {
			n.setAt[s] = append(n.setAt[s], e)
			added = true
		}
	}
	return added
}

// hasEdgeSite reports whether list has a place at the position of e: a
// place has the kind that it was first noted with, the one of the call
// in the body, and not those of the ways that reach it again.
func hasEdgeSite(list []edgeSite, e edgeSite) bool {
	for _, x := range list {
		if x.pos == e.pos {
			return true
		}
	}
	return false
}

// sitesTo returns the places of the edges from n to b, by its name and
// through the function values that n calls, in the order of the source;
// with a kind other than EdgeCall, every place has that kind.
func (n *Node) sitesTo(b *Node, kind EdgeKind) []edgeSite {
	out := append([]edgeSite(nil), n.at[b]...)
	for _, s := range n.sets {
		if s.has[b] {
			for _, e := range n.setAt[s] {
				if !hasEdgeSite(out, e) {
					out = append(out, e)
				}
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].pos < out[j].pos })
	if kind != EdgeCall {
		out = kindOf(out, kind)
	}
	return out
}

// kindOf returns the places with the kind given, each once.
func kindOf(sites []edgeSite, kind EdgeKind) []edgeSite {
	var out []edgeSite
	for _, e := range sites {
		e.kind = kind
		if !hasEdgeSite(out, e) {
			out = append(out, e)
		}
	}
	return out
}

// lend notes that the function with no step l declares the outcome tag
// that n lends from it, and reports whether that is new.
func (n *Node) lend(tag string, l *Node) bool {
	if n.lentBy == nil {
		n.lentBy = map[string][]*Node{}
	}
	for _, x := range n.lentBy[tag] {
		if x == l {
			return false
		}
	}
	n.lentBy[tag] = append(n.lentBy[tag], l)
	return true
}

// GrowSites returns the places where the function grows its own outcome,
// in the order of the source.
func (n *Node) GrowSites(tag string) []source.Pos {
	var out []source.Pos
	for _, f := range n.growAt {
		if f.tag == tag {
			out = append(out, f.pos)
		}
	}
	return out
}

// Branched reports whether the function names its step with branch
// (SPEC §8.3): in a route of outcomes its names stand where it would, and
// "grows -routes" writes it in parentheses.
func (n *Node) Branched() bool { return branchNote(n) != "" }

// BranchNames returns the constant names that the function gives its step
// with branch, in the order of the source, and whether it may give any
// other name.
func (n *Node) BranchNames() ([]string, bool) { return n.names, n.anyName }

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
	return g.WalkRoutes(root, &Walk{Limit: limit, Route: visit})
}

// A Walk says what WalkRoutes and WalkGrowsRoutes give, and how far they
// go (SPEC §28.2), and counts what they did.
type Walk struct {
	// Limit is the most routes, by their functions, before the search
	// stops with TooMany; the search also stops with TooLong after a
	// number of steps that is a multiple of it (searchBudget).
	Limit int

	// Route is called with every route, as EachRoute calls visit.
	Route func(*Route)

	// Recursion, when it is not nil, is called for every call that leads
	// back into a function on the way from the root, where the search
	// does not go on: Steps end at the function that makes the call (the
	// steps so far), the last entry of Calls has its places, and Decl is
	// the function that it calls again. Tag is empty. The repeated
	// depths of a recursion are no routes of the inventory (§28.2). It
	// is called once for each such call (the function that makes it, the
	// one that it calls again and its first place), with the way on which
	// the search met it first: a search through a dense graph meets one
	// call back on many ways.
	Recursion func(*Route)

	// Unresolved, when it is not nil, is called for every call through
	// an interface with no method behind it, or of a function value of a
	// type that no function is a value of: Steps end at the function that
	// makes it, the last entry of Calls has its places, Decl is that
	// function and Callee says what is called. For the routes of errors
	// it is a call whose error is passed on; for those of outcomes, any
	// call of a function that is a step. It is called once for each such
	// call, as Recursion is.
	Unresolved func(*Route)

	// Open, when it is not nil, ends a route at a call that several
	// functions may stand behind (SPEC §28.9): a method of an interface
	// that several types have, or a function value when the declaration
	// that calls it names no function of its type. Open is called for it
	// when one of the functions behind it can fail (for the routes of
	// outcomes: leads to an outcome), and the search does not go into
	// them: Steps end at the function that makes the call, the last entry
	// of Calls has its places, Decl is that function and Callee says what
	// is called. It is a route: it counts for Limit, and is given once
	// for each place. When Open is nil the search goes into every function
	// behind the call, as Routes does.
	Open func(*Route)

	// Steps counts the steps that the search took: the calls of its
	// step, each a function entered on a way from the root.
	Steps int
}

// WalkRoutes is EachRoute with the walk w: it gives the routes to
// w.Route, the recursions to w.Recursion and the unresolved calls to
// w.Unresolved, and counts its steps in w.Steps.
func (g *Graph) WalkRoutes(root *Node, w *Walk) End {
	s := &eachSearch{g: g, limit: w.Limit, seen: map[string]bool{}, budget: searchBudget(w.Limit), walk: w, reported: map[reportKey]bool{}}
	s.step(root, nil, nil, nil, nil, EdgeCall)
	return s.end
}

// A reportKey is a call that a walk reports once: the function that
// makes it (for a recursion, the last function on the way), the function
// that it calls again or the pass that nothing stands behind, and its
// first place.
type reportKey struct {
	from *Node
	to   *Node
	p    *pass
	at   source.Pos
}

// once reports whether the call of the key is met for the first time,
// and notes it.
func (s *eachSearch) once(k reportKey) bool {
	if s.reported[k] {
		return false
	}
	s.reported[k] = true
	return true
}

// first returns the first of the places, or no position.
func first(at []source.Pos) source.Pos {
	if len(at) == 0 {
		return source.NoPos
	}
	return at[0]
}

// eachSearch is the state of EachRoute.
type eachSearch struct {
	g      *Graph
	limit  int
	seen   map[string]bool // the routes given, by their functions
	budget int             // the steps of the search, each one a call of step
	end    End
	walk   *Walk
	r      Route

	reported map[reportKey]bool // the recursions and the unresolved calls that the walk was given
}

// report gives the walk a route that is a recursion or an unresolved
// call: the steps so far, with the places of one more call.
func (s *eachSearch) report(to func(*Route), steps []*Node, calls [][]source.Pos, kinds [][]EdgeKind, at []source.Pos, kind EdgeKind, decl *Node, callee string) {
	if to == nil || len(steps) == 0 {
		return
	}
	s.r = Route{
		Steps:  steps,
		Calls:  append(calls[:len(calls):len(calls)], at),
		Kinds:  append(kinds[:len(kinds):len(kinds)], kindsOf(kind, len(at))),
		Decl:   decl,
		Callee: callee,
	}
	to(&s.r)
}

// step goes into the function n: path is the functions on the way from
// the root, steps those of them that are steps, and calls the places of
// the calls out of each of the steps but the last; at is the places of
// the call that leads to n from the last step.
func (s *eachSearch) step(n *Node, path, steps []*Node, calls [][]source.Pos, kinds [][]EdgeKind, kind EdgeKind, at ...source.Pos) {
	if s.end != Complete {
		return
	}
	if s.budget--; s.budget < 0 {
		s.end = TooLong
		return
	}
	s.walk.Steps++
	for _, on := range path {
		if on == n {
			if s.walk.Recursion != nil && s.once(reportKey{from: path[len(path)-1], to: n, at: first(at)}) {
				s.report(s.walk.Recursion, steps, calls, kinds, at, kind, n, "")
			}
			return
		}
	}
	path = append(path[:len(path):len(path)], n)
	if !n.Through {
		if len(steps) > 0 {
			calls = append(calls[:len(calls):len(calls)], at)
			kinds = append(kinds[:len(kinds):len(kinds)], kindsOf(kind, len(at)))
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
		s.r = Route{Steps: steps, Calls: calls, Kinds: kinds, Decl: n, Tag: tag, Fails: n.FailSites(tag)}
		if n.Through && len(steps) > 0 {
			s.r.Calls = append(calls[:len(calls):len(calls)], at)
			s.r.Kinds = append(kinds[:len(kinds):len(kinds)], kindsOf(kind, len(at)))
		}
		s.walk.Route(&s.r)
	}
	for _, p := range n.passes {
		if p.resumed {
			continue // its route starts at the place, not here
		}
		// The places of the call: those of this pass when n is a step,
		// those of the call into n when it is no step.
		sites, k := p.sites, p.kind()
		if n.Through {
			sites, k = at, kind
		}
		if p.to != nil {
			s.step(p.to, path, steps, calls, kinds, k, sites...)
			continue
		}
		if s.g.unresolvedPass(p) {
			// Nothing stands behind the call: the route stops at it. Its
			// places are those of the pass when n is a step, and the
			// call that leads into n when n is no step.
			if s.walk.Unresolved != nil && s.once(reportKey{from: n, p: p, at: first(sites)}) {
				s.report(s.walk.Unresolved, steps, calls, kinds, sites, k, n, p.name)
			}
			continue
		}
		behind := s.g.behind(p)
		if s.walk.Open != nil {
			from := n
			if n.Through && len(steps) > 0 {
				from = steps[len(steps)-1]
			}
			var open bool
			if open, behind = s.g.openPass(from, p); open {
				if !s.noteOpen(steps, from, p.name) {
					return
				}
				s.report(s.walk.Open, steps, calls, kinds, sites, k, from, p.name)
			}
		}
		for _, b := range behind {
			s.step(b, path, steps, calls, kinds, k, sites...)
		}
	}
}

// noteOpen counts the route that ends at the open call of callee in from,
// and reports whether the search goes on.
func (s *eachSearch) noteOpen(steps []*Node, from *Node, callee string) bool {
	key := s.key(steps, from, "* "+callee)
	if !s.seen[key] {
		if len(s.seen) == s.limit {
			s.end = TooMany
			return false
		}
		s.seen[key] = true
	}
	return true
}

// An unresolvedCall is a call of a body that nothing stands behind.
type unresolvedCall struct {
	at     edgeSite
	callee string // "Reader.Read", or the type of the function value
}

// noteUnresolved notes a call of n that nothing stands behind, once.
func (n *Node) noteUnresolved(at edgeSite, callee string) {
	for _, u := range n.unresolved {
		if u.at.pos == at.pos {
			return
		}
	}
	n.unresolved = append(n.unresolved, unresolvedCall{at, callee})
}

// unresolvedPass reports whether nothing can stand behind the call of
// the pass: a method of an interface that no type of the program has, or
// a function value of a type that no function is a value of. (A method
// that cannot fail, behind a method that can, is a method behind it: the
// call is resolved, and passes nothing on from it.)
func (g *Graph) unresolvedPass(p *pass) bool {
	switch {
	case p.iface != nil:
		return len(g.implementers(p.iface, p.name[strings.LastIndex(p.name, ".")+1:])) == 0
	case p.sig != nil:
		return len(g.valuesOf(p.sig).list) == 0
	}
	return false
}

// kind returns how the call of the pass goes to its function.
func (p *pass) kind() EdgeKind {
	switch {
	case p.iface != nil:
		return EdgeInterface
	case p.sig != nil:
		return EdgeValue
	}
	return EdgeCall
}

// kindsOf returns n times the kind.
func kindsOf(kind EdgeKind, n int) []EdgeKind {
	out := make([]EdgeKind, n)
	for i := range out {
		out[i] = kind
	}
	return out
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

// EachGrowsRoute calls visit with every route from the function root to
// an outcome that grows below it, in the order of GrowsRoutes, and
// returns how the search ended (SPEC §28.1, step 60.3). It follows what
// GrowsRoutes follows (every edge of the call graph that leads to an
// outcome: calls whose errors are handled too, interfaces, function
// values, functions with no step, resume blocks) and gives each route by
// its functions, with the places of the edges out of each step and their
// kinds, the function that declares the outcome and its grow statements.
// An outcome that a function with no step declares, which its callers
// lend (SPEC §12.3), has that function as Decl, and the last step has the
// places of its calls that lead there; two functions with no step that
// declare one tag give two routes. A function that names its step with
// branch is a step as any other: Branched says so. The limit counts
// routes by their functions. The Route and its slices belong to
// EachGrowsRoute and are changed after visit returns.
func (g *Graph) EachGrowsRoute(root *Node, limit int, visit func(*Route)) End {
	return g.WalkGrowsRoutes(root, &Walk{Limit: limit, Route: visit})
}

// WalkGrowsRoutes is EachGrowsRoute with the walk w, as WalkRoutes is
// EachRoute.
func (g *Graph) WalkGrowsRoutes(root *Node, w *Walk) End {
	s := &growsSearch{eachSearch: eachSearch{g: g, limit: w.Limit, seen: map[string]bool{}, budget: searchBudget(w.Limit), walk: w, reported: map[reportKey]bool{}}}
	s.reach, s.index = g.growth()
	s.step(root, nil, nil, nil, nil)
	return s.end
}

// growsSearch is the state of EachGrowsRoute.
type growsSearch struct {
	eachSearch
	reach map[*Node]bool
	index map[*Node]int
}

// step goes into the function n, a step: path is the steps on the way
// from the root, calls and kinds the places of the edges out of each of
// them but the last, and at the places of the edge that leads to n.
func (s *growsSearch) step(n *Node, path []*Node, calls [][]source.Pos, kinds [][]EdgeKind, at []edgeSite) {
	if s.end != Complete {
		return
	}
	if s.budget--; s.budget < 0 {
		s.end = TooLong
		return
	}
	s.walk.Steps++
	for _, on := range path {
		if on == n {
			var pos source.Pos
			if len(at) > 0 {
				pos = at[0].pos
			}
			if s.walk.Recursion != nil && s.once(reportKey{from: path[len(path)-1], to: n, at: pos}) {
				c, k := s.edge(calls, kinds, at)
				s.r = Route{Steps: path, Calls: c, Kinds: k, Decl: n}
				s.walk.Recursion(&s.r)
			}
			return
		}
	}
	if len(path) > 0 {
		calls, kinds = s.edge(calls, kinds, at)
	}
	path = append(path[:len(path):len(path)], n)
	for _, tag := range n.outcomes() {
		var decls []*Node
		if hasString(n.Grows, tag) {
			decls = append(decls, n)
		}
		lenders := append([]*Node(nil), n.lentBy[tag]...)
		sort.Slice(lenders, func(i, j int) bool { return s.index[lenders[i]] < s.index[lenders[j]] })
		decls = append(decls, lenders...)
		for _, d := range decls {
			key := s.key(path, d, tag)
			if !s.seen[key] {
				if len(s.seen) == s.limit {
					s.end = TooMany
					return
				}
				s.seen[key] = true
			}
			s.r = Route{Steps: path, Calls: calls, Kinds: kinds, Decl: d, Tag: tag, Fails: d.GrowSites(tag)}
			if d != n {
				s.r.Calls, s.r.Kinds = s.edge(calls, kinds, s.lentAt(n, d, tag))
			}
			s.walk.Route(&s.r)
		}
	}
	if s.walk.Unresolved != nil && s.once(reportKey{from: n}) {
		for _, u := range n.unresolved {
			c, k := s.edge(calls, kinds, []edgeSite{u.at})
			s.r = Route{Steps: path, Calls: c, Kinds: k, Decl: n, Callee: u.callee}
			s.walk.Unresolved(&s.r)
		}
	}
	below := s.g.grown(n, s.reach, s.index)
	if s.walk.Open != nil {
		var opens []openCall
		below, opens = s.g.sureBelow(n, below, s.reach)
		for _, o := range opens {
			if !s.noteOpen(path, n, o.callee()) {
				return
			}
			c, k := s.edge(calls, kinds, []edgeSite{o.at})
			s.r = Route{Steps: path, Calls: c, Kinds: k, Decl: n, Callee: o.callee()}
			s.walk.Open(&s.r)
		}
	}
	for _, b := range below {
		s.step(b, path, calls, kinds, n.sitesTo(b, EdgeCall))
	}
}

// edge returns calls and kinds with the places of one more edge.
func (s *growsSearch) edge(calls [][]source.Pos, kinds [][]EdgeKind, at []edgeSite) ([][]source.Pos, [][]EdgeKind) {
	pos := make([]source.Pos, len(at))
	kind := make([]EdgeKind, len(at))
	for i, e := range at {
		pos[i], kind[i] = e.pos, e.kind
	}
	return append(calls[:len(calls):len(calls)], pos), append(kinds[:len(kinds):len(kinds)], kind)
}

// lentAt returns the places in n of the calls of functions with no step
// that lead to the function d, which declares the outcome tag: the calls
// of d itself, or of a function with no step that lends it from d, with
// the kinds of those calls (a call of thread.Start by its name is a
// call).
func (s *growsSearch) lentAt(n, d *Node, tag string) []edgeSite {
	var out []edgeSite
	for _, t := range n.through() {
		leads := t == d
		for _, l := range t.lentBy[tag] {
			leads = leads || l == d
		}
		if !leads {
			continue
		}
		for _, e := range n.sitesTo(t, EdgeCall) {
			if !hasEdgeSite(out, e) {
				out = append(out, e)
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].pos < out[j].pos })
	return out
}
