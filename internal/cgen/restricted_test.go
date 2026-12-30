package cgen

import (
	"testing"

	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/source"
)

func TestHelperPolicy(t *testing.T) {
	for _, tc := range []struct {
		source     string
		restricted bool
	}{
		{"std/crypto/subtle/a.vare", true},
		{"std/crypto/crypto.vare", true},
		{"example.com/crypto/a.vare", false},
		{"std/cryptogram/a.vare", false},
	} {
		set := source.NewSet()
		file := set.Add(&source.File{Name: "a.vare"})
		other := set.Add(&source.File{Name: "b.vare"})
		helper := &lower.Func{Symbol: "generated", HasBody: true}
		call := []lower.Stmt{&lower.CallStmt{Fn: &lower.FuncAddr{Fn: helper}}}
		first := &lower.Func{Symbol: "first", HasBody: true, Pos: file.Pos(0), Body: call}
		second := &lower.Func{Symbol: "second", HasBody: true, Pos: other.Pos(0), Body: call}
		p, err := Plan(&lower.Program{Funcs: []*lower.Func{first, second, helper}}, []Unit{{Path: "dep/a.c", File: file, Source: tc.source}, {Path: "main/b.c", File: other, Source: "main/b.vare"}}, nil, Options{Set: set})
		if err != nil {
			t.Fatal(err)
		}
		if p.Restricted("dep/a.c") != tc.restricted || p.Restricted(p.Owner(helper)) != tc.restricted || p.Restricted("main/b.c") {
			t.Fatalf("incorrect classification for %s: %v", tc.source, p.restricted)
		}
	}
}
