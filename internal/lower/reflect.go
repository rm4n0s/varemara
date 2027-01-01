package lower

import (
	"strconv"
	"strings"

	"github.com/rm4n0s/varemara/internal/types"
)

// What reflect reads of a type (SPEC §21, §24.6): the package and the name
// of a type that has one, the methods with their types, the tags and the
// packages of the fields, the parameters and the results of a function
// type. It is a runtime.Refl, which the shape of the type points to from
// behind its fields, for a program that reaches runtime.ReflOf and for no
// other. The methods that a
// program may call (runtime.ReflMethod.Func) are there for a program that
// reaches runtime.MethodFunc, which asks for a method by its name.

// The fields of a runtime.Refl, a runtime.ReflMethod, a runtime.ReflField
// and a runtime.ReflFunc.
const (
	reflPkg = iota
	reflIdent
	reflFlags
	reflMethods
	reflFields
	reflFunc
	reflPtrTo
	reflAny
	reflSlice
	reflParts
)

const (
	methodName = iota
	methodPkg
	methodTyp
	methodFunc
	methodFull
	methodShape
	methodParts
)

const (
	rfieldTag = iota
	rfieldPkg
	rfieldParts
)

const (
	rfuncIn = iota
	rfuncOut
	rfuncFlags
	rfuncShape
	rfuncParts
)

// The flags of a runtime.Refl and of a runtime.ReflFunc. The runtime has
// the same numbers (std/runtime/reflect.vare).
const (
	ReflComparable = 1 << iota // values of the type can be compared with ==
	ReflVector                 // a vector: its kind is the one of an array
	ReflMask                   // a mask: its kind is the one of an array
)

// The flags of a runtime.ReflFunc.
const (
	FuncVariadic = 1 << iota // the last parameter takes any number of values
	FuncCant                 // the function can fail
)

func (l *lowerer) reflType() *Struct {
	return l.runtimeStruct("Refl", []Field{
		{"Pkg", l.StringType}, {"Ident", l.StringType}, {"Flags", Uint8Type}, {"Methods", l.SliceType}, {"Fields", l.SliceType}, {"Func", RawPtr}, {"PtrTo", RawPtr}, {"Any", l.itabPairType()}, {"Slice", RawPtr},
	})
}

// itabPairType is runtime.Itab: the interface type and the type of a pair,
// which an Itab without methods is made of.
func (l *lowerer) itabPairType() *Struct {
	return l.runtimeStruct("Itab", []Field{{"Iface", RawPtr}, {"Typ", RawPtr}})
}

func (l *lowerer) reflMethodType() *Struct {
	return l.runtimeStruct("ReflMethod", []Field{{"Name", l.StringType}, {"Pkg", l.StringType}, {"Typ", RawPtr}, {"Func", RawPtr}, {"Full", RawPtr}, {"Shape", l.UintType}})
}

func (l *lowerer) reflFieldType() *Struct {
	return l.runtimeStruct("ReflField", []Field{{"Tag", l.StringType}, {"Pkg", l.StringType}})
}

func (l *lowerer) reflFuncType() *Struct {
	return l.runtimeStruct("ReflFunc", []Field{{"In", l.SliceType}, {"Out", l.SliceType}, {"Flags", Uint8Type}, {"Shape", l.UintType}})
}

// A reflMethod is a method in the table of a description: the element of
// the table, which gets its function when the program asks for methods by
// their names, and the method itself.
type reflMethod struct {
	elems []Static
	via   *types.Promotion // nil for a method of an interface
	plain *types.Signature // the method without its receiver, for a method of a type that is no interface
	sig   *types.Signature // the same, once the method has a function (keepMethods)
}

