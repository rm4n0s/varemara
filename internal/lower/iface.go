package lower

import (
	"strconv"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/types"
)

// Interfaces (SPEC §5.1, §21). A value of an interface type is two words:
// tab, a pointer to the Itab of the pair of the interface type and the
// type of the value inside, and data, a pointer to that value. The
// lowering writes, as constant data of the program,
//
//   - a description (runtime.Type) of every type that is put into an
//     interface, and of every interface type that needs one,
//   - an Itab for every pair that a conversion needs: the two
//     descriptions and the methods of the type in the order of the names
//     of the interface's methods,
//   - a function for every method that an Itab holds, which takes the
//     data pointer as the receiver and calls the method.

// The kinds of a type, the field Kind of runtime.Type (SPEC §21). The
// runtime has the same numbers (std/runtime/iface.vare).
const (
	KindBool = iota + 1
	KindInt
	KindInt8
	KindInt16
	KindInt32
	KindInt64
	KindUint
	KindUint8
	KindUint16
	KindUint32
	KindUint64
	KindUintptr
	KindFloat32
	KindFloat64
	KindString
	KindUnsafePointer
	KindPointer
	KindStruct
	KindArray
	KindSlice
	KindDynamic
	KindMap
	KindInterface
	KindFunc
	KindError
	KindTag
	KindRoute
	KindPlace
	KindComplex64
	KindComplex128
)

// onePointer reports whether a value of a type of the kind is one
// pointer. An interface holds such a value in its data word as it is, and
// the address of a copy of any other value (SPEC §21). The runtime has
// the same list (std/runtime/iface.vare, onePointer).
func onePointer(kind int) bool {
	switch kind {
	case KindPointer, KindUnsafePointer, KindMap, KindError, KindTag, KindPlace:
		return true
	}
	return false
}

// The fields of runtime.Type, in their order (SPEC §21).
const (
	typeName = iota
	typeSize
	typeAlign
	typeKind
	typeMethods
	typeShape
	typeHash
	typeEqual
	typeItabs
	typeFields
)

// A typeDesc is the description of one type of the program.
type typeDesc struct {
	typ     types.Type
	global  *Global
	held    bool        // a value of the type is put into an interface somewhere
	hashKey bool        // runtime.HashValue is instantiated for this type
	key     bool        // the type is the key type of a map: it needs Hash and Equal
	equal   bool        // the type has its function Equal
	hash    bool        // the type has its function Hash
	itabs   []*Global   // the Itabs of the type, in the order made
	part    bool        // a type with a shape is made of this type: it gets its own shape
	open    []*typeDesc // what the type is made of, without the fields of a struct that are not exported
	shaped  bool        // the shape is written, when the type has one
	shape   *StaticList // that shape, or nil
	asked   int         // how many of the interface types that are targets (ifaceState.targets) have been asked whether the type implements them (interfaceStep)
	noPtr   bool        // the type is only the type of a method: it has no description of the pointer to it (reflect.go, methodTypeOf)
	linked  bool        // the shape has the description of the pointer to the type (shape.go, linkPointer)

	// What reflect reads (reflect.go).
	shapeGlobal *Global       // the global of the shape, or nil
	refl        *StaticList   // the Refl of the type, or nil while it has none
	reflAddr    Static        // its address
	methodsDone bool          // the table of the methods is written
	ptr         *typeDesc     // the description of the pointer to the type, which its Refl has (reflect.go)
	wantMethods bool          // the type is the pointer to a held type: its methods are written as for a held one
	targeted    bool          // the type is an interface type that a program that reaches reflect assigns to (reflect.go)
	kept        bool          // the methods have their functions
	full        bool          // the methods have their types with the receiver (reflect.go, writeFull)
	methods     []*reflMethod // the methods of the table, in its order
	funcElems   []Static      // the parts of the ReflFunc of a function type, which get the number of the signature at the end (callshape.go)
	funcSig     *types.Signature
}

