package amd64

import "github.com/rm4n0s/varemara/internal/lower"

func (g *Gen) stmts(list []lower.Stmt) {
	for _, s := range list {
		// What a statement keeps in the frame is free again after it.
		frame := g.frame
		g.stmt(s)
		g.frame = frame
	}
}

func (g *Gen) stmt(s lower.Stmt) {
	b := &g.Buf
	// A statement that stands at the name of the function is one that the
	// compiler wrote for it (its frame of the route): no statement of the
	// source is there.
	if pos := s.Pos(); pos != g.fn.Pos {
		g.note(pos)
	}
	switch s := s.(type) {
	case *lower.Assign:
		g.assign(s.Dst, s.Src)

	case *lower.CallStmt:
		g.flow.Statement(s)
		g.call(s.Dst, s.Fn, s.Args)

	case *lower.Atomic:
		g.atomic(s)

	case *lower.NilCheck:
		g.nilCheck(s)

	case *lower.If:
		g.ifStmt(s)

	case *lower.Loop:
		top, after := b.NewLabel(), b.NewLabel()
		b.Bind(top)
		loop := g.flow.Loop(b.Len(), s)
		g.labels = append(g.labels, openLabel{s.Label, after})
		g.stmts(s.Body)
		g.labels = g.labels[:len(g.labels)-1]
		g.flow.Back(b.Len(), loop)
		b.Jmp(top)
		b.Bind(after)

	case *lower.Block:
		after := b.NewLabel()
		g.labels = append(g.labels, openLabel{s.Label, after})
		g.stmts(s.Stmts)
		g.labels = g.labels[:len(g.labels)-1]
		b.Bind(after)

	case *lower.Break:
		for i := len(g.labels) - 1; i >= 0; i-- {
			if g.labels[i].label == s.Label {
				b.Jmp(g.labels[i].at)
				return
			}
		}
		g.notYet("a break out of no block")

	case *lower.Return:
		g.result(s.Value)
		g.leave()

	case *lower.Panic:
		g.flow.Statement(s)
		g.panicNow(s)

	case *lower.VecStore:
		g.vecStore(s)

	default:
		g.notYet("a statement")
	}
}

func (g *Gen) ifStmt(s *lower.If) {
	b := &g.Buf
	// A check: the code of its Panic stands behind the function, and the way
	// that a program takes is a jump that is not taken.
	if len(s.Then) == 1 && len(s.Else) == 0 {
		if p, ok := s.Then[0].(*lower.Panic); ok {
			at := b.NewLabel()
			g.jump(s.Cond, true, at)
			g.cold = append(g.cold, coldPanic{at, p, p})
			return
		}
	}
	other := b.NewLabel()
	g.jump(s.Cond, false, other)
	g.stmts(s.Then)
	if len(s.Else) == 0 {
		b.Bind(other)
		return
	}
	after := b.NewLabel()
	b.Jmp(after)
	b.Bind(other)
	g.stmts(s.Else)
	b.Bind(after)
}

// nilCheck ends the program when the pointer is nil. The code of that stands behind
// the function, as for the other checks (ifStmt).
func (g *Gen) nilCheck(s *lower.NilCheck) {
	at := g.Buf.NewLabel()
	g.jump(&lower.Binary{Op: lower.Eq, X: s.Ptr, Y: &lower.Const{Typ: s.Ptr.Type()}}, true, at)
	g.cold = append(g.cold, coldPanic{at, s.Panic(), s})
}

// panicNow ends the program through the runtime.
func (g *Gen) panicNow(s *lower.Panic) {
	if ctx := g.fn.Context(); g.check != nil && ctx != nil {
		args := []lower.Expr{
			&lower.Load{X: &lower.LocalRef{Local: ctx}},
			&lower.Const{Typ: lower.Int32Type, Bits: uint64(s.Number())},
		}
		for _, a := range s.Args {
			args = append(args, &lower.Convert{To: lower.Int64Type, X: a})
		}
		for len(args) < len(g.check.Params) {
			args = append(args, &lower.Const{Typ: lower.Int64Type})
		}
		frame := g.frame
		g.call(nil, &lower.FuncAddr{Fn: g.check}, args)
		g.frame = frame
	}
	g.Buf.Ud2() // it does not return
}

