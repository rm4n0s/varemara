package amd64_test

import (
	"github.com/rm4n0s/varemara/internal/lower"
)

// listedUses returns functions that say which variables start as zero, one for each
// place where a variable can be read, and functions with statements that stand in an
// unusual place.
func listedUses() []*lower.Func {
	i64, truth := lower.Int64Type, lower.BoolType
	var funcs []*lower.Func
	done := func(m *making) { funcs = append(funcs, m.Func) }

	// A loop in the first function that the generator writes.
	m := newMaking("loop")
	c, only := m.param(truth), &lower.Label{Name: "only", Used: true}
	m.add(&lower.Loop{Label: only, Body: []lower.Stmt{&lower.If{Cond: get(c), Then: []lower.Stmt{&lower.Break{Label: only}}}}})
	done(m)

	// Each variable is mentioned once before it is assigned to, or not assigned to at
	// all: it starts as zero, and one that was missed would not.
	typ := &lower.FuncPtr{Params: []lower.Type{lower.ContextPtr, i64}, Result: i64}
	one := func(name string, use func(m *making, x *lower.LocalRef), t lower.Type) {
		m := newMaking("use_" + name)
		m.local(i64) // which nothing mentions
		x := m.local(t)
		use(m, x)
		m.set(x, &lower.Zero{Typ: t})
		done(m)
	}
	callee := &lower.FuncAddr{Fn: &lower.Func{Symbol: "callee", Name: "main.callee", Result: i64, Params: []*lower.Local{{Type: lower.ContextPtr}, {Type: i64}}}}
	one("function", func(m *making, x *lower.LocalRef) {
		m.add(&lower.CallStmt{Fn: get(x), Args: []lower.Expr{m.context(), num(i64, 1)}})
	}, typ)
	one("argument", func(m *making, x *lower.LocalRef) {
		m.add(&lower.CallStmt{Fn: callee, Args: []lower.Expr{m.context(), get(x)}})
	}, i64)
	one("called_behind", func(m *making, x *lower.LocalRef) {
		m.add(&lower.CallStmt{Dst: behind(x), Fn: callee, Args: []lower.Expr{m.context(), num(i64, 1)}})
	}, pointer(i64))
	one("atomic", func(m *making, x *lower.LocalRef) {
		m.add(&lower.Atomic{Op: lower.AtomicStore, Addr: get(x), Args: []lower.Expr{num(i64, 1)}})
	}, pointer(i64))
	one("atomic_argument", func(m *making, x *lower.LocalRef) {
		m.add(&lower.Atomic{Op: lower.AtomicStore, Addr: get(m.param(pointer(i64))), Args: []lower.Expr{get(x)}})
	}, i64)
	one("atomic_behind", func(m *making, x *lower.LocalRef) {
		m.add(&lower.Atomic{Op: lower.AtomicLoad, Dst: behind(x), Addr: get(m.param(pointer(i64)))})
	}, pointer(i64))
	one("loop", func(m *making, x *lower.LocalRef) {
		m.add(&lower.Loop{Label: only, Body: []lower.Stmt{&lower.If{Cond: get(x), Then: []lower.Stmt{&lower.Break{Label: only}}}}})
	}, truth)
	one("block", func(m *making, x *lower.LocalRef) {
		m.add(&lower.Block{Label: only, Stmts: []lower.Stmt{&lower.Assign{Dst: m.param(truth), Src: get(x)}}})
	}, truth)
	one("else", func(m *making, x *lower.LocalRef) {
		m.add(&lower.If{Cond: get(m.param(truth)), Else: []lower.Stmt{&lower.Assign{Dst: m.param(truth), Src: get(x)}}})
	}, truth)
	one("return", func(m *making, x *lower.LocalRef) {
		m.Result = i64
		m.add(&lower.Return{Value: get(x)})
	}, i64)
	one("panic", func(m *making, x *lower.LocalRef) {
		m.add(&lower.Panic{Kind: lower.IndexOutOfRange, Args: []lower.Expr{get(x)}})
	}, i64)
	// The pointer to a context of its own, which the panic alone reads.
	one("own_context", func(m *making, x *lower.LocalRef) {
		m.Params, m.OwnCtx = nil, x.Local
		m.add(&lower.Panic{Kind: lower.DivideByZero})
	}, lower.ContextPtr)
	small := vecOf(i64, 16)
	one("store_at", func(m *making, x *lower.LocalRef) {
		m.add(&lower.VecStore{Ptr: get(x), X: get(m.param(small))})
	}, pointer(i64))
	one("stored", func(m *making, x *lower.LocalRef) {
		m.add(&lower.VecStore{Ptr: get(m.param(pointer(i64))), X: get(x)})
	}, small)
	one("store_count", func(m *making, x *lower.LocalRef) {
		m.add(&lower.VecStore{Ptr: get(m.param(pointer(i64))), X: get(m.param(small)), Len: get(x)})
	}, i64)
	pair := &lower.Array{Len: 2, Elem: i64}
	one("behind", func(m *making, x *lower.LocalRef) { m.set(behind(x), num(i64, 1)) }, pointer(i64))
	one("field", func(m *making, x *lower.LocalRef) {
		m.set(m.param(i64), get(&lower.FieldOf{X: x, Index: 1}))
	}, &lower.Struct{Name: "main_Pair", Fields: []lower.Field{{Name: "a", Type: i64}, {Name: "b", Type: i64}}})
	one("list", func(m *making, x *lower.LocalRef) {
		m.set(m.param(i64), get(&lower.IndexOf{X: x, Index: num(i64, 1)}))
	}, pair)
	one("index", func(m *making, x *lower.LocalRef) {
		m.set(m.param(i64), get(&lower.IndexOf{X: m.param(pair), Index: get(x)}))
	}, i64)
	one("vector", func(m *making, x *lower.LocalRef) {
		m.set(m.param(i64), get(&lower.VecElem{X: x, Index: num(i64, 1)}))
	}, small)
	one("lane", func(m *making, x *lower.LocalRef) {
		m.set(m.param(i64), get(&lower.VecElem{X: m.param(small), Index: get(x)}))
	}, i64)
	one("one_side", func(m *making, x *lower.LocalRef) {
		m.set(m.param(i64), &lower.Unary{Op: lower.Neg, X: get(x)})
	}, i64)
	one("left", func(m *making, x *lower.LocalRef) {
		m.set(m.param(i64), bin(lower.Sub, get(x), num(i64, 1)))
	}, i64)
	one("right", func(m *making, x *lower.LocalRef) {
		m.set(m.param(i64), bin(lower.Sub, num(i64, 1), get(x)))
	}, i64)
	one("converted", func(m *making, x *lower.LocalRef) {
		m.set(m.param(i64), &lower.Convert{To: i64, X: get(x)})
	}, intOf(true, 32))
	one("operand", func(m *making, x *lower.LocalRef) {
		m.set(m.param(small), &lower.VecBinary{Op: lower.Add, X: get(m.param(small)), Y: get(x)})
	}, small)

	// What a call or an atomic operation gives is the first value of a variable; behind
	// the block that it stands in the variable is assigned to once more, or read.
	m = newMaking("given")
	c = m.param(truth)
	called, loaded, twice, read := m.local(i64), m.local(i64), m.local(i64), m.local(i64)
	m.add(&lower.CallStmt{Dst: called, Fn: callee, Args: []lower.Expr{m.context(), num(i64, 1)}},
		&lower.Atomic{Op: lower.AtomicLoad, Dst: loaded, Addr: get(m.param(pointer(i64)))},
		&lower.If{Cond: get(c), Then: []lower.Stmt{
			&lower.Assign{Dst: twice, Src: num(i64, 1)},
			&lower.CallStmt{Dst: read, Fn: callee, Args: []lower.Expr{m.context(), num(i64, 1)}},
		}})
	m.set(twice, num(i64, 2))
	m.set(m.param(i64), bin(lower.Add, get(called), get(loaded)))
	m.set(m.param(i64), get(read))
	done(m)

	// A large parameter that is assigned to as a whole is copied, and one that is read
	// is not.
	m = newMaking("whole")
	three := &lower.Array{Len: 3, Elem: i64}
	written, kept := m.param(three), m.param(three)
	m.set(written, get(kept))
	done(m)

	// Without a context there is nothing to call at the end.
	bare := &lower.Func{Symbol: "bare", Name: "main.bare", HasBody: true, Body: []lower.Stmt{&lower.Panic{Kind: lower.DivideByZero}}}
	funcs = append(funcs, bare)

	// Floats on the stack, as they are and worked out, behind a frame of an odd size.
	m = newMaking("floats")
	d, s, odd := m.param(double), m.param(single), m.local(truth)
	many := &lower.Func{Symbol: "many", Name: "main.many", Params: []*lower.Local{{Type: lower.ContextPtr}}}
	args := []lower.Expr{m.context()}
	for i := range 14 {
		e := []lower.Expr{get(d), get(s), &lower.Const{Typ: single, Float: 1.5}, bin(lower.Add, get(d), get(d))}[i%4]
		many.Params, args = append(many.Params, &lower.Local{Type: e.Type()}), append(args, e)
	}
	m.add(&lower.CallStmt{Fn: &lower.FuncAddr{Fn: many}, Args: args})
	for range 4 { // and the number of bytes before what waits is 1 more than one of words
		m.set(m.param(truth), get(odd))
	}
	funcs = append(funcs, m.Func)
	return funcs
}
