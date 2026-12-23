package cgen_test

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/cgen"
	"github.com/rm4n0s/varemara/internal/lower"
)

// TestStrictParts compares a whole file of strict C with a golden file, one with the
// parts that a program seldom has: types without a size whose alignment counts,
// slices and dynamic arrays that name their elements, two of them made of
// themselves and one there twice, a constant that two packages declare, the results of functions of
// C as other types, and bytes that are too long for a string. Both C compilers take
// it, and what they check of the layouts is right. A file without atomic operations
// does not include their header.
// covers: VR-3137 VR-3140
func TestStrictParts(t *testing.T) {
	i64, i32, u8 := lower.Int64Type, lower.Int32Type, lower.Uint8Type
	u64 := lower.UintType
	empty := &lower.Struct{Name: "main_Empty"}
	list := func(n int64, elem lower.Type) lower.Type { return &lower.Array{Len: n, Elem: elem} }
	hollow := &lower.Struct{Name: "main_Hollow", Fields: []lower.Field{{Name: "a", Type: list(0, i64)}}}
	front := &lower.Struct{Name: "main_Front", Fields: []lower.Field{{Name: "a", Type: list(0, i64)}, {Name: "b", Type: u8}, {Name: "c", Type: i32}}}
	back := &lower.Struct{Name: "main_Back", Fields: []lower.Field{{Name: "a", Type: u8}, {Name: "b", Type: u8}, {Name: "c", Type: list(0, i64)}}}
	view := func(name string, elem lower.Type, dynamic bool) *lower.Struct {
		base := lower.SliceType
		if dynamic {
			base = lower.DynamicType
		}
		return &lower.Struct{Name: name, Elem: elem, Dynamic: dynamic, Fields: append([]lower.Field{{Name: "data", Type: &lower.Ptr{Elem: elem}}}, base.Fields[1:]...)}
	}
	itself := func(name string) *lower.Struct {
		st := view(name, nil, false)
		st.Elem, st.Fields[0].Type = st, &lower.Ptr{Elem: st}
		return st
	}
	// type Bush [][]Bush, whose two slices have the names of Tree's.
	bush, branch := itself("slice[main_Bush]"), view("slice[slice[main_Bush]]", nil, true)
	branch.Elem, branch.Fields[0].Type = bush, &lower.Ptr{Elem: bush}
	bush.Elem, bush.Fields[0].Type = branch, &lower.Ptr{Elem: branch}
	inner := view("slice[uint8]", u8, false)
	views := []*lower.Struct{view("slice[int64]", i64, false), view("slice[int64]", i64, false), view("dynamic[int64]", i64, true), view("slice[slice[uint8]]", inner, false),
		itself("slice[main_Tree]"), bush, view("slice[*]", lower.RawPtr, false), view("slice[**int64]", &lower.Ptr{Elem: &lower.Ptr{Elem: i64}}, false),
		view("slice[main_Back]", back, false), view("slice[func]", &lower.FuncPtr{}, false), view("slice[bool]", lower.BoolType, false), view("slice[[2]uint8]", list(2, u8), false),
	}

	f := &lower.Func{Symbol: "main_f", Name: "main.f", Export: "for_c", HasBody: true}
	params := []lower.Type{hollow, front, back, list(3, empty), list(0, i32)}
	for _, st := range views {
		params = append(params, st)
	}
	for _, typ := range params {
		f.Params = append(f.Params, &lower.Local{Name: fmt.Sprintf("p%d", len(f.Params)), Type: &lower.Ptr{Elem: typ}})
	}
	outside := func(name string, result lower.Type) *lower.Func {
		return &lower.Func{Symbol: "main_" + name, Name: "main." + name, Extern: name, Result: result}
	}
	raw, word := outside("near", lower.RawPtr), outside("count", u64)
	otherRaw, otherWord := outside("near", &lower.Ptr{Elem: i64}), outside("count", i64)
	funcs := []*lower.Func{raw, otherRaw, word, otherWord}
	for _, callee := range funcs {
		r := &lower.Local{Name: fmt.Sprintf("r%d", len(f.Locals)), Type: callee.Result}
		f.Locals = append(f.Locals, r)
		f.Body = append(f.Body, &lower.CallStmt{Dst: &lower.LocalRef{Local: r}, Fn: &lower.FuncAddr{Fn: callee}})
	}
	constant := func(symbol, extern string) *lower.Global {
		return &lower.Global{Symbol: symbol, Extern: extern, Type: i32}
	}
	globals := []*lower.Global{constant("one_limit", "limit"), constant("two_limit", "limit"), {Symbol: "main_own", Type: i32}, {Symbol: "main_other", Type: i32}}
	for _, v := range globals {
		n := &lower.Local{Name: fmt.Sprintf("n%d", len(f.Locals)), Type: i32}
		f.Locals = append(f.Locals, n)
		f.Body = append(f.Body, &lower.Assign{Dst: &lower.LocalRef{Local: n}, Src: &lower.Load{X: &lower.GlobalRef{Global: v}}})
	}
	data := []*lower.Data{{Symbol: "short", Bytes: bytes.Repeat([]byte("s"), 4095)}, {Symbol: "long", Bytes: bytes.Repeat([]byte("0123456789abcdef!"), 241)}} // 4097
	for _, d := range data {
		p := &lower.Local{Name: fmt.Sprintf("text%d", len(f.Locals)), Type: &lower.Ptr{Elem: u8}}
		f.Locals = append(f.Locals, p)
		f.Body = append(f.Body, &lower.Assign{Dst: &lower.LocalRef{Local: p}, Src: &lower.DataAddr{Data: d}})
	}
	types := append(append(lower.BuiltinStructs(), empty, hollow, front, back, inner, branch), views...)
	prog := &lower.Program{Types: types, Funcs: append(funcs, f), Globals: globals, Data: data}
	var out bytes.Buffer
	if err := cgen.Generate(&out, prog, cgen.Options{StrictC: true}); err != nil {
		t.Fatal(err)
	}
	compare(t, "../../testdata/cgen/strict_parts.c", out.String())
	if strings.Contains(out.String(), "stdatomic.h") {
		t.Error("the file includes the header of the atomic operations")
	}
	src := filepath.Join(t.TempDir(), "parts.c")
	if err := os.WriteFile(src, out.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, cc := range []string{"gcc", "clang"} {
		args := append(append(cgen.Flags(true), cgen.StrictWarnings(false)...), "-c", "-o", src+".o", src)
		if msgs, err := exec.Command(cc, args...).CombinedOutput(); err != nil {
			t.Errorf("%s: %v\n%s", cc, err, msgs)
		}
	}
}

// TestStrictReasons: where a pointer becomes one of another type, in a statement or in
// a start value, the line ends with the number of the reason in EXCEPTIONS.md, and
// where nothing is wrong by the rules it does not.
// covers: VR-3137
func TestStrictReasons(t *testing.T) {
	i64, i8 := lower.Int64Type, lower.Int8Type
	ptr := func(elem lower.Type) lower.Type { return &lower.Ptr{Elem: elem} }
	function := &lower.FuncPtr{}
	for _, tt := range []struct {
		to, from lower.Type
		why      lower.Why
		want     string
	}{
		{ptr(i8), ptr(i64), lower.WhyInterface, "to = (int8_t *)from; /* E-1 */"},
		{ptr(i8), ptr(i64), lower.WhyFunction, "to = (int8_t *)from; /* E-2 */"},
		{ptr(i8), ptr(i64), lower.WhyBlock, "to = (int8_t *)from; /* E-3 */"},
		{ptr(i8), ptr(i64), lower.WhySource, "to = (int8_t *)from; /* E-4 */"},
		{ptr(i8), ptr(i64), lower.WhyRuntime, "to = (int8_t *)from; /* E-5 */"},
		{ptr(i8), ptr(i64), lower.WhyBytes, "to = (int8_t *)from; /* E-6 */"},
		{ptr(i8), ptr(i64), lower.WhyArray, "to = (int8_t *)from; /* E-7 */"},
		{ptr(i8), ptr(i64), lower.WhyNothing, "to = (int8_t *)from; /* E-11 */"},
		{ptr(i8), lower.RawPtr, lower.WhySource, "to = (int8_t *)from; /* E-4 */"},
		{ptr(i8), ptr(i8), lower.WhySource, "to = (int8_t *)from;"},
		{lower.RawPtr, ptr(i64), lower.WhySource, "to = (void *)from;"},
		{lower.RawPtr, lower.UintType, lower.WhySource, "to = (void *)from; /* E-4 */"},
		{ptr(i8), lower.UintType, lower.WhySource, "to = (int8_t *)from; /* E-4 */"},
		{lower.UintType, ptr(i8), lower.WhySource, "to = (uint64_t)from;"},
		{function, lower.RawPtr, lower.WhyFunction, "to = (vr_fn_1)(uintptr_t)from; /* E-2 */"},
		{lower.RawPtr, function, lower.WhyFunction, "to = (void *)(uintptr_t)from; /* E-2 */ /* E-17 */"},
	} {
		to, from := &lower.Local{Name: "to", Type: tt.to}, &lower.Local{Name: "from", Type: tt.from}
		f := &lower.Func{Symbol: "main_f", Name: "main.f", Export: "for_c", HasBody: true, Params: []*lower.Local{from}, Locals: []*lower.Local{to},
			Body: []lower.Stmt{&lower.Assign{Dst: &lower.LocalRef{Local: to}, Src: &lower.Convert{To: tt.to, X: contents(from), Why: tt.why}}}}
		var out bytes.Buffer
		if err := cgen.Generate(&out, &lower.Program{Types: lower.BuiltinStructs(), Funcs: []*lower.Func{f}}, cgen.Options{StrictC: true}); err != nil {
			t.Fatal(err)
		}
		_, got, _ := strings.Cut(out.String(), "\n    to = ")
		if got, _, _ = strings.Cut("to = "+got, "\n"); got != tt.want {
			t.Errorf("a conversion of %s to %s is written\n%s\nwant\n%s", tt.from, tt.to, got, tt.want)
		}
	}

	number := &lower.Global{Symbol: "main_number", Type: i64}
	constant := &lower.Global{Symbol: "main_constant", Type: i64, ReadOnly: true}
	one := &lower.Global{Symbol: "main_one", Type: int8Array(1)}
	list, none := &lower.Global{Symbol: "main_list", Type: int8Array(3)}, &lower.Global{Symbol: "main_none", Type: int8Array(0)}
	table := &lower.Global{Symbol: "main_table", Type: int8Array(3), ReadOnly: true}
	run := &lower.Func{Symbol: "main_run", Name: "main.run", HasBody: true, Params: []*lower.Local{context()}, Body: []lower.Stmt{&lower.Return{}}}
	for _, tt := range []struct {
		typ  lower.Type
		init lower.Static
		want string
	}{
		{ptr(i64), &lower.GlobalAddr{Global: number}, "{&main_number};"},
		{lower.RawPtr, &lower.GlobalAddr{Global: number}, "{(void *)&main_number};"},
		{ptr(i8), &lower.GlobalAddr{Global: number}, "{(int8_t *)&main_number}; /* E-5 */"},
		{ptr(i64), &lower.GlobalAddr{Global: constant}, "{(int64_t *)&main_constant};"},
		{ptr(i8), &lower.GlobalAddr{Global: list}, "{&main_list.a[0]};"},
		{ptr(i8), &lower.GlobalAddr{Global: one}, "{&main_one.a[0]};"},
		{ptr(int8Array(3)), &lower.GlobalAddr{Global: list}, "{&main_list};"},
		{ptr(i8), &lower.GlobalAddr{Global: table}, "{(int8_t *)&main_table.a[0]};"},
		{ptr(i8), &lower.GlobalAddr{Global: none}, "{(int8_t *)&main_none}; /* E-5 */"},
		{ptr(i8), &lower.FuncAddr{Fn: run}, "{(int8_t *)(uintptr_t)main_run}; /* E-5 */ /* E-17 */"},
		{lower.RawPtr, &lower.FuncAddr{Fn: run}, "{(void *)(uintptr_t)main_run}; /* E-17 */"},
	} {
		box := &lower.Struct{Name: "main_Box", Fields: []lower.Field{{Name: "p", Type: tt.typ}}}
		v := &lower.Global{Symbol: "main_v", Type: box, Init: &lower.StaticList{Typ: box, Elems: []lower.Static{tt.init}}}
		into := &lower.Local{Name: "into", Type: box}
		f := &lower.Func{Symbol: "main_f", Name: "main.f", Export: "for_c", HasBody: true, Locals: []*lower.Local{into}, Body: []lower.Stmt{
			&lower.Assign{Dst: &lower.LocalRef{Local: into}, Src: &lower.Load{X: &lower.GlobalRef{Global: v}}}}}
		var out bytes.Buffer
		prog := &lower.Program{Types: append(lower.BuiltinStructs(), box), Funcs: []*lower.Func{run, f}, Globals: []*lower.Global{number, constant, one, list, none, table, v}}
		if err := cgen.Generate(&out, prog, cgen.Options{StrictC: true}); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(out.String(), "\nstatic main_Box main_v = "+tt.want+"\n") {
			t.Errorf("the variables are\n%s\nwant\n%s", out.String()[strings.Index(out.String(), "/* Constant"):], tt.want)
		}
	}
}
