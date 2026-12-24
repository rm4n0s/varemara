package listed

import (
	"fmt"
	"math"

	"github.com/rm4n0s/varemara/internal/lower"
)

// Numbers returns functions with the operations on integers, truth values and
// pointers.
func Numbers() []*lower.Func {
	var funcs []*lower.Func
	done := func(m *Making) { funcs = append(funcs, m.Func) }
	i64, u64, truth := lower.Int64Type, lower.UintType, lower.BoolType
	comparisons := []lower.Op{lower.Eq, lower.Ne, lower.Lt, lower.Le, lower.Gt, lower.Ge}

	for _, t := range allInts {
		// The right side in a variable, and both sides behind pointers.
		m := New("vars_" + t.String())
		x, y, n, to := m.Param(t), m.Param(t), m.Param(u64), m.Param(Pointer(t))
		for _, op := range []lower.Op{lower.Add, lower.Sub, lower.Mul, lower.Div, lower.Rem, lower.And, lower.Or, lower.Xor, lower.AndNot} {
			m.Set(x, Bin(op, Get(x), Get(y)))
		}
		m.Set(x, Bin(lower.Add, Get(y), Get(Behind(to))))
		m.Set(x, Bin(lower.Sub, Get(Behind(to)), Bin(lower.Or, Get(x), Get(y))))
		for _, op := range []lower.Op{lower.Shl, lower.Shr} {
			m.Set(x, Bin(op, Get(x), Get(n)))
			m.Set(x, &lower.Binary{Op: op, X: Get(x), Y: Get(n), Wide: true})
		}
		m.Set(x, &lower.Unary{Op: lower.Neg, X: Get(x)})
		m.Set(x, &lower.Unary{Op: lower.Compl, X: Get(x)})
		done(m)

		// The right side is a number.
		m = New("numbers_" + t.String())
		x = m.Param(t)
		for _, v := range []int64{5, -1, 1 << (t.Bits - 1)} {
			m.Set(x, Bin(lower.Add, Get(x), Num(t, v)))
		}
		for _, v := range []int64{0, 1, 8, 10, -1, 1 << (t.Bits - 2)} {
			m.Set(x, Bin(lower.Mul, Get(x), Num(t, v)))
		}
		for _, v := range []int64{1, 8, 7, -1, 1 << (t.Bits - 2)} {
			m.Set(x, Bin(lower.Div, Get(x), Num(t, v)))
			m.Set(x, Bin(lower.Rem, Get(x), Num(t, v)))
		}
		for _, op := range []lower.Op{lower.Shl, lower.Shr} {
			for _, v := range []int{0, 1, t.Bits - 1, t.Bits} {
				m.Set(x, &lower.Binary{Op: op, X: Get(x), Y: Num(u64, int64(v)), Wide: true})
			}
		}
		done(m)

		m = New("converted_" + t.String())
		x = m.Param(t)
		for _, to := range allInts {
			o := m.Param(to)
			m.Set(o, &lower.Convert{To: to, X: Bin(lower.Xor, Get(x), Num(t, 1))})
			m.Set(o, &lower.Convert{To: to, X: Get(x)})
		}
		done(m)
	}

	// The limits of a number in an instruction.
	m := New("limits")
	x, w, u := m.Param(i64), m.Param(u64), m.Param(Int(false, 32))
	for _, v := range []int64{math.MaxInt32, math.MinInt32, math.MaxInt32 + 1, math.MinInt32 - 1} {
		m.Set(x, Bin(lower.Add, Get(x), Num(i64, v)))
		m.Set(x, Bin(lower.Mul, Get(x), Num(i64, v)))
		m.Set(x, Num(i64, v))
	}
	for _, v := range []int64{1 << 30, 1 << 31, 1 << 32} {
		m.Set(w, Bin(lower.Rem, Get(w), Num(u64, v)))
		m.Set(w, Bin(lower.Div, Get(w), Num(u64, v)))
	}
	m.Set(u, Bin(lower.And, Get(u), Num(u.Type(), math.MaxUint32)))
	m.Set(u, Bin(lower.Add, Get(u), Num(u.Type(), math.MaxUint32)))
	m.Set(w, Bin(lower.MulHigh, Get(w), Num(u64, 3)))
	m.Set(w, &lower.Unary{Op: lower.BitLen, X: Get(w)})
	m.Set(w, &lower.Unary{Op: lower.TrailingZeros, X: Get(w)})
	m.Set(w, Bin(lower.Add, &lower.CPUFeatures{}, Get(w)))
	done(m)

	// Each comparison as a value and as a condition, both ways, with a variable, a
	// number and zero.
	for _, t := range []lower.Type{Int(true, 8), Int(false, 32), i64, u64, lower.RawPtr, truth} {
		m := New("compared_" + t.String())
		x, y, b, o := m.Param(t), m.Param(t), m.Param(truth), m.Param(i64)
		for i, op := range comparisons {
			if _, isInt := t.(*lower.Int); !isInt && i > 1 {
				break
			}
			m.Set(b, Bin(op, Get(x), Get(y)))
			m.Set(b, Bin(op, Get(x), Num(t, 0)))
			m.Add(&lower.If{Cond: Bin(op, Get(x), Get(y)), Then: []lower.Stmt{&lower.Assign{Dst: o, Src: Num(i64, int64(i))}}})
			m.Add(&lower.If{Cond: &lower.Unary{Op: lower.Not, X: Bin(op, Get(x), Num(t, 1))}, Then: []lower.Stmt{&lower.Assign{Dst: o, Src: Num(i64, int64(i))}}})
		}
		done(m)
	}

	m = New("truth")
	a, b, c, p, o := m.Param(truth), m.Param(truth), m.Param(truth), m.Param(Pointer(truth)), m.Param(i64)
	not := func(x lower.Expr) lower.Expr { return &lower.Unary{Op: lower.Not, X: x} }
	for i, cond := range []lower.Expr{
		Get(a), not(Get(a)), Get(Behind(p)), not(Get(Behind(p))), Num(truth, 0), Num(truth, 1), not(Num(truth, 1)),
		Bin(lower.And, Get(a), Get(b)), Bin(lower.Or, Get(a), Get(b)), not(Bin(lower.And, Get(a), Get(b))), not(Bin(lower.Or, Get(a), Get(b))),
		Bin(lower.Or, Bin(lower.And, Get(a), not(Get(b))), Get(c)), Bin(lower.And, Bin(lower.Or, Get(a), Get(b)), Get(c)),
		Bin(lower.Xor, Get(a), Get(b)), Bin(lower.Eq, Get(a), not(Get(b))),
	} {
		m.Add(&lower.If{Cond: cond, Then: []lower.Stmt{&lower.Assign{Dst: o, Src: Num(i64, int64(i))}}, Else: []lower.Stmt{&lower.Assign{Dst: a, Src: cond}}})
	}
	for _, t := range []lower.Type{Int(true, 8), i64, truth} {
		m.Set(m.Param(t), &lower.Convert{To: t, X: Get(a)})
		m.Set(m.Param(t), &lower.Convert{To: t, X: not(Get(a))})
	}
	done(m)

	// Pointers: the distances that an instruction has, and those that it has not.
	fn, data := &lower.Func{Symbol: "callee", Name: "main.callee"}, &lower.Data{Symbol: "text", Bytes: []byte("text")}
	global := &lower.Global{Symbol: "global", Type: &lower.Array{Len: 4, Elem: i64}}
	m = New("pointers")
	raw, i := m.Param(lower.RawPtr), m.Param(i64)
	for _, size := range []int64{0, 1, 2, 3, 4, 8, 16, 24} {
		t := Pointer(&lower.Array{Len: size, Elem: Int(false, 8)})
		q := m.Param(t)
		m.Set(q, Bin(lower.PtrAdd, Get(q), Get(i)))
		for _, n := range []int64{0, 1, -1} {
			m.Set(q, Bin(lower.PtrAdd, Get(q), Num(i64, n)))
		}
	}
	m.Set(raw, Bin(lower.PtrAdd, Get(raw), Get(i)))
	m.Set(raw, Bin(lower.PtrAdd, Get(raw), Num(i64, 1<<40)))
	m.Set(raw, Bin(lower.PtrAdd, Get(raw), Num(i64, math.MaxInt32)))
	m.Set(raw, &lower.FuncAddr{Fn: fn})
	m.Set(raw, &lower.DataAddr{Data: data})
	m.Set(raw, &lower.Convert{To: lower.RawPtr, X: &lower.AddrOf{X: &lower.IndexOf{X: &lower.GlobalRef{Global: global}, Index: Num(i64, 2)}}})
	m.Set(raw, &lower.Convert{To: lower.RawPtr, X: &lower.AddrOf{X: &lower.IndexOf{X: &lower.GlobalRef{Global: global}, Index: Get(i)}}})
	m.Set(raw, &lower.Zero{Typ: lower.RawPtr})
	m.Set(raw, &lower.Convert{To: lower.RawPtr, X: &lower.Convert{To: u64, X: Get(raw)}})
	m.Set(i, Bin(lower.Add, &lower.Zero{Typ: i64}, Get(i)))
	done(m)
	return funcs
}

