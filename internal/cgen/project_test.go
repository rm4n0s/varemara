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
	unused := &lower.Func{Symbol: "unused", HasBody: true, Pos: b.Pos(0)}
	prog.Funcs = append(prog.Funcs, unused)
	for _, strict := range []bool{false, true} {
		plan, err := Plan(prog, []Unit{{File: a, Path: "main/a.c"}, {File: b, Path: "main/b.c"}}, nil, Options{Set: set, StrictC: strict})
		if err != nil {
			t.Fatal(err)
		}
		if !plan.uses["main/a.c"][callee] || !plan.external[callee] || !plan.external[exported] || plan.external[other] {
			t.Error("cross-file and exported symbols must be visible, file-local symbols private")
		}
		if plan.g.written(unused) == strict || !plan.g.written(callee) || plan.g.linkage(callee) != "" || plan.g.linkage(other) != "static " {
			t.Errorf("wrong reachability or linkage, strict=%v", strict)
		}
	}
}

// FlowTrace isolates statement selection from the change to separate
// compilation. It keeps the legacy runtime, prelude and external linkage.
func (p *Project) FlowTrace() string {
	return p.g.render(func(w *generator) {
		w.set = nil
		project := *p
		project.external = map[any]bool{}
		for s := range w.symbols {
			project.external[s] = true
		}
		w.project = &project
		w.file()
	})
}
