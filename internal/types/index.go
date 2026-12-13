package types

import (
	"go/constant"

	"github.com/rm4n0s/varemara/internal/ast"
)

// invalidArg starts the message of an argument or an index that its
// operation does not allow.
const invalidArg = "invalid argument: "

// indexExpr checks "x[i]".
func (check *Checker) indexExpr(x *operand, e *ast.IndexExpr) {
	check.exprOrType(x, e.X)
	switch x.mode {
	case invalid:
		check.use(e.Indices...)
		return
	case typexpr:
		// "Stack[int]" where an expression may stand: in a conversion,
		// a literal, a method of the type.
		if gt, ok := x.typ.(*GenericType); ok {
			g := gt.obj.generic
			targs := check.typeArgs(e.Indices)
			x.mode = invalid
			if len(e.Indices) != len(g.names) {
				check.errorf(e.Lbrack, "got %d type arguments but %s has %d type parameters", len(e.Indices), gt.obj.name, len(g.names))
				return
			}
			if targs == nil {
				return
			}
			if named := check.typeInstance(gt.obj, targs, e.Pos()); named != nil {
				x.mode = typexpr
				x.typ = named
			}
			return
		}
		check.use(e.Indices...)
		check.errorf(e.Lbrack, "%s is not a generic type: it takes no type arguments", x.expr)
		x.mode = invalid
		return
	case value:
		if g, ok := x.typ.(*Generic); ok {
			check.instantiate(x, e, g.fn)
			return
		}
		if sig, _ := x.typ.Underlying().(*Signature); sig != nil {
			check.use(e.Indices...)
			check.errorf(e.Lbrack, invalidOp+"%s is not a generic function: it takes no type arguments", x)
			x.mode = invalid
			return
		}
	}

	valid := false
	length := int64(-1) // the length when it is known
	switch typ := x.typ.Underlying().(type) {
	case *Basic:
		if isString(typ) {
			// A byte of the string: a value, never a constant and
			// never something with an address.
			valid = true
			if x.mode == constant_ {
				length = int64(len(constant.StringVal(x.val)))
			}
			x.mode = value
			x.typ = byteType
		}
	case *Array:
		valid = true
		length = typ.len
		if x.mode != variable {
			x.mode = value
		}
		x.typ = typ.elem
	case *Vector:
		// An element of a vector: of a variable it can be assigned to
		// (lhsVar), and it never has an address.
		valid = true
		length = int64(typ.n)
		x.mode = value
		x.typ = typ.elem
	case *Pointer:
		if arr, _ := typ.base.Underlying().(*Array); arr != nil {
			valid = true
			length = arr.len
			x.mode = variable
			x.typ = arr.elem
		}
	case *Slice:
		valid = true
		x.mode = variable
		x.typ = typ.elem
	case *Dynamic:
		// An element of the memory of the array, as for a slice.
		valid = true
		x.mode = variable
		x.typ = typ.elem
	case *Map:
		check.mapIndex(x, e, typ)
		return
	}

	if !valid {
		check.errorf(x.Pos(), invalidOp+"cannot index %s", x)
		check.use(e.Indices...)
		x.mode = invalid
		return
	}
	if len(e.Indices) != 1 {
		check.errorf(e.Indices[1].Pos(), invalidOp+"more than one index")
		check.use(e.Indices...)
		x.mode = invalid
		return
	}
	check.index(e.Indices[0], length)
}

// index checks an index expression. A constant index must be below max
// when max is not negative. It returns the value of a constant index, or
// -1.
func (check *Checker) index(index ast.Expr, max int64) int64 {
	var x operand
	check.expr(&x, index)
	if !check.isValidIndex(&x, "index") {
		return -1
	}
	if x.mode != constant_ || x.val.Kind() == constant.Unknown {
		return -1
	}
	v, ok := constant.Int64Val(x.val)
	if !ok {
		return -1
	}
	if max >= 0 && v >= max {
		check.errorf(x.Pos(), invalidArg+"index %s out of bounds [0:%d]", x.val, max)
		return -1
	}
	return v
}

