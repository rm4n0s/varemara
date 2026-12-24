package amd64_test

import (
	"fmt"

	"github.com/rm4n0s/varemara/internal/lower"
)

// listedReady returns functions with vectors of so many bytes that are ready when an
// operation asks for them: constants of every type of element, zeros and other views
// of a variable, beside operands that are worked out.
func listedReady(size int64) []*lower.Func {
	var funcs []*lower.Func
	for _, elem := range []lower.Type{intOf(false, 8), intOf(true, 16), intOf(false, 32), intOf(true, 64), single, double} {
		t := vecOf(elem, size)
		m := newMaking("ready_" + t.String())
		x, y := m.local(t), m.param(t)
		lit := &lower.VecLit{Typ: t}
		for i := range t.N {
			lit.Elems = append(lit.Elems, &lower.Const{Typ: elem, Bits: uint64(-i - 2), Float: float64(i) + 1.5})
		}
		add := func(a, b lower.Expr) lower.Expr { return &lower.VecBinary{Op: lower.Add, X: a, Y: b} }
		view := func(a lower.Expr) lower.Expr {
			return &lower.VecCast{To: t, X: &lower.VecCast{To: vecOf(lower.Int64Type, size), X: a}}
		}
		splat := &lower.VecSplat{Typ: t, X: &lower.Const{Typ: elem, Bits: 0xfffffffffffffff3, Float: 3.5}}
		for _, a := range []lower.Expr{lit, splat, &lower.Zero{Typ: t}, view(get(x))} {
			m.set(x, add(get(y), a))
			m.set(x, add(a, add(get(y), get(x))))
		}
		m.set(x, view(add(get(x), get(y))))
		m.set(x, add(view(add(get(x), get(y))), view(add(get(y), get(y)))))
		funcs = append(funcs, m.Func)
	}

	// Which of the four words of a constant are the same.
	m := newMaking("words")
	t := vecOf(lower.Int64Type, size)
	x := m.local(t)
	for _, words := range [][]int64{{1, 2, 1, 1}, {1, 1, 2, 1}, {1, 1, 1, 2}, {2, 1, 1, 1}, {1, 1, 2, 2}, {1, 2, 2, 1}, {1, 2, 1, 2}, {0, 0, 1, 2}, {1, 2, 0, 0}, {-1, -1, 0, 0}, {1, 2, 3, 2}, {1, 2, 1, 3}} {
		lit := &lower.VecLit{Typ: t}
		for i := range t.N {
			lit.Elems = append(lit.Elems, num(lower.Int64Type, words[i]))
		}
		m.set(x, &lower.VecBinary{Op: lower.Add, X: get(x), Y: lit})
	}
	funcs = append(funcs, m.Func)

	// A function whose vectors have no variable, before one without vectors.
	m = newMaking(fmt.Sprintf("bare%d", size))
	p, q := m.param(pointer(t)), m.param(pointer(t))
	m.set(behind(p), &lower.VecBinary{Op: lower.Add, X: get(behind(p)), Y: get(behind(q))})
	funcs = append(funcs, m.Func)
	m = newMaking("none")
	n := m.param(lower.Int64Type)
	m.set(n, num(lower.Int64Type, 1))
	return append(funcs, m.Func)
}

// listedWidened returns functions that convert vectors of 128 bits to ones of 256, in
// the variable and in the half of a vector that was worked out.
func listedWidened() []*lower.Func {
	var funcs []*lower.Func
	m := newMaking("widened")
	for _, from := range allElems {
		for _, to := range allElems {
			_, toFloat := to.(*lower.Float)
			_, fromFloat := from.(*lower.Float)
			if lower.Sizeof(to) != 2*lower.Sizeof(from) || fromFloat && !toFloat || toFloat && lower.Sizeof(from) < 4 {
				continue
			}
			m.set(m.local(vecOf(to, 32)), &lower.VecConvert{To: vecOf(to, 32), X: get(m.local(vecOf(from, 16)))})
		}
	}
	funcs = append(funcs, m.Func)

	// The half of a vector leaves the instructions with 256 bits.
	m = newMaking("half")
	word, long := intOf(false, 32), intOf(false, 64)
	whole, o := m.local(vecOf(word, 32)), m.local(vecOf(double, 32))
	low := &lower.VecHalf{X: &lower.VecBinary{Op: lower.Add, X: get(whole), Y: get(whole)}}
	m.set(o, &lower.VecConvert{To: vecOf(double, 32), X: low})
	small := m.local(vecOf(long, 16))
	m.set(small, &lower.VecWiden{To: vecOf(long, 16), X: low})
	m.set(small, &lower.VecWiden{To: vecOf(long, 16), X: low, High: true})
	funcs = append(funcs, m.Func)

	// A vector of 256 bits that is never in memory.
	m = newMaking("passing")
	part := m.local(vecOf(intOf(true, 16), 16))
	m.set(m.local(vecOf(intOf(true, 32), 16)), &lower.VecHalf{X: &lower.VecConvert{To: vecOf(intOf(true, 32), 32), X: get(part)}})
	return append(funcs, m.Func)
}

// listedShuffles returns a function with orders of 16 bits and more whose elements
// come from the edges of the halves and of the quarters of a vector.
func listedShuffles(size int64) []*lower.Func {
	m := newMaking("shuffles")
	for _, tt := range []struct {
		elem   lower.Type
		orders [][]int // the first ones; the others stay where they are
	}{
		{intOf(false, 16), [][]int{{4, 4, 5, 5, 7, 7, 6, 6}, {3, 2, 1, 0, 4, 5, 6, 7}, {0, 1, 2, 3, 3, 2, 1, 0}, {3, 2, 1, 0, 3, 3, 3, 3}, {0, 1, 2, 3, 4, 5, 6, 4}, {4, 5, 6, 7, 3, 0, 0, 0}}},
		{intOf(false, 32), [][]int{{0, 1, 2, 3, 6, 5, 4, 7}, {3, 2, 1, 0}, {0, 1, 2, 2}}},
		{intOf(false, 64), [][]int{{1, 0}, {2, 1, 0, 3}, {2, 2, 1, 0}}},
	} {
		t := vecOf(tt.elem, size)
		x := m.local(t)
		for _, order := range tt.orders {
			index := make([]int, t.N)
			for i := range index {
				index[i] = i
				if i < len(order) {
					index[i] = order[i] % t.N
				}
			}
			m.set(x, &lower.VecPermute{X: get(x), Index: index[:t.N]})
		}
		if size == 32 { // from the first element of the other half, and from the last
			index := make([]int, t.N)
			for i := range index {
				index[i] = i
			}
			index[t.N/2-1] = t.N / 2
			m.set(x, &lower.VecPermute{X: get(x), Index: index})
			index = append([]int(nil), index...)
			index[t.N/2-1], index[t.N/2] = t.N/2-1, t.N/2-1
			m.set(x, &lower.VecPermute{X: get(x), Index: index})
		}
	}
	funcs := []*lower.Func{m.Func}

	// The numbers that are converted one after the other wait behind a frame whose size
	// is 1 more than a multiple of 16.
	if size == 32 {
		m := newMaking("odd")
		p, long, odd := m.param(pointer(vecOf(single, 16))), m.local(vecOf(lower.Int64Type, 32)), m.local(lower.BoolType)
		m.set(behind(p), &lower.VecConvert{To: vecOf(single, 16), X: get(long)})
		m.set(m.param(lower.BoolType), get(odd))
		funcs = append(funcs, m.Func)
	}
	return funcs
}
