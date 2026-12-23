package lower

import (
	"go/constant"
	"strings"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/types"
)

// fail and tags (SPEC §9.2, §9.4, §21). The program holds one Tag for
// each tag that it uses and one Site for each fail statement; a value of
// the type tag is the address of its Tag. A fail statement puts its
// metadata into a hidden array of Meta, asks the runtime for the error,
// and leaves the function with it.

// The kinds of a value of the metadata, as the runtime has them
// (std/runtime/error.vare).
const (
	metaBool   = 1
	metaInt    = 2
	metaFloat  = 3
	metaString = 4
	metaTag    = 5
)

// runtimeStruct returns the lowered struct of the type name of the
// package runtime: the one of the package when the program has it, which
// must have the fields want (SPEC §21), and a struct with the same
// layout otherwise (a piece of a program, in a test). A field that is a
// pointer may point to anything.
func (l *lowerer) runtimeStruct(name string, want []Field) *Struct {
	if st, ok := l.rtStructs[name]; ok {
		return st
	}
	if l.rtStructs == nil {
		l.rtStructs = map[string]*Struct{}
	}
	if l.runtimePkg != nil {
		if obj, ok := l.runtimePkg.Scope().Lookup(name).(*types.TypeName); ok {
			if st, ok := l.typ(obj.Type()).(*Struct); ok {
				same := len(st.Fields) == len(want)
				for i := 0; same && i < len(want); i++ {
					_, isPtr := st.Fields[i].Type.(*Ptr)
					_, wantPtr := want[i].Type.(*Ptr)
					same = st.Fields[i].Name == want[i].Name && (l.sameField(st.Fields[i].Type, want[i].Type) || isPtr && wantPtr)
				}
				if same {
					l.rtStructs[name] = st
					return st
				}
			}
		}
		if l.err == nil {
			l.err = errors.New(TagRuntimeMismatch, "a type of the package runtime does not have the fields that the compiler writes (SPEC §21)",
				"type", RuntimePath+"."+name)
		}
	}
	st := &Struct{Name: l.unique(RuntimePath+"_"+name, "the type "+name+" of the runtime"), Fields: want}
	l.prog.Types = append(l.prog.Types, st)
	l.rtStructs[name] = st
	return st
}

// tagType, siteType and metaType are runtime.Tag, runtime.Site and
// runtime.Meta.
func (l *lowerer) tagType() *Struct {
	return l.runtimeStruct("Tag", []Field{{"Name", l.StringType}, {"Func", l.StringType}, {"Pkg", l.StringType}})
}

func (l *lowerer) siteType() *Struct {
	return l.runtimeStruct("Site", []Field{
		{"Tag", &Ptr{Elem: l.tagType()}}, {"Message", l.StringType}, {"File", l.StringType}, {"Line", l.IntType}, {"Fn", &Ptr{Elem: l.funcDescType()}},
	})
}

func (l *lowerer) metaType() *Struct {
	return l.runtimeStruct("Meta", []Field{{"Key", l.StringType}, {"Kind", Uint8Type}, {"Bits", Uint64Type}})
}

// tagGlobal returns the Tag of the tag t, which the program has once:
// its name, the function it belongs to as a route names it, and the path
// of the package of that function.
func (l *lowerer) tagGlobal(t *types.TagName) *Global {
	if g, ok := l.tags[t]; ok {
		return g
	}
	if l.tags == nil {
		l.tags = map[*types.TagName]*Global{}
	}
	path := ""
	if t.Pkg() != nil {
		path = t.Pkg().Path()
	}
	owner := l.tagOwner(t)
	st := l.tagType()
	symbol := symbolPrefix(path) + "_" + strings.ReplaceAll(owner, ".", "_") + "_" + t.Name() + "_tag"
	g := &Global{
		Symbol:   l.symbol(symbol, "the tag "+owner+"."+t.Name()),
		Type:     st,
		ReadOnly: true,
		Init:     &StaticList{Typ: st, Elems: []Static{l.stringStatic(t.Name()), l.stringStatic(owner), l.stringStatic(path)}},
	}
	l.prog.Globals = append(l.prog.Globals, g)
	l.tags[t] = g
	l.tagList = append(l.tagList, t)
	return g
}

