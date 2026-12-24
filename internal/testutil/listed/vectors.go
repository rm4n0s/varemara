package listed

import (
	"slices"

	"github.com/rm4n0s/varemara/internal/lower"
)

// The types of floats.
var (
	Single = &lower.Float{Bits: 32}
	Double = &lower.Float{Bits: 64}

	allElems = []lower.Type{
		Int(true, 8), Int(false, 8), Int(true, 16), Int(false, 16), Int(true, 32), Int(false, 32), Int(true, 64), Int(false, 64), Single, Double,
	}
)

// Vec returns the vector of so many bytes.
func Vec(elem lower.Type, size int64) *lower.Vec {
	return &lower.Vec{Elem: elem, N: int(size / lower.Sizeof(elem))}
}

// Vectors returns functions with the operations on vectors of so many bytes, one
// for each type of the elements.
func Vectors(size int64) []*lower.Func {
	var funcs []*lower.Func
	for _, elem := range allElems {
		t := Vec(elem, size)
		_, isFloat := elem.(*lower.Float)
		bits := int(lower.Sizeof(elem)) * 8
		m := New("vec_" + t.String())
		p, x, y, n, one := m.Param(Pointer(t)), m.Local(t), m.Local(t), m.Param(lower.UintType), m.Param(elem)
		mask := m.Local(Vec(Int(false, bits), size))
		m.Set(x, Get(Behind(p)))
		ops := []lower.Op{lower.Add, lower.Sub, lower.Mul}
		switch {
		case isFloat:
			ops = append(ops, lower.Div)
		case bits <= 16:
			ops = append(ops, lower.And, lower.Or, lower.Xor, lower.AndNot, lower.AddSat, lower.SubSat)
		}
		for _, op := range ops {
			m.Set(x, &lower.VecBinary{Op: op, X: Get(x), Y: Get(y)})
		}
		for _, op := range []lower.Op{lower.Eq, lower.Ne, lower.Lt, lower.Le, lower.Gt, lower.Ge} {
			m.Set(mask, &lower.VecBinary{Op: op, X: Get(x), Y: Get(y)})
		}
		unary := []lower.Op{lower.Neg, lower.Compl}
		if isFloat {
			unary[1] = lower.Sqrt
		} else {
			for _, op := range []lower.Op{lower.Shl, lower.Shr} {
				for _, count := range []lower.Expr{Num(lower.UintType, 3), Num(lower.UintType, int64(bits)), Get(n)} {
					m.Set(x, &lower.VecShift{Op: op, X: Get(x), Count: count, Wide: true})
				}
				m.Set(x, &lower.VecShift{Op: op, X: Get(x), Count: Get(n)})
			}
		}
		for _, op := range unary {
			m.Set(x, &lower.VecUnary{Op: op, X: Get(x)})
		}
		m.Set(x, &lower.VecSelect{Mask: Get(mask), X: Get(x), Y: Get(y)})
		m.Set(x, &lower.VecSplat{Typ: t, X: Get(one)})
		elems := make([]lower.Expr, t.N)
		for i := range elems {
			elems[i] = Get(one)
			if i%2 == 1 {
				elems[i] = &lower.Const{Typ: elem, Bits: uint64(i + 1), Float: float64(i + 1)}
			}
		}
		m.Set(x, &lower.VecLit{Typ: t, Elems: elems})
		m.Set(m.Local((&lower.VecBits{X: Get(mask)}).Type()), &lower.VecBits{X: Get(mask)})
		m.Set(x, &lower.VecLoad{Typ: t, Ptr: &lower.Convert{To: Pointer(elem), X: Get(p)}})
		m.Set(x, &lower.VecLoad{Typ: t, Ptr: &lower.Convert{To: Pointer(elem), X: Get(p)}, Len: Get(n)})
		m.Add(&lower.VecStore{Ptr: &lower.Convert{To: Pointer(elem), X: Get(p)}, X: Get(x)},
			&lower.VecStore{Ptr: &lower.Convert{To: Pointer(elem), X: Get(p)}, X: Get(x), Len: Get(n)})
		funcs = append(funcs, m.Func)
	}

	m := New("constants")
	bytes := Vec(Int(false, 8), size)
	x := m.Local(bytes)
	for _, words := range [][]int64{{0, 0, 0, 0}, {-1, -1, -1, -1}, {7, 7, 7, 7}, {7, 0, 7, 0}, {7, 8, 7, 8}, {7, 8, 9, 10}, {7, 8, 7, 9}, {0, 8, 0, 0}, {5, 6, 5, 5}} {
		t := Vec(lower.Int64Type, size)
		lit := &lower.VecLit{Typ: t}
		for i := range t.N {
			lit.Elems = append(lit.Elems, Num(lower.Int64Type, words[i]))
		}
		m.Set(x, &lower.VecCast{To: bytes, X: lit})
	}
	for _, elem := range allElems {
		t := Vec(elem, size)
		m.Set(x, &lower.VecCast{To: bytes, X: &lower.VecSplat{Typ: t, X: &lower.Const{Typ: elem, Bits: 0xfffffffffffffff5, Float: 2.5}}})
	}
	m.Set(x, &lower.Zero{Typ: bytes})
	return append(funcs, m.Func, Operands(size))
}

