package amd64

import (
	"math"

	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/rewrite"
)

// direct returns the address of a place that needs no instruction: a
// variable in the frame, a global, or a part of one at a fixed distance.
func (g *Gen) direct(p lower.Place) (Mem, bool) {
	switch p := p.(type) {
	case *lower.LocalRef:
		s := g.locals[p.Local]
		return MemB(RBP, s.off), !s.byAddr
	case *lower.GlobalRef:
		return MemSym(g.syms.Symbol(p.Global), 0), true
	case *lower.FieldOf:
		m, ok := g.direct(p.X)
		return m.near(lower.Offsetof(p.X.Type().(*lower.Struct), p.Index), ok)
	case *lower.IndexOf:
		return g.directElem(p, p.X, p.Index)
	case *lower.Deref:
		if a, ok := p.Ptr.(*lower.AddrOf); ok && g.applies(rewrite.PlaceOfAddress, address) {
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
	m.Disp = int32(int64(m.Disp) + n)
	return m
}

// farthest is the distance from a register or a symbol up to which it stands
// in the instruction. One has room for twice as much; the rest is for what
// lies behind the place.
const farthest = 1 << 30

// near returns the address that lies n bytes behind m, and whether that is
// near enough for an instruction. It is not when ok is false.
func (m Mem) near(n int64, ok bool) (Mem, bool) {
	if n < 0 || n > farthest || int64(m.Disp)+n > farthest {
		return Mem{}, false
	}
	return m.at(n), ok
}

// far returns the address that lies n bytes behind m, for any n. It may use
// rax and r11.
func (g *Gen) far(m Mem, n int64) Mem {
	if near, ok := m.near(n, true); ok {
		return near
	}
	b := &g.Buf
	b.Lea(RAX, m)
	b.MovRI(R11, n)
	b.AluRR(ADD, W64, RAX, R11)
	return MemB(RAX, 0)
}

// isNear reports whether the parts at a fixed distance that the place p is
// made of lie near what it starts with, together.
func isNear(p lower.Place) bool {
	for n := int64(0); n >= 0 && n <= farthest; {
		switch q := p.(type) {
		case *lower.FieldOf:
			n += lower.Offsetof(q.X.Type().(*lower.Struct), q.Index)
			p = q.X
		case *lower.IndexOf:
			n += fixed(q, q.Index)
			p = q.X
		case *lower.VecElem:
			n += fixed(q, q.Index)
			p = q.X
		case *lower.Deref:
			a, ok := q.Ptr.(*lower.AddrOf)
			if !ok {
				return true
			}
			p = a.X
		default:
			return true
		}
	}
	return false
}

// fixed returns how far the place p, an element, lies behind the first one,
// when the index is a constant.
func fixed(p lower.Place, index lower.Expr) int64 {
	if c, ok := index.(*lower.Const); ok {
		return int64(c.Bits) * lower.Sizeof(p.Type())
	}
	return 0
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
	if !isNear(p) {
		return Mem{}, false
	}
	switch p := p.(type) {
	case *lower.LocalRef: // a large parameter
		g.Buf.MovRM(W64, r, MemB(RBP, g.locals[p.Local].off))
		return MemB(r, 0), true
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
				g.Buf.MovRM(W64, r, m)
				return MemB(r, 0), true
			}
		case *lower.AddrOf:
			if g.applies(rewrite.PlaceOfAddress, address) {
				return g.semi(ptr.X, r)
			}
		case *lower.Convert: // from one pointer type to another
			if load, ok := ptr.X.(*lower.Load); ok && classOf(load.Type()) == classInt && width(load.Type()) == W64 {
				if m, ok := g.direct(load.X); ok {
					g.Buf.MovRM(W64, r, m)
					return MemB(r, 0), true
				}
			}
		}
	}
	return Mem{}, false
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

// addr returns the address of any place. It may use rax, rcx and r11 for it, and
// what it returns may name them.
func (g *Gen) addr(p lower.Place) Mem {
	if m, ok := g.semi(p, RAX); ok {
		return m
	}
	switch p := p.(type) {
	case *lower.FieldOf:
		return g.far(g.addr(p.X), lower.Offsetof(p.X.Type().(*lower.Struct), p.Index))

	case *lower.Deref:
		if a, ok := p.Ptr.(*lower.AddrOf); ok && g.applies(rewrite.PlaceOfAddress, address) {
			return g.addr(a.X)
		}
		// An element of a slice: the pointer and the index stay apart.
		if sum, ok := p.Ptr.(*lower.Binary); ok && sum.Op == lower.PtrAdd {
			if _, constant := sum.Y.(*lower.Const); !constant {
				g.xy(sum.X, sum.Y)
				return g.scaled(MemB(RAX, 0), RCX, lower.Sizeof(p.Type()))
			}
		}
		g.value(p.Ptr)
		return MemB(RAX, 0)

	case *lower.IndexOf:
		return g.addrElem(p, p.X, p.Index)
	case *lower.VecElem:
		return g.addrElem(p, p.X, p.Index)
	}
	g.notYet("a place")
	return MemB(RAX, 0) // the code goes on until the function ends
}

// addrElem is addr for the place p, the element index of the array or the
// vector x.
func (g *Gen) addrElem(p, x lower.Place, index lower.Expr) Mem {
	b := &g.Buf
	size := lower.Sizeof(p.Type())
	if n, ok := g.distance(index, size); ok {
		return g.far(g.addr(x), n)
	}
	if g.simple(index) {
		// The index changes rcx alone, and comes second.
		m := g.addr(x)
		if m.uses(RCX) || m.Sym >= 0 {
			b.Lea(RAX, m)
			m = MemB(RAX, 0)
		}
		g.simpleTo(RCX, index)
		return g.scaled(m, RCX, size)
	}
	g.value(index)
	b.Push(RAX)
	m := g.addr(x)
	if m.uses(RCX) || m.Sym >= 0 {
		b.Lea(RAX, m)
		m = MemB(RAX, 0)
	}
	b.Pop(RCX)
	return g.scaled(m, RCX, size)
}

// uses reports whether the address names the register.
func (m Mem) uses(r Reg) bool { return m.Base == r || m.Index == r }

// scaled adds the index in r, of elements with the size given, to the
// address m, which has no index yet. It may change r.
func (g *Gen) scaled(m Mem, r Reg, size int64) Mem {
	switch size {
	case 1, 2, 4, 8:
		return MemBI(m.Base, r, uint8(size), m.Disp)
	case 0:
		if _, ok := g.Rules.Apply(rewrite.OffsetOfNothing, address, 0, 0); ok {
			return m
		}
	}
	g.times(r, lower.IntType, size)
	return MemBI(m.Base, r, 1, m.Disp)
}

// times multiplies the 64 bits in r by n. The bits above those of the type t do
// not count.
func (g *Gen) times(r Reg, t lower.Type, n int64) {
	b := &g.Buf
	shift, isPower := g.ruled(rewrite.MultiplyPower, t, uint64(n))
	switch {
	case isPower:
		g.shiftLeft(r, shift)
	case n >= math.MinInt32 && n <= math.MaxInt32:
		b.ImulRRI(W64, r, r, int32(n))
	default:
		b.MovRI(R11, n)
		b.ImulRR(W64, r, R11)
	}
}

// store writes a value of the type t that is in r to m.
func (g *Gen) store(t lower.Type, m Mem, r Reg) {
	g.Buf.MovMR(width(t), m, r)
}

// load reads a value of the type t, of the class classInt, from m into r, and
// extends it to 64 bits.
func (g *Gen) load(t lower.Type, r Reg, m Mem) {
	w := width(t)
	switch {
	case w == W64:
		g.Buf.MovRM(W64, r, m)
	case signed(t):
		g.Buf.MovSXM(w, r, m)
	default:
		g.Buf.MovZXM(w, r, m)
	}
}

// inlineCopy is the number of bytes up to which a struct is copied, or made
// zero, with moves and not with an instruction that repeats.
const inlineCopy = 128

// copy copies n bytes from src to dst. It may change rsi, rdi, rcx, r11 and
// xmm15, after it has used both addresses.
func (g *Gen) copy(dst, src Mem, n int64) {
	b := &g.Buf
	if n > inlineCopy {
		b.Lea(RDI, dst)
		b.Lea(RSI, src)
		b.MovRI(RCX, n/8)
		b.RepMovsq()
		if rest := n % 8; rest > 0 {
			g.copyWords(MemB(RDI, 0), MemB(RSI, 0), rest)
		}
		return
	}
	for ; n >= 16; n -= 16 {
		b.MovupsXM(X15, src)
		b.MovupsMX(dst, X15)
		dst, src = dst.at(16), src.at(16)
	}
	g.copyWords(dst, src, n)
}

// copyWords copies fewer than 16 bytes, in whole words.
func (g *Gen) copyWords(dst, src Mem, n int64) {
	for _, w := range [...]Width{W64, W32, W16, W8} {
		if size := w.bytes(); n >= size {
			if w == W64 || w == W32 {
				g.Buf.MovRM(w, R11, src)
			} else {
				g.Buf.MovZXM(w, R11, src)
			}
			g.Buf.MovMR(w, dst, R11)
			dst, src = dst.at(size), src.at(size)
			n -= size
		}
	}
}

func (w Width) bytes() int64 {
	switch w {
	case W8:
		return 1
	case W16:
		return 2
	case W32:
		return 4
	}
	return 8
}

// zero makes n bytes zero. It may change rdi, rcx, rax and xmm15, after it
// has used the address.
func (g *Gen) zero(dst Mem, n int64) {
	b := &g.Buf
	if n > inlineCopy {
		b.Lea(RDI, dst)
		b.MovRI(RCX, n/8)
		b.MovRI(RAX, 0)
		b.RepStosq()
		for _, w := range [...]Width{W32, W16, W8} {
			if n%8&w.bytes() != 0 {
				b.MovMI(w, MemB(RDI, 0), 0)
				b.AluRI(ADD, W64, RDI, int32(w.bytes()))
			}
		}
		return
	}
	if n >= 16 {
		b.XorX(X15, X15)
	}
	for ; n >= 16; n -= 16 {
		b.MovupsMX(dst, X15)
		dst = dst.at(16)
	}
	for _, w := range [...]Width{W64, W32, W16, W8} {
		if size := w.bytes(); n >= size {
			b.MovMI(w, dst, 0)
			dst = dst.at(size)
			n -= size
		}
	}
}
