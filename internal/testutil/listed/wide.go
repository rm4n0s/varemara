package listed

import (
	"fmt"

	"github.com/rm4n0s/varemara/internal/lower"
)

// Ready returns functions with vectors of so many bytes that are ready when an
// operation asks for them: constants of every type of element, zeros and other views
// of a variable, beside operands that are worked out.
func Ready(size int64) []*lower.Func {
	var funcs []*lower.Func
	for _, elem := range []lower.Type{Int(false, 8), Int(true, 16), Int(false, 32), Int(true, 64), Single, Double} {
		t := Vec(elem, size)
		m := New("ready_" + t.String())
		x, y := m.Local(t), m.Param(t)
		lit := &lower.VecLit{Typ: t}
		for i := range t.N {
			lit.Elems = append(lit.Elems, &lower.Const{Typ: elem, Bits: uint64(-i - 2), Float: float64(i) + 1.5})
		}
		add := func(a, b lower.Expr) lower.Expr { return &lower.VecBinary{Op: lower.Add, X: a, Y: b} }
		view := func(a lower.Expr) lower.Expr {
			return &lower.VecCast{To: t, X: &lower.VecCast{To: Vec(lower.Int64Type, size), X: a}}
		}
		splat := &lower.VecSplat{Typ: t, X: &lower.Const{Typ: elem, Bits: 0xfffffffffffffff3, Float: 3.5}}
		for _, a := range []lower.Expr{lit, splat, &lower.Zero{Typ: t}, view(Get(x))} {
			m.Set(x, add(Get(y), a))
			m.Set(x, add(a, add(Get(y), Get(x))))
		}
		m.Set(x, view(add(Get(x), Get(y))))
		m.Set(x, add(view(add(Get(x), Get(y))), view(add(Get(y), Get(y)))))
		funcs = append(funcs, m.Func)
	}

	// Which of the four words of a constant are the same.
	m := New("words")
	t := Vec(lower.Int64Type, size)
	x := m.Local(t)
	for _, words := range [][]int64{{1, 2, 1, 1}, {1, 1, 2, 1}, {1, 1, 1, 2}, {2, 1, 1, 1}, {1, 1, 2, 2}, {1, 2, 2, 1}, {1, 2, 1, 2}, {0, 0, 1, 2}, {1, 2, 0, 0}, {-1, -1, 0, 0}, {1, 2, 3, 2}, {1, 2, 1, 3}} {
		lit := &lower.VecLit{Typ: t}
		for i := range t.N {
			lit.Elems = append(lit.Elems, Num(lower.Int64Type, words[i]))
		}
		m.Set(x, &lower.VecBinary{Op: lower.Add, X: Get(x), Y: lit})
	}
	funcs = append(funcs, m.Func)

	// A function whose vectors have no variable, before one without vectors.
	m = New(fmt.Sprintf("bare%d", size))
	p, q := m.Param(Pointer(t)), m.Param(Pointer(t))
	m.Set(Behind(p), &lower.VecBinary{Op: lower.Add, X: Get(Behind(p)), Y: Get(Behind(q))})
	funcs = append(funcs, m.Func)
	m = New("none")
	n := m.Param(lower.Int64Type)
	m.Set(n, Num(lower.Int64Type, 1))
	return append(funcs, m.Func)
}

// Widened returns functions that convert vectors of 128 bits to ones of 256, in
// the variable and in the half of a vector that was worked out.
func Widened() []*lower.Func {
	var funcs []*lower.Func
	m := New("widened")
	for _, from := range allElems {
		for _, to := range allElems {
			_, toFloat := to.(*lower.Float)
			_, fromFloat := from.(*lower.Float)
			if lower.Sizeof(to) != 2*lower.Sizeof(from) || fromFloat && !toFloat || toFloat && lower.Sizeof(from) < 4 {
				continue
			}
			m.Set(m.Local(Vec(to, 32)), &lower.VecConvert{To: Vec(to, 32), X: Get(m.Local(Vec(from, 16)))})
		}
	}
	funcs = append(funcs, m.Func)

	// The half of a vector leaves the instructions with 256 bits.
	m = New("half")
	word, long := Int(false, 32), Int(false, 64)
	whole, o := m.Local(Vec(word, 32)), m.Local(Vec(Double, 32))
	low := &lower.VecHalf{X: &lower.VecBinary{Op: lower.Add, X: Get(whole), Y: Get(whole)}}
	m.Set(o, &lower.VecConvert{To: Vec(Double, 32), X: low})
	small := m.Local(Vec(long, 16))
	m.Set(small, &lower.VecWiden{To: Vec(long, 16), X: low})
	m.Set(small, &lower.VecWiden{To: Vec(long, 16), X: low, High: true})
	funcs = append(funcs, m.Func)

	// A vector of 256 bits that is never in memory.
	m = New("passing")
	part := m.Local(Vec(Int(true, 16), 16))
	m.Set(m.Local(Vec(Int(true, 32), 16)), &lower.VecHalf{X: &lower.VecConvert{To: Vec(Int(true, 32), 32), X: Get(part)}})
	return append(funcs, m.Func)
}

// Shuffles returns a function with orders of 16 bits and more whose elements
// come from the edges of the halves and of the quarters of a vector.
func Shuffles(size int64) []*lower.Func {
	m := New("shuffles")
	for _, tt := range []struct {
		elem   lower.Type
		orders [][]int // the first ones; the others stay where they are
	}{
		{Int(false, 16), [][]int{{4, 4, 5, 5, 7, 7, 6, 6}, {3, 2, 1, 0, 4, 5, 6, 7}, {0, 1, 2, 3, 3, 2, 1, 0}, {3, 2, 1, 0, 3, 3, 3, 3}, {0, 1, 2, 3, 4, 5, 6, 4}, {4, 5, 6, 7, 3, 0, 0, 0}}},
		{Int(false, 32), [][]int{{0, 1, 2, 3, 6, 5, 4, 7}, {3, 2, 1, 0}, {0, 1, 2, 2}}},
		{Int(false, 64), [][]int{{1, 0}, {2, 1, 0, 3}, {2, 2, 1, 0}}},
	} {
		t := Vec(tt.elem, size)
		x := m.Local(t)
		for _, order := range tt.orders {
			index := make([]int, t.N)
			for i := range index {
				index[i] = i
				if i < len(order) {
					index[i] = order[i] % t.N
				}
			}
			m.Set(x, &lower.VecPermute{X: Get(x), Index: index[:t.N]})
		}
		if size == 32 { // from the first element of the other half, and from the last
			index := make([]int, t.N)
			for i := range index {
				index[i] = i
			}
			index[t.N/2-1] = t.N / 2
			m.Set(x, &lower.VecPermute{X: Get(x), Index: index})
			index = append([]int(nil), index...)
			index[t.N/2-1], index[t.N/2] = t.N/2-1, t.N/2-1
			m.Set(x, &lower.VecPermute{X: Get(x), Index: index})
		}
	}
	funcs := []*lower.Func{m.Func}

	// The numbers that are converted one after the other wait behind a frame whose size
	// is 1 more than a multiple of 16.
	if size == 32 {
		m := New("odd")
		p, long, odd := m.Param(Pointer(Vec(Single, 16))), m.Local(Vec(lower.Int64Type, 32)), m.Local(lower.BoolType)
		m.Set(Behind(p), &lower.VecConvert{To: Vec(Single, 16), X: Get(long)})
		m.Set(m.Param(lower.BoolType), Get(odd))
		funcs = append(funcs, m.Func)
	}
	return funcs
}
