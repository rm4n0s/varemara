package routes

import (
	"cmp"
	"slices"
	"strings"

	"github.com/rm4n0s/varemara/internal/types"
)

// An openCall is a call of a body that does not name its function: a
// method of an interface, or a function value. What stands behind it is
// asked for when the graph is finished (Graph.candidates).
type openCall struct {
	at     edgeSite
	iface  *types.Interface // a method of an interface
	method string
	called string   // "Reader.Read" for it
	set    *funcSet // or a function value
	pkg    string   // the package that the call stands in
}

// callee returns what the call calls, as Route.Callee has it.
func (o openCall) callee() string {
	if o.set != nil {
		return types.TypeString(o.set.sig, nil)
	}
	return o.called
}

// addOpen notes the open call of the body of n, once for each place and
// callee, and reports whether it is new.
func (n *Node) addOpen(o openCall) bool {
	for _, x := range n.opens {
		if x.at.pos == o.at.pos && x.set == o.set && x.iface == o.iface && x.method == o.method {
			return false
		}
	}
	n.opens = append(n.opens, o)
	return true
}

// addSure notes that the function b stands below n by a name: n names it,
// or a function with no step that n calls by its name does. It reports
// whether that is new.
func (n *Node) addSure(b *Node) bool {
	if n.sure[b] {
		return false
	}
	if n.sure == nil {
		n.sure = map[*Node]bool{}
	}
	n.sure[b] = true
	return true
}

// liftOpens gives n what the function t with no step, which n calls at
// the places via, has: its open calls stand at those places, and what it
// names is named by n. It reports whether something was new.
func (n *Node) liftOpens(t *Node, via []edgeSite) bool {
	if n == t {
		return false
	}
	changed := false
	for _, o := range t.opens {
		for _, e := range via {
			o.at = e
			changed = n.addOpen(o) || changed
		}
	}
	for b := range t.sure {
		changed = n.addSure(b) || changed
	}
	return changed
}

// declOf returns the name of the declared function that n is, or that the
// function literal n stands in: "Outer" for "Outer.func1" and
// "Outer.func1.func2".
func declOf(n *Node) string {
	name := n.Name
	for from := 0; ; {
		i := strings.Index(name[from:], ".func")
		if i < 0 {
			return name
		}
		i += from
		rest := name[i+len(".func"):]
		digits := len(rest) - len(strings.TrimLeft(rest, "0123456789"))
		if digits > 0 && (digits == len(rest) || rest[digits] == '.') {
			return name[:i]
		}
		from = i + 1
	}
}

// named notes that the declaration that cur stands in names the function
// n as a value of the type of the set s.
func (g *Graph) named(cur, n *Node, s *funcSet) {
	if g.namedIn == nil {
		g.namedIn = map[namedKey][]*Node{}
	}
	k := namedKey{cur.Pkg, declOf(cur), s}
	if !slices.Contains(g.namedIn[k], n) {
		g.namedIn[k] = append(g.namedIn[k], n)
	}
}

// A namedKey is a declaration and a type of functions.
type namedKey struct {
	pkg, decl string
	set       *funcSet
}

// candidates returns the functions that a call that does not name its
// function can run, each once, and whether the source says which they are
// (SPEC §28.9): there is one, or the call is of a function value and the
// declaration that it stands in, that of the step from, names functions of
// that type, which are then the candidates. Otherwise the call is open:
// what it runs is what somebody passed.
func (g *Graph) candidates(from *Node, iface *types.Interface, method string, set *funcSet) ([]*Node, bool) {
	var list []*Node
	if set != nil {
		if named := g.namedIn[namedKey{from.Pkg, declOf(from), set}]; len(named) > 0 {
			return named, true
		}
		list = set.list
	} else {
		for _, n := range g.implementers(iface, method) {
			if !slices.Contains(list, n) {
				list = append(list, n)
			}
		}
	}
	return list, len(list) == 1
}

// openPass reports whether the call of the pass of the step from is open
// and one of the functions behind it can fail; the functions behind it are
// the second result when it is not open.
func (g *Graph) openPass(from *Node, p *pass) (bool, []*Node) {
	var set *funcSet
	method := p.name[strings.LastIndex(p.name, ".")+1:]
	if p.sig != nil {
		set = g.valuesOf(p.sig)
	}
	list, sure := g.candidates(from, p.iface, method, set)
	if sure {
		if p.sig != nil {
			return false, list
		}
		return false, g.behind(p)
	}
	for _, b := range g.behind(p) {
		if len(b.Tags) > 0 || len(b.passes) > 0 {
			return true, nil
		}
	}
	return false, nil
}

// sureBelow returns those of the functions below n, which lead to an
// outcome, that the source says stand there, and the open calls of n behind
// which a function leads to one, in the order of the source.
func (g *Graph) sureBelow(n *Node, below []*Node, reach map[*Node]bool) ([]*Node, []openCall) {
	sure := map[*Node]bool{}
	var opens []openCall
	for _, o := range n.opens {
		list, known := g.candidates(n, o.iface, o.method, o.set)
		if known {
			for _, b := range list {
				sure[b] = true
			}
			continue
		}
		if slices.ContainsFunc(list, func(b *Node) bool { return reach[b] }) {
			opens = append(opens, o)
		}
	}
	slices.SortFunc(opens, func(a, b openCall) int {
		return cmp.Or(cmp.Compare(a.at.pos, b.at.pos), strings.Compare(a.callee(), b.callee()))
	})
	var out []*Node
	for _, b := range below {
		if sure[b] || n.sure[b] {
			out = append(out, b)
		}
	}
	return out, opens
}
