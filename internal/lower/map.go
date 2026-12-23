package lower

import (
	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/types"
)

// Maps (SPEC §5, §21, P16). A map is one pointer to a runtime.Map. Every
// operation is a call of the runtime with the static description of the
// map type, which has the sizes and the place of a key and a value in an
// entry, and the description of the key type with its functions Hash and
// Equal. A key goes to the runtime by its address.

// The fields of a runtime.MapType.
const (
	mapKey = iota
	mapKeySize
	mapElemSize
	mapEntrySize
	mapKeyOffset
	mapElemOffset
	mapAlign
	mapFields
)

// A mapDesc is the description of one map type of the program.
type mapDesc struct {
	typ        *types.Map
	global     *Global
	keyOffset  int64
	elemOffset int64
}

// mapTypeStruct returns the struct of a runtime.MapType.
func (l *lowerer) mapTypeStruct() *Struct {
	if l.mapType != nil {
		return l.mapType
	}
	st := &Struct{Name: l.unique(RuntimePath+"_MapType", "the description of a map type"), Fields: []Field{
		{"Key", RawPtr}, {"KeySize", l.UintType}, {"ElemSize", l.UintType}, {"EntrySize", l.UintType},
		{"KeyOffset", l.UintType}, {"ElemOffset", l.UintType}, {"Align", l.UintType},
	}}
	l.prog.Types = append(l.prog.Types, st)
	l.mapType = st
	return st
}

// MapEntry returns where the key and the value of an entry of a map with
// keys of the type key and values of the type elem start, how many bytes
// an entry has and what its address is a multiple of. An entry starts
// with its sequence number, a uint64.
func (z *Layout) MapEntry(key, elem Type) (keyOffset, elemOffset, size, align int64) {
	up := func(n, to int64) int64 { return (n + to - 1) / to * to }
	align = 8
	for _, a := range []int64{z.AlignOf(key), z.AlignOf(elem)} {
		if a > align {
			align = a
		}
	}
	keyOffset = up(8, z.AlignOf(key))
	elemOffset = up(keyOffset+z.SizeOf(key), z.AlignOf(elem))
	size = up(elemOffset+z.SizeOf(elem), align)
	return keyOffset, elemOffset, size, align
}

// mapDescOf returns the description of the map type t, and writes it at
// the first use: the key type then gets the functions Hash and Equal in
// its own description.
func (l *lowerer) mapDescOf(t *types.Map) *mapDesc {
	for _, d := range l.mapDescs {
		if types.Identical(d.typ, t) {
			return d
		}
	}
	kd := l.typeDesc(t.Key())
	kd.key = true
	if holdsInterface(t.Key()) {
		// The values in the interfaces are hashed and compared by
		// the functions of their own types.
		l.iface.compared, l.iface.hashed = true, true
	}
	key, elem := l.typ(t.Key()), l.typ(t.Elem())
	keyOffset, elemOffset, size, align := l.MapEntry(key, elem)
	st := l.mapTypeStruct()
	name := types.TypeString(t, packageName)
	g := &Global{Symbol: l.unique("maptype", "the description of the map type "+name), Type: st, ReadOnly: true}
	u := func(n int64) Static { return &Const{Typ: l.UintType, Bits: uint64(n)} }
	elems := make([]Static, mapFields)
	elems[mapKey] = &GlobalAddr{Global: kd.global}
	elems[mapKeySize] = u(l.SizeOf(key))
	elems[mapElemSize] = u(l.SizeOf(elem))
	elems[mapEntrySize] = u(size)
	elems[mapKeyOffset] = u(keyOffset)
	elems[mapElemOffset] = u(elemOffset)
	elems[mapAlign] = u(align)
	g.Init = &StaticList{Typ: st, Elems: elems}
	l.prog.Globals = append(l.prog.Globals, g)
	d := &mapDesc{typ: t, global: g, keyOffset: keyOffset, elemOffset: elemOffset}
	l.mapDescs = append(l.mapDescs, d)
	return d
}

