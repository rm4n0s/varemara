package lower

import (
	"strconv"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/cpu"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/types"
)

// Function values (SPEC §5.2, §21). A function value is two words: code,
// the address of a function that is called as code(ctx, env, args...),
// and env, which is nil or points to what the function uses of the place
// that made the value:
//
//   - a named function as a value has a small function that drops env
//     and calls it; env is nil;
//   - a function literal is a function of its own, <Outer>_func<n>. When
//     it uses variables of the functions around it, env points to a
//     hidden struct with a pointer to each of them: the variables stay
//     where they are, and the value is valid while they are;
//   - a method value "x.m" has a hidden variable with the receiver, and
//     env points to a struct with its address.
//
// The first word of what env points to is the address of a constant list
// of the sizes and alignments of the variables behind the next words,
// which is all that clone needs to copy them.
//
// Where the struct of a literal lives decides how long its values are
// valid. The variables that a literal uses may belong to several of the
// functions around it; the one that is innermost, whose variables end
// first, is the home of the literal, and the struct is a hidden variable
// of the home: it is filled when the home starts, and it is there as long
// as every variable that the literal uses. A literal whose home is not
// the function that it stands in gets the address of its struct from that
// function, which has it in its own struct, after its variables.

// A litFunc is what the lowering knows about a function literal.
type litFunc struct {
	name     litName
	cpu      cpu.Features   // what the function that it is written in may use (Func.CPU)
	fn       *Func          // the function of the literal, made when its value is first needed
	captures []*types.Var   // the variables of the functions around it that the literal uses
	home     ast.Node       // the function that the struct of the literal is a variable of: an *ast.FuncDecl or an *ast.FuncLit; nil without captures
	carried  []*ast.FuncLit // the literals inside this one whose home is around this one: the struct of this literal has the addresses of theirs
	env      *Struct        // what env points to, or nil when the literal uses no variable around it
	desc     *Global        // the list of sizes and alignments
}

// A litName is the name of a function literal: its symbol and the name
// for people, "Outer.func1" (SPEC §8.1).
type litName struct {
	symbol, name string
}

// An adapterKey names a function that the lowering writes around a
// function or a method, so that it can be called as a function value.
type adapterKey struct {
	kind  int
	m     *types.Func
	iface *Global    // the description of the interface type, for a method of an interface
	deref bool       // "(*T).m" for a method with a value receiver
	recv  types.Type // "T.m" for a method that an embedded field has: the struct type T, never a pointer to it
	via   string     // and the path of embedded fields to the field
}

// The kinds of adapters.
const (
	adaptFunc         = iota // a named function as a value
	adaptBound               // "x.m": the receiver is behind env
	adaptBoundIface          // "x.m" for a value x of an interface type
	adaptExpr                // "T.m": the receiver is the first argument
	adaptExprIface           // "I.m" for an interface type I
	adaptExprPromoted        // "T.m" for a method that a type embedded in T has
)

// planLits looks at the function literals inside node, a declaration of
// a function or of variables of a package, before anything of it is
// lowered. It gives every literal its name, <symbol>_func<n> and
// "<name>.func<n>", numbered from 1 in the order of the source with the
// literals inside other literals included (SPEC §5), and finds its home
// and the literals that carry the address of its struct. root is the
// declaration of the function, or nil for the variables of a package.
func (l *lowerer) planLits(node ast.Node, root *ast.FuncDecl, symbol, name string, n *int) {
	var stack []ast.Node // the functions around the node being visited, outermost first
	if root != nil {
		stack = append(stack, root)
	}
	var visit func(x ast.Node) bool
	visit = func(x ast.Node) bool {
		lit, ok := x.(*ast.FuncLit)
		if !ok {
			return true
		}
		*n++
		number := strconv.Itoa(*n)
		lf := &litFunc{
			name:     litName{symbol + "_func" + number, name + ".func" + number},
			captures: l.info.Captures[lit],
			cpu:      types.CPUFeatures(root),
		}
		l.lits[lit] = lf

		// The home: the innermost function around the literal that
		// declares one of its variables.
		at := -1
		for _, v := range lf.captures {
			for i := len(stack) - 1; i > at; i-- {
				if stack[i].Pos() <= v.Pos() && v.Pos() < stack[i].End() {
					at = i
					break
				}
			}
		}
		if at >= 0 {
			lf.home = stack[at]
			l.homed[lf.home] = append(l.homed[lf.home], lit)
			// The literals between the home and this one pass the
			// address of its struct on.
			for _, between := range stack[at+1:] {
				if carrier, ok := between.(*ast.FuncLit); ok {
					l.lits[carrier].carried = append(l.lits[carrier].carried, lit)
				}
			}
		}

		stack = append(stack, lit)
		ast.Inspect(lit.Type, visit)
		ast.Inspect(lit.Body, visit)
		stack = stack[:len(stack)-1]
		return false
	}
	ast.Inspect(node, visit)
}

