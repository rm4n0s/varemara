package lower

import (
	"sort"
	"strings"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/types"
)

// Tags of interface methods (SPEC §9.2, O5). Reader.Read.EOF stands for
// the tag EOF of the method Read of every type of the program that
// satisfies Reader. The lowering writes that list once, a constant array
// of the addresses of those tags, and a comparison with the tag asks the
// runtime whether a tag is in the list.

// ifaceTag returns the tag of an interface method that the expression e
// names, or nil.
func (l *lowerer) ifaceTag(e ast.Expr) *types.TagName {
	sel, ok := unparen(e).(*ast.SelectorExpr)
	if !ok {
		return nil
	}
	t, _ := l.info.Uses[sel.Sel].(*types.TagName)
	if t == nil {
		return nil
	}
	if iface, _ := t.Interface(); iface == nil {
		return nil
	}
	return t
}

// tagIn returns whether the tag x is one of those that the tag t of an
// interface method stands for.
func (l *lowerer) tagIn(x Expr, t *types.TagName) Expr {
	list, n := l.standsFor(t)
	return l.callRuntime(l.runtimeFunc("tagIn", BoolType, RawPtr, RawPtr, l.IntType), x, list, l.intConst(int64(n)))
}

// standsFor returns the address of the list of the tags that the tag t
// of an interface method stands for, and their number: the tags with
// the name of t of the methods with the name of its method, of every
// type of the program that satisfies the interface by itself or through
// a pointer. An instance of a generic type counts; its methods have one
// tag whatever the type arguments are.
func (l *lowerer) standsFor(t *types.TagName) (Expr, int) {
	if g, ok := l.stands[t]; ok {
		if g == nil {
			return zero(RawPtr), 0
		}
		return &Convert{To: RawPtr, X: &AddrOf{X: &GlobalRef{Global: g}}}, int(g.Type.(*Array).Len)
	}
	if l.stands == nil {
		l.stands = map[*types.TagName]*Global{}
	}
	iface, method := t.Interface()

	// The types of the program, in an order that does not change from
	// one build to the next: by package and by where they stand.
	var named []*types.Named
	for _, pkg := range l.pkgs {
		var names []*types.TypeName
		for _, obj := range pkg.Result.Info.Defs {
			if tn, ok := obj.(*types.TypeName); ok && !tn.IsAlias() {
				names = append(names, tn)
			}
		}
		sort.Slice(names, func(i, j int) bool { return names[i].Pos() < names[j].Pos() })
		for _, tn := range names {
			if tn.IsGeneric() {
				named = append(named, tn.Instances()...)
			} else if n, ok := tn.Type().(*types.Named); ok {
				named = append(named, n)
			}
		}
	}
	var tags []*types.TagName
	seen := map[*types.TagName]bool{}
	for _, n := range named {
		if _, isInterface := n.Underlying().(*types.Interface); isInterface {
			continue
		}
		if !types.Implements(n, iface) && !types.Implements(types.NewPointer(n), iface) {
			continue
		}
		for i := 0; i < n.NumMethods(); i++ {
			m := n.Method(i)
			if m.Name() != method {
				continue
			}
			for _, own := range m.Tags() {
				if own.Name() == t.Name() && !seen[own] {
					seen[own] = true
					tags = append(tags, own)
				}
			}
		}
	}
	if len(tags) == 0 {
		l.stands[t] = nil
		return zero(RawPtr), 0
	}

	elem := &Ptr{Elem: l.tagType()}
	arr := &Array{Len: int64(len(tags)), Elem: elem}
	elems := make([]Static, len(tags))
	for i, own := range tags {
		elems[i] = &GlobalAddr{Global: l.tagGlobal(own)}
	}
	path := ""
	if t.Pkg() != nil {
		path = t.Pkg().Path()
	}
	owner := t.Owner()
	g := &Global{
		Symbol:   l.unique(symbolPrefix(path)+"_"+strings.ReplaceAll(owner, ".", "_")+"_"+t.Name()+"_stands", "the tags that "+owner+"."+t.Name()+" stands for"),
		Type:     arr,
		ReadOnly: true,
		Init:     &StaticList{Typ: arr, Elems: elems},
	}
	l.prog.Globals = append(l.prog.Globals, g)
	l.stands[t] = g
	return &Convert{To: RawPtr, X: &AddrOf{X: &GlobalRef{Global: g}}}, len(tags)
}

// testTags writes the tags of the package under test, the TestTags of
// the options, as a constant array of the addresses of their Tags, and
// returns it; nil for a program that tests nothing, or a package
// without a tag.
func (l *lowerer) testTags() *Global {
	tags := l.opts.TestTags
	if len(tags) == 0 {
		return nil
	}
	elem := &Ptr{Elem: l.tagType()}
	arr := &Array{Len: int64(len(tags)), Elem: elem}
	elems := make([]Static, len(tags))
	for i, t := range tags {
		elems[i] = &GlobalAddr{Global: l.tagGlobal(t)}
	}
	g := &Global{
		Symbol:   l.symbol(RuntimePath+"_test_tags", "the tags of the package under test"),
		Type:     arr,
		ReadOnly: true,
		Init:     &StaticList{Typ: arr, Elems: elems},
	}
	l.prog.Globals = append(l.prog.Globals, g)
	return g
}
