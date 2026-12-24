package amd64_test

import (
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/native/amd64"
)

// listedFar returns functions with places that lie as far from their start as an
// instruction can say, one step further, and in front of it.
func listedFar() []*lower.Func {
	i64 := lower.Int64Type
	const farthest = 1 << 30
	bytes := func(n int64) lower.Type { return &lower.Array{Len: n, Elem: intOf(false, 8)} }
	behindOf := func(name string, n int64, t lower.Type) *lower.Struct {
		return &lower.Struct{Name: name, Fields: []lower.Field{{Name: "before", Type: bytes(n)}, {Name: "x", Type: t}}}
	}
	global := func(name string, t lower.Type) lower.Place {
		return &lower.GlobalRef{Global: &lower.Global{Symbol: name, Type: t}}
	}
	last := func(x lower.Place) lower.Place { return &lower.FieldOf{X: x, Index: 1} }
	index := func(x lower.Place, i int64) lower.Place { return &lower.IndexOf{X: x, Index: num(i64, i)} }
	long := &lower.Array{Len: 1 << 32, Elem: i64}
	lanes := vecOf(i64, 16)

	m := newMaking("far")
	o, i := m.param(i64), m.param(i64)
	own := m.local(&lower.Array{Len: 4, Elem: i64})
	for _, place := range []lower.Place{
		last(global("edge", behindOf("main_Edge", farthest, i64))),
		last(global("over", behindOf("main_Over", farthest+8, i64))),
		// Two distances, which are near alone.
		last(last(global("halves", behindOf("main_Halves", farthest/2, behindOf("main_Half", farthest/2, i64))))),
		last(last(global("more", behindOf("main_More", farthest/2, behindOf("main_MoreHalf", farthest/2+8, i64))))),
		// An element in front of the first one, which the program has checked.
		index(own, -1), index(own, 3),
		// Behind a pointer, elements at a fixed distance.
		index(behind(m.param(pointer(long))), farthest/8), index(behind(m.param(pointer(long))), farthest/8+1), index(behind(m.param(pointer(long))), 1<<31),
		&lower.VecElem{X: last(behind(m.param(pointer(behindOf("main_Lanes", farthest, lanes))))), Index: num(i64, 0)},
		&lower.VecElem{X: last(behind(m.param(pointer(behindOf("main_Lanes", farthest, lanes))))), Index: num(i64, 1)},
	} {
		m.set(o, get(place))
		m.set(place, get(i))
	}
	return []*lower.Func{m.Func}
}

// listedUnruled returns functions with what the rewrite rules change of places and
// of vectors, for a generator without them.
func listedUnruled() []*lower.Func {
	i64, empty := lower.Int64Type, &lower.Struct{Name: "main_Empty"}
	pair := &lower.Struct{Name: "main_Two", Fields: []lower.Field{{Name: "a", Type: i64}, {Name: "b", Type: i64}}}
	m := newMaking("unruled_places")
	p, i, own := m.param(pointer(pair)), m.param(i64), m.local(pair)
	at := func(x lower.Place) lower.Place { return &lower.Deref{Ptr: &lower.AddrOf{X: x}} }
	for _, x := range []lower.Place{at(own), at(behind(p)), at(at(own))} {
		second := &lower.FieldOf{X: x, Index: 1}
		m.set(i, get(second))
		m.set(second, get(i))
	}
	m.set(m.local(pointer(i64)), &lower.AddrOf{X: &lower.Deref{Ptr: get(m.param(pointer(i64)))}})
	m.set(m.local(pointer(empty)), &lower.AddrOf{X: &lower.IndexOf{X: behind(m.param(pointer(&lower.Array{Len: 5, Elem: empty}))), Index: get(i)}})
	funcs := []*lower.Func{m.Func}

	for _, elem := range []lower.Type{intOf(true, 16), intOf(false, 32)} {
		t := vecOf(elem, 16)
		m := newMaking("unruled_" + t.String())
		x := m.local(t)
		for _, op := range []lower.Op{lower.Shl, lower.Shr} {
			for _, by := range []int64{3, 40} {
				m.set(x, &lower.VecShift{Op: op, X: get(x), Count: num(lower.UintType, by), Wide: true})
			}
		}
		for _, bits := range []int64{0, -1} {
			m.set(x, &lower.VecBinary{Op: lower.Add, X: get(x), Y: &lower.VecSplat{Typ: t, X: num(elem, bits)}})
		}
		funcs = append(funcs, m.Func)
	}
	return funcs
}

// TestBreakBehindItsBlock: a break names a block or a loop that stands around it. One
// that has ended is an error, as one that never was.
func TestBreakBehindItsBlock(t *testing.T) {
	label := &lower.Label{Name: "ended"}
	for _, ended := range []lower.Stmt{&lower.Block{Label: label}, &lower.Loop{Label: label}} {
		g := amd64.NewGen(&named{}, nil, 0)
		m := newMaking("f")
		m.add(&lower.Block{Label: &lower.Label{Name: "outer"}, Stmts: []lower.Stmt{ended, &lower.Break{Label: label}}})
		err := g.Func(m.Func)
		appErr, ok := errors.FromError(err)
		if !ok {
			t.Fatalf("%T: expected *errors.Error, got %T", ended, err)
		}
		if !appErr.HasRoute("Gen.Func.NativeNotYet") {
			t.Errorf("unexpected failure path: %s", appErr.Route())
		}
	}
}