// litEnv makes the struct that the env of the literal points to, and the
// constant list of sizes, at the first call: the address of the list, a
// pointer to each variable, and the address of the struct of each literal
// that this one carries.
func (l *lowerer) litEnv(lf *litFunc) {
	if lf.env != nil || len(lf.captures) == 0 {
		return
	}
	var kinds []types.Type
	for _, v := range lf.captures {
		kinds = append(kinds, v.Type())
	}
	lf.env, lf.desc = l.envType(lf.name.symbol, "the function literal "+lf.name.name, kinds, len(lf.carried))
}

// homeEnvs makes the structs of the literals whose home is the function
// being lowered, whose declaration or literal is node, and fills them.
// The function has its parameters by now, and a literal has the pointers
// of its own struct.
func (l *lowerer) homeEnvs(node ast.Node) {
	lits := l.homed[node]
	for _, lit := range lits {
		lf := l.lits[lit]
		l.litEnv(lf)
		l.envLocal[lit] = &LocalRef{Local: l.newLocal("env", lf.env)}
	}
	for _, lit := range lits {
		lf := l.lits[lit]
		place := l.envLocal[lit]
		l.assign(&FieldOf{X: place, Index: 0}, &Convert{To: RawPtr, X: &AddrOf{X: &GlobalRef{Global: lf.desc}}})
		for i, v := range lf.captures {
			l.assign(&FieldOf{X: place, Index: 1 + i}, &AddrOf{X: l.varPlace(v)})
		}
		for i, inner := range lf.carried {
			l.assign(&FieldOf{X: place, Index: 1 + len(lf.captures) + i}, l.envAddr(inner))
		}
	}
}

// envAddr returns the address of the struct of the literal lit in the
// function being lowered: of the variable when the function is the home
// of the literal, and the address that the function carries otherwise.
func (l *lowerer) envAddr(lit *ast.FuncLit) Expr {
	if place, ok := l.envLocal[lit]; ok {
		return &Convert{To: RawPtr, X: &AddrOf{X: place}}
	}
	if p, ok := l.envPtr[lit]; ok {
		return &Load{X: &LocalRef{Local: p}}
	}
	l.bug(lit.Pos(), lit)
	return zero(RawPtr)
}

// symbol returns the symbol base for something that the lowering writes,
// when nothing of the program has it, in C neither (namesInC), and base with a number
// otherwise.
func (l *lowerer) symbol(base, what string) string {
	if _, taken := l.symbols[base]; !taken && !l.namesInC[base] {
		l.symbols[base] = what
		return base
	}
	return l.unique(base, what)
}

// run runs what was put off until no function is being lowered: the
// bodies of function literals and the functions that the lowering writes
// itself. They may put off more.
func (l *lowerer) run() {
	for len(l.deferred) > 0 {
		f := l.deferred[0]
		l.deferred = l.deferred[1:]
		f()
	}
}

