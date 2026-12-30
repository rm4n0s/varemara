package cgen

import (
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/source"
)

func headerFixture(t *testing.T, edit bool) map[string]string {
	t.Helper()
	set := source.NewSet()
	first := set.Add(&source.File{Name: "a.vare"})
	second := set.Add(&source.File{Name: "b.vare"})
	integer := &lower.Int{Bits: 32, Signed: true}
	a := &lower.Struct{Name: "Node"}
	b := &lower.Struct{Name: "Other"}
	a.Fields = []lower.Field{{Name: "next", Type: &lower.Ptr{Elem: b}}}
	b.Fields = []lower.Field{{Name: "prev", Type: &lower.Ptr{Elem: a}}}
	list := &lower.Array{Len: 3, Elem: a}
	pair := &lower.Struct{Name: "Pair", Fields: []lower.Field{{Name: "nodes", Type: list}, {Name: "data", Type: &lower.Vec{N: 4, Elem: integer}}}}
	callback := &lower.FuncPtr{Params: []lower.Type{&lower.Ptr{Elem: b}}, Result: integer}
	extra := &lower.Struct{Name: "Private", Fields: []lower.Field{{Name: "n", Type: integer}}}
	external := &lower.Func{Symbol: "wrapped", Extern: "foreign", Params: []*lower.Local{{Name: "ptr", Type: lower.RawPtr}}}
	f := &lower.Func{Symbol: "shared", HasBody: true, Pos: first.Pos(0), Params: []*lower.Local{
		{Name: "p", Type: pair}, {Name: "call", Type: callback}, {Name: "first", Type: &lower.Ptr{Elem: integer}}, {Name: "second", Type: &lower.Ptr{Elem: b}},
	}}
	caller := &lower.Func{Symbol: "caller", HasBody: true, Pos: second.Pos(0), Locals: []*lower.Local{{Name: "other", Type: b}},
		Body: []lower.Stmt{&lower.CallStmt{Fn: &lower.FuncAddr{Fn: f}}, &lower.CallStmt{Fn: &lower.FuncAddr{Fn: external}}}}
	if edit {
		caller.Locals = append(caller.Locals, &lower.Local{Name: "scratch", Type: extra})
	}
	prog := &lower.Program{Types: []*lower.Struct{a, b, pair, extra}, Funcs: []*lower.Func{f, caller, external}}
	project, err := Plan(prog, []Unit{{File: first, Path: "main/a.c"}, {File: second, Path: "main/b.c"}}, nil, Options{Set: set})
	if err != nil {
		t.Fatal(err)
	}
	return project.Headers()
}

// covers: VR-3486
func TestProjectHeaders(t *testing.T) {
	headers := headerFixture(t, false)
	changed := headerFixture(t, true)
	for name, text := range headers {
		if name != privateHeader("main/b.c") && changed[name] != text {
			t.Errorf("%s changed after a private edit", name)
		}
		if strings.Contains(text, "struct Private {") || strings.Contains(text, "caller(") {
			t.Errorf("private name leaked into %s", name)
		}
	}
	api := headers["main/main.h"]
	if !strings.Contains(api, "shared(") || strings.Contains(api, "wrapped(") || strings.Contains(api, "struct Other {") {
		t.Errorf("package declarations:\n%s", api)
	}
	priv := headers[privateHeader("main/b.c")]
	if !strings.Contains(priv, "wrapped(") || !strings.Contains(priv, "struct Other {") || !strings.Contains(priv, "<main/main.h>") {
		t.Errorf("private header:\n%s", priv)
	}
	dir := t.TempDir()
	names := slices.Sorted(maps.Keys(headers))
	for _, name := range names {
		dest := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dest, []byte(headers[name]), 0644); err != nil {
			t.Fatal(err)
		}
	}
	var cases [][]string
	for _, name := range names {
		cases = append(cases, []string{name}, []string{name, name})
	}
	cases = append(cases, slices.Clone(names))
	slices.Reverse(names)
	cases = append(cases, names)
	cc, err := exec.LookPath("clang")
	if err != nil {
		cc, err = exec.LookPath("gcc")
	}
	if err != nil {
		t.Skip("no C compiler available")
	}
	for _, order := range cases {
		t.Run(strings.Join(order, "+"), func(t *testing.T) {
			t.Parallel()
			var text strings.Builder
			for _, name := range order {
				text.WriteString("#include <" + name + ">\n")
			}
			cmd := exec.Command(cc, append(Flags(false), "-I", dir, "-fsyntax-only", "-x", "c", "-")...)
			cmd.Stdin = strings.NewReader(text.String())
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("%v\n%s", err, out)
			}
		})
	}
}

// A pointer can use a forward declaration until the code advances it
// by an element. Only the unit doing arithmetic needs the full layout.
// covers c: VR-3486
func TestPointerArithmeticHeader(t *testing.T) {
	set := source.NewSet()
	file := set.Add(&source.File{Name: "advance.vare"})
	elem := &lower.Struct{Name: "Item", Fields: []lower.Field{{Name: "id", Type: lower.Int64Type}}}
	ptr := &lower.Ptr{Elem: elem}
	arg := &lower.Local{Name: "p", Type: ptr}
	for _, advance := range []bool{false, true} {
		var result lower.Expr = &lower.Load{X: &lower.LocalRef{Local: arg}}
		if advance {
			result = &lower.Binary{Op: lower.PtrAdd, X: result, Y: &lower.Const{Typ: lower.Int64Type, Bits: 1}}
		}
		fn := &lower.Func{Symbol: "advance", HasBody: true, Pos: file.Pos(0), Params: []*lower.Local{arg}, Result: ptr,
			Body: []lower.Stmt{&lower.Return{Value: result}}}
		prog := &lower.Program{Types: []*lower.Struct{elem}, Funcs: []*lower.Func{fn}}
		const unit = "main/advance.c"
		project, err := Plan(prog, []Unit{{File: file, Path: unit}}, nil, Options{Set: set})
		if err != nil {
			t.Fatal(err)
		}
		header := project.Headers()[privateHeader(unit)]
		if strings.Contains(header, "struct Item {") != advance {
			t.Errorf("advance=%v, unexpected layout in header:\n%s", advance, header)
		}
	}
}