// Operands is a function with vectors whose operands stand everywhere: ready
// ones, and ones that wait in the frame for the others.
func Operands(size int64) *lower.Func {
	t := Vec(Int(true, 32), size)
	pair := &lower.Struct{Name: "main_Two", Fields: []lower.Field{{Name: "n", Type: lower.Int64Type}, {Name: "v", Type: t}}}
	m := New("operands")
	given, i, p, list, count := m.Param(t), m.Param(lower.Int64Type), m.Param(Pointer(pair)), m.Param(Pointer(&lower.Array{Len: 5, Elem: t})), m.Param(lower.UintType)
	x, mask, whole := m.Local(t), m.Local(Vec(Int(false, 32), size)), m.Local(pair)
	sum := func(a, b lower.Expr) lower.Expr { return &lower.VecBinary{Op: lower.Add, X: a, Y: b} }
	field := &lower.FieldOf{X: Behind(p), Index: 1}
	ready, work := Get(x), sum(Get(x), Get(given))
	for _, a := range []lower.Expr{ready, Get(given), Get(field), Get(&lower.FieldOf{X: whole, Index: 1}), Get(Far(list, i)), work} {
		m.Set(x, sum(a, ready))
		m.Set(x, sum(ready, a))
		m.Set(x, sum(a, work))
	}
	isBig := &lower.VecBinary{Op: lower.Gt, X: Get(x), Y: Get(given)}
	m.Set(x, &lower.VecSelect{Mask: isBig, X: work, Y: work})
	m.Set(x, &lower.VecSelect{Mask: Get(mask), X: work, Y: ready})
	m.Set(x, &lower.VecSelect{Mask: isBig, X: ready, Y: ready})
	m.Set(Far(list, i), work)
	m.Set(field, work)
	m.Set(Far(list, i), Get(x))
	more := Bin(lower.Add, Get(count), Num(lower.UintType, 1))
	m.Set(x, &lower.VecShift{Op: lower.Shl, X: work, Count: more})
	m.Set(x, &lower.VecShift{Op: lower.Shr, X: work, Count: more, Wide: true})
	first := &lower.Convert{To: Pointer(t.Elem), X: &lower.AddrOf{X: Far(list, i)}}
	m.Add(&lower.VecStore{Ptr: first, X: work}, &lower.VecStore{Ptr: first, X: work, Len: Get(count)})
	m.Set(x, &lower.VecLoad{Typ: t, Ptr: first, Len: Get(count)})
	for _, at := range []lower.Expr{Num(lower.Int64Type, 2), Get(i), Bin(lower.Add, Get(i), Num(lower.Int64Type, 1))} {
		for _, v := range []lower.Place{x, given, field, Far(list, i)} {
			e := &lower.VecElem{X: v, Index: at}
			m.Set(e, Bin(lower.Add, Get(e), Num(t.Elem, 1)))
		}
	}
	callee := &lower.Func{Symbol: "gives", Name: "main.gives", Result: t, Params: []*lower.Local{{Type: lower.ContextPtr}, {Type: t}, {Type: t}}}
	m.Add(&lower.CallStmt{Dst: x, Fn: &lower.FuncAddr{Fn: callee}, Args: []lower.Expr{m.Context(), work, Get(x)}},
		&lower.If{Cond: Bin(lower.Eq, Get(i), Num(lower.Int64Type, 0)), Then: []lower.Stmt{&lower.Return{Value: work}}},
		&lower.If{Cond: Bin(lower.Eq, Get(i), Num(lower.Int64Type, 1)), Then: []lower.Stmt{&lower.Panic{Kind: lower.DivideByZero}}},
		&lower.Return{Value: Get(x)})
	m.Result = t
	return m.Func
}