// valueParams returns the parameters of a function that is called as a
// function value of the type sig: the context, env, the parameters, and a
// pointer for each result when there are several (SPEC §21). The second
// value is the result, or nil.
func (l *lowerer) valueParams(sig *types.Signature) ([]*Local, Type) {
	params := []*Local{{Name: "ctx", Type: l.ContextPtr}, {Name: "env", Type: RawPtr}}
	for i := 0; i < sig.Params().Len(); i++ {
		params = append(params, &Local{Name: "a" + strconv.Itoa(i), Type: l.typ(sig.Params().At(i).Type())})
	}
	result, through := l.resultShape(sig)
	for i, t := range through {
		params = append(params, &Local{Name: "result" + strconv.Itoa(i), Type: &Ptr{Elem: t}})
	}
	return params, result
}

// valueType returns the type of the code of a function value of the type
// sig.
func (l *lowerer) valueType(sig *types.Signature) *FuncPtr {
	params, result := l.valueParams(sig)
	return &FuncPtr{Params: paramTypes(params), Result: result}
}

// funcValue returns the function value of the code fn and env, which is
// nil for a function that uses nothing of the place that makes the value. sig
// is the type of the value.
func (l *lowerer) funcValue(fn *Func, env Expr, sig *types.Signature) Expr {
	l.link(l.funcLink(sig), fn)
	value := l.newLocal("t", l.FuncValueType)
	vp := &LocalRef{Local: value}
	l.assign(&FieldOf{X: vp, Index: 0}, &Convert{To: RawPtr, X: &FuncAddr{Fn: fn}})
	if env == nil {
		env = zero(RawPtr)
	}
	l.assign(&FieldOf{X: vp, Index: 1}, env)
	value.Temp = true
	return &Load{X: vp}
}

// adapter returns the function with the key, written at the first call:
// it has the parameters of a function value of the type sig, and its body
// calls what build returns. build gets the context, env and the
// parameters, and returns the function to call with its arguments; the
// pointers for several results are passed on after them. The body is
// written when no function is being lowered.
func (l *lowerer) adapter(key adapterKey, symbol, name string, pos source.Pos, sig *types.Signature,
	build func(ctx, env Expr, params []Expr) (Expr, []Expr)) *Func {
	if w, ok := l.adapters[key]; ok {
		return w
	}
	w := &Func{Symbol: l.symbol(symbol, "the function for "+name+" as a value"), Name: name, HasBody: true, Pos: pos, Stub: true}
	w.Params, w.Result = l.valueParams(sig)
	l.adapters[key] = w
	l.bySymbol[w.Symbol] = w
	l.prog.Funcs = append(l.prog.Funcs, w)

	nparams := sig.Params().Len()
	l.deferred = append(l.deferred, func() {
		l.startFunc(w, nil)
		for _, p := range w.Params {
			l.names[p.Name] = true
		}
		l.pos = pos
		load := func(p *Local) Expr { return &Load{X: &LocalRef{Local: p}} }
		var params []Expr
		for _, p := range w.Params[2 : 2+nparams] {
			params = append(params, load(p))
		}
		l.through = ""
		callee, args := build(load(w.Params[0]), load(w.Params[1]), params)
		for _, p := range w.Params[2+nparams:] {
			args = append(args, load(p))
		}
		call := &CallStmt{At: pos, Fn: callee, Args: args, Through: l.through}
		ret := &Return{At: pos}
		if w.Result != nil {
			result := l.newLocal("result", w.Result)
			result.Temp = true
			call.Dst = &LocalRef{Local: result}
			ret.Value = &Load{X: call.Dst}
		}
		l.emit(call)
		l.emit(ret)
		l.fn = nil
	})
	return w
}

// namedFunc returns the value of the named function obj: the function
// that drops env and calls it, and a nil env.
func (l *lowerer) namedFunc(obj *types.Func) Expr {
	fn := l.funcOf(obj)
	if fn == nil {
		return zero(l.FuncValueType)
	}
	w := l.adapter(adapterKey{kind: adaptFunc, m: obj}, fn.Symbol+"_value", fn.Name, fn.Pos, obj.Signature(),
		func(ctx, _ Expr, params []Expr) (Expr, []Expr) {
			if fn.Extern != "" {
				return &FuncAddr{Fn: fn}, params // a function of C gets no context
			}
			return &FuncAddr{Fn: fn}, append([]Expr{ctx}, params...)
		})
	return l.funcValue(w, nil, obj.Signature())
}