// Floats returns functions with the operations on floats.
func Floats() []*lower.Func {
	var funcs []*lower.Func
	truth, i64 := lower.BoolType, lower.Int64Type
	for _, t := range []*lower.Float{{Bits: 32}, {Bits: 64}} {
		value := func(v float64) lower.Expr { return &lower.Const{Typ: t, Float: v} }
		m := New("float_" + t.String())
		x, y, p, b, list, i := m.Param(t), m.Param(t), m.Param(Pointer(t)), m.Param(truth), m.Param(Pointer(&lower.Array{Len: 9, Elem: t})), m.Param(i64)
		for _, op := range []lower.Op{lower.Add, lower.Sub, lower.Mul, lower.Div} {
			m.Set(x, Bin(op, Get(x), Get(y)))
		}
		sum := Bin(lower.Add, Get(x), Get(y))
		for _, e := range []lower.Expr{
			Bin(lower.Add, Get(x), sum), Bin(lower.Mul, Get(Behind(p)), sum), Bin(lower.Sub, Get(x), value(1.5)), Bin(lower.Sub, value(0), Get(x)),
			Bin(lower.Sub, value(math.Copysign(0, -1)), Get(x)), Bin(lower.Sub, &lower.Zero{Typ: t}, Get(Behind(p))),
			&lower.Unary{Op: lower.Neg, X: Get(x)}, &lower.Unary{Op: lower.Sqrt, X: Get(x)},
			value(2.5), value(0), Get(y), &lower.Zero{Typ: t},
		} {
			m.Set(x, e)
			m.Set(Far(list, i), e)
			m.Set(Behind(p), e)
		}
		for _, op := range []lower.Op{lower.Eq, lower.Ne, lower.Lt, lower.Le, lower.Gt, lower.Ge} {
			m.Set(b, Bin(op, Get(x), Get(y)))
			m.Add(&lower.If{Cond: Bin(op, Get(x), Get(y)), Then: []lower.Stmt{&lower.Assign{Dst: i, Src: Num(i64, 1)}}})
			m.Add(&lower.If{Cond: &lower.Unary{Op: lower.Not, X: Bin(op, Get(x), Get(y))}, Then: []lower.Stmt{&lower.Assign{Dst: i, Src: Num(i64, 1)}}})
		}
		m.Result = t
		m.Add(&lower.Return{Value: sum})
		funcs = append(funcs, m.Func)

		m = New("float_to_" + t.String())
		x = m.Param(t)
		for _, from := range []lower.Type{&lower.Float{Bits: 32}, &lower.Float{Bits: 64}} {
			m.Set(x, &lower.Convert{To: t, X: Get(m.Param(from))})
		}
		for _, from := range allInts {
			m.Set(x, &lower.Convert{To: t, X: Get(m.Param(from))})
		}
		funcs = append(funcs, m.Func)

		m = New("float_from_" + t.String())
		x = m.Param(t)
		for _, to := range allInts {
			o := m.Param(to)
			m.Set(o, &lower.Convert{To: to, X: Get(x), Saturating: true})
			m.Set(o, &lower.Convert{To: to, X: Get(x)})
		}
		funcs = append(funcs, m.Func)
	}
	return funcs
}