// An itabKey names the pair of an Itab by the descriptions of its types.
type itabKey struct {
	iface, typ *Global
}

// A wrapperKey names the function that an Itab holds for a method. direct
// says that the data of the interface is the receiver itself, and not a
// pointer to it: the type of the receiver is a map. nilError says that the
// method cannot fail and the method of the interface can, so the function
// has the shape of a cant function (SPEC §6).
type wrapperKey struct {
	method   *types.Func
	direct   bool
	nilError bool
	outer    types.Type // for a method that an embedded field has: the struct type that has the field
	path     string     // and the path of embedded fields to it
}

// ifaceState is what the lowering knows about the interfaces of the
// program.
type ifaceState struct {
	descType *Struct // the lowered runtime.Type
	descs    []*typeDesc
	byKey    map[string][]*typeDesc // the descriptions by types.IdentityKey: typeDesc looks only through the ones that may be the type
	itabs    map[itabKey]*Global
	itabType map[int]*Struct      // the struct of an Itab with n methods
	wrappers map[wrapperKey]*Func // the function that an Itab holds for a method
	targets  []types.Type         // the interface types that a value of another interface type is assigned or asserted to
	pointed  []types.Type         // those that a package of PointerPaths asserts to (shape.go)
	compared bool                 // the program compares two values of an interface type somewhere
	hashed   bool                 // the program hashes values held in interfaces
}

// packageName writes a type with the names of packages, as a program
// reads it: main.Point.
func packageName(p *types.Package) string { return p.Name() }

// typeDescType returns the lowered struct of runtime.Type: the one of the
// package runtime when the program has it, which must have the fields of
// SPEC §21, and a struct with the same layout otherwise (a piece of a
// program, in a test).
func (l *lowerer) typeDescType() *Struct {
	if l.iface.descType != nil {
		return l.iface.descType
	}
	want := []Field{
		{"Name", l.StringType}, {"Size", l.UintType}, {"Align", l.UintType}, {"Kind", Uint8Type}, {"Methods", BoolType},
		{"Shape", RawPtr}, {"Hash", RawPtr}, {"Equal", RawPtr}, {"Itabs", l.SliceType},
	}
	if l.runtimePkg != nil {
		if obj, ok := l.runtimePkg.Scope().Lookup("Type").(*types.TypeName); ok {
			if st, ok := l.typ(obj.Type()).(*Struct); ok {
				same := len(st.Fields) == len(want)
				for i := 0; same && i < len(want); i++ {
					have := st.Fields[i]
					_, isPtr := have.Type.(*Ptr)
					_, wantPtr := want[i].Type.(*Ptr)
					same = have.Name == want[i].Name && (l.sameField(have.Type, want[i].Type) || isPtr && wantPtr)
				}
				if same {
					l.iface.descType = st
					return st
				}
			}
		}
		if l.err == nil {
			l.err = errors.New(TagRuntimeMismatch, "the type Type of the package runtime does not have the fields that the compiler writes (SPEC §21)",
				"type", RuntimePath+".Type")
		}
	}
	st := &Struct{Name: l.unique(RuntimePath+"_Type", "the description of a type"), Fields: want}
	l.prog.Types = append(l.prog.Types, st)
	l.iface.descType = st
	return st
}