// envOf makes what the env of a function value points to: a hidden
// struct of the function being lowered (or of the package, outside a
// function) with the address of the list desc and the addresses of the
// places. It returns the address of the struct.
func (l *lowerer) envOf(env *Struct, desc *Global, places []Place) Expr {
	hidden := l.hiddenPlace(env)
	l.assign(&FieldOf{X: hidden, Index: 0}, &Convert{To: RawPtr, X: &AddrOf{X: &GlobalRef{Global: desc}}})
	for i, p := range places {
		l.assign(&FieldOf{X: hidden, Index: i + 1}, &AddrOf{X: p})
	}
	return &Convert{To: RawPtr, X: &AddrOf{X: hidden}}
}

// envType returns the struct that the env of a function value points to,
// for variables of the types given and carried addresses, and the
// constant list that clone reads: the number of variables, the size and
// the alignment of each, and the number of addresses after them (SPEC
// §21).
func (l *lowerer) envType(symbol, what string, vars []types.Type, carried int) (*Struct, *Global) {
	st := &Struct{Name: l.symbol(symbol+"_env", "what "+what+" uses of the place that made it")}
	st.Fields = []Field{{"vars", RawPtr}}
	arr := &Array{Len: int64(2 + 2*len(vars)), Elem: l.UintType}
	list := &StaticList{Typ: arr, Elems: []Static{&Const{Typ: l.UintType, Bits: uint64(len(vars))}}}
	for i, t := range vars {
		st.Fields = append(st.Fields, Field{"p" + strconv.Itoa(i), &Ptr{Elem: l.typ(t)}})
		list.Elems = append(list.Elems,
			&Const{Typ: l.UintType, Bits: uint64(l.Sizeof(t))},
			&Const{Typ: l.UintType, Bits: uint64(l.Alignof(t))})
	}
	for i := 0; i < carried; i++ {
		st.Fields = append(st.Fields, Field{"e" + strconv.Itoa(i), RawPtr})
	}
	list.Elems = append(list.Elems, &Const{Typ: l.UintType, Bits: uint64(carried)})
	l.prog.Types = append(l.prog.Types, st)
	desc := &Global{Symbol: l.symbol(symbol+"_vars", "the sizes of what "+what+" uses"), Type: arr, Init: list, ReadOnly: true}
	l.prog.Globals = append(l.prog.Globals, desc)
	return st, desc
}

// envPointer returns the pointer with the index i of the env struct st,
// in a function whose env parameter is env.
func envPointer(env Expr, st *Struct, i int) Expr {
	return &Load{X: &FieldOf{X: &Deref{Ptr: &Convert{To: &Ptr{Elem: st}, X: env, Why: WhyFunction}}, Index: i + 1}}
}

// envField returns the place that this pointer points to.
func envField(env Expr, st *Struct, i int) Place {
	return &Deref{Ptr: envPointer(env, st, i)}
}

