package lower

import (
	"strconv"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/types"
)

// Embedded fields and the methods that they promote (SPEC §24.3). The
// checker found the path of embedded fields that leads from "x" to the type
// that has the method of "x.m"; here the path is followed, a call of a
// promoted method is the call of the inner method with the inner field as its
// receiver, and for an interface a small function (a wrapper) finds the field
// and calls on. The wrapper is no step of a route: it has no step of its own,
// so an error that comes through it has the route of the inner method.

// structPlace returns the place of the struct that the expression x, of the
// type typ, is or points to, and the type of that struct.
func (l *lowerer) structPlace(x ast.Expr, typ types.Type) (Place, types.Type) {
	if p, ok := typ.Underlying().(*types.Pointer); ok && isStructType(p.Elem()) {
		return &Deref{Ptr: l.follow(l.expr(x))}, p.Elem()
	}
	return l.place(x), typ
}

// followPath follows the path of embedded fields from the place cur of a
// struct of the type typ, and returns the place of the last field and its
// type. A pointer that an embedded field holds is followed with a load and a
// dereference, except at the end of the path: the last field is the place of
// the field itself, a pointer or not.
func (l *lowerer) followPath(cur Place, typ types.Type, path []int) (Place, types.Type) {
	for n, index := range path {
		st := typ.Underlying().(*types.Struct)
		cur = &FieldOf{X: cur, Index: index}
		typ = st.Field(index).Type()
		if n < len(path)-1 {
			if p, ok := typ.(*types.Pointer); ok {
				cur = &Deref{Ptr: l.follow(&Load{X: cur})}
				typ = p.Elem()
			}
		}
	}
	return cur, typ
}

// holder returns the place of the embedded field that has the method of the
// selection s, which "sel" names, and its type: T or *T.
func (l *lowerer) holder(sel *ast.SelectorExpr, s *types.Selection) (Place, types.Type) {
	cur, typ := l.structPlace(sel.X, s.Recv())
	return l.followPath(cur, typ, s.Path())
}

// holderValue returns the value that has the method of the selection s of an
// interface: the expression before the period, or the embedded field of an
// interface type that has it.
func (l *lowerer) holderValue(sel *ast.SelectorExpr, s *types.Selection) Expr {
	if len(s.Path()) == 0 {
		return l.expr(sel.X)
	}
	p, _ := l.holder(sel, s)
	return &Load{X: p}
}

// holderReceiver returns the receiver that the method m is given, for the
// place p of an embedded field of the type typ (SPEC §6: as in Go): a method
// with a pointer receiver gets the pointer that the field is, or the address
// of the field; a method with a value receiver gets what a pointer field
// points to, or the field.
func (l *lowerer) holderReceiver(p Place, typ types.Type, m *types.Func) Expr {
	_, wantsPointer := m.Signature().Recv().Type().(*types.Pointer)
	_, isPointer := typ.(*types.Pointer)
	switch {
	case wantsPointer && isPointer:
		return &Load{X: p}
	case wantsPointer:
		return &AddrOf{X: p}
	case isPointer:
		return &Load{X: &Deref{Ptr: l.follow(&Load{X: p})}}
	}
	return &Load{X: p}
}

