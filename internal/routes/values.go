package routes

import (
	"strconv"
	"strings"

	"github.com/rm4n0s/varemara/internal/types"
)

// A funcSet is the functions that are used as a value of one function type
// somewhere in the program: what a call of a value of that type may run. A
// program has thousands of calls and of values of a type such as func(int)
// int, so that an edge from each call to each value is what a large program
// cannot pay for: the caller has the set, and the set has the functions.
type funcSet struct {
	sig     *types.Signature
	has     map[*Node]bool
	list    []*Node // in the order in which they were met
	through []*Node // those of them that are no steps (Node.Through)
}

func (s *funcSet) add(n *Node) {
	if s.has[n] {
		return
	}
	s.has[n] = true
	s.list = append(s.list, n)
	if n.Through {
		s.through = append(s.through, n)
	}
}

// valuesOf returns the set of the functions that are values of the type sig,
// which it makes when it is new. It is filled while the graph is built, so
// only a finished graph has all of them.
func (g *Graph) valuesOf(sig *types.Signature) *funcSet {
	key := shape(sig)
	for _, s := range g.values[key] {
		if types.Identical(s.sig, sig) {
			return s
		}
	}
	s := &funcSet{sig: sig, has: map[*Node]bool{}}
	g.values[key] = append(g.values[key], s)
	return s
}

// valuesOfType is valuesOf for the type of a use, or nil when that is no
// function type.
func (g *Graph) valuesOfType(t types.Type) *funcSet {
	if t == nil {
		return nil
	}
	sig, ok := t.Underlying().(*types.Signature)
	if !ok {
		return nil
	}
	return g.valuesOf(sig)
}

// shape writes what is easy to see of a function type: two types that are
// identical have the same shape, and most others have another one.
func shape(sig *types.Signature) string {
	var b strings.Builder
	b.WriteString(strconv.FormatBool(sig.Cant()))
	for _, vars := range []*types.Tuple{sig.Params(), sig.Results()} {
		b.WriteByte('(')
		for i := 0; i < vars.Len(); i++ {
			t := vars.At(i).Type()
			for {
				p, ok := t.(*types.Pointer)
				if !ok {
					break
				}
				b.WriteByte('*')
				t = p.Elem()
			}
			switch t := t.(type) {
			case *types.Basic:
				b.WriteString(strconv.Itoa(int(t.Kind())))
			case *types.Named:
				b.WriteString(t.Obj().Name())
			}
			b.WriteByte(',')
		}
	}
	return b.String()
}

// reads notes that n calls a value of the type of the set s: every function
// of s may stand directly below n in a route.
func (n *Node) reads(s *funcSet) bool {
	for _, x := range n.sets {
		if x == s {
			return false
		}
	}
	n.sets = append(n.sets, s)
	return true
}

// through returns the functions without a step that n calls.
func (n *Node) through() []*Node {
	var out []*Node
	for t := range n.calls {
		if t.Through {
			out = append(out, t)
		}
	}
	for _, s := range n.sets {
		out = append(out, s.through...)
	}
	return out
}