// funcLit lowers a function literal to its value. The function of the
// literal is declared at the first visit and its body is lowered when
// the function around it is finished. A literal that uses variables of
// the functions around it has their addresses in its struct, which env
// points to.
func (l *lowerer) funcLit(e *ast.FuncLit) Expr {
	sig, _ := l.typeOf(e).(*types.Signature)
	if sig == nil {
		l.bug(e.Pos(), e)
		return zero(l.FuncValueType)
	}
	lf := l.lits[e]
	if lf == nil {
		// A literal outside every function and every variable of a
		// package: in the default value of a method of an interface.
		// It sees the names of the package only.
		l.loose++
		number := strconv.Itoa(l.loose)
		lf = &litFunc{name: litName{l.prefix + "_func" + number, l.path + ".func" + number}}
		l.lits[e] = lf
	}
	if lf.fn == nil {
		fn := &Func{Symbol: l.symbol(lf.name.symbol, "the function literal "+lf.name.name), Name: lf.name.name, HasBody: true, CPU: lf.cpu, Pos: e.Pos()}
		fn.Params, fn.Result = l.valueParams(sig)
		for i := 0; i < sig.Params().Len(); i++ {
			fn.Params[2+i].Name = sig.Params().At(i).Name()
		}
		if l.opts.Links {
			fn.Outer = l.fn
		}
		lf.fn = fn
		l.litEnv(lf)
		l.bySymbol[fn.Symbol] = fn
		l.prog.Funcs = append(l.prog.Funcs, fn)

		info, path, prefix := l.info, l.path, l.prefix
		l.deferred = append(l.deferred, func() {
			savedInfo, savedPath, savedPrefix := l.info, l.path, l.prefix
			l.info, l.path, l.prefix = info, path, prefix
			l.startFunc(fn, sig)
			l.names["env"] = true
			l.pos = e.Pos()
			l.declareParams(sig, 2)
			l.pushFrame()
			l.ownContext(e.Body)
			env := &Load{X: &LocalRef{Local: fn.Params[1]}}
			for i, v := range lf.captures {
				// The address of the variable is read once.
				p := l.newLocal(orName(v.Name(), "v"), &Ptr{Elem: l.typ(v.Type())})
				p.Temp = true
				l.assign(&LocalRef{Local: p}, envPointer(env, lf.env, i))
				l.captured[v] = p
			}
			for i, inner := range lf.carried {
				p := l.newLocal("env", RawPtr)
				p.Temp = true
				l.assign(&LocalRef{Local: p}, envPointer(env, lf.env, len(lf.captures)+i))
				l.envPtr[inner] = p
			}
			l.homeEnvs(e)
			l.scoped(e.Body.List)
			l.finishFunc(e.Body)
			l.fn = nil
			l.info, l.path, l.prefix = savedInfo, savedPath, savedPrefix
		})
	}
	if lf.env == nil {
		return l.funcValue(lf.fn, nil, sig)
	}
	return l.funcValue(lf.fn, l.envAddr(e), sig)
}

// methodValue lowers "x.m" that is not called (SPEC §5.2): the receiver
// is worked out now and kept in a hidden variable, and the value calls
// the method with it. The value is valid while that variable is, like a
// closure. For a value x of an interface type the method comes from the
// Itab, when the value is called; an x that holds nothing is a panic now.
func (l *lowerer) methodValue(sel *ast.SelectorExpr, s *types.Selection) Expr {
	m := s.Method()
	sig, _ := l.typeOf(sel).(*types.Signature)
	if sig == nil {
		l.bug(sel.Pos(), sel)
		return zero(l.FuncValueType)
	}

	if it, ok := s.Holder().Underlying().(*types.Interface); ok {
		x := l.asPlace(l.holderValue(sel, s))
		l.emit(&If{
			At:   l.pos,
			Cond: &Binary{Op: Eq, X: &Load{X: &FieldOf{X: x, Index: 0}}, Y: zero(RawPtr)},
			Then: []Stmt{&Panic{At: l.pos, Kind: NilInterface}},
		})
		hidden := l.hiddenPlace(l.InterfaceType)
		l.assign(hidden, &Load{X: x})
		key := adapterKey{kind: adaptBoundIface, m: m, iface: l.typeDesc(s.Holder()).global}
		symbol := l.ifaceSymbol(s.Holder(), m) + "_bound"
		st, desc := l.boundEnv(key, symbol, m.Name(), s.Holder())
		w := l.adapter(key, symbol, types.TypeString(s.Holder(), packageName)+"."+m.Name(), m.Pos(), sig,
			func(ctx, env Expr, params []Expr) (Expr, []Expr) {
				callee, data := l.interfaceCallee(&Load{X: envField(env, st, 0)}, it, m, m.Signature())
				return callee, append([]Expr{ctx, data}, params...)
			})
		return l.funcValue(w, l.envOf(st, desc, []Place{hidden}), sig)
	}

	fn := l.funcOf(m)
	if fn == nil || len(fn.Params) < 2 {
		l.bug(sel.Pos(), sel)
		return zero(l.FuncValueType)
	}
	recv := l.receiver(sel, s)
	hidden := l.hiddenPlace(fn.Params[1].Type)
	l.assign(hidden, recv)
	key := adapterKey{kind: adaptBound, m: m}
	st, desc := l.boundEnv(key, fn.Symbol+"_bound", fn.Name, m.Signature().Recv().Type())
	w := l.adapter(key, fn.Symbol+"_bound", fn.Name, fn.Pos, sig,
		func(ctx, env Expr, params []Expr) (Expr, []Expr) {
			return &FuncAddr{Fn: fn}, append([]Expr{ctx, &Load{X: envField(env, st, 0)}}, params...)
		})
	return l.funcValue(w, l.envOf(st, desc, []Place{hidden}), sig)
}

