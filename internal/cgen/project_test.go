package cgen

import (
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/source"
)

func TestPlanErrors(t *testing.T) {
	f := &lower.Func{Symbol: "missing", HasBody: true, Pos: 1}
	for _, tc := range []struct {
		prog lower.Program
		tag  string
	}{
		{lower.Program{Data: []*lower.Data{{Symbol: "clash"}, {Symbol: "clash"}}}, tagRepeatedDefinition},
		{lower.Program{Funcs: []*lower.Func{f}}, tagMissingDefinitionFile},
		{lower.Program{Start: f}, tagMissingEntry},
		{lower.Program{Inits: []*lower.Func{f}}, tagMissingInitializer},
		{lower.Program{Funcs: []*lower.Func{{Symbol: "caller", HasBody: true, Body: []lower.Stmt{&lower.CallStmt{Fn: &lower.FuncAddr{Fn: f}}}}}}, tagMissingReference},
	} {
		_, err := Plan(&tc.prog, nil, nil, Options{})
		appErr, ok := errors.FromError(err)
		if !ok {
			t.Fatalf("expected %s, got %v", tc.tag, err)
		}
		if appErr.Tag != tc.tag || !appErr.HasRoute("Plan."+tc.tag) {
			t.Errorf("unexpected route %s", appErr.Route())
		}
	}
}

func TestPlanReferences(t *testing.T) {
	set := source.NewSet()
	a := set.Add(&source.File{Name: "a.vare"})
	b := set.Add(&source.File{Name: "b.vare"})
	callee := &lower.Func{Symbol: "callee", HasBody: true, Pos: b.Pos(0)}
	exported := &lower.Func{Symbol: "api", Export: "api", HasBody: true, Pos: a.Pos(0)}
	other := &lower.Func{Symbol: "private", HasBody: true, Pos: a.Pos(0)}
	exported.Body = []lower.Stmt{&lower.CallStmt{Fn: &lower.FuncAddr{Fn: callee}}, &lower.CallStmt{Fn: &lower.FuncAddr{Fn: other}}}
	prog := &lower.Program{Funcs: []*lower.Func{callee, exported, other}}
	plan, err := Plan(prog, []Unit{{File: a, Path: "main/a.c"}, {File: b, Path: "main/b.c"}}, nil, Options{Set: set})
	if err != nil {
		t.Fatal(err)
	}
	if !plan.uses["main/a.c"][callee] || !plan.external[callee] || !plan.external[exported] || plan.external[other] {
		t.Error("cross-file and exported symbols must be visible, file-local symbols private")
	}
}
