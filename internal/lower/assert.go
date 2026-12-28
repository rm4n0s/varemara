package lower

import (
	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/types"
)

// Getting the value inside an interface back out (SPEC §5.1): type
// assertions, type switches, and the comparison of two interface values.
//
// The description of a type is in the program once, so two values hold
// the same type exactly when their Itabs point to the same description.

// descAddr returns the address of the description of the type t.
func (l *lowerer) descAddr(t types.Type) Expr {
	return &Convert{To: RawPtr, X: &AddrOf{X: &GlobalRef{Global: l.typeDesc(t).global}}}
}

// heldType returns the description of the type of the value in an
// interface with the Itab tab: the second word of the Itab, or nil for an
// interface that holds nothing.
func (l *lowerer) heldType(tab Expr) Expr {
	typ := l.newLocal("t", RawPtr)
	tp := &LocalRef{Local: typ}
	l.assign(tp, zero(RawPtr))
	slot := l.itabWord(tab, 1)
	l.emit(&If{
		At:   l.pos,
		Cond: &Binary{Op: Ne, X: tab, Y: zero(RawPtr)},
		Then: []Stmt{&Assign{At: l.pos, Dst: tp, Src: &Load{X: &Deref{Ptr: slot}}}},
	})
	typ.Temp = true // not assigned again
	return &Load{X: tp}
}

// heldValue returns the value of the type T that the data word of an
// interface stands for: the word itself for a value that is one pointer,
// and what it points to for any other value (SPEC P29).
func (l *lowerer) heldValue(data Expr, T types.Type) Expr {
	t := l.typ(T)
	if onePointer(kindOf(T)) {
		return &Convert{To: t, X: data, Why: WhyInterface}
	}
	return &Load{X: &Deref{Ptr: &Convert{To: &Ptr{Elem: t}, X: data, Why: WhyInterface}}}
}

// typeAssert lowers "x.(T)". It returns the value, and with commaOk also
// whether x held a T: the form "v, ok := x.(T)", where the value is zero
// when it did not. Without commaOk such an x ends the program.
//
// For a type T that is no interface, the description of the type in x is
// compared with the one of T. For an interface type T the runtime looks
// for the Itab of T among those of the type in x.
func (l *lowerer) typeAssert(e *ast.TypeAssertExpr, commaOk bool) []Expr {
	T := l.typeOf(e.Type)
	lt := l.typ(T)
	x := l.expr(e.X)
	pos := e.Lparen
	l.pos = pos
	src := l.asPlace(x)
	tab := l.temp(&Load{X: &FieldOf{X: src, Index: 0}})
	data := l.temp(&Load{X: &FieldOf{X: src, Index: 1}})
	want := l.descAddr(T)

	if isInterface(T) {
		l.addTarget(T)
		result := l.newLocal("t", l.InterfaceType)
		rp := &LocalRef{Local: result}
		if !commaOk {
			found := l.callRuntime(l.runtimeFunc("assertItab", RawPtr, RawPtr, RawPtr, l.IntType), want, tab, l.placeArg())
			l.assign(&FieldOf{X: rp, Index: 0}, found)
			l.assign(&FieldOf{X: rp, Index: 1}, data)
			result.Temp = true
			return []Expr{&Load{X: rp}}
		}
		found := l.callRuntime(l.runtimeFunc("convItab", RawPtr, RawPtr, RawPtr), want, tab)
		ok := &Binary{Op: Ne, X: found, Y: zero(RawPtr)}
		l.assign(&FieldOf{X: rp, Index: 0}, found)
		l.assign(&FieldOf{X: rp, Index: 1}, zero(RawPtr))
		l.emit(&If{At: pos, Cond: ok, Then: []Stmt{&Assign{At: pos, Dst: &FieldOf{X: rp, Index: 1}, Src: data}}})
		result.Temp = true
		return []Expr{&Load{X: rp}, ok}
	}

	typ := l.heldType(tab)
	ok := &Binary{Op: Eq, X: typ, Y: want}
	if !commaOk {
		fail := l.block(func() {
			l.callRuntime(l.runtimeFunc("panicAssert", nil, RawPtr, RawPtr, l.IntType), typ, want, l.placeArg())
		})
		l.emit(&If{At: pos, Cond: &Unary{Op: Not, X: ok}, Then: fail})
		return []Expr{l.temp(l.heldValue(data, T))}
	}
	result := l.newLocal("t", lt)
	rp := &LocalRef{Local: result}
	l.assign(rp, zero(lt))
	l.emit(&If{At: pos, Cond: ok, Then: []Stmt{&Assign{At: pos, Dst: rp, Src: l.heldValue(data, T)}}})
	result.Temp = true
	return []Expr{&Load{X: rp}, ok}
}

