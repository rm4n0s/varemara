package amd64_test

import (
	"slices"

	"github.com/rm4n0s/varemara/internal/lower"
)

var (
	single, double = &lower.Float{Bits: 32}, &lower.Float{Bits: 64}
	allElems       = []lower.Type{
		intOf(true, 8), intOf(false, 8), intOf(true, 16), intOf(false, 16), intOf(true, 32), intOf(false, 32), intOf(true, 64), intOf(false, 64), single, double,
	}
)

// vecOf returns the vector of so many bytes.
func vecOf(elem lower.Type, size int64) *lower.Vec {
	return &lower.Vec{Elem: elem, N: int(size / lower.Sizeof(elem))}
}

// listedVectors returns functions with the operations on vectors of so many bytes, one
// for each type of the elements.
func listedVectors(size int64) []*lower.Func {
	var funcs []*lower.Func
	for _, elem := range allElems {
		t := vecOf(elem, size)
		_, isFloat := elem.(*lower.Float)
		bits := int(lower.Sizeof(elem)) * 8
		m := newMaking("vec_" + t.String())
		p, x, y, n, one := m.param(pointer(t)), m.local(t), m.local(t), m.param(lower.UintType), m.param(elem)
		mask := m.local(vecOf(intOf(false, bits), size))
		m.set(x, get(behind(p)))
		ops := []lower.Op{lower.Add, lower.Sub, lower.Mul}
		switch {
		case isFloat:
			ops = append(ops, lower.Div)
		case bits <= 16:
			ops = append(ops, lower.And, lower.Or, lower.Xor, lower.AndNot, lower.AddSat, lower.SubSat)
		}
		for _, op := range ops {
			m.set(x, &lower.VecBinary{Op: op, X: get(x), Y: get(y)})
		}
		for _, op := range []lower.Op{lower.Eq, lower.Ne, lower.Lt, lower.Le, lower.Gt, lower.Ge} {
			m.set(mask, &lower.VecBinary{Op: op, X: get(x), Y: get(y)})
		}
		unary := []lower.Op{lower.Neg, lower.Compl}
		if isFloat {
			unary[1] = lower.Sqrt
		} else {
			for _, op := range []lower.Op{lower.Shl, lower.Shr} {
				for _, count := range []lower.Expr{num(lower.UintType, 3), num(lower.UintType, int64(bits)), get(n)} {
					m.set(x, &lower.VecShift{Op: op, X: get(x), Count: count, Wide: true})
				}
				m.set(x, &lower.VecShift{Op: op, X: get(x), Count: get(n)})
			}
		}
		for _, op := range unary {
			m.set(x, &lower.VecUnary{Op: op, X: get(x)})
		}
		m.set(x, &lower.VecSelect{Mask: get(mask), X: get(x), Y: get(y)})
		m.set(x, &lower.VecSplat{Typ: t, X: get(one)})
		elems := make([]lower.Expr, t.N)
		for i := range elems {
			elems[i] = get(one)
			if i%2 == 1 {
				elems[i] = &lower.Const{Typ: elem, Bits: uint64(i + 1), Float: float64(i + 1)}
			}
		}
		m.set(x, &lower.VecLit{Typ: t, Elems: elems})
		m.set(m.local((&lower.VecBits{X: get(mask)}).Type()), &lower.VecBits{X: get(mask)})
		m.set(x, &lower.VecLoad{Typ: t, Ptr: &lower.Convert{To: pointer(elem), X: get(p)}})
		m.set(x, &lower.VecLoad{Typ: t, Ptr: &lower.Convert{To: pointer(elem), X: get(p)}, Len: get(n)})
		m.add(&lower.VecStore{Ptr: &lower.Convert{To: pointer(elem), X: get(p)}, X: get(x)},
			&lower.VecStore{Ptr: &lower.Convert{To: pointer(elem), X: get(p)}, X: get(x), Len: get(n)})
		funcs = append(funcs, m.Func)
	}

	m := newMaking("constants")
	bytes := vecOf(intOf(false, 8), size)
	x := m.local(bytes)
	for _, words := range [][]int64{{0, 0, 0, 0}, {-1, -1, -1, -1}, {7, 7, 7, 7}, {7, 0, 7, 0}, {7, 8, 7, 8}, {7, 8, 9, 10}, {7, 8, 7, 9}, {0, 8, 0, 0}, {5, 6, 5, 5}} {
		t := vecOf(lower.Int64Type, size)
		lit := &lower.VecLit{Typ: t}
		for i := range t.N {
			lit.Elems = append(lit.Elems, num(lower.Int64Type, words[i]))
		}
		m.set(x, &lower.VecCast{To: bytes, X: lit})
	}
	for _, elem := range allElems {
		t := vecOf(elem, size)
		m.set(x, &lower.VecCast{To: bytes, X: &lower.VecSplat{Typ: t, X: &lower.Const{Typ: elem, Bits: 0xfffffffffffffff5, Float: 2.5}}})
	}
	m.set(x, &lower.Zero{Typ: bytes})
	return append(funcs, m.Func, listedOperands(size))
}