// tagOwner returns the function that the tag t belongs to, as a route
// names it.
func (l *lowerer) tagOwner(t *types.TagName) string {
	owner := t.Owner()
	if lit := t.Lit(); lit != nil {
		// A tag of a function literal: the literal has its name from
		// the declaration around it, Outer.func1.
		if lf := l.lits[lit]; lf != nil {
			path := ""
			if t.Pkg() != nil {
				path = t.Pkg().Path()
			}
			owner = strings.TrimPrefix(lf.name.name, path+".")
		}
	}
	return owner
}

// tagValue returns the tag t as a value: the address of its Tag.
func (l *lowerer) tagValue(t *types.TagName) Expr {
	return &Convert{To: RawPtr, X: &AddrOf{X: &GlobalRef{Global: l.tagGlobal(t)}}}
}

// step returns the description of the step that the function being
// lowered is. A function of the runtime, which is no step and has no
// frame, gets one when it is asked for: a fail statement names its
// function.
func (l *lowerer) step() *Global {
	if l.stepOf == nil {
		l.stepOf = map[*Func]*Global{}
	}
	if g, ok := l.stepOf[l.fn]; ok {
		return g
	}
	g := l.stepDesc(l.fn)
	l.stepOf[l.fn] = g
	return g
}

// failStmt lowers "fail Tag("message", key: value, ...)" (SPEC §9.2).
// The values are worked out in their order and stored in a hidden array
// of the function, one Meta each; the runtime makes the error from the
// Site of the statement and the array; then the deferred calls of the
// function run, its step leaves the route, and it returns the error.
func (l *lowerer) failStmt(s *ast.FailStmt) {
	call := s.Call
	if call == nil {
		l.failError(s)
		return
	}
	tag, _ := l.info.Uses[call.Tag].(*types.TagName)
	if tag == nil || l.sig == nil {
		l.bug(s.Pos(), s)
		return
	}
	message := ""
	if tv := l.info.Types[unparen(call.Message)]; tv.Value != nil && tv.Value.Kind() == constant.String {
		message = constant.StringVal(tv.Value)
	}
	at := l.set.Position(s.Pos())
	at.File = l.fileName(at.File)
	st := l.siteType()
	site := &Global{
		Symbol:   l.unique(l.fn.Symbol+"_fail", "a fail statement of "+l.fn.Name),
		Type:     st,
		ReadOnly: true,
		Init: &StaticList{Typ: st, Elems: []Static{
			&GlobalAddr{Global: l.tagGlobal(tag)}, l.stringStatic(message), l.stringStatic(at.File), l.intConst(int64(at.Line)),
			&GlobalAddr{Global: l.step()},
		}},
	}
	l.prog.Globals = append(l.prog.Globals, site)

	mt := l.metaType()
	metas := zero(&Ptr{Elem: mt})
	if n := len(call.Pairs); n > 0 {
		array := l.newLocal("meta", &Array{Len: int64(n), Elem: mt})
		for i, pair := range call.Pairs {
			kind, bits := l.metaValue(pair.Value)
			elem := &IndexOf{X: &LocalRef{Local: array}, Index: l.intConst(int64(i))}
			l.assign(&FieldOf{X: elem, Index: 0}, &Load{X: &GlobalRef{Global: l.stringGlobal(pair.Key.Name)}})
			l.assign(&FieldOf{X: elem, Index: 1}, &Const{Typ: Uint8Type, Bits: uint64(kind)})
			l.assign(&FieldOf{X: elem, Index: 2}, bits)
		}
		metas = l.pointer(&Ptr{Elem: mt}, &AddrOf{X: &LocalRef{Local: array}}, WhyArray)
	}
	l.pos = s.Pos()
	newError := l.runtimeFunc("newError", ErrorType, &Ptr{Elem: st}, &Ptr{Elem: mt}, l.IntType)
	// The Site is constant data: its address goes through a plain
	// pointer, as the address of the description of a step does.
	siteAddr := l.pointer(&Ptr{Elem: st}, &Convert{To: RawPtr, X: &AddrOf{X: &GlobalRef{Global: site}}}, WhyRuntime)
	err := l.callRuntime(newError, siteAddr, metas, l.intConst(int64(len(call.Pairs))))
	if l.opts.Evidence {
		// The error is made: the tag ran (evidence.go).
		l.callRuntime(l.runtimeFunc("evidenceFail", nil, ErrorType), err)
	}
	l.leave(0)
	l.pos = s.Pos()
	l.ret(l.pos, err)
}

