package amd64_test

import (
	"fmt"
	"math"

	"github.com/rm4n0s/varemara/internal/lower"
)

// A making is a function of the lowered form that a test puts together. Its first
// parameter is the context.
type making struct {
	*lower.Func
	params, locals int
}

func newMaking(name string) *making {
	m := &making{Func: &lower.Func{Symbol: name, Name: "main." + name, HasBody: true}}
	m.param(lower.ContextPtr)
	return m
}

// param and local add a variable.
func (m *making) param(t lower.Type) *lower.LocalRef {
	m.params++
	l := &lower.Local{Name: fmt.Sprintf("p%d", m.params), Type: t}
	m.Params = append(m.Params, l)
	return &lower.LocalRef{Local: l}
}

func (m *making) local(t lower.Type) *lower.LocalRef {
	m.locals++
	l := &lower.Local{Name: fmt.Sprintf("l%d", m.locals), Type: t}
	m.Locals = append(m.Locals, l)
	return &lower.LocalRef{Local: l}
}

func (m *making) add(s ...lower.Stmt) { m.Body = append(m.Body, s...) }

func (m *making) set(dst lower.Place, x lower.Expr) { m.add(&lower.Assign{Dst: dst, Src: x}) }

func (m *making) context() lower.Expr { return get(&lower.LocalRef{Local: m.Params[0]}) }

// get is the value in a place, and behind the place that a pointer in p leads to:
// one that needs a register.
func get(p lower.Place) lower.Expr     { return &lower.Load{X: p} }
func behind(p lower.Place) lower.Place { return &lower.Deref{Ptr: get(p)} }
func pointer(t lower.Type) lower.Type  { return &lower.Ptr{Elem: t} }
func bin(op lower.Op, x, y lower.Expr) lower.Expr {
	return &lower.Binary{Op: op, X: x, Y: y}
}

func intOf(signed bool, bits int) *lower.Int { return &lower.Int{Bits: bits, Signed: signed} }

func num(t lower.Type, v int64) lower.Expr { return &lower.Const{Typ: t, Bits: uint64(v)} }

// far is a place that takes every register: an element of an array behind a pointer,
// with an index that is worked out.
func far(list, i lower.Place) lower.Place {
	return &lower.IndexOf{X: behind(list), Index: bin(lower.Add, get(i), num(lower.Int64Type, 1))}
}

var allInts = []*lower.Int{intOf(true, 8), intOf(false, 8), intOf(true, 16), intOf(false, 16), intOf(true, 32), intOf(false, 32), intOf(true, 64), intOf(false, 64)}