// listedOperands is a function with vectors whose operands stand everywhere: ready
// ones, and ones that wait in the frame for the others.
func listedOperands(size int64) *lower.Func {
	t := vecOf(intOf(true, 32), size)
	pair := &lower.Struct{Name: "main_Two", Fields: []lower.Field{{Name: "n", Type: lower.Int64Type}, {Name: "v", Type: t}}}
	m := newMaking("operands")
	given, i, p, list, count := m.param(t), m.param(lower.Int64Type), m.param(pointer(pair)), m.param(pointer(&lower.Array{Len: 5, Elem: t})), m.param(lower.UintType)
	x, mask, whole := m.local(t), m.local(vecOf(intOf(false, 32), size)), m.local(pair)
	sum := func(a, b lower.Expr) lower.Expr { return &lower.VecBinary{Op: lower.Add, X: a, Y: b} }
	field := &lower.FieldOf{X: behind(p), Index: 1}
	ready, work := get(x), sum(get(x), get(given))
	for _, a := range []lower.Expr{ready, get(given), get(field), get(&lower.FieldOf{X: whole, Index: 1}), get(far(list, i)), work} {
		m.set(x, sum(a, ready))
		m.set(x, sum(ready, a))
		m.set(x, sum(a, work))
	}
	isBig := &lower.VecBinary{Op: lower.Gt, X: get(x), Y: get(given)}
	m.set(x, &lower.VecSelect{Mask: isBig, X: work, Y: work})
	m.set(x, &lower.VecSelect{Mask: get(mask), X: work, Y: ready})
	m.set(x, &lower.VecSelect{Mask: isBig, X: ready, Y: ready})
	m.set(far(list, i), work)
	m.set(field, work)
	m.set(far(list, i), get(x))
	more := bin(lower.Add, get(count), num(lower.UintType, 1))
	m.set(x, &lower.VecShift{Op: lower.Shl, X: work, Count: more})
	m.set(x, &lower.VecShift{Op: lower.Shr, X: work, Count: more, Wide: true})
	first := &lower.Convert{To: pointer(t.Elem), X: &lower.AddrOf{X: far(list, i)}}
	m.add(&lower.VecStore{Ptr: first, X: work}, &lower.VecStore{Ptr: first, X: work, Len: get(count)})
	m.set(x, &lower.VecLoad{Typ: t, Ptr: first, Len: get(count)})
	for _, at := range []lower.Expr{num(lower.Int64Type, 2), get(i), bin(lower.Add, get(i), num(lower.Int64Type, 1))} {
		for _, v := range []lower.Place{x, given, field, far(list, i)} {
			e := &lower.VecElem{X: v, Index: at}
			m.set(e, bin(lower.Add, get(e), num(t.Elem, 1)))
		}
	}
	callee := &lower.Func{Symbol: "gives", Name: "main.gives", Result: t, Params: []*lower.Local{{Type: lower.ContextPtr}, {Type: t}, {Type: t}}}
	m.add(&lower.CallStmt{Dst: x, Fn: &lower.FuncAddr{Fn: callee}, Args: []lower.Expr{m.context(), work, get(x)}},
		&lower.If{Cond: bin(lower.Eq, get(i), num(lower.Int64Type, 0)), Then: []lower.Stmt{&lower.Return{Value: work}}},
		&lower.If{Cond: bin(lower.Eq, get(i), num(lower.Int64Type, 1)), Then: []lower.Stmt{&lower.Panic{Kind: lower.DivideByZero}}},
		&lower.Return{Value: get(x)})
	m.Result = t
	return m.Func
}

