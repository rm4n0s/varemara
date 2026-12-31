package c

import (
	"fmt"

	"github.com/rm4n0s/varemara/check/lowered"
)

// types pairs the types of the C file with those of the lowered form. The C has
// a struct for a struct and for an array, and which one it is follows from where
// it is used: the first use makes a pair, the two are compared field by field,
// and every other use has to have the same pair.
type types struct {
	f     *file
	pairs map[string]*lowered.Type // by the name of the struct of C, or of the type of a function

	address *lowered.Type // the type of an address of anything
}

// kinds are the kinds of C for the numbers of the lowered form.
var kinds = map[lowered.Kind]kind{
	lowered.Void: voidKind, lowered.Bool: boolKind, lowered.Float32: f32Kind, lowered.Float64: f64Kind,
	lowered.Int8: s8Kind, lowered.Int16: s16Kind, lowered.Int32: s32Kind, lowered.Int64: s64Kind,
	lowered.Uint8: u8Kind, lowered.Uint16: u16Kind, lowered.Uint32: u32Kind, lowered.Uint64: u64Kind,
}

// basics are the types of the lowered form for the kinds of C.
var basics = func() map[kind]*lowered.Type {
	m := map[kind]*lowered.Type{}
	for l, k := range kinds {
		m[k] = &lowered.Type{Kind: l}
	}
	return m
}()

// basic is the type of the lowered form that has the values of a type of C that
// is a number or a truth value.
func (t *ctype) basic() *lowered.Type { return basics[t.kind] }

// basic is the same for a type of C that may be an address too.
func (ts *types) basic(t *ctype) *lowered.Type {
	if t.address() {
		return ts.address
	}
	return t.basic()
}

// pair says why the type of C is not the one of the lowered form, or "".
func (ts *types) pair(c *ctype, l *lowered.Type) string {
	no := func() string { return fmt.Sprintf("the C has the type %s, and the lowered form %s", c, l) }
	if c.atomic {
		return no()
	}
	if k, ok := kinds[l.Kind]; ok {
		if c.kind != k {
			return no()
		}
		return ""
	}
	switch l.Kind {
	case lowered.Ptr:
		if c.kind != pointerKind || c.elem.kind != voidKind {
			return no()
		}
		return ""
	case lowered.Pointer:
		if c.kind != pointerKind || c.elem.kind == voidKind {
			return no()
		}
		return ts.pair(c.elem, l.Elem)
	}
	want := structKind
	if l.Kind == lowered.Func {
		want = functionKind
	}
	if c.kind != want {
		return no()
	}
	if have := ts.pairs[c.name]; have != nil {
		if !lowered.Same(have, l) {
			return no() + fmt.Sprintf(": elsewhere it is %s", have)
		}
		return ""
	}
	ts.pairs[c.name] = l
	switch l.Kind {
	case lowered.Func:
		return ts.signature(ts.f.functions[c.name], l)
	case lowered.Array:
		return ts.array(c, l)
	default:
		return ts.fields(c, l)
	}
}

// signature compares what a function takes and gives.
func (ts *types) signature(s *signature, l *lowered.Type) string {
	if s == nil {
		return "the C has no such type of a function"
	}
	if len(s.params) != len(l.Params) || s.variadic {
		return fmt.Sprintf("the function of C has %d parameters, and the one of the lowered form %d", len(s.params), len(l.Params))
	}
	for i, p := range s.params {
		if why := ts.pair(p, l.Params[i]); why != "" {
			return why
		}
	}
	return ts.pair(s.result, l.Result)
}

// layout compares the size and the alignment. It returns false for a type
// without a size, which has one byte in C and is looked at no further.
func (ts *types) layout(c *ctype, l *lowered.Type) (*structure, bool, string) {
	s := ts.f.structs[c.name]
	switch {
	case s == nil:
		return nil, false, "the struct " + c.name + " has no body"
	case s.union != (l.Kind == lowered.Struct && l.Struct.Union):
		return nil, false, "the C and lowered form disagree on whether " + c.name + " is a union"
	case l.Size() == 0:
		// An array of no elements has one in C, and every other type the byte
		// `none`.
		if l.Kind == lowered.Array && l.Len == 0 && !s.layout && len(s.fields) == 1 && s.fields[0].name == "a" && s.fields[0].typ.kind == arrayKind {
			return s, false, ts.pair(s.fields[0].typ.elem, l.Elem)
		}
		if s.layout || len(s.fields) != 1 || s.fields[0].name != "none" || s.fields[0].typ.kind != u8Kind {
			return s, false, fmt.Sprintf("%s has no size in the lowered form, and %s is not the struct of C for that", l, c.name)
		}
		return s, false, ""
	case !s.layout:
		return s, false, "nothing says what layout the C compiler gives " + c.name
	case s.size != l.Size() || s.align != l.Align():
		return s, false, fmt.Sprintf("%s has %d bytes at multiples of %d, and %s of the lowered form %d at multiples of %d", c.name, s.size, s.align, l, l.Size(), l.Align())
	}
	return s, true, ""
}

func (ts *types) array(c *ctype, l *lowered.Type) string {
	s, sized, why := ts.layout(c, l)
	if !sized {
		return why
	}
	if len(s.fields) != 1 || s.fields[0].name != "a" || s.fields[0].typ.kind != arrayKind || s.fields[0].typ.count != l.Len {
		return fmt.Sprintf("%s is no array of %d elements", c.name, l.Len)
	}
	return ts.pair(s.fields[0].typ.elem, l.Elem)
}

func (ts *types) fields(c *ctype, l *lowered.Type) string {
	s, sized, why := ts.layout(c, l)
	if !sized {
		return why
	}
	i := 0
	if s.union {
		if len(s.fields) == 0 || s.packed {
			return c.name + " has no union storage"
		}
		storage := s.fields[0]
		if storage.name != "vr_union_bytes" || storage.align != 0 || storage.typ.kind != arrayKind ||
			storage.typ.elem.kind != u8Kind || storage.typ.count != l.Size() {
			return c.name + " has the wrong union storage"
		}
		i++
	}
	for _, f := range l.Struct.Fields {
		if f.Type.Size() == 0 {
			continue // it is not in the C
		}
		if i == len(s.fields) {
			return fmt.Sprintf("%s has no field for %s", c.name, f.Name)
		}
		have := &s.fields[i]
		i++
		at, ok := s.offsets[have.name]
		if !ok || at != f.Offset {
			return fmt.Sprintf("nothing says that the field %s of %s lies at %d", have.name, c.name, f.Offset)
		}
		if why := ts.pair(have.typ, f.Type); why != "" {
			return fmt.Sprintf("the field %s of %s: %s", have.name, c.name, why)
		}
	}
	if i != len(s.fields) {
		return fmt.Sprintf("%s has a field %s that the lowered form does not have", c.name, s.fields[i].name)
	}
	return ""
}

// size is the size of a type of C in bytes, as the checks behind the structs
// say it.
func (ts *types) size(t *ctype) int64 {
	switch t.kind {
	case structKind:
		if s := ts.f.structs[t.name]; s != nil && s.layout {
			return s.size
		}
		return 1
	case arrayKind:
		return t.count * ts.size(t.elem)
	default:
		if t.address() {
			return ts.address.Size()
		}
		return t.size()
	}
}

// empty says whether the struct of C stands for a type without a size.
func (ts *types) empty(t *ctype) bool {
	return t.kind == structKind && (ts.f.structs[t.name] == nil || !ts.f.structs[t.name].layout)
}
