package lower

import (
	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/token"
	"github.com/rm4n0s/varemara/internal/types"
)

// A target is a loop or a switch that a break or a continue can name.
type target struct {
	name       string // its label in the source, or ""
	loop       bool
	breakTo    *Label
	continueTo *Label // for a loop: the block around its body, made at the first continue
	depth      int    // how many blocks of the source are around it: a break or a continue leaves the others
}

// stmts lowers a list of statements.
func (l *lowerer) stmts(list []ast.Stmt) {
	if l.coverOn() {
		l.stmtsCounted(list)
		return
	}
	for _, s := range list {
		l.stmt(s, "")
		l.sealBehind(s)
	}
}

// stmt lowers one statement. label is the label that the source gives
// it, for a loop or a switch.
func (l *lowerer) stmt(s ast.Stmt, label string) {
	if s == nil {
		return
	}
	l.pos = s.Pos()
	switch s := s.(type) {
	case *ast.EmptyStmt:

	case *ast.ExprStmt:
		// An error that the call returns and nothing takes is freed.
		none := func(int) bool { return false }
		if l.holdsError(s.X) && isCall(s.X) {
			l.dropCall(s.X)
		} else if call, ok := unparen(s.X).(*ast.CallExpr); ok {
			l.dropResults(s.X, l.call(call), none)
		} else if try, ok := unparen(s.X).(*ast.TryExpr); ok && tryCall(try) != nil {
			l.dropResults(s.X, l.call(tryCall(try)), none)
		} else {
			l.expr(s.X)
		}

	case *ast.DeclStmt:
		l.declStmt(s)

	case *ast.AssignStmt:
		l.assignStmt(s)

	case *ast.IncDecStmt:
		op := Add
		if s.Tok == token.Dec {
			op = Sub
		}
		if ix := l.mapElem(s.X); ix != nil {
			// "m[k]++": the element is read, then stored.
			slot := l.mapSlotOf(ix)
			if isComplex(slot.elem) {
				slot.store(l.arith(op, slot.read(), l.complexOne(slot.elem)))
				break
			}
			one := Expr(&Const{Typ: slot.elem, Bits: 1})
			if _, isFloat := slot.elem.(*Float); isFloat {
				one = &Const{Typ: slot.elem, Float: 1}
			}
			slot.store(&Binary{Op: op, X: slot.read(), Y: one})
			break
		}
		place := l.place(s.X)
		if isComplex(place.Type()) {
			l.assign(place, l.arith(op, &Load{X: place}, l.complexOne(place.Type())))
			break
		}
		one := Expr(&Const{Typ: place.Type(), Bits: 1})
		if _, isFloat := place.Type().(*Float); isFloat {
			one = &Const{Typ: place.Type(), Float: 1}
		}
		l.assign(place, &Binary{Op: op, X: &Load{X: place}, Y: one})

	case *ast.BlockStmt:
		l.scoped(s.List)

	case *ast.DeferStmt:
		l.deferStmt(s)

	case *ast.ResumeStmt:
		l.resumeStmt(s)

	case *ast.LabeledStmt:
		l.stmt(s.Stmt, s.Label.Name)

	case *ast.IfStmt:
		// What the statement declares lives as long as the statement.
		l.inScope(func() {
			l.stmt(s.Init, "")
			if side, ok := l.decided(s); ok {
				l.stmt(side, "")
				return
			}
			l.pos = s.Pos()
			cond := l.condition(s.Cond)
			pos := l.pos
			then := l.block(func() { l.scoped(s.Body.List) })
			els := l.block(func() { l.stmt(s.Else, "") })
			l.emit(&If{At: pos, Cond: cond, Then: then, Else: els})
		})

	case *ast.ForStmt:
		l.inScope(func() { l.forStmt(s, label) })

	case *ast.RangeStmt:
		if !l.rangeCounted(s, label) {
			l.rangeStmt(s, label)
		}

	case *ast.SwitchStmt:
		l.inScope(func() { l.switchStmt(s, label) })

	case *ast.TypeSwitchStmt:
		l.inScope(func() { l.typeSwitchStmt(s, label) })

	case *ast.BranchStmt:
		l.branchStmt(s)

	case *ast.ReturnStmt:
		l.returnStmt(s)

	case *ast.FailStmt:
		l.failStmt(s)

	case *ast.GrowStmt:
		l.growStmt(s)

	default:
		l.bug(s.Pos(), s)
	}
}

