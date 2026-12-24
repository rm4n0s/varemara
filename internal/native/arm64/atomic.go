package arm64

import "github.com/rm4n0s/varemara/internal/lower"

// atomic writes an operation that every thread sees at one moment, and all
// threads see in one order (lower.Atomic). A load and a store are ldar and stlr,
// which stand in one order for all threads. Everything else reads with ldaxr,
// which watches the place, and writes with stlxr, which does nothing when another
// thread wrote there in between: then it begins again. These are the instructions
// that every processor for arm64 has, and what a C compiler writes for one that
// may have no others.
func (g *Gen) atomic(s *lower.Atomic) {
	b := &g.Buf
	t := s.Addr.Type().(*lower.Ptr).Elem
	w := width(t)
	// The arguments wait in the frame. Then the address is in x9, and they are in
	// x1 and x2.
	var kept [2]Mem
	for i, a := range s.Args {
		g.value(a)
		kept[i] = g.keep(X0)
	}
	g.value(s.Addr)
	b.MovR(X9, X0)
	for i := range s.Args {
		g.load(lower.Uint64Type, X1+Reg(i), kept[i])
	}
	again, done := b.NewLabel(), b.NewLabel()
	switch s.Op {
	case lower.AtomicLoad:
		b.Ldar(w, X0, X9)
		g.normalize(t)
	case lower.RegisterLoad:
		g.load(t, X0, MemB(X9, 0))
	case lower.AtomicStore:
		b.Stlr(w, X1, X9)
		return
	case lower.RegisterStore:
		b.Str(w, X1, MemB(X9, 0))
		return
	case lower.AtomicSwap:
		b.Bind(again)
		b.Ldaxr(w, X0, X9)
		b.Stlxr(w, X15, X1, X9)
		b.Cbz(W32, X15, true, again)
		g.normalize(t)
	case lower.AtomicAdd:
		b.Bind(again)
		b.Ldaxr(w, X0, X9)
		b.RRR(ADD, W64, X0, X0, X1)
		b.Stlxr(w, X15, X0, X9)
		b.Cbz(W32, X15, true, again)
		g.normalize(t)
	case lower.AtomicAnd, lower.AtomicOr:
		op := AND
		if s.Op == lower.AtomicOr {
			op = ORR
		}
		b.Bind(again)
		b.Ldaxr(w, X0, X9)
		b.RRR(op, W64, X14, X0, X1)
		b.Stlxr(w, X15, X14, X9)
		b.Cbz(W32, X15, true, again)
		g.normalize(t)
	case lower.AtomicCompareAndSwap:
		// ldaxr extends with zeros, so the value that is expected does too.
		if w < W64 {
			b.Extend(w, false, X1, X1)
		}
		b.Bind(again)
		b.Ldaxr(w, X0, X9)
		b.RRR(SUBS, W64, XZR, X0, X1)
		b.BCond(NE, done)
		b.Stlxr(w, X15, X2, X9)
		b.Cbz(W32, X15, true, again)
		b.Bind(done)
		b.CSet(X0, EQ)
		t = lower.BoolType
	}
	if s.Dst != nil {
		g.storeResult(t, s.Dst)
	}
}
