package types

import (
	"github.com/rm4n0s/varemara/internal/ast"
)

// exprWithHint checks e as expr does. A composite literal without a type,
// an element of another literal, has the type hint.
func (check *Checker) exprWithHint(x *operand, e ast.Expr, hint Type) {
	if lit, ok := e.(*ast.CompositeLit); ok && lit.Type == nil {
		check.compositeLit(x, lit, hint)
		x.expr = e
		check.record(x, e)
		return
	}
	check.exprFor(x, e, hint)
}

// exprFor checks e as the value for a place of the type T. Where T is a
// route, an expression that names one function, method or tag is a route
// of one step (SPEC §8.6), also when the name could not stand there as a
// value: a generic function, a method with a pointer receiver.
func (check *Checker) exprFor(x *operand, e ast.Expr, T Type) {
	if T != nil && isRoute(T) && check.oneStepRoute(x, e) {
		return
	}
	check.expr(x, e)
}

// compositeLit checks a composite literal. hint is the type of a literal
// that has none written: it is an element of a literal of an array, a
// slice or a map.
func (check *Checker) compositeLit(x *operand, e *ast.CompositeLit, hint Type) {
	x.mode = invalid

	var typ, base Type
	isElem := false
	switch {
	case e.Type != nil:
		// "[...]T" stands in a literal only: its length is the number of
		// elements.
		if atyp, _ := e.Type.(*ast.ArrayType); atyp != nil {
			if _, open := atyp.Len.(*ast.Ellipsis); open {
				typ = &Array{len: -1, elem: check.varType(atyp.Elt)}
				base = typ
				break
			}
		}
		typ = check.typ(e.Type)
		base = typ
	case hint != nil:
		typ = hint
		base = typ
		// In a literal of pointers, "{...}" is "&T{...}".
		if p, ok := base.Underlying().(*Pointer); ok {
			base = p.base
		}
		isElem = true
	default:
		check.errorf(e.Pos(), "missing type in composite literal")
		typ = Typ[Invalid]
		base = typ
	}

	switch utyp := base.Underlying().(type) {
	case *Struct:
		check.structLit(e, base, utyp)

	case *Array:
		n := check.indexedElts(e.Elts, utyp.elem, utyp.len)
		// An array whose length was not known has it now.
		if utyp.len < 0 {
			utyp.len = n
			check.later(func() { check.checkSize(e.Pos(), utyp) })
			if e.Type != nil {
				check.recordTypeAndValue(e.Type, typexpr, utyp, nil)
			}
		}

	case *Slice:
		// SPEC §11.3: a literal allocates nothing. The elements are in a
		// hidden array variable of the function that writes the literal,
		// and the slice is a view of it.
		n := check.indexedElts(e.Elts, utyp.elem, -1)
		elems := &Array{len: n, elem: utyp.elem}
		check.info.SliceLits[e] = elems
		check.later(func() { check.checkSize(e.Pos(), elems) })

	case *Dynamic:
		// The elements are appended to an empty array: a literal with
		// elements takes their memory from the allocator of the
		// context (SPEC §11.3), and an empty one takes none.
		n := check.indexedElts(e.Elts, utyp.elem, -1)
		elems := &Array{len: n, elem: utyp.elem}
		check.info.SliceLits[e] = elems
		check.later(func() { check.checkSize(e.Pos(), elems) })

	case *Map:
		check.mapLit(e, utyp)

	case *Vector:
		check.vectorLit(e, base, utyp)

	case *Mask:
		if len(e.Elts) > 0 {
			check.useElts(e.Elts)
			check.errorf(e.Pos(), "a literal of %s has no elements: a mask comes from a comparison of vectors", base)
		}

	default:
		check.useElts(e.Elts)
		if isValid(base.Underlying()) {
			qualifier := ""
			if isElem {
				qualifier = " element"
			}
			check.errorf(e.Pos(), "invalid composite literal%s type %s", qualifier, typ)
		}
		return
	}

	x.mode = value
	x.typ = typ
}

// useElts checks the elements of a literal that has a mistake already.
func (check *Checker) useElts(elts []ast.Expr) {
	for _, e := range elts {
		if kv, _ := e.(*ast.KeyValueExpr); kv != nil {
			e = kv.Value // the key may be the name of a field
		}
		if lit, ok := e.(*ast.CompositeLit); ok && lit.Type == nil {
			check.useElts(lit.Elts)
			continue
		}
		check.use(e)
	}
}

