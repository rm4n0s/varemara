package lower

import (
	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/types"
)

// new, make, free and freeAll (SPEC §11.2). Each is a call of a function
// of the runtime with an allocator: the one that the program names as the
// last argument, or the one of the context.

// allocatorType returns the type mem.Allocator of the program, which the
// runtime declares, or nil for a piece of a program without a runtime.
func (l *lowerer) allocatorType() types.Type {
	if l.runtimePkg == nil {
		return nil
	}
	if obj, ok := l.runtimePkg.Scope().Lookup("Allocator").(*types.TypeName); ok {
		return obj.Type()
	}
	return nil
}

// allocator returns the allocator of the call e of a builtin: the value
// of the argument arg, or context.allocator when the call names none. A
// deferred free reads context.allocator at its defer statement.
func (l *lowerer) allocator(e *ast.CallExpr, arg ast.Expr) Expr {
	if arg != nil {
		if want := l.allocatorType(); want != nil {
			return l.value(arg, want)
		}
		return l.expr(arg)
	}
	if a, ok := l.replayAlloc[e]; ok {
		return a
	}
	return &Load{X: l.contextAllocator()}
}

// contextAllocator is the place of context.allocator.
func (l *lowerer) contextAllocator() Place {
	return &FieldOf{X: &Deref{Ptr: &Load{X: &LocalRef{Local: l.ctx}}}, Index: contextFields["allocator"]}
}

// isNumber reports whether the argument e of make is a length or a
// capacity, and not the allocator.
func (l *lowerer) isNumber(e ast.Expr) bool {
	if l.isNil(e) {
		return false
	}
	b, ok := l.typeOf(e).Underlying().(*types.Basic)
	return ok && b.Info()&types.IsNumeric != 0
}

// pairOf returns the type of the first value of the call e and whether
// the call has a second one, which says whether there was memory: "p, ok
// := new(T)".
func (l *lowerer) pairOf(e *ast.CallExpr) (types.Type, bool) {
	t := l.typeOf(e)
	if tuple, ok := t.(*types.Tuple); ok && tuple.Len() == 2 {
		return tuple.At(0).Type(), true
	}
	return t, false
}

func uintConst(n int64) *Const { return &Const{Typ: UintType, Bits: uint64(n)} }

// newValue lowers "new(T)" and "new(T, a)": the size and the alignment
// of T go to the allocator, and no memory ends the program in the
// runtime. With two values, "p, ok := new(T)", the program goes on with
// a nil pointer.
func (l *lowerer) newValue(e *ast.CallExpr) []Expr {
	pt, pair := l.pairOf(e)
	ptr, ok := l.typ(pt).(*Ptr)
	if !ok || len(e.Args) == 0 {
		l.bug(e.Pos(), e)
		return l.zeroResults(e)
	}
	var arg ast.Expr
	if len(e.Args) == 2 {
		arg = e.Args[1]
	}
	name := "alloc"
	if pair {
		name = "tryAlloc"
	}
	fn := l.runtimeFunc(name, RawPtr, InterfaceType, UintType, UintType)
	p := l.callRuntime(fn, l.allocator(e, arg), uintConst(Sizeof(ptr.Elem)), uintConst(Alignof(ptr.Elem)))
	values := []Expr{&Convert{To: ptr, X: p, Why: WhyBlock}}
	if pair {
		values = append(values, &Binary{Op: Ne, X: p, Y: zero(RawPtr)})
	}
	return values
}