// define returns the place of the variable that the identifier id
// declares, or nil for _.
func (l *lowerer) define(id *ast.Ident) Place {
	if id.Name == "_" {
		return nil
	}
	if v, ok := l.info.Defs[id].(*types.Var); ok {
		if l.sig == nil {
			return l.varPlace(v)
		}
		return &LocalRef{Local: l.localFor(v)}
	}
	// A name of ":=" that was declared before is assigned to.
	if v, ok := l.info.Uses[id].(*types.Var); ok {
		return l.varPlace(v)
	}
	return nil
}

// declStmt lowers a declaration in a function. Only variables do
// something when the program runs.
func (l *lowerer) declStmt(s *ast.DeclStmt) {
	d, ok := s.Decl.(*ast.GenDecl)
	if !ok || d.Tok != token.Var {
		return
	}
	for _, spec := range d.Specs {
		vs := spec.(*ast.ValueSpec)
		l.pos = vs.Names[0].Pos()
		places := make([]Place, len(vs.Names))
		kinds := make([]types.Type, len(vs.Names))
		for i, name := range vs.Names {
			places[i] = l.define(name)
			kinds[i] = l.typeOf(name)
		}
		if len(vs.Values) == 0 {
			// Every variable starts as zero (SPEC §7.1), each time the
			// declaration runs.
			for _, p := range places {
				if p != nil {
					l.assign(p, zero(p.Type()))
				}
			}
		} else {
			l.assignValues(places, kinds, vs.Values)
		}
		// A variable of the type error holds its error from here to
		// the end of its block (errlife.go).
		for _, name := range vs.Names {
			l.ownVar(name)
		}
	}
}

// assignValues works out the values and then stores them in the places,
// in order. A nil place is a _: its value is worked out and dropped.
func (l *lowerer) assignValues(places []Place, kinds []types.Type, values []ast.Expr) {
	l.assignValuesTo(places, nil, kinds, values, true)
}

// assignValuesTo is assignValues with elements of maps among the places:
// slots[i], when it is not nil, stands in place of places[i]. With fresh
// set the places are variables that the statement declares; otherwise a
// place of the type error may hold an error, which is freed when the
// place gets another (errlife.go). An error that goes to a place is
// moved there, and one that a call returns to no place is freed.
func (l *lowerer) assignValuesTo(places []Place, slots []*mapSlot, kinds []types.Type, values []ast.Expr, fresh bool) {
	kept := func(i int) bool {
		return i < len(places) && (places[i] != nil || slots != nil && slots[i] != nil)
	}
	var xs []Expr
	if len(values) == 1 && len(places) > 1 {
		if ix := l.mapElem(values[0]); ix != nil && kept(0) && types.HoldsError(l.mapOf(ix.X).Elem()) {
			xs = l.flowResults(l.movedPair(ix), values[0], kinds)
		} else {
			xs = l.flowResults(l.callResults(values[0]), values[0], kinds)
			l.dropResults(values[0], xs, kept)
		}
	} else {
		xs = l.movedOperands(values, kinds, kept, true)
		if len(places) > 1 {
			// All values are worked out before the first is stored:
			// "a, b = b, a".
			for i := range xs {
				xs[i] = l.settle(xs[i])
			}
		}
	}
	l.storeValues(places, slots, kinds, xs, fresh)
}

// storeValues stores the values xs, from the first on, each in its place or
// in its element of a map; a side that has neither is "_". fresh says that
// the places hold nothing yet.
func (l *lowerer) storeValues(places []Place, slots []*mapSlot, kinds []types.Type, xs []Expr, fresh bool) {
	for i, p := range places {
		holds := !fresh && i < len(kinds) && kinds[i] != nil && types.HoldsError(kinds[i])
		switch {
		case i >= len(xs):
		case slots != nil && slots[i] != nil:
			if holds {
				x := l.settle(xs[i])
				old := l.temp(slots[i].read())
				slots[i].store(x)
				l.drop(old, x)
				continue
			}
			slots[i].store(xs[i])
		case p != nil && holds:
			l.storeError(p, xs[i])
		case p != nil:
			l.assign(p, xs[i])
		}
	}
}

