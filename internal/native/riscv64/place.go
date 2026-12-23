package riscv64

import (
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/native/walk"
	"github.com/rm4n0s/varemara/internal/rewrite"
)

// The address of a place is a Mem that may be more than an instruction can say: any
// distance. reach and lea turn it into what an instruction takes. An index is added
// to the base with an instruction of its own, since no address has one.

// direct returns the address of a place that needs no instruction: a
// variable in the frame, a global, or a part of one at a fixed distance.
func (g *Gen) direct(p lower.Place) (Mem, bool) {
	switch p := p.(type) {
	case *lower.LocalRef:
		s := g.vars.Slots[p.Local]
		return inFrame(s.Off), !s.ByAddr
	case *lower.GlobalRef:
		return MemSym(g.syms.Symbol(p.Global), 0), true
	case *lower.FieldOf:
		m, ok := g.direct(p.X)
		return m.near(lower.Offsetof(p.X.Type().(*lower.Struct), p.Index), ok)
	case *lower.IndexOf:
		return g.directElem(p, p.X, p.Index)
	case *lower.Deref:
		if a, ok := p.Ptr.(*lower.AddrOf); ok && g.applies(rewrite.PlaceOfAddress, ofAddress) {
			return g.direct(a.X)
		}
	case *lower.VecElem: // which lies in memory as that of an array
		return g.directElem(p, p.X, p.Index)
	}
	return Mem{}, false
}

// directElem is direct for the place p, the element index of the array or the
// vector x.
func (g *Gen) directElem(p, x lower.Place, index lower.Expr) (Mem, bool) {
	n, ok := g.distance(index, lower.Sizeof(p.Type()))
	if !ok {
		return Mem{}, false
	}
	m, ok := g.direct(x)
	return m.near(n, ok)
}

// at returns the address that lies n bytes behind m, which is near.
func (m Mem) at(n int64) Mem {
	m.Disp += n
	return m
}

// near returns the address that lies n bytes behind m, and whether that is
// near enough for a distance. It is not when ok is false.
func (m Mem) near(n int64, ok bool) (Mem, bool) {
	if n < 0 || n > walk.Farthest || m.Disp+n > walk.Farthest {
		return Mem{}, false
	}
	return m.at(n), ok
}

// farFrom returns the address that lies n bytes behind m, for any n. It may use
// a0 and t3.
func (g *Gen) farFrom(m Mem, n int64) Mem {
	if near, ok := m.near(n, true); ok {
		return near
	}
	g.lea(A0, m)
	g.addTo(A0, A0, n)
	return MemB(A0, 0)
}

// semi returns the address of a place that needs one register: what a
// pointer in a direct place points to, or a part of that at a fixed
// distance. It loads the pointer into r and changes no other register. It
// also takes every direct place. The second result says whether the place
// was one of these; when it was not, no code is written.
func (g *Gen) semi(p lower.Place, r Reg) (Mem, bool) {
	if m, ok := g.direct(p); ok {
		return m, true
	}
	if !walk.IsNear(p) {
		return Mem{}, false
	}
	switch p := p.(type) {
	case *lower.LocalRef: // a large parameter
		return g.pointer(r, inFrame(g.vars.Slots[p.Local].Off)), true
	case *lower.FieldOf:
		m, ok := g.semi(p.X, r)
		if ok {
			m = m.at(lower.Offsetof(p.X.Type().(*lower.Struct), p.Index))
		}
		return m, ok
	case *lower.IndexOf:
		return g.semiElem(p, p.X, p.Index, r)
	case *lower.VecElem:
		return g.semiElem(p, p.X, p.Index, r)
	case *lower.Deref:
		switch ptr := p.Ptr.(type) {
		case *lower.Load:
			if m, ok := g.direct(ptr.X); ok {
				return g.pointer(r, m), true
			}
		case *lower.AddrOf:
			if g.applies(rewrite.PlaceOfAddress, ofAddress) {
				return g.semi(ptr.X, r)
			}
		case *lower.Convert: // from one pointer type to another
			if load, ok := ptr.X.(*lower.Load); ok && walk.ClassOf(load.Type()) == walk.ClassInt && width(load.Type()) == W64 {
				if m, ok := g.direct(load.X); ok {
					return g.pointer(r, m), true
				}
			}
		}
	}
	return Mem{}, false
}

// pointer loads the pointer at m into r and returns the memory that it points to.
func (g *Gen) pointer(r Reg, m Mem) Mem {
	g.load(lower.Uint64Type, r, m)
	return MemB(r, 0)
}

// semiElem is semi for the place p, the element index of the array or the
// vector x.
func (g *Gen) semiElem(p, x lower.Place, index lower.Expr, r Reg) (Mem, bool) {
	n, ok := g.distance(index, lower.Sizeof(p.Type()))
	if !ok {
		return Mem{}, false
	}
	m, ok := g.semi(x, r)
	return m.at(n), ok
}

