package listed

import "github.com/rm4n0s/varemara/internal/lower"

// FarPlaces returns functions with places that lie as far from their start as an
// instruction can say, one step further, and in front of it.
func FarPlaces() []*lower.Func {
	i64 := lower.Int64Type
	const farthest = 1 << 30
	bytes := func(n int64) lower.Type { return &lower.Array{Len: n, Elem: Int(false, 8)} }
	behindOf := func(name string, n int64, t lower.Type) *lower.Struct {
		return &lower.Struct{Name: name, Fields: []lower.Field{{Name: "before", Type: bytes(n)}, {Name: "x", Type: t}}}
	}
	global := func(name string, t lower.Type) lower.Place {
		return &lower.GlobalRef{Global: &lower.Global{Symbol: name, Type: t}}
	}
	last := func(x lower.Place) lower.Place { return &lower.FieldOf{X: x, Index: 1} }
	index := func(x lower.Place, i int64) lower.Place { return &lower.IndexOf{X: x, Index: Num(i64, i)} }
	long := &lower.Array{Len: 1 << 32, Elem: i64}
	lanes := Vec(i64, 16)

	m := New("far")
	o, i := m.Param(i64), m.Param(i64)
	own := m.Local(&lower.Array{Len: 4, Elem: i64})
	for _, place := range []lower.Place{
		last(global("edge", behindOf("main_Edge", farthest, i64))),
		last(global("over", behindOf("main_Over", farthest+8, i64))),
		// Two distances, which are near alone.
		last(last(global("halves", behindOf("main_Halves", farthest/2, behindOf("main_Half", farthest/2, i64))))),
		last(last(global("more", behindOf("main_More", farthest/2, behindOf("main_MoreHalf", farthest/2+8, i64))))),
		// An element in front of the first one, which the program has checked.
		index(own, -1), index(own, 3),
		// Behind a pointer, elements at a fixed distance.
		index(Behind(m.Param(Pointer(long))), farthest/8), index(Behind(m.Param(Pointer(long))), farthest/8+1), index(Behind(m.Param(Pointer(long))), 1<<31),
		&lower.VecElem{X: last(Behind(m.Param(Pointer(behindOf("main_Lanes", farthest, lanes))))), Index: Num(i64, 0)},
		&lower.VecElem{X: last(Behind(m.Param(Pointer(behindOf("main_Lanes", farthest, lanes))))), Index: Num(i64, 1)},
	} {
		m.Set(o, Get(place))
		m.Set(place, Get(i))
	}
	return []*lower.Func{m.Func}
}

// Unruled returns functions with what the rewrite rules change of places and
// of vectors, for a generator without them.
func Unruled() []*lower.Func {
	i64, empty := lower.Int64Type, &lower.Struct{Name: "main_Empty"}
	pair := &lower.Struct{Name: "main_Two", Fields: []lower.Field{{Name: "a", Type: i64}, {Name: "b", Type: i64}}}
	m := New("unruled_places")
	p, i, own := m.Param(Pointer(pair)), m.Param(i64), m.Local(pair)
	at := func(x lower.Place) lower.Place { return &lower.Deref{Ptr: &lower.AddrOf{X: x}} }
	for _, x := range []lower.Place{at(own), at(Behind(p)), at(at(own))} {
		second := &lower.FieldOf{X: x, Index: 1}
		m.Set(i, Get(second))
		m.Set(second, Get(i))
	}
	m.Set(m.Local(Pointer(i64)), &lower.AddrOf{X: &lower.Deref{Ptr: Get(m.Param(Pointer(i64)))}})
	m.Set(m.Local(Pointer(empty)), &lower.AddrOf{X: &lower.IndexOf{X: Behind(m.Param(Pointer(&lower.Array{Len: 5, Elem: empty}))), Index: Get(i)}})
	funcs := []*lower.Func{m.Func}

	for _, elem := range []lower.Type{Int(true, 16), Int(false, 32)} {
		t := Vec(elem, 16)
		m := New("unruled_" + t.String())
		x := m.Local(t)
		for _, op := range []lower.Op{lower.Shl, lower.Shr} {
			for _, by := range []int64{3, 40} {
				m.Set(x, &lower.VecShift{Op: op, X: Get(x), Count: Num(lower.UintType, by), Wide: true})
			}
		}
		for _, bits := range []int64{0, -1} {
			m.Set(x, &lower.VecBinary{Op: lower.Add, X: Get(x), Y: &lower.VecSplat{Typ: t, X: Num(elem, bits)}})
		}
		funcs = append(funcs, m.Func)
	}
	return funcs
}