// ifaceSymbol returns the start of the symbol of a function that the
// lowering writes for the method m of the interface type t:
// <package>_<Type>_<method> for a type with a name.
func (l *lowerer) ifaceSymbol(t types.Type, m *types.Func) string {
	if named, ok := t.(*types.Named); ok && named.Obj().Pkg() != nil {
		return symbolPrefix(named.Obj().Pkg().Path()) + "_" + named.Obj().Name() + "_" + m.Name()
	}
	return l.prefix + "_interface_" + m.Name()
}

// boundEnv returns the env struct of the method values with the key,
// which hold a receiver of the type recv, and the list of its size.
func (l *lowerer) boundEnv(key adapterKey, symbol, what string, recv types.Type) (*Struct, *Global) {
	if b, ok := l.bound[key]; ok {
		return b.env, b.desc
	}
	st, desc := l.envType(symbol, "the method value "+what, []types.Type{recv}, 0)
	l.bound[key] = &litFunc{env: st, desc: desc}
	return st, desc
}

// methodExpr lowers "T.m" (SPEC §6): a function whose first parameter is
// the receiver. For an interface type the method comes from the Itab of
// that first argument.
func (l *lowerer) methodExpr(sel *ast.SelectorExpr, s *types.Selection) Expr {
	m := s.Method()
	sig, _ := l.typeOf(sel).(*types.Signature)
	if sig == nil {
		l.bug(sel.Pos(), sel)
		return zero(l.FuncValueType)
	}
	typeName := types.TypeString(s.Recv(), packageName)

	if len(s.Path()) > 0 {
		return l.promotedExpr(sel, s, sig)
	}
	if it, ok := s.Recv().Underlying().(*types.Interface); ok {
		key := adapterKey{kind: adaptExprIface, m: m, iface: l.typeDesc(s.Recv()).global}
		w := l.adapter(key, l.ifaceSymbol(s.Recv(), m)+"_expr", typeName+"."+m.Name(), m.Pos(), sig,
			func(ctx, _ Expr, params []Expr) (Expr, []Expr) {
				callee, data := l.interfaceCallee(params[0], it, m, m.Signature())
				return callee, append([]Expr{ctx, data}, params[1:]...)
			})
		return l.funcValue(w, nil, sig)
	}

	fn := l.funcOf(m)
	if fn == nil {
		l.bug(sel.Pos(), sel)
		return zero(l.FuncValueType)
	}
	// "(*T).m" for a method with a value receiver gives the method what
	// the pointer points to.
	_, ptrRecv := m.Signature().Recv().Type().(*types.Pointer)
	deref := s.Indirect() && !ptrRecv
	symbol := fn.Symbol + "_expr"
	if deref {
		symbol = fn.Symbol + "_ptrexpr"
	}
	w := l.adapter(adapterKey{kind: adaptExpr, m: m, deref: deref}, symbol, fn.Name, fn.Pos, sig,
		func(ctx, _ Expr, params []Expr) (Expr, []Expr) {
			recv := params[0]
			if deref {
				recv = &Load{X: &Deref{Ptr: l.follow(recv)}}
			}
			return &FuncAddr{Fn: fn}, append([]Expr{ctx, recv}, params[1:]...)
		})
	return l.funcValue(w, nil, sig)
}