// addr returns the address of any place. It may change what value may change, and
// what it returns may name a0 and a1.
func (g *Gen) addr(p lower.Place) Mem {
	if m, ok := g.semi(p, A0); ok {
		return m
	}
	switch p := p.(type) {
	case *lower.FieldOf:
		return g.farFrom(g.addr(p.X), lower.Offsetof(p.X.Type().(*lower.Struct), p.Index))

	case *lower.Deref:
		if a, ok := p.Ptr.(*lower.AddrOf); ok && g.applies(rewrite.PlaceOfAddress, ofAddress) {
			return g.addr(a.X)
		}
		// An element of a slice: the pointer and the index stay apart.
		if sum, ok := p.Ptr.(*lower.Binary); ok && sum.Op == lower.PtrAdd {
			if _, constant := sum.Y.(*lower.Const); !constant {
				g.xy(sum.X, sum.Y)
				return g.scaled(MemB(A0, 0), lower.Sizeof(p.Type()))
			}
		}
		g.value(p.Ptr)
		return MemB(A0, 0)

	case *lower.IndexOf:
		return g.addrElem(p, p.X, p.Index)
	case *lower.VecElem:
		return g.addrElem(p, p.X, p.Index)
	}
	g.notYet("a place")
	return Mem{}
}

// addrElem is addr for the place p, the element index of the array or the
// vector x.
func (g *Gen) addrElem(p, x lower.Place, index lower.Expr) Mem {
	size := lower.Sizeof(p.Type())
	if n, ok := g.distance(index, size); ok {
		return g.farFrom(g.addr(x), n)
	}
	if g.simple(index) {
		// The index changes a1 alone, and comes second.
		m := g.free(g.addr(x))
		g.simpleTo(A1, index)
		return g.scaled(m, size)
	}
	g.value(index)
	w := g.wait(A0)
	m := g.free(g.addr(x))
	g.resume(w, A1)
	return g.scaled(m, size)
}

// free returns the address m as one that an index can be added to: in a register
// that is not a1.
func (g *Gen) free(m Mem) Mem {
	if m.Sym < 0 && m.Base != A1 {
		return m
	}
	g.lea(A0, m)
	return MemB(A0, 0)
}

// scaled adds the index in a1, of elements with the size given, to the
// address m, which is free. The result goes through a0. It may change a1 and t3.
func (g *Gen) scaled(m Mem, size int64) Mem {
	if size == 0 {
		if _, ok := g.Rules.Apply(rewrite.OffsetOfNothing, ofAddress, 0, 0); ok {
			return m
		}
	}
	g.times(A1, lower.IntType, size)
	g.Buf.RRR(ADD, A0, m.Base, A1)
	m.Base = A0
	return m
}

// times multiplies the 64 bits in r by n. The bits above those of the type t do
// not count. It may change t3.
func (g *Gen) times(r Reg, t lower.Type, n int64) {
	if shift, ok := g.ruled(rewrite.MultiplyPower, t, uint64(n)); ok {
		g.shiftLeft(r, shift)
		return
	}
	g.Buf.MovI(T3, n)
	g.Buf.RRR(MUL, r, r, T3)
}

// addTo writes r = n + v. It may change t3, when r is n.
func (g *Gen) addTo(r, n Reg, v int64) {
	b := &g.Buf
	if v == 0 && r == n {
		return
	}
	if Small(v) {
		b.RRI(ADDI, r, n, v)
		return
	}
	tmp := r
	if r == n {
		tmp = T3
	}
	b.MovI(tmp, v)
	b.RRR(ADD, r, n, tmp)
}

// lea writes the address of m into r. It changes no other register, but t3 when
// m names r and lies far from it.
func (g *Gen) lea(r Reg, m Mem) {
	if m.Sym >= 0 {
		g.Buf.AddrSym(r, m.Sym, m.Disp)
		return
	}
	g.addTo(r, m.Base, m.Disp)
}

// reach returns the address m, which is that of no symbol, with a distance that an
// instruction takes. It may write a part of the address into tmp, and change t3 when
// m names tmp.
func (g *Gen) reach(m Mem, tmp Reg) Mem {
	if Small(m.Disp) {
		return m
	}
	low := low12(m.Disp)
	g.addTo(tmp, m.Base, m.Disp-low)
	return MemB(tmp, low)
}

// store writes a value of the type t that is in r to m. It may change t2, which
// r is not.
func (g *Gen) store(t lower.Type, m Mem, r Reg) { g.storeWidth(width(t), m, r) }

func (g *Gen) storeWidth(w Width, m Mem, r Reg) {
	if m.Sym >= 0 {
		g.Buf.StoreSym(w, r, m.Sym, m.Disp, T2)
		return
	}
	m = g.reach(m, T2)
	g.Buf.Store(w, r, m.Base, m.Disp)
}

// load reads a value of the type t, an integer, a truth value or a pointer, from m
// into r, and extends it to 64 bits. It changes no other register, but t3 when m
// names r and lies far from it.
func (g *Gen) load(t lower.Type, r Reg, m Mem) {
	w, signed := width(t), walk.Signed(t)
	if m.Sym >= 0 {
		g.Buf.LoadSym(w, signed, r, m.Sym, m.Disp)
		return
	}
	m = g.reach(m, r)
	g.Buf.Load(w, signed, r, m.Base, m.Disp)
}