// mapTypeAddr returns the address of the description of the map type t.
func (l *lowerer) mapTypeAddr(t *types.Map) Expr {
	return &Convert{To: RawPtr, X: &AddrOf{X: &GlobalRef{Global: l.mapDescOf(t).global}}}
}

// mapOf returns the map type of the expression e, or nil.
func (l *lowerer) mapOf(e ast.Expr) *types.Map {
	t := l.typeOf(e)
	if t == nil {
		return nil
	}
	m, _ := t.Underlying().(*types.Map)
	return m
}

// mapElem returns the index expression that e is when it is "m[k]" for a
// map m, or nil.
func (l *lowerer) mapElem(e ast.Expr) *ast.IndexExpr {
	ix, ok := unparen(e).(*ast.IndexExpr)
	if !ok || l.mapOf(ix.X) == nil {
		return nil
	}
	return ix
}

// keyAddr works out the key e of a map with keys of the type kt, stores
// it in a variable of its own, and returns the address of that variable.
func (l *lowerer) keyAddr(e ast.Expr, kt types.Type) Expr {
	local := l.newLocal("key", l.typ(kt))
	l.assign(&LocalRef{Local: local}, l.value(e, kt))
	local.Temp = true
	return &Convert{To: RawPtr, X: &AddrOf{X: &LocalRef{Local: local}}}
}

// mapRead lowers "m[k]" as a value: the value of the key, or the zero
// value when the map does not have the key. With pair set it returns a
// second value, which says whether the map has the key.
func (l *lowerer) mapRead(e *ast.IndexExpr, pair bool) []Expr {
	mt := l.mapOf(e.X)
	m := l.expr(e.X)
	if l.mayCall(e.Indices[0]) {
		m = l.settle(m)
	}
	return l.mapGet(mt, m, l.keyAddr(e.Indices[0], mt.Key()), pair)
}

// mapGet reads the value of the key at the address key from the map m.
func (l *lowerer) mapGet(mt *types.Map, m, key Expr, pair bool) []Expr {
	elem := l.typ(mt.Elem())
	p := l.callRuntime(l.runtimeFunc("mapGet", RawPtr, RawPtr, RawPtr, RawPtr), l.mapTypeAddr(mt), m, key)
	found := &Binary{Op: Ne, X: p, Y: zero(RawPtr)}
	result := l.newLocal("t", elem)
	rp := &LocalRef{Local: result}
	l.emit(&If{At: l.pos, Cond: found,
		Then: []Stmt{&Assign{At: l.pos, Dst: rp, Src: &Load{X: &Deref{Ptr: &Convert{To: &Ptr{Elem: elem}, X: p, Why: WhyBlock}}}}},
		Else: []Stmt{&Assign{At: l.pos, Dst: rp, Src: zero(elem)}},
	})
	result.Temp = true
	if pair {
		return []Expr{&Load{X: rp}, found}
	}
	return []Expr{&Load{X: rp}}
}

// A mapSlot is the element "m[k]" of an assignment, with the map and the
// key worked out and the element not yet looked up: what stands on the
// right of the assignment runs first, and may change the map.
type mapSlot struct {
	l     *lowerer
	mt    *types.Map
	at    source.Pos
	vp    Expr // the address of the variable that holds the map
	param bool // that variable is a parameter or a receiver
	m     Expr // the map, when it is no variable
	key   Expr // the address of the key
	elem  Type
}

// mapSlotOf works out the map and the key of the element e.
func (l *lowerer) mapSlotOf(e *ast.IndexExpr) *mapSlot {
	mt := l.mapOf(e.X)
	s := &mapSlot{l: l, mt: mt, at: l.pos, elem: l.typ(mt.Elem())}
	if l.info.Types[unparen(e.X)].Addressable() {
		// A variable that holds no map gets one at the assignment,
		// unless it is a parameter.
		s.vp = l.temp(&Convert{To: RawPtr, X: &AddrOf{X: l.settlePlace(l.place(e.X))}})
		s.param = l.isParamName(e.X)
	} else {
		s.m = l.temp(l.expr(e.X))
	}
	s.key = l.keyAddr(e.Indices[0], mt.Key())
	return s
}