// listedOrders returns functions that put the elements of vectors in another order, or
// convert them.
func listedOrders(sizes ...int64) []*lower.Func {
	var funcs []*lower.Func
	for _, size := range sizes {
		for _, elem := range []lower.Type{intOf(false, 8), intOf(false, 16), intOf(false, 32), intOf(false, 64)} {
			t := vecOf(elem, size)
			m := newMaking("order_" + t.String())
			x := m.local(t)
			order := func(at func(i int) int) {
				list := make([]int, t.N)
				for i := range list {
					list[i] = at(i)
				}
				m.set(x, &lower.VecPermute{X: get(x), Index: list})
			}
			half := t.N * 16 / int(size) // the elements of 128 bits
			for _, by := range []int{0, 1, half - 1, half, half + 1} {
				if by < t.N {
					order(func(i int) int { return (i + by) % t.N })
				}
			}
			order(func(i int) int { return t.N - 1 - i })
			order(func(i int) int { return i ^ 1 })
			order(func(i int) int { return i/half*half + (half-1-i%half)*3%half })
			order(func(i int) int { return i * 2 % t.N })
			order(func(int) int { return t.N - 1 })
			order(func(i int) int { return i%half/2 + i%2*(t.N-half) })
			if half == 8 {
				// Out of the lower or the upper four alone, and mixed.
				for _, four := range [][]int{{0, 1, 2, 3, 7, 6, 5, 4}, {4, 5, 6, 7, 0, 1, 2, 3}, {3, 3, 0, 0, 1, 1, 2, 2}, {5, 4, 4, 5, 6, 7, 7, 7}, {0, 4, 1, 5, 2, 6, 3, 7}, {0, 1, 2, 3, 4, 5, 6, 0}} {
					order(func(i int) int { return i/8*8 + four[i%8] })
					order(func(i int) int { return (i/8*8 + 8 + four[i%8]) % t.N })
				}
			}
			funcs = append(funcs, m.Func)
		}
		bytes := vecOf(intOf(false, 8), size)
		m := newMaking("lookup_" + bytes.String())
		x, y := m.local(bytes), m.local(bytes)
		m.set(x, &lower.VecLookup{X: get(x), Index: get(y)})
		funcs = append(funcs, m.Func)
	}

	m := newMaking("converted")
	for _, from := range allElems {
		for _, size := range sizes {
			x := m.local(vecOf(from, size))
			n := x.Type().(*lower.Vec).N
			_, fromFloat := from.(*lower.Float)
			for _, to := range allElems {
				at := vecOf(to, lower.Sizeof(to)*int64(n))
				_, toFloat := to.(*lower.Float)
				whole := lower.Sizeof(at)
				// What VecConvert has: 128 or 256 bits, half as many, as many or
				// twice as many bits for an element, and of the floats only what
				// becomes an int32.
				if at.Elem == from || whole != 16 && whole != 32 || max(size, whole) > sizes[len(sizes)-1] ||
					fromFloat && !toFloat && to != allElems[4] || !fromFloat && toFloat && lower.Sizeof(from) < 4 {
					continue
				}
				o := m.local(at)
				m.set(o, &lower.VecConvert{To: at, X: get(x)})
				if f, ok := from.(*lower.Int); ok && f.Signed && f.Bits <= 32 && whole < size && to.(*lower.Int).Signed {
					m.set(o, &lower.VecConvert{To: at, X: get(x), Saturate: true})
				}
			}
			for _, to := range allElems {
				_, toFloat := to.(*lower.Float)
				if size != 16 || lower.Sizeof(to) != 2*lower.Sizeof(from) || fromFloat && !toFloat || toFloat && lower.Sizeof(from) < 4 {
					continue
				}
				for _, high := range []bool{false, true} {
					o := m.local(vecOf(to, 16))
					m.set(o, &lower.VecWiden{To: vecOf(to, 16), X: get(x), High: high})
				}
			}
		}
	}
	funcs = append(funcs, m.Func)

	if slices.Contains(sizes, 32) {
		m = newMaking("halves")
		x, h := m.local(vecOf(double, 32)), m.local(vecOf(double, 16))
		m.set(h, &lower.VecHalf{X: get(x)})
		m.set(h, &lower.VecHalf{X: get(x), High: true})
		m.set(x, &lower.VecJoin{X: get(h), Y: get(h)})
		m.set(x, &lower.VecJoin{X: &lower.VecHalf{X: get(x), High: true}, Y: &lower.VecHalf{X: get(x)}})
		funcs = append(funcs, m.Func)
	}
	return funcs
}

// listedCrypto returns a function with the instructions for cryptography, which its
// processor has.
func listedCrypto() []*lower.Func {
	m := newMaking("crypto")
	t := vecOf(intOf(false, 32), 16)
	x, y, z := m.local(t), m.local(t), m.local(t)
	for _, name := range []string{"AESEnc", "AESEncLast", "AESDec", "AESDecLast", "SHA1NextE", "SHA1Msg1", "SHA1Msg2", "SHA256Msg1", "SHA256Msg2"} {
		m.set(x, &lower.VecInstr{Name: name, Typ: t, Args: []lower.Expr{get(x), get(y)}})
	}
	for choice := range 4 {
		m.set(x, &lower.VecInstr{Name: "CLMul", Typ: t, Args: []lower.Expr{get(x), get(y)}, Choice: choice})
		m.set(x, &lower.VecInstr{Name: "SHA1Rounds4", Typ: t, Args: []lower.Expr{get(x), get(y)}, Choice: choice})
	}
	m.set(x, &lower.VecInstr{Name: "SHA256Rounds2", Typ: t, Args: []lower.Expr{get(x), get(y), get(z)}})
	wide := vecOf(intOf(false, 32), 32)
	w := m.local(wide)
	m.set(w, &lower.VecJoin{X: &lower.VecInstr{Name: "SHA1Msg1", Typ: t, Args: []lower.Expr{get(x), get(y)}}, Y: get(z)})
	return []*lower.Func{m.Func}
}
