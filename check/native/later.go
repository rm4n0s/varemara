package native

import (
	"github.com/rm4n0s/varemara/check/lowered"
	"github.com/rm4n0s/varemara/check/x86"
)

// What the validator does not follow yet. TODO(step 30.5): jumps, divisions,
// shifts, floats and atomic operations.
const later = "comes with step 30.5"

// graph makes the nodes of a function without jumps, and returns the first one.
func graph(f *lowered.Function) *node {
	next := &node{kind: endNode}
	for i := len(f.Body) - 1; i >= 0; i-- {
		switch s := f.Body[i]; s.Op {
		case lowered.If, lowered.Loop, lowered.Block, lowered.Break:
			next = &node{kind: doNode, s: s}
		case lowered.Return:
			next = &node{kind: returnNode, s: s}
		case lowered.Panic:
			next = &node{kind: panicNode, s: s}
		default:
			if s.Op != lowered.Assign || s.Place.Type.Size() > 0 {
				next = &node{kind: doNode, s: s, next: next}
			}
		}
	}
	return next
}

func (r *run) branch() { r.fail("a jump %s", later) }

func (r *run) pick() bool { return false }

func (m *meaning) bitsAndRoots(string, *x86.Term) *x86.Term { return m.later() }

func (m *meaning) compareFloats(*lowered.Type, string, *x86.Term, *x86.Term) *x86.Term {
	return m.later()
}

func (m *meaning) onFloats(*lowered.Type, string, *x86.Term, *x86.Term) *x86.Term { return m.later() }

func (m *meaning) divide(*lowered.Type, bool, *x86.Term, *x86.Term) *x86.Term { return m.later() }

func (m *meaning) shift(*lowered.Type, string, *x86.Term, *x86.Term) *x86.Term { return m.later() }

func (m *meaning) convertFloat(*lowered.Type, *lowered.Type, *x86.Term) *x86.Term { return m.later() }

func (m *meaning) saturate(*lowered.Type, *lowered.Type, *x86.Term) *x86.Term { return m.later() }

func (m *meaning) later() *x86.Term {
	m.missing = "for an operation that " + later
	return m.t.Undefined()
}

func (r *run) atomicLoad(*stage) *x86.Term { return r.m.later() }

// Atomic is part of x86.World.
func (r *run) Atomic(x86.AtomicOp, *x86.Term, *x86.Term, *x86.Term, int) *x86.Term {
	r.fail("an atomic operation %s", later)
	return r.c.t.Undefined()
}

func (r *run) expectAtomic(*lowered.Stmt) { r.fail("the statement %s", later) }