// reachRuntime notes what a function of the package runtime that the
// program reaches means for its descriptions: ReflOf reads what reflect
// needs of a type, MethodFunc the function of a method, PtrOf the
// description of the pointer to a type, which a pointer has too.
func (l *lowerer) reachRuntime(d *funcBody) {
	if sig := d.obj.Signature(); sig == nil || sig.Recv() != nil {
		return
	}
	switch d.obj.Name() {
	case "HashValue":
		// Like a map keyed by any, hash/maphash needs the hash function
		// of each concrete comparable type held by an interface.
		l.iface.hashed = true
	case "ReflOf":
		l.shapes, l.reflect = true, true
	case "MethodFunc":
		l.shapes, l.reflect, l.reflectFns = true, true, true
	case "CallFunc":
		l.shapes, l.reflect, l.reflectCalls = true, true, true
	case "PtrOf":
		l.shapes, l.reflect, l.reflectPtr = true, true, true
	case "MethodFull":
		l.shapes, l.reflect, l.reflectFull = true, true, true
	}
}

// reflectStep writes, for every type that has a shape, what reflect reads
// of it and has not been written yet, and reports whether it wrote any.
// The table of methods of a type that is not an interface is written when
// the type is held, which it may become after its shape was written; the
// functions of the methods when the program reaches MethodFunc, which it
// may do after both.
func (l *lowerer) reflectStep() bool {
	if !l.reflect {
		return false
	}
	made := false
	for i := 0; i < len(l.iface.descs); i++ {
		d := l.iface.descs[i]
		if !d.shaped && d.shape == nil {
			continue
		}
		if d.refl == nil {
			l.writeRefl(d)
			made = true
		} else if d.ptr == nil && !d.noPtr && l.canPointTo(d.typ) {
			// The program reached runtime.PtrOf after this Refl was written.
			l.writePtrTo(d, d.refl.Elems)
			made = true
		}
		// reflect.Value.Set, Convert, MapIndex and the rest assign a value to
		// a variable of any interface type that the program has: a type that
		// satisfies it needs the Itab of the pair, which the runtime finds in
		// Type.Itabs (SPEC §21). So every interface type with methods that
		// has a description is a target, as if the program asserted to it.
		if !d.targeted {
			if it, ok := d.typ.Underlying().(*types.Interface); ok && it.NumMethods() > 0 {
				d.targeted = true
				l.addTarget(d.typ)
				made = true
			}
		}
		// The pointer to a type that is held has the methods of the pointer,
		// which PointerTo(t).Implements asks for, and its Itabs, which Set,
		// Convert, Interface and TypeAssert of a value that Addr made need: what
		// AssignableTo says of the pointer, they do. It is held, as a type that
		// the program put into an interface is, when it may have a method (a
		// pointer to a type without a name has none) and the program has a
		// target for an Itab at all.
		if d.held && d.ptr != nil {
			if !d.ptr.wantMethods {
				d.ptr.wantMethods = true
				made = true
			}
			if !d.ptr.held && hasMethods(d.typ) && kindOf(d.typ) != KindPointer && kindOf(d.typ) != KindInterface {
				d.ptr.held = true
				made = true
			}
		}
		if (d.held || d.wantMethods) && !d.methodsDone {
			l.writeMethods(d)
			made = true
		}
		if l.reflectFns && d.methodsDone && !d.kept {
			l.keepMethods(d)
			made = true
		}
		if l.reflectFull && d.methodsDone && !d.full {
			l.writeFull(d)
			made = true
		}
	}
	return made
}

// reflNames returns the import path of the package of the type t and its
// name without it, for a type that has a name; both are empty for any
// other.
func reflNames(t types.Type) (pkg, ident string) {
	switch t := t.(type) {
	case *types.Named:
		name := types.ReflectString(t, packageName)
		ident = name
		if i := strings.IndexByte(name, '.'); i >= 0 {
			ident = name[i+1:]
		}
		if p := t.Obj().Pkg(); p != nil {
			pkg = p.Path()
		}
	case *types.Basic:
		name := types.ReflectString(t, packageName)
		if i := strings.IndexByte(name, '.'); i >= 0 {
			return name[:i], name[i+1:]
		}
		ident = name
	}
	return pkg, ident
}