// metaValue lowers the value e of a pair of the metadata and returns its
// kind and its 64 bits (SPEC §21): a bool as 0 or 1, an integer in 64
// bits with its sign, a float as the bits of a float64, a tag as its
// address, and a string as the address of a hidden variable that holds
// it, from which the runtime copies the bytes.
func (l *lowerer) metaValue(e ast.Expr) (int, Expr) {
	t := l.typeOf(e)
	x := l.expr(e)
	b, _ := t.Underlying().(*types.Basic)
	switch {
	case b == nil:
	case b.Info()&types.IsBoolean != 0:
		return metaBool, &Convert{To: Uint64Type, X: x}
	case b.Info()&types.IsInteger != 0:
		if b.Info()&types.IsUnsigned != 0 {
			return metaInt, &Convert{To: Uint64Type, X: x}
		}
		return metaInt, &Convert{To: Uint64Type, X: &Convert{To: Int64Type, X: x}}
	case b.Info()&types.IsFloat != 0:
		// The bits of the number as a float64, read through its address.
		value := l.newLocal("t", Float64Type)
		value.Temp = true
		l.assign(&LocalRef{Local: value}, &Convert{To: Float64Type, X: x})
		return metaFloat, &Load{X: &Deref{Ptr: &Convert{To: &Ptr{Elem: Uint64Type}, X: &AddrOf{X: &LocalRef{Local: value}}, Why: WhyBytes}}}
	case b.Info()&types.IsString != 0:
		value := l.newLocal("t", l.StringType)
		value.Temp = true
		l.assign(&LocalRef{Local: value}, x)
		return metaString, &Convert{To: Uint64Type, X: &Convert{To: RawPtr, X: &AddrOf{X: &LocalRef{Local: value}}}}
	case b.Kind() == types.Tag:
		return metaTag, &Convert{To: Uint64Type, X: x}
	}
	l.bug(e.Pos(), e)
	return metaInt, &Const{Typ: Uint64Type}
}

// errorMethod returns the receiver and the name of the method of an
// error that e calls (SPEC §9.3), "err.Route()", or the empty name for
// another call.
func (l *lowerer) errorMethod(e *ast.CallExpr) (ast.Expr, string) {
	sel, ok := unparen(e.Fun).(*ast.SelectorExpr)
	if !ok {
		return nil, ""
	}
	t := l.typeOf(sel.X)
	if t == nil {
		return nil, ""
	}
	if b, _ := t.Underlying().(*types.Basic); b == nil || b.Kind() != types.Error {
		return nil, ""
	}
	return sel.X, sel.Sel.Name
}