// kindOf returns the kind of the type t for its description.
func kindOf(t types.Type) int {
	switch u := t.Underlying().(type) {
	case *types.Basic:
		switch u.Kind() {
		case types.Bool, types.UntypedBool:
			return KindBool
		case types.Int, types.UntypedInt:
			return KindInt
		case types.Int8:
			return KindInt8
		case types.Int16:
			return KindInt16
		case types.Int32, types.UntypedRune:
			return KindInt32
		case types.Int64:
			return KindInt64
		case types.Uint:
			return KindUint
		case types.Uint8:
			return KindUint8
		case types.Uint16:
			return KindUint16
		case types.Uint32:
			return KindUint32
		case types.Uint64:
			return KindUint64
		case types.Uintptr:
			return KindUintptr
		case types.Float32:
			return KindFloat32
		case types.Float64, types.UntypedFloat:
			return KindFloat64
		case types.Complex64:
			return KindComplex64
		case types.Complex128, types.UntypedComplex:
			return KindComplex128
		case types.String, types.UntypedString:
			return KindString
		case types.UnsafePointer:
			return KindUnsafePointer
		case types.Error:
			return KindError
		case types.Tag:
			return KindTag
		case types.Route:
			return KindRoute
		case types.Place:
			return KindPlace
		}
	case *types.Pointer:
		return KindPointer
	case *types.Struct:
		return KindStruct
	case *types.Array, *types.Vector, *types.Mask:
		return KindArray // SPEC §5.4: whoever walks a vector sees an array
	case *types.Slice:
		return KindSlice
	case *types.Dynamic:
		return KindDynamic
	case *types.Map:
		return KindMap
	case *types.Interface:
		return KindInterface
	case *types.Signature:
		return KindFunc
	}
	return 0
}

// typeDesc returns the description of the type t, which the program has
// once. A type that is asked for here is not only the type of a method
// (methodTypeOf): it has the description of the pointer to it again.
func (l *lowerer) typeDesc(t types.Type) *typeDesc {
	d, _ := l.findDesc(t)
	if d.noPtr {
		d.noPtr = false
	}
	return d
}

// findDesc returns the description of the type t, which it makes when the
// program has none, and whether it made it. The descriptions are looked for
// by types.IdentityKey, so that the time of a build grows with what it
// writes and not with its square.
func (l *lowerer) findDesc(t types.Type) (*typeDesc, bool) {
	key := types.IdentityKey(t)
	for _, d := range l.iface.byKey[key] {
		if types.Identical(d.typ, t) {
			return d, false
		}
	}
	name := types.ReflectString(t, packageName)
	st := l.typeDescType()
	g := &Global{Symbol: l.unique("type", "the description of the type "+name), Type: st, ReadOnly: true}
	elems := make([]Static, typeFields)
	elems[typeName] = l.stringStatic(name)
	elems[typeSize] = &Const{Typ: l.UintType, Bits: uint64(l.Sizeof(t))}
	elems[typeAlign] = &Const{Typ: l.UintType, Bits: uint64(l.Alignof(t))}
	elems[typeKind] = &Const{Typ: Uint8Type, Bits: uint64(kindOf(t))}
	g.Init = &StaticList{Typ: st, Elems: elems}
	l.prog.Globals = append(l.prog.Globals, g)
	d := &typeDesc{typ: t, global: g}
	l.iface.descs = append(l.iface.descs, d)
	if l.iface.byKey == nil {
		l.iface.byKey = map[string][]*typeDesc{}
	}
	l.iface.byKey[key] = append(l.iface.byKey[key], d)
	return d, true
}

// itabStruct returns the struct of an Itab with n methods: the
// description of the interface, the description of the type, and the
// functions (SPEC §21).
func (l *lowerer) itabStruct(n int) *Struct {
	if st, ok := l.iface.itabType[n]; ok {
		return st
	}
	st := &Struct{Name: l.unique("itab"+strconv.Itoa(n), "an Itab with "+strconv.Itoa(n)+" methods")}
	st.Fields = []Field{{"iface", RawPtr}, {"typ", RawPtr}}
	if n > 0 {
		st.Fields = append(st.Fields, Field{"methods", &Array{Len: int64(n), Elem: RawPtr}})
	}
	l.prog.Types = append(l.prog.Types, st)
	l.iface.itabType[n] = st
	return st
}

