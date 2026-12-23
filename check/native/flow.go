package native

import (
	"slices"

	"github.com/rm4n0s/varemara/check/lowered"
	"github.com/rm4n0s/varemara/check/x86"
)

// graph makes the nodes of a function, and returns the first one.
func graph(f *lowered.Function) *node {
	g := &grapher{labels: map[string]*node{}}
	first := g.list(f.Body, &node{kind: endNode})
	first = follow(first)
	for _, n := range g.nodes {
		if n.next != nil {
			n.next = follow(n.next)
		}
		if n.other != nil {
			n.other = follow(n.other)
		}
	}
	return first
}

type grapher struct {
	labels map[string]*node // where a break of the label goes on; none stands around itself (CheckTypes)
	nodes  []*node
}

func (g *grapher) node(n node) *node {
	g.nodes = append(g.nodes, &n)
	return &n
}

// list makes the nodes of statements that go on to the node next.
func (g *grapher) list(list []*lowered.Stmt, next *node) *node {
	for i := len(list) - 1; i >= 0; i-- {
		next = g.statement(list[i], next)
	}
	return next
}

func (g *grapher) statement(s *lowered.Stmt, next *node) *node {
	switch s.Op {
	case lowered.If:
		return g.node(node{kind: branchNode, s: s, next: g.list(s.Body, next), other: g.list(s.Else, next)})
	case lowered.Block, lowered.Loop:
		g.labels[s.Word] = next
		if s.Op == lowered.Block {
			return g.list(s.Body, next)
		}
		first := g.node(node{kind: gotoNode, s: s})
		first.next = g.list(s.Body, first)
		return first
	case lowered.Break:
		return g.labels[s.Word]
	case lowered.Return:
		return g.node(node{kind: returnNode, s: s})
	case lowered.Panic:
		return g.node(node{kind: panicNode, s: s})
	case lowered.Assign:
		if s.Place.Type.Size() == 0 {
			return next // it stores nothing, and has no code
		}
	}
	return g.node(node{kind: doNode, s: s, next: next})
}

// follow goes over the nodes that only go on to another one. Those that come to
// one of themselves again are a loop that does nothing, or lead into one.
func follow(n *node) *node {
	seen := map[*node]bool{}
	for n.kind == gotoNode {
		if seen[n] {
			return &node{kind: spinNode, s: n.s}
		}
		seen[n] = true
		n = n.next
	}
	return n
}

// branch is a jump on a condition: the one of an `if`, the one back to the start
// of an atomic `and` or `or`, or one inside the code of an operation.
func (r *run) branch() {
	p, t := r.p, r.c.t
	c := p.s.Condition(r.inst.Cond)
	to := uint64(r.inst.Args[0].Imm)
	s := r.stage()
	if s.kind == atomicStage && s.at != 0 {
		r.again(s, c, to)
		return
	}
	if s.kind == branchStage && len(p.choices) == 0 {
		isFalse := t.Compare(x86.Same, s.value, t.Num(0))
		if s.value.Bits == 1 && (c == s.value || c == t.Xor(s.value, t.Num(1))) {
			// The jump asks what the statement asks, and not the truth value that
			// was made of it: the code of `notnil`.
			if isFalse = c; c == s.value {
				isFalse = t.Xor(c, t.Num(1))
			}
		}
		if c == isFalse || c == t.Xor(isFalse, t.Num(1)) {
			taken, straight := *p, *p
			r.jump(&taken, to)
			straight.pc++
			r.settled()
			r.done()
			if c == isFalse {
				taken, straight = straight, taken
			}
			r.c.push(r.n.next, taken.pc)
			r.c.push(r.n.other, straight.pc)
			return
		}
		r.other = "jumps on " + r.text(c) + ", and the lowered form asks " + r.text(s.value)
		r.otherAt = r.inst
	}
	taken := &path{s: p.s, choices: append(slices.Clone(p.choices), choice{c, true}), kept: slices.Clone(p.kept)}
	r.jump(taken, to)
	p.choices = append(slices.Clone(p.choices), choice{c, false})
	p.pc++
	r.paths = append(r.paths, taken)
}

// pick takes the path that is furthest behind. Those that stand at one place
// become one, the ones that parted last first.
func (r *run) pick() bool {
	first := slices.MinFunc(r.paths, func(p, q *path) int { return p.pc - q.pc }).pc
	var here []*path
	r.paths = slices.DeleteFunc(r.paths, func(p *path) bool {
		if p.pc == first {
			here = append(here, p)
		}
		return p.pc == first
	})
	for len(here) > 1 {
		slices.SortFunc(here, func(p, q *path) int { return len(q.choices) - len(p.choices) })
		i := slices.IndexFunc(here[1:], func(q *path) bool { return siblings(here[0], q) })
		if i < 0 {
			r.fail("the ways through a statement come together in another order than they part")
			return false
		}
		p := r.merge(here[0], here[i+1])
		here = append(slices.Delete(here, i+1, i+2)[1:], p)
	}
	r.p = here[0]
	if len(r.p.choices) == 0 {
		r.other = ""
	}
	return true
}

// siblings says whether two paths took the same ways up to the last choice, and
// went different ways there.
func siblings(p, q *path) bool {
	n := len(p.choices)
	if n == 0 || n != len(q.choices) || !slices.Equal(p.choices[:n-1], q.choices[:n-1]) {
		return false
	}
	a, b := p.choices[n-1], q.choices[n-1]
	return a.c == b.c && a.taken != b.taken
}

func (r *run) merge(p, q *path) *path {
	last := p.choices[len(p.choices)-1]
	if !last.taken {
		p, q = q, p
	}
	t := r.c.t
	out := &path{pc: p.pc, choices: slices.Clone(p.choices[:len(p.choices)-1]), s: p.s}
	for i := range out.s.Regs {
		out.s.Regs[i] = t.Choose(last.c, p.s.Regs[i], q.s.Regs[i])
		out.s.Float[i] = t.Choose(last.c, p.s.Float[i], q.s.Float[i])
	}
	for i := range out.s.Flags {
		out.s.Flags[i] = t.Choose(last.c, p.s.Flags[i], q.s.Flags[i])
	}
	for _, k := range p.kept {
		if slices.Contains(q.kept, k) {
			out.kept = append(out.kept, k)
		}
	}
	return out
}
