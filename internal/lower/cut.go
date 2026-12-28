package lower

import "github.com/rm4n0s/varemara/internal/types"

// Types that contain themselves through a pointer ("type Loop *Loop", "type P
// *struct{ next P }", "type A [2]*A"). A type of the lowered form has an end, so
// such a type is cut where it comes back to itself: a pointer without a type stands
// there (ownElem). That gives one type of the program several lowered types: a
// variable of the type Loop is a **void, its address, which is a Loop too, a ***void,
// and what it points to a *void. All of them are one pointer for a machine.
//
// So a program with such a type (cuts) gets each of its values with the one
// lowered type that typ says for the type of the checker: place finds what a
// variable, a field or an element holds as that type, and flow, assign and
// compare do the same for a value that goes from one of the types to another. A
// program without one is lowered as if this file were not there.

// cutAt reports whether a pointer to t, or a slice of it, is where a type is cut.
func (l *lowerer) cutAt(t types.Type) bool {
	if l.open == 0 || !l.holdsOpen(t) {
		return false
	}
	l.cuts++
	return true
}

// holdsOpen reports whether a value of the type t has in itself an array of a type
// with a name that typ is inside of ("type H [2]*S" with "type S struct{ h H }"): t
// has no lowered type yet then, and a pointer to it is the place to cut.
func (l *lowerer) holdsOpen(t types.Type) bool {
	if named, ok := t.(*types.Named); ok {
		if lowered, seen := l.named[named.Obj()]; seen {
			_, isArray := named.Underlying().(*types.Array)
			return lowered == nil && isArray
		}
	}
	switch u := t.Underlying().(type) {
	case *types.Array:
		return l.holdsOpen(u.Elem())
	case *types.Struct:
		for i := range u.NumFields() {
			if l.holdsOpen(u.Field(i).Type()) {
				return true
			}
		}
	}
	return false
}

// whole returns the value x with the lowered type of t, its type.
func (l *lowerer) whole(x Expr, t types.Type) Expr {
	if x == nil || !cutIn(t) {
		return x
	}
	return l.as(x, l.typ(t))
}

// wholePlace returns the place p with the lowered type of t, the type of its value.
func (l *lowerer) wholePlace(p Place, t types.Type) Place {
	if p == nil || !cutIn(t) {
		return p
	}
	return l.asPlaceOf(p, l.typ(t))
}

// cutIn reports whether a lowered value of the type t can have a pointer where typ
// cuts a type.
func cutIn(t types.Type) bool {
	if t == nil {
		return false
	}
	switch t.Underlying().(type) {
	case *types.Pointer, *types.Array, *types.Struct, *types.Slice, *types.Dynamic:
		return true
	}
	return false
}

// as returns the value x as one of the type want, which differs from its own in
// what pointers point to.
func (l *lowerer) as(x Expr, want Type) Expr {
	have := x.Type()
	if have == nil || want == nil || Same(have, want) {
		return x
	}
	switch to := want.(type) {
	case *Ptr:
		if _, ok := have.(*Ptr); !ok {
			return x
		}
		if c, ok := x.(*Const); ok && c.Bits == 0 {
			return zero(want)
		}
		return &Convert{To: want, X: x, Why: whyCut(to)}
	case *Struct, *Array:
		switch have.(type) {
		case *Struct, *Array:
			return &Load{X: l.asPlaceOf(l.asPlace(x), want)}
		}
	}
	return x
}

// asPlaceOf returns the place p as one of the type want.
func (l *lowerer) asPlaceOf(p Place, want Type) Place {
	have := p.Type()
	if have == nil || want == nil || Same(have, want) || l.SizeOf(have) != l.SizeOf(want) {
		return p
	}
	return &Deref{Ptr: &Convert{To: &Ptr{Elem: want}, X: &AddrOf{X: p}, Why: WhyBytes}}
}

// whyCut returns the reason for a conversion to the pointer type to: none is needed
// for one that forgets a type and claims none.
func whyCut(to *Ptr) Why {
	if to.Elem == nil {
		return WhyUnsaid
	}
	return WhyBytes
}
