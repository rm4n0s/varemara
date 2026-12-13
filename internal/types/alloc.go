package types

import (
	"go/constant"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/token"
)

// Allocating and freeing (SPEC §11.2): new, make, free and freeAll, the
// two-value forms of new and make, defer, and the address of a variable
// that a function returns.

// argCount checks that the call e of the builtin name has between min and
// max arguments and no "...".
func (check *Checker) argCount(e *ast.CallExpr, name string, min, max int) bool {
	if e.Ellipsis.IsValid() {
		check.use(e.Args...)
		check.errorf(e.Ellipsis, invalidOp+"invalid use of ... with built-in %s", name)
		return false
	}
	n := len(e.Args)
	if n >= min && n <= max {
		return true
	}
	check.use(e.Args...)
	qualifier, pos := "not enough", e.Rparen
	if n > max {
		qualifier, pos = "too many", e.Args[max].Pos()
	}
	if min == max {
		check.errorf(pos, "%s arguments for %s (expected %d, found %d)", qualifier, name, min, n)
		return false
	}
	check.errorf(pos, "%s arguments for %s (expected %d to %d, found %d)", qualifier, name, min, max, n)
	return false
}

// allocatorArg checks x, the argument of the builtin name that names the
// allocator: a value that can be assigned to mem.Allocator.
func (check *Checker) allocatorArg(x *operand, name string) bool {
	if x.mode == invalid {
		return false
	}
	T := check.allocatorType(x.Pos(), "an allocator for "+name)
	if T == nil {
		return false
	}
	check.assignment(x, T, "argument to "+name)
	return x.mode != invalid
}

// builtinNew checks "new(T)" and "new(T, a)": a pointer to a new T, whose
// memory comes from a, or from context.allocator.
func (check *Checker) builtinNew(x *operand, e *ast.CallExpr) exprKind {
	x.mode = invalid
	if !check.argCount(e, "new", 1, 2) {
		return expression
	}
	check.hasCall = true
	T := check.varType(e.Args[0])
	ok := isValid(T)
	if len(e.Args) == 2 {
		var a operand
		check.expr(&a, e.Args[1])
		ok = check.allocatorArg(&a, "new") && ok
	}
	if !ok {
		return expression
	}
	x.mode = value
	x.typ = &Pointer{base: T}
	return expression
}

