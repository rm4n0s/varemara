package types

import (
	"go/constant"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/token"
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

	if id == builtinVector {
		return check.vectorCall(x, e, x.vec)
	}
	if builtins[id].method {
		return check.errorMethod(x, e, id)
	}
	switch id {
	case builtinNew:
		return check.builtinNew(x, e)
	case builtinMake:
		return check.builtinMake(x, e)
	case builtinFree:
		return check.builtinFree(x, e)
	case builtinClone:
		return check.builtinClone(x, e)
	case builtinHere:
		return check.builtinHere(x, e)
	case builtinBranch:
		// As a statement of its own it never comes here (branchName).
		check.use(e.Args...)
		check.errorf(e.Pos(), "branch is a statement of its own: it names the step of its function from there on (SPEC §8.3)")
		return statement
	case builtinFreeAll:
		return check.builtinFreeAll(x, e)
	case builtinDelete:
		return check.builtinDelete(x, e)
	case builtinMin, builtinMax:
		check.builtinMinMax(x, e, id)
		return expression
	case builtinComplex:
		check.builtinComplex(x, e)
		return expression
	case builtinReal, builtinImag:
		check.builtinRealImag(x, e, id)
		return expression
	case builtinClear:
		if !nargs(1) {
			return statement
		}
		check.builtinClear(x, e)
		return statement
	case builtinAppend:
		dst := check.appendDst
		check.appendDst = nil
		return check.builtinAppend(x, e, dst)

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
				// The number of bytes; a constant for a constant.
				mode = value
				if x.mode == constant_ {
					mode = constant_
					val = constant.MakeInt64(int64(len(constant.StringVal(x.val))))
				}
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
			mode = value
		case *Map:
			if id == builtinLen {
				mode = value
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
		// The elements of a slice or of a dynamic array.
		elemOf := func(t Type) Type {
			switch u := t.Underlying().(type) {
			case *Slice:
				return u.elem
			case *Dynamic:
				return u.elem
			}
			return nil
		}
		d, s := elemOf(dst.typ), elemOf(src.typ)
		if d == nil || s == nil {
			check.errorf(e.Pos(), invalidArg+"copy expects slice arguments; found %s and %s", &dst, &src)
			return statement
		}
		if !Identical(d, s) {
			check.errorf(e.Pos(), invalidArg+"arguments to copy %s and %s have different element types %s and %s", &dst, &src, d, s)
			return statement
		}
		x.mode = value
		x.typ = Typ[Int]
		return statement
	}

	switch id {
	case builtinPanic:
		// panic(message): the program ends (SPEC §7).
		if !nargs(1) {
			return statement
		}
		check.hasCall = true
		check.isPanic[e] = true
		check.expr(x, e.Args[0])
		check.assignment(x, Typ[String], "argument to panic")
		x.mode = novalue
		return statement

	case builtinPrint, builtinPrintln:
		// Any number of values, each of a type that the runtime can
		// write without allocating (SPEC §4.4).
		if e.Ellipsis.IsValid() {
			check.use(e.Args...)
			check.errorf(e.Ellipsis, invalidOp+"invalid use of ... with built-in %s", name)
			return statement
		}
		check.hasCall = true
		// As for a function, one call with several results gives all
		// the values: "println(f())".
		for _, a := range check.exprList(e.Args) {
			check.assignment(a, nil, "argument to "+name)
			if a.mode == invalid {
				continue
			}
			switch u := a.typ.Underlying().(type) {
			case *Struct, *Array, *Tuple:
				check.errorf(a.Pos(), invalidArg+"%s for built-in %s: a struct or an array is printed field by field", a, name)
			case *Vector, *Mask:
				check.errorf(a.Pos(), invalidArg+"%s for built-in %s: a vector is printed element by element, or with fmt", a, name)
			case *Basic:
				if u.info&(IsFloat|IsComplex) != 0 && !check.info.PrintsFloat.IsValid() {
					check.info.PrintsFloat = a.Pos()
				}
			}
		}
		x.mode = novalue
		return statement

	case builtinSizeof, builtinAlignof:
		// unsafe.Sizeof(x), unsafe.Alignof(x): a constant of type uintptr.
		if !nargs(1) {
			return expression
		}
		saved := check.hasCall
		check.expr(x, e.Args[0])
		check.hasCall = saved // the argument is not evaluated
		check.assignment(x, nil, "argument to unsafe."+name)
		if x.mode == invalid {
			return expression
		}
		n := check.conf.Sizes.Sizeof(x.typ)
		if id == builtinAlignof {
			n = check.conf.Sizes.Alignof(x.typ)
		}
		x.mode = constant_
		x.typ = Typ[Uintptr]
		x.val = constant.MakeInt64(n)
		x.expr = e
		return expression

	case builtinOffsetof:
		// unsafe.Offsetof(x.f): where the field f starts in the struct.
		if !nargs(1) {
			return expression
		}
		sel, _ := unparenExpr(e.Args[0]).(*ast.SelectorExpr)
		if sel == nil {
			check.use(e.Args[0])
			check.errorf(e.Args[0].Pos(), invalidArg+"%s is not a selector expression: unsafe.Offsetof takes a field, x.f", ExprString(e.Args[0]))
			return expression
		}
		saved := check.hasCall
		var base operand
		check.expr(&base, sel.X)
		check.expr(x, e.Args[0])
		check.hasCall = saved
		if base.mode == invalid || x.mode == invalid {
			x.mode = invalid
			return expression
		}
		// The offset of a field of an embedded struct is the sum of the
		// offsets along the path, which may follow no pointer (as in Go):
		// a field behind one is not part of the struct.
		offset := int64(-1)
		if s := check.info.Selections[sel]; s != nil {
			steps := s.steps()
			if len(steps) > 0 {
				offset = 0
			}
			for i, step := range steps {
				if i > 0 && step.viaPtr {
					check.errorf(e.Args[0].Pos(), invalidArg+"field %s is embedded via a pointer in %s", sel.Sel.Name, ExprString(sel.X))
					x.mode = invalid
					return expression
				}
				if st, ok := step.strct.Underlying().(*Struct); ok {
					offset += check.conf.Sizes.Offsetsof(st)[step.fieldIdx]
				}
			}
		}
		if offset < 0 {
			check.errorf(e.Args[0].Pos(), invalidArg+"%s is not a field of a struct", ExprString(e.Args[0]))
			x.mode = invalid
			return expression
		}
		x.mode = constant_
		x.typ = Typ[Uintptr]
		x.val = constant.MakeInt64(offset)
		x.expr = e
		return expression

	case builtinAdd:
		// unsafe.Add(p, n): the pointer n bytes after p.
		if !nargs(2) {
			return expression
		}
		var p, n operand
		check.expr(&p, e.Args[0])
		check.expr(&n, e.Args[1])
		check.assignment(&p, Typ[UnsafePointer], "argument to unsafe.Add")
		if n.mode != invalid && isUntyped(n.typ) {
			check.assignment(&n, Typ[Int], "argument to unsafe.Add")
		}
		if p.mode == invalid || n.mode == invalid {
			return expression
		}
		if !isInteger(n.typ) {
			check.errorf(n.Pos(), invalidArg+"%s for unsafe.Add: the number of bytes is an integer", &n)
			return expression
		}
		x.mode = value
		x.typ = Typ[UnsafePointer]
		x.val = nil
		x.expr = e
		return expression

	case builtinFuncAddr:
		// unsafe.FuncAddr(f): the address of a function that C can call.
		if !nargs(1) {
			return expression
		}
		check.funcAddr(x, e)
		return expression

	case builtinLoad:
		// unsafe.Load(p): the value at p, read from the memory each time.
		if !nargs(1) {
			return statement
		}
		check.unsafeLoad(x, e)
		return statement

	case builtinStore:
		// unsafe.Store(p, v): v is written to the memory at p.
		if !nargs(2) {
			return statement
		}
		check.unsafeStore(x, e)
		return statement

	case builtinString:
		// unsafe.String(p, n): the n bytes at p as a string.
		if !nargs(2) {
			return expression
		}
		check.unsafeString(x, e)
		return expression

	case builtinStringData:
		// unsafe.StringData(s): the address of the first byte of s.
		if !nargs(1) {
			return expression
		}
		check.unsafeStringData(x, e)
		return expression
	}

	check.use(e.Args...)
	check.notYet(e.Pos(), "the builtin "+name, builtins[id].step)
	return statement
}

// builtinMinMax checks "min(a, b, ...)" and "max(a, b, ...)": one or more
// values of one ordered type, as Go's (SPEC §4.4). Of constants the result
// is a constant.
func (check *Checker) builtinMinMax(x *operand, e *ast.CallExpr, id builtinID) {
	name := builtins[id].name
	if e.Ellipsis.IsValid() {
		check.use(e.Args...)
		check.errorf(e.Ellipsis, invalidOp+"invalid use of ... with built-in %s", name)
		return
	}
	// As for a function, one call with several results gives all the
	// values: "min(f())".
	args := check.exprList(e.Args)
	if len(args) == 0 {
		check.errorf(e.Rparen, "not enough arguments for %s (expected 1, found 0)", name)
		return
	}

	op := token.Lss
	if id == builtinMax {
		op = token.Gtr
	}
	for i, a := range args {
		if a.mode == invalid {
			x.mode = invalid
			return
		}
		if !isBasic(a.typ, IsOrdered) {
			if isComplex(a.typ) {
				check.errorf(a.Pos(), invalidArg+"%s cannot be ordered: complex numbers have no order", a)
				x.mode = invalid
				return
			}
			check.errorf(a.Pos(), invalidArg+"%s cannot be ordered", a)
			x.mode = invalid
			return
		}
		if i == 0 {
			*x = *a
			continue
		}
		previous := x.typ
		if !check.matchTypes(x, a) {
			check.errorf(a.Pos(), invalidArg+"mismatched types %s (previous argument) and %s (type of %s)", previous, a.typ, ExprString(a.expr))
			x.mode = invalid
			return
		}
		if x.mode == invalid || a.mode == invalid {
			x.mode = invalid
			return
		}
		if !Identical(x.typ, a.typ) {
			check.errorf(a.Pos(), invalidArg+"mismatched types %s (previous argument) and %s (type of %s)", x.typ, a.typ, ExprString(a.expr))
			x.mode = invalid
			return
		}
		if x.mode == constant_ && a.mode == constant_ {
			if x.val.Kind() == constant.Unknown || a.val.Kind() == constant.Unknown {
				x.val = constant.MakeUnknown()
			} else if constant.Compare(a.val, goToken(op), x.val) {
				*x = *a
			}
		} else {
			x.mode = value
		}
	}

	if x.mode != constant_ {
		x.mode = value
		// A value has a type: an untyped one takes its default type.
		check.assignment(x, nil, "argument to built-in "+name)
		if x.mode == invalid {
			return
		}
		check.hasCall = true
	}
	// Every argument gets the type of the result.
	for _, a := range args {
		check.updateExprType(a.expr, x.typ, true)
	}
	x.expr = e
}

// builtinClear checks "clear(x)", of a map, a slice or a dynamic array
// (SPEC §4.4).
func (check *Checker) builtinClear(x *operand, e *ast.CallExpr) {
	check.hasCall = true
	check.expr(x, e.Args[0])
	if x.mode == invalid {
		return
	}
	switch x.typ.Underlying().(type) {
	case *Map, *Slice, *Dynamic:
	default:
		check.errorf(x.Pos(), invalidArg+"cannot clear %s: argument must be a map, a slice or a dynamic array", x)
		x.mode = invalid
		return
	}
	x.mode = novalue
}