// assign stores the value src in the place dst.
func (g *Gen) assign(dst lower.Place, src lower.Expr) {
	t := dst.Type()
	switch classOf(t) {
	case classInt:
		g.assignInt(t, dst, src)
	case classFloat:
		g.assignFloat(dst, src)
	case classMem:
		g.assignMem(dst, src)
	}
}

func (g *Gen) assignInt(t lower.Type, dst lower.Place, src lower.Expr) {
	b := &g.Buf
	c, isConst := src.(*lower.Const)
	if _, ok := src.(*lower.Zero); ok {
		c, isConst = &lower.Const{Typ: t}, true
	}
	if isConst && fits32(constant(c)) {
		b.MovMI(width(t), g.addr(dst), int32(constant(c)))
		return
	}
	if g.simple(src) {
		m := g.addr(dst)
		g.simpleTo(RDX, src)
		g.store(t, m, RDX)
		return
	}
	g.value(src)
	if m, ok := g.semi(dst, RCX); ok {
		g.store(t, m, RAX)
		return
	}
	b.Push(RAX)
	m := g.addr(dst)
	b.Pop(RDX)
	g.store(t, m, RDX)
}

// assignMem stores a struct or an array.
func (g *Gen) assignMem(dst lower.Place, src lower.Expr) {
	size := lower.Sizeof(dst.Type())
	load, ok := src.(*lower.Load)
	if !ok {
		if _, isVec := src.(lower.VecExpr); isVec {
			g.assignVec(dst, src)
			return
		}
		g.zero(g.addr(dst), size) // a Zero: there is no other value of this class
		return
	}
	b := &g.Buf
	if m, ok := g.semi(dst, R10); ok { // addr changes every register but this one
		g.copy(m, g.addr(load.X), size)
		return
	}
	if from, ok := g.semi(load.X, R10); ok {
		g.copy(g.addr(dst), from, size)
		return
	}
	if m := g.addr(load.X); m != MemB(RAX, 0) {
		b.Lea(RAX, m)
	}
	b.Push(RAX)
	m := g.addr(dst)
	b.Pop(RDX)
	g.copy(m, MemB(RDX, 0), size)
}

// result puts what a function returns where its caller looks for it.
func (g *Gen) result(v lower.Expr) {
	if v == nil {
		return
	}
	switch classOf(v.Type()) {
	case classInt:
		g.value(v)
	case classFloat:
		g.float(v)
	case classMem:
		size := lower.Sizeof(v.Type())
		if load, ok := v.(*lower.Load); ok {
			from := g.addr(load.X)
			g.Buf.MovRM(W64, RDX, MemB(RBP, g.sret))
			g.copy(MemB(RDX, 0), from, size)
			return
		}
		if _, isVec := v.(lower.VecExpr); isVec {
			g.vec(v)
			g.Buf.MovRM(W64, RDX, MemB(RBP, g.sret))
			g.storeVec(MemB(RDX, 0), vecX, size)
			return
		}
		g.Buf.MovRM(W64, RDX, MemB(RBP, g.sret))
		g.zero(MemB(RDX, 0), size)
	}
}

// An argument is one that a call passes, with the place it goes to and how it
// gets there.
type argument struct {
	class class
	loc   argLoc
	expr  lower.Expr
	from  Mem  // for done and for classMem: where the value, or the large value itself, is
	done  bool // the value was worked out before the registers are filled, and is kept at from
}