// builtinMake checks "make([]T, n)", "make([]T, n, cap)" and both with an
// allocator as the last argument. An argument after the length is the
// capacity when it is a number, and the allocator otherwise.
func (check *Checker) builtinMake(x *operand, e *ast.CallExpr) exprKind {
	x.mode = invalid
	if e.Ellipsis.IsValid() {
		check.use(e.Args...)
		check.errorf(e.Ellipsis, invalidOp+"invalid use of ... with built-in make")
		return expression
	}
	if len(e.Args) == 0 {
		check.errorf(e.Rparen, "not enough arguments for make (expected 2 to 4, found 0)")
		return expression
	}
	check.hasCall = true
	T := check.varType(e.Args[0])
	rest := e.Args[1:]
	if !isValid(T) {
		check.use(rest...)
		return expression
	}
	switch T.Underlying().(type) {
	case *Slice:
	case *Dynamic:
		return check.makeDynamic(x, e, T)
	case *Map:
		return check.makeMap(x, e, T)
	default:
		check.use(rest...)
		check.errorf(e.Args[0].Pos(), invalidArg+"cannot make %s: make makes a slice, a dynamic array or a map", T)
		return expression
	}
	if len(rest) < 1 || len(rest) > 3 {
		check.use(rest...)
		check.errorf(e.Pos(), invalidOp+"%s expects 2 to 4 arguments (the type, the length, then a capacity, an allocator or both); found %d", ExprString(e), len(e.Args))
		return expression
	}

	ops := make([]operand, len(rest))
	for i, arg := range rest {
		check.expr(&ops[i], arg)
	}
	sizes := ops
	var alloc *operand
	if last := &ops[len(ops)-1]; len(ops) == 3 || len(ops) == 2 && !isSize(last) {
		alloc = last
		sizes = ops[:len(ops)-1]
	}
	ok := true
	consts := make([]int64, len(sizes))
	for i := range sizes {
		what := "length"
		if i == 1 {
			what = "capacity"
		}
		consts[i] = -1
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

// isSize reports whether x is the capacity of a make and not its
// allocator: a number. An argument that is wrong in itself counts as one,
// so that it is not reported twice.
func isSize(x *operand) bool {
	if x.mode == invalid {
		return true
	}
	return isNumeric(x.typ)
}

// builtinFree checks "free(x)" and "free(x, a)": x is a pointer from new,
// a slice from make or a string, whose memory goes back to a, or to
// context.allocator, or a value that holds its allocator (SPEC §11.2).
// "free(nil)" does nothing.
func (check *Checker) builtinFree(x *operand, e *ast.CallExpr) exprKind {
	x.mode = invalid
	if !check.argCount(e, "free", 1, 2) {
		return statement
	}
	check.hasCall = true
	var v operand
	check.expr(&v, e.Args[0])
	ok := v.mode != invalid
	if ok && !v.isNil() {
		refused := func(why string) {
			check.errorf(v.Pos(), invalidArg+"%s for built-in free: %s", &v, why)
			ok = false
		}
		const takes = "free takes a pointer from new, a slice from make, a string, a dynamic array, a map, a cloned function, a place or an error"
		switch t := v.typ.Underlying().(type) {
		case *Pointer, *Slice:
		case *Dynamic:
			// It goes back to the allocator that it holds, and the
			// variable is left empty.
			switch {
			case len(e.Args) == 2:
				check.use(e.Args[1])
				check.errorf(e.Args[1].Pos(), invalidArg+"free of the dynamic array %s takes no allocator: the array holds the one that gave it its memory", ExprString(e.Args[0]))
				return statement
			case v.mode != variable:
				refused("free leaves a dynamic array empty, so it needs a variable or a field")
			case check.packedAddress(e.Args[0], v.typ, "free"):
				ok = false
			}
		case *Map:
			// It goes back to the allocator that it holds.
			if len(e.Args) == 2 {
				check.use(e.Args[1])
				check.errorf(e.Args[1].Pos(), invalidArg+"free of the map %s takes no allocator: the map holds the one that gave it its memory", ExprString(e.Args[0]))
				return statement
			}
			// A map in a variable is left nil, through its address.
			if v.mode == variable && check.packedAddress(e.Args[0], v.typ, "free") {
				ok = false
			}
		case *Signature:
			// A clone goes back to the allocator that it holds; any
			// other function value has nothing to give back.
			if len(e.Args) == 2 {
				check.use(e.Args[1])
				check.errorf(e.Args[1].Pos(), invalidArg+"free of the function %s takes no allocator: a clone holds the one that gave it its memory", ExprString(e.Args[0]))
				return statement
			}
		case *Basic:
			switch t.kind {
			case String, UntypedString:
				// Its bytes go back as those of a slice do. The bytes
				// of a constant are in the program.
				if v.mode == constant_ {
					refused("a constant string is no memory of an allocator")
				}
			case Error:
				// It goes back to the allocator that it holds, and a
				// variable is left nil (SPEC §9.6).
				if len(e.Args) == 2 {
					check.use(e.Args[1])
					check.errorf(e.Args[1].Pos(), invalidArg+"free of the error %s takes no allocator: the error holds the one that gave it its memory", ExprString(e.Args[0]))
					return statement
				}
				if !check.kept(check.unconverted(e.Args[0]), "free") {
					ok = false
				}
			case Place:
				// It goes back to the allocator that it holds.
				if len(e.Args) == 2 {
					check.use(e.Args[1])
					check.errorf(e.Args[1].Pos(), invalidArg+"free of the place %s takes no allocator: the place holds the one that gave it its memory", ExprString(e.Args[0]))
					return statement
				}
			case UnsafePointer:
				refused("an unsafe.Pointer does not say what it points to; call the Free of its allocator")
			default:
				refused(takes)
			}
		default:
			refused(takes)
		}
	}
	if len(e.Args) == 2 {
		var a operand
		check.expr(&a, e.Args[1])
		ok = check.allocatorArg(&a, "free") && ok
	}
	if ok {
		x.mode = novalue
	}
	return statement
}

// builtinFreeAll checks "freeAll(a)": everything that the allocator a
// gave out goes back at once.
func (check *Checker) builtinFreeAll(x *operand, e *ast.CallExpr) exprKind {
	x.mode = invalid
	if !check.argCount(e, "freeAll", 1, 1) {
		return statement
	}
	check.hasCall = true
	var a operand
	check.expr(&a, e.Args[0])
	if check.allocatorArg(&a, "freeAll") {
		x.mode = novalue
	}
	return statement
}

// allocates returns the call of new, make, clone or here that e is, or
// nil: the expressions that have a second value, which says whether
// there was memory (SPEC §11.2, P12).
func (check *Checker) allocates(e ast.Expr) *ast.CallExpr {
	call, _ := unparenExpr(e).(*ast.CallExpr)
	if call == nil {
		return nil
	}
	id, _ := unparenExpr(call.Fun).(*ast.Ident)
	if id == nil {
		return nil
	}
	if b, ok := check.lookup(id).(*Builtin); ok && (b.id == builtinNew || b.id == builtinMake || b.id == builtinClone || b.id == builtinHere) {
		return call
	}
	return nil
}

// builtinClone checks "clone(f)" and "clone(f, a)" (SPEC §5.2): a
// function value of the type of f that has its own copies of the
// variables that f uses of the place that made it, in one block of a, or
// of context.allocator.
func (check *Checker) builtinClone(x *operand, e *ast.CallExpr) exprKind {
	x.mode = invalid
	if !check.argCount(e, "clone", 1, 2) {
		return expression
	}
	check.hasCall = true
	var f operand
	check.expr(&f, e.Args[0])
	ok := f.mode != invalid
	if ok {
		if _, isFunc := f.typ.Underlying().(*Signature); !isFunc || f.isNil() {
			check.errorf(f.Pos(), invalidArg+"%s for built-in clone: clone copies what a function value uses of the place that made it", &f)
			ok = false
		}
	}
	if len(e.Args) == 2 {
		var a operand
		check.expr(&a, e.Args[1])
		ok = check.allocatorArg(&a, "clone") && ok
	}
	if !ok {
		return expression
	}
	x.mode = value
	x.typ = f.typ
	return expression
}

// deferStmt checks "defer f(x)" (SPEC §7): a call, of a function, a
// method, a function value or a builtin that can stand as a statement.
// The call runs when the block around the statement ends.
func (check *Checker) deferStmt(s *ast.DeferStmt) {
	call, ok := s.Call.(*ast.CallExpr)
	if !ok {
		// The parser reported what stands there.
		check.use(s.Call)
		return
	}
	var x operand
	kind := check.rawExpr(&x, call)
	if x.mode == invalid {
		return
	}
	switch kind {
	case conversion:
		check.errorf(x.Pos(), "defer requires function call, not conversion")
	case expression:
		check.errorf(x.Pos(), "defer discards result of %s", &x)
	}
}

// returnedAddress reports a return statement that returns the address of
// a variable of the function being checked, or a view of one: the
// variable is gone when the function has returned (SPEC §11.2). A literal
// is a hidden variable of the function, so the address of one and a slice
// literal are reported too, and so is a slice of an array of the function
// (returnedSlice).
// Only what the return statement itself writes is seen; a pointer or a
// slice that leaves the function another way is not. A slice of a literal
// of an array is reported by sliceExpr, which finds it without an address.
func (check *Checker) returnedAddress(s *ast.ReturnStmt) {
	if check.sig == nil {
		return
	}
	for _, e := range s.Results {
		switch x := unparenExpr(e).(type) {
		case *ast.UnaryExpr:
			if x.Op != token.And {
				continue
			}
			if lit, ok := unparenExpr(x.X).(*ast.CompositeLit); ok {
				check.errorf(e.Pos(), "cannot return the address of a literal: the literal is a variable of this function, which is gone after the return (SPEC §11.2); take the memory from an allocator: p := new(%s); *p = %s; return p", check.literalType(lit), ExprString(lit))
				continue
			}
			if v := check.localRoot(x.X); v != nil {
				check.errorf(e.Pos(), "cannot return the address of %s: %s is a variable of this function, which is gone after the return (SPEC §11.2); take the memory from an allocator with new", ExprString(x.X), v.name)
			}
		case *ast.CompositeLit:
			if _, ok := check.underlyingOf(x).(*Slice); ok {
				check.errorf(e.Pos(), "cannot return a slice literal: its elements are a variable of this function, which is gone after the return (SPEC §11.2); take the memory from an allocator with make")
			}
		case *ast.SliceExpr:
			check.returnedSlice(e, x)
		}
	}
}

// returnedSlice reports the result e of a return statement, the slice
// expression x, when it is a view of an array of the function being
// checked: of a variable or a literal that is sliced itself, or through
// the address of it that is written in front, "(&a)[:]".
func (check *Checker) returnedSlice(e ast.Expr, x *ast.SliceExpr) {
	operand := x.X
	switch t := check.underlyingOf(x.X).(type) {
	case *Array:
	case *Pointer:
		if _, ok := t.Elem().Underlying().(*Array); !ok {
			return
		}
		u, ok := unparenExpr(x.X).(*ast.UnaryExpr)
		if !ok || u.Op != token.And {
			return // what a pointer leads to is not looked at
		}
		if _, ok := unparenExpr(u.X).(*ast.CompositeLit); ok {
			check.errorf(e.Pos(), "cannot return a slice of a literal: the literal is a variable of this function, which is gone after the return (SPEC §11.2); take the memory from an allocator with make")
			return
		}
		operand = unparenExpr(u.X)
	default:
		return
	}
	if v := check.localRoot(operand); v != nil {
		check.errorf(e.Pos(), "cannot return a slice of %s: %s is a variable of this function, which is gone after the return (SPEC §11.2); take the memory from an allocator with make", ExprString(operand), v.name)
	}
}

// underlyingOf returns the underlying type that was recorded for the
// expression e, or nil when none was.
func (check *Checker) underlyingOf(e ast.Expr) Type {
	if tv, ok := check.info.Types[e]; ok && tv.Type != nil {
		return tv.Type.Underlying()
	}
	return nil
}

// isReturned reports whether e, without its parentheses, is one of the
// results of the return statement that is being checked.
func (check *Checker) isReturned(e ast.Expr) bool {
	for _, r := range check.returning {
		if unparenExpr(r) == e {
			return true
		}
	}
	return false
}

// literalType writes the type of the composite literal lit for a message.
func (check *Checker) literalType(lit *ast.CompositeLit) string {
	if tv, ok := check.info.Types[lit]; ok && tv.Type != nil && isValid(tv.Type) {
		return TypeString(tv.Type, check.qualifier)
	}
	return "T"
}

// localRoot returns the variable of the function being checked that the
// place e is a part of: x for "x", "x.f" and "x[i]" of an array, but not
// for what a pointer or a slice in x leads to.
func (check *Checker) localRoot(e ast.Expr) *Var {
	for {
		switch x := unparenExpr(e).(type) {
		case *ast.Ident:
			v, _ := check.info.Uses[x].(*Var)
			if v == nil || v.isField || funcScope(v.parent) != check.sig.scope {
				return nil
			}
			return v
		case *ast.SelectorExpr:
			sel := check.info.Selections[x]
			if sel == nil || sel.Indirect() || sel.Method() != nil || sel.Obj() == nil {
				return nil
			}
			e = x.X
		case *ast.IndexExpr:
			tv, ok := check.info.Types[x.X]
			if !ok || tv.Type == nil {
				return nil
			}
			if _, isArray := tv.Type.Underlying().(*Array); !isArray {
				return nil
			}
			e = x.X
		default:
			return nil
		}
	}
}
