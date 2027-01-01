// Copyright 2020 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// Directory ordering ported from Go 1.27.3 src/cmd/compile/internal/staticdata/embed.go.

package lower

import (
	"path"
	"sort"
	"strings"

	"github.com/rm4n0s/varemara/internal/types"
)

// Asset is the selected input for one directive. The loader owns Data.
type Asset struct {
	Var  *types.Var
	Path string
	Data []byte
}

// Populate ordinary static globals, before any package init function runs.
// The strings and the tables they reference are immutable. The variable
// itself may still be reassigned.
func (l *lowerer) embedAssets(assets []Asset) {
	for len(assets) > 0 {
		obj := assets[0].Var
		n := 1
		for n < len(assets) && assets[n].Var == obj {
			n++
		}
		g := l.globals[obj]
		if obj.Type() == types.Typ[types.String] {
			g.Init = l.stringStatic(string(assets[0].Data))
		} else {
			l.embedFS(g, obj, assets[:n])
		}
		assets = assets[n:]
	}
}

// embed.FS contains a pointer to a slice of records with two strings.
// Check the contract before interpreting a replacement standard library.
func embedElement(t types.Type) types.Type {
	st, ok := t.Underlying().(*types.Struct)
	if !ok || st.NumFields() != 1 {
		return nil
	}
	p, ok := st.Field(0).Type().(*types.Pointer)
	if !ok {
		return nil
	}
	s, ok := p.Elem().(*types.Slice)
	if !ok {
		return nil
	}
	entry, ok := s.Elem().Underlying().(*types.Struct)
	if !ok || entry.NumFields() != 2 || entry.Field(0).Type() != types.Typ[types.String] || entry.Field(1).Type() != types.Typ[types.String] {
		return nil
	}
	return s.Elem()
}

func (l *lowerer) embedFS(g *Global, obj *types.Var, assets []Asset) {
	elem := embedElement(obj.Type())
	if elem == nil {
		l.diags.Add(obj.Pos(), "embed.FS has an incompatible file index")
		return
	}
	names := make([]string, 0, len(assets))
	data := make(map[string][]byte)
	for _, asset := range assets {
		names = append(names, asset.Path)
		data[asset.Path] = asset.Data
		for dir := path.Dir(asset.Path); dir != "."; dir = path.Dir(dir) {
			name := dir + "/"
			if _, known := data[name]; known {
				break
			}
			data[name] = nil
			names = append(names, name)
		}
	}
	sort.Slice(names, func(i, j int) bool {
		a, b := strings.TrimSuffix(names[i], "/"), strings.TrimSuffix(names[j], "/")
		x, y := path.Dir(a), path.Dir(b)
		return x < y || x == y && path.Base(a) < path.Base(b)
	})
	arr := &Array{Len: int64(len(names)), Elem: l.typ(elem)}
	list := &StaticList{Typ: arr}
	for _, name := range names {
		record := &StaticList{Typ: arr.Elem, Elems: []Static{l.stringStatic(name), l.stringStatic(string(data[name]))}}
		list.Elems = append(list.Elems, record)
	}
	table := &Global{Symbol: l.unique(l.prefix+"_files", "embedded files"), Type: arr, Init: list, ReadOnly: true}
	count := l.intConst(arr.Len)
	slice := l.sliceOf(elem)
	init := &StaticList{Typ: slice, Elems: []Static{&GlobalAddr{Global: table}, count, count}}
	index := &Global{Symbol: l.unique(l.prefix+"_index", "embedded file index"), Type: slice, Init: init, ReadOnly: true}
	l.prog.Globals = append(l.prog.Globals, table, index)
	g.Init = &StaticList{Typ: g.Type, Elems: []Static{&GlobalAddr{Global: index}}}
}