// assignStmt lowers "=", ":=" and the operators with "=".
func (l *lowerer) assignStmt(s *ast.AssignStmt) {
	switch s.Tok {
	case token.Define:
		places := make([]Place, len(s.Lhs))
		kinds := make([]types.Type, len(s.Lhs))
		again := false // a name that was declared before is assigned to
		for i, lhs := range s.Lhs {
			if id, ok := lhs.(*ast.Ident); ok {
				places[i] = l.define(id)
				kinds[i] = l.typeOf(id)
				if _, isNew := l.info.Defs[id]; !isNew && id.Name != "_" && kinds[i] != nil && types.HoldsError(kinds[i]) {
					again = true
				}
			}
		}
		if again {
			// The variables that are new hold nothing yet: they start
			// as nil, and the statement assigns to all of them.
			for i, lhs := range s.Lhs {
				if id, ok := lhs.(*ast.Ident); ok && l.info.Defs[id] != nil && places[i] != nil && kinds[i] != nil && types.HoldsError(kinds[i]) {
					l.assign(places[i], zero(ErrorType))
				}
			}
		}
		l.assignValuesTo(places, nil, kinds, s.Rhs, !again)
		for _, lhs := range s.Lhs {
			if id, ok := lhs.(*ast.Ident); ok {
				l.ownVar(id)
			}
		}

	case token.Assign:
		if len(s.Lhs) == 1 && len(s.Rhs) == 1 {
			// A dynamic array on both sides (dynamic.go).
			if call := l.appendCall(s.Rhs[0]); call != nil {
				l.appendStmt(s.Lhs[0], call)
				return
			}
			if !isBlank(s.Lhs[0]) && l.lengthStmt(s.Lhs[0], s.Rhs[0]) {
				return
			}
		}
		// The left sides first (SPEC §7.1): where each value goes is
		// fixed before the right sides run.
		later := l.anyMayCall(s.Rhs) || len(s.Lhs) > 1
		places := make([]Place, len(s.Lhs))
		kinds := make([]types.Type, len(s.Lhs))
		var slots []*mapSlot // for an element of a map, in place of a place
		for i, lhs := range s.Lhs {
			if id, ok := unparen(lhs).(*ast.Ident); ok && id.Name == "_" {
				continue
			}
			kinds[i] = l.typeOf(lhs)
			if ix := l.mapElem(lhs); ix != nil {
				// The map and the key now; the element is looked up
				// when the values are worked out.
				if slots == nil {
					slots = make([]*mapSlot, len(s.Lhs))
				}
				slots[i] = l.mapSlotOf(ix)
				continue
			}
			p := l.place(lhs)
			if later {
				p = l.settlePlace(p)
			}
			places[i] = p
		}
		l.assignValuesTo(places, slots, kinds, s.Rhs, false)
		for _, lhs := range s.Lhs {
			if isFate(lhs) {
				l.fateRoot()
				break
			}
		}

	default:
		// "x op= y": x is read once, before y.
		op, ok := binaryOps[assignOp(s.Tok)]
		if !ok || len(s.Lhs) != 1 || len(s.Rhs) != 1 {
			l.bug(s.Pos(), s)
			return
		}
		if ix := l.mapElem(s.Lhs[0]); ix != nil {
			// "m[k] op= y": the element is read, y is worked out,
			// and the result is stored, which adds the key when the
			// map does not have it.
			slot := l.mapSlotOf(ix)
			x := l.settle(slot.read())
			y := l.expr(s.Rhs[0])
			slot.store(l.arith(op, x, y))
			return
		}
		place := l.place(s.Lhs[0])
		x := Expr(&Load{X: place})
		if l.mayCall(s.Rhs[0]) {
			place = l.settlePlace(place)
			x = l.temp(&Load{X: place})
		}
		y := l.expr(s.Rhs[0])
		l.assign(place, l.arith(op, x, y))
	}
}

