package cgen

import (
	"strings"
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

// A store names its destination without reading it. The index and a global
// whose address escapes must still count as reads.
func TestProjectWriteOnlyGlobals(t *testing.T) {
	set := source.NewSet()
	file := set.Add(&source.File{Name: "main.vare"})
	at := file.Pos(0)
	sink := &lower.Global{Symbol: "sink", Type: lower.Int64Type}
	index := &lower.Global{Symbol: "idx", Type: lower.Int64Type}
	escaped := &lower.Global{Symbol: "escaped", Type: lower.Int64Type}
	list := &lower.Global{Symbol: "slots", Type: &lower.Array{Len: 2, Elem: lower.Int64Type}}
	ptr := &lower.Global{Symbol: "ptr", Type: &lower.Ptr{Elem: lower.Int64Type}}
	ref := func(v *lower.Global) lower.Place { return &lower.GlobalRef{Global: v} }
	fn := &lower.Func{Symbol: "save", Export: "save", HasBody: true, Pos: at, Body: []lower.Stmt{
		&lower.Assign{Dst: ref(sink), Src: &lower.Const{Typ: lower.Int64Type, Bits: 1}},
		&lower.Assign{Dst: &lower.IndexOf{X: ref(list), Index: &lower.Load{X: ref(index)}}, Src: &lower.Const{Typ: lower.Int64Type}},
		&lower.Assign{Dst: ref(ptr), Src: &lower.AddrOf{X: ref(escaped)}},
	}}
	prog := &lower.Program{Globals: []*lower.Global{sink, index, escaped, list, ptr}, Funcs: []*lower.Func{fn}}
	pos := map[*lower.Global]source.Pos{sink: at, index: at, escaped: at, list: at, ptr: at}
	for _, strict := range []bool{false, true} {
		project, err := Plan(prog, []Unit{{File: file, Path: "main/main.c"}}, pos, Options{Set: set, StrictC: strict})
		if err != nil {
			t.Fatal(err)
		}
		for v, want := range map[*lower.Global]bool{sink: true, list: true, ptr: true, index: false, escaped: false} {
			if got := project.g.unread(v); got != want || project.external[v] {
				t.Errorf("strict=%v, %s: unread=%v, want %v, external=%v", strict, v.Symbol, got, want, project.external[v])
			}
		}
	}
}

// A callback defined by the test driver can also be used from another
// unit. Its own file has no package header to declare it before use.
func TestSupportPrototype(t *testing.T) {
	set := source.NewSet()
	driver := set.Add(&source.File{Name: "test.vare"})
	src := set.Add(&source.File{Name: "other.vare"})
	callback := &lower.Func{Symbol: "callback", HasBody: true, Pos: driver.Pos(0)}
	caller := &lower.Func{Symbol: "caller", Export: "caller", HasBody: true, Pos: src.Pos(0),
		Body: []lower.Stmt{&lower.CallStmt{Fn: &lower.FuncAddr{Fn: callback}}}}
	prog := &lower.Program{Funcs: []*lower.Func{caller, callback}}
	const file = "support/test.c"
	for _, strict := range []bool{false, true} {
		project, err := Plan(prog, []Unit{{File: driver, Path: file}, {File: src, Path: "main/other.c"}}, nil, Options{Set: set, StrictC: strict})
		if err != nil {
			t.Fatal(err)
		}
		text, _ := project.Render(file, false)
		if !strings.Contains(text, "void callback(void);") {
			t.Errorf("missing callback prototype, strict=%v:\n%s", strict, text)
		}
	}
}

func TestEmptyGlobalStore(t *testing.T) {
	set := source.NewSet()
	file := set.Add(&source.File{Name: "empty.vare"})
	empty := &lower.Struct{Name: "Empty"}
	v := &lower.Global{Symbol: "nobody", Type: empty}
	store := &lower.Assign{Dst: &lower.GlobalRef{Global: v}, Src: &lower.Zero{Typ: empty}}
	fn := &lower.Func{Symbol: "store", HasBody: true, Pos: file.Pos(0), Body: []lower.Stmt{store}}
	prog := &lower.Program{Types: []*lower.Struct{empty}, Globals: []*lower.Global{v}, Funcs: []*lower.Func{fn}}
	project, err := Plan(prog, []Unit{{File: file, Path: "main/empty.c"}}, map[*lower.Global]source.Pos{v: file.Pos(0)}, Options{Set: set})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(project.g.linkage(v), "unused") {
		t.Error("the store disappears, leaving an unused private definition")
	}
}