// listedNumbers returns functions with the operations on integers, truth values and
// pointers.
func listedNumbers() []*lower.Func {
	var funcs []*lower.Func
	done := func(m *making) { funcs = append(funcs, m.Func) }
	i64, u64, truth := lower.Int64Type, lower.UintType, lower.BoolType
	comparisons := []lower.Op{lower.Eq, lower.Ne, lower.Lt, lower.Le, lower.Gt, lower.Ge}

	for _, t := range allInts {
		// The right side in a variable, and both sides behind pointers.
		m := newMaking("vars_" + t.String())
		x, y, n, to := m.param(t), m.param(t), m.param(u64), m.param(pointer(t))
		for _, op := range []lower.Op{lower.Add, lower.Sub, lower.Mul, lower.Div, lower.Rem, lower.And, lower.Or, lower.Xor, lower.AndNot} {
			m.set(x, bin(op, get(x), get(y)))
		}
		m.set(x, bin(lower.Add, get(y), get(behind(to))))
		m.set(x, bin(lower.Sub, get(behind(to)), bin(lower.Or, get(x), get(y))))
		for _, op := range []lower.Op{lower.Shl, lower.Shr} {
			m.set(x, bin(op, get(x), get(n)))
			m.set(x, &lower.Binary{Op: op, X: get(x), Y: get(n), Wide: true})
		}
		m.set(x, &lower.Unary{Op: lower.Neg, X: get(x)})
		m.set(x, &lower.Unary{Op: lower.Compl, X: get(x)})
		done(m)

		// The right side is a number.
		m = newMaking("numbers_" + t.String())
		x = m.param(t)
		for _, v := range []int64{5, -1, 1 << (t.Bits - 1)} {
			m.set(x, bin(lower.Add, get(x), num(t, v)))
		}
		for _, v := range []int64{0, 1, 8, 10, -1, 1 << (t.Bits - 2)} {
			m.set(x, bin(lower.Mul, get(x), num(t, v)))
		}
		for _, v := range []int64{1, 8, 7, -1, 1 << (t.Bits - 2)} {
			m.set(x, bin(lower.Div, get(x), num(t, v)))
			m.set(x, bin(lower.Rem, get(x), num(t, v)))
		}
		for _, op := range []lower.Op{lower.Shl, lower.Shr} {
			for _, v := range []int{0, 1, t.Bits - 1, t.Bits} {
				m.set(x, &lower.Binary{Op: op, X: get(x), Y: num(u64, int64(v)), Wide: true})
			}
		}
		done(m)

		m = newMaking("converted_" + t.String())
		x = m.param(t)
		for _, to := range allInts {
			o := m.param(to)
			m.set(o, &lower.Convert{To: to, X: bin(lower.Xor, get(x), num(t, 1))})
			m.set(o, &lower.Convert{To: to, X: get(x)})
		}
		done(m)
	}

	// The limits of a number in an instruction.
	m := newMaking("limits")
	x, w, u := m.param(i64), m.param(u64), m.param(intOf(false, 32))
	for _, v := range []int64{math.MaxInt32, math.MinInt32, math.MaxInt32 + 1, math.MinInt32 - 1} {
		m.set(x, bin(lower.Add, get(x), num(i64, v)))
		m.set(x, bin(lower.Mul, get(x), num(i64, v)))
		m.set(x, num(i64, v))
	}
	for _, v := range []int64{1 << 30, 1 << 31, 1 << 32} {
		m.set(w, bin(lower.Rem, get(w), num(u64, v)))
		m.set(w, bin(lower.Div, get(w), num(u64, v)))
	}
	m.set(u, bin(lower.And, get(u), num(u.Type(), math.MaxUint32)))
	m.set(u, bin(lower.Add, get(u), num(u.Type(), math.MaxUint32)))
	m.set(w, bin(lower.MulHigh, get(w), num(u64, 3)))
	m.set(w, &lower.Unary{Op: lower.BitLen, X: get(w)})
	m.set(w, &lower.Unary{Op: lower.TrailingZeros, X: get(w)})
	m.set(w, bin(lower.Add, &lower.CPUFeatures{}, get(w)))
	done(m)

	// Each comparison as a value and as a condition, both ways, with a variable, a
	// number and zero.
	for _, t := range []lower.Type{intOf(true, 8), intOf(false, 32), i64, u64, lower.RawPtr, truth} {
		m := newMaking("compared_" + t.String())
		x, y, b, o := m.param(t), m.param(t), m.param(truth), m.param(i64)
		for i, op := range comparisons {
			if _, isInt := t.(*lower.Int); !isInt && i > 1 {
				break
			}
			m.set(b, bin(op, get(x), get(y)))
			m.set(b, bin(op, get(x), num(t, 0)))
			m.add(&lower.If{Cond: bin(op, get(x), get(y)), Then: []lower.Stmt{&lower.Assign{Dst: o, Src: num(i64, int64(i))}}})
			m.add(&lower.If{Cond: &lower.Unary{Op: lower.Not, X: bin(op, get(x), num(t, 1))}, Then: []lower.Stmt{&lower.Assign{Dst: o, Src: num(i64, int64(i))}}})
		}
		done(m)
	}

	m = newMaking("truth")
	a, b, c, p, o := m.param(truth), m.param(truth), m.param(truth), m.param(pointer(truth)), m.param(i64)
	not := func(x lower.Expr) lower.Expr { return &lower.Unary{Op: lower.Not, X: x} }
	for i, cond := range []lower.Expr{
		get(a), not(get(a)), get(behind(p)), not(get(behind(p))), num(truth, 0), num(truth, 1), not(num(truth, 1)),
		bin(lower.And, get(a), get(b)), bin(lower.Or, get(a), get(b)), not(bin(lower.And, get(a), get(b))), not(bin(lower.Or, get(a), get(b))),
		bin(lower.Or, bin(lower.And, get(a), not(get(b))), get(c)), bin(lower.And, bin(lower.Or, get(a), get(b)), get(c)),
		bin(lower.Xor, get(a), get(b)), bin(lower.Eq, get(a), not(get(b))),
	} {
		m.add(&lower.If{Cond: cond, Then: []lower.Stmt{&lower.Assign{Dst: o, Src: num(i64, int64(i))}}, Else: []lower.Stmt{&lower.Assign{Dst: a, Src: cond}}})
	}
	for _, t := range []lower.Type{intOf(true, 8), i64, truth} {
		m.set(m.param(t), &lower.Convert{To: t, X: get(a)})
		m.set(m.param(t), &lower.Convert{To: t, X: not(get(a))})
	}
	done(m)

	// Pointers: the distances that an instruction has, and those that it has not.
	fn, data := &lower.Func{Symbol: "callee", Name: "main.callee"}, &lower.Data{Symbol: "text", Bytes: []byte("text")}
	global := &lower.Global{Symbol: "global", Type: &lower.Array{Len: 4, Elem: i64}}
	m = newMaking("pointers")
	raw, i := m.param(lower.RawPtr), m.param(i64)
	for _, size := range []int64{0, 1, 2, 3, 4, 8, 16, 24} {
		t := pointer(&lower.Array{Len: size, Elem: intOf(false, 8)})
		q := m.param(t)
		m.set(q, bin(lower.PtrAdd, get(q), get(i)))
		for _, n := range []int64{0, 1, -1} {
			m.set(q, bin(lower.PtrAdd, get(q), num(i64, n)))
		}
	}
	m.set(raw, bin(lower.PtrAdd, get(raw), get(i)))
	m.set(raw, bin(lower.PtrAdd, get(raw), num(i64, 1<<40)))
	m.set(raw, bin(lower.PtrAdd, get(raw), num(i64, math.MaxInt32)))
	m.set(raw, &lower.FuncAddr{Fn: fn})
	m.set(raw, &lower.DataAddr{Data: data})
	m.set(raw, &lower.Convert{To: lower.RawPtr, X: &lower.AddrOf{X: &lower.IndexOf{X: &lower.GlobalRef{Global: global}, Index: num(i64, 2)}}})
	m.set(raw, &lower.Convert{To: lower.RawPtr, X: &lower.AddrOf{X: &lower.IndexOf{X: &lower.GlobalRef{Global: global}, Index: get(i)}}})
	m.set(raw, &lower.Zero{Typ: lower.RawPtr})
	m.set(raw, &lower.Convert{To: lower.RawPtr, X: &lower.Convert{To: u64, X: get(raw)}})
	m.set(i, bin(lower.Add, &lower.Zero{Typ: i64}, get(i)))
	done(m)
	return funcs
}

