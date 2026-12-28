package lower

import (
	"github.com/rm4n0s/varemara/internal/types"
)

// Slices and dynamic arrays with the type of their elements in their own
// (Options.TypedSlices), for a backend that shows the types to somebody.

// sliceOf returns the type of a slice with elements of the type elem:
// SliceType without Options.TypedSlices.
func (l *lowerer) sliceOf(elem types.Type) Type {
	if !l.opts.TypedSlices || l.cutAt(elem) {
		return l.SliceType
	}
	return l.viewOf(l.SliceType, l.typ(elem), false)
}

// dynamicOf returns the type of a dynamic array with elements of the type
// elem: DynamicType without Options.TypedSlices.
func (l *lowerer) dynamicOf(elem types.Type) Type {
	if !l.opts.TypedSlices || l.cutAt(elem) {
		return l.DynamicType
	}
	return l.viewOf(l.DynamicType, l.typ(elem), true)
}

// viewOf returns the struct of the slices, or of the dynamic arrays, with
// elements of the lowered type elem: the fields of base with a pointer to elem
// as the first one.
func (l *lowerer) viewOf(base *Struct, elem Type, dynamic bool) *Struct {
	name := base.Name + "[" + elem.String() + "]"
	for _, st := range l.views[name] {
		if Same(st.Elem, elem) {
			return st
		}
	}
	st := &Struct{Name: name}
	if l.views == nil {
		l.views = map[string][]*Struct{}
	}
	l.views[name] = append(l.views[name], st)
	l.fillView(st, base, elem, dynamic)
	return st
}

// fillView gives the struct st the fields of base for elements of the type
// elem.
func (l *lowerer) fillView(st, base *Struct, elem Type, dynamic bool) {
	st.Elem, st.Dynamic = elem, dynamic
	st.Fields = append([]Field{{"data", &Ptr{Elem: elem}}}, base.Fields[1:]...)
	l.prog.Types = append(l.prog.Types, st)
}

// ownElem returns the type that a named type, which is being lowered, has
// where it is made of itself: a pointer without a type (cut.go), and with
// Options.TypedSlices for a slice or a dynamic array its struct, which gets its
// fields when the type of the elements is known (typ).
func (l *lowerer) ownElem(obj *types.TypeName, t *types.Named) Type {
	_, dynamic := t.Underlying().(*types.Dynamic)
	_, slice := t.Underlying().(*types.Slice)
	if !l.opts.TypedSlices || !dynamic && !slice {
		l.cuts++
		return RawPtr
	}
	base := l.SliceType
	if dynamic {
		base = l.DynamicType
	}
	own := &Struct{Name: base.Name + "[" + l.unique(l.prefix+"_"+obj.Name(), "a type that is made of itself") + "]", Fields: base.Fields, Dynamic: dynamic}
	l.prog.Types = append(l.prog.Types, own)
	l.named[obj] = own
	return own
}

// sameField reports whether a field of a struct of the package runtime has the
// type that the compiler writes: with Options.TypedSlices a slice of any
// element stands for the one that SliceType asks for.
func (l *lowerer) sameField(have, want Type) bool {
	st, ok := have.(*Struct)
	return Same(have, want) || want == Type(l.SliceType) && ok && st.Elem != nil && !st.Dynamic
}

// pointerTo returns x as a value of the type t, when both are pointers and
// their types differ, with Options.TypedSlices: a pointer without a type that
// was one of the type t before is that one again, and the address of an array
// is the one of its first element. For any other pointer why is the reason.
func (l *lowerer) pointerTo(t Type, x Expr, why Why) Expr {
	want, ok := t.(*Ptr)
	have, isPtr := x.Type().(*Ptr)
	if !ok || !isPtr || Same(want, have) {
		return x
	}
	from := x
	if c, ok := x.(*Convert); ok && have.Elem == nil {
		if _, isPtr := c.X.Type().(*Ptr); isPtr {
			from = c.X
		}
	}
	if Same(from.Type(), want) {
		return from
	}
	if arr, ok := from.Type().(*Ptr).Elem.(*Array); ok && Same(arr.Elem, want.Elem) {
		if at, ok := from.(*AddrOf); ok && arr.Len > 0 {
			return &AddrOf{X: &IndexOf{X: at.X, Index: l.intConst(0)}}
		}
		why = WhyArray
	}
	if c, ok := x.(*Const); ok && c.Bits == 0 {
		return zero(want)
	}
	if want.Elem == nil {
		why = WhyUnsaid // it forgets a type and claims none
	}
	return &Convert{To: want, X: from, Why: why}
}

// pointer returns the pointer x as one of the type t, for the reason why.
func (l *lowerer) pointer(t *Ptr, x Expr, why Why) Expr {
	if l.opts.TypedSlices {
		return l.pointerTo(t, x, why)
	}
	return &Convert{To: t, X: x, Why: why}
}