// isParamName reports whether e is written as the name of a parameter or
// of a receiver, of this function or of one around a function literal
// (SPEC §5). A result is neither.
func (l *lowerer) isParamName(e ast.Expr) bool {
	id, ok := unparen(e).(*ast.Ident)
	if !ok {
		return false
	}
	v, ok := l.info.Uses[id].(*types.Var)
	return ok && v.IsParam() && !v.IsResult()
}

// read returns the value of the element as it is now.
func (s *mapSlot) read() Expr {
	return s.l.mapGet(s.mt, s.current(), s.key, false)[0]
}

// current returns the map of the element as it is now.
func (s *mapSlot) current() Expr {
	if s.vp != nil {
		return s.variable()
	}
	return s.m
}

// variable returns the map that the variable of the element holds now.
func (s *mapSlot) variable() Expr {
	return &Load{X: &Deref{Ptr: &Convert{To: &Ptr{Elem: RawPtr}, X: s.vp, Why: WhyBlock}}}
}

// place looks the element up, adds it when the map does not have the
// key, and returns where its value is. The place is good until the map
// changes again.
func (s *mapSlot) place() Place {
	l := s.l
	vp := s.vp
	if s.param {
		// The map that would be made would stay in this function.
		s.panicIfNil(s.variable(), "panicNilMapParam")
	}
	if vp == nil {
		// Not a variable: there is nowhere to keep a new map.
		s.panicIfNil(s.m, "panicNilMap")
		holder := l.newLocal("map", RawPtr)
		l.assign(&LocalRef{Local: holder}, s.m)
		vp = &Convert{To: RawPtr, X: &AddrOf{X: &LocalRef{Local: holder}}}
	}
	p := l.callRuntime(l.runtimeFunc("mapSet", RawPtr, RawPtr, RawPtr, RawPtr), l.mapTypeAddr(s.mt), vp, s.key)
	return &Deref{Ptr: &Convert{To: &Ptr{Elem: s.elem}, X: p, Why: WhyBlock}}
}

// panicIfNil ends the program in the function of the runtime with the
// name fn when the map m is nil.
func (s *mapSlot) panicIfNil(m Expr, fn string) {
	l := s.l
	nilMap := l.block(func() {
		l.callRuntime(l.runtimeFunc(fn, nil))
		l.emit(&Panic{At: l.pos, Kind: Unreachable})
	})
	l.emit(&If{At: l.pos, Cond: &Binary{Op: Eq, X: m, Y: zero(RawPtr)}, Then: nilMap})
}

// store is "m[k] = v".
func (s *mapSlot) store(v Expr) {
	v = s.l.settle(v)
	s.l.assign(s.place(), v)
}

// mapDelete lowers "delete(m, k)".
func (l *lowerer) mapDelete(e *ast.CallExpr) {
	mt := l.mapOf(e.Args[0])
	if mt == nil {
		l.bug(e.Pos(), e)
		return
	}
	m := l.expr(e.Args[0])
	if l.mayCall(e.Args[1]) {
		m = l.settle(m)
	}
	key := l.keyAddr(e.Args[1], mt.Key())
	l.callRuntime(l.runtimeFunc("mapDelete", nil, RawPtr, RawPtr, RawPtr), l.mapTypeAddr(mt), m, key)
}

