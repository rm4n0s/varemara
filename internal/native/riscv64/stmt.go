package riscv64

import (
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/native/walk"
)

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
	// A statement that stands at the name of the function is one that the compiler
	// wrote for it: no statement of the source is there.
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
		g.goTo(top)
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
				g.goTo(g.labels[i].at)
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
	g.goTo(after)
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
	g.Buf.Unimp() // it does not return
}

// assign stores the value src in the place dst.
func (g *Gen) assign(dst lower.Place, src lower.Expr) {
	t := dst.Type()
	switch walk.ClassOf(t) {
	case walk.ClassInt:
		g.assignInt(t, dst, src)
	case walk.ClassFloat:
		g.assignFloat(dst, src)
	case walk.ClassMem:
		g.assignMem(dst, src)
	}
}

func (g *Gen) assignInt(t lower.Type, dst lower.Place, src lower.Expr) {
	if v, ok := src.(*lower.Const); ok && walk.Constant(v) == 0 {
		g.store(t, g.addr(dst), Zero)
		return
	}
	if g.simple(src) {
		m := g.addr(dst)
		g.simpleTo(A2, src)
		g.store(t, m, A2)
		return
	}
	g.value(src)
	g.storeResult(t, dst)
}

// storeResult stores a0, a value of the type t, in the place dst.
func (g *Gen) storeResult(t lower.Type, dst lower.Place) {
	if m, ok := g.semi(dst, T0); ok {
		g.store(t, m, A0)
		return
	}
	w := g.wait(A0)
	m := g.addr(dst)
	g.resume(w, A2)
	g.store(t, m, A2)
}

// assignMem stores a struct or an array.
func (g *Gen) assignMem(dst lower.Place, src lower.Expr) {
	t := dst.Type()
	load, ok := src.(*lower.Load)
	if !ok {
		if _, isVec := src.(lower.VecExpr); isVec {
			g.notYet("a vector")
			return
		}
		g.zeroOf(g.addr(dst), t) // a Zero: there is no other value of this class
		return
	}
	if m, ok := g.semi(dst, T1); ok { // which addr does not change
		g.copy(m, g.addr(load.X), t)
		return
	}
	if from, ok := g.semi(load.X, T1); ok {
		g.copy(g.addr(dst), from, t)
		return
	}
	g.lea(A0, g.addr(load.X))
	w := g.wait(A0)
	m := g.addr(dst)
	g.resume(w, A2)
	g.copy(m, MemB(A2, 0), t)
}

// result puts what a function returns where its caller looks for it.
func (g *Gen) result(v lower.Expr) {
	if v == nil {
		return
	}
	switch walk.ClassOf(v.Type()) {
	case walk.ClassInt:
		g.value(v)
		if width(v.Type()) == W32 && !walk.Signed(v.Type()) {
			g.extend(W32, true, A0) // as the calling convention has it (frame.go)
		}
	case walk.ClassFloat:
		g.float(v)
	case walk.ClassMem:
		if load, ok := v.(*lower.Load); ok {
			from := g.addr(load.X)
			g.copy(g.pointer(A2, inFrame(g.sret)), from, v.Type())
			return
		}
		if _, isVec := v.(lower.VecExpr); isVec {
			g.notYet("a vector")
			return
		}
		g.zeroOf(g.pointer(A2, inFrame(g.sret)), v.Type())
	}
}