// typeSwitchStmt lowers "switch v := x.(type)". Like a switch on a
// value, it first finds the number of the case, then runs the case with
// that number:
//
//	sel = <the number of default, or -1>
//	block F {
//		if typ == &type_int { sel = 0; break F }
//		tab1 = convItab(&type_Shape, tab)
//		if tab1 != nil { sel = 1; break F }
//	}
//	block S {
//		if sel == 0 { v = *(*int)(data); ...; break S }
//		if sel == 1 { v = {tab1, data}; ... }
//	}
//
// The variable of the switch is a variable of each case: of the type of
// the case when the case names one type, and the value of the switch in
// any other.
func (l *lowerer) typeSwitchStmt(s *ast.TypeSwitchStmt, label string) {
	l.stmt(s.Init, "")
	l.pos = s.Pos()
	pos := l.pos

	var guard ast.Expr
	switch g := s.Assign.(type) {
	case *ast.ExprStmt:
		guard = g.X
	case *ast.AssignStmt:
		if len(g.Rhs) == 1 {
			guard = g.Rhs[0]
		}
	}
	assert, _ := unparen(guard).(*ast.TypeAssertExpr)
	if assert == nil {
		l.bug(s.Pos(), s)
		return
	}
	value := l.settle(l.expr(assert.X))
	src := l.asPlace(value)
	tab := l.temp(&Load{X: &FieldOf{X: src, Index: 0}})
	data := l.temp(&Load{X: &FieldOf{X: src, Index: 1}})
	typ := l.heldType(tab)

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
	itabs := make([]Expr, len(clauses)) // the Itab that the case of one interface type found
	dispatch := l.block(func() {
		for i, cc := range clauses {
			for _, ce := range cc.List {
				l.pos = ce.Pos()
				var cond Expr
				switch T := l.typeOf(ce); {
				case l.isNil(ce):
					cond = &Binary{Op: Eq, X: tab, Y: zero(RawPtr)}
				case isInterface(T):
					l.addTarget(T)
					it := l.callRuntime(l.runtimeFunc("convItab", RawPtr, RawPtr, RawPtr), l.descAddr(T), tab)
					cond = &Binary{Op: Ne, X: it, Y: zero(RawPtr)}
					itabs[i] = it
				default:
					cond = &Binary{Op: Eq, X: typ, Y: l.descAddr(T)}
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
	l.countCases(s, s.Assign.End(), clauses, sp, fallback)

	t := &target{name: label, breakTo: l.newLabel()}
	l.pushTarget(t)
	bodies := l.block(func() {
		for i, cc := range clauses {
			l.pos = cc.Pos()
			at := l.pos
			body := l.block(func() {
				if v := l.info.Implicits[cc]; v != nil && l.usedVars()[v] {
					vp := &LocalRef{Local: l.localFor(v)}
					switch {
					case len(cc.List) != 1 || l.isNil(cc.List[0]):
						l.assign(vp, value)
					case isInterface(v.Type()):
						l.assign(&FieldOf{X: vp, Index: 0}, itabs[i])
						l.assign(&FieldOf{X: vp, Index: 1}, data)
					default:
						l.assign(vp, l.heldValue(data, v.Type()))
					}
				}
				l.scoped(cc.Body)
				if i < len(clauses)-1 && !ends(*l.cur) {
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

// usedVars returns the variables that the package being lowered reads or
// assigns to somewhere. The variable of a type switch is a variable of
// every case, and most cases of a switch do not use theirs: those get no
// local.
func (l *lowerer) usedVars() map[*types.Var]bool {
	used := l.used[l.info]
	if used == nil {
		used = map[*types.Var]bool{}
		for _, obj := range l.info.Uses {
			if v, ok := obj.(*types.Var); ok {
				used[v] = true
			}
		}
		l.used[l.info] = used
	}
	return used
}

// compareInterfaces returns "x op y" for == and !=, where x has the type
// xt and y the type yt and one of the two types at least is an interface
// type. A value that is compared with an interface goes into one first
// (SPEC §5.1). Two interfaces are equal when both hold nothing, or when
// they hold the same type and equal values of it; the runtime calls the
// function Equal of the description for the values, and ends the program
// for a type whose values cannot be compared.
func (l *lowerer) compareInterfaces(op Op, x Expr, xt types.Type, y Expr, yt types.Type) Expr {
	switch {
	case !isInterface(xt):
		x = l.flow(x, xt, yt)
	case !isInterface(yt):
		y = l.flow(y, yt, xt)
	}
	l.iface.compared = true
	xp, yp := l.asPlace(x), l.asPlace(y)
	eq := l.callRuntime(l.runtimeFunc("ifaceEqual", BoolType, RawPtr, RawPtr, RawPtr, RawPtr),
		&Load{X: &FieldOf{X: xp, Index: 0}}, &Load{X: &FieldOf{X: xp, Index: 1}},
		&Load{X: &FieldOf{X: yp, Index: 0}}, &Load{X: &FieldOf{X: yp, Index: 1}})
	if op == Ne {
		return &Unary{Op: Not, X: eq}
	}
	return eq
}

// equalFunc writes the function Equal of the description d (SPEC §21):
// it takes the addresses of two values of the type and reports whether
// the values are equal, the way "==" of the type does.
func (l *lowerer) equalFunc(d *typeDesc) {
	name := types.TypeString(d.typ, packageName)
	fn := &Func{
		Symbol:  d.global.Symbol + "_equal",
		Name:    "equal(" + name + ")",
		Result:  BoolType,
		HasBody: true,
	}
	a := &Local{Name: "a", Type: RawPtr}
	b := &Local{Name: "b", Type: RawPtr}
	fn.Params = []*Local{{Name: "ctx", Type: l.ContextPtr}, a, b}
	l.startFunc(fn, nil)
	l.names["a"], l.names["b"] = true, true
	l.pos = source.NoPos

	to := &Ptr{Elem: l.typ(d.typ)}
	pa := &Deref{Ptr: &Convert{To: to, X: &Load{X: &LocalRef{Local: a}}, Why: WhyInterface}}
	pb := &Deref{Ptr: &Convert{To: to, X: &Load{X: &LocalRef{Local: b}}, Why: WhyInterface}}
	l.emit(&Return{At: l.pos, Value: l.equal(pa, pb, d.typ)})
	l.fn = nil

	l.symbols[fn.Symbol] = "the function Equal of the type " + name
	l.bySymbol[fn.Symbol] = fn
	l.prog.Funcs = append(l.prog.Funcs, fn)
	d.global.Init.(*StaticList).Elems[typeEqual] = &FuncAddr{Fn: fn}
	l.link(linkKeyEqual, fn)
	if !isInterface(d.typ) {
		l.link(linkEqual, fn)
	}
}

// hashFunc writes the function Hash of the description d (SPEC §21): it
// takes the address of a value of the type and returns its hash. Two
// values that "==" calls equal have the same hash.
func (l *lowerer) hashFunc(d *typeDesc) {
	name := types.TypeString(d.typ, packageName)
	fn := &Func{
		Symbol:  d.global.Symbol + "_hash",
		Name:    "hash(" + name + ")",
		Result:  Uint64Type,
		HasBody: true,
	}
	p := &Local{Name: "p", Type: RawPtr}
	fn.Params = []*Local{{Name: "ctx", Type: l.ContextPtr}, p}
	l.startFunc(fn, nil)
	l.names["p"] = true
	l.pos = source.NoPos

	to := &Ptr{Elem: l.typ(d.typ)}
	value := &Deref{Ptr: &Convert{To: to, X: &Load{X: &LocalRef{Local: p}}, Why: WhyInterface}}
	l.emit(&Return{At: l.pos, Value: l.hash(value, d.typ)})
	l.fn = nil

	l.symbols[fn.Symbol] = "the function Hash of the type " + name
	l.bySymbol[fn.Symbol] = fn
	l.prog.Funcs = append(l.prog.Funcs, fn)
	d.global.Init.(*StaticList).Elems[typeHash] = &FuncAddr{Fn: fn}
	l.link(linkKeyHash, fn)
	if !isInterface(d.typ) {
		l.link(linkHash, fn)
	}
}

// hash returns the hash of the value at the place p, of the type t: a
// number is mixed, a float by its bits with the two zeros as one, a
// string is hashed over its bytes, and the fields of a struct and the
// elements of an array are combined in their order. A value in an
// interface is hashed by the function of its own type, in the runtime.
func (l *lowerer) hash(p Place, t types.Type) Expr {
	mix := func(x Expr) Expr { return l.callRuntime(l.runtimeFunc("hashInt", Uint64Type, Uint64Type), x) }
	combine := l.runtimeFunc("hashCombine", Uint64Type, Uint64Type, Uint64Type)
	switch u := t.Underlying().(type) {
	case *types.Struct:
		h := l.newLocal("h", Uint64Type)
		hp := &LocalRef{Local: h}
		l.assign(hp, &Const{Typ: Uint64Type})
		for i := 0; i < u.NumFields(); i++ {
			if u.Field(i).Name() == "_" {
				continue
			}
			x := l.hash(&FieldOf{X: p, Index: i}, u.Field(i).Type())
			l.assign(hp, l.callRuntime(combine, &Load{X: hp}, x))
		}
		return l.temp(&Load{X: hp})

	case *types.Array:
		h := l.newLocal("h", Uint64Type)
		hp := &LocalRef{Local: h}
		i := l.newLocal("i", l.IntType)
		ip := &LocalRef{Local: i}
		l.assign(hp, &Const{Typ: Uint64Type})
		l.assign(ip, l.intConst(0))
		label := l.newLabel()
		label.Used = true
		pos := l.pos
		body := l.block(func() {
			l.emit(&If{At: pos, Cond: &Binary{Op: Ge, X: &Load{X: ip}, Y: l.intConst(u.Len())},
				Then: []Stmt{&Break{At: pos, Label: label}}})
			x := l.hash(&IndexOf{X: p, Index: &Load{X: ip}}, u.Elem())
			l.assign(hp, l.callRuntime(combine, &Load{X: hp}, x))
			l.assign(ip, &Binary{Op: Add, X: &Load{X: ip}, Y: l.intConst(1)})
		})
		l.emit(&Loop{At: pos, Label: label, Body: body})
		return l.temp(&Load{X: hp})

	case *types.Interface:
		return l.callRuntime(l.runtimeFunc("hashIface", Uint64Type, RawPtr, RawPtr),
			&Load{X: &FieldOf{X: p, Index: 0}}, &Load{X: &FieldOf{X: p, Index: 1}})
	}
	if isString(t) {
		return l.callRuntime(l.runtimeFunc("hashString", Uint64Type, l.StringType), &Load{X: p})
	}
	if isComplex(p.Type()) {
		// The real part, then the imaginary part, as the fields of a
		// struct; each is a float, with the two zeros as one.
		float := func(i int) Expr {
			part := Expr(&Load{X: &FieldOf{X: p, Index: i}})
			if part.Type() != Float64Type {
				part = &Convert{To: Float64Type, X: part}
			}
			return l.callRuntime(l.runtimeFunc("hashFloat", Uint64Type, Float64Type), part)
		}
		h := l.callRuntime(combine, &Const{Typ: Uint64Type}, float(complexRe))
		return l.callRuntime(combine, h, float(complexIm))
	}
	x := Expr(&Load{X: p})
	switch lt := p.Type().(type) {
	case *Float:
		if lt.Bits != 64 {
			x = &Convert{To: Float64Type, X: x}
		}
		return l.callRuntime(l.runtimeFunc("hashFloat", Uint64Type, Float64Type), x)
	case *Int:
		return mix(l.toWord(Uint64Type, x))
	case *Ptr:
		return mix(&Convert{To: Uint64Type, X: &Convert{To: RawPtr, X: x}})
	}
	// A bool.
	return mix(&Convert{To: Uint64Type, X: x})
}

// writeCallHash writes the bodies of runtime.callHash and of runtime.keyHash, which call
// the function Hash of a description, as writeCallEqual does for Equal.
func (l *lowerer) writeCallHash() {
	l.writeCallOf("callHash", linkHash, Uint64Type, 1)
	l.writeCallOf("keyHash", linkKeyHash, Uint64Type, 1)
}

// writeCallEqual writes the bodies of runtime.callEqual and of runtime.keyEqual, which
// call the function Equal of a description: the first for a value in an interface, the
// second for a key of a map. The language cannot call a function that it has as an
// unsafe.Pointer. What the functions have in the source is gone.
func (l *lowerer) writeCallEqual() {
	l.writeCallOf("callEqual", linkEqual, BoolType, 2)
	l.writeCallOf("keyEqual", linkKeyEqual, BoolType, 2)
}

// writeCallOf writes the body of the function of the runtime with the name given, which
// calls its first argument with the n addresses that follow it and returns what that
// returns. key is that of the functions that it may call.
func (l *lowerer) writeCallOf(name, key string, result Type, n int) {
	if l.bySymbol[RuntimePath+"_"+name] == nil {
		return // a runtime without it, in a test
	}
	params := []Type{RawPtr}
	calls := &FuncPtr{Params: []Type{l.ContextPtr}, Result: result}
	for i := 0; i < n; i++ {
		params = append(params, RawPtr)
		calls.Params = append(calls.Params, RawPtr)
	}
	fn := l.runtimeDecl(name, result, params...)
	if l.err != nil || !l.reached(fn) {
		return // a program that compares or hashes nothing has no use for it
	}
	local := &Local{Name: "result", Type: result, Temp: true}
	fn.Locals = []*Local{local}
	load := func(i int) Expr { return &Load{X: &LocalRef{Local: fn.Params[i]}} }
	args := []Expr{load(0)}
	for i := 0; i < n; i++ {
		args = append(args, load(2+i))
	}
	fn.Body = []Stmt{
		&CallStmt{At: fn.Pos, Dst: &LocalRef{Local: local}, Fn: &Convert{To: calls, X: load(1), Why: WhyInterface}, Args: args, Through: l.linked(key)},
		&Return{At: fn.Pos, Value: &Load{X: &LocalRef{Local: local}}},
	}
}
