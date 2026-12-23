package lower

import (
	"sort"
	"strings"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/types"
)

// An error as JSON, and back (SPEC §9.8, §21). The method Json of an error
// is a call of a function of the package internal/errjson. The function
// errors.FromJson needs to know the tags of the program: the compiler
// writes them as constant data into a program that reaches it.

// ErrJSONPath is the import path of the package of the standard library
// that writes an error as JSON: a program that calls the method Json of an
// error has it, whether a package imports it or not.
const ErrJSONPath = "internal/errjson"

// outsideLine is the Line of the Site and of the description of a step of
// an error that was read from outside, as the runtime has it
// (std/runtime/errjson.vare).
const outsideLine = -1

// jsonWriter returns errjson.write, which takes the error and the
// allocator and returns the text. In a program that has the package the
// function is the one declared there, and a signature that is not this one
// is an error of the compiler with the tag RuntimeMismatch; so is a whole
// program, one with a runtime, that asks for the JSON of an error and has
// no such function. A piece of a program without a runtime, in a test,
// gets a function without a body.
func (l *lowerer) jsonWriter() *Func {
	if l.writeJSON != nil {
		return l.reach(l.writeJSON)
	}
	params := []Type{ErrorType, l.InterfaceType}
	name := ErrJSONPath + ".write"
	symbol := symbolPrefix(ErrJSONPath) + "_write"
	fn := l.bySymbol[symbol]
	if fn == nil {
		if l.hasRuntime && l.err == nil {
			l.err = errors.New(TagRuntimeMismatch, "the program asks for the JSON of an error and has no function of the package internal/errjson that writes it",
				"function", name, "want", signatureString(l.sliceOf(types.Typ[types.Uint8]), append([]Type{l.ContextPtr}, params...)))
		}
		fn = &Func{Symbol: symbol, Name: name, Result: l.sliceOf(types.Typ[types.Uint8])}
		fn.Params = append(fn.Params, &Local{Name: "ctx", Type: l.ContextPtr})
		for i, param := range []string{"e", "a"} {
			fn.Params = append(fn.Params, &Local{Name: param, Type: params[i]})
		}
		l.symbols[symbol] = "the function " + fn.Name
		l.bySymbol[symbol] = fn
		l.prog.Funcs = append(l.prog.Funcs, fn)
	} else {
		same := Same(fn.Result, l.sliceOf(types.Typ[types.Uint8])) && len(fn.Params) == len(params)+1
		for i := 0; same && i < len(params); i++ {
			same = Same(fn.Params[i+1].Type, params[i])
		}
		if !same && l.err == nil {
			l.err = errors.New(TagRuntimeMismatch, "a function of the package internal/errjson does not have the signature that the compiler calls it with",
				"function", fn.Name, "have", signatureString(fn.Result, paramTypes(fn.Params)), "want", signatureString(l.sliceOf(types.Typ[types.Uint8]), append([]Type{l.ContextPtr}, params...)))
		}
	}
	l.writeJSON = fn
	return l.reach(fn)
}

// writeOutsideTags writes the bodies of runtime.outsideTags and
// runtime.outsideTagCount in a program that reads errors (SPEC §9.8): the
// address and the length of a constant array with a Site for every tag of
// a cant list that the program names, in a fail statement or as a value.
// The Site of a tag is the reduced error that stands for an error from
// outside with that tag when there is no memory for it, and its function
// is described as that of an error from outside. A program that reads no
// error has no such array.
func (l *lowerer) writeOutsideTags() {
	list := l.bySymbol[RuntimePath+"_outsideTags"]
	count := l.bySymbol[RuntimePath+"_outsideTagCount"]
	if list == nil || count == nil || !l.reached(list) || !l.reached(count) {
		return // a runtime, or a program, that does not ask
	}
	wrong, want := list, Type(RawPtr)
	if Same(list.Result, RawPtr) && len(list.Params) == 1 {
		wrong, want = count, l.IntType
	}
	if !Same(wrong.Result, want) || len(wrong.Params) != 1 {
		if l.err == nil {
			l.err = errors.New(TagRuntimeMismatch, "a function of the package runtime does not have the signature that the compiler writes it with",
				"function", wrong.Name, "have", signatureString(wrong.Result, paramTypes(wrong.Params)), "want", signatureString(want, []Type{l.ContextPtr}))
		}
		return
	}
	var tags []*types.TagName
	for _, t := range l.tagList {
		if !t.Outcome() {
			tags = append(tags, t)
		}
	}
	if len(tags) == 0 {
		return
	}
	// By package and by where they stand, so that the list does not
	// depend on the order in which the functions were lowered.
	place := map[string]int{}
	for i, pkg := range l.pkgs {
		place[pkg.Path] = i
	}
	at := func(t *types.TagName) int {
		if t.Pkg() == nil {
			return -1
		}
		return place[t.Pkg().Path()]
	}
	sort.SliceStable(tags, func(i, j int) bool {
		if a, b := at(tags[i]), at(tags[j]); a != b {
			return a < b
		}
		return tags[i].Pos() < tags[j].Pos()
	})
	st, desc := l.siteType(), l.funcDescType()
	if l.err != nil {
		return
	}
	arr := &Array{Len: int64(len(tags)), Elem: st}
	elems := make([]Static, len(tags))
	const lost = "an error from outside that there was no memory for"
	for i, t := range tags {
		path := ""
		if t.Pkg() != nil {
			path = t.Pkg().Path()
		}
		owner := l.tagOwner(t)
		fn := &Global{
			Symbol:   l.unique(symbolPrefix(path)+"_"+strings.ReplaceAll(owner, ".", "_")+"_"+t.Name()+"_outside", "the function of a tag from outside"),
			Type:     desc,
			ReadOnly: true,
			Init:     &StaticList{Typ: desc, Elems: []Static{l.stringStatic(owner), l.stringStatic(path), nil, l.intConst(outsideLine)}},
		}
		l.prog.Globals = append(l.prog.Globals, fn)
		elems[i] = &StaticList{Typ: st, Elems: []Static{
			&GlobalAddr{Global: l.tagGlobal(t)}, l.stringStatic(lost), nil, l.intConst(outsideLine), &GlobalAddr{Global: fn},
		}}
	}
	g := &Global{
		Symbol:   l.symbol(RuntimePath+"_outside_tags", "the tags that an error from outside can have"),
		Type:     arr,
		ReadOnly: true,
		Init:     &StaticList{Typ: arr, Elems: elems},
	}
	l.prog.Globals = append(l.prog.Globals, g)
	list.Locals, count.Locals = nil, nil
	list.Body = []Stmt{&Return{At: list.Pos, Value: &Convert{To: RawPtr, X: &AddrOf{X: &GlobalRef{Global: g}}}}}
	count.Body = []Stmt{&Return{At: count.Pos, Value: l.intConst(int64(len(tags)))}}
}