// assignOp returns the operator of an assignment operator: + for +=.
func assignOp(tok token.Kind) token.Kind {
	switch tok {
	case token.AddAssign:
		return token.Add
	case token.SubAssign:
		return token.Sub
	case token.MulAssign:
		return token.Mul
	case token.QuoAssign:
		return token.Quo
	case token.RemAssign:
		return token.Rem
	case token.AndAssign:
		return token.And
	case token.OrAssign:
		return token.Or
	case token.XorAssign:
		return token.Xor
	case token.ShlAssign:
		return token.Shl
	case token.ShrAssign:
		return token.Shr
	case token.AndNotAssign:
		return token.AndNot
	}
	return token.Illegal
}

// loopBody lowers the body of a loop as the target of break and continue,
// and returns it: in a Block when a continue needs a place to go to.
func (l *lowerer) loopBody(t *target, body *ast.BlockStmt) []Stmt {
	l.pushTarget(t)
	pos := l.pos
	list := l.block(func() {
		l.rangeBody(body)
		l.scoped(body.List)
	})
	l.targets = l.targets[:len(l.targets)-1]
	if t.continueTo != nil {
		return []Stmt{&Block{At: pos, Label: t.continueTo, Stmts: list}}
	}
	return list
}

// forStmt lowers "for init; cond; post { }":
//
//	init
//	loop L {
//		if !cond { break L }
//		block C { body }    // continue is "break C"
//		post
//	}
func (l *lowerer) forStmt(s *ast.ForStmt, label string) {
	l.stmt(s.Init, "")
	l.pos = s.Pos()
	pos := l.pos
	t := &target{name: label, loop: true, breakTo: l.newLabel()}
	body := l.block(func() {
		if s.Cond != nil {
			cond := l.condition(s.Cond)
			t.breakTo.Used = true
			l.emit(&If{At: pos, Cond: &Unary{Op: Not, X: cond}, Then: []Stmt{&Break{At: pos, Label: t.breakTo}}})
		}
		*l.cur = append(*l.cur, l.loopBody(t, s.Body)...)
		// A block of its own: what the statement holds for a moment is
		// freed each time, and not when the loop is left.
		l.inScope(func() { l.stmt(s.Post, "") })
	})
	loop := &Loop{At: pos, Label: t.breakTo, Body: body}
	loop.Limit, loop.Limited = l.forLimit(s)
	l.emit(loop)
}

