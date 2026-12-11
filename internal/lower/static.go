package lower

import (
	"go/constant"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/types"
)

// Start values that are known before the program runs (SPEC §16.5). A
// variable of a package whose value is a constant has it as constant
// data. So has one whose value is a literal of an array, a struct or a
// slice in which every part is a constant or such a literal: a table.
// The program then starts with the table in place, and the function
// that starts the package does not fill it. A literal with a part that
// is worked out (a call, the address of something, another variable, a
// value in an interface) is built by that function, as before.

// maxStaticLen is the longest array that is written out as constant
// data: a longer one with a few elements set is filled when the program
// starts.
const maxStaticLen = 1 << 20

// staticLit returns the literal e, as a value of the array, struct or
// slice type t, as a start value, and whether it is one. A value that is
// all zero is nil.
func (l *lowerer) staticLit(e *ast.CompositeLit, t types.Type) (Static, bool) {
	switch u := t.Underlying().(type) {
	case *types.Struct:
		st, ok := l.typ(t).(*Struct)
		if !ok || len(st.Fields) != u.NumFields() || u.NumFields() == 0 {
			return nil, false
		}
		elems := make([]Static, u.NumFields())
		set := false
		for i, elt := range e.Elts {
			index := i
			if kv, ok := elt.(*ast.KeyValueExpr); ok {
				elt = kv.Value
				index = -1
				if key, ok := kv.Key.(*ast.Ident); ok {
					for j := 0; j < u.NumFields(); j++ {
						if u.Field(j).Name() == key.Name {
							index = j
						}
					}
				}
			}
			if index < 0 || index >= u.NumFields() {
				return nil, false
			}
			v, ok := l.staticValue(elt, u.Field(index).Type())
			if !ok {
				return nil, false
			}
			elems[index] = v
			set = set || v != nil
		}
		if !set {
			return nil, true
		}
		return &StaticList{Typ: st, Elems: elems}, true

	case *types.Array:
		at, ok := l.typ(t).(*Array)
		if !ok || u.Len() == 0 || u.Len() > maxStaticLen {
			return nil, false
		}
		elems := make([]Static, u.Len())
		set := false
		index := int64(0)
		for _, elt := range e.Elts {
			if kv, ok := elt.(*ast.KeyValueExpr); ok {
				elt = kv.Value
				c, ok := l.constOf(kv.Key)
				if !ok {
					return nil, false
				}
				index = int64(c.Bits)
			}
			if index < 0 || index >= u.Len() {
				return nil, false
			}
			v, ok := l.staticValue(elt, u.Elem())
			if !ok {
				return nil, false
			}
			elems[index] = v
			set = set || v != nil
			index++
		}
		if !set {
			return nil, true
		}
		return &StaticList{Typ: at, Elems: elems}, true

	case *types.Slice:
		// A view of a hidden array of the package, which is constant
		// data too (types.Info.SliceLits).
		arr := l.info.SliceLits[e]
		if arr == nil || arr.Len() == 0 {
			return nil, false
		}
		backing, ok := l.staticLit(e, arr)
		if !ok {
			return nil, false
		}
		hidden := &Global{Symbol: l.unique(l.prefix+"_hidden", "the hidden variable of a literal"), Type: l.typ(arr), Init: backing}
		l.prog.Globals = append(l.prog.Globals, hidden)
		n := intConst(arr.Len())
		return &StaticList{Typ: SliceType, Elems: []Static{&GlobalAddr{Global: hidden}, n, n}}, true
	}
	return nil, false
}

// staticValue returns the part elt of a literal, a value of the type t,
// as a start value, and whether it is known before the program runs: a
// constant number, bool or string, or a literal of such parts. A zero is
// nil.
func (l *lowerer) staticValue(elt ast.Expr, t types.Type) (Static, bool) {
	elt = unparen(elt)
	if inner, ok := elt.(*ast.CompositeLit); ok {
		switch t.Underlying().(type) {
		case *types.Struct, *types.Array, *types.Slice:
			if !types.Identical(l.typeOf(inner), t) {
				return nil, false
			}
			return l.staticLit(inner, t)
		}
		return nil, false
	}
	tv, ok := l.info.Types[elt]
	if !ok || tv.Value == nil {
		return nil, false
	}
	lt := l.typ(t)
	if tv.Value.Kind() == constant.String {
		if !Same(lt, StringType) {
			return nil, false
		}
		return l.stringStatic(constant.StringVal(tv.Value)), true
	}
	c, ok := constValue(lt, tv.Value)
	if !ok {
		return nil, false
	}
	if isZeroConst(c) {
		return nil, true
	}
	return c, true
}