// Orders returns functions that put the elements of vectors in another order, or
// convert them.
func Orders(sizes ...int64) []*lower.Func {
	var funcs []*lower.Func
	for _, size := range sizes {
		for _, elem := range []lower.Type{Int(false, 8), Int(false, 16), Int(false, 32), Int(false, 64)} {
			t := Vec(elem, size)
			m := New("order_" + t.String())
			x := m.Local(t)
			order := func(at func(i int) int) {
				list := make([]int, t.N)
				for i := range list {
					list[i] = at(i)
				}
				m.Set(x, &lower.VecPermute{X: Get(x), Index: list})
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
		bytes := Vec(Int(false, 8), size)
		m := New("lookup_" + bytes.String())
		x, y := m.Local(bytes), m.Local(bytes)
		m.Set(x, &lower.VecLookup{X: Get(x), Index: Get(y)})
		funcs = append(funcs, m.Func)
	}

	m := New("converted")
	for _, from := range allElems {
		for _, size := range sizes {
			x := m.Local(Vec(from, size))
			n := x.Type().(*lower.Vec).N
			_, fromFloat := from.(*lower.Float)
			for _, to := range allElems {
				at := Vec(to, lower.Sizeof(to)*int64(n))
				_, toFloat := to.(*lower.Float)
				whole := lower.Sizeof(at)
				// What VecConvert has: 128 or 256 bits, half as many, as many or
				// twice as many bits for an element, and of the floats only what
				// becomes an int32.
				if at.Elem == from || whole != 16 && whole != 32 || max(size, whole) > sizes[len(sizes)-1] ||
					fromFloat && !toFloat && to != allElems[4] || !fromFloat && toFloat && lower.Sizeof(from) < 4 {
					continue
				}
				o := m.Local(at)
				m.Set(o, &lower.VecConvert{To: at, X: Get(x)})
				if f, ok := from.(*lower.Int); ok && f.Signed && f.Bits <= 32 && whole < size && to.(*lower.Int).Signed {
					m.Set(o, &lower.VecConvert{To: at, X: Get(x), Saturate: true})
				}
			}
			for _, to := range allElems {
				_, toFloat := to.(*lower.Float)
				if size != 16 || lower.Sizeof(to) != 2*lower.Sizeof(from) || fromFloat && !toFloat || toFloat && lower.Sizeof(from) < 4 {
					continue
				}
				for _, high := range []bool{false, true} {
					o := m.Local(Vec(to, 16))
					m.Set(o, &lower.VecWiden{To: Vec(to, 16), X: Get(x), High: high})
				}
			}
		}
	}
	funcs = append(funcs, m.Func)

	if slices.Contains(sizes, 32) {
		m = New("halves")
		x, h := m.Local(Vec(Double, 32)), m.Local(Vec(Double, 16))
		m.Set(h, &lower.VecHalf{X: Get(x)})
		m.Set(h, &lower.VecHalf{X: Get(x), High: true})
		m.Set(x, &lower.VecJoin{X: Get(h), Y: Get(h)})
		m.Set(x, &lower.VecJoin{X: &lower.VecHalf{X: Get(x), High: true}, Y: &lower.VecHalf{X: Get(x)}})
		funcs = append(funcs, m.Func)
	}
	return funcs
}

// Crypto returns a function with the instructions for cryptography, which its
// processor has.
func Crypto() []*lower.Func {
	m := New("crypto")
	t := Vec(Int(false, 32), 16)
	x, y, z := m.Local(t), m.Local(t), m.Local(t)
	for _, name := range []string{"AESEnc", "AESEncLast", "AESDec", "AESDecLast", "SHA1NextE", "SHA1Msg1", "SHA1Msg2", "SHA256Msg1", "SHA256Msg2"} {
		m.Set(x, &lower.VecInstr{Name: name, Typ: t, Args: []lower.Expr{Get(x), Get(y)}})
	}
	for choice := range 4 {
		m.Set(x, &lower.VecInstr{Name: "CLMul", Typ: t, Args: []lower.Expr{Get(x), Get(y)}, Choice: choice})
		m.Set(x, &lower.VecInstr{Name: "SHA1Rounds4", Typ: t, Args: []lower.Expr{Get(x), Get(y)}, Choice: choice})
	}
	m.Set(x, &lower.VecInstr{Name: "SHA256Rounds2", Typ: t, Args: []lower.Expr{Get(x), Get(y), Get(z)}})
	wide := Vec(Int(false, 32), 32)
	w := m.Local(wide)
	m.Set(w, &lower.VecJoin{X: &lower.VecInstr{Name: "SHA1Msg1", Typ: t, Args: []lower.Expr{Get(x), Get(y)}}, Y: Get(z)})
	return []*lower.Func{m.Func}
}
