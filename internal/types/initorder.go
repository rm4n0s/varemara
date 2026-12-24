package types

import (
	"container/heap"
	"sort"
	"strings"
)

// initOrder works out the order in which the package-level variables are
// initialized: a variable after everything its initial value uses, and
// otherwise in the order of the source (Go's rule). A variable that needs
// itself is a cycle, which is reported.
func (check *Checker) initOrder() {
	order := map[Object]int{}
	for i, obj := range check.objList {
		order[obj] = i
	}

	pq := nodeQueue(check.dependencyGraph(order))
	heap.Init(&pq)

	emitted := map[*declInfo]bool{}
	for len(pq) > 0 {
		n := heap.Pop(&pq).(*graphNode)

		// A node that still depends on others is in a cycle, or depends
		// on one. Only an object of the cycle itself reports it; the cycle
		// is broken below, so that it is reported once.
		if n.ndeps > 0 {
			if cycle := check.findPath(n.obj, n.obj, map[Object]bool{}, order); cycle != nil {
				check.reportCycle(cycle)
			}
		}

		for p := range n.pred {
			p.ndeps--
			if p.index >= 0 { // not n itself, which uses itself
				heap.Fix(&pq, p.index)
			}
		}

		v, _ := n.obj.(*Var)
		if v == nil {
			continue
		}
		info := check.objMap[v]
		if info.init == nil {
			continue
		}
		// "var a, b = f()" has a node for each variable and one value.
		if emitted[info] {
			continue
		}
		emitted[info] = true
		lhs := info.lhs
		if lhs == nil {
			lhs = []*Var{v}
		}
		check.info.InitOrder = append(check.info.InitOrder, &Initializer{Lhs: lhs, Rhs: info.init})
	}
}

// findPath returns a path of dependencies from the object from to the
// object to, or nil. The dependencies of an object are tried in the order
// of the source, so that the path is always the same.
func (check *Checker) findPath(from, to Object, seen map[Object]bool, order map[Object]int) []Object {
	if seen[from] {
		return nil
	}
	seen[from] = true

	for _, d := range sortedDeps(check.objMap[from].deps, order) {
		if d == to {
			return []Object{d}
		}
		if p := check.findPath(d, to, seen, order); p != nil {
			return append(p, d)
		}
	}
	return nil
}

func sortedDeps(deps map[Object]bool, order map[Object]int) []Object {
	list := make([]Object, 0, len(deps))
	for d := range deps {
		list = append(list, d)
	}
	sort.Slice(list, func(i, j int) bool { return order[list[i]] < order[list[j]] })
	return list
}

// reportCycle reports an initialization cycle. cycle is the path that
// findPath returned: it ends where it starts, in reverse order.
func (check *Checker) reportCycle(cycle []Object) {
	obj := cycle[0]
	if len(cycle) == 1 {
		check.errorf(obj.Pos(), "initialization cycle: %s refers to itself", obj.Name())
		return
	}
	var refs []string
	from := obj
	for i := len(cycle) - 1; i >= 0; i-- {
		refs = append(refs, from.Name()+" refers to "+cycle[i].Name())
		from = cycle[i]
	}
	check.errorf(obj.Pos(), "initialization cycle for %s: %s", obj.Name(), strings.Join(refs, ", "))
}

// A graphNode is an object of the dependency graph with the objects that
// depend on it (pred) and those it depends on (succ).
type graphNode struct {
	obj        Object
	pred, succ map[*graphNode]bool
	index      int // in the queue
	ndeps      int // the number of nodes it still depends on
	order      int // its place in the source
}

// dependencyGraph returns the graph of the constants, variables and
// functions of the package, with the functions taken out: what depended on
// a function depends on what the function uses.
func (check *Checker) dependencyGraph(order map[Object]int) []*graphNode {
	nodes := map[Object]*graphNode{}
	for _, obj := range check.objList {
		switch obj.(type) {
		case *Const, *Var, *Func:
			nodes[obj] = &graphNode{obj: obj, pred: map[*graphNode]bool{}, succ: map[*graphNode]bool{}, order: order[obj]}
		}
	}

	for obj, n := range nodes {
		for d := range check.objMap[obj].deps {
			// Only objects that have a node: a type is no dependency.
			if m := nodes[d]; m != nil && m != n {
				n.succ[m] = true
				m.pred[n] = true
			} else if m == n {
				// A direct use of itself.
				n.succ[n] = true
				n.pred[n] = true
			}
		}
	}

	var list, funcs []*graphNode
	for _, n := range nodes {
		if _, ok := n.obj.(*Func); ok {
			funcs = append(funcs, n)
		} else {
			list = append(list, n)
		}
	}
	sort.Slice(list, func(i, j int) bool { return list[i].order < list[j].order })
	sort.Slice(funcs, func(i, j int) bool { return funcs[i].order < funcs[j].order })

	// Take the functions out: connect what uses a function with what the
	// function uses.
	for _, n := range funcs {
		for p := range n.pred {
			if p == n {
				continue
			}
			for s := range n.succ {
				if s == n {
					continue
				}
				p.succ[s] = true
				s.pred[p] = true
			}
			delete(p.succ, n)
		}
		for s := range n.succ {
			delete(s.pred, n)
		}
	}

	for i, n := range list {
		n.index = i
		n.ndeps = len(n.succ)
	}
	return list
}

// A nodeQueue is a priority queue of graph nodes: the constants first, then
// fewest dependencies first, then the order of the source.
type nodeQueue []*graphNode

func (q nodeQueue) Len() int { return len(q) }

func (q nodeQueue) Swap(i, j int) {
	q[i], q[j] = q[j], q[i]
	q[i].index, q[j].index = i, j
}

func (q nodeQueue) Less(i, j int) bool {
	x, y := q[i], q[j]
	// Every constant before what is none (go.dev/issue/66575): a constant
	// has no value to work out, and a variable that waits for one only is
	// as ready as one that waits for nothing.
	_, xConst := x.obj.(*Const)
	_, yConst := y.obj.(*Const)
	if xConst != yConst {
		return xConst
	}
	if x.ndeps != y.ndeps {
		return x.ndeps < y.ndeps
	}
	return x.order < y.order
}

func (q *nodeQueue) Push(any) { panic("types: the queue of the initialization order does not grow") }

func (q *nodeQueue) Pop() any {
	n := len(*q)
	x := (*q)[n-1]
	x.index = -1
	*q = (*q)[:n-1]
	return x
}