// makeMap lowers "make(map[K]V)" with a number of entries and an
// allocator, each of which the call may leave out. With two values, a
// make that got no memory gives nil and false.
func (l *lowerer) makeMap(e *ast.CallExpr, mt *types.Map, pair bool) []Expr {
	rest := e.Args[1:]
	var arg ast.Expr
	if n := len(rest); n > 0 && (n == 2 || !l.isNumber(rest[n-1])) {
		arg = rest[n-1]
		rest = rest[:n-1]
	}
	kinds := make([]types.Type, len(e.Args)-1)
	if arg != nil {
		kinds[len(kinds)-1] = l.allocatorType()
	}
	ops := l.operands(e.Args[1:], kinds)
	hint := Expr(l.intConst(0))
	if len(rest) > 0 {
		hint, _ = l.asBound(ops[0])
	}
	var a Expr
	if arg != nil {
		a = ops[len(ops)-1]
	} else {
		a = l.allocator(e, nil)
	}
	quiet := &Const{Typ: BoolType}
	if pair {
		quiet.Bits = 1
	}
	fn := l.runtimeFunc("mapMake", RawPtr, RawPtr, l.InterfaceType, l.IntType, BoolType)
	m := l.callRuntime(fn, l.mapTypeAddr(mt), a, hint, quiet)
	if pair {
		return []Expr{m, &Binary{Op: Ne, X: m, Y: zero(RawPtr)}}
	}
	return []Expr{m}
}

// freeMap lowers "free(m)" for a map: its blocks go back to the
// allocator that it holds, and a variable is left nil. A deferred free
// has the place of the variable from its defer statement: the map may be
// made after it.
func (l *lowerer) freeMap(e *ast.CallExpr) {
	arg := unparen(e.Args[0])
	place, deferred := l.replayPlace[arg]
	if !deferred && l.info.Types[arg].Addressable() {
		place = l.place(arg)
	}
	fn := l.runtimeFunc("mapFree", nil, RawPtr)
	if place == nil {
		l.callRuntime(fn, l.expr(arg))
		return
	}
	l.callRuntime(fn, &Load{X: place})
	l.assign(place, zero(RawPtr))
}

// mapLit lowers a literal of a map type: the assignments that it stands
// for, into a map with room for all of them, from the allocator of the
// context. An empty literal is a nil map.
func (l *lowerer) mapLit(e *ast.CompositeLit, mt *types.Map) Expr {
	defer l.atSite(e)() // the memory of the literal is the literal's operation (site.go)
	if len(e.Elts) == 0 {
		return zero(RawPtr)
	}
	holder := l.newLocal("map", RawPtr)
	hp := &LocalRef{Local: holder}
	fn := l.runtimeFunc("mapMake", RawPtr, RawPtr, l.InterfaceType, l.IntType, BoolType)
	l.assign(hp, l.callRuntime(fn, l.mapTypeAddr(mt), &Load{X: l.contextAllocator()}, l.intConst(int64(len(e.Elts))), &Const{Typ: BoolType}))
	if g := l.guards; g != nil && g.mayFailAfter(e.Lbrace) {
		l.guardMemory(g, func() { l.callRuntime(l.runtimeFunc("mapFree", nil, RawPtr), &Load{X: hp}) })
	}
	vp := &Convert{To: RawPtr, X: &AddrOf{X: hp}}
	key, elem := l.typ(mt.Key()), l.typ(mt.Elem())
	set := l.runtimeFunc("mapSet", RawPtr, RawPtr, RawPtr, RawPtr)
	for _, elt := range e.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			l.bug(elt.Pos(), elt)
			continue
		}
		kl := l.newLocal("key", key)
		l.assign(&LocalRef{Local: kl}, zero(key))
		l.element(&LocalRef{Local: kl}, kv.Key, mt.Key())
		vl := l.newLocal("t", elem)
		l.assign(&LocalRef{Local: vl}, zero(elem))
		l.element(&LocalRef{Local: vl}, kv.Value, mt.Elem())
		p := l.callRuntime(set, l.mapTypeAddr(mt), vp, &Convert{To: RawPtr, X: &AddrOf{X: &LocalRef{Local: kl}}})
		l.assign(&Deref{Ptr: &Convert{To: &Ptr{Elem: elem}, X: p, Why: WhyBlock}}, &Load{X: &LocalRef{Local: vl}})
	}
	return &Load{X: hp}
}