// listedFloats returns functions with the operations on floats.
func listedFloats() []*lower.Func {
	var funcs []*lower.Func
	truth, i64 := lower.BoolType, lower.Int64Type
	for _, t := range []*lower.Float{{Bits: 32}, {Bits: 64}} {
		value := func(v float64) lower.Expr { return &lower.Const{Typ: t, Float: v} }
		m := newMaking("float_" + t.String())
		x, y, p, b, list, i := m.param(t), m.param(t), m.param(pointer(t)), m.param(truth), m.param(pointer(&lower.Array{Len: 9, Elem: t})), m.param(i64)
		for _, op := range []lower.Op{lower.Add, lower.Sub, lower.Mul, lower.Div} {
			m.set(x, bin(op, get(x), get(y)))
		}
		sum := bin(lower.Add, get(x), get(y))
		for _, e := range []lower.Expr{
			bin(lower.Add, get(x), sum), bin(lower.Mul, get(behind(p)), sum), bin(lower.Sub, get(x), value(1.5)), bin(lower.Sub, value(0), get(x)),
			bin(lower.Sub, value(math.Copysign(0, -1)), get(x)), bin(lower.Sub, &lower.Zero{Typ: t}, get(behind(p))),
			&lower.Unary{Op: lower.Neg, X: get(x)}, &lower.Unary{Op: lower.Sqrt, X: get(x)},
			value(2.5), value(0), get(y), &lower.Zero{Typ: t},
		} {
			m.set(x, e)
			m.set(far(list, i), e)
			m.set(behind(p), e)
		}
		for _, op := range []lower.Op{lower.Eq, lower.Ne, lower.Lt, lower.Le, lower.Gt, lower.Ge} {
			m.set(b, bin(op, get(x), get(y)))
			m.add(&lower.If{Cond: bin(op, get(x), get(y)), Then: []lower.Stmt{&lower.Assign{Dst: i, Src: num(i64, 1)}}})
			m.add(&lower.If{Cond: &lower.Unary{Op: lower.Not, X: bin(op, get(x), get(y))}, Then: []lower.Stmt{&lower.Assign{Dst: i, Src: num(i64, 1)}}})
		}
		m.Result = t
		m.add(&lower.Return{Value: sum})
		funcs = append(funcs, m.Func)

		m = newMaking("float_to_" + t.String())
		x = m.param(t)
		for _, from := range []lower.Type{&lower.Float{Bits: 32}, &lower.Float{Bits: 64}} {
			m.set(x, &lower.Convert{To: t, X: get(m.param(from))})
		}
		for _, from := range allInts {
			m.set(x, &lower.Convert{To: t, X: get(m.param(from))})
		}
		funcs = append(funcs, m.Func)

		m = newMaking("float_from_" + t.String())
		x = m.param(t)
		for _, to := range allInts {
			o := m.param(to)
			m.set(o, &lower.Convert{To: to, X: get(x), Saturating: true})
			m.set(o, &lower.Convert{To: to, X: get(x)})
		}
		funcs = append(funcs, m.Func)
	}
	return funcs
}

