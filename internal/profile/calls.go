package profile

import (
	"strings"

	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/source"
)

// The call graph of the profile (SPEC §22.8, SP-2). It is made of the lowered
// program: every function that the program reaches is in it, those of the
// packages with //vare:nostep too, which the graph of the routes (internal/routes)
// leaves out, and every instance of a generic function is a function of its own.

// A Graph has the calls of a program.
type Graph struct {
	Nodes []*Node // in the order of the functions of the program

	// Handler is the panic handler that runs at the end of the program: the one of
	// the program, or that of the runtime. The call of it in the runtime is no call
	// of the graph: every panic reaches it, and it never comes back, so a cycle
	// through it is none.
	Handler *Node

	of   map[*lower.Func]*Node
	prog *lower.Program
}

// A Node is one function of the program.
type Node struct {
	Func  *lower.Func
	Name  string  // as a diagnostic writes it
	Calls []*Call // in the order of the statements of the function; then the function literals that are written in it
}

// A Call is a place where a function can start another one.
type Call struct {
	At   source.Pos
	Stmt *lower.CallStmt // nil for a function literal, which counts as called by the function that it is written in
	To   []*Node         // the functions that may run: one for a call by name
}

// callHandler is the function of the runtime that calls the panic handler.
const callHandler = lower.RuntimePath + ".callHandler"

// NewGraph returns the call graph of the program:
//
//   - a call by name is a call of that function, also in a defer statement, whose
//     call stands in the lowered form wherever the block ends;
//   - a call of a function value is one of every function of the type of the value
//     that the program has as a value somewhere;
//   - a call of a method of an interface is one of that method of every type that
//     the program puts into the interface;
//   - a function literal counts as called by the function that it is written in.
//
// A thread that a function starts is not called by it: it has a stack of its own.
func NewGraph(p Program) *Graph {
	g := &Graph{of: map[*lower.Func]*Node{}, prog: p.Lowered}
	for _, fn := range p.Lowered.Funcs {
		n := &Node{Func: fn, Name: shownName(fn.Name, p.Packages)}
		g.of[fn] = n
		g.Nodes = append(g.Nodes, n)
	}
	for _, n := range g.Nodes {
		if n.Func.Name == callHandler {
			eachCall(n.Func.Body, func(s *lower.CallStmt) {
				if to := g.Targets(s); len(to) == 1 {
					g.Handler = to[0]
				}
			})
			continue
		}
		eachCall(n.Func.Body, func(s *lower.CallStmt) {
			n.Calls = append(n.Calls, &Call{At: s.At, Stmt: s, To: g.Targets(s)})
		})
	}
	for _, n := range g.Nodes {
		if outer := g.of[n.Func.Outer]; outer != nil {
			outer.Calls = append(outer.Calls, &Call{At: n.Func.Pos, To: []*Node{n}})
		}
	}
	return g
}

// Node returns the node of the function, or nil.
func (g *Graph) Node(fn *lower.Func) *Node { return g.of[fn] }

// Targets returns the functions that the call may run.
func (g *Graph) Targets(s *lower.CallStmt) []*Node {
	if direct, ok := s.Fn.(*lower.FuncAddr); ok {
		if n := g.of[direct.Fn]; n != nil {
			return []*Node{n}
		}
		return nil
	}
	var to []*Node
	for _, fn := range g.prog.Values[s.Through] {
		if n := g.of[fn]; n != nil {
			to = append(to, n)
		}
	}
	return to
}

// eachCall calls f for every call of the statements, in their order.
func eachCall(list []lower.Stmt, f func(*lower.CallStmt)) {
	for _, s := range list {
		switch s := s.(type) {
		case *lower.CallStmt:
			f(s)
		case *lower.If:
			eachCall(s.Then, f)
			eachCall(s.Else, f)
		case *lower.Loop:
			eachCall(s.Body, f)
		case *lower.Block:
			eachCall(s.Stmts, f)
		}
	}
}

// Groups returns the groups of functions that can all reach each other, each
// with more than one function or with one that calls itself: the strongly
// connected components of the graph that have a cycle (the algorithm of Tarjan).
func (g *Graph) Groups() [][]*Node {
	t := &tarjan{index: map[*Node]int{}, low: map[*Node]int{}, on: map[*Node]bool{}}
	for _, n := range g.Nodes {
		if _, seen := t.index[n]; !seen {
			t.visit(n)
		}
	}
	return t.groups
}

type tarjan struct {
	index, low map[*Node]int // the number of a node in the order of the visits, and the lowest that it reaches
	stack      []*Node
	on         map[*Node]bool // the nodes of the stack
	groups     [][]*Node
}

func (t *tarjan) visit(n *Node) {
	at := len(t.index)
	t.index[n], t.low[n] = at, at
	t.stack = append(t.stack, n)
	t.on[n] = true
	itself := false
	for _, c := range n.Calls {
		for _, to := range c.To {
			itself = itself || to == n
			if _, seen := t.index[to]; !seen {
				t.visit(to)
				t.low[n] = min(t.low[n], t.low[to])
			} else if t.on[to] {
				t.low[n] = min(t.low[n], t.index[to])
			}
		}
	}
	if t.low[n] != at {
		return
	}
	from := len(t.stack) - 1
	for t.stack[from] != n {
		from--
	}
	group := append([]*Node(nil), t.stack[from:]...)
	t.stack = t.stack[:from]
	for _, m := range group {
		t.on[m] = false
	}
	if len(group) > 1 || itself {
		t.groups = append(t.groups, group)
	}
}

// cycle returns the shortest way from the node back to itself: the node, what it
// calls, and so on, and the node again. Of several that are as short it is the one
// whose calls come first. It is nil for a node that does not reach itself.
func cycle(n *Node) []*Node {
	from := map[*Node]*Node{}
	queue := []*Node{n}
	for len(queue) > 0 {
		at := queue[0]
		queue = queue[1:]
		for _, c := range at.Calls {
			for _, to := range c.To {
				if to == n {
					way := []*Node{n}
					for ; at != n; at = from[at] {
						way = append([]*Node{at}, way...)
					}
					return append([]*Node{n}, way...)
				}
				if _, seen := from[to]; !seen {
					from[to] = at
					queue = append(queue, to)
				}
			}
		}
	}
	return nil
}

// pathString writes the functions of a way through the graph as a route. The
// functions that the lowering wrote around others, which have their names, are
// left out.
func pathString(way []*Node) string {
	var names []string
	for _, n := range way {
		if !n.Func.Stub {
			names = append(names, n.Name)
		}
	}
	return strings.Join(names, "->")
}

// recursion reports SP-2: a diagnostic for each group of functions that can all
// reach each other, at its first function in the order of the source, one of the
// program if there is one in the group and else one of the library.
func (c *checker) recursion() {
	for _, group := range c.graph.Groups() {
		var first *Node
		for _, n := range group {
			if n.Func.Stub || !c.known(n.Func.Pos) {
				continue
			}
			// A function of the program stands in front of those of the library.
			if first == nil || c.shown(n.Func.Pos) && !c.shown(first.Func.Pos) ||
				c.shown(n.Func.Pos) == c.shown(first.Func.Pos) && c.before(n.Func.Pos, first.Func.Pos) {
				first = n
			}
		}
		if first != nil {
			c.report(first.Func.Pos, "2", "recursion: %s", pathString(cycle(first)))
		}
	}
}