// dynamicLit lowers a literal of a dynamic array: the array has exactly
// the memory of its elements, from the allocator of the context, which
// it holds from then on. An empty literal is the zero value.
func (l *lowerer) dynamicLit(e *ast.CompositeLit) Expr {
	defer l.atSite(e)() // the memory of the literal is the literal's operation (site.go)
	arr := l.info.SliceLits[e]
	if arr == nil {
		l.bug(e.Pos(), e)
		return zero(l.typ(l.typeOf(e)))
	}
	if arr.Len() == 0 {
		return zero(l.typ(l.typeOf(e)))
	}
	elem := l.typ(arr.Elem())
	n := l.intConst(arr.Len())
	a := l.temp(&Load{X: l.contextAllocator()})
	fn := l.runtimeFunc("makeSlice", RawPtr, l.InterfaceType, l.UintType, l.UintType, l.IntType, l.IntType)
	p := l.callRuntime(fn, a, l.uintConst(l.SizeOf(elem)), l.uintConst(l.AlignOf(elem)), n, n)
	if g := l.guards; g != nil && g.mayFailAfter(e.Lbrace) {
		l.guardMemory(g, func() { l.callRuntime(l.runtimeFunc("dealloc", nil, l.InterfaceType, RawPtr), a, p) })
	}
	l.fillParts(&Deref{Ptr: &Convert{To: &Ptr{Elem: l.typ(arr)}, X: p, Why: WhyBlock}}, e, arr)
	made := l.newLocal("t", l.dynamicOf(arr.Elem()))
	mp := &LocalRef{Local: made}
	l.assign(&FieldOf{X: mp, Index: dynData}, p)
	l.assign(&FieldOf{X: mp, Index: dynLen}, n)
	l.assign(&FieldOf{X: mp, Index: dynCap}, n)
	l.assign(&FieldOf{X: mp, Index: dynAlloc}, a)
	made.Temp = true
	return &Load{X: mp}
}

// rangeMap lowers "for k, v := range m": the entries in the order in
// which their keys were added. The runtime keeps the place of the loop
// in three numbers of the function, and finds it again when the body
// changed the map.
//
//	loop L {
//		e = mapNext(type, m, &iter)
//		if e == nil { break L }
//		k = *(e + keyOffset); v = *(e + elemOffset)
//		block C { body }
//	}
func (l *lowerer) rangeMap(s *ast.RangeStmt, label string, mt *types.Map) {
	pos := l.pos
	d := l.mapDescOf(mt)
	m := l.temp(l.expr(s.X))
	iter := l.newLocal("iter", &Array{Len: 3, Elem: Int64Type})
	ip := &LocalRef{Local: iter}
	l.assign(ip, zero(iter.Type))
	next := l.runtimeFunc("mapNext", RawPtr, RawPtr, RawPtr, RawPtr)
	wantKey := s.Key != nil && !isBlank(s.Key)
	wantValue := s.Value != nil && !isBlank(s.Value)
	t := &target{name: label, loop: true, breakTo: l.newLabel()}
	t.breakTo.Used = true
	at := func(offset int64, typ Type, e Expr) Expr {
		p := &Binary{Op: PtrAdd, X: &Convert{To: BytePtr, X: e, Why: WhyBlock}, Y: l.intConst(offset)}
		return &Load{X: &Deref{Ptr: &Convert{To: &Ptr{Elem: typ}, X: p, Why: WhyBlock}}}
	}
	body := l.block(func() {
		e := l.callRuntime(next, l.mapTypeAddr(mt), m, &Convert{To: RawPtr, X: &AddrOf{X: ip}})
		l.emit(&If{At: pos, Cond: &Binary{Op: Eq, X: e, Y: zero(RawPtr)}, Then: []Stmt{&Break{At: pos, Label: t.breakTo}}})
		var values [2]func() Expr
		if wantKey {
			values[0] = func() Expr { return at(d.keyOffset, l.typ(mt.Key()), e) }
		}
		if wantValue {
			values[1] = func() Expr { return at(d.elemOffset, l.typ(mt.Elem()), e) }
		}
		l.rangeAssign(s, [2]types.Type{mt.Key(), mt.Elem()}, values)
		*l.cur = append(*l.cur, l.loopBody(t, s.Body)...)
		l.pos = pos
	})
	l.emit(&Loop{At: pos, Label: t.breakTo, Body: body})
}