// call writes a call. The arguments that need work are worked out first, each
// into a place of the frame; then the registers are filled, from the frame,
// from constants and from direct places, which changes none that is filled
// already.
func (g *Gen) call(dst lower.Place, fn lower.Expr, exprs []lower.Expr) {
	b := &g.Buf
	t := fn.Type().(*lower.FuncPtr)
	resultClass := classOf(t.Result)

	w := g.abi.walk()
	var buf [12]argument
	args := buf[:0]
	for i, e := range exprs {
		if i == 1 && resultClass == classMem {
			args = append(args, argument{class: classMem, loc: w.next(classMem)})
		}
		if c := classOf(e.Type()); c != classNone {
			args = append(args, argument{class: c, loc: w.next(c), expr: e})
		}
	}
	if len(exprs) <= 1 && resultClass == classMem {
		args = append(args, argument{class: classMem, loc: w.next(classMem)})
	}
	g.out = max(g.out, (w.stack+15)&^15)

	// The function, when it is no name and lies behind a pointer.
	target := Mem{Base: NoReg, Index: NoReg, Sym: NoSym}
	name, named := fn.(*lower.FuncAddr)
	if !named && !g.simple(fn) {
		g.value(fn)
		target = MemB(RBP, g.alloc(8, 8))
		b.MovMR(W64, target, RAX)
	}

	for i := range args {
		a := &args[i]
		switch {
		case a.expr == nil:
			// The address for the result.
			if dst == nil {
				a.from = MemB(RBP, g.allocFor(t.Result))
			} else if m, ok := g.direct(dst); ok {
				a.from = m
			} else {
				g.value(&lower.AddrOf{X: dst})
				a.from, a.class, a.done = g.keep(RAX), classInt, true
			}
		case a.class == classMem:
			g.largeArg(a)
		case a.class == classFloat:
			if !g.simpleFloat(a.expr) {
				g.float(a.expr)
				a.from, a.done = MemB(RBP, g.alloc(8, 8)), true
				b.MovMX(width(a.expr.Type()), a.from, 0)
			}
		case !g.simple(a.expr):
			g.value(a.expr)
			a.from, a.done = g.keep(RAX), true
		}
	}

	for i := range args {
		a := &args[i]
		if a.loc.reg == NoReg && a.loc.stack >= 0 {
			g.argTo(RAX, a)
			b.MovMR(W64, MemB(RSP, a.loc.stack), RAX)
		}
	}
	for i := range args {
		a := &args[i]
		switch {
		case a.loc.reg != NoReg:
			g.argTo(a.loc.reg, a)
		case a.loc.stack >= 0:
		case a.done:
			b.MovXM(width(a.expr.Type()), a.loc.xreg, a.from)
		default:
			g.simpleFloatTo(a.loc.xreg, a.expr)
		}
	}
	g.clearUpper()
	switch {
	case named:
		g.flow.Call(b.Len(), name.Fn)
		if name.Fn.Variadic > 0 {
			// A function with a "..." reads in al how many of its
			// arguments came in the registers of floats.
			b.MovRI(RAX, int64(w.floats))
		}
		b.CallSym(g.syms.Symbol(name.Fn))
	case target.Base != NoReg:
		g.flow.Call(b.Len(), nil)
		b.CallM(target)
	default:
		g.simpleTo(RAX, fn)
		g.flow.Call(b.Len(), nil)
		b.CallR(RAX)
	}

	if dst == nil || resultClass == classMem || resultClass == classNone {
		return
	}
	if resultClass == classFloat {
		g.storeFloat(dst)
		return
	}
	if m, ok := g.semi(dst, RCX); ok {
		g.store(t.Result, m, RAX)
		return
	}
	b.Push(RAX)
	m := g.addr(dst)
	b.Pop(RDX)
	g.store(t.Result, m, RDX)
}

// keep stores a register in the frame until the statement ends.
func (g *Gen) keep(r Reg) Mem {
	m := MemB(RBP, g.alloc(8, 8))
	g.Buf.MovMR(W64, m, r)
	return m
}

