package native

import (
	"github.com/rm4n0s/varemara/check/lowered"
	"github.com/rm4n0s/varemara/check/x86"
)

// expectAtomic makes the stages of an atomic operation.
func (r *run) expectAtomic(s *lowered.Stmt) {
	m, t := &r.m, r.c.t
	of := s.Args[0].Type.Elem
	size := int(of.Size())
	a := stage{kind: atomicStage, op: s.Word, addr: m.Value(s.Args[0]), size: size}
	if len(s.Args) > 1 {
		a.value = m.Value(s.Args[1])
	}
	if s.Word == "registerstore" {
		a.kind = writeStage // one ordinary instruction
		r.stages = []stage{a}
		return
	}
	a.result = t.Start("what the atomic operation found", 8*size)
	result := a.result
	switch s.Word {
	case "add":
		result = t.Add(result, a.value)
	case "cas":
		a.second = m.Value(s.Args[2])
		result = t.Compare(x86.Same, result, t.Zero(size, a.value))
	}
	r.stages = []stage{a}
	if s.Place != nil {
		r.stages = append(r.stages, r.write(s.Place, result))
	}
}

// atomicLoad is the read of an atomic operation: the operation itself of a load,
// and of `and` and `or` the first guess of what is there.
func (r *run) atomicLoad(s *stage) *x86.Term {
	switch s.op {
	case "load", "registerload":
		if len(r.p.choices) > 0 || len(r.paths) > 0 {
			r.fail("does an atomic operation on a condition that the lowered form does not have")
		}
		r.done()
		return s.result
	case "and", "or":
		if s.guess == nil {
			s.guess = r.c.t.Start("what the first load found", 8*s.size)
			return s.guess
		}
	}
	r.fail("reads memory that the lowered form does not read: %s", r.text(s.addr))
	return r.c.t.Undefined()
}

// combined is what an atomic `and` or `or` stores when it found the value.
func (r *run) combined(s *stage, found *x86.Term) *x86.Term {
	t := r.c.t
	if s.op == "and" {
		return t.Zero(s.size, t.And(found, s.value))
	}
	return t.Zero(s.size, t.Or(found, s.value))
}

// Atomic is part of x86.World.
func (r *run) Atomic(op x86.AtomicOp, addr, value, expected *x86.Term, size int) *x86.Term {
	t := r.c.t
	nothing := t.Undefined()
	s := r.stage()
	if s == nil || s.kind != atomicStage || len(r.p.choices) > 0 || len(r.paths) > 0 {
		r.fail("does an atomic operation where the lowered form does none")
		return nothing
	}
	if at, _ := r.place(addr, int64(size)); at != memory || addr != s.addr || size != s.size {
		r.fail("does an atomic operation on %d bytes at %s, and the lowered form on %d at %s", size, r.text(addr), s.size, r.text(s.addr))
		return nothing
	}
	value = t.Zero(size, value)
	if s.value == nil {
		r.fail("does an atomic operation, and the lowered form does an atomic %s", s.op) // a load has no value
		return nothing
	}
	want, exchange := t.Zero(size, s.value), x86.AtomicSwap
	switch s.op {
	case "add":
		exchange = x86.AtomicAdd
	case "cas":
		exchange, want = x86.AtomicCAS, t.Zero(size, s.second)
		if op == exchange && expected != t.Zero(size, s.value) {
			r.fail("expects %s, and the lowered form %s", r.text(expected), r.text(t.Zero(size, s.value)))
		}
	case "and", "or":
		if s.guess == nil || op != x86.AtomicCAS || expected != s.guess {
			r.fail("exchanges something else than what it read before")
			return nothing
		}
		exchange, want = x86.AtomicCAS, r.combined(s, s.guess)
	}
	if op != exchange || value != want {
		r.fail("does another atomic operation than the lowered form, or with another value: %s in place of %s", r.text(value), r.text(want))
		return nothing
	}
	if s.guess != nil {
		s.at = r.inst.Addr // what comes next is the jump back
	} else {
		r.done()
	}
	return s.result
}

// again is the jump back of an atomic `and` or `or`: when another thread came
// between, the exchange did nothing, and is tried again with what it found. The
// second try is looked at here; every later one is like it.
func (r *run) again(s *stage, c *x86.Term, to uint64) {
	t, p := r.c.t, r.p
	if c != t.Xor(t.Compare(x86.Same, s.result, s.guess), t.Num(1)) {
		r.fail("tries an atomic operation again on another condition than that it failed")
		return
	}
	back := &path{s: p.s, kept: p.kept}
	r.jump(back, to)
	for range 10 {
		if r.why != "" {
			return
		}
		if back.pc >= len(r.c.insts) {
			break
		}
		inst := &r.c.insts[back.pc]
		if inst.Addr == s.at {
			a, b := inst.Args[0], inst.Args[1]
			if back.s.Address(a) != s.addr || t.Zero(s.size, back.s.Regs[x86.RAX]) != s.result ||
				t.Zero(s.size, back.s.Regs[b.Reg]) != r.combined(s, s.result) {
				break
			}
			r.done()
			p.pc++
			return
		}
		if len(inst.Args) != 2 || inst.Args[0].Kind != x86.Register || inst.Args[1].Kind != x86.Register ||
			inst.Op != x86.Mov && inst.Op != x86.And && inst.Op != x86.Or {
			break
		}
		back.s.Step(inst, r)
		back.pc++
	}
	r.fail("tries an atomic operation again in another way than the first time")
}