// listedPlaces returns functions with places of every kind, and with copies of
// structs from and to them.
func listedPlaces() []*lower.Func {
	i64, u8 := lower.Int64Type, intOf(false, 8)
	var funcs []*lower.Func
	bytes := func(n int64) lower.Type { return &lower.Array{Len: n, Elem: u8} }
	row := &lower.Array{Len: 4, Elem: intOf(true, 32)}
	inner := &lower.Struct{Name: "main_Inner", Fields: []lower.Field{{Name: "a", Type: i64}, {Name: "rows", Type: &lower.Array{Len: 3, Elem: row}}, {Name: "b", Type: intOf(true, 16)}}}
	huge := &lower.Struct{Name: "main_Huge", Fields: []lower.Field{{Name: "a", Type: bytes(1 << 30)}, {Name: "b", Type: i64}, {Name: "c", Type: bytes(1 << 32)}, {Name: "d", Type: i64}}}
	field := func(x lower.Place, i int) lower.Place { return &lower.FieldOf{X: x, Index: i} }
	index := func(x lower.Place, i lower.Expr) lower.Place { return &lower.IndexOf{X: x, Index: i} }
	at := func(x lower.Place) lower.Place { return &lower.Deref{Ptr: &lower.AddrOf{X: x}} }

	m := newMaking("places")
	big, i, p, h, pp := m.param(inner), m.param(i64), m.param(pointer(inner)), m.param(pointer(huge)), m.param(pointer(pointer(inner)))
	own, global, wide := m.local(inner), &lower.GlobalRef{Global: &lower.Global{Symbol: "inner", Type: inner}}, &lower.GlobalRef{Global: &lower.Global{Symbol: "huge", Type: huge}}
	cast := &lower.Deref{Ptr: &lower.Convert{To: pointer(inner), X: get(m.param(lower.RawPtr))}}
	odd := &lower.Deref{Ptr: &lower.Convert{To: pointer(inner), X: get(m.param(intOf(false, 32)))}}
	sum := bin(lower.Add, get(i), num(i64, 1))
	var places []lower.Place
	for _, x := range []lower.Place{own, big, global, behind(p), cast, odd, behind(behind(pp)), at(own), at(behind(p)), at(behind(behind(pp)))} {
		cell := func(a, b lower.Expr) lower.Place { return index(index(field(x, 1), a), b) }
		places = append(places, field(x, 2), cell(num(i64, 2), num(i64, 3)), cell(get(i), num(i64, 1)), cell(num(i64, 1), get(i)), cell(get(i), get(i)), cell(sum, sum))
	}
	slice := m.param(pointer(row))
	places = append(places, field(behind(h), 1), field(behind(h), 3), field(wide, 1), field(wide, 3), index(field(behind(h), 2), num(i64, 1<<31)), index(field(wide, 2), num(i64, 1<<31)),
		index(&lower.Deref{Ptr: bin(lower.PtrAdd, get(slice), get(i))}, num(i64, 1)), index(&lower.Deref{Ptr: bin(lower.PtrAdd, get(slice), num(i64, 2))}, num(i64, 1)), index(&lower.Deref{Ptr: bin(lower.PtrAdd, get(slice), sum)}, sum))
	for _, place := range places {
		m.set(place, bin(lower.Add, get(place), num(place.Type(), 1)))
	}
	funcs = append(funcs, m.Func)

	m = newMaking("addresses")
	big, i, p = m.param(inner), m.param(i64), m.param(pointer(inner))
	own = m.local(inner)
	o := m.param(pointer(i64))
	m.set(o, &lower.AddrOf{X: field(own, 0)})
	m.set(o, &lower.AddrOf{X: field(big, 0)})
	m.set(o, &lower.AddrOf{X: field(behind(p), 0)})
	m.set(o, &lower.AddrOf{X: &lower.Deref{Ptr: bin(lower.PtrAdd, get(o), get(i))}})
	m.set(o, &lower.AddrOf{X: &lower.Deref{Ptr: bin(lower.PtrAdd, get(o), num(i64, 1))}})
	m.set(field(big, 0), get(field(own, 0)))
	funcs = append(funcs, m.Func)

	// Copies and zeros of every size that ends another way, and with every kind of
	// place on both sides.
	for _, size := range []int64{1, 2, 4, 7, 8, 15, 16, 31, 127, 128, 129, 135, 136, 4096} {
		t := bytes(size)
		m := newMaking(fmt.Sprintf("copy%d", size))
		from, to, own := m.param(pointer(t)), m.param(pointer(t)), m.local(t)
		m.set(own, get(behind(from)))
		m.set(behind(to), get(own))
		m.set(behind(to), &lower.Zero{Typ: t})
		funcs = append(funcs, m.Func)
	}
	t := bytes(24)
	m = newMaking("copies")
	lists := m.param(pointer(&lower.Array{Len: 5, Elem: t}))
	i, from, own := m.param(i64), m.param(pointer(t)), m.local(t)
	kinds := []lower.Place{own, behind(from), far(lists, i), &lower.GlobalRef{Global: &lower.Global{Symbol: "bytes", Type: t}}, behind(behind(m.param(pointer(pointer(t)))))}
	for _, dst := range kinds {
		for _, src := range kinds {
			m.set(dst, get(src))
		}
		m.set(dst, &lower.Zero{Typ: t})
	}
	m.Result = t
	m.add(&lower.If{Cond: bin(lower.Eq, get(i), num(i64, 0)), Then: []lower.Stmt{&lower.Return{Value: &lower.Zero{Typ: t}}}}, &lower.Return{Value: get(far(lists, i))})
	return append(funcs, m.Func)
}

