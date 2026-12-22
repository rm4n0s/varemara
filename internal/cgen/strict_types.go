package cgen

import (
	"fmt"
	"maps"
	"slices"

	"github.com/rm4n0s/varemara/internal/lower"
)

// The types of strict C (SPEC §22.11, SC-6): a slice and a dynamic array have
// a C type for each type of element (lower.Options.TypedSlices), so that an
// element is reached through a pointer to its own type.

// nameViews gives the slices and the dynamic arrays with a type of element
// their names: "vr_slice_int32", "vr_slice_main_Point",
// "vr_slice_vr_slice_uint8". Every other type has its name by now. Two that
// are the same type are one in C.
func (g *generator) nameViews() {
	var named []*lower.Struct
	g.order = slices.DeleteFunc(g.order, func(t lower.Type) bool {
		st, ok := t.(*lower.Struct)
		if !ok || st.Elem == nil {
			return false
		}
		for _, other := range named {
			if lower.Same(st, other) {
				g.structs[st] = g.structs[other]
				return true
			}
		}
		g.viewName(st)
		named = append(named, st)
		return false
	})
}

// viewName returns the C name of the slice or dynamic array type st, which
// gets one when it has none.
func (g *generator) viewName(st *lower.Struct) string {
	if name, ok := g.structs[st]; ok {
		return name
	}
	g.structs[st] = "itself" // where its elements are made of it
	name := "vr_slice_"
	if st.Dynamic {
		name = "vr_dyn_"
	}
	name += g.mangled(st.Elem)
	for g.global.used[name] {
		name += "_"
	}
	g.global.add0(name)
	g.structs[st] = name
	return name
}

// mangled returns the name of the type t as a part of the name of another.
func (g *generator) mangled(t lower.Type) string {
	switch t := t.(type) {
	case *lower.Ptr:
		if t.Elem == nil {
			return "ptr"
		}
		return "ptr_" + g.mangled(t.Elem)
	case *lower.Struct:
		if t.Elem != nil {
			return g.viewName(t)
		}
		return g.typeName(t)
	case *lower.Int, *lower.Float, *lower.Bool:
		return t.String()
	}
	return g.typeName(t)
}

// exceptionOf has the number of the entry of EXCEPTIONS.md for each reason for
// which a pointer becomes one of another type (lower.Why).
var exceptionOf = map[lower.Why]int{
	lower.WhyInterface: 1,
	lower.WhyFunction:  2,
	lower.WhyBlock:     3,
	lower.WhySource:    4,
	lower.WhyRuntime:   5,
	lower.WhyBytes:     6,
	lower.WhyArray:     7,
	lower.WhyNothing:   11,
}

// exceptionCall is the entry for the words of a call by the address of a
// function (reflectcall.go).
const exceptionCall = 8

// excuse notes that the line being written has the conversion e when it is one
// that SC-6 wants a reason for: to a pointer with a type, from one of another
// type or from a number. One without a reason gets no comment, and the test of
// the rule finds it.
func (g *generator) excuse(e *lower.Convert) {
	switch to := e.To.(type) {
	case *lower.Ptr:
		from, isPtr := e.X.Type().(*lower.Ptr)
		if to.Elem == nil && isPtr || isPtr && lower.Same(from, to) {
			return
		}
	case *lower.FuncPtr:
	default:
		return
	}
	if n := exceptionOf[e.Why]; n != 0 {
		g.excused[n] = true
	}
}

// excuses returns the comments for the exceptions of the line that is written
// now, and forgets them.
func (g *generator) excuses() string {
	if len(g.excused) == 0 {
		return ""
	}
	text := ""
	for _, n := range slices.Sorted(maps.Keys(g.excused)) {
		text += fmt.Sprintf(" /* E-%d */", n)
	}
	clear(g.excused)
	return text
}

// strictAddress writes the address text of a function or a variable of the
// program as a pointer of the type to, in the start value of a variable. The
// address of a table of constants needs a cast to its own type too: the
// pointer to it says nothing of "const".
func (g *generator) strictAddress(to *lower.Ptr, e lower.Static, text string) string {
	same := to.Elem == nil
	if f, ok := e.(*lower.FuncAddr); ok {
		if !same {
			g.excused[exceptionOf[lower.WhyRuntime]] = true
		}
		word, _ := g.functionWord(to, f.Fn.Type(), text)
		return word
	}
	if v, ok := e.(*lower.GlobalAddr); ok && !same {
		arr, isArray := v.Global.Type.(*lower.Array)
		if isArray && arr.Len > 0 && lower.Same(arr.Elem, to.Elem) {
			same = true
			text += ".a[0]"
		}
		if same = same || lower.Same(v.Global.Type, to.Elem); same && !v.Global.ReadOnly {
			return text
		}
	}
	if !same {
		g.excused[exceptionOf[lower.WhyRuntime]] = true
	}
	return "(" + g.typeName(to) + ")" + text
}

// ofConstant reports whether the place p is a constant of the program, or a
// part of one.
func ofConstant(p lower.Place) bool {
	for {
		switch q := p.(type) {
		case *lower.GlobalRef:
			return q.Global.ReadOnly && q.Global.Extern == ""
		case *lower.FieldOf:
			p = q.X
		case *lower.IndexOf:
			p = q.X
		default:
			return false
		}
	}
}
