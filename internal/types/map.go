package types

import (
	"go/constant"

	"github.com/rm4n0s/varemara/internal/ast"
)

// Maps (SPEC §5, P16): map[K]V holds its allocator, is read in the order
// in which its keys were added, and makes itself at the first assignment
// to an element of a variable that is nil.

// isMapIndex reports whether e is "m[k]" for a map m, as the checker
// found it: an element of a map, which can be assigned to and has no
// address.
func (check *Checker) isMapIndex(e ast.Expr) bool {
	ix, _ := unparenExpr(e).(*ast.IndexExpr)
	if ix == nil {
		return false
	}
	tv, ok := check.info.Types[ix.X]
	if !ok || tv.Type == nil {
		return false
	}
	_, isMap := tv.Type.Underlying().(*Map)
	return isMap
}

// mapIndex checks "m[k]" for the map m in x: the key can be assigned to
// the type of the keys, and the result is a value of the type of the
// elements, the zero value for a key that the map does not have.
func (check *Checker) mapIndex(x *operand, e *ast.IndexExpr, m *Map) {
	x.mode = invalid
	if len(e.Indices) != 1 {
		check.use(e.Indices...)
		check.errorf(e.Indices[1].Pos(), invalidOp+"more than one index")
		return
	}
	var key operand
	check.exprFor(&key, e.Indices[0], m.key) // a route of one step, where the keys are routes
	check.assignment(&key, m.key, "map index")
	if key.mode == invalid {
		return
	}
	x.mode = value
	x.typ = m.elem
}

// builtinDelete checks "delete(m, k)".
func (check *Checker) builtinDelete(x *operand, e *ast.CallExpr) exprKind {
	x.mode = invalid
	if !check.argCount(e, "delete", 2, 2) {
		return statement
	}
	check.hasCall = true
	var m, key operand
	check.expr(&m, e.Args[0])
	var keyType Type
	if m.mode != invalid {
		if mt, isMap := m.typ.Underlying().(*Map); isMap {
			keyType = mt.key
		}
	}
	check.exprFor(&key, e.Args[1], keyType) // a route of one step, where the keys are routes
	if m.mode == invalid || key.mode == invalid {
		return statement
	}
	mt, _ := m.typ.Underlying().(*Map)
	if mt == nil {
		check.errorf(m.Pos(), invalidArg+"%s for built-in delete: delete takes a map and a key", &m)
		return statement
	}
	check.assignment(&key, mt.key, "argument to delete")
	if key.mode == invalid {
		return statement
	}
	x.mode = novalue
	return statement
}

// makeMap checks the arguments of "make(map[K]V, ...)" after the type: a
// number of entries to have room for and an allocator, each of which may
// be left out.
func (check *Checker) makeMap(x *operand, e *ast.CallExpr, T Type) exprKind {
	rest := e.Args[1:]
	if len(rest) > 2 {
		check.use(rest...)
		check.errorf(e.Pos(), invalidOp+"%s expects 1 to 3 arguments (the type, then a number of entries and an allocator); found %d", ExprString(e), len(e.Args))
		return expression
	}
	ops := make([]operand, len(rest))
	for i, arg := range rest {
		check.expr(&ops[i], arg)
	}
	sizes := ops
	var alloc *operand
	if n := len(ops); n > 0 && (n == 2 || !isSize(&ops[n-1])) {
		alloc = &ops[n-1]
		sizes = ops[:n-1]
	}
	ok := true
	for i := range sizes {
		ok = check.isValidIndex(&sizes[i], "size") && ok
	}
	if alloc != nil {
		ok = check.allocatorArg(alloc, "make") && ok
	}
	if !ok {
		return expression
	}
	x.mode = value
	x.typ = T
	return expression
}

// mapLit checks the elements of a literal of the map type m: each is
// "key: value", and a constant key stands once. A literal with elements
// is the assignments that it stands for, so it takes its memory from the
// allocator of the context (SPEC §11.3); an empty one is a nil map.
func (check *Checker) mapLit(e *ast.CompositeLit, m *Map) {
	seen := map[string]bool{}
	for _, elt := range e.Elts {
		kv, _ := elt.(*ast.KeyValueExpr)
		if kv == nil {
			check.use(elt)
			check.errorf(elt.Pos(), "missing key in map literal")
			continue
		}
		var key operand
		check.exprWithHint(&key, kv.Key, m.key)
		check.assignment(&key, m.key, "map literal")
		if key.mode == constant_ && key.val != nil && key.val.Kind() != constant.Unknown {
			// A constant key: 1 and 1.0 are the same key of a map
			// of floats, and "a" is not the key 'a' of a map of any.
			id := key.typ.String() + " " + key.val.ExactString()
			if seen[id] {
				check.errorf(kv.Key.Pos(), "duplicate key %s in map literal", ExprString(kv.Key))
			}
			seen[id] = true
		}
		var val operand
		check.exprWithHint(&val, kv.Value, m.elem)
		check.assignment(&val, m.elem, "map literal")
	}
}