// itab returns the Itab of the interface type iface and the type t, whose
// values can be put into the interface.
func (l *lowerer) itab(iface, t types.Type) *Global {
	id, td := l.typeDesc(iface), l.typeDesc(t)
	td.held = true
	key := itabKey{id.global, td.global}
	if g, ok := l.iface.itabs[key]; ok {
		return g
	}
	it := iface.Underlying().(*types.Interface)
	n := it.NumMethods()
	st := l.itabStruct(n)
	g := &Global{
		Symbol:   l.unique("itab", "the Itab of "+types.TypeString(iface, packageName)+" and "+types.TypeString(t, packageName)),
		Type:     st,
		ReadOnly: true,
	}
	l.iface.itabs[key] = g
	elems := []Static{&GlobalAddr{Global: id.global}, &GlobalAddr{Global: td.global}}
	if n > 0 {
		methods := &StaticList{Typ: st.Fields[2].Type}
		for i := 0; i < n; i++ {
			var fn Static
			if w := l.wrapperFor(t, it.Method(i)); w != nil {
				fn = &FuncAddr{Fn: w}
				l.link(l.methodLink(it, it.Method(i).Name()), w)
			}
			methods.Elems = append(methods.Elems, fn)
		}
		elems = append(elems, methods)
	}
	g.Init = &StaticList{Typ: st, Elems: elems}
	l.prog.Globals = append(l.prog.Globals, g)
	td.itabs = append(td.itabs, g)
	return g
}

// wrapperFor returns the function that an Itab holds for the method want of
// an interface, for the type t: the one of the method that t has, or of the
// method that a type embedded in it has (SPEC §24.3).
func (l *lowerer) wrapperFor(t types.Type, want *types.Func) *Func {
	p := types.LookupPromoted(t, want)
	switch {
	case p == nil:
		return nil
	case len(p.Path) > 0:
		return l.promotedWrapper(p, want, t)
	}
	return l.wrapper(p.Method, want, t)
}

// wrapper returns the function that an Itab holds for the method m of the
// type t, which stands for the method want of the interface: it takes the data pointer of the interface as its receiver, gives the
// method the pointer itself or the value it points to, and passes the
// other parameters on. One function serves a type and the pointer to it,
// unless a value of the type t is one pointer and so is the data itself: a
// map with methods of its own has one function for the map and one for the
// pointer to a variable that holds it. The function has the shape of the
// method of the interface: where that one can fail and m cannot, it is
// another function, which returns a nil error (SPEC §21).
func (l *lowerer) wrapper(m, want *types.Func, t types.Type) *Func {
	if m == nil {
		return nil
	}
	_, isPointer := t.Underlying().(*types.Pointer)
	nilError := want.Signature().Cant() && !m.Signature().Cant()
	key := wrapperKey{method: m, direct: !isPointer && onePointer(kindOf(t)), nilError: nilError}
	if w, ok := l.iface.wrappers[key]; ok {
		return w
	}
	fn := l.funcOf(m)
	if fn == nil || len(fn.Params) < 2 {
		return nil
	}
	suffix := "_iface"
	if nilError {
		suffix = "_iface_cant"
	}
	w := &Func{
		Symbol:  l.unique(fn.Symbol+suffix, "the function for "+fn.Name+" in an Itab"),
		Name:    fn.Name,
		Result:  fn.Result,
		HasBody: true,
		Pos:     fn.Pos,
		Stub:    true,
	}
	l.iface.wrappers[key] = w
	ctx := &Local{Name: "ctx", Type: l.ContextPtr}
	data := &Local{Name: "data", Type: RawPtr}
	w.Params = []*Local{ctx, data}
	var recv Expr = &Convert{To: fn.Params[1].Type, X: &Load{X: &LocalRef{Local: data}}, Why: WhyInterface}
	_, byPointer := m.Signature().Recv().Type().(*types.Pointer)
	if !byPointer && !key.direct {
		recv = &Load{X: &Deref{Ptr: &Convert{To: &Ptr{Elem: fn.Params[1].Type}, X: &Load{X: &LocalRef{Local: data}}, Why: WhyInterface}}}
	}
	args := []Expr{&Load{X: &LocalRef{Local: ctx}}, recv}
	for i, p := range fn.Params[2:] {
		param := &Local{Name: "a" + strconv.Itoa(i), Type: p.Type}
		w.Params = append(w.Params, param)
		args = append(args, &Load{X: &LocalRef{Local: param}})
	}
	call := &CallStmt{At: fn.Pos, Fn: &FuncAddr{Fn: fn}, Args: args}
	ret := &Return{At: fn.Pos}
	var result *Local
	if fn.Result != nil {
		result = &Local{Name: "result", Type: fn.Result, Temp: true}
		w.Locals = []*Local{result}
		call.Dst = &LocalRef{Local: result}
		ret.Value = &Load{X: &LocalRef{Local: result}}
	}
	w.Body = []Stmt{call}
	if l.opts.NilChecks && !byPointer && !key.direct {
		// The interface may hold a pointer that is nil: the method gets what it
		// points to.
		w.Body = []Stmt{&NilCheck{At: fn.Pos, Ptr: &Load{X: &LocalRef{Local: data}}}, call}
	}
	if nilError {
		// A cant function returns its error and writes every result
		// through a pointer (resultShape). A method that cannot fail
		// does the latter already, unless it returns its one result.
		w.Result = ErrorType
		ret.Value = zero(ErrorType)
		if result != nil {
			out := &Local{Name: "r0", Type: &Ptr{Elem: fn.Result}}
			w.Params = append(w.Params, out)
			dst := &Deref{Ptr: &Load{X: &LocalRef{Local: out}}}
			w.Body = append(w.Body, &Assign{At: fn.Pos, Dst: dst, Src: &Load{X: &LocalRef{Local: result}}})
		}
	}
	w.Body = append(w.Body, ret)
	l.bySymbol[w.Symbol] = w
	l.prog.Funcs = append(l.prog.Funcs, w)
	return w
}