// writeRefl writes the Refl of the type of d, without its methods.
func (l *lowerer) writeRefl(d *typeDesc) {
	t := d.typ
	rt := l.reflType()
	elems := make([]Static, reflParts)
	pkg, ident := reflNames(t)
	elems[reflPkg] = l.stringStatic(pkg)
	elems[reflIdent] = l.stringStatic(ident)
	flags := 0
	if types.Comparable(t) {
		flags |= ReflComparable
	}
	switch t.Underlying().(type) {
	case *types.Vector:
		flags |= ReflVector
	case *types.Mask:
		flags |= ReflMask
	}
	if flags != 0 {
		elems[reflFlags] = &Const{Typ: Uint8Type, Bits: uint64(flags)}
	}
	l.writePtrTo(d, elems)
	// The Itab that an interface of the type any holds for a value of the
	// type (runtime.AnyOf): reflect makes an interface of a value that it
	// holds, and needs no variable for the Itab.
	elems[reflAny] = &StaticList{Typ: l.itabPairType(), Elems: []Static{nil, &GlobalAddr{Global: d.global}}}
	// The description of the slice that a slice expression of an array or of
	// a dynamic array gives (reflect.Value.Slice), which the program may
	// not have: a program cannot make a type while it runs.
	switch u := t.Underlying().(type) {
	case *types.Array:
		elems[reflSlice] = l.partOf(types.NewSlice(u.Elem()))
	case *types.Dynamic:
		elems[reflSlice] = l.partOf(types.NewSlice(u.Elem()))
	}
	switch u := t.Underlying().(type) {
	case *types.Struct:
		if n := u.NumFields(); n > 0 {
			elems[reflFields] = l.reflFields(d, u)
		}
	case *types.Signature:
		elems[reflFunc] = l.reflFunc(d, u)
	case *types.Interface:
		l.writeInterfaceMethods(d, elems, u)
	}
	g := &Global{Symbol: d.global.Symbol + "_refl", Type: rt, ReadOnly: true}
	d.refl = &StaticList{Typ: rt, Elems: elems}
	g.Init = d.refl
	l.symbols[g.Symbol] = "what reflect reads of a type"
	l.prog.Globals = append(l.prog.Globals, g)
	l.shapeElems(d)
	d.reflAddr = &GlobalAddr{Global: g}
}

// canPointTo reports whether the description of a type has that of the
// pointer to it: when the program reaches runtime.PtrOf (reflect.PointerTo,
// Addr, New and NewAt), which is all that reads it, and the type is no
// pointer, or a pointer to a type that is no pointer: New of a pointer type
// works, as a decoder needs for a field of the type *T, and the chain of
// descriptions ends there. A pointer to a pointer has none. So a program that
// never asks for a pointer to a type pays nothing for it, which is most of
// what a description of a type with many parts cost (finding 6 of the review
// of M40).
func (l *lowerer) canPointTo(t types.Type) bool {
	p, isPointer := t.Underlying().(*types.Pointer)
	if !isPointer {
		return l.reflectPtr
	}
	_, twice := p.Elem().Underlying().(*types.Pointer)
	return !twice && l.reflectPtr
}

// writePtrTo writes the description of the pointer to the type of d into
// elems, the Refl of the type, when the type has one: a program cannot make
// a type while it runs (SPEC §24.6).
func (l *lowerer) writePtrTo(d *typeDesc, elems []Static) {
	if d.ptr != nil || d.noPtr || !l.canPointTo(d.typ) {
		return
	}
	ptr := types.NewPointer(d.typ)
	elems[reflPtrTo] = l.partOf(ptr)
	d.ptr = l.typeDesc(ptr)
}

// shapeReflType is runtime.shapeRefl: a runtime.Shape and, behind it, the
// address of the Refl of the type.
func (l *lowerer) shapeReflType() *Struct {
	return l.runtimeStruct("shapeRefl", []Field{{"Shape", l.shapeType()}, {"Refl", RawPtr}})
}

// finishRefl gives the shape of every type that has a Refl the address of
// it, behind the fields of a runtime.Shape: the shape of a program that
// reaches runtime.ReflOf is a runtime.shapeRefl, and that of any other is
// a runtime.Shape, which has no room for what reflect reads and costs
// nothing for it. It is the end of the descriptions, when it is known which
// the program is.
func (l *lowerer) finishRefl() {
	if !l.reflect {
		return
	}
	l.finishCallShapes()
	st := l.shapeReflType()
	for _, d := range l.iface.descs {
		if d.shape == nil || d.reflAddr == nil {
			continue
		}
		d.shapeGlobal.Type = st
		d.shapeGlobal.Init = &StaticList{Typ: st, Elems: []Static{d.shape, d.reflAddr}}
	}
}

