package arm64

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
		b.B(top)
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
				b.B(g.labels[i].at)
				return
			}
		}
		g.notYet("a break out of no block")

	case *lower.VecStore:
		g.vecStore(s)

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
	b.B(after)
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
	g.Buf.Udf() // it does not return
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
	if v, ok := constantFor(src, W64); ok && v == 0 {
		g.store(t, g.addr(dst), XZR)
		return
	}
	if g.simple(src) {
		m := g.addr(dst)
		g.simpleTo(X2, src)
		g.store(t, m, X2)
		return
	}
	g.value(src)
	g.storeResult(t, dst)
}

// storeResult stores x0, a value of the type t, in the place dst.
func (g *Gen) storeResult(t lower.Type, dst lower.Place) {
	if m, ok := g.semi(dst, X9); ok {
		g.store(t, m, X0)
		return
	}
	w := g.wait(X0)
	m := g.addr(dst)
	g.resume(w, X2)
	g.store(t, m, X2)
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
	if m, ok := g.semi(dst, X10); ok { // which addr does not change
		g.copy(m, g.addr(load.X), size)
		return
	}
	if from, ok := g.semi(load.X, X10); ok {
		g.copy(g.addr(dst), from, size)
		return
	}
	g.lea(X0, g.addr(load.X))
	w := g.wait(X0)
	m := g.addr(dst)
	g.resume(w, X2)
	g.copy(m, MemB(X2, 0), size)
}

// result puts what a function returns where its caller looks for it.
func (g *Gen) result(v lower.Expr) {
	if v == nil {
		return
	}
	switch walk.ClassOf(v.Type()) {
	case walk.ClassInt:
		g.value(v)
	case walk.ClassFloat:
		g.float(v)
	case walk.ClassMem:
		size := lower.Sizeof(v.Type())
		if load, ok := v.(*lower.Load); ok {
			from := g.addr(load.X)
			g.copy(g.pointer(X2, inFrame(g.sret)), from, size)
			return
		}
		if _, isVec := v.(lower.VecExpr); isVec {
			g.vec(v)
			g.storeVec(g.pointer(X2, inFrame(g.sret)), vecX, size)
			return
		}
		g.zero(g.pointer(X2, inFrame(g.sret)), size)
	}
}