// Places returns functions with places of every kind, and with copies of
// structs from and to them.
func Places() []*lower.Func {
	i64, u8 := lower.Int64Type, Int(false, 8)
	var funcs []*lower.Func
	bytes := func(n int64) lower.Type { return &lower.Array{Len: n, Elem: u8} }
	row := &lower.Array{Len: 4, Elem: Int(true, 32)}
	inner := &lower.Struct{Name: "main_Inner", Fields: []lower.Field{{Name: "a", Type: i64}, {Name: "rows", Type: &lower.Array{Len: 3, Elem: row}}, {Name: "b", Type: Int(true, 16)}}}
	huge := &lower.Struct{Name: "main_Huge", Fields: []lower.Field{{Name: "a", Type: bytes(1 << 30)}, {Name: "b", Type: i64}, {Name: "c", Type: bytes(1 << 32)}, {Name: "d", Type: i64}}}
	field := func(x lower.Place, i int) lower.Place { return &lower.FieldOf{X: x, Index: i} }
	index := func(x lower.Place, i lower.Expr) lower.Place { return &lower.IndexOf{X: x, Index: i} }
	at := func(x lower.Place) lower.Place { return &lower.Deref{Ptr: &lower.AddrOf{X: x}} }

	m := New("places")
	big, i, p, h, pp := m.Param(inner), m.Param(i64), m.Param(Pointer(inner)), m.Param(Pointer(huge)), m.Param(Pointer(Pointer(inner)))
	own, global, wide := m.Local(inner), &lower.GlobalRef{Global: &lower.Global{Symbol: "inner", Type: inner}}, &lower.GlobalRef{Global: &lower.Global{Symbol: "huge", Type: huge}}
	cast := &lower.Deref{Ptr: &lower.Convert{To: Pointer(inner), X: Get(m.Param(lower.RawPtr))}}
	odd := &lower.Deref{Ptr: &lower.Convert{To: Pointer(inner), X: Get(m.Param(Int(false, 32)))}}
	sum := Bin(lower.Add, Get(i), Num(i64, 1))
	var places []lower.Place
	for _, x := range []lower.Place{own, big, global, Behind(p), cast, odd, Behind(Behind(pp)), at(own), at(Behind(p)), at(Behind(Behind(pp)))} {
		cell := func(a, b lower.Expr) lower.Place { return index(index(field(x, 1), a), b) }
		places = append(places, field(x, 2), cell(Num(i64, 2), Num(i64, 3)), cell(Get(i), Num(i64, 1)), cell(Num(i64, 1), Get(i)), cell(Get(i), Get(i)), cell(sum, sum))
	}
	slice := m.Param(Pointer(row))
	places = append(places, field(Behind(h), 1), field(Behind(h), 3), field(wide, 1), field(wide, 3), index(field(Behind(h), 2), Num(i64, 1<<31)), index(field(wide, 2), Num(i64, 1<<31)),
		index(&lower.Deref{Ptr: Bin(lower.PtrAdd, Get(slice), Get(i))}, Num(i64, 1)), index(&lower.Deref{Ptr: Bin(lower.PtrAdd, Get(slice), Num(i64, 2))}, Num(i64, 1)), index(&lower.Deref{Ptr: Bin(lower.PtrAdd, Get(slice), sum)}, sum))
	for _, place := range places {
		m.Set(place, Bin(lower.Add, Get(place), Num(place.Type(), 1)))
	}
	funcs = append(funcs, m.Func)

	m = New("addresses")
	big, i, p = m.Param(inner), m.Param(i64), m.Param(Pointer(inner))
	own = m.Local(inner)
	o := m.Param(Pointer(i64))
	m.Set(o, &lower.AddrOf{X: field(own, 0)})
	m.Set(o, &lower.AddrOf{X: field(big, 0)})
	m.Set(o, &lower.AddrOf{X: field(Behind(p), 0)})
	m.Set(o, &lower.AddrOf{X: &lower.Deref{Ptr: Bin(lower.PtrAdd, Get(o), Get(i))}})
	m.Set(o, &lower.AddrOf{X: &lower.Deref{Ptr: Bin(lower.PtrAdd, Get(o), Num(i64, 1))}})
	m.Set(field(big, 0), Get(field(own, 0)))
	funcs = append(funcs, m.Func)

	// Copies and zeros of every size that ends another way, and with every kind of
	// place on both sides.
	for _, size := range []int64{1, 2, 4, 7, 8, 15, 16, 31, 127, 128, 129, 135, 136, 4096} {
		t := bytes(size)
		m := New(fmt.Sprintf("copy%d", size))
		from, to, own := m.Param(Pointer(t)), m.Param(Pointer(t)), m.Local(t)
		m.Set(own, Get(Behind(from)))
		m.Set(Behind(to), Get(own))
		m.Set(Behind(to), &lower.Zero{Typ: t})
		funcs = append(funcs, m.Func)
	}
	t := bytes(24)
	m = New("copies")
	lists := m.Param(Pointer(&lower.Array{Len: 5, Elem: t}))
	i, from, own := m.Param(i64), m.Param(Pointer(t)), m.Local(t)
	kinds := []lower.Place{own, Behind(from), Far(lists, i), &lower.GlobalRef{Global: &lower.Global{Symbol: "bytes", Type: t}}, Behind(Behind(m.Param(Pointer(Pointer(t)))))}
	for _, dst := range kinds {
		for _, src := range kinds {
			m.Set(dst, Get(src))
		}
		m.Set(dst, &lower.Zero{Typ: t})
	}
	m.Result = t
	m.Add(&lower.If{Cond: Bin(lower.Eq, Get(i), Num(i64, 0)), Then: []lower.Stmt{&lower.Return{Value: &lower.Zero{Typ: t}}}}, &lower.Return{Value: Get(Far(lists, i))})
	return append(funcs, m.Func)
}