// isInterface reports whether t is an interface type.
func isInterface(t types.Type) bool {
	if t == nil {
		return false
	}
	_, ok := t.Underlying().(*types.Interface)
	return ok
}

// flow returns the value x, of the type from, as it is stored in a place
// of the type to: a value that goes into an interface is converted
// (SPEC §5.1); any other is itself. Either type may be nil for "not
// known", which leaves x as it is.
func (l *lowerer) flow(x Expr, from, to types.Type) Expr {
	if x == nil || from == nil || to == nil {
		return x
	}
	if !isInterface(to) {
		if l.cuts > 0 {
			x = l.whole(x, to)
		}
		return l.retype(x, to)
	}
	if b, ok := from.(*types.Basic); ok && b.Kind() == types.UntypedNil {
		return x // nil: the zero value, which the caller made
	}
	if types.Identical(from, to) {
		return x
	}
	return l.toInterface(x, from, to)
}

// retype returns the value x for a place of the type to, when the two
// are a struct or an array with the same fields under two names: a
// struct type without a name is assignable to a named type with the same
// fields, and back (SPEC §5: as in Go), and the two are two types of the
// lowered form. The bytes are read as the other type.
func (l *lowerer) retype(x Expr, to types.Type) Expr {
	switch to.Underlying().(type) {
	case *types.Struct, *types.Array:
	default:
		return x
	}
	want, have := l.typ(to), x.Type()
	if have == nil || Same(have, want) {
		return x
	}
	switch have.(type) {
	case *Struct, *Array:
		if l.SizeOf(have) == l.SizeOf(want) {
			return &Load{X: &Deref{Ptr: &Convert{To: &Ptr{Elem: want}, X: &AddrOf{X: l.asPlace(x)}, Why: WhyBytes}}}
		}
	}
	return x
}

