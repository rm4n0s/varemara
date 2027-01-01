package lower

import (
	"hash/fnv"
	"strconv"
	"strings"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/types"
)

// Instances of generic functions (SPEC §5.3, P28). The checker made a
// copy of the declaration for every set of type arguments that the
// program uses, and checked it as a function of its own. The lowering
// does the same: an instance is a function with its own symbol, written
// the first time something names it. A generic function that nothing
// uses, and a set of type arguments that nothing uses, is not in the
// program.

// instanceOf returns the instance that the expression e names, "f[T]",
// "pkg.f[T]", or "f" where it is called and the checker worked the type
// arguments out, or nil.
func (l *lowerer) instanceOf(e ast.Expr) *types.Func {
	e = unparen(e)
	if idx, ok := e.(*ast.IndexExpr); ok {
		e = unparen(idx.X)
	}
	// Without brackets too: the type arguments of a call are worked out
	// from its arguments.
	switch x := e.(type) {
	case *ast.Ident:
		return l.info.Instances[x]
	case *ast.SelectorExpr:
		return l.info.Instances[x.Sel]
	}
	return nil
}

// funcOf returns the function of the lowered form for obj, which it
// makes now when obj is an instance that nothing named before. It
// returns nil for an object that has none: a method of an interface, a
// function that the checker refused.
func (l *lowerer) funcOf(obj *types.Func) *Func {
	if obj == nil {
		return nil
	}
	if fn := l.funcs[obj]; fn != nil {
		return l.reach(fn)
	}
	if obj.Instance() == nil || obj.Signature() == nil {
		return nil
	}
	return l.instance(obj)
}

// instance declares the function of the instance obj and puts its body
// off until no function is being lowered. The body is lowered with what
// the checker found out about the copy of the declaration, as a function
// of the package that declares the generic function.
func (l *lowerer) instance(obj *types.Func) *Func {
	inst := obj.Instance()
	sig := obj.Signature()
	decl := inst.Decl
	path := obj.Pkg().Path()
	prefix := symbolPrefix(path)

	fn := &Func{
		// SPEC §8.1: in a route an instance has the name of its
		// function, without the type arguments.
		Name:    path + "." + obj.Name(),
		HasBody: decl.Body != nil,
		CPU:     types.CPUFeatures(decl),
		Pos:     decl.Name.Pos(),
	}
	if recv := inst.Recv; recv != nil {
		// A method of an instance of a generic type: the symbol of the
		// type, then the method, as for any method.
		fn.Name = path + "." + recv.Obj().Name() + "." + obj.Name()
		fn.Symbol = l.symbol(l.typeSymbol(recv)+"_"+obj.Name(), "the method "+fn.Name)
	} else {
		fn.Symbol = l.instanceSymbol(prefix+"_"+obj.Name(), inst.TypeArgs, fn.Name)
	}

	savedInfo, savedPath, savedPrefix := l.info, l.path, l.prefix
	l.info, l.path, l.prefix = inst.Info, path, prefix
	l.funcParams(fn, sig)
	for i := 0; i < sig.Params().Len(); i++ {
		l.paramInfo[sig.Params().At(i)] = inst.Info
	}
	l.funcs[obj] = fn
	l.bySymbol[fn.Symbol] = fn
	l.prog.Funcs = append(l.prog.Funcs, fn)
	if path == RuntimePath && obj.Name() == "HashValue" {
		// The runtime hashes the boxed value with its map hash.
		// Only interface-valued parts require hashes for other types.
		key := inst.TypeArgs[0]
		if !isInterface(key) {
			l.typeDesc(key).hashKey = true
		}
		if holdsInterface(key) {
			l.iface.hashed = true
		}
	}
	n := 0
	l.planLits(decl, decl, fn.Symbol, fn.Name, &n)
	l.info, l.path, l.prefix = savedInfo, savedPath, savedPrefix

	if decl.Body == nil {
		return fn
	}
	l.deferred = append(l.deferred, func() {
		savedInfo, savedPath, savedPrefix := l.info, l.path, l.prefix
		l.info, l.path, l.prefix = inst.Info, path, prefix
		l.startFunc(fn, sig)
		l.pos = decl.Name.Pos()
		l.declareParams(sig, 1)
		l.pushFrame()
		l.ownContext(decl.Body)
		l.homeEnvs(decl)
		l.scoped(decl.Body.List)
		l.finishFunc(decl.Body)
		l.fn = nil
		l.info, l.path, l.prefix = savedInfo, savedPath, savedPrefix
	})
	return fn
}