// makeSlice lowers "make([]T, n)", "make([]T, n, cap)" and both with an
// allocator. The runtime checks the length and the capacity and gets the
// memory; the slice is put together here. With two values, a make that
// got no memory gives a nil slice and false.
func (l *lowerer) makeSlice(e *ast.CallExpr) []Expr {
	st, pair := l.pairOf(e)
	if dyn, isDyn := st.Underlying().(*types.Dynamic); isDyn && len(e.Args) > 0 {
		return l.makeDynamic(e, dyn, pair)
	}
	if mt, isMap := st.Underlying().(*types.Map); isMap && len(e.Args) > 0 {
		return l.makeMap(e, mt, pair)
	}
	slice, ok := st.Underlying().(*types.Slice)
	if !ok || len(e.Args) < 2 {
		l.bug(e.Pos(), e)
		return l.zeroResults(e)
	}
	rest := e.Args[1:]
	var arg ast.Expr
	if len(rest) == 3 || len(rest) == 2 && !l.isNumber(rest[1]) {
		arg = rest[len(rest)-1]
		rest = rest[:len(rest)-1]
	}

	// From left to right: the length, the capacity, the allocator.
	kinds := make([]types.Type, len(e.Args)-1)
	if arg != nil {
		kinds[len(kinds)-1] = l.allocatorType()
	}
	ops := l.operands(e.Args[1:], kinds)
	n := l.reuse(l.toInt(ops[0]))
	c := n
	if len(rest) == 2 {
		c = l.reuse(l.toInt(ops[1]))
	}
	var a Expr
	if arg != nil {
		a = ops[len(ops)-1]
	} else {
		a = l.allocator(e, nil)
	}

	elem := l.typ(slice.Elem())
	name := "makeSlice"
	if pair {
		name = "tryMakeSlice"
	}
	fn := l.runtimeFunc(name, RawPtr, InterfaceType, UintType, UintType, IntType, IntType)
	p := l.callRuntime(fn, a, uintConst(Sizeof(elem)), uintConst(Alignof(elem)), n, c)

	made := l.newLocal("t", l.sliceOf(slice.Elem()))
	mp := &LocalRef{Local: made}
	fill := l.block(func() {
		l.assign(&FieldOf{X: mp, Index: 0}, p)
		l.assign(&FieldOf{X: mp, Index: 1}, n)
		l.assign(&FieldOf{X: mp, Index: 2}, c)
	})
	if !pair {
		*l.cur = append(*l.cur, fill...)
		made.Temp = true
		return []Expr{&Load{X: mp}}
	}
	got := &Binary{Op: Ne, X: p, Y: zero(RawPtr)}
	l.emit(&If{At: l.pos, Cond: got, Then: fill, Else: []Stmt{&Assign{At: l.pos, Dst: mp, Src: zero(made.Type)}}})
	made.Temp = true
	return []Expr{&Load{X: mp}, got}
}

// free lowers "free(x)" and "free(x, a)" for a pointer, a slice and a
// string: the address of the memory goes back to the allocator. None of
// them remembers where it came from, so the allocator is the one named,
// or the one of the context. "free(nil)" does nothing.
func (l *lowerer) free(e *ast.CallExpr) {
	var arg ast.Expr
	if len(e.Args) == 2 {
		arg = e.Args[1]
	}
	if l.isNil(e.Args[0]) {
		if arg != nil && l.mayCall(arg) {
			l.expr(arg)
		}
		return
	}
	if isErrorType(l.typeOf(e.Args[0])) {
		l.freeError(e)
		return
	}
	if isPlaceType(l.typeOf(e.Args[0])) {
		l.freePlace(e)
		return
	}
	switch l.typeOf(e.Args[0]).Underlying().(type) {
	case *types.Dynamic:
		l.freeDynamic(e)
		return
	case *types.Map:
		l.freeMap(e)
		return
	case *types.Signature:
		l.freeFunc(e)
		return
	}
	x := l.expr(e.Args[0])
	if arg != nil && !stable(x) && l.mayCall(arg) {
		x = l.temp(x)
	}
	a := l.allocator(e, arg)
	if isString(l.typeOf(e.Args[0])) {
		l.freeString(x, a)
		return
	}
	var p Expr
	if _, isSlice := l.typeOf(e.Args[0]).Underlying().(*types.Slice); isSlice {
		p = &Load{X: &FieldOf{X: l.asPlace(x), Index: 0}}
	} else {
		p = &Convert{To: RawPtr, X: x}
	}
	l.callRuntime(l.runtimeFunc("dealloc", nil, InterfaceType, RawPtr), a, p)
}

// freeString gives the bytes of the string s back to the allocator a, by
// the address of the first one. A string without bytes is no memory,
// whatever address it has: the program asks for its length, and nothing
// is called for none.
func (l *lowerer) freeString(s, a Expr) {
	place := l.asPlace(s)
	length := &Load{X: &FieldOf{X: place, Index: 1}}
	l.emit(&If{At: l.pos, Cond: &Binary{Op: Ne, X: length, Y: intConst(0)}, Then: l.block(func() {
		p := &Convert{To: RawPtr, X: &Load{X: &FieldOf{X: place, Index: 0}}}
		l.callRuntime(l.runtimeFunc("dealloc", nil, InterfaceType, RawPtr), a, p)
	})})
}

// freeAll lowers "freeAll(a)".
func (l *lowerer) freeAll(e *ast.CallExpr) {
	l.callRuntime(l.runtimeFunc("freeAll", nil, InterfaceType), l.allocator(e, e.Args[0]))
}
