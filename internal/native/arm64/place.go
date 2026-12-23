package arm64

import (
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/native/walk"
	"github.com/rm4n0s/varemara/internal/rewrite"
)

// The address of a place is a Mem that may be more than an instruction can say:
// any distance, a distance and an index together, or a symbol without the
// register that has its page (Base is NoReg). reach and lea turn it into what an
// instruction takes.

// symbol returns the memory n bytes behind the symbol.
func symbol(sym int32, n int64) Mem { return Mem{Base: NoReg, Index: NoReg, Sym: sym, Disp: n} }

// direct returns the address of a place that needs no instruction: a
// variable in the frame, a global, or a part of one at a fixed distance.
func (g *Gen) direct(p lower.Place) (Mem, bool) {
	switch p := p.(type) {
	case *lower.LocalRef:
		s := g.vars.Slots[p.Local]
		return inFrame(s.Off), !s.ByAddr
	case *lower.GlobalRef:
		return symbol(g.syms.Symbol(p.Global), 0), true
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
// x0 and x17.
func (g *Gen) farFrom(m Mem, n int64) Mem {
	if near, ok := m.near(n, true); ok {
		return near
	}
	g.lea(X0, m)
	g.addTo(X0, X0, n)
	return MemB(X0, 0)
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
// what it returns may name x0 and x1.
func (g *Gen) addr(p lower.Place) Mem {
	if m, ok := g.semi(p, X0); ok {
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
				return g.scaled(MemB(X0, 0), lower.Sizeof(p.Type()))
			}
		}
		g.value(p.Ptr)
		return MemB(X0, 0)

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
		// The index changes x1 alone, and comes second.
		m := g.free(g.addr(x))
		g.simpleTo(X1, index)
		return g.scaled(m, size)
	}
	g.value(index)
	w := g.wait(X0)
	m := g.free(g.addr(x))
	g.resume(w, X1)
	return g.scaled(m, size)
}

// free returns the address m as one that an index can be added to: without an
// index, a symbol, or x1.
func (g *Gen) free(m Mem) Mem {
	if m.Index == NoReg && m.Base != X1 && m.Base != NoReg {
		return m
	}
	g.lea(X0, m)
	return MemB(X0, 0)
}

// scaled adds the index in x1, of elements with the size given, to the
// address m, which has no index yet. It may change x1 and x17.
func (g *Gen) scaled(m Mem, size int64) Mem {
	if size == 0 {
		if _, ok := g.Rules.Apply(rewrite.OffsetOfNothing, ofAddress, 0, 0); ok {
			return m
		}
	}
	m.Index = X1
	if shift, ok := g.ruled(rewrite.MultiplyPower, lower.IntType, uint64(size)); ok {
		m.Shift = uint8(shift)
		return m
	}
	g.times(X1, lower.IntType, size)
	return m
}

// times multiplies the 64 bits in r by n. The bits above those of the type t do
// not count. It may change x17.
func (g *Gen) times(r Reg, t lower.Type, n int64) {
	if shift, ok := g.ruled(rewrite.MultiplyPower, t, uint64(n)); ok {
		g.shiftLeft(r, shift)
		return
	}
	g.Buf.MovI(X17, n)
	g.Buf.RRR(MUL, W64, r, r, X17)
}

// addTo writes r = n + v. It may change x17, when r is n.
func (g *Gen) addTo(r, n Reg, v int64) {
	b := &g.Buf
	if v == 0 && r == n || b.AddI(W64, r, n, v) {
		return
	}
	if v > 0 && v < 1<<24 {
		b.AddI(W64, r, n, v&^0xfff)
		b.AddI(W64, r, r, v&0xfff)
		return
	}
	tmp := r
	if r == n {
		tmp = X17
	}
	b.MovI(tmp, v)
	b.RRR(ADD, W64, r, n, tmp)
}

// lea writes the address of m into r. It changes no other register, but x17 when
// m names r and lies very far from it.
func (g *Gen) lea(r Reg, m Mem) {
	b := &g.Buf
	switch {
	case m.Base == NoReg:
		b.Adrp(r, m.Sym, m.Disp)
		b.AddLow(r, r, m.Sym, m.Disp)
	case m.Index != NoReg:
		b.RRRShift(ADD, W64, r, m.Base, m.Index, LSL, m.Shift)
		g.addTo(r, r, m.Disp)
	default:
		g.addTo(r, m.Base, m.Disp)
	}
}

// reach returns m as an instruction takes it that moves a value of the width w,
// whose place is a multiple of w when it is a symbol. It may write the address
// into tmp, which may be a register that m names.
func (g *Gen) reach(m Mem, w Width, tmp Reg) Mem {
	switch {
	case m.Base == NoReg:
		g.Buf.Adrp(tmp, m.Sym, m.Disp)
		return MemSym(tmp, m.Sym, m.Disp)
	case m.Index != NoReg:
		if m.Disp == 0 && (m.Shift == 0 || uint32(m.Shift) == w.log()) {
			return m
		}
	case Reaches(w, m.Disp):
		return m
	}
	g.lea(tmp, m)
	return MemB(tmp, 0)
}

// store writes a value of the type t that is in r to m. It may change x16, which
// r is not.
func (g *Gen) store(t lower.Type, m Mem, r Reg) {
	w := width(t)
	g.Buf.Str(w, r, g.reach(m, w, X16))
}

// load reads a value of the type t, an integer, a truth value or a pointer, from m
// into r, and extends it to 64 bits. It changes no other register.
func (g *Gen) load(t lower.Type, r Reg, m Mem) {
	w := width(t)
	g.Buf.Ldr(w, walk.Signed(t), r, g.reach(m, w, r))
}

// inlineCopy is the number of bytes up to which a struct is copied, or made
// zero, without a loop.
const inlineCopy = 128

// spread returns m as an address from which the pairs of registers of 8 or 16
// bytes that hold the n bytes there are reached. It may write the address into
// tmp.
func (g *Gen) spread(m Mem, n int64, tmp Reg) Mem {
	if m.Base != NoReg && m.Index == NoReg && m.Disp%16 == 0 && m.Disp >= 0 && m.Disp+n <= 512 {
		return m
	}
	g.lea(tmp, m)
	return MemB(tmp, 0)
}

// copy copies n bytes from src to dst. It may change x14 to x17, q16 and q17.
func (g *Gen) copy(dst, src Mem, n int64) {
	b := &g.Buf
	if n > inlineCopy {
		g.lea(X17, dst)
		g.lea(X16, src)
		b.MovI(X15, n&^31)
		b.RRR(ADD, W64, X15, X16, X15)
		again := b.NewLabel()
		b.Bind(again)
		from, to := MemB(X16, 32), MemB(X17, 32)
		from.Mode, to.Mode = Post, Post
		b.FLdp(16, 17, from)
		b.FStp(16, 17, to)
		b.RRR(SUBS, W64, XZR, X16, X15)
		b.BCond(NE, again)
		dst, src, n = MemB(X17, 0), MemB(X16, 0), n%32
	} else {
		dst, src = g.spread(dst, n, X17), g.spread(src, n, X16)
	}
	for ; n >= 32; n -= 32 {
		b.FLdp(16, 17, src)
		b.FStp(16, 17, dst)
		dst, src = dst.at(32), src.at(32)
	}
	if n >= 16 {
		b.FLdr(W128, 16, src)
		b.FStr(W128, 16, dst)
		dst, src, n = dst.at(16), src.at(16), n-16
	}
	for _, w := range [...]Width{W64, W32, W16, W8} {
		if size := int64(w); n >= size {
			b.Ldr(w, false, X14, src)
			b.Str(w, X14, dst)
			dst, src, n = dst.at(size), src.at(size), n-size
		}
	}
}

// zero makes n bytes zero. It may change x15, x17 and q16.
func (g *Gen) zero(dst Mem, n int64) {
	b := &g.Buf
	if n > inlineCopy {
		g.lea(X17, dst)
		b.MovI(X15, n&^31)
		b.RRR(ADD, W64, X15, X17, X15)
		b.FMovFrom(W64, 16, XZR) // all 128 bits of it
		again := b.NewLabel()
		b.Bind(again)
		to := MemB(X17, 32)
		to.Mode = Post
		b.FStp(16, 16, to)
		b.RRR(SUBS, W64, XZR, X17, X15)
		b.BCond(NE, again)
		dst, n = MemB(X17, 0), n%32
	} else {
		dst = g.spread(dst, n, X17)
	}
	for ; n >= 16; n -= 16 {
		b.Stp(XZR, XZR, dst)
		dst = dst.at(16)
	}
	for _, w := range [...]Width{W64, W32, W16, W8} {
		if size := int64(w); n >= size {
			b.Str(w, XZR, dst)
			dst, n = dst.at(size), n-size
		}
	}
}
