package cgen_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/cgen"
	"github.com/rm4n0s/varemara/internal/lower"
)

// TestStrictThreads: the file threads.c of strict C has the functions that the
// program calls and no other.
// covers: VR-2082
func TestStrictThreads(t *testing.T) {
	all := []string{"vr_thread_start", "vr_sizeof_mutex", "vr_sizeof_cond"}
	tests := []struct {
		name  string
		calls []string
		want  []string // the functions that the file defines
	}{
		{"all", all, []string{"vr_thread_entry", "vr_thread_start", "vr_sizeof_mutex", "vr_sizeof_cond"}},
		{"a mutex", all[1:2], all[1:2]},
		{"a thread", all[:1], []string{"vr_thread_entry", "vr_thread_start"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := &lower.Program{Funcs: []*lower.Func{{Symbol: "main_main"}}}
			for _, name := range tt.calls {
				p.Funcs = append(p.Funcs, &lower.Func{Symbol: "runtime_x", Extern: name})
			}
			text := cgen.StrictThreads(p)
			if len(tt.calls) == len(all) && text != cgen.Threads {
				t.Errorf("a program that calls them all has another file:\n%s", text)
			}
			var got []string
			for _, line := range strings.Split(text, "\n") {
				if head, _, ok := strings.Cut(line, "("); ok && strings.HasSuffix(line, ") {") && line[0] != ' ' {
					got = append(got, strings.TrimPrefix(head[strings.LastIndex(head, " ")+1:], "*"))
				}
			}
			if strings.Join(got, " ") != strings.Join(tt.want, " ") {
				t.Errorf("the file defines %v, want %v", got, tt.want)
			}
			for _, name := range all {
				if want := strings.Contains(strings.Join(tt.calls, " "), name); strings.Contains(text, name) != want {
					t.Errorf("the file names %s: %v, want %v", name, !want, want)
				}
			}
			if strings.Contains(text, "\n\n\n") || strings.Contains(text, "*/\n\n") {
				t.Errorf("a function that is left out leaves its place or its comment:\n%s", text)
			}
			if strings.Count(text, "/*") != strings.Count(text, "*/") {
				t.Errorf("a comment is cut:\n%s", text)
			}
		})
	}
}

// TestStrictUsage: strict C has what the program uses, also what stands in the index
// of an element that is stored alone or in a small function that another small one
// calls, and what others find by a name. A variable that is only stored to, in parts
// too, is volatile.
// covers: VR-2082
func TestStrictUsage(t *testing.T) {
	i64 := lower.Int64Type
	global := func(name string, typ lower.Type) *lower.Global { return &lower.Global{Symbol: name, Type: typ} }
	pair, list, at, idle := global("main_pair", &lower.Struct{Name: "main_Pair", Fields: []lower.Field{{Name: "a", Type: i64}, {Name: "b", Type: i64}}}), global("main_list", int8Array(3)), global("main_at", i64), global("main_idle", i64)
	first, last := global("main_first", i64), global("main_last", i64)
	first.Names, last.EndNames = []string{"first_name"}, []string{"last_name"}
	ref := func(g *lower.Global) lower.Place { return &lower.GlobalRef{Global: g} }
	function := func(symbol, name string, body ...lower.Stmt) *lower.Func {
		return &lower.Func{Symbol: symbol, Name: name, HasBody: true, Params: []*lower.Local{context()}, Body: append(body, &lower.Return{})}
	}
	calls := func(f *lower.Func) lower.Stmt {
		return &lower.CallStmt{Fn: &lower.FuncAddr{Fn: f}, Args: []lower.Expr{&lower.Zero{Typ: lower.ContextPtr}}}
	}
	inner := function("bits_Inner", "math/bits.Inner")
	small := function("bits_Small", "math/bits.Small", calls(inner))
	block := function("sha_block", "crypto/sha.block", calls(small))
	never := function("main_never", "main.never")
	stores := []lower.Stmt{
		&lower.Assign{Dst: &lower.FieldOf{X: ref(pair), Index: 1}, Src: number(1)},
		&lower.Assign{Dst: &lower.IndexOf{X: ref(list), Index: &lower.Load{X: ref(at)}}, Src: &lower.Const{Typ: lower.Int8Type, Bits: 1}},
		&lower.If{Cond: &lower.Binary{Op: lower.Eq, X: number(4), Y: number(3)}, Then: []lower.Stmt{&lower.Panic{Kind: lower.IndexOutOfRange}}},
		calls(block),
	}
	start := function("main_begin", "main.begin", stores...)
	start.Params = append(start.Params, &lower.Local{Name: "argc", Type: lower.Int32Type}, &lower.Local{Name: "argv", Type: lower.RawPtr})
	forC := function("main_forC", "main.forC", stores...)
	forC.Params, forC.Export = nil, "for_c"
	for _, tt := range []struct {
		name    string
		part    cgen.Part
		root    *lower.Func
		has, no []string // definitions
	}{
		{"a whole program", cgen.Whole, start, []string{"static void sha_block(vr_ctx *ctx) {", "static void bits_Inner(vr_ctx *ctx) {", "static void bits_Small(vr_ctx *ctx) {", "static main_Pair volatile main_pair = ", "static vr_array_1 volatile main_list = ", "static int64_t main_at", "main_first", "main_last"}, []string{"main_never", "main_idle"}},
		{"functions for C", cgen.Whole, forC, []string{"static void sha_block(vr_ctx *ctx) {", "static void bits_Inner(vr_ctx *ctx) {", "static int64_t main_at", "main_first"}, []string{"main_never", "main_idle"}},
		{"the first file of two", cgen.Main, start, []string{"static int64_t main_at", "void sha_block(vr_ctx *ctx);"}, []string{"main_never", "main_idle", "bits_Inner", "bits_Small"}},
		{"the second file of two", cgen.Crypto, start, []string{"\nvoid sha_block(vr_ctx *ctx) {", "static void bits_Inner(vr_ctx *ctx) {", "static void bits_Small(vr_ctx *ctx) {"}, []string{"main_never", "main_idle", "main_at"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			prog := &lower.Program{Types: append(lower.BuiltinStructs(), pair.Type.(*lower.Struct)), Globals: []*lower.Global{pair, list, at, idle, first, last}, Funcs: []*lower.Func{inner, small, block, never, tt.root}}
			if tt.root == start {
				prog.Start = start
			}
			var out bytes.Buffer
			if err := cgen.Generate(&out, prog, cgen.Options{Main: tt.root == start, StrictC: true, Part: tt.part}); err != nil {
				t.Fatal(err)
			}
			code := out.String()[strings.Index(out.String(), "/* Types. */"):]
			for _, s := range tt.has {
				if !strings.Contains(code, s) {
					t.Errorf("the file does not have %q", s)
				}
			}
			for _, s := range tt.no {
				if strings.Contains(code, s) {
					t.Errorf("the file has %q", s)
				}
			}
			if t.Failed() {
				t.Log(code[strings.Index(code, "layout of vr_ctx"):])
			}
		})
	}
}
