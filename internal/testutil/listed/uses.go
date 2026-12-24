package listed

import (
	"github.com/rm4n0s/varemara/internal/lower"
)

// Uses returns functions that say which variables start as zero, one for each
// place where a variable can be read, and functions with statements that stand in an
// unusual place.
func Uses() []*lower.Func {
	i64, truth := lower.Int64Type, lower.BoolType
	var funcs []*lower.Func
	done := func(m *Making) { funcs = append(funcs, m.Func) }

	// A loop in the first function that the generator writes.
	m := New("loop")
	c, only := m.Param(truth), &lower.Label{Name: "only", Used: true}
	m.Add(&lower.Loop{Label: only, Body: []lower.Stmt{&lower.If{Cond: Get(c), Then: []lower.Stmt{&lower.Break{Label: only}}}}})
	done(m)

	// Each variable is mentioned once before it is assigned to, or not assigned to at
	// all: it starts as zero, and one that was missed would not.
	typ := &lower.FuncPtr{Params: []lower.Type{lower.ContextPtr, i64}, Result: i64}
	one := func(name string, use func(m *Making, x *lower.LocalRef), t lower.Type) {
		m := New("use_" + name)
		m.Local(i64) // which nothing mentions
		x := m.Local(t)
		use(m, x)
		m.Set(x, &lower.Zero{Typ: t})
		done(m)
	}
	callee := &lower.FuncAddr{Fn: &lower.Func{Symbol: "callee", Name: "main.callee", Result: i64, Params: []*lower.Local{{Type: lower.ContextPtr}, {Type: i64}}}}
	one("function", func(m *Making, x *lower.LocalRef) {
		m.Add(&lower.CallStmt{Fn: Get(x), Args: []lower.Expr{m.Context(), Num(i64, 1)}})
	}, typ)
	one("argument", func(m *Making, x *lower.LocalRef) {
		m.Add(&lower.CallStmt{Fn: callee, Args: []lower.Expr{m.Context(), Get(x)}})
	}, i64)
	one("called_behind", func(m *Making, x *lower.LocalRef) {
		m.Add(&lower.CallStmt{Dst: Behind(x), Fn: callee, Args: []lower.Expr{m.Context(), Num(i64, 1)}})
	}, Pointer(i64))
	one("atomic", func(m *Making, x *lower.LocalRef) {
		m.Add(&lower.Atomic{Op: lower.AtomicStore, Addr: Get(x), Args: []lower.Expr{Num(i64, 1)}})
	}, Pointer(i64))
	one("atomic_argument", func(m *Making, x *lower.LocalRef) {
		m.Add(&lower.Atomic{Op: lower.AtomicStore, Addr: Get(m.Param(Pointer(i64))), Args: []lower.Expr{Get(x)}})
	}, i64)
	one("atomic_behind", func(m *Making, x *lower.LocalRef) {
		m.Add(&lower.Atomic{Op: lower.AtomicLoad, Dst: Behind(x), Addr: Get(m.Param(Pointer(i64)))})
	}, Pointer(i64))
	one("loop", func(m *Making, x *lower.LocalRef) {
		m.Add(&lower.Loop{Label: only, Body: []lower.Stmt{&lower.If{Cond: Get(x), Then: []lower.Stmt{&lower.Break{Label: only}}}}})
	}, truth)
	one("block", func(m *Making, x *lower.LocalRef) {
		m.Add(&lower.Block{Label: only, Stmts: []lower.Stmt{&lower.Assign{Dst: m.Param(truth), Src: Get(x)}}})
	}, truth)
	one("else", func(m *Making, x *lower.LocalRef) {
		m.Add(&lower.If{Cond: Get(m.Param(truth)), Else: []lower.Stmt{&lower.Assign{Dst: m.Param(truth), Src: Get(x)}}})
	}, truth)
	one("return", func(m *Making, x *lower.LocalRef) {
		m.Result = i64
		m.Add(&lower.Return{Value: Get(x)})
	}, i64)
	one("panic", func(m *Making, x *lower.LocalRef) {
		m.Add(&lower.Panic{Kind: lower.IndexOutOfRange, Args: []lower.Expr{Get(x)}})
	}, i64)
	// The pointer to a context of its own, which the panic alone reads.
	one("own_context", func(m *Making, x *lower.LocalRef) {
		m.Params, m.OwnCtx = nil, x.Local
		m.Add(&lower.Panic{Kind: lower.DivideByZero})
	}, lower.ContextPtr)
	small := Vec(i64, 16)
	one("store_at", func(m *Making, x *lower.LocalRef) {
		m.Add(&lower.VecStore{Ptr: Get(x), X: Get(m.Param(small))})
	}, Pointer(i64))
	one("stored", func(m *Making, x *lower.LocalRef) {
		m.Add(&lower.VecStore{Ptr: Get(m.Param(Pointer(i64))), X: Get(x)})
	}, small)
	one("store_count", func(m *Making, x *lower.LocalRef) {
		m.Add(&lower.VecStore{Ptr: Get(m.Param(Pointer(i64))), X: Get(m.Param(small)), Len: Get(x)})
	}, i64)
	pair := &lower.Array{Len: 2, Elem: i64}
	one("behind", func(m *Making, x *lower.LocalRef) { m.Set(Behind(x), Num(i64, 1)) }, Pointer(i64))
	one("field", func(m *Making, x *lower.LocalRef) {
		m.Set(m.Param(i64), Get(&lower.FieldOf{X: x, Index: 1}))
	}, &lower.Struct{Name: "main_Pair", Fields: []lower.Field{{Name: "a", Type: i64}, {Name: "b", Type: i64}}})
	one("list", func(m *Making, x *lower.LocalRef) {
		m.Set(m.Param(i64), Get(&lower.IndexOf{X: x, Index: Num(i64, 1)}))
	}, pair)
	one("index", func(m *Making, x *lower.LocalRef) {
		m.Set(m.Param(i64), Get(&lower.IndexOf{X: m.Param(pair), Index: Get(x)}))
	}, i64)
	one("vector", func(m *Making, x *lower.LocalRef) {
		m.Set(m.Param(i64), Get(&lower.VecElem{X: x, Index: Num(i64, 1)}))
	}, small)
	one("lane", func(m *Making, x *lower.LocalRef) {
		m.Set(m.Param(i64), Get(&lower.VecElem{X: m.Param(small), Index: Get(x)}))
	}, i64)
	one("one_side", func(m *Making, x *lower.LocalRef) {
		m.Set(m.Param(i64), &lower.Unary{Op: lower.Neg, X: Get(x)})
	}, i64)
	one("left", func(m *Making, x *lower.LocalRef) {
		m.Set(m.Param(i64), Bin(lower.Sub, Get(x), Num(i64, 1)))
	}, i64)
	one("right", func(m *Making, x *lower.LocalRef) {
		m.Set(m.Param(i64), Bin(lower.Sub, Num(i64, 1), Get(x)))
	}, i64)
	one("converted", func(m *Making, x *lower.LocalRef) {
		m.Set(m.Param(i64), &lower.Convert{To: i64, X: Get(x)})
	}, Int(true, 32))
	one("operand", func(m *Making, x *lower.LocalRef) {
		m.Set(m.Param(small), &lower.VecBinary{Op: lower.Add, X: Get(m.Param(small)), Y: Get(x)})
	}, small)

	// What a call or an atomic operation gives is the first value of a variable; behind
	// the block that it stands in the variable is assigned to once more, or read.
	m = New("given")
	c = m.Param(truth)
	called, loaded, twice, read := m.Local(i64), m.Local(i64), m.Local(i64), m.Local(i64)
	m.Add(&lower.CallStmt{Dst: called, Fn: callee, Args: []lower.Expr{m.Context(), Num(i64, 1)}},
		&lower.Atomic{Op: lower.AtomicLoad, Dst: loaded, Addr: Get(m.Param(Pointer(i64)))},
		&lower.If{Cond: Get(c), Then: []lower.Stmt{
			&lower.Assign{Dst: twice, Src: Num(i64, 1)},
			&lower.CallStmt{Dst: read, Fn: callee, Args: []lower.Expr{m.Context(), Num(i64, 1)}},
		}})
	m.Set(twice, Num(i64, 2))
	m.Set(m.Param(i64), Bin(lower.Add, Get(called), Get(loaded)))
	m.Set(m.Param(i64), Get(read))
	done(m)

	// A large parameter that is assigned to as a whole is copied, and one that is read
	// is not.
	m = New("whole")
	three := &lower.Array{Len: 3, Elem: i64}
	written, kept := m.Param(three), m.Param(three)
	m.Set(written, Get(kept))
	done(m)

	// Without a context there is nothing to call at the end.
	bare := &lower.Func{Symbol: "bare", Name: "main.bare", HasBody: true, Body: []lower.Stmt{&lower.Panic{Kind: lower.DivideByZero}}}
	funcs = append(funcs, bare)

	// Floats on the stack, as they are and worked out, behind a frame of an odd size.
	m = New("floats")
	d, s, odd := m.Param(Double), m.Param(Single), m.Local(truth)
	many := &lower.Func{Symbol: "many", Name: "main.many", Params: []*lower.Local{{Type: lower.ContextPtr}}}
	args := []lower.Expr{m.Context()}
	for i := range 14 {
		e := []lower.Expr{Get(d), Get(s), &lower.Const{Typ: Single, Float: 1.5}, Bin(lower.Add, Get(d), Get(d))}[i%4]
		many.Params, args = append(many.Params, &lower.Local{Type: e.Type()}), append(args, e)
	}
	m.Add(&lower.CallStmt{Fn: &lower.FuncAddr{Fn: many}, Args: args})
	for range 4 { // and the number of bytes before what waits is 1 more than one of words
		m.Set(m.Param(truth), Get(odd))
	}
	funcs = append(funcs, m.Func)
	return funcs
}