// toInterface converts the value x of the type from to the interface type
// to (SPEC P29). A pointer goes into the interface as it is. Any other
// value is copied into a hidden variable of the function that converts
// it, or of the package for a value outside a function, and the interface
// points to the copy. A value of another interface type keeps its data,
// and the runtime finds the Itab of the new pair.
func (l *lowerer) toInterface(x Expr, from, to types.Type) Expr {
	result := l.newLocal("t", l.InterfaceType)
	result.Temp = true
	rp := &LocalRef{Local: result}

	if isInterface(from) {
		l.addTarget(to)
		src := l.asPlace(x)
		conv := l.runtimeFunc("convItab", RawPtr, RawPtr, RawPtr)
		target := &Convert{To: RawPtr, X: &AddrOf{X: &GlobalRef{Global: l.typeDesc(to).global}}}
		tab := l.callRuntime(conv, target, &Load{X: &FieldOf{X: src, Index: 0}})
		l.assign(&FieldOf{X: rp, Index: 0}, tab)
		l.assign(&FieldOf{X: rp, Index: 1}, &Load{X: &FieldOf{X: src, Index: 1}})
		return &Load{X: rp}
	}

	tab := l.itab(to, from)
	var data Expr
	if onePointer(kindOf(from)) {
		data = &Convert{To: RawPtr, X: x}
	} else {
		hidden := l.hiddenPlace(x.Type())
		l.assign(hidden, x)
		data = &Convert{To: RawPtr, X: &AddrOf{X: hidden}}
	}
	l.assign(&FieldOf{X: rp, Index: 0}, &Convert{To: RawPtr, X: &AddrOf{X: &GlobalRef{Global: tab}}})
	l.assign(&FieldOf{X: rp, Index: 1}, data)
	return &Load{X: rp}
}

// addTarget notes that a value of another interface type is assigned to
// the interface type t: every type whose values are held by an interface
// and that implements t gets an Itab for t that the runtime can find.
func (l *lowerer) addTarget(t types.Type) {
	l.iface.targets = addType(l.iface.targets, t)
	if PointerPaths[l.path] {
		l.iface.pointed = addType(l.iface.pointed, t)
	}
}

// addType appends t to the list when no type of it is identical to t.
func addType(list []types.Type, t types.Type) []types.Type {
	for _, other := range list {
		if types.Identical(other, t) {
			return list
		}
	}
	return append(list, t)
}

// interfaceCallee lowers the callee of "x.m(...)" for a value x of an
// interface type: the function is read from the Itab, at the place of m
// among the methods of the interface, and the data pointer is its
// receiver. A value that holds nothing is a panic. It returns the
// function and the receiver; the key of what the call can reach is in
// l.through (links.go).
func (l *lowerer) interfaceCallee(x Expr, iface *types.Interface, m *types.Func, sig *types.Signature) (Expr, Expr) {
	src := l.asPlace(x)
	tab := l.temp(&Load{X: &FieldOf{X: src, Index: 0}})
	data := l.temp(&Load{X: &FieldOf{X: src, Index: 1}})
	l.emit(&If{
		At:   l.pos,
		Cond: &Binary{Op: Eq, X: tab, Y: zero(RawPtr)},
		Then: []Stmt{&Panic{At: l.pos, Kind: NilInterface}},
	})
	slot := l.itabWord(tab, int64(2+iface.MethodIndex(m)))
	fn := l.temp(&Load{X: &Deref{Ptr: slot}})

	ft := &FuncPtr{Params: []Type{l.ContextPtr, RawPtr}}
	for i := 0; i < sig.Params().Len(); i++ {
		ft.Params = append(ft.Params, l.typ(sig.Params().At(i).Type()))
	}
	result, through := l.resultShape(sig)
	ft.Result = result
	for _, t := range through {
		ft.Params = append(ft.Params, &Ptr{Elem: t})
	}
	l.through = l.methodLink(iface, m.Name())
	return &Convert{To: ft, X: fn, Why: WhyInterface}, data
}