// rangeStmt lowers "for k, v := range x" over an array, a pointer to an
// array and a slice. As in Go, x is worked out once, and an array that
// gives its elements is copied first. A string and an integer have their
// own loops (string.go).
func (l *lowerer) rangeStmt(s *ast.RangeStmt, label string) {
	pos := l.pos
	wantKey := s.Key != nil && !isBlank(s.Key)
	wantValue := s.Value != nil && !isBlank(s.Value)

	var n Expr                 // the number of elements
	var elem func(i Expr) Expr // the element i
	var et types.Type          // its type
	xt := l.typeOf(s.X).Underlying()
	if b, ok := xt.(*types.Basic); ok {
		if isString(b) {
			l.rangeString(s, label)
		} else {
			l.rangeInt(s, label)
		}
		return
	}
	if mt, ok := xt.(*types.Map); ok {
		l.rangeMap(s, label, mt)
		return
	}
	if p, ok := xt.(*types.Pointer); ok {
		if arr, ok := p.Elem().Underlying().(*types.Array); ok {
			n, et = l.intConst(arr.Len()), arr.Elem()
			if wantValue {
				ptr := l.expr(s.X)
				if arr.Len() > 0 {
					ptr = l.follow(ptr)
				}
				ptr = l.settle(ptr)
				elem = func(i Expr) Expr { return &Load{X: &IndexOf{X: &Deref{Ptr: ptr}, Index: i}} }
			} else if l.mayCall(s.X) {
				l.expr(s.X)
			}
		}
	}
	switch t := xt.(type) {
	case *types.Array:
		n, et = l.intConst(t.Len()), t.Elem()
		if wantValue {
			copied := l.newLocal("range", l.typ(t))
			l.assign(&LocalRef{Local: copied}, l.expr(s.X))
			elem = func(i Expr) Expr { return &Load{X: &IndexOf{X: &LocalRef{Local: copied}, Index: i}} }
		} else if l.mayCall(s.X) {
			l.expr(s.X)
		}
	case *types.Slice, *types.Dynamic:
		// The array as it is when the loop starts, as for a slice.
		view := l.asPlace(l.temp(l.expr(s.X)))
		n = l.temp(&Load{X: &FieldOf{X: view, Index: 1}})
		et = viewElem(t)
		low := l.typ(et)
		elem = func(i Expr) Expr {
			return &Load{X: l.elemPlace(&Load{X: &FieldOf{X: view, Index: 0}}, low, i)}
		}
	}
	if n == nil {
		l.bug(s.Pos(), s)
		return
	}

	index := l.newLocal("index", l.IntType)
	ip := &LocalRef{Local: index}
	l.assign(ip, l.intConst(0))
	t := &target{name: label, loop: true, breakTo: l.newLabel()}
	t.breakTo.Used = true
	body := l.block(func() {
		l.emit(&If{At: pos, Cond: &Binary{Op: Ge, X: &Load{X: ip}, Y: n}, Then: []Stmt{&Break{At: pos, Label: t.breakTo}}})
		var values [2]func() Expr
		if wantKey {
			values[0] = func() Expr { return &Load{X: ip} }
		}
		if wantValue {
			values[1] = func() Expr { return elem(&Load{X: ip}) }
		}
		l.rangeAssign(s, [2]types.Type{types.Typ[types.Int], et}, values)
		*l.cur = append(*l.cur, l.loopBody(t, s.Body)...)
		l.pos = pos
		l.assign(ip, &Binary{Op: Add, X: &Load{X: ip}, Y: l.intConst(1)})
	})
	loop := &Loop{At: pos, Label: t.breakTo, Body: body}
	if n, ok := n.(*Const); ok { // an array has as many elements as its type says
		loop.Limit, loop.Limited = int64(n.Bits), true
	}
	l.emit(loop)
}

func isBlank(e ast.Expr) bool {
	id, ok := unparen(e).(*ast.Ident)
	return ok && id.Name == "_"
}

// rangeAssign gives the two sides of a range statement the key and the
// value of one iteration, which have the types from. A value is nil for a
// side that is left out or is "_".
//
// With ":=" the sides are new variables. With "=" the statement is an
// assignment as any other (SPEC §7.1): where each value goes is fixed,
// from left to right, before one is stored, so "i, a[i]" writes to the
// element of the old i; an element of a map is stored in the map; and a
// value becomes one of the type of its side.
func (l *lowerer) rangeAssign(s *ast.RangeStmt, from [2]types.Type, values [2]func() Expr) {
	sides := [2]ast.Expr{s.Key, s.Value}
	if s.Tok == token.Define {
		for i, value := range values {
			if value != nil {
				p := l.rangeVar(s, sides[i])
				l.assign(p, value())
			}
		}
		return
	}
	// The values of the iteration first: what a side calls may change
	// what the loop ranges over.
	xs := make([]Expr, len(sides))
	kinds := make([]types.Type, len(sides))
	for i, value := range values {
		if value != nil {
			kinds[i] = l.typeOf(sides[i])
			xs[i] = l.temp(l.flow(value(), from[i], kinds[i]))
		}
	}
	places := make([]Place, len(sides))
	slots := make([]*mapSlot, len(sides))
	both := values[0] != nil && values[1] != nil
	for i, value := range values {
		if value == nil {
			continue
		}
		if ix := l.mapElem(sides[i]); ix != nil {
			slots[i] = l.mapSlotOf(ix)
			continue
		}
		places[i] = l.place(sides[i])
		if both {
			places[i] = l.settlePlace(places[i])
		}
	}
	l.storeValues(places, slots, kinds, xs, false)
	for i, value := range values {
		if value != nil && isFate(sides[i]) {
			l.fateRoot()
			break
		}
	}
}

