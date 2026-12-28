package lower

import (
	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/types"
)

// Places (SPEC §8.4, §21). A place is the address of a runtime.Place,
// the steps of a route in one block of an allocator.

// isPlaceType reports whether t is place, or a type made of it.
func isPlaceType(t types.Type) bool {
	if t == nil {
		return false
	}
	b, ok := t.Underlying().(*types.Basic)
	return ok && b.Kind() == types.Place
}

// here lowers "here()" and "here(a)": the runtime copies the route of
// the function into a block of the allocator. No memory ends the
// program there; with two values, "p, ok := here()", the program goes
// on with a nil place.
func (l *lowerer) here(e *ast.CallExpr) []Expr {
	var a Expr
	if len(e.Args) == 1 {
		a = l.value(e.Args[0], l.allocatorType())
	} else {
		a = l.allocator(e, nil)
	}
	_, pair := l.pairOf(e)
	if !pair {
		return []Expr{l.callRuntime(l.runtimeFunc("herePlace", RawPtr, l.InterfaceType), a)}
	}
	p := l.callRuntime(l.runtimeFunc("tryHerePlace", RawPtr, l.InterfaceType), a)
	return []Expr{p, &Binary{Op: Ne, X: p, Y: zero(RawPtr)}}
}

// freePlace lowers "free(p)" of a place: it goes back to the allocator
// that it holds.
func (l *lowerer) freePlace(e *ast.CallExpr) {
	l.callRuntime(l.runtimeFunc("freePlace", nil, RawPtr), l.expr(e.Args[0]))
}

// placeFrameType is the layout of runtime.PlaceFrame, the frame that a
// resume block runs under (SPEC §21): a Frame, and the place.
func (l *lowerer) placeFrameType() *Struct {
	if l.placeFrame == nil {
		l.placeFrame = &Struct{Name: l.unique(RuntimePath+"_placeFrame", "the frame of a resume block"), Fields: []Field{{"frame", l.FrameType}, {"place", RawPtr}}}
		l.prog.Types = append(l.prog.Types, l.placeFrame)
	}
	return l.placeFrame
}

// branchFrameType is the layout of runtime.BranchFrame, the frame of a
// step that branch made (SPEC §21): a Frame, the name, and whether the
// name stands in place of the step of the function.
func (l *lowerer) branchFrameType() *Struct {
	if l.branchFrame == nil {
		l.branchFrame = &Struct{Name: l.unique(RuntimePath+"_branchFrame", "the frame of a branch"), Fields: []Field{{"frame", l.FrameType}, {"name", l.StringType}, {"first", BoolType}}}
		l.prog.Types = append(l.prog.Types, l.branchFrame)
	}
	return l.branchFrame
}

// branch lowers "branch(name)" (SPEC §8.3): the call has a hidden
// variable of its function, a BranchFrame, which the runtime makes the
// innermost frame of the route. The runtime is told the frame of the
// function, to see whether this is its first name. The frames of the
// function leave the route when it returns (popFrame), and a resume
// block that the call stands in takes its frame along when it ends.
func (l *lowerer) branch(e *ast.CallExpr) {
	if len(e.Args) != 1 {
		l.bug(e.Pos(), e)
		return
	}
	name := l.value(e.Args[0], types.Typ[types.String])
	bf := l.newLocal("branch", l.branchFrameType())
	own := zero(RawPtr)
	if l.frame != nil {
		own = &Convert{To: RawPtr, X: &AddrOf{X: l.framePlace()}}
	}
	l.pos = e.Pos()
	l.callRuntime(l.runtimeFunc("pushBranch", nil, RawPtr, l.StringType, RawPtr), &Convert{To: RawPtr, X: &AddrOf{X: &LocalRef{Local: bf}}}, name, own)
}

// resumeStmt lowers "resume p { ... }". The block runs with a context of
// its own, a copy of the one of the function, in two hidden variables:
// a PlaceFrame that stands for the steps of p, which is the whole route
// of that context, and the context itself, whose fate has no root in a
// frame. The context of the function is back on every way out of the
// block: at its end, and for a break, a continue, a return, a fail and a
// try in it. A nil place is a panic, which the runtime sees to.
func (l *lowerer) resumeStmt(s *ast.ResumeStmt) {
	at := s.Pos()
	l.pos = at
	p := l.expr(s.Place)

	pf := l.newLocal("place", l.placeFrameType())
	l.callRuntime(l.runtimeFunc("enterPlace", nil, RawPtr, RawPtr), &Convert{To: RawPtr, X: &AddrOf{X: &LocalRef{Local: pf}}}, p)

	ctx := &LocalRef{Local: l.ctx}
	own := l.newLocal("context", l.ContextType)
	cp := &LocalRef{Local: own}
	l.assign(cp, &Load{X: &Deref{Ptr: &Load{X: ctx}}})
	l.assign(&FieldOf{X: cp, Index: contextRoute}, &Convert{To: &Ptr{Elem: l.FrameType}, X: &AddrOf{X: &LocalRef{Local: pf}}, Why: WhyRuntime})
	l.assign(&FieldOf{X: cp, Index: contextFateRoot}, zero(&Ptr{Elem: l.FrameType}))

	saved := l.newLocal("given", l.ContextPtr)
	saved.Temp = true
	l.assign(&LocalRef{Local: saved}, &Load{X: ctx})
	l.assign(ctx, &AddrOf{X: cp})

	l.inScope(func() {
		sc := l.scopes[len(l.scopes)-1]
		sc.pending = append(sc.pending, &pending{pos: at, run: func() {
			l.assign(&LocalRef{Local: l.ctx}, &Load{X: &LocalRef{Local: saved}})
		}})
		if s.Body != nil {
			l.stmts(s.Body.List)
		}
	})
}
