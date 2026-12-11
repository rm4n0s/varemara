package lower

import (
	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/types"
)

// Outcomes (SPEC §10, §21). A grow statement looks at the tree of the
// context, and does nothing when there is none: its values are not
// worked out. With a tree it does what a fail statement does first, the
// Site and the hidden array of Meta, and hands both to the function
// growLeaf of the package destiny.

// DestinyPath is the import path of the package destiny, which has the
// function that a grow statement calls.
const DestinyPath = types.DestinyPath

// destinyGrow returns destiny.growLeaf, which takes the tree as a plain
// pointer, the Site, the metadata and their number. In a program that
// has the package destiny the function is the one declared there, and a
// signature that is not this one is an error of the compiler with the
// tag RuntimeMismatch. A piece of a program without the package, in a
// test, gets a function without a body.
func (l *lowerer) destinyGrow() *Func {
	if l.grow != nil {
		return l.reach(l.grow)
	}
	params := []Type{RawPtr, &Ptr{Elem: l.siteType()}, &Ptr{Elem: l.metaType()}, IntType}
	symbol := symbolPrefix(DestinyPath) + "_growLeaf"
	fn := l.bySymbol[symbol]
	if fn == nil {
		fn = &Func{Symbol: symbol, Name: DestinyPath + ".growLeaf"}
		fn.Params = append(fn.Params, &Local{Name: "ctx", Type: ContextPtr})
		for i, name := range []string{"fate", "site", "metas", "n"} {
			fn.Params = append(fn.Params, &Local{Name: name, Type: params[i]})
		}
		l.symbols[symbol] = "the function " + fn.Name
		l.bySymbol[symbol] = fn
		l.prog.Funcs = append(l.prog.Funcs, fn)
	} else {
		same := fn.Result == nil && len(fn.Params) == len(params)+1
		for i := 0; same && i < len(params); i++ {
			_, isPtr := fn.Params[i+1].Type.(*Ptr)
			_, wantPtr := params[i].(*Ptr)
			same = Same(fn.Params[i+1].Type, params[i]) || isPtr && wantPtr
		}
		if !same && l.err == nil {
			l.err = errors.New(TagRuntimeMismatch, "a function of the package destiny does not have the signature that the compiler calls it with",
				"function", fn.Name, "have", signatureString(fn.Result, paramTypes(fn.Params)), "want", signatureString(nil, append([]Type{ContextPtr}, params...)))
		}
	}
	l.grow = fn
	return l.reach(fn)
}

// growStmt lowers "grow Tag(key: value, ...)" (SPEC §10.1): when the
// context has a tree, the values are worked out in their order and
// stored in a hidden array of the function, one Meta each, and
// destiny.growLeaf adds the leaf, from the Site of the statement and the
// array. A program built with -no-fate has no grow statements (SPEC
// §10.4): the statement is left out, values included.
func (l *lowerer) growStmt(s *ast.GrowStmt) {
	call := s.Call
	if call == nil {
		l.bug(s.Pos(), s)
		return
	}
	tag, _ := l.info.Uses[call.Tag].(*types.TagName)
	if tag == nil {
		l.bug(s.Pos(), s)
		return
	}
	if l.opts.NoFate {
		return
	}
	at := l.set.Position(s.Pos())
	at.File = l.fileName(at.File)
	st := l.siteType()
	site := &Global{
		Symbol:   l.unique(l.fn.Symbol+"_grow", "a grow statement of "+l.fn.Name),
		Type:     st,
		ReadOnly: true,
		Init: &StaticList{Typ: st, Elems: []Static{
			&GlobalAddr{Global: l.tagGlobal(tag)}, l.stringStatic(""), l.stringStatic(at.File), intConst(int64(at.Line)),
			&GlobalAddr{Global: l.step()},
		}},
	}
	l.prog.Globals = append(l.prog.Globals, site)

	l.pos = s.Pos()
	fate := &Load{X: &FieldOf{X: &Deref{Ptr: &Load{X: &LocalRef{Local: l.ctx}}}, Index: contextFields["fate"]}}
	grow := l.destinyGrow()
	then := l.block(func() {
		mt := l.metaType()
		metas := zero(&Ptr{Elem: mt})
		if n := len(call.Pairs); n > 0 {
			array := l.newLocal("meta", &Array{Len: int64(n), Elem: mt})
			for i, pair := range call.Pairs {
				kind, bits := l.metaValue(pair.Value)
				elem := &IndexOf{X: &LocalRef{Local: array}, Index: intConst(int64(i))}
				l.assign(&FieldOf{X: elem, Index: 0}, &Load{X: &GlobalRef{Global: l.stringGlobal(pair.Key.Name)}})
				l.assign(&FieldOf{X: elem, Index: 1}, &Const{Typ: Uint8Type, Bits: uint64(kind)})
				l.assign(&FieldOf{X: elem, Index: 2}, bits)
			}
			metas = &Convert{To: &Ptr{Elem: mt}, X: &AddrOf{X: &LocalRef{Local: array}}}
		}
		l.pos = s.Pos()
		siteAddr := &Convert{To: &Ptr{Elem: st}, X: &Convert{To: RawPtr, X: &AddrOf{X: &GlobalRef{Global: site}}}}
		l.callRuntime(grow, fate, siteAddr, metas, intConst(int64(len(call.Pairs))))
	})
	l.emit(&If{At: s.Pos(), Cond: &Binary{Op: Ne, X: fate, Y: zero(RawPtr)}, Then: then})
}

// isFate reports whether e is "context.fate".
func isFate(e ast.Expr) bool {
	sel, ok := unparen(e).(*ast.SelectorExpr)
	if !ok || sel.Sel == nil || sel.Sel.Name != "fate" {
		return false
	}
	_, ok = sel.X.(*ast.ContextExpr)
	return ok
}

// fateRoot emits what an assignment to context.fate does besides (SPEC
// §10.2): the function becomes the root of the routes of the leaves that
// grow from here on. The context, which is a copy of the function's own,
// gets the address of the frame of the function; in a function that is
// no step, the frame of its caller.
func (l *lowerer) fateRoot() {
	ctx := &Deref{Ptr: &Load{X: &LocalRef{Local: l.ctx}}}
	var root Expr = &Load{X: &FieldOf{X: ctx, Index: contextRoute}}
	if l.frame != nil {
		root = &AddrOf{X: &LocalRef{Local: l.frame}}
	}
	l.assign(&FieldOf{X: ctx, Index: contextFateRoot}, root)
}
