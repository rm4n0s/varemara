package native

import (
	"math"

	"github.com/rm4n0s/varemara/check/lowered"
	"github.com/rm4n0s/varemara/check/x86"
)

// bitsAndRoots is an operation on one value that is no sign and no turning of
// bits.
func (m *meaning) bitsAndRoots(word string, x *x86.Term) *x86.Term {
	t := m.t
	isZero := t.Compare(x86.Same, x, t.Num(0))
	switch word {
	case "sqrt":
		return t.Float(x86.RootF, 8, x, nil)
	case "bitlen":
		return t.Add(t.Choose(isZero, m.num(-1), t.Bit(x86.HighestBit, x)), t.Num(1))
	default: // trailingzeros
		return t.Choose(isZero, t.Num(64), t.Bit(x86.LowestBit, x))
	}
}

// waysOfFloats is ways for floats: a NaN stands in no order, and is not equal to
// anything.
func waysOfFloats(sign string) uint64 {
	switch sign {
	case "==":
		return x86.FloatSame
	case "!=":
		return x86.FloatLess | x86.FloatGreater | x86.FloatUnordered
	case "<":
		return x86.FloatLess
	case "<=":
		return x86.FloatLess | x86.FloatSame
	case ">":
		return x86.FloatGreater
	default:
		return x86.FloatGreater | x86.FloatSame
	}
}

func (m *meaning) compareFloats(of *lowered.Type, sign string, x, y *x86.Term) *x86.Term {
	return m.t.CompareF(int(of.Size()), waysOfFloats(sign), x, y)
}

func (m *meaning) onFloats(of *lowered.Type, sign string, x, y *x86.Term) *x86.Term {
	op := map[string]x86.TermOp{"+": x86.AddF, "-": x86.SubF, "*": x86.MulF, "/": x86.DivF}[sign]
	return m.t.Float(op, int(of.Size()), x, y)
}

func (m *meaning) divide(of *lowered.Type, rest bool, x, y *x86.Term) *x86.Term {
	t := m.t
	if !of.Signed() {
		m.divisions = append(m.divisions, division{x86.Quotient, x, y})
		if rest {
			return t.Divide(x86.Remainder, x, y)
		}
		return t.Divide(x86.Quotient, x, y)
	}
	m.divisions = append(m.divisions, division{x86.SignedQuotient, x, y})
	byMinusOne := t.Compare(x86.Same, y, m.num(-1))
	if rest {
		return t.Choose(byMinusOne, t.Num(0), t.Divide(x86.SignedRemainder, x, y))
	}
	return t.Choose(byMinusOne, t.Neg(x), t.Divide(x86.SignedQuotient, x, y))
}

func (m *meaning) shift(of *lowered.Type, word string, x, n *x86.Term) *x86.Term {
	t := m.t
	below := t.Compare(x86.Below, n, t.Num(64))
	switch word {
	case "<<":
		return t.Shift(x86.ShiftLeft, x, n)
	case "<<?":
		return t.Choose(below, t.Shift(x86.ShiftLeft, x, n), t.Num(0))
	}
	any := word == ">>?"
	switch {
	case of.Signed() && any:
		most := t.Choose(t.Compare(x86.Below, t.Num(63), n), t.Num(63), n)
		return t.Shift(x86.ShiftSign, x, most)
	case of.Signed():
		return t.Shift(x86.ShiftSign, x, n)
	case any:
		return t.Choose(below, t.Shift(x86.ShiftRight, x, n), t.Num(0))
	default:
		return t.Shift(x86.ShiftRight, x, n)
	}
}

// wide is a float as a float64.
func (m *meaning) wide(from *lowered.Type, x *x86.Term) *x86.Term {
	if from.Kind == lowered.Float32 {
		return m.t.Float(x86.WidenF, 8, x, nil)
	}
	return x
}

// convertFloat is convert from a float, or to one.
func (m *meaning) convertFloat(to, from *lowered.Type, x *x86.Term) *x86.Term {
	t := m.t
	switch {
	case to.Kind == from.Kind:
		return x
	case to.Kind == lowered.Float64 && from.Float():
		return m.wide(from, x)
	case to.Float() && from.Float():
		return t.Float(x86.NarrowF, 4, x, nil)
	case from.Float():
		return m.cut(to, m.wide(from, x))
	}
	size := int(to.Size())
	near := t.Float(x86.FromInt, size, x, nil)
	if from.Kind != lowered.Uint64 {
		return near
	}
	half := t.Float(x86.FromInt, size, t.Or(t.Shift(x86.ShiftRight, x, t.Num(1)), t.And(x, t.Num(1))), nil)
	return t.Choose(t.Compare(x86.Less, x, t.Num(0)), t.Float(x86.AddF, size, half, half), near)
}

func (m *meaning) float(f float64) *x86.Term { return m.t.Num(math.Float64bits(f)) }

// cut is a float64 that fits as an integer of the type, without its fraction.
func (m *meaning) cut(to *lowered.Type, x *x86.Term) *x86.Term {
	t := m.t
	low := t.Float(x86.ToInt, 8, x, nil)
	if to.Kind != lowered.Uint64 {
		return low
	}
	half := m.float(1 << 63)
	high := t.Xor(t.Float(x86.ToInt, 8, t.Float(x86.SubF, 8, x, half), nil), t.Num(1<<63))
	return t.Choose(t.CompareF(8, x86.FloatSame|x86.FloatGreater, x, half), high, low)
}

// saturate is the nearest integer of the type, and 0 for a NaN.
func (m *meaning) saturate(to, from *lowered.Type, x *x86.Term) *x86.Term {
	t := m.t
	x = m.wide(from, x)
	bits := 8 * uint(to.Size())
	least, most := uint64(0), uint64(math.MaxUint64)>>(64-bits)
	low, high := 0.0, math.Ldexp(1, int(bits))-1 // for 64 bits this is the power of two itself
	if to.Signed() {
		least, most = -(uint64(1) << (bits - 1)), uint64(1)<<(bits-1)-1
		low, high = -math.Ldexp(1, int(bits)-1), math.Ldexp(1, int(bits)-1)-1
	}
	unordered := t.CompareF(8, x86.FloatUnordered, x, x)
	under := t.CompareF(8, x86.FloatSame|x86.FloatGreater, m.float(low), x)
	over := t.CompareF(8, x86.FloatSame|x86.FloatGreater, x, m.float(high))
	return t.Choose(unordered, t.Num(0), t.Choose(under, t.Num(least), t.Choose(over, t.Num(most), m.cut(to, x))))
}

// expectAtomic makes the stages of an atomic operation.
func (r *run) expectAtomic(s *lowered.Stmt) {
	m, t := &r.m, r.c.t
	of := s.Args[0].Type.Elem
	size := int(of.Size())
	a := stage{kind: atomicStage, op: s.Word, addr: m.value(s.Args[0]), size: size}
	if len(s.Args) > 1 {
		a.value = m.value(s.Args[1])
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
		a.second = m.value(s.Args[2])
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
	want, exchange := t.Zero(size, s.value), x86.AtomicSwap
	switch s.op {
	case "store", "swap":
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
	default:
		r.fail("does an atomic operation, and the lowered form does an atomic %s", s.op)
		return nothing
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