// rangeVar returns the place that a range statement assigns a key or a
// value to: a new variable for ":=", any place for "=".
func (l *lowerer) rangeVar(s *ast.RangeStmt, e ast.Expr) Place {
	if s.Tok == token.Define {
		if id, ok := e.(*ast.Ident); ok {
			if p := l.define(id); p != nil {
				return p
			}
		}
	}
	return l.place(e)
}

// switchStmt lowers a switch in two parts. The first finds the clause:
// the values of the cases are compared in the order of the source, each
// worked out only when the ones before did not match. The second runs it:
//
//	sel = <the default clause, or -1>
//	block D {
//		if tag == a { sel = 0; break D }
//		if tag == b { sel = 1; break D }
//	}
//	block S {                       // break is "break S"
//		if sel == 0 { ...; break S }
//		if sel == 1 { ...; sel = 2 } // fallthrough
//		if sel == 2 { ... }
//	}
func (l *lowerer) switchStmt(s *ast.SwitchStmt, label string) {
	l.stmt(s.Init, "")
	l.pos = s.Pos()
	pos := l.pos

	var tag Expr
	var tagType types.Type
	if s.Tag != nil {
		tagType = l.typeOf(s.Tag)
		tag = l.settle(l.expr(s.Tag))
	}

	var clauses []*ast.CaseClause
	fallback := int64(-1)
	for _, c := range s.Body.List {
		if cc, ok := c.(*ast.CaseClause); ok {
			if cc.List == nil {
				fallback = int64(len(clauses))
			}
			clauses = append(clauses, cc)
		}
	}

	sel := l.newLocal("sel", l.IntType)
	sp := &LocalRef{Local: sel}
	l.assign(sp, l.intConst(fallback))
	found := l.newLabel()
	dispatch := l.block(func() {
		for i, cc := range clauses {
			for _, ce := range cc.List {
				l.pos = ce.Pos()
				var cond Expr
				switch {
				case tag == nil:
					cond = l.expr(ce)
				case isErrorType(tagType) && !l.isNil(ce):
					// A tag or a route (route.go).
					l.errorCase(tag, ce, sp, i, found)
					continue
				case l.isNil(ce):
					x := tag
					if _, isStruct := x.Type().(*Struct); isStruct {
						x = &Load{X: &FieldOf{X: l.asPlace(x), Index: 0}}
					}
					cond = &Binary{Op: Eq, X: x, Y: zero(x.Type())}
				case l.ifaceTag(ce) != nil:
					// A switch on a tag, and a tag of an interface
					// method among its cases (ifacetag.go).
					cond = l.tagIn(tag, l.ifaceTag(ce))
				case isInterface(tagType) || isInterface(l.typeOf(ce)):
					cond = l.compareInterfaces(Eq, tag, tagType, l.expr(ce), l.typeOf(ce))
				default:
					cond = l.compare(Eq, tag, l.expr(ce), tagType)
				}
				found.Used = true
				l.emit(&If{At: l.pos, Cond: cond, Then: []Stmt{
					&Assign{At: l.pos, Dst: sp, Src: l.intConst(int64(i))},
					&Break{At: l.pos, Label: found},
				}})
			}
		}
	})
	if len(dispatch) > 0 {
		l.emit(&Block{At: pos, Label: found, Stmts: dispatch})
	}
	header := s.Switch + source.Pos(len("switch"))
	if s.Tag != nil {
		header = s.Tag.End()
	}
	l.countCases(s, header, clauses, sp, fallback)

	t := &target{name: label, breakTo: l.newLabel()}
	l.pushTarget(t)
	bodies := l.block(func() {
		for i, cc := range clauses {
			l.pos = cc.Pos()
			at := l.pos
			list := cc.Body
			falls := false
			if n := len(list); n > 0 {
				if b, ok := list[n-1].(*ast.BranchStmt); ok && b.Tok == token.Fallthrough {
					falls = true
					list = list[:n-1]
				}
			}
			body := l.block(func() {
				l.scoped(list)
				switch {
				case falls:
					l.assign(sp, l.intConst(int64(i+1)))
				case i < len(clauses)-1 && !ends(*l.cur):
					t.breakTo.Used = true
					l.emit(&Break{At: at, Label: t.breakTo})
				}
			})
			l.emit(&If{At: at, Cond: &Binary{Op: Eq, X: &Load{X: sp}, Y: l.intConst(int64(i))}, Then: body})
		}
	})
	l.targets = l.targets[:len(l.targets)-1]
	l.emit(&Block{At: pos, Label: t.breakTo, Stmts: bodies})
}