// promotedWrapper returns the function that an Itab holds for the method that
// the type t has through the embedded fields of the promotion p, and which
// stands for the method want of an interface. Like the function for a method
// of the type itself (wrapper) it takes the data pointer of the interface as
// its receiver and has the shape of the method of the interface: where that
// one can fail and the method cannot, it writes its results through pointers
// and returns a nil error (SPEC §21). The data pointer points to the struct,
// whether the interface holds the struct or a pointer to it: the function
// follows the path of fields to the one that has the method and calls it,
// or, when that is an interface, calls the method that its value has.
func (l *lowerer) promotedWrapper(p *types.Promotion, want *types.Func, t types.Type) *Func {
	m := p.Method
	outer := t
	if ptr, ok := t.Underlying().(*types.Pointer); ok {
		outer = ptr.Elem()
	}
	nilError := want.Signature().Cant() && !m.Signature().Cant()
	key := wrapperKey{method: m, nilError: nilError, outer: outer, path: pathKey(p.Path)}
	if w, ok := l.iface.wrappers[key]; ok {
		return w
	}
	it, held := p.Holder.Underlying().(*types.Interface)

	// The shape of the method that is called: its parameters after the
	// receiver, and what it returns.
	var rest []Type
	var result Type
	var fn *Func
	pos := m.Pos()
	name := m.Name()
	if held {
		params, res := l.valueParams(m.Signature())
		rest, result = paramTypes(params[2:]), res
	} else {
		fn = l.funcOf(m)
		if fn == nil || len(fn.Params) < 2 {
			return nil
		}
		rest, result, pos, name = paramTypes(fn.Params[2:]), fn.Result, fn.Pos, fn.Name
	}
	suffix := "_promoted"
	if nilError {
		suffix = "_promoted_cant"
	}
	w := &Func{
		Symbol:  l.unique(l.ifaceSymbolOf(outer, m)+suffix, "the function for "+name+" of "+types.TypeString(outer, packageName)+" in an Itab"),
		Name:    name,
		Result:  result,
		HasBody: true,
		Pos:     pos,
		Stub:    true,
	}
	l.iface.wrappers[key] = w
	w.Params = []*Local{{Name: "ctx", Type: l.ContextPtr}, {Name: "data", Type: RawPtr}}
	for i, typ := range rest {
		w.Params = append(w.Params, &Local{Name: "a" + strconv.Itoa(i), Type: typ})
	}
	var out *Local
	if nilError {
		// A cant function returns its error and writes every result
		// through a pointer (resultShape). A method that cannot fail does
		// the latter already, unless it returns its one result.
		w.Result = ErrorType
		if result != nil {
			out = &Local{Name: "r0", Type: &Ptr{Elem: result}}
			w.Params = append(w.Params, out)
		}
	}
	l.bySymbol[w.Symbol] = w
	l.prog.Funcs = append(l.prog.Funcs, w)

	l.deferred = append(l.deferred, func() {
		l.startFunc(w, nil)
		defer func() { l.fn = nil }()
		for _, param := range w.Params {
			l.names[param.Name] = true
		}
		l.pos = pos
		load := func(param *Local) Expr { return &Load{X: &LocalRef{Local: param}} }
		base := &Deref{Ptr: &Convert{To: &Ptr{Elem: l.typ(outer)}, X: l.follow(load(w.Params[1])), Why: WhyInterface}}
		field, typ := l.followPath(base, outer, p.Path)
		var callee Expr
		l.through = ""
		args := []Expr{load(w.Params[0])}
		if held {
			c, data := l.interfaceCallee(&Load{X: field}, it, m, m.Signature())
			callee = c
			args = append(args, data)
		} else {
			callee = &FuncAddr{Fn: fn}
			args = append(args, l.holderReceiver(field, typ, m))
		}
		for _, param := range w.Params[2:] {
			if param == out {
				continue
			}
			args = append(args, load(param))
		}
		call := &CallStmt{At: pos, Fn: callee, Args: args, Through: l.through}
		ret := &Return{At: pos}
		var got *Local
		if result != nil {
			got = l.newLocal("result", result)
			got.Temp = true
			call.Dst = &LocalRef{Local: got}
			ret.Value = &Load{X: call.Dst}
		}
		l.emit(call)
		if nilError {
			ret.Value = zero(ErrorType)
			if got != nil {
				l.emit(&Assign{At: pos, Dst: &Deref{Ptr: load(out)}, Src: &Load{X: &LocalRef{Local: got}}})
			}
		}
		l.emit(ret)
	})
	return w
}

// pathKey writes a path of fields as text, for the key of a function.
func pathKey(path []int) string {
	var s string
	for _, i := range path {
		s += "." + strconv.Itoa(i)
	}
	return s
}

// ifaceSymbolOf returns the start of the symbol of a function that the
// lowering writes for the method m of the struct type t: <package>_<Type>_
// <method> for a type with a name.
func (l *lowerer) ifaceSymbolOf(t types.Type, m *types.Func) string {
	if named, ok := t.(*types.Named); ok && named.Obj().Pkg() != nil {
		return symbolPrefix(named.Obj().Pkg().Path()) + "_" + named.Obj().Name() + "_" + m.Name()
	}
	return l.prefix + "_struct_" + m.Name()
}

// promotedExpr returns the function of "T.m" for a method m that an embedded
// field of T has: a function whose first parameter is the receiver, a T or a
// pointer to one, which finds the field and calls the method (SPEC §6).
func (l *lowerer) promotedExpr(sel *ast.SelectorExpr, s *types.Selection, sig *types.Signature) Expr {
	m := s.Method()
	typeName := types.TypeString(s.Recv(), packageName)
	_, byPointer := s.Recv().Underlying().(*types.Pointer)
	// The key holds the type itself, not its name: two types print the same
	// when they are local types of one name in two functions, or types of one
	// name in two packages whose names are the same, and their fields lie
	// elsewhere.
	key := adapterKey{kind: adaptExprPromoted, m: m, deref: byPointer, recv: baseOf(s.Recv()), via: pathKey(s.Path())}
	w := l.adapter(key, l.ifaceSymbolOf(baseOf(s.Recv()), m)+"_expr", typeName+"."+m.Name(), m.Pos(), sig,
		func(ctx, _ Expr, params []Expr) (Expr, []Expr) {
			var cur Place
			typ := s.Recv()
			if byPointer {
				cur = &Deref{Ptr: l.follow(params[0])}
				typ = baseOf(typ)
			} else {
				cur = l.asPlace(params[0])
			}
			field, ftyp := l.followPath(cur, typ, s.Path())
			if it, ok := s.Holder().Underlying().(*types.Interface); ok {
				callee, data := l.interfaceCallee(&Load{X: field}, it, m, m.Signature())
				return callee, append([]Expr{ctx, data}, params[1:]...)
			}
			fn := l.funcOf(m)
			if fn == nil {
				l.bug(sel.Pos(), sel)
				return &FuncAddr{Fn: fn}, params
			}
			return &FuncAddr{Fn: fn}, append([]Expr{ctx, l.holderReceiver(field, ftyp, m)}, params[1:]...)
		})
	return l.funcValue(w, nil, sig)
}

// baseOf returns the type that t points to, or t itself.
func baseOf(t types.Type) types.Type {
	if p, ok := t.Underlying().(*types.Pointer); ok {
		return p.Elem()
	}
	return t
}