// isValidIndex checks that x can be an index: an integer, and when it is a
// constant not negative and an int.
func (check *Checker) isValidIndex(x *operand, what string) bool {
	if x.mode == invalid {
		return false
	}
	// A constant index without a type is an int.
	check.convertUntyped(x, Typ[Int])
	if x.mode == invalid {
		return false
	}
	if !isInteger(x.typ) {
		check.errorf(x.Pos(), invalidArg+"%s %s must be integer", what, x)
		return false
	}
	if x.mode == constant_ {
		if constant.Sign(x.val) < 0 {
			check.errorf(x.Pos(), invalidArg+"%s %s must not be negative", what, x)
			return false
		}
		if !representableConst(x.val, check, Typ[Int], &x.val) {
			check.errorf(x.Pos(), invalidArg+"%s %s overflows int", what, x)
			return false
		}
	}
	return true
}

// sliceExpr checks "x[lo:hi]" and "x[lo:hi:max]".
func (check *Checker) sliceExpr(x *operand, e *ast.SliceExpr) {
	check.expr(x, e.X)
	if x.mode == invalid {
		check.use(e.Low, e.High, e.Max)
		return
	}

	valid := false
	length := int64(-1)
	switch u := x.typ.Underlying().(type) {
	case *Basic:
		if isString(u) {
			// A view of some of the bytes: a string again.
			if e.Max != nil {
				check.errorf(e.Max.Pos(), invalidOp+"3-index slice of string")
				check.use(e.Low, e.High, e.Max)
				x.mode = invalid
				return
			}
			valid = true
			if x.mode == constant_ {
				length = int64(len(constant.StringVal(x.val)))
			}
			if isUntyped(x.typ) {
				x.typ = Typ[String]
			}
		}
	case *Array:
		valid = true
		length = u.len
		if x.mode != variable {
			if _, lit := unparenExpr(e.X).(*ast.CompositeLit); lit && check.isReturned(e) {
				check.errorf(x.Pos(), "cannot return a slice of a literal: the literal is a variable of this function, which is gone after the return (SPEC §11.2); take the memory from an allocator with make")
			} else {
				check.errorf(x.Pos(), invalidOp+"%s (slice of unaddressable value)", x)
			}
			check.use(e.Low, e.High, e.Max)
			x.mode = invalid
			return
		}
		if check.packedAddress(e.X, u.elem, "slice") {
			check.use(e.Low, e.High, e.Max)
			x.mode = invalid
			return
		}
		x.typ = &Slice{elem: u.elem}
	case *Pointer:
		if arr, _ := u.base.Underlying().(*Array); arr != nil {
			valid = true
			length = arr.len
			x.typ = &Slice{elem: arr.elem}
		}
	case *Slice:
		valid = true // the type stays
	case *Dynamic:
		// A view of the memory of the array: a slice.
		valid = true
		x.typ = &Slice{elem: u.elem}
	}
	if !valid {
		check.errorf(x.Pos(), "cannot slice %s", x)
		check.use(e.Low, e.High, e.Max)
		x.mode = invalid
		return
	}
	x.mode = value

	// The constant indexes: 0 <= lo <= hi <= max <= the length, where it
	// is known.
	var ind [3]int64
	exprs := [3]ast.Expr{e.Low, e.High, e.Max}
	for i, expr := range exprs {
		v := int64(-1)
		switch {
		case expr != nil:
			max := int64(-1)
			if length >= 0 {
				max = length + 1
			}
			if c := check.index(expr, max); c >= 0 {
				v = c
			}
		case i == 0:
			v = 0
		case length >= 0:
			v = length
		}
		ind[i] = v
	}
	for i, lo := range ind[:len(ind)-1] {
		if lo <= 0 {
			continue
		}
		for j, hi := range ind[i+1:] {
			if hi >= 0 && hi < lo {
				check.errorf(exprs[i+1+j].Pos(), "invalid slice indices: %d < %d", hi, lo)
				return // one diagnostic
			}
		}
	}
}