// listedStmts returns functions with statements of every kind: calls with arguments
// everywhere, atomic operations, loops, and variables whose first value is seen or
// not.
func listedStmts() []*lower.Func {
	i64, truth, f32, f64 := lower.Int64Type, lower.BoolType, &lower.Float{Bits: 32}, &lower.Float{Bits: 64}
	small, empty := &lower.Array{Len: 24, Elem: intOf(false, 8)}, &lower.Struct{Name: "main_Empty"}
	var funcs []*lower.Func

	// Calls: what a function returns goes to a variable, to a far place and to nowhere.
	for _, result := range []lower.Type{nil, i64, intOf(true, 8), f32, f64, small, empty} {
		name := "none"
		if result != nil {
			name = result.String()
		}
		m := newMaking("call_" + name)
		callee := &lower.Func{Symbol: "callee", Name: "main.callee", Result: result, Params: []*lower.Local{{Type: lower.ContextPtr}}}
		typ := &lower.FuncPtr{Params: []lower.Type{lower.ContextPtr}, Result: result}
		held, behindOne := m.param(typ), m.param(pointer(typ))
		dsts := []lower.Place{nil}
		if result != nil && result != lower.Type(empty) {
			dsts = append(dsts, m.local(result), behind(m.param(pointer(result))), far(m.param(pointer(&lower.Array{Len: 5, Elem: result})), m.param(i64)))
		}
		for _, dst := range dsts {
			for _, fn := range []lower.Expr{&lower.FuncAddr{Fn: callee}, get(held), get(behind(behindOne))} {
				m.add(&lower.CallStmt{Dst: dst, Fn: fn, Args: []lower.Expr{m.context()}})
			}
		}
		funcs = append(funcs, m.Func)
	}

	// Arguments in registers and on the stack.
	m := newMaking("arguments")
	callee := &lower.Func{Symbol: "takes", Name: "main.takes", Params: []*lower.Local{{Type: lower.ContextPtr}}}
	args := []lower.Expr{m.context()}
	pass := func(e lower.Expr) {
		callee.Params = append(callee.Params, &lower.Local{Type: e.Type()})
		args = append(args, e)
	}
	n, d, s := m.param(i64), m.param(f64), m.param(f32)
	taken, kept, given := m.local(small), m.local(small), m.param(small)
	m.set(m.local(pointer(small)), &lower.AddrOf{X: taken})
	m.set(kept, get(given))
	constant, variable := &lower.GlobalRef{Global: &lower.Global{Symbol: "constant", Type: small, ReadOnly: true}}, &lower.GlobalRef{Global: &lower.Global{Symbol: "variable", Type: small}}
	for range 2 {
		pass(get(n))
		pass(bin(lower.Add, get(n), num(i64, 1)))
		pass(get(d))
		pass(bin(lower.Add, get(d), get(d)))
		pass(get(s))
		pass(bin(lower.Add, get(s), get(s)))
		pass(&lower.Zero{Typ: empty})
		pass(get(taken))
		pass(get(kept))
		pass(get(given))
		pass(get(constant))
		pass(get(variable))
		pass(&lower.Zero{Typ: small})
	}
	m.add(&lower.CallStmt{Fn: &lower.FuncAddr{Fn: callee}, Args: args})
	funcs = append(funcs, m.Func)

	// Parameters in registers and on the stack, of which two structs change.
	m = newMaking("parameters")
	var ints, floats []lower.Place
	for range 7 {
		ints, floats = append(ints, m.param(intOf(true, 16)), m.param(i64)), append(floats, m.param(f32), m.param(f64))
	}
	m.param(empty)
	written, read := m.param(small), m.param(small)
	m.set(&lower.IndexOf{X: written, Index: num(i64, 1)}, get(&lower.IndexOf{X: read, Index: num(i64, 2)}))
	for i := range ints[2:] {
		m.set(ints[i], get(ints[i+2]))
		m.set(floats[i], get(floats[i+2]))
	}
	m.Result = f32
	m.add(&lower.Return{Value: get(floats[4])})
	funcs = append(funcs, m.Func)

	// What has no size takes no place among odd ones, and one byte starts as zero.
	m = newMaking("odd")
	c := m.param(truth)
	m.param(empty)
	o := m.param(truth)
	m.set(o, get(m.local(truth)))
	m.set(c, get(o))
	funcs = append(funcs, m.Func)

	for _, t := range []lower.Type{intOf(true, 8), intOf(false, 32), i64, lower.RawPtr} {
		m := newMaking("atomic_" + t.String())
		p, x, o, list, i, b := m.param(pointer(t)), m.param(t), m.local(t), m.param(pointer(&lower.Array{Len: 5, Elem: t})), m.param(i64), m.local(truth)
		for op := lower.AtomicLoad; op <= lower.RegisterStore; op++ {
			a := &lower.Atomic{Op: op, Addr: get(p)}
			switch op {
			case lower.AtomicLoad, lower.RegisterLoad:
			case lower.AtomicCompareAndSwap:
				a.Args = []lower.Expr{get(x), get(o)}
			default:
				a.Args = []lower.Expr{get(x)}
			}
			switch op {
			case lower.AtomicStore, lower.RegisterStore:
				m.add(a)
				continue
			case lower.AtomicCompareAndSwap:
				a.Dst = b
				m.add(a)
				continue
			}
			without, distant := *a, *a
			a.Dst, distant.Dst = o, far(list, i)
			m.add(a, &without, &distant)
		}
		funcs = append(funcs, m.Func)
	}

	// Blocks and loops, a check that stands behind the function, and an end that
	// nothing reaches.
	m = newMaking("flow")
	n, c = m.param(i64), m.param(truth)
	outer, inner := &lower.Label{Name: "outer", Used: true}, &lower.Label{Name: "inner", Used: true}
	step := &lower.Assign{Dst: n, Src: bin(lower.Add, get(n), num(i64, 1))}
	leave := func(l *lower.Label) lower.Stmt {
		return &lower.If{Cond: get(c), Then: []lower.Stmt{&lower.Break{Label: l}}}
	}
	m.add(
		&lower.Loop{Label: outer, Body: []lower.Stmt{leave(outer), &lower.Block{Label: inner, Stmts: []lower.Stmt{leave(inner), step, leave(outer)}}, step}},
		&lower.If{Cond: get(c), Then: []lower.Stmt{&lower.Panic{Kind: lower.IndexOutOfRange, Args: []lower.Expr{get(n), num(i64, 3)}}}},
		&lower.If{Cond: get(c), Then: []lower.Stmt{&lower.Panic{Kind: lower.DivideByZero}}, Else: []lower.Stmt{step}},
		&lower.If{Cond: get(c), Then: []lower.Stmt{step, &lower.Panic{Kind: lower.DivideByZero}}},
		&lower.Panic{Kind: lower.SliceOutOfRange, Args: []lower.Expr{get(n), &lower.Convert{To: i64, X: get(c)}, num(i64, 1)}},
	)
	funcs = append(funcs, m.Func)

	// Which variables start as zero: one that is read first, one whose first value
	// stands in a block that ends before a read, one in the block itself, one that a
	// pointer leads to, one that is written to in parts, and one that nothing reads.
	m = newMaking("starts")
	c, o = m.param(truth), m.param(i64)
	p := m.param(pointer(i64))
	array := &lower.Array{Len: 3, Elem: i64}
	before, inside, after, led, parts, whole, idle, tested, passed := m.local(i64), m.local(i64), m.local(i64), m.local(i64), m.local(array), m.local(i64), m.local(i64), m.local(truth), m.local(i64)
	m.set(o, get(before))
	m.set(before, num(i64, 1))
	m.add(&lower.If{Cond: get(c), Then: []lower.Stmt{&lower.Assign{Dst: inside, Src: num(i64, 2)}, &lower.Assign{Dst: after, Src: num(i64, 3)}, &lower.Assign{Dst: o, Src: get(inside)}},
		Else: []lower.Stmt{&lower.Assign{Dst: o, Src: get(after)}}})
	m.set(p, &lower.AddrOf{X: led})
	m.set(&lower.IndexOf{X: parts, Index: num(i64, 1)}, num(i64, 4))
	m.set(whole, num(i64, 5))
	m.add(&lower.Loop{Label: outer, Body: []lower.Stmt{&lower.Assign{Dst: o, Src: bin(lower.Add, get(whole), get(o))}, &lower.Assign{Dst: whole, Src: num(i64, 6)}, leave(outer)}})
	m.add(&lower.If{Cond: get(tested), Then: []lower.Stmt{&lower.CallStmt{Fn: &lower.FuncAddr{Fn: callee}, Args: []lower.Expr{m.context(), get(passed)}}}})
	m.set(idle, num(i64, 7))
	m.Result = i64
	m.add(&lower.Return{Value: get(o)})
	return append(funcs, m.Func)
}