// finishInterfaces lowers what is left of the program and fills the
// fields Hash, Equal and Itabs of the descriptions (SPEC §21), for every
// type that an interface holds somewhere and for the key types of the
// maps. Equal is written when the program compares interfaces at all and
// the values of the type can be compared, Hash for interface map keys and
// runtime.HashValue, and both for a key type. Itabs has the Itabs of the
// interface types that a value of another interface type is assigned or
// asserted to and that the type implements: the runtime looks there for
// the Itab of such an assignment.
//
// An Itab names methods, which the program reaches through it; their
// bodies put more types into interfaces and assert to more interface
// types. So this goes on until nothing new is found.
func (l *lowerer) finishInterfaces() {
	for {
		l.run()
		if !l.interfaceStep() {
			break
		}
	}
	l.finishRefl()
	for _, d := range l.iface.descs {
		if d.linked {
			d.hasMethods()
		}
		if !d.held {
			continue
		}
		var found []*Global
		for _, target := range l.iface.targets {
			if types.Implements(d.typ, target.Underlying().(*types.Interface)) {
				found = append(found, l.itab(target, d.typ))
			}
		}
		if len(found) == 0 {
			continue
		}
		arr := &Array{Len: int64(len(found)), Elem: RawPtr}
		list := &StaticList{Typ: arr}
		for _, g := range found {
			list.Elems = append(list.Elems, &GlobalAddr{Global: g})
		}
		table := &Global{Symbol: d.global.Symbol + "_itabs", Type: arr, Init: list, ReadOnly: true}
		l.symbols[table.Symbol] = "the Itabs of a type"
		l.prog.Globals = append(l.prog.Globals, table)
		n := l.intConst(int64(len(found)))
		d.global.Init.(*StaticList).Elems[typeItabs] = &StaticList{Typ: l.SliceType, Elems: []Static{&GlobalAddr{Global: table}, n, n}}
		d.hasMethods()
	}
}

// hasMethods notes in the description that a value of the type, or the
// pointer to it, satisfies an interface that the program asserts to: the
// field Methods, which spares a package that walks values the questions
// about every type that has none (std/encoding/json).
func (d *typeDesc) hasMethods() {
	d.global.Init.(*StaticList).Elems[typeMethods] = &Const{Typ: BoolType, Bits: 1}
}

// interfaceStep makes the functions Equal and Hash and the Itabs that
// the types and interfaces known so far need and do not have, and
// reports whether it made one, or whether a body waits to be lowered.
func (l *lowerer) interfaceStep() bool {
	made := false
	for i := 0; i < len(l.iface.descs); i++ {
		d := l.iface.descs[i]
		if !d.held && !d.key && !d.hashKey {
			continue
		}
		// The key type of a map is hashed and compared by the runtime;
		// so is every type that an interface holds when a map has keys
		// of an interface type.
		if types.Comparable(d.typ) {
			if (d.key || l.iface.compared) && !d.equal {
				d.equal = true
				l.equalFunc(d)
				made = true
			}
			if (d.key || d.hashKey || l.iface.hashed) && !d.hash {
				d.hash = true
				l.hashFunc(d)
				made = true
			}
		}
		if !d.held {
			continue
		}
		// The targets that this type has been asked about stay behind it:
		// the list only grows, and asking again is what made the time of a
		// build grow with the square of the descriptions.
		for ; d.asked < len(l.iface.targets); d.asked++ {
			target := l.iface.targets[d.asked]
			if types.Implements(d.typ, target.Underlying().(*types.Interface)) {
				n := len(l.iface.itabs)
				l.itab(target, d.typ)
				made = made || len(l.iface.itabs) != n
			}
		}
		if l.linkPointer(d) {
			made = true
		}
	}
	if l.shapeStep() {
		// The key types of the maps of the new shapes get their
		// functions in the next round.
		made = true
	}
	if l.reflectStep() {
		made = true
	}
	return made || len(l.deferred) > 0
}

// itabWord returns the address of the word with the index i of the Itab tab.
func (l *lowerer) itabWord(tab Expr, i int64) Expr {
	word := &Ptr{Elem: RawPtr}
	if l.opts.TypedSlices {
		return &Binary{Op: PtrAdd, X: &Convert{To: word, X: tab, Why: WhyInterface}, Y: l.intConst(i)}
	}
	return &Convert{To: word, X: &Binary{Op: PtrAdd, X: &Convert{To: BytePtr, X: tab}, Y: l.intConst(i * l.Word())}}
}