// errorCall lowers the call e of the method name of the error recv: a
// call of the runtime with the error and the arguments. A value of the
// metadata comes back with whether the key has one of that type, through
// two pointers. Route and Trace write their text with the allocator that
// the call names, or context.temp; Clone and Json with the one it names,
// or context.allocator. Json is no function of the runtime: the package
// internal/errjson writes the text (errjson.go).
func (l *lowerer) errorCall(e *ast.CallExpr, recv ast.Expr, name string) []Expr {
	err := l.expr(recv)
	if !stable(err) && l.anyMayCall(e.Args) {
		err = l.temp(err)
	}
	allocator := func(field string) Expr {
		if len(e.Args) == 1 {
			if want := l.allocatorType(); want != nil {
				return l.value(e.Args[0], want)
			}
			return l.expr(e.Args[0])
		}
		return &Load{X: &FieldOf{X: &Deref{Ptr: &Load{X: &LocalRef{Local: l.ctx}}}, Index: contextFields[field]}}
	}
	var kind Type
	switch name {
	case "Int":
		kind = Int64Type
	case "Float":
		kind = Float64Type
	case "Bool":
		kind = BoolType
	case "String":
		kind = l.StringType
	case "TagOf":
		kind = RawPtr
	case "Keys":
		return []Expr{l.callRuntime(l.runtimeFunc("errKeys", l.sliceOf(types.Typ[types.String]), ErrorType), err)}
	case "Full":
		return []Expr{l.callRuntime(l.runtimeFunc("errFull", BoolType, ErrorType), err)}
	case "HasRoute":
		r := l.value(e.Args[0], types.Typ[types.Route])
		if l.checkSite(e.Pos()) != nil {
			// A check of a test file gives both to the runtime again.
			err, r = l.settle(err), l.settle(r)
		}
		found := l.callRuntime(l.runtimeFunc("errHasRoute", BoolType, ErrorType, l.StringType), err, r)
		l.evidenceCheck(e.Pos(), err, r, found)
		return []Expr{found}
	case "Clone":
		return []Expr{l.callRuntime(l.runtimeFunc("errClone", ErrorType, ErrorType, l.InterfaceType), err, allocator("allocator"))}
	case "Route":
		return []Expr{l.callRuntime(l.runtimeFunc("errRoute", l.StringType, ErrorType, l.InterfaceType), err, allocator("temp"))}
	case "Trace":
		return []Expr{l.callRuntime(l.runtimeFunc("errTrace", l.StringType, ErrorType, l.InterfaceType), err, allocator("temp"))}
	case "Json":
		return []Expr{l.callRuntime(l.jsonWriter(), err, allocator("allocator"))}
	default:
		l.bug(e.Pos(), e)
		return l.zeroResults(e)
	}
	// A value of the metadata, and whether it is there.
	key := l.value(e.Args[0], types.Typ[types.String])
	v := l.newLocal("t", kind)
	v.Temp = true
	ok := l.newLocal("t", BoolType)
	ok.Temp = true
	fn := l.runtimeFunc("err"+name, nil, ErrorType, l.StringType, &Ptr{Elem: kind}, &Ptr{Elem: BoolType})
	l.callRuntime(fn, err, key, &AddrOf{X: &LocalRef{Local: v}}, &AddrOf{X: &LocalRef{Local: ok}})
	return []Expr{&Load{X: &LocalRef{Local: v}}, &Load{X: &LocalRef{Local: ok}}}
}

// errorMember lowers "err.Tag", "err.Message" and "t.Name", "t.Func"
// (SPEC §9.3), and returns nil for a selector that is none of them.
func (l *lowerer) errorMember(e *ast.SelectorExpr) Expr {
	t := l.typeOf(e.X)
	if t == nil {
		return nil // the name of a package
	}
	b, _ := t.Underlying().(*types.Basic)
	if b == nil {
		return nil
	}
	switch {
	case b.Kind() == types.Error && e.Sel.Name == "Tag":
		return l.callRuntime(l.runtimeFunc("errTag", RawPtr, ErrorType), l.expr(e.X))
	case b.Kind() == types.Error && e.Sel.Name == "Message":
		return l.callRuntime(l.runtimeFunc("errMessage", l.StringType, ErrorType), l.expr(e.X))
	case b.Kind() == types.Tag && e.Sel.Name == "Name":
		return l.callRuntime(l.runtimeFunc("tagName", l.StringType, RawPtr), l.expr(e.X))
	case b.Kind() == types.Tag && e.Sel.Name == "Func":
		return l.callRuntime(l.runtimeFunc("tagFunc", l.StringType, RawPtr), l.expr(e.X))
	}
	return nil
}