// reflFields writes the table of the tags and the packages of the fields
// of the struct type u, the type of d.
func (l *lowerer) reflFields(d *typeDesc, u *types.Struct) Static {
	ft := l.reflFieldType()
	n := u.NumFields()
	arr := &Array{Len: int64(n), Elem: ft}
	list := &StaticList{Typ: arr}
	for i := 0; i < n; i++ {
		f := u.Field(i)
		elems := make([]Static, rfieldParts)
		if written := u.Tag(i); written != "" {
			if text, err := strconv.Unquote(written); err == nil {
				elems[rfieldTag] = l.stringStatic(text)
			}
		}
		if !f.Exported() && f.Pkg() != nil {
			elems[rfieldPkg] = l.stringStatic(f.Pkg().Path())
		}
		list.Elems = append(list.Elems, &StaticList{Typ: ft, Elems: elems})
	}
	return l.refTable(d, "_rfields", arr, list, n)
}

// reflFunc writes the Func of the function type u, the type of d, and
// returns its address.
func (l *lowerer) reflFunc(d *typeDesc, u *types.Signature) Static {
	ft := l.reflFuncType()
	elems := make([]Static, rfuncParts)
	elems[rfuncIn] = l.typeTable(d, "_in", u.Params())
	elems[rfuncOut] = l.typeTable(d, "_out", u.Results())
	flags := 0
	if u.Variadic() {
		flags |= FuncVariadic
	}
	if u.Cant() {
		flags |= FuncCant
	}
	if flags != 0 {
		elems[rfuncFlags] = &Const{Typ: Uint8Type, Bits: uint64(flags)}
	}
	d.funcElems, d.funcSig = elems, u
	g := &Global{Symbol: d.global.Symbol + "_func", Type: ft, Init: &StaticList{Typ: ft, Elems: elems}, ReadOnly: true}
	l.symbols[g.Symbol] = "the parameters and results of a function type"
	l.prog.Globals = append(l.prog.Globals, g)
	return &GlobalAddr{Global: g}
}

// typeTable writes the descriptions of the types of the variables of
// tuple as a table of addresses, and returns the slice of it, nil for none.
// The types are parts that a held function type hands on: reflect.Value.Call
// makes values of them while the program runs, and a package that does so
// (testing/quick makes the arguments of a function that it is given) asks
// whether they satisfy an interface, so they are held with the function type
// and get their Itabs (shapeStep).
func (l *lowerer) typeTable(d *typeDesc, suffix string, tuple *types.Tuple) Static {
	n := tuple.Len()
	if n == 0 {
		return nil
	}
	arr := &Array{Len: int64(n), Elem: RawPtr}
	list := &StaticList{Typ: arr}
	for i := 0; i < n; i++ {
		list.Elems = append(list.Elems, l.openPartOf(d, tuple.At(i).Type()))
	}
	return l.refTable(d, suffix, arr, list, n)
}

// refTable stores a table as a global with the name of d and the suffix,
// and returns the slice of its n elements.
func (l *lowerer) refTable(d *typeDesc, suffix string, arr *Array, list *StaticList, n int) Static {
	table := &Global{Symbol: d.global.Symbol + suffix, Type: arr, Init: list, ReadOnly: true}
	l.symbols[table.Symbol] = "what reflect reads of a type"
	l.prog.Globals = append(l.prog.Globals, table)
	count := l.intConst(int64(n))
	return &StaticList{Typ: l.SliceType, Elems: []Static{&GlobalAddr{Global: table}, count, count}}
}

// writeInterfaceMethods writes the table of the methods of the interface
// type u, the type of d, which has all of them in the order of an Itab.
func (l *lowerer) writeInterfaceMethods(d *typeDesc, elems []Static, u *types.Interface) {
	n := u.NumMethods()
	if n > 0 {
		var table []*reflMethod
		for i := 0; i < n; i++ {
			m := u.Method(i)
			e := make([]Static, methodParts)
			e[methodName] = l.stringStatic(m.Name())
			if !m.Exported() && m.Pkg() != nil {
				e[methodPkg] = l.stringStatic(m.Pkg().Path())
			}
			if sig := m.Signature(); sig != nil {
				e[methodTyp] = l.methodTypeOf(sig)
			}
			table = append(table, &reflMethod{elems: e})
		}
		elems[reflMethods] = l.methodTable(d, table)
	}
	d.methodsDone = true
}

