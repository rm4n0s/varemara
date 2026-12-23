package riscv64

import "github.com/rm4n0s/varemara/internal/lower"

// atomic writes an operation that every thread sees at one moment, and all
// threads see in one order (lower.Atomic), with the instructions that a C compiler
// writes for one of C11 with memory_order_seq_cst, so that a program and the C in it
// agree. A load and a store are ordinary ones between fences. A swap, an addition, an
// and and an or of 32 or 64 bits are one instruction, which orders everything around
// it. The rest reads with lr, which watches the place, and writes with sc, which does
// nothing when another thread wrote there in between: then it begins again.
func (g *Gen) atomic(s *lower.Atomic) {
	b := &g.Buf
	t := s.Addr.Type().(*lower.Ptr).Elem
	w := width(t)
	// The arguments wait in the frame. Then the address is in t0, and they are in
	// a1 and a2.
	var kept [2]Mem
	for i, a := range s.Args {
		g.value(a)
		kept[i] = g.keep(A0)
	}
	g.value(s.Addr)
	b.MovR(T0, A0)
	for i := range s.Args {
		g.load(lower.Uint64Type, A1+Reg(i), kept[i])
	}
	switch s.Op {
	case lower.AtomicLoad:
		b.Fence(Reads|Writes, Reads|Writes)
		g.load(t, A0, MemB(T0, 0))
		b.Fence(Reads, Reads|Writes)
	case lower.RegisterLoad:
		g.load(t, A0, MemB(T0, 0))
	case lower.AtomicStore:
		b.Fence(Reads|Writes, Writes)
		b.Store(w, A1, T0, 0)
		b.Fence(Reads|Writes, Reads|Writes)
		return
	case lower.RegisterStore:
		b.Store(w, A1, T0, 0)
		return
	case lower.AtomicCompareAndSwap:
		if w < W32 {
			g.compareAndSwapPart(w)
		} else {
			g.compareAndSwap(w)
		}
		t = lower.BoolType
	default:
		if w < W32 {
			g.changePart(s.Op, w)
		} else {
			b.Amo(amoOf(s.Op), w, A0, A1, T0)
			if s.Op == lower.AtomicAdd {
				b.RRR(ADD, A0, A0, A1) // the sum is asked for, and what was there is given
			}
		}
		g.normalize(t)
	}
	if s.Dst != nil {
		g.storeResult(t, s.Dst)
	}
}

// amoOf returns the instruction for an operation that changes a word.
func amoOf(op lower.AtomicOp) AtomicOp {
	switch op {
	case lower.AtomicAdd:
		return AADD
	case lower.AtomicAnd:
		return AAND
	case lower.AtomicOr:
		return AOR
	}
	return SWAP
}

// compareAndSwap writes a2 to the W32 or W64 at t0 when a1 is there, and a0 = whether
// it was.
func (g *Gen) compareAndSwap(w Width) {
	b := &g.Buf
	// lr extends with the sign, so the value that is expected does too.
	g.extend(w, true, A1, A1)
	again, done := b.NewLabel(), b.NewLabel()
	b.Bind(again)
	b.Lr(w, A0, T0)
	b.Branch(NE, A0, A1, done)
	b.Sc(w, T4, A2, T0)
	b.Branch(NE, T4, Zero, again)
	b.Bind(done)
	g.truth(test{EQ, A0, A1})
}

// part makes t0 the address of the word that has the W8 or W16 at t0 in it, t1 the
// number of bits below that in the word, and t2 ones in the places of its bits. No
// instruction watches less than a word.
func (g *Gen) part(w Width) {
	b := &g.Buf
	b.RRI(ANDI, T1, T0, 3)
	b.RRI(ANDI, T0, T0, -4)
	b.RRI(SLLI, T1, T1, 3)
	b.MovI(T2, 1<<(8*w)-1)
	b.RRR(SLL, T2, T2, T1)
}

// mix writes t4 = the bits of r where t2 has ones, and those of a0 elsewhere.
func (g *Gen) mix(r Reg) {
	b := &g.Buf
	b.RRR(XOR, T4, r, A0)
	b.RRR(AND, T4, T4, T2)
	b.RRR(XOR, T4, T4, A0)
}

// compareAndSwapPart is compareAndSwap for a W8 or a W16.
func (g *Gen) compareAndSwapPart(w Width) {
	b := &g.Buf
	g.part(w)
	b.RRR(SLL, A1, A1, T1)
	b.RRR(AND, A1, A1, T2)
	b.RRR(SLL, A2, A2, T1)
	again, done := b.NewLabel(), b.NewLabel()
	b.Bind(again)
	b.Lr(W32, A0, T0)
	b.RRR(AND, T4, A0, T2)
	b.Branch(NE, T4, A1, done)
	g.mix(A2)
	b.Sc(W32, T4, T4, T0)
	b.Branch(NE, T4, Zero, again)
	b.Bind(done)
	b.RRR(AND, A0, A0, T2)
	g.truth(test{EQ, A0, A1})
}

// changePart does an operation that changes memory with a1 and the W8 or W16 at t0,
// and writes a0 = what was there, or the sum for an addition, with other bits above
// it.
func (g *Gen) changePart(op lower.AtomicOp, w Width) {
	b := &g.Buf
	g.part(w)
	b.RRR(SLL, A1, A1, T1)
	again := b.NewLabel()
	b.Bind(again)
	b.Lr(W32, A0, T0)
	with := A1
	switch op {
	case lower.AtomicAdd:
		with = T4
		b.RRR(ADD, T4, A0, A1) // what it carries out of the part is not taken
	case lower.AtomicAnd:
		with = T4
		b.RRR(AND, T4, A0, A1)
	case lower.AtomicOr:
		with = T4
		b.RRR(OR, T4, A0, A1)
	}
	g.mix(with)
	b.Sc(W32, T4, T4, T0)
	b.Branch(NE, T4, Zero, again)
	if op == lower.AtomicAdd {
		b.RRR(ADD, A0, A0, A1)
	}
	b.RRR(SRL, A0, A0, T1)
}