// inlineCopy is the number of loads and stores up to which a struct is copied, or
// made zero, without a loop.
const inlineCopy = 16

// block is the number of bytes that one round of a loop over words copies, or makes
// zero.
const block = 32

// spread returns m as an address from which the n bytes there are reached. It may
// write the address into tmp.
func (g *Gen) spread(m Mem, n int64, tmp Reg) Mem {
	if m.Sym < 0 && Small(m.Disp) && Small(m.Disp+n) {
		return m
	}
	g.lea(tmp, m)
	return MemB(tmp, 0)
}

// atOnce returns the largest width that a value with the alignment may be read and
// written with. A processor may be very slow at an address that is no multiple of
// the width.
func atOnce(align int64) Width { return Width(min(max(align, 1), 8)) }

// copy copies a value of the type t from src to dst. It may change t2 to t6.
func (g *Gen) copy(dst, src Mem, t lower.Type) {
	b := &g.Buf
	n, w := lower.Sizeof(t), atOnce(lower.Alignof(t))
	if n <= inlineCopy*int64(w) {
		dst, src = g.spread(dst, n, T3), g.spread(src, n, T2)
		g.copyInline(dst, src, n, w)
		return
	}
	g.lea(T3, dst)
	g.lea(T2, src)
	dst, src = MemB(T3, 0), MemB(T2, 0)
	slow, done := b.NewLabel(), b.NewLabel()
	if w < W64 {
		// The two may lie at multiples of 8 all the same: most do.
		b.RRR(OR, T4, T2, T3)
		b.RRI(ANDI, T4, T4, 7)
		b.Branch(NE, T4, Zero, slow)
	}
	if n >= block {
		g.addTo(T5, T2, n&^(block-1))
		again := b.NewLabel()
		b.Bind(again)
		g.copyInline(dst, src, block, W64)
		b.RRI(ADDI, T2, T2, block)
		b.RRI(ADDI, T3, T3, block)
		b.Branch(NE, T2, T5, again)
	}
	g.copyInline(dst, src, n%block, W64)
	if w < W64 {
		b.J(done)
		b.Bind(slow)
		g.addTo(T5, T2, n)
		again := b.NewLabel()
		b.Bind(again)
		g.copyInline(dst, src, int64(w), w)
		b.RRI(ADDI, T2, T2, int64(w))
		b.RRI(ADDI, T3, T3, int64(w))
		b.Branch(NE, T2, T5, again)
	}
	b.Bind(done)
}

// copyInline copies n bytes with reads and writes of w and, for the rest, of less.
// It changes t4.
func (g *Gen) copyInline(dst, src Mem, n int64, w Width) {
	for ; w > 0; w /= 2 {
		for size := int64(w); n >= size; n -= size {
			g.Buf.Load(w, false, T4, src.Base, src.Disp)
			g.Buf.Store(w, T4, dst.Base, dst.Disp)
			dst, src = dst.at(size), src.at(size)
		}
	}
}

// zeroOf makes a value of the type t zero. It may change t3 to t5.
func (g *Gen) zeroOf(dst Mem, t lower.Type) { g.zero(dst, lower.Sizeof(t), lower.Alignof(t)) }

// zero makes n bytes zero, whose address is a multiple of align. It may change t3
// to t5.
func (g *Gen) zero(dst Mem, n, align int64) {
	b := &g.Buf
	w := atOnce(align)
	if n <= inlineCopy*int64(w) {
		g.zeroInline(g.spread(dst, n, T3), n, w)
		return
	}
	g.lea(T3, dst)
	dst = MemB(T3, 0)
	slow, done := b.NewLabel(), b.NewLabel()
	if w < W64 {
		b.RRI(ANDI, T4, T3, 7)
		b.Branch(NE, T4, Zero, slow)
	}
	if n >= block {
		g.addTo(T5, T3, n&^(block-1))
		again := b.NewLabel()
		b.Bind(again)
		g.zeroInline(dst, block, W64)
		b.RRI(ADDI, T3, T3, block)
		b.Branch(NE, T3, T5, again)
	}
	g.zeroInline(dst, n%block, W64)
	if w < W64 {
		b.J(done)
		b.Bind(slow)
		g.addTo(T5, T3, n)
		again := b.NewLabel()
		b.Bind(again)
		g.zeroInline(dst, int64(w), w)
		b.RRI(ADDI, T3, T3, int64(w))
		b.Branch(NE, T3, T5, again)
	}
	b.Bind(done)
}

// zeroInline makes n bytes zero with writes of w and, for the rest, of less.
func (g *Gen) zeroInline(dst Mem, n int64, w Width) {
	for ; w > 0; w /= 2 {
		for size := int64(w); n >= size; n -= size {
			g.Buf.Store(w, Zero, dst.Base, dst.Disp)
			dst = dst.at(size)
		}
	}
}