// writeMethods writes the table of the methods of the type of d, which
// is held, or is the pointer to a type that is: the methods of its method
// set, the exported ones first. The ones that are not exported have the
// package of their name and never a function: reflect asks for them to
// find out whether the type implements an interface that has one (step
// 40.2), and nobody calls them.
func (l *lowerer) writeMethods(d *typeDesc) {
	d.methodsDone = true
	var table []*reflMethod
	for _, p := range types.MethodSet(d.typ) {
		e := make([]Static, methodParts)
		e[methodName] = l.stringStatic(p.Method.Name())
		var call *types.Promotion
		if p.Method.Exported() {
			call = p
		} else if pkg := p.Method.Pkg(); pkg != nil {
			e[methodPkg] = l.stringStatic(pkg.Path())
		}
		plain := p.Method.Signature().WithoutReceiver()
		if call == nil {
			// Implements asks for it, and has the type with the receiver
			// for the others (writeFull).
			e[methodTyp] = l.methodTypeOf(plain)
		}
		table = append(table, &reflMethod{elems: e, via: call, plain: plain})
	}
	if len(table) > 0 {
		d.refl.Elems[reflMethods] = l.methodTable(d, table)
	}
}

// methodTable writes the table of the methods and returns the slice of it.
func (l *lowerer) methodTable(d *typeDesc, table []*reflMethod) Static {
	mt := l.reflMethodType()
	arr := &Array{Len: int64(len(table)), Elem: mt}
	list := &StaticList{Typ: arr}
	for _, m := range table {
		list.Elems = append(list.Elems, &StaticList{Typ: mt, Elems: m.elems})
	}
	d.methods = table
	return l.refTable(d, "_methods", arr, list, len(table))
}

// keepMethods gives the methods of the type of d their functions, which
// are those of an Itab (SPEC §21): they are a part of the program from
// here on, and so is what they reach.
func (l *lowerer) keepMethods(d *typeDesc) {
	d.kept = true
	for _, m := range d.methods {
		if m.via == nil {
			continue
		}
		if w := l.wrapperFor(d.typ, m.via.Method); w != nil {
			m.elems[methodFunc] = &FuncAddr{Fn: w}
			// The type of the method as a value that has it is called:
			// the parameters behind the receiver (reflect.Value.Method).
			m.sig = m.plain
			l.link(l.funcLink(m.sig), w)
			m.elems[methodTyp] = l.methodTypeOf(m.sig)
		}
	}
}

// methodTypeOf returns the address of the description of the type t, which
// is the type of a method: with a shape and a Refl, as a part of a type has,
// and with no description of the pointer to it, unless the program has the
// type for another reason. No variable has the type of a method, so a
// program that asks for the pointer to it (reflect.New and PointerTo of
// Method.Type) is a panic, as for a pointer to a pointer; and a type with
// 9 methods costs 9 descriptions, not 18 (finding 6 of the review of M40).
func (l *lowerer) methodTypeOf(t types.Type) Static {
	d, made := l.findDesc(t)
	if made {
		d.noPtr = true
	}
	d.part = true
	return &GlobalAddr{Global: d.global}
}

// writeFull gives the methods of the type of d that a program can call
// their types with the receiver as the first parameter, which Go's
// Method.Type and Method.Func have: for a program that reaches
// runtime.MethodFull, which reflect.Type.Method and MethodByName do. One that
// does not, and only counts the methods, reads their names, or asks whether
// the type implements an interface, has none of them.
func (l *lowerer) writeFull(d *typeDesc) {
	d.full = true
	for _, m := range d.methods {
		if m.via != nil && m.plain != nil {
			m.elems[methodFull] = l.methodTypeOf(m.plain.WithReceiver(d.typ))
		}
	}
}