// Stmts returns functions with statements of every kind: calls with arguments
// everywhere, atomic operations, loops, and variables whose first value is seen or
// not.
func Stmts() []*lower.Func {
	i64, truth, f32, f64 := lower.Int64Type, lower.BoolType, &lower.Float{Bits: 32}, &lower.Float{Bits: 64}
	small, empty := &lower.Array{Len: 24, Elem: Int(false, 8)}, &lower.Struct{Name: "main_Empty"}
	var funcs []*lower.Func

	// Calls: what a function returns goes to a variable, to a far place and to nowhere.
	for _, result := range []lower.Type{nil, i64, Int(true, 8), f32, f64, small, empty} {
		name := "none"
		if result != nil {
			name = result.String()
		}
		m := New("call_" + name)
		callee := &lower.Func{Symbol: "callee", Name: "main.callee", Result: result, Params: []*lower.Local{{Type: lower.ContextPtr}}}
		typ := &lower.FuncPtr{Params: []lower.Type{lower.ContextPtr}, Result: result}
		held, behindOne := m.Param(typ), m.Param(Pointer(typ))
		dsts := []lower.Place{nil}
		if result != nil && result != lower.Type(empty) {
			dsts = append(dsts, m.Local(result), Behind(m.Param(Pointer(result))), Far(m.Param(Pointer(&lower.Array{Len: 5, Elem: result})), m.Param(i64)))
		}
		for _, dst := range dsts {
			for _, fn := range []lower.Expr{&lower.FuncAddr{Fn: callee}, Get(held), Get(Behind(behindOne))} {
				m.Add(&lower.CallStmt{Dst: dst, Fn: fn, Args: []lower.Expr{m.Context()}})
			}
		}
		funcs = append(funcs, m.Func)
	}

	// Arguments in registers and on the stack.
	m := New("arguments")
	callee := &lower.Func{Symbol: "takes", Name: "main.takes", Params: []*lower.Local{{Type: lower.ContextPtr}}}
	args := []lower.Expr{m.Context()}
	pass := func(e lower.Expr) {
		callee.Params = append(callee.Params, &lower.Local{Type: e.Type()})
		args = append(args, e)
	}
	n, d, s := m.Param(i64), m.Param(f64), m.Param(f32)
	taken, kept, given := m.Local(small), m.Local(small), m.Param(small)
	m.Set(m.Local(Pointer(small)), &lower.AddrOf{X: taken})
	m.Set(kept, Get(given))
	constant, variable := &lower.GlobalRef{Global: &lower.Global{Symbol: "constant", Type: small, ReadOnly: true}}, &lower.GlobalRef{Global: &lower.Global{Symbol: "variable", Type: small}}
	for range 2 {
		pass(Get(n))
		pass(Bin(lower.Add, Get(n), Num(i64, 1)))
		pass(Get(d))
		pass(Bin(lower.Add, Get(d), Get(d)))
		pass(Get(s))
		pass(Bin(lower.Add, Get(s), Get(s)))
		pass(&lower.Zero{Typ: empty})
		pass(Get(taken))
		pass(Get(kept))
		pass(Get(given))
		pass(Get(constant))
		pass(Get(variable))
		pass(&lower.Zero{Typ: small})
	}
	m.Add(&lower.CallStmt{Fn: &lower.FuncAddr{Fn: callee}, Args: args})
	funcs = append(funcs, m.Func)

	// Parameters in registers and on the stack, of which two structs change.
	m = New("parameters")
	var ints, floats []lower.Place
	for range 7 {
		ints, floats = append(ints, m.Param(Int(true, 16)), m.Param(i64)), append(floats, m.Param(f32), m.Param(f64))
	}
	m.Param(empty)
	written, read := m.Param(small), m.Param(small)
	m.Set(&lower.IndexOf{X: written, Index: Num(i64, 1)}, Get(&lower.IndexOf{X: read, Index: Num(i64, 2)}))
	for i := range ints[2:] {
		m.Set(ints[i], Get(ints[i+2]))
		m.Set(floats[i], Get(floats[i+2]))
	}
	m.Result = f32
	m.Add(&lower.Return{Value: Get(floats[4])})
	funcs = append(funcs, m.Func)

	// What has no size takes no place among odd ones, and one byte starts as zero.
	m = New("odd")
	c := m.Param(truth)
	m.Param(empty)
	o := m.Param(truth)
	m.Set(o, Get(m.Local(truth)))
	m.Set(c, Get(o))
	funcs = append(funcs, m.Func)

	for _, t := range []lower.Type{Int(true, 8), Int(false, 32), i64, lower.RawPtr} {
		m := New("atomic_" + t.String())
		p, x, o, list, i, b := m.Param(Pointer(t)), m.Param(t), m.Local(t), m.Param(Pointer(&lower.Array{Len: 5, Elem: t})), m.Param(i64), m.Local(truth)
		for op := lower.AtomicLoad; op <= lower.RegisterStore; op++ {
			a := &lower.Atomic{Op: op, Addr: Get(p)}
			switch op {
			case lower.AtomicLoad, lower.RegisterLoad:
			case lower.AtomicCompareAndSwap:
				a.Args = []lower.Expr{Get(x), Get(o)}
			default:
				a.Args = []lower.Expr{Get(x)}
			}
			switch op {
			case lower.AtomicStore, lower.RegisterStore:
				m.Add(a)
				continue
			case lower.AtomicCompareAndSwap:
				a.Dst = b
				m.Add(a)
				continue
			}
			without, distant := *a, *a
			a.Dst, distant.Dst = o, Far(list, i)
			m.Add(a, &without, &distant)
		}
		funcs = append(funcs, m.Func)
	}

	// Blocks and loops, a check that stands behind the function, and an end that
	// nothing reaches.
	m = New("flow")
	n, c = m.Param(i64), m.Param(truth)
	outer, inner := &lower.Label{Name: "outer", Used: true}, &lower.Label{Name: "inner", Used: true}
	step := &lower.Assign{Dst: n, Src: Bin(lower.Add, Get(n), Num(i64, 1))}
	leave := func(l *lower.Label) lower.Stmt {
		return &lower.If{Cond: Get(c), Then: []lower.Stmt{&lower.Break{Label: l}}}
	}
	m.Add(
		&lower.Loop{Label: outer, Body: []lower.Stmt{leave(outer), &lower.Block{Label: inner, Stmts: []lower.Stmt{leave(inner), step, leave(outer)}}, step}},
		&lower.If{Cond: Get(c), Then: []lower.Stmt{&lower.Panic{Kind: lower.IndexOutOfRange, Args: []lower.Expr{Get(n), Num(i64, 3)}}}},
		&lower.If{Cond: Get(c), Then: []lower.Stmt{&lower.Panic{Kind: lower.DivideByZero}}, Else: []lower.Stmt{step}},
		&lower.If{Cond: Get(c), Then: []lower.Stmt{step, &lower.Panic{Kind: lower.DivideByZero}}},
		&lower.Panic{Kind: lower.SliceOutOfRange, Args: []lower.Expr{Get(n), &lower.Convert{To: i64, X: Get(c)}, Num(i64, 1)}},
	)
	funcs = append(funcs, m.Func)

	// Which variables start as zero: one that is read first, one whose first value
	// stands in a block that ends before a read, one in the block itself, one that a
	// pointer leads to, one that is written to in parts, and one that nothing reads.
	m = New("starts")
	c, o = m.Param(truth), m.Param(i64)
	p := m.Param(Pointer(i64))
	array := &lower.Array{Len: 3, Elem: i64}
	before, inside, after, led, parts, whole, idle, tested, passed := m.Local(i64), m.Local(i64), m.Local(i64), m.Local(i64), m.Local(array), m.Local(i64), m.Local(i64), m.Local(truth), m.Local(i64)
	m.Set(o, Get(before))
	m.Set(before, Num(i64, 1))
	m.Add(&lower.If{Cond: Get(c), Then: []lower.Stmt{&lower.Assign{Dst: inside, Src: Num(i64, 2)}, &lower.Assign{Dst: after, Src: Num(i64, 3)}, &lower.Assign{Dst: o, Src: Get(inside)}},
		Else: []lower.Stmt{&lower.Assign{Dst: o, Src: Get(after)}}})
	m.Set(p, &lower.AddrOf{X: led})
	m.Set(&lower.IndexOf{X: parts, Index: Num(i64, 1)}, Num(i64, 4))
	m.Set(whole, Num(i64, 5))
	m.Add(&lower.Loop{Label: outer, Body: []lower.Stmt{&lower.Assign{Dst: o, Src: Bin(lower.Add, Get(whole), Get(o))}, &lower.Assign{Dst: whole, Src: Num(i64, 6)}, leave(outer)}})
	m.Add(&lower.If{Cond: Get(tested), Then: []lower.Stmt{&lower.CallStmt{Fn: &lower.FuncAddr{Fn: callee}, Args: []lower.Expr{m.Context(), Get(passed)}}}})
	m.Set(idle, Num(i64, 7))
	m.Result = i64
	m.Add(&lower.Return{Value: Get(o)})
	return append(funcs, m.Func)
}