// largeArg finds an address for a struct or an array that is passed. The
// function that is called reads what lies there, and does not change it
// (params); so the variable itself will do when nothing else can change it
// meanwhile: a variable of this function that no pointer leads to, a large
// parameter, for which the caller saw to the same, or constant data. Anything
// else is copied.
func (g *Gen) largeArg(a *argument) {
	load, isLoad := a.expr.(*lower.Load)
	if isLoad {
		if p, ok := load.X.(*lower.LocalRef); ok && g.vars.Slots[p.Local].ByAddr {
			a.from, a.done = MemB(RBP, g.vars.Slots[p.Local].Off), true
			return
		}
		if v, ok := load.X.(*lower.GlobalRef); ok && v.Global.ReadOnly {
			a.from = MemSym(g.syms.Symbol(v.Global), 0)
			return
		}
		if l := root(load.X); l != nil {
			if s := g.vars.Slots[l]; !s.Addressed && !s.ByAddr {
				if m, ok := g.direct(load.X); ok {
					a.from = m
					return
				}
			}
		}
	}
	t := a.expr.Type()
	size := lower.Sizeof(t)
	a.from = MemB(RBP, g.allocFor(t))
	if isLoad {
		g.copy(a.from, g.addr(load.X), size)
	} else if _, isVec := a.expr.(lower.VecExpr); isVec {
		g.vec(a.expr)
		g.storeVec(a.from, vecX, size)
	} else {
		g.zero(a.from, size)
	}
}

// argTo puts an argument into a register; a float, which goes on the stack
// from there, as its bits.
func (g *Gen) argTo(r Reg, a *argument) {
	switch {
	case a.class == classFloat && !a.done:
		g.simpleFloatTo(0, a.expr)
		g.Buf.MovdRX(W64, r, 0)
	case a.done:
		g.Buf.MovRM(W64, r, a.from)
	case a.class == classMem:
		g.Buf.Lea(r, a.from)
	default:
		g.simpleTo(r, a.expr)
	}
}

// atomic writes an operation that every thread sees at one moment, and all
// threads see in one order (lower.Atomic).
func (g *Gen) atomic(s *lower.Atomic) {
	b := &g.Buf
	t := s.Addr.Type().(*lower.Ptr).Elem
	w := width(t)
	// The arguments wait in the frame; the address is in r8, which no
	// expression uses.
	var kept [2]Mem
	for i, a := range s.Args {
		g.value(a)
		kept[i] = g.keep(RAX)
	}
	g.value(s.Addr)
	b.MovRR(W64, R8, RAX)
	at := MemB(R8, 0)
	if len(s.Args) > 0 {
		b.MovRM(W64, RCX, kept[0])
	}
	switch s.Op {
	case lower.AtomicLoad, lower.RegisterLoad: // which are the same instruction here
		g.load(t, RAX, at)
	case lower.AtomicStore:
		b.Xchg(w, at, RCX) // it waits until every thread sees the value
		return
	case lower.RegisterStore:
		b.MovMR(w, at, RCX)
		return
	case lower.AtomicSwap:
		b.Xchg(w, at, RCX)
		b.MovRR(W64, RAX, RCX)
	case lower.AtomicAdd:
		b.MovRR(W64, RAX, RCX)
		b.LockXadd(w, at, RAX)
		b.AluRR(ADD, W64, RAX, RCX)
	case lower.AtomicAnd, lower.AtomicOr:
		op := AND
		if s.Op == lower.AtomicOr {
			op = OR
		}
		again := b.NewLabel()
		g.load(t, RAX, at)
		b.Bind(again)
		b.MovRR(W64, RDX, RAX)
		b.AluRR(op, W64, RDX, RCX)
		b.LockCmpxchg(w, at, RDX) // a thread came between: rax has the value that is there
		b.Jcc(CondNE, again)
	case lower.AtomicCompareAndSwap:
		b.MovRM(W64, RDX, kept[1])
		b.MovRR(W64, RAX, RCX)
		b.LockCmpxchg(w, at, RDX)
		b.SetCC(CondE, RAX)
		t = lower.BoolType
	}
	if s.Dst == nil {
		return
	}
	if m, ok := g.semi(s.Dst, RCX); ok {
		g.store(t, m, RAX)
		return
	}
	b.Push(RAX)
	m := g.addr(s.Dst)
	b.Pop(RDX)
	g.store(t, m, RDX)
}
