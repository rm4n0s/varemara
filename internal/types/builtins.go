package types

import (
	"go/constant"

	"github.com/rm4n0s/varemara/internal/ast"
)

// builtinCall checks a call of the predeclared function id. x is the
// result. It says what the call is as a statement.
func (check *Checker) builtinCall(x *operand, e *ast.CallExpr, id builtinID) exprKind {
	name := builtins[id].name
	x.mode = invalid
	x.expr = e

	// nargs checks the number of arguments.
	nargs := func(want int) bool {
		if e.Ellipsis.IsValid() {
			check.use(e.Args...)
			check.errorf(e.Ellipsis, invalidOp+"invalid use of ... with built-in %s", name)
			return false
		}
		if len(e.Args) == want {
			return true
		}
		check.use(e.Args...)
		qualifier := "not enough"
		pos := e.Rparen
		if len(e.Args) > want {
			qualifier = "too many"
			pos = e.Args[want].Pos()
		}
		check.errorf(pos, "%s arguments for %s (expected %d, found %d)", qualifier, name, want, len(e.Args))
		return false
	}

	switch id {
	case builtinLen, builtinCap:
		if !nargs(1) {
			return expression
		}
		// len of an array is a constant when its argument calls nothing.
		savedCall := check.hasCall
		check.hasCall = false
		check.expr(x, e.Args[0])
		argCalls := check.hasCall
		check.hasCall = savedCall || argCalls
		if x.mode == invalid {
			return expression
		}

		mode := invalid
		var val constant.Value
		arrayLen := func(arr *Array) {
			mode = value
			if !argCalls && arr.len >= 0 {
				mode = constant_
				val = constant.MakeInt64(arr.len)
			}
		}
		switch t := x.typ.Underlying().(type) {
		case *Basic:
			if isString(t) && id == builtinLen {
				check.notYet(e.Pos(), "len of a string", "4.6")
				x.mode = invalid
				return expression
			}
		case *Array:
			arrayLen(t)
		case *Pointer:
			if arr, _ := t.base.Underlying().(*Array); arr != nil {
				arrayLen(arr)
			}
		case *Slice:
			mode = value
		case *Dynamic:
			check.notYet(e.Pos(), name+" of a dynamic array", "5.3")
			x.mode = invalid
			return expression
		case *Map:
			if id == builtinLen {
				check.notYet(e.Pos(), "len of a map", "5.4")
				x.mode = invalid
				return expression
			}
		}
		if mode == invalid {
			check.errorf(x.Pos(), invalidArg+"%s for built-in %s", x, name)
			x.mode = invalid
			return expression
		}
		x.mode = mode
		x.typ = Typ[Int]
		x.val = val
		x.expr = e
		return expression

	case builtinCopy:
		if !nargs(2) {
			return statement
		}
		check.hasCall = true
		var dst, src operand
		check.expr(&dst, e.Args[0])
		check.expr(&src, e.Args[1])
		if dst.mode == invalid || src.mode == invalid {
			return statement
		}
		if _, isDyn := dst.typ.Underlying().(*Dynamic); isDyn {
			check.notYet(e.Pos(), "copy to a dynamic array", "5.3")
			return statement
		}
		if _, isDyn := src.typ.Underlying().(*Dynamic); isDyn {
			check.notYet(e.Pos(), "copy from a dynamic array", "5.3")
			return statement
		}
		d, _ := dst.typ.Underlying().(*Slice)
		s, _ := src.typ.Underlying().(*Slice)
		if d == nil || s == nil {
			check.errorf(e.Pos(), invalidArg+"copy expects slice arguments; found %s and %s", &dst, &src)
			return statement
		}
		if !Identical(d.elem, s.elem) {
			check.errorf(e.Pos(), invalidArg+"arguments to copy %s and %s have different element types %s and %s", &dst, &src, d.elem, s.elem)
			return statement
		}
		x.mode = value
		x.typ = Typ[Int]
		return statement
	}

	check.use(e.Args...)
	check.notYet(e.Pos(), "the builtin "+name, builtins[id].step)
	return statement
}