// valueCallee lowers the callee of a call of a function value: its code
// with the type of the call, and env. A value that is nil is a panic. The key of
// what the call can reach is in l.through (links.go).
func (l *lowerer) valueCallee(fun ast.Expr, sig *types.Signature) (Expr, Expr) {
	value := l.asPlace(l.expr(fun))
	code := l.temp(&Load{X: &FieldOf{X: value, Index: 0}})
	env := l.temp(&Load{X: &FieldOf{X: value, Index: 1}})
	l.emit(&If{
		At:   l.pos,
		Cond: &Binary{Op: Eq, X: code, Y: zero(RawPtr)},
		Then: []Stmt{&Panic{At: l.pos, Kind: NilFunc}},
	})
	l.through = l.funcLink(sig)
	return &Convert{To: l.valueType(sig), X: code, Why: WhyFunction}, env
}

// cloneValue lowers "clone(f)" and "clone(f, a)" (SPEC §5.2): the code of
// f with a new env, which the runtime makes as one block of the allocator
// with a copy of every variable that env points to. A value without env
// is its own clone. With two values, "g, ok := clone(f)", no memory gives
// a nil function and false.
func (l *lowerer) cloneValue(e *ast.CallExpr) []Expr {
	_, pair := l.pairOf(e)
	if len(e.Args) == 0 {
		l.bug(e.Pos(), e)
		return l.zeroResults(e)
	}
	// From left to right: the function, the allocator.
	kinds := make([]types.Type, len(e.Args))
	if len(e.Args) == 2 {
		kinds[1] = l.allocatorType()
	}
	ops := l.operands(e.Args, kinds)
	f := l.asPlace(ops[0])
	var a Expr
	if len(ops) == 2 {
		a = ops[1]
	} else {
		a = l.allocator(e, nil)
	}
	code := l.temp(&Load{X: &FieldOf{X: f, Index: 0}})
	env := l.temp(&Load{X: &FieldOf{X: f, Index: 1}})

	name := "cloneEnv"
	if pair {
		name = "tryCloneEnv"
	}
	cloned := l.callRuntime(l.runtimeFunc(name, RawPtr, l.InterfaceType, RawPtr), a, env)

	made := l.newLocal("t", l.FuncValueType)
	mp := &LocalRef{Local: made}
	fill := l.block(func() {
		l.assign(&FieldOf{X: mp, Index: 0}, code)
		l.assign(&FieldOf{X: mp, Index: 1}, cloned)
	})
	if !pair {
		*l.cur = append(*l.cur, fill...)
		made.Temp = true
		return []Expr{&Load{X: mp}}
	}
	// There was memory when the new env is nil only for a nil env.
	got := l.temp(&Binary{Op: Eq,
		X: &Binary{Op: Eq, X: cloned, Y: zero(RawPtr)},
		Y: &Binary{Op: Eq, X: env, Y: zero(RawPtr)}})
	l.emit(&If{At: l.pos, Cond: got, Then: fill, Else: []Stmt{&Assign{At: l.pos, Dst: mp, Src: zero(l.FuncValueType)}}})
	made.Temp = true
	return []Expr{&Load{X: mp}, got}
}

// freeFunc lowers "free(f)" for a function value: the runtime gives the
// block of a clone back to the allocator that it holds, and does nothing
// for a value that is no clone.
func (l *lowerer) freeFunc(e *ast.CallExpr) {
	f := l.asPlace(l.expr(e.Args[0]))
	l.callRuntime(l.runtimeFunc("freeFunc", nil, RawPtr), &Load{X: &FieldOf{X: f, Index: 1}})
}
