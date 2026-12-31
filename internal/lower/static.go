package lower

import (
	"go/constant"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/token"
	"github.com/rm4n0s/varemara/internal/types"
)

// Start values that are known before the program runs (SPEC §16.5). A
// variable of a package whose value is a constant has it as constant
// data. So has one whose value is a literal of an array, a struct or a
// slice in which every part is a constant or such a literal: a table.
// The program then starts with the table in place, and the function
// that starts the package does not fill it. The address of a variable
// of a package, "&table", is known before the program runs too, alone
// or as a part of a literal. A literal with a part that is worked out
// (a call, the address of a literal, another variable, a value in an
// interface) is built by that function, as before.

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
		if u.Union() {
			// Use a member store at startup instead of a static aggregate
			// initializer, which would initialize all overlapping members.
			return nil, len(e.Elts) == 0
		}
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

	case *types.Vector:
		lt := l.typ(t)
		elems := make([]Static, len(e.Elts))
		set := false
		for i, elt := range e.Elts {
			v, ok := l.staticValue(elt, u.Elem())
			if !ok {
				return nil, false
			}
			elems[i] = v
			set = set || v != nil
		}
		if !set {
			return nil, true
		}
		list := &StaticList{Typ: lt, Elems: elems}
		if st, ok := lt.(*Struct); ok {
			// Without vectors: the array in the struct.
			list.Typ = st.Fields[0].Type
			list = &StaticList{Typ: st, Elems: []Static{list}}
		}
		return list, true

	case *types.Slice:
		// A view of a hidden array of the package, which is constant
		// data too (types.Info.SliceLits).
		arr := l.info.SliceLits[e]
		if arr == nil {
			return nil, false
		}
		if arr.Len() == 0 {
			// An empty slice is not nil: it is a view of a hidden
			// array without elements, as such a literal is anywhere.
			none := &Global{Symbol: l.unique(l.prefix+"_hidden", "the hidden variable of a literal"), Type: l.typ(arr)}
			l.looseVars[none] = true
			l.prog.Globals = append(l.prog.Globals, none)
			return &StaticList{Typ: l.sliceOf(arr.Elem()), Elems: []Static{&GlobalAddr{Global: none}, nil, nil}}, true
		}
		backing, ok := l.staticLit(e, arr)
		if !ok {
			return nil, false
		}
		hidden := &Global{Symbol: l.unique(l.prefix+"_hidden", "the hidden variable of a literal"), Type: l.typ(arr), Init: backing}
		l.looseVars[hidden] = true
		l.prog.Globals = append(l.prog.Globals, hidden)
		n := l.intConst(arr.Len())
		return &StaticList{Typ: l.sliceOf(arr.Elem()), Elems: []Static{&GlobalAddr{Global: hidden}, n, n}}, true
	}
	return nil, false
}

// staticAddr returns the expression e, a value of the pointer type t,
// as a start value, when it is the address of a variable of a package,
// "&table" or "&pkg.table": the variable is a Global, whose address the
// program has before it runs. The address of anything else (a literal, an
// element, a field) is worked out when the program starts.
func (l *lowerer) staticAddr(e ast.Expr, t types.Type) (Static, bool) {
	addr, ok := unparen(e).(*ast.UnaryExpr)
	if !ok || addr.Op != token.And {
		return nil, false
	}
	var id *ast.Ident
	switch x := unparen(addr.X).(type) {
	case *ast.Ident:
		id = x
	case *ast.SelectorExpr: // "pkg.table"; a field is no Global
		id = x.Sel
	default:
		return nil, false
	}
	v, ok := l.info.Uses[id].(*types.Var)
	if !ok {
		return nil, false
	}
	g := l.globals[v]
	ptr, isPtr := t.Underlying().(*types.Pointer)
	if g == nil || !isPtr || !types.Identical(ptr.Elem(), v.Type()) {
		return nil, false
	}
	return &GlobalAddr{Global: g}, true
}

// staticValue returns the part elt of a literal, a value of the type t,
// as a start value, and whether it is known before the program runs: a
// constant number, bool or string, the address of a variable of a
// package, or a literal of such parts. A zero is nil.
func (l *lowerer) staticValue(elt ast.Expr, t types.Type) (Static, bool) {
	elt = unparen(elt)
	if s, ok := l.staticAddr(elt, t); ok {
		return s, true
	}
	if inner, ok := elt.(*ast.CompositeLit); ok {
		switch t.Underlying().(type) {
		case *types.Struct, *types.Array, *types.Slice, *types.Vector:
			if !types.Identical(l.typeOf(inner), t) {
				return nil, false
			}
			return l.staticLit(inner, t)
		}
		return nil, false
	}
	tv, ok := l.info.Types[elt]
	if ok && tv.IsNil() && !isInterface(t) {
		// nil for a pointer, a slice, a map or a function: all zero.
		return nil, true
	}
	if !ok || tv.Value == nil {
		return nil, false
	}
	lt := l.typ(t)
	if tv.Value.Kind() == constant.String {
		if !Same(lt, l.StringType) {
			return nil, false
		}
		return l.stringStatic(constant.StringVal(tv.Value)), true
	}
	if isComplex(lt) {
		return l.complexStatic(lt, tv.Value), true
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