// ends reports whether the statements after list cannot be reached
// through its last statement.
func ends(list []Stmt) bool {
	if len(list) == 0 {
		return false
	}
	switch list[len(list)-1].(type) {
	case *Return, *Break, *Panic:
		return true
	}
	return false
}

// branchStmt lowers break and continue: both leave a Block or a Loop.
func (l *lowerer) branchStmt(s *ast.BranchStmt) {
	name := ""
	if s.Label != nil {
		name = s.Label.Name
	}
	for i := len(l.targets) - 1; i >= 0; i-- {
		t := l.targets[i]
		if name != "" && t.name != name {
			continue
		}
		switch s.Tok {
		case token.Break:
			t.breakTo.Used = true
			l.leave(t.depth)
			l.emit(&Break{At: l.pos, Label: t.breakTo})
			return
		case token.Continue:
			if !t.loop {
				continue
			}
			if t.continueTo == nil {
				t.continueTo = l.newLabel()
				t.continueTo.Used = true
			}
			l.leave(t.depth)
			l.emit(&Break{At: l.pos, Label: t.continueTo})
			return
		}
	}
	l.bug(s.Pos(), s)
}

// returnStmt lowers a return. One result is the value of the Return;
// several are written through the pointers that the caller gave (SPEC
// §21). The values are worked out first; then the deferred calls of
// every block of the function run; then the function returns. As in Go,
// a deferred call can still change a result that has a name: the values
// of the return statement are stored in the named results before the
// deferred calls run, and the function returns what those hold after
// them.
func (l *lowerer) returnStmt(s *ast.ReturnStmt) {
	if l.sig == nil {
		l.bug(s.Pos(), s)
		return
	}
	res := l.sig.Results()
	n := res.Len()
	if n == 0 {
		l.leave(0)
		l.ret(l.pos, nil)
		return
	}

	named := len(l.results) == n
	var values []Expr
	switch {
	case len(s.Results) == 0:
		// The named results as they are now.
		for _, local := range l.results {
			values = append(values, &Load{X: &LocalRef{Local: local}})
		}
	default:
		want := make([]types.Type, n)
		for i := 0; i < n; i++ {
			want[i] = res.At(i).Type()
		}
		if len(s.Results) == 1 && n > 1 {
			values = l.flowResults(l.callResults(s.Results[0]), s.Results[0], want)
		} else {
			// An error that is returned moves to the caller.
			values = l.movedOperands(s.Results, want, nil, false)
		}
	}
	if len(values) != n {
		l.bug(s.Pos(), s)
		return
	}
	// Asked when the values are worked out: a call among them whose error is
	// only looked at, "return len(give().Message)", has made the block hold
	// that error, and the way out frees it also when nothing else is pending.
	if l.leaving(0) {
		pos := l.pos
		if len(s.Results) > 0 {
			for i := range values {
				values[i] = l.settle(values[i])
			}
			if named {
				for i, local := range l.results {
					if types.HoldsError(res.At(i).Type()) {
						l.storeError(&LocalRef{Local: local}, values[i])
						continue
					}
					l.assign(&LocalRef{Local: local}, values[i])
				}
			}
		}
		l.leave(0)
		l.pos = pos
		if named {
			for i, local := range l.results {
				values[i] = &Load{X: &LocalRef{Local: local}}
			}
		}
	}
	if n == 1 && !l.sig.Cant() {
		l.ret(l.pos, values[0])
		return
	}
	for i, v := range values {
		l.assign(&Deref{Ptr: &Load{X: &LocalRef{Local: l.resultPtrs[i]}}}, v)
	}
	l.ret(l.pos, nil)
}
