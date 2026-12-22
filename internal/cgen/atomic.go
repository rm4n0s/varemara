package cgen

import (
	"github.com/rm4n0s/varemara/internal/lower"
)

// atomic writes an atomic operation (lower.Atomic) with the __atomic
// builtins of gcc and clang, which take a value of any integer or
// pointer type. Every operation is sequentially consistent, as Go's are
// (SPEC §12.2): all threads see the operations in one order.
func (g *generator) atomic(s *lower.Atomic) {
	if g.strict && s.Op != lower.RegisterLoad && s.Op != lower.RegisterStore {
		g.strictAtomic(s)
		return
	}
	const order = "__ATOMIC_SEQ_CST"
	addr := func() string { return g.value(s.Addr) } // written with its line
	dst := func() string {
		if s.Dst == nil {
			return ""
		}
		return unwrap(g.place(s.Dst)) + " = "
	}
	arg := func(i int) string { return g.value(s.Args[i]) }
	elem := s.Addr.Type().(*lower.Ptr).Elem
	switch s.Op {
	case lower.AtomicLoad:
		g.linef("%s__atomic_load_n(%s, %s);", dst(), addr(), order)
	case lower.AtomicStore:
		g.linef("__atomic_store_n(%s, %s, %s);", addr(), arg(0), order)
	case lower.RegisterLoad:
		g.linef("%s*(%s volatile *)(%s);", dst(), g.typeName(elem), addr())
	case lower.RegisterStore:
		g.linef("*(%s volatile *)(%s) = %s;", g.typeName(elem), addr(), arg(0))
	case lower.AtomicSwap:
		g.linef("%s__atomic_exchange_n(%s, %s, %s);", dst(), addr(), arg(0), order)
	case lower.AtomicAdd:
		g.linef("%s__atomic_add_fetch(%s, %s, %s);", dst(), addr(), arg(0), order)
	case lower.AtomicAnd:
		g.linef("%s__atomic_fetch_and(%s, %s, %s);", dst(), addr(), arg(0), order)
	case lower.AtomicOr:
		g.linef("%s__atomic_fetch_or(%s, %s, %s);", dst(), addr(), arg(0), order)
	case lower.AtomicCompareAndSwap:
		// The builtin takes the address of the value that is expected,
		// and writes there what it found.
		g.linef("{")
		g.depth++
		g.linef("%s = %s;", g.decl(elem, "vr_old"), arg(0))
		g.linef("%s__atomic_compare_exchange_n(%s, &vr_old, %s, 0, %s, %s);", dst(), addr(), arg(1), order, order)
		g.depth--
		g.linef("}")
	}
}