// structLit checks the elements of a literal of the struct type utyp,
// whose type as written is base.
func (check *Checker) structLit(e *ast.CompositeLit, base Type, utyp *Struct) {
	if len(e.Elts) == 0 {
		return
	}
	if utyp.union {
		_, keyed := e.Elts[0].(*ast.KeyValueExpr)
		if len(e.Elts) != 1 || !keyed {
			check.errorf(e.Pos(), "a union literal specifies at most one field by name")
			check.useElts(e.Elts)
			return
		}
	}
	fields := utyp.fields
	var x operand

	if _, keyed := e.Elts[0].(*ast.KeyValueExpr); keyed {
		// Every element names its field.
		visited := make([]bool, len(fields))
		for _, elt := range e.Elts {
			kv, _ := elt.(*ast.KeyValueExpr)
			if kv == nil {
				check.errorf(elt.Pos(), "mixture of field:value and value elements in struct literal")
				check.use(elt)
				continue
			}
			key, _ := kv.Key.(*ast.Ident)
			if key == nil {
				check.use(kv.Value)
				check.errorf(kv.Pos(), "invalid field name %s in struct literal", kv.Key)
				continue
			}
			i := -1
			for j, f := range fields {
				if f.name == key.Name {
					i = j
				}
			}
			if i < 0 {
				check.use(kv.Value)
				// A field of an embedded struct is named through it (SPEC
				// §24.3).
				if hit := check.lookupField(base, key.Name, true); hit.field != nil && len(hit.path) > 1 {
					check.errorf(kv.Key.Pos(), "cannot use promoted field %s in struct literal of type %s", check.promotedName(base, hit), base)
					continue
				}
				check.errorf(kv.Key.Pos(), "unknown field %s in struct literal of type %s", key.Name, base)
				continue
			}
			fld := fields[i]
			check.recordUse(key, fld)
			if check.hidden(fld) {
				check.errorf(kv.Key.Pos(), "cannot refer to unexported field %s in struct literal of type %s", key.Name, base)
			}
			// The type of a field's value is written: only the elements
			// of arrays, slices and maps may leave it out.
			check.exprFor(&x, kv.Value, fld.typ)
			check.assignment(&x, fld.typ, "struct literal")
			if visited[i] {
				check.errorf(kv.Pos(), "duplicate field name %s in struct literal", key.Name)
				continue
			}
			visited[i] = true
		}
		return
	}

	// No element names its field: a value for every field, in order.
	for i, elt := range e.Elts {
		if kv, _ := elt.(*ast.KeyValueExpr); kv != nil {
			check.errorf(kv.Pos(), "mixture of field:value and value elements in struct literal")
			check.use(kv.Value)
			continue
		}
		if i >= len(fields) {
			check.use(elt)
			check.errorf(elt.Pos(), "too many values in struct literal of type %s", base)
			break
		}
		fld := fields[i]
		check.exprFor(&x, elt, fld.typ)
		if check.hidden(fld) {
			check.errorf(elt.Pos(), "implicit assignment to unexported field %s in struct literal of type %s", fld.name, base)
			continue
		}
		check.assignment(&x, fld.typ, "struct literal")
	}
	if len(e.Elts) < len(fields) {
		check.errorf(e.Rbrace, "too few values in struct literal of type %s", base)
	}
}

// indexedElts checks the elements of a literal of an array or of a slice
// with the element type typ. length is the length of the array, or
// negative when the literal decides it. It returns the length the
// elements need: one more than the largest index.
func (check *Checker) indexedElts(elts []ast.Expr, typ Type, length int64) int64 {
	visited := map[int64]bool{}
	var index, max int64
	for _, e := range elts {
		validIndex := false
		eval := e
		if kv, _ := e.(*ast.KeyValueExpr); kv != nil {
			var x operand
			check.expr(&x, kv.Key)
			if x.mode != invalid {
				if x.mode != constant_ {
					check.errorf(kv.Key.Pos(), "index %s must be integer constant", kv.Key)
				} else if check.isValidIndex(&x, "index") {
					if i := constInt64(&x); i >= 0 {
						if length >= 0 && i >= length {
							check.errorf(x.Pos(), invalidArg+"index %d out of bounds [0:%d]", i, length)
						} else {
							index = i
							validIndex = true
						}
					}
				}
			}
			eval = kv.Value
		} else if length >= 0 && index >= length {
			check.errorf(e.Pos(), "index %d is out of bounds (>= %d)", index, length)
		} else {
			validIndex = true
		}

		if validIndex {
			if visited[index] {
				check.errorf(e.Pos(), "duplicate index %d in array or slice literal", index)
			}
			visited[index] = true
		}
		index++
		if index > max {
			max = index
		}

		var x operand
		check.exprWithHint(&x, eval, typ)
		check.assignment(&x, typ, "array or slice literal")
	}
	return max
}
