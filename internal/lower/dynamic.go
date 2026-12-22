package lower

import (
	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/types"
)

// Dynamic arrays (SPEC §5, §21): data, len, cap and the allocator. The
// first three are where a slice has them, so an index, a range and a
// slice expression read a dynamic array as they read a slice. What is
// its own is here: make, append, the statement that sets the length, and
// free.

// viewElem returns the type of the elements of a slice or a dynamic
// array, or nil for another type.
func viewElem(t types.Type) types.Type {
	switch u := t.Underlying().(type) {
	case *types.Slice:
		return u.Elem()
	case *types.Dynamic:
		return u.Elem()
	}
	return nil
}

// The fields of a dynamic array.
const (
	dynData  = 0
	dynLen   = 1
	dynCap   = 2
	dynAlloc = 3
)

// makeDynamic lowers "make([dynamic]T)" with a length, a capacity and an
// allocator, each of which the call may leave out. The array holds the
// allocator from here on. With two values, a make that got no memory
// gives the zero value and false.
func (l *lowerer) makeDynamic(e *ast.CallExpr, dyn *types.Dynamic, pair bool) []Expr {
	rest := e.Args[1:]
	var arg ast.Expr
	if n := len(rest); n > 0 && (n == 3 || !l.isNumber(rest[n-1])) {
		arg = rest[n-1]
		rest = rest[:n-1]
	}
	kinds := make([]types.Type, len(e.Args)-1)
	if arg != nil {
		kinds[len(kinds)-1] = l.allocatorType()
	}
	ops := l.operands(e.Args[1:], kinds)
	n := Expr(intConst(0))
	if len(rest) > 0 {
		n = l.reuse(toInt(ops[0]))
	}
	c := n
	if len(rest) == 2 {
		c = l.reuse(toInt(ops[1]))
	}
	var a Expr
	if arg != nil {
		a = l.settle(ops[len(ops)-1])
	} else {
		a = l.temp(l.allocator(e, nil))
	}

	elem := l.typ(dyn.Elem())
	name := "makeSlice"
	if pair {
		name = "tryMakeSlice"
	}
	fn := l.runtimeFunc(name, RawPtr, InterfaceType, UintType, UintType, IntType, IntType)
	p := l.callRuntime(fn, a, uintConst(Sizeof(elem)), uintConst(Alignof(elem)), n, c)

	made := l.newLocal("t", l.dynamicOf(dyn.Elem()))
	mp := &LocalRef{Local: made}
	fill := l.block(func() {
		l.assign(&FieldOf{X: mp, Index: dynData}, p)
		l.assign(&FieldOf{X: mp, Index: dynLen}, n)
		l.assign(&FieldOf{X: mp, Index: dynCap}, c)
		l.assign(&FieldOf{X: mp, Index: dynAlloc}, a)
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

// appendCall returns the call of append that the right side e of an
// assignment is, or nil.
func (l *lowerer) appendCall(e ast.Expr) *ast.CallExpr {
	call, ok := unparen(e).(*ast.CallExpr)
	if ok && l.builtinName(call) == "append" {
		return call
	}
	return nil
}

// appendStmt lowers "a = append(a, x, y)" and "a = append(a, s...)". The
// checker made sure that both a are written the same: the array is
// worked out once and changed where it is. The values are worked out
// before the array grows, since one of them may be an element of it.
//
//	if a.len + 2 > a.cap { growDynamic(&a, 2, size, align) }
//	a.data[a.len] = x
//	a.data[a.len+1] = y
//	a.len = a.len + 2
func (l *lowerer) appendStmt(lhs ast.Expr, call *ast.CallExpr) {
	dyn, ok := l.typeOf(lhs).Underlying().(*types.Dynamic)
	if !ok || len(call.Args) == 0 {
		l.bug(call.Pos(), call)
		return
	}
	elem := l.typ(dyn.Elem())
	size, align := uintConst(Sizeof(elem)), uintConst(Alignof(elem))
	rest := call.Args[1:]
	// The array: a variable, or the element of a map, which is looked up
	// when the values are worked out, since they may change the map.
	var place Place
	var slot *mapSlot
	if ix := l.mapElem(lhs); ix != nil {
		slot = l.mapSlotOf(ix)
	} else {
		place = l.settlePlace(l.place(lhs))
	}
	array := func() (Place, Expr) {
		if slot != nil {
			ptr := l.temp(&AddrOf{X: slot.place()})
			place = &Deref{Ptr: ptr}
		}
		return place, &Convert{To: RawPtr, X: &AddrOf{X: place}}
	}

	if call.Ellipsis.IsValid() {
		// The elements of a slice, of a dynamic array or of a string:
		// the runtime copies them, also when they are a part of a.
		src := l.asPlace(l.settle(l.expr(rest[0])))
		_, addr := array()
		data := Expr(&Load{X: &FieldOf{X: src, Index: 0}})
		if isString(l.typeOf(rest[0])) {
			data = &Convert{To: RawPtr, X: data}
		}
		fn := l.runtimeFunc("appendSlice", nil, RawPtr, RawPtr, IntType, UintType, UintType)
		l.callRuntime(fn, addr, data, &Load{X: &FieldOf{X: src, Index: 1}}, size, align)
		return
	}

	kinds := make([]types.Type, len(rest))
	for i := range kinds {
		kinds[i] = dyn.Elem()
	}
	values := l.movedOperands(rest, kinds, nil, false)
	if len(values) == 0 {
		return
	}
	for i := range values {
		values[i] = l.settle(values[i])
	}
	place, addr := array()
	k := intConst(int64(len(values)))
	length := &FieldOf{X: place, Index: dynLen}
	grow := l.block(func() {
		l.callRuntime(l.runtimeFunc("growDynamic", nil, RawPtr, IntType, UintType, UintType), addr, k, size, align)
	})
	full := &Binary{Op: Gt, X: &Binary{Op: Add, X: &Load{X: length}, Y: k}, Y: &Load{X: &FieldOf{X: place, Index: dynCap}}}
	l.emit(&If{At: l.pos, Cond: full, Then: grow})
	for i, v := range values {
		at := Expr(&Load{X: length})
		if i > 0 {
			at = &Binary{Op: Add, X: at, Y: intConst(int64(i))}
		}
		l.assign(l.elemPlace(&Load{X: &FieldOf{X: place, Index: dynData}}, elem, at), v)
	}
	l.assign(length, &Binary{Op: Add, X: &Load{X: length}, Y: k})
}

// lengthStmt lowers "a = a[:n]" for a dynamic array a, when the
// statement is that one: the length of a becomes n, which is at most its
// capacity, and its memory and its allocator stay. It reports whether
// the statement was lowered.
func (l *lowerer) lengthStmt(lhs, rhs ast.Expr) bool {
	if _, isDyn := l.typeOf(lhs).Underlying().(*types.Dynamic); !isDyn {
		return false
	}
	s, ok := unparen(rhs).(*ast.SliceExpr)
	if !ok || s.High == nil {
		return false
	}
	var place Place
	var slot *mapSlot
	if ix := l.mapElem(lhs); ix != nil {
		slot = l.mapSlotOf(ix) // an array that is the element of a map
	} else {
		place = l.place(lhs)
		if l.mayCall(s.High) {
			place = l.settlePlace(place)
		}
	}
	n := l.reuse(toInt(l.expr(s.High)))
	if slot != nil {
		place = &Deref{Ptr: l.temp(&AddrOf{X: slot.place()})}
	}
	c, isConst := n.(*Const)
	if zero := isConst && c.Bits == 0; !l.opts.NoBoundsCheck && !zero {
		// Zero is above no capacity, and needs no comparison.
		capacity := l.reuse(&Load{X: &FieldOf{X: place, Index: dynCap}})
		l.emit(&If{At: l.pos, Cond: &Binary{Op: Gt, X: toUint(n), Y: toUint(capacity)}, Then: []Stmt{
			&Panic{At: l.pos, Kind: SliceOutOfRange, Args: []Expr{intConst(0), n, capacity}},
		}})
	}
	l.assign(&FieldOf{X: place, Index: dynLen}, n)
	return true
}

// freeDynamic lowers "free(a)" for a dynamic array: its memory goes back
// to the allocator that it holds, and the variable is left empty. A
// deferred free has the place of the variable from its defer statement,
// and frees the array as it is when the block ends.
func (l *lowerer) freeDynamic(e *ast.CallExpr) {
	place, deferred := l.replayPlace[unparen(e.Args[0])]
	if !deferred {
		place = l.place(e.Args[0])
	}
	l.callRuntime(l.runtimeFunc("freeDynamic", nil, RawPtr), &Convert{To: RawPtr, X: &AddrOf{X: place}})
}