// instanceSymbol returns the symbol of an instance (SPEC §16.5): the
// symbol of the generic function, then "__" and each type argument
// written with letters, digits and "_": main_Map__int__string. When a
// type argument cannot be written so, when the symbol would be longer
// than 200 characters, or when another instance has it, a hash of the
// type arguments stands in their place.
func (l *lowerer) instanceSymbol(base string, targs []types.Type, name string) string {
	what := "the instance of " + name
	byPath := func(p *types.Package) string { return p.Path() }
	var full strings.Builder
	symbol := base
	plain := true
	for _, t := range targs {
		full.WriteString(types.TypeString(t, byPath))
		full.WriteByte(';')
		word, ok := typeWord(t)
		plain = plain && ok
		symbol += "__" + word
	}
	if _, taken := l.symbols[symbol]; plain && !taken && len(symbol) <= 200 {
		l.symbols[symbol] = what
		return symbol
	}
	h := fnv.New64a()
	h.Write([]byte(full.String())) // a hash.Hash never fails to write
	return l.symbol(base+"__h"+strconv.FormatUint(h.Sum64(), 16), what)
}

// typeWord writes the type t with letters, digits and "_", and reports
// whether it could: a type without a name that is more than pointers,
// slices and arrays of named types cannot.
func typeWord(t types.Type) (string, bool) {
	switch t := t.(type) {
	case *types.Basic:
		return strings.ReplaceAll(t.Name(), ".", "_"), true
	case *types.Named:
		name := t.Obj().Name()
		if pkg := t.Obj().Pkg(); pkg != nil {
			name = symbolPrefix(pkg.Path()) + "_" + name
		}
		ok := true
		if inst := t.Instance(); inst != nil {
			// An instance of a generic type, with its own type
			// arguments: main_Cell__bool.
			for _, targ := range inst.TypeArgs {
				w, plain := typeWord(targ)
				ok = ok && plain
				name += "__" + w
			}
		}
		return name, ok
	case *types.Vector:
		return "simd_" + t.Name(), true
	case *types.Mask:
		return "simd_" + t.Name(), true
	case *types.Pointer:
		w, ok := typeWord(t.Elem())
		return "ptr_" + w, ok
	case *types.Slice:
		w, ok := typeWord(t.Elem())
		return "slice_" + w, ok
	case *types.Dynamic:
		w, ok := typeWord(t.Elem())
		return "dynamic_" + w, ok
	case *types.Array:
		w, ok := typeWord(t.Elem())
		return "array" + strconv.FormatInt(t.Len(), 10) + "_" + w, ok
	case *types.Map:
		k, ok1 := typeWord(t.Key())
		v, ok2 := typeWord(t.Elem())
		return "map_" + k + "_" + v, ok1 && ok2
	}
	return "", false
}

// typeSymbol returns the symbol of an instance of a generic type: the
// symbol of the type with its type arguments, as for a function
// (main_Stack__int). The methods of the instance start with it.
func (l *lowerer) typeSymbol(named *types.Named) string {
	obj := named.Obj()
	if symbol, seen := l.instTypes[obj]; seen {
		return symbol
	}
	prefix := l.prefix
	name := obj.Name()
	if obj.Pkg() != nil {
		prefix = symbolPrefix(obj.Pkg().Path())
		name = obj.Pkg().Path() + "." + name
	}
	symbol := l.instanceSymbol(prefix+"_"+obj.Name(), named.Instance().TypeArgs, name)
	l.instTypes[obj] = symbol
	return symbol
}
