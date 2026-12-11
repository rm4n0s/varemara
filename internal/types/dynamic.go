package types

import (
	"go/constant"

	"github.com/rm4n0s/varemara/internal/ast"
)

// Dynamic arrays (SPEC §5, P10): [dynamic]T grows with append and
// remembers the allocator that gave it memory. append stands only where
// its result goes back into its first argument, "a = append(a, x)", and
// "a = a[:n]" sets the length of a.

// appendCall returns the call of the builtin append that e is, or nil.
func (check *Checker) appendCall(e ast.Expr) *ast.CallExpr {
	call, _ := unparenExpr(e).(*ast.CallExpr)
	if call == nil {
		return nil
	}
	id, _ := unparenExpr(call.Fun).(*ast.Ident)
	if id == nil {
		return nil
	}
	if b, ok := check.lookup(id).(*Builtin); ok && b.id == builtinAppend {
		return call
	}
	return nil
}

// samePlace reports whether a and b are written the same, which is what
// "the same variable or field" means for append and for "a = a[:n]". The
// expression is worked out once.
func samePlace(a, b ast.Expr) bool {
	return ExprString(unparenExpr(a)) == ExprString(unparenExpr(b))
}

// builtinAppend checks "append(a, x, y)" and "append(a, s...)", which
// stand on the right of "a = ". dst is that left side, or nil when the
// call stands anywhere else.
func (check *Checker) builtinAppend(x *operand, e *ast.CallExpr, dst ast.Expr) exprKind {
	x.mode = invalid
	check.hasCall = true
	if len(e.Args) == 0 {
		check.errorf(e.Rparen, "not enough arguments for append (expected 1 or more, found 0)")
		return expression
	}
	var a operand
	check.expr(&a, e.Args[0])
	rest := e.Args[1:]
	if a.mode == invalid {
		check.use(rest...)
		return expression
	}
	dyn, _ := a.typ.Underlying().(*Dynamic)
	if dyn == nil {
		check.use(rest...)
		why := "append grows a dynamic array, a [dynamic]T"
		if _, isSlice := a.typ.Underlying().(*Slice); isSlice {
			why = "a slice is a view and does not grow; append grows a dynamic array, a [dynamic]T (SPEC §5)"
		}
		check.errorf(a.Pos(), invalidArg+"%s for built-in append: %s", &a, why)
		return expression
	}
	if check.packedAddress(e.Args[0], a.typ, "append to") {
		check.use(rest...)
		return expression
	}
	ok := true
	if dst == nil || !samePlace(dst, e.Args[0]) {
		check.errorf(e.Pos(), "append: the result must be assigned to its first argument, in a statement of its own: a = append(a, x)")
		ok = false
	}

	if e.Ellipsis.IsValid() {
		// "append(a, s...)": the elements of one slice, dynamic array
		// or, for bytes, string.
		if len(rest) != 1 {
			check.use(rest...)
			check.errorf(e.Ellipsis, invalidOp+"append with ... takes one value after the array: append(a, s...)")
			return expression
		}
		var s operand
		check.expr(&s, rest[0])
		if s.mode == invalid {
			return expression
		}
		var elem Type
		switch t := s.typ.Underlying().(type) {
		case *Slice:
			elem = t.elem
		case *Dynamic:
			elem = t.elem
		case *Basic:
			if isString(t) {
				elem = byteType
				check.convertUntyped(&s, Typ[String])
			}
		}
		if elem == nil {
			check.errorf(s.Pos(), invalidArg+"%s for built-in append: what stands before ... is a slice or a dynamic array", &s)
			return expression
		}
		if !Identical(elem, dyn.elem) {
			check.errorf(s.Pos(), invalidArg+"%s for built-in append: its elements are %s, and those of %s are %s", &s, elem, ExprString(e.Args[0]), dyn.elem)
			return expression
		}
	} else {
		for _, arg := range rest {
			var v operand
			check.exprFor(&v, arg, dyn.elem)
			check.assignment(&v, dyn.elem, "argument to append")
			ok = ok && v.mode != invalid
		}
	}
	if !ok {
		return expression
	}
	x.mode = value
	x.typ = a.typ
	return expression
}

// setsLength reports whether "lhs = rhs" is the statement that sets the
// length of a dynamic array, "a = a[:n]", and checks it then: the same
// array on both sides, no lower bound and no third index. Any other slice
// expression that is assigned to a dynamic array is refused here too. T
// is the type of lhs.
func (check *Checker) setsLength(lhs, rhs ast.Expr, T Type) bool {
	if T == nil {
		return false
	}
	if _, isDyn := T.Underlying().(*Dynamic); !isDyn {
		return false
	}
	s, _ := unparenExpr(rhs).(*ast.SliceExpr)
	if s == nil {
		return false
	}
	var x operand
	check.expr(&x, rhs)
	if x.mode == invalid {
		return true
	}
	if !samePlace(lhs, s.X) || s.Low != nil || s.Max != nil || s.High == nil {
		check.errorf(rhs.Pos(), "cannot assign the slice %s to the dynamic array %s: a slice is a view of memory, and a dynamic array has its own; only %s = %s[:n] is allowed, which sets its length (SPEC §5)", ExprString(rhs), ExprString(lhs), ExprString(lhs), ExprString(lhs))
	}
	return true
}

// makeDynamic checks the arguments of "make([dynamic]T, ...)" after the
// type: a length, a capacity and an allocator, each of which may be left
// out from the left: no length means none of the two numbers.
func (check *Checker) makeDynamic(x *operand, e *ast.CallExpr, T Type) exprKind {
	rest := e.Args[1:]
	if len(rest) > 3 {
		check.use(rest...)
		check.errorf(e.Pos(), invalidOp+"%s expects 1 to 4 arguments (the type, then a length, a capacity and an allocator); found %d", ExprString(e), len(e.Args))
		return expression
	}
	ops := make([]operand, len(rest))
	for i, arg := range rest {
		check.expr(&ops[i], arg)
	}
	sizes := ops
	var alloc *operand
	if n := len(ops); n > 0 && (n == 3 || !isSize(&ops[n-1])) {
		alloc = &ops[n-1]
		sizes = ops[:n-1]
	}
	ok := true
	consts := [2]int64{-1, -1}
	for i := range sizes {
		what := "length"
		if i == 1 {
			what = "capacity"
		}
		if !check.isValidIndex(&sizes[i], what) {
			ok = false
			continue
		}
		if sizes[i].mode == constant_ {
			if v, exact := constant.Int64Val(sizes[i].val); exact {
				consts[i] = v
			}
		}
	}
	if ok && len(sizes) == 2 && consts[0] >= 0 && consts[1] >= 0 && consts[0] > consts[1] {
		check.errorf(sizes[0].Pos(), invalidArg+"length and capacity swapped")
		ok = false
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
