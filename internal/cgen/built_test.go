package cgen_test

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/cgen"
	"github.com/rm4n0s/varemara/internal/cpu"
	"github.com/rm4n0s/varemara/internal/lower"
)

// The pieces that the programs of this file are built of.
var (
	int8Array = func(n int64) *lower.Array { return &lower.Array{Len: n, Elem: lower.Int8Type} }
	number    = func(n int64) lower.Expr { return &lower.Const{Typ: lower.Int64Type, Bits: uint64(n)} }
	contents  = func(l *lower.Local) lower.Expr { return &lower.Load{X: &lower.LocalRef{Local: l}} }
	addressOf = func(g *lower.Global) lower.Expr { return &lower.AddrOf{X: &lower.GlobalRef{Global: g}} }
	context   = func() *lower.Local { return &lower.Local{Name: "ctx", Type: lower.ContextPtr} }
)

// call calls f with a context when it takes one.
func call(f *lower.Func, ctx *lower.Local, args ...lower.Expr) lower.Stmt {
	if f.Extern == "" && f.Export == "" {
		args = append([]lower.Expr{contents(ctx)}, args...)
	}
	return &lower.CallStmt{Fn: &lower.FuncAddr{Fn: f}, Args: args}
}

// builtProgram is a program with the parts of a C file that a small one has
// seldom: every hook of the address sanitizer, a thread, a function for C, one
// with instructions of its own, functions of the packages under crypto and small
// ones that they use, and start values of every kind.
func builtProgram() *lower.Program {
	body := func(f *lower.Func, stmts ...lower.Stmt) *lower.Func {
		f.HasBody, f.Body = true, stmts
		return f
	}
	raw := func(name string) *lower.Local { return &lower.Local{Name: name, Type: lower.RawPtr} }
	word := func(name string) *lower.Local { return &lower.Local{Name: name, Type: lower.UintType} }

	poison := &lower.Func{Symbol: "runtime_poison", Name: "runtime.poison", Extern: lower.PoisonExtern, Params: []*lower.Local{raw("p"), word("n")}}
	unpoison := &lower.Func{Symbol: "runtime_unpoison", Name: "runtime.unpoison", Extern: lower.UnpoisonExtern, Params: []*lower.Local{raw("p"), word("n")}}
	active := &lower.Func{Symbol: "runtime_active", Name: "runtime.active", Extern: lower.SanitizedExtern, Result: lower.Int32Type}
	install := &lower.Func{Symbol: "runtime_install", Name: "runtime.install", Extern: lower.InstallExtern}
	jump := &lower.Func{Symbol: "runtime_save", Name: "runtime.save", Extern: "_setjmp", Result: lower.Int32Type, Params: []*lower.Local{raw("buf")}}
	spawn := &lower.Func{Symbol: "runtime_spawn", Name: "runtime.spawn", Extern: "vr_thread_start", Result: lower.Int32Type, Params: []*lower.Local{raw("arg")}}

	explain := body(&lower.Func{Symbol: "runtime_asanExplain", Name: "runtime.asanExplain", Params: []*lower.Local{
		context(), {Name: "text", Type: lower.BytePtr}, {Name: "addr", Type: lower.UintType}, {Name: "kind", Type: lower.BytePtr}}},
		&lower.Return{})
	threadMain := body(&lower.Func{Symbol: "runtime_threadMain", Name: "runtime.threadMain", Params: []*lower.Local{context(), raw("arg")}}, &lower.Return{})
	check := body(&lower.Func{Symbol: "runtime_panicCheck", Name: "runtime.panicCheck", Params: []*lower.Local{
		context(), {Name: "kind", Type: lower.Int32Type}, {Name: "a", Type: lower.IntType}, {Name: "b", Type: lower.IntType}, {Name: "c", Type: lower.IntType}}},
		&lower.Return{})

	// The functions of crypto, a small one that both files use, one that main
	// alone uses, and one that nothing does.
	x := func() *lower.Local { return &lower.Local{Name: "x", Type: lower.Int64Type} }
	small := func(symbol, name string) *lower.Func {
		p := x()
		return body(&lower.Func{Symbol: symbol, Name: name, Result: lower.Int64Type, Params: []*lower.Local{context(), p}},
			&lower.Return{Value: &lower.Binary{Op: lower.Add, X: contents(p), Y: number(1)}})
	}
	both, load := small("bits_Both", "math/bits.Both"), small("byteorder_Load", "internal/byteorder.Load")
	idle := small("bits_Idle", "math/bits.Idle")
	user := func(symbol, name string, uses ...*lower.Func) *lower.Func {
		ctx := context()
		f := &lower.Func{Symbol: symbol, Name: name, Params: []*lower.Local{ctx}}
		for _, u := range uses {
			var args []lower.Expr
			if len(u.Params) == 2 {
				args = []lower.Expr{number(1)}
			}
			f.HasBody, f.Body = true, append(f.Body, call(u, ctx, args...))
		}
		return body(f, append(f.Body, &lower.Return{})...)
	}
	block := user("sha_block", "crypto/sha.block", both, load)
	equal := user("crypto_Equal", "crypto.Equal")
	likely := user("cryptox_no", "cryptox.no") // no package of crypto
	wide := user("main_wide", "main.wide")
	wide.CPU, _ = cpu.Parse("avx2")
	forC := body(&lower.Func{Symbol: "main_forC", Name: "main.forC", Export: "c_name", Result: lower.Int64Type}, &lower.Return{Value: number(7)})

	// The variables.
	text := &lower.Data{Symbol: "text", Bytes: []byte("a\"?\n")}
	unused := &lower.Data{Symbol: "unused_text", Bytes: []byte("no")}
	pair := &lower.Struct{Name: "main_Pair", Fields: []lower.Field{{Name: "first", Type: int8Array(2)}, {Name: "second", Type: lower.Float64Type}}}
	tight := &lower.Struct{Name: "main_Tight", Packed: true, Fields: []lower.Field{{Name: "a", Type: lower.Int8Type}, {Name: "b", Type: lower.Int64Type}}}
	empty := &lower.Struct{Name: "main_Empty"}
	starts := &lower.Struct{Name: "main_Starts", Fields: []lower.Field{
		{Name: "text", Type: lower.BytePtr}, {Name: "other", Type: lower.RawPtr}, {Name: "run", Type: lower.RawPtr},
		{Name: "pair", Type: pair}, {Name: "list", Type: int8Array(3)}, {Name: "last", Type: lower.BoolType}}}
	counter := &lower.Global{Symbol: "main_counter", Type: lower.Int64Type, Names: []string{"first_name"}, EndNames: []string{"end_name"}}
	pairs := &lower.Global{Symbol: "main_pairs", Type: pair}
	tights := &lower.Global{Symbol: "main_tights", Type: tight}
	none := &lower.Global{Symbol: "main_none", Type: empty}
	list := &lower.Global{Symbol: "main_list", Type: int8Array(3), ReadOnly: true, Init: &lower.StaticList{Typ: int8Array(3), Elems: []lower.Static{
		&lower.Const{Typ: lower.Int8Type, Bits: 1}, nil, &lower.Const{Typ: lower.Int8Type, Bits: 1<<64 - 2}}}}
	start := &lower.Global{Symbol: "main_start", Type: starts, Init: &lower.StaticList{Typ: starts, Elems: []lower.Static{
		&lower.DataAddr{Data: text}, &lower.GlobalAddr{Global: counter}, &lower.FuncAddr{Fn: threadMain}, nil, nil, &lower.Const{Typ: lower.BoolType, Bits: 1}}}}
	constant := &lower.Global{Symbol: "main_constant", Type: lower.Int32Type, Extern: "vr_const_1"}
	unread := &lower.Global{Symbol: "main_unread", Type: lower.Int32Type}
	forgotten := &lower.Global{Symbol: "main_forgotten", Type: lower.Int32Type}

	ctx := context()
	rt0 := &lower.Func{Symbol: "runtime_rt0", Name: "runtime.rt0", Params: []*lower.Local{ctx, {Name: "argc", Type: lower.Int32Type}, raw("argv")}}
	rt0.Locals = []*lower.Local{{Name: "n", Type: lower.Int32Type}, {Name: "m", Type: lower.Int64Type}}
	value := func(g *lower.Global) lower.Expr { return &lower.Load{X: &lower.GlobalRef{Global: g}} }
	body(rt0,
		call(poison, ctx, contents(rt0.Params[2]), &lower.Const{Typ: lower.UintType, Bits: 8}),
		call(unpoison, ctx, contents(rt0.Params[2]), &lower.Const{Typ: lower.UintType, Bits: 8}),
		&lower.CallStmt{Dst: &lower.LocalRef{Local: rt0.Locals[0]}, Fn: &lower.FuncAddr{Fn: active}},
		call(install, ctx),
		&lower.CallStmt{Dst: &lower.LocalRef{Local: rt0.Locals[0]}, Fn: &lower.FuncAddr{Fn: jump}, Args: []lower.Expr{contents(rt0.Params[2])}},
		&lower.CallStmt{Dst: &lower.LocalRef{Local: rt0.Locals[0]}, Fn: &lower.FuncAddr{Fn: spawn}, Args: []lower.Expr{contents(rt0.Params[2])}},
		call(block, ctx), call(equal, ctx), call(likely, ctx), call(wide, ctx), call(both, ctx, number(2)),
		&lower.Atomic{Op: lower.RegisterLoad, Dst: &lower.LocalRef{Local: rt0.Locals[1]}, Addr: addressOf(counter)},
		&lower.Atomic{Op: lower.RegisterStore, Addr: addressOf(counter), Args: []lower.Expr{contents(rt0.Locals[1])}},
		&lower.Assign{Dst: &lower.LocalRef{Local: rt0.Locals[0]}, Src: value(constant)},
		&lower.Assign{Dst: &lower.GlobalRef{Global: unread}, Src: contents(rt0.Locals[0])},
		&lower.If{Cond: &lower.Load{X: &lower.FieldOf{X: &lower.GlobalRef{Global: start}, Index: 5}}, Then: []lower.Stmt{
			&lower.Assign{Dst: &lower.GlobalRef{Global: tights}, Src: &lower.Zero{Typ: tight}},
			&lower.Assign{Dst: &lower.LocalRef{Local: rt0.Locals[1]}, Src: &lower.Load{X: &lower.FieldOf{X: &lower.GlobalRef{Global: tights}, Index: 1}}},
			&lower.Assign{Dst: &lower.GlobalRef{Global: pairs}, Src: value(pairs)},
		}},
		&lower.Panic{Kind: lower.IndexOutOfRange, Args: []lower.Expr{contents(rt0.Locals[1]), &lower.Convert{To: lower.IntType,
			X: &lower.Load{X: &lower.IndexOf{X: &lower.GlobalRef{Global: list}, Index: number(2)}}}}},
	)
	return &lower.Program{
		Types:      append(lower.BuiltinStructs(), pair, tight, empty, starts),
		Globals:    []*lower.Global{start, counter, pairs, tights, none, list, constant, unread, forgotten},
		Funcs:      []*lower.Func{poison, unpoison, active, install, jump, spawn, explain, threadMain, check, both, load, idle, block, equal, likely, wide, forC, rt0},
		Data:       []*lower.Data{text, unused},
		Start:      rt0,
		Check:      check,
		Thread:     threadMain,
		AsanReport: explain,
	}
}

// builtFiles are the files that builtProgram is written as, each with its golden
// file testdata/cgen/built_<name>.c, which has what stands behind the prelude.
var builtFiles = []struct {
	name string
	opts cgen.Options
	has  []string // of the preludes, besides the first
}{
	{"plain", cgen.Options{Main: true}, []string{"#define VR_X86(X)", "#define VR_INT_HELPERS("}},
	{"main", cgen.Options{Main: true, Part: cgen.Main}, []string{"#define VR_X86(X)", "#define VR_INT_HELPERS("}},
	{"crypto", cgen.Options{Main: true, Part: cgen.Crypto}, []string{"#define VR_X86(X)", "#define VR_INT_HELPERS("}},
	{"strict", cgen.Options{Main: true, StrictC: true}, nil},
	{"strict_address", cgen.Options{Main: true, StrictC: true, Sanitizer: cgen.Address}, nil},
	{"strict_thread", cgen.Options{Main: true, StrictC: true, Sanitizer: cgen.Thread}, nil},
	{"strict_main", cgen.Options{Main: true, StrictC: true, Part: cgen.Main}, nil},
	{"strict_crypto", cgen.Options{Main: true, StrictC: true, Part: cgen.Crypto}, nil},
	{"checked", cgen.Options{Main: true, Checked: true}, nil},
	{"checked_main", cgen.Options{Main: true, Checked: true, Part: cgen.Main}, nil},
	{"checked_crypto", cgen.Options{Main: true, Checked: true, Part: cgen.Crypto}, nil},
}

// TestBuiltProgram compares the files of builtProgram with their golden ones, and
// builds them with gcc and clang: a hook has the functions of the sanitizer
// only in a build that has it, a file defines what is its own and declares what it
// uses of the other, and what nothing uses is not in strict C.
// covers: VR-1580 VR-2082
func TestBuiltProgram(t *testing.T) {
	needCCs(t)
	for _, f := range builtFiles {
		t.Run(f.name, func(t *testing.T) {
			t.Parallel()
			prog := builtProgram()
			if (f.opts.StrictC || f.opts.Checked) && f.opts.Sanitizer != cgen.Address {
				prog.AsanReport = nil // lower.Options.Correlate comes with that sanitizer alone
			}
			var out bytes.Buffer
			if err := cgen.Generate(&out, prog, f.opts); err != nil {
				t.Fatal(err)
			}
			head, code, _ := strings.Cut(out.String(), "/* Types. */\n")
			for _, mark := range []string{"#define VR_X86(X)", "#define VR_INT_HELPERS(", "vr_cpu_features", "#define VR_VECTOR("} {
				if want := slices.Contains(f.has, mark); strings.Contains(head, mark) != want {
					t.Errorf("the head of the file has %q: %t, want %t", mark, !want, want)
				}
			}
			compare(t, filepath.Join("../../testdata/cgen", "built_"+f.name+".c"), code)
			if testing.Short() {
				return // the text alone
			}
			src := filepath.Join(t.TempDir(), "a.c")
			if err := os.WriteFile(src, out.Bytes(), 0o600); err != nil {
				t.Fatal(err)
			}
			for _, cc := range []string{"gcc", "clang"} {
				args := append(append([]string{}, cgen.Flags(f.opts.StrictC || f.opts.Checked)...), "-O1", "-c", "-o", src+"."+cc+".o", src)
				if f.opts.StrictC || f.opts.Checked {
					args = append(args, cgen.StrictWarnings(true)...)
				}
				if f.opts.Checked {
					args = append(args, cgen.CheckedWarnings()...)
				}
				if out, err := exec.Command(cc, args...).CombinedOutput(); err != nil {
					t.Errorf("%s: %v\n%s", cc, err, out)
				}
			}
		})
	}
}

// TestTypesFound: a type that one expression alone names is defined, wherever in a
// program the expression stands.
func TestTypesFound(t *testing.T) {
	var next int64 = 1000
	probe := func() lower.Expr { // nil, as a pointer to an array that nothing else names
		next++
		return &lower.Const{Typ: &lower.Ptr{Elem: int8Array(next)}}
	}
	at := func() lower.Place { return &lower.Deref{Ptr: probe()} }
	element := func(x lower.Place) lower.Place { return &lower.IndexOf{X: x, Index: number(0)} }
	list := func(stmts ...lower.Stmt) []lower.Stmt { return stmts }
	noted := &lower.Func{Symbol: "pkg_noted", Name: "pkg.noted"}
	label := &lower.Label{Name: "l", Used: true}
	stmts := func() []lower.Stmt {
		return []lower.Stmt{
			&lower.Assign{Dst: element(at()), Src: probe()},
			&lower.CallStmt{Dst: element(at()), Fn: &lower.FuncAddr{Fn: noted}, Args: []lower.Expr{probe(), probe()}},
			&lower.CallStmt{Fn: probe()},
			&lower.Atomic{Op: lower.AtomicSwap, Dst: element(at()), Addr: probe(), Args: []lower.Expr{probe()}},
			&lower.Atomic{Op: lower.AtomicStore, Addr: probe(), Args: []lower.Expr{probe()}},
			&lower.If{Cond: probe(), Then: list(&lower.Assign{Dst: at(), Src: probe()}), Else: list(&lower.Assign{Dst: at(), Src: probe()})},
			&lower.Loop{Label: label, Body: list(&lower.Assign{Dst: at(), Src: probe()})},
			&lower.Block{Label: label, Stmts: list(&lower.Assign{Dst: at(), Src: probe()})},
			&lower.Panic{Kind: lower.IndexOutOfRange, Args: []lower.Expr{probe(), probe()}},
			&lower.Assign{Dst: at(), Src: &lower.Unary{Op: lower.Not, X: probe()}},
			&lower.Assign{Dst: at(), Src: &lower.Binary{Op: lower.Eq, X: probe(), Y: probe()}},
			&lower.Assign{Dst: at(), Src: &lower.Convert{To: probe().Type(), X: probe()}},
			&lower.Assign{Dst: at(), Src: &lower.Load{X: &lower.IndexOf{X: at(), Index: probe()}}},
			&lower.Assign{Dst: at(), Src: &lower.AddrOf{X: at()}},
			&lower.Assign{Dst: at(), Src: &lower.Zero{Typ: probe().Type().(*lower.Ptr).Elem}},
			&lower.VecStore{Ptr: probe(), X: probe()},
			&lower.VecStore{Ptr: probe(), X: probe(), Len: probe()},
			&lower.Assign{Dst: at(), Src: &lower.Load{X: &lower.VecElem{X: at(), Index: probe()}}},
			&lower.Return{},
			&lower.Return{Value: probe()},
		}
	}
	first := next + 1
	f := &lower.Func{Symbol: "pkg_f", Name: "pkg.f", HasBody: true, Result: probe().Type(),
		Params: []*lower.Local{context(), {Name: "p", Type: probe().Type()}, {Name: "f", Type: &lower.FuncPtr{Params: []lower.Type{probe().Type()}, Result: probe().Type()}}},
		Locals: []*lower.Local{{Name: "l", Type: probe().Type()}}, Body: stmts()}
	prog := &lower.Program{
		Funcs:      []*lower.Func{noted, f},
		Globals:    []*lower.Global{{Symbol: "pkg_g", Type: probe().Type()}},
		CallShapes: []*lower.FuncPtr{{Params: []lower.Type{probe().Type()}, Result: probe().Type()}},
	}
	var out bytes.Buffer
	if err := cgen.Generate(&out, prog, cgen.Options{}); err != nil {
		t.Fatal(err)
	}
	for n := first; n <= next; n++ {
		if want := fmt.Sprintf("    int8_t a[%d];\n", n); strings.Count(out.String(), want) != 1 {
			t.Errorf("the C has %d definitions of the array of %d elements, want 1", strings.Count(out.String(), want), n)
		}
	}
}

// TestBuiltParts: what is in the C, how many times, for programs that differ from
// the smallest one in one thing.
func TestBuiltParts(t *testing.T) {
	fn := func(symbol string, stmts ...lower.Stmt) *lower.Func {
		return &lower.Func{Symbol: symbol, Name: "main." + symbol, HasBody: true, Params: []*lower.Local{context()}, Body: append(stmts, &lower.Return{})}
	}
	foreign := func(extern string) *lower.Func {
		return &lower.Func{Symbol: extern, Name: "main." + extern, Extern: extern}
	}
	explain := func() *lower.Func {
		f := fn("explain")
		f.Params = append(f.Params, &lower.Local{Name: "text", Type: lower.BytePtr}, &lower.Local{Name: "addr", Type: lower.UintType}, &lower.Local{Name: "kind", Type: lower.BytePtr})
		return f
	}
	// program is one that starts with a function of the statements given.
	program := func(more *lower.Program, stmts ...lower.Stmt) *lower.Program {
		start := fn("start", stmts...)
		start.Params = append(start.Params, &lower.Local{Name: "argc", Type: lower.Int32Type}, &lower.Local{Name: "argv", Type: lower.RawPtr})
		more.Start, more.Funcs = start, append(more.Funcs, start)
		return more
	}
	strict, address := cgen.Options{Main: true, StrictC: true}, cgen.Options{Main: true, StrictC: true, Sanitizer: cgen.Address}
	checked, plain := cgen.Options{Main: true, Checked: true}, cgen.Options{Main: true}
	ints := &lower.Vec{Elem: lower.Int32Type, N: 4}
	reported := func() *lower.Program {
		install, report := foreign(lower.InstallExtern), explain()
		return program(&lower.Program{Funcs: []*lower.Func{install, report}, AsanReport: report}, call(install, nil))
	}
	text := func(n int) *lower.Program {
		data := &lower.Data{Symbol: "text", Bytes: bytes.Repeat([]byte("a"), n)}
		at := &lower.Local{Name: "at", Type: lower.BytePtr}
		prog := program(&lower.Program{Data: []*lower.Data{data}}, &lower.Assign{Dst: &lower.LocalRef{Local: at}, Src: &lower.DataAddr{Data: data}})
		prog.Start.Locals = []*lower.Local{at}
		return prog
	}
	local := func(typ lower.Type, more *lower.Program) *lower.Program {
		more = program(more)
		more.Start.Locals = []*lower.Local{{Name: "l", Type: typ}}
		return more
	}
	held := &lower.Struct{Name: "main_held", Vec: ints, Fields: []lower.Field{{Name: "e", Type: &lower.Array{Len: 4, Elem: lower.Int32Type}}}}
	named := &lower.Struct{Name: "puts", Fields: []lower.Field{{Name: "a", Type: lower.Int8Type}}}
	reads := func(prog *lower.Program) *lower.Program { // the start reads each global, and has a number for it
		l := &lower.Local{Name: "l", Type: lower.Int32Type}
		prog = program(prog)
		prog.Start.Locals = []*lower.Local{l}
		for _, v := range prog.Globals {
			prog.Start.Body = append([]lower.Stmt{&lower.Assign{Dst: &lower.LocalRef{Local: l}, Src: &lower.Load{X: &lower.GlobalRef{Global: v}}}}, prog.Start.Body...)
		}
		return prog
	}
	for _, tt := range []struct {
		name string
		prog *lower.Program
		opts cgen.Options
		text string
		want int
	}{
		{"a report without the sanitizer", reported(), strict, "__asan_set_error_report_callback", 0},
		{"a report with the sanitizer", reported(), address, "    __asan_set_error_report_callback(vr_asan_report);", 1},
		{"no report, plain", program(&lower.Program{}, call(foreign(lower.InstallExtern), nil)), plain, "__asan_set_error_report_callback", 0},
		{"a function to install, and nothing to report", func() *lower.Program {
			install := foreign(lower.InstallExtern)
			return program(&lower.Program{Funcs: []*lower.Func{install}}, call(install, nil))
		}(), plain, "void vr_asan_install(void) {}", 1},
		{"the same with the sanitizer in strict C", func() *lower.Program {
			install := foreign(lower.InstallExtern)
			return program(&lower.Program{Funcs: []*lower.Func{install}}, call(install, nil))
		}(), address, "static void vr_asan_install(void) {}", 1},
		{"a hook that nothing calls", func() *lower.Program {
			active := foreign(lower.SanitizedExtern)
			return program(&lower.Program{Funcs: []*lower.Func{foreign(lower.PoisonExtern), active}}, call(active, nil))
		}(), strict, "static void vr_asan_poison(", 0},
		{"the hook beside it", func() *lower.Program {
			active := foreign(lower.SanitizedExtern)
			return program(&lower.Program{Funcs: []*lower.Func{foreign(lower.PoisonExtern), active}}, call(active, nil))
		}(), strict, "static int32_t vr_asan_active(void) {", 1},
		{"a program without a function", &lower.Program{}, cgen.Options{}, "/* Functions. */", 0},
		{"a program with one", program(&lower.Program{}), plain, "/* Functions. */", 1},
		{"a function without a parameter", local(&lower.FuncPtr{}, &lower.Program{}), plain, "typedef void (*vr_fn_1)(void);", 1},
		{"a string that a literal holds", text(4095), strict, `"` + strings.Repeat("a", 4095) + `"`, 1},
		{"a string that is too long for one", text(4096), strict, strings.Repeat("a", 4096), 0},
		{"the same in the C of gcc and clang", text(4096), plain, `"` + strings.Repeat("a", 4096) + `"`, 1},
		{"the address of a string", text(4), plain, "    at = (uint8_t *)text;", 1},
		{"a vector that one type alone names", local(ints, &lower.Program{}), plain, "#define VR_VECTOR(", 1},
		{"a vector that one expression alone has", program(&lower.Program{}, &lower.Assign{Dst: &lower.Deref{Ptr: &lower.Const{Typ: &lower.Ptr{Elem: lower.UintType}}},
			Src: &lower.VecBits{X: &lower.VecSplat{Typ: ints, X: &lower.Const{Typ: lower.Int32Type}}}}), plain, "#define VR_VECTOR(", 1},
		{"no vector", program(&lower.Program{}), plain, "#define VR_VECTOR(", 0},
		{"the elements of a vector", local(held, &lower.Program{Types: []*lower.Struct{held}}), plain, "struct __attribute__((aligned(16))) main_held {", 1},
		{"the warning about them", local(held, &lower.Program{Types: []*lower.Struct{held}}), plain, "-Wpsabi", 2},
		{"no warning without them", program(&lower.Program{}), plain, "-Wpsabi", 0},
		{"a type with the name of a function of C", func() *lower.Program {
			puts := foreign("puts")
			prog := local(named, &lower.Program{Types: []*lower.Struct{named}, Funcs: []*lower.Func{puts}})
			prog.Start.Body = append([]lower.Stmt{call(puts, nil)}, prog.Start.Body...)
			return prog
		}(), strict, "struct puts_ {", 1},
		{"a type and a variable of one name", local(named, &lower.Program{Types: []*lower.Struct{named}, Globals: []*lower.Global{{Symbol: "puts", Type: lower.Int32Type}}}),
			plain, "int32_t puts_ = (int32_t)0;", 1},
		{"a thread without a function that starts one", func() *lower.Program {
			main := fn("threadMain")
			main.Params = append(main.Params, &lower.Local{Name: "arg", Type: lower.RawPtr})
			return program(&lower.Program{Funcs: []*lower.Func{main}, Thread: main})
		}(), checked, "void vr_thread_main(void *arg) {", 0},
		{"a constant of C with two variables", reads(&lower.Program{Globals: []*lower.Global{
			{Symbol: "main_a", Type: lower.Int32Type, Extern: "vr_const_1"}, {Symbol: "main_b", Type: lower.Int32Type, Extern: "vr_const_1"}}}),
			strict, "extern int32_t vr_const_1;", 1},
		{"the end of a large variable", program(&lower.Program{Globals: []*lower.Global{{Symbol: "main_large", Type: int8Array(123), EndNames: []string{"large_end"}}}}),
			plain, `.set large_end, main_large + 123"`, 1},
		{"a check in a function without a context", func() *lower.Program {
			forC := &lower.Func{Symbol: "main_forC", Name: "main.forC", Export: "for_c", HasBody: true, Body: []lower.Stmt{
				&lower.Panic{Kind: lower.IndexOutOfRange, Args: []lower.Expr{number(1), number(1)}}}}
			return program(&lower.Program{Funcs: []*lower.Func{fn("before"), forC}})
		}(), plain, "    vr_panic(NULL, ", 1},
		{"a call by an address", program(&lower.Program{Funcs: []*lower.Func{func() *lower.Func {
			frame := &lower.Struct{Name: "runtime_CallFrame", Fields: []lower.Field{{Name: "fn", Type: lower.RawPtr}, {Name: "shape", Type: lower.IntType}, {Name: "words", Type: lower.RawPtr},
				{Name: "a", Type: lower.IntType}, {Name: "b", Type: lower.IntType}, {Name: "c", Type: lower.IntType}, {Name: "d", Type: lower.IntType}, {Name: "e", Type: lower.IntType}}}
			f := foreign(lower.ReflectCallExtern)
			f.Params = []*lower.Local{{Name: "ctx", Type: lower.RawPtr}, {Name: "fr", Type: &lower.Ptr{Elem: frame}}}
			return f
		}()}}), plain, "/* A call by the address of a function (SPEC §16.4)", 1},
		{"no call by an address", program(&lower.Program{}), plain, "/* A call by the address of a function (SPEC §16.4)", 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			if err := cgen.Generate(&out, tt.prog, tt.opts); err != nil {
				t.Fatal(err)
			}
			if got := strings.Count(out.String(), tt.text); got != tt.want {
				_, code, _ := strings.Cut(out.String(), "/* Types. */\n")
				t.Errorf("the C has %d times %.80q, want %d:\n%.6000s", got, tt.text, tt.want, code)
			}
		})
	}
}

// TestLocalsRead: a parameter whose value or address stands anywhere in a function
// has no "(void)" there, and one that C sees no use of has one: that it is only
// written to, that what is stored through it has no size, and that it is the
// address of something without a size.
func TestLocalsRead(t *testing.T) {
	ints := &lower.Vec{Elem: lower.Int32Type, N: 4}
	empty := &lower.Struct{Name: "main_Empty"}
	list := int8Array(4)
	f := &lower.Func{Symbol: "main_f", Name: "main.f", HasBody: true, Params: []*lower.Local{context()}}
	n := 0
	param := func(kind string, typ lower.Type) *lower.Local {
		n++
		p := &lower.Local{Name: fmt.Sprintf("%s%d", kind, n), Type: typ}
		f.Params = append(f.Params, p)
		return p
	}
	read := func(typ lower.Type) lower.Expr { return contents(param("read", typ)) }
	num := func() lower.Expr { return read(lower.Int64Type) }
	place := func(typ lower.Type) lower.Place { return &lower.Deref{Ptr: read(&lower.Ptr{Elem: typ})} }
	local := func(l *lower.Local) lower.Place { return &lower.LocalRef{Local: l} }
	callee := &lower.Func{Symbol: "main_g", Name: "main.g", Result: lower.Int64Type, Params: []*lower.Local{context(), {Name: "n", Type: lower.Int64Type}}}
	none := &lower.Func{Symbol: "main_none", Name: "main.none", Result: empty, Params: []*lower.Local{context()}}
	label := &lower.Label{Name: "l", Used: true}
	f.Body = []lower.Stmt{
		&lower.Assign{Dst: place(lower.Int64Type), Src: num()},
		&lower.Assign{Dst: local(param("written", lower.Int64Type)), Src: &lower.Unary{Op: lower.Neg, X: num()}},
		&lower.Assign{Dst: &lower.IndexOf{X: local(param("written", list)), Index: num()}, Src: &lower.Const{Typ: lower.Int8Type}},
		&lower.Assign{Dst: place(lower.Int8Type), Src: &lower.Load{X: &lower.IndexOf{X: local(param("read", list)), Index: num()}}},
		&lower.Assign{Dst: place(lower.Int32Type), Src: &lower.Load{X: &lower.VecElem{X: local(param("read", ints)), Index: num()}}},
		&lower.Assign{Dst: &lower.VecElem{X: local(param("written", ints)), Index: num()}, Src: &lower.Const{Typ: lower.Int32Type}},
		&lower.Assign{Dst: place(lower.Int64Type), Src: &lower.Binary{Op: lower.Add, X: num(), Y: num()}},
		&lower.Assign{Dst: place(lower.UintType), Src: &lower.Convert{To: lower.UintType, X: num()}},
		&lower.Assign{Dst: place(ints), Src: &lower.VecSplat{Typ: ints, X: read(lower.Int32Type)}},
		&lower.Assign{Dst: place(&lower.Ptr{Elem: lower.Int64Type}), Src: &lower.AddrOf{X: local(param("read", lower.Int64Type))}},
		&lower.Assign{Dst: &lower.Deref{Ptr: contents(param("written", &lower.Ptr{Elem: empty}))}, Src: &lower.Zero{Typ: empty}},
		&lower.CallStmt{Dst: place(lower.Int64Type), Fn: &lower.FuncAddr{Fn: callee}, Args: []lower.Expr{contents(f.Params[0]), num()}},
		&lower.CallStmt{Fn: read(&lower.FuncPtr{Params: []lower.Type{lower.ContextPtr}}), Args: []lower.Expr{contents(f.Params[0])}},
		&lower.CallStmt{Dst: &lower.IndexOf{X: &lower.Deref{Ptr: contents(param("written", &lower.Ptr{Elem: &lower.Array{Len: 2, Elem: empty}}))}, Index: contents(param("written", lower.Int64Type))},
			Fn: &lower.FuncAddr{Fn: none}, Args: []lower.Expr{contents(f.Params[0])}},
		&lower.Atomic{Op: lower.AtomicSwap, Dst: place(lower.Int64Type), Addr: read(&lower.Ptr{Elem: lower.Int64Type}), Args: []lower.Expr{num()}},
		&lower.VecStore{Ptr: read(&lower.Ptr{Elem: lower.Int32Type}), X: read(ints)},
		&lower.VecStore{Ptr: read(&lower.Ptr{Elem: lower.Int32Type}), X: read(ints), Len: num()},
		&lower.If{Cond: read(lower.BoolType), Then: []lower.Stmt{&lower.Assign{Dst: place(lower.Int64Type), Src: num()}}, Else: []lower.Stmt{&lower.Assign{Dst: place(lower.Int64Type), Src: num()}}},
		&lower.Loop{Label: label, Body: []lower.Stmt{&lower.Assign{Dst: place(lower.Int64Type), Src: num()}, &lower.Break{Label: label}}},
		&lower.Block{Label: &lower.Label{Name: "b"}, Stmts: []lower.Stmt{&lower.Assign{Dst: place(lower.Int64Type), Src: num()}}},
		&lower.Assign{Dst: place(&lower.Ptr{Elem: empty}), Src: contents(param("written", &lower.Ptr{Elem: empty}))}, // read, but it points to nothing
		&lower.Panic{Kind: lower.IndexOutOfRange, Args: []lower.Expr{num(), num()}},
		&lower.Return{Value: &lower.Load{X: &lower.IndexOf{X: &lower.Deref{Ptr: contents(param("written", &lower.Ptr{Elem: &lower.Array{Len: 2, Elem: empty}}))}, Index: contents(param("written", lower.Int64Type))}}},
	}
	f.Result = empty
	var out bytes.Buffer
	if err := cgen.Generate(&out, &lower.Program{Types: append(lower.BuiltinStructs(), empty), Funcs: []*lower.Func{callee, none, f}}, cgen.Options{}); err != nil {
		t.Fatal(err)
	}
	for _, p := range f.Params {
		want := 0
		if strings.HasPrefix(p.Name, "written") {
			want = 1
		}
		if got := strings.Count(out.String(), "    (void)"+p.Name+";\n"); got != want {
			t.Errorf("the function has %d times (void)%s, want %d", got, p.Name, want)
		}
	}
	if t.Failed() {
		t.Log(out.String()[strings.Index(out.String(), "/* Functions. */"):])
	}
}

// TestStartValues: how the start value of a variable is written, for gcc and clang
// and in strict C, where a part without a size is not there.
func TestStartValues(t *testing.T) {
	list := func(typ lower.Type, elems ...lower.Static) *lower.StaticList {
		return &lower.StaticList{Typ: typ, Elems: elems}
	}
	small := func(n int64) lower.Static { return &lower.Const{Typ: lower.Int8Type, Bits: uint64(n)} }
	structOf := func(name string, types ...lower.Type) *lower.Struct {
		st := &lower.Struct{Name: name}
		for i, typ := range types {
			st.Fields = append(st.Fields, lower.Field{Name: "f" + strconv.Itoa(i), Type: typ})
		}
		return st
	}
	empty := structOf("main_Empty")
	pair := structOf("main_Pair", int8Array(2), lower.BoolType)
	hollow := structOf("main_Hollow", empty, lower.Int8Type, empty)
	outer := structOf("main_Outer", hollow, empty, pair)
	bytesPtr := &lower.Ptr{Elem: lower.Int8Type}
	view := &lower.Struct{Name: "slice", Elem: lower.Int8Type, Fields: []lower.Field{{Name: "data", Type: bytesPtr}, {Name: "len", Type: lower.IntType}, {Name: "cap", Type: lower.IntType}}}
	holder := structOf("main_Holder", view)
	numbers := &lower.Global{Symbol: "main_numbers", Type: int8Array(3)}
	vector := &lower.Vec{Elem: lower.Int8Type, N: 16}
	half := &lower.Vec{Elem: lower.Int8Type, N: 2}
	noList := structOf("main_NoList", int8Array(0), lower.Int8Type)
	lanes := structOf("main_Lanes", vector, lower.Int8Type)
	run := &lower.Func{Symbol: "main_run", Name: "main.run", HasBody: true, Params: []*lower.Local{context()}, Body: []lower.Stmt{&lower.Return{}}}
	start := &lower.Func{Symbol: "main_begin", Name: "main.begin", HasBody: true, Params: []*lower.Local{context(), {Name: "argc", Type: lower.Int32Type}, {Name: "argv", Type: lower.RawPtr}}}
	for _, tt := range []struct {
		name          string
		typ           lower.Type
		init          lower.Static
		plain, strict string
	}{
		{"no size", empty, list(empty), "{}", ""},
		{"parts without a size", hollow, list(hollow, nil, small(3), nil), "{{}, (int8_t)3, {}}", "{(int8_t)3}"},
		{"a part with a value that has no size", hollow, list(hollow, list(empty), small(3), list(empty)), "{{}, (int8_t)3, {}}", "{(int8_t)3}"},
		{"structs without a value", outer, list(outer, nil, nil, nil), "{{{}, (int8_t)0, {}}, {}, {{{(int8_t)0}}, false}}", "{{(int8_t)0}, {{{(int8_t)0}}, false}}"},
		{"an array", int8Array(2), list(int8Array(2), small(1), nil), "{{(int8_t)1, (int8_t)0}}", "{{(int8_t)1, (int8_t)0}}"},
		{"an array of nothing", &lower.Array{Len: 0, Elem: lower.Int8Type}, list(&lower.Array{Len: 0, Elem: lower.Int8Type}), "{{}}", ""},
		{"a slice by the type of its elements", holder, list(holder, list(lower.SliceType, &lower.GlobalAddr{Global: numbers}, &lower.Const{Typ: lower.IntType, Bits: 3}, &lower.Const{Typ: lower.IntType, Bits: 3})),
			"", "{{&main_numbers.a[0], INT64_C(3), INT64_C(3)}}"},
		{"a function", structOf("main_Run", lower.RawPtr, lower.Int8Type), list(structOf("main_Run", lower.RawPtr, lower.Int8Type), &lower.FuncAddr{Fn: run}, small(1)), "{(void *)main_run, (int8_t)1}", "{(void *)(uintptr_t)main_run, (int8_t)1}"},
		{"a vector", lanes, list(lanes, nil, small(1)), "{{0}, (int8_t)1}", ""},
		{"a vector with an element that is zero", half, list(half, small(1), nil), "{(int8_t)1, (int8_t)0}", ""},
		{"an array of nothing in a struct", noList, list(noList, nil, small(1)), "{{}, (int8_t)1}", "{(int8_t)1}"},
	} {
		for _, strict := range []bool{false, true} {
			want := tt.plain
			if strict {
				want = tt.strict
			}
			if want == "" {
				continue // that C has no such variable
			}
			t.Run(fmt.Sprintf("%s, strict %t", tt.name, strict), func(t *testing.T) {
				v := &lower.Global{Symbol: "main_v", Type: tt.typ, Init: tt.init}
				begin := *start
				l := &lower.Local{Name: "l", Type: tt.typ}
				begin.Locals = []*lower.Local{l}
				begin.Body = []lower.Stmt{call(run, begin.Params[0]), &lower.Assign{Dst: &lower.LocalRef{Local: l}, Src: &lower.Load{X: &lower.GlobalRef{Global: v}}}, &lower.Return{}}
				prog := &lower.Program{Types: append(lower.BuiltinStructs(), view), Globals: []*lower.Global{numbers, v}, Funcs: []*lower.Func{run, &begin}, Start: &begin}
				var out bytes.Buffer
				if err := cgen.Generate(&out, prog, cgen.Options{Main: true, StrictC: strict}); err != nil {
					t.Fatal(err)
				}
				_, line, _ := strings.Cut(out.String(), " main_v = ")
				if line, _, _ = strings.Cut(line, ";"); line != want {
					t.Errorf("the start value is %s, want %s", line, want)
				}
			})
		}
	}
}

// TestNumbersAndCalls compares the C of the operations on one number, of the wide
// product, and of a call by an address (SPEC §24.6) for every kind of parameter and
// of result, with a golden file for gcc and clang and one for strict C, and builds
// both.
// covers: VR-1572
func TestNumbersAndCalls(t *testing.T) {
	needCCs(t)
	smallInt := func(signed bool, bits int) lower.Type { return &lower.Int{Bits: bits, Signed: signed} }
	pair := &lower.Struct{Name: "main_Pair", Fields: []lower.Field{{Name: "a", Type: lower.Int64Type}, {Name: "b", Type: lower.Float64Type}}}
	empty := &lower.Struct{Name: "main_Empty"}
	wide := &lower.Vec{Elem: lower.Float64Type, N: 4}
	program := func(vectors bool) *lower.Program {
		prog := &lower.Program{Types: append(lower.BuiltinStructs(), pair, empty)}
		// A function that works out one value of its parameters.
		op := func(name string, typ, result lower.Type, value func(x, y lower.Expr) lower.Expr) {
			ctx, x, y := context(), &lower.Local{Name: "x", Type: typ}, &lower.Local{Name: "y", Type: typ}
			prog.Funcs = append(prog.Funcs, &lower.Func{Symbol: "main_" + name, Name: "main." + name, HasBody: true, Result: result,
				Params: []*lower.Local{ctx, x, y}, Body: []lower.Stmt{&lower.Return{Value: value(contents(x), contents(y))}}})
		}
		unary := func(op lower.Op) func(x, y lower.Expr) lower.Expr {
			return func(x, _ lower.Expr) lower.Expr { return &lower.Unary{Op: op, X: x} }
		}
		op("length", lower.UintType, lower.UintType, unary(lower.BitLen))
		op("zeros", lower.UintType, lower.UintType, unary(lower.TrailingZeros))
		op("root", lower.Float64Type, lower.Float64Type, unary(lower.Sqrt))
		for _, bits := range []int{8, 16, 32, 64} {
			for _, signed := range []bool{true, false} {
				typ, name := smallInt(signed, bits), fmt.Sprintf("%d_%t", bits, signed)
				op("minus"+name, typ, typ, unary(lower.Neg))
				op("turn"+name, typ, typ, unary(lower.Compl))
				op("without"+name, typ, typ, func(x, y lower.Expr) lower.Expr { return &lower.Binary{Op: lower.AndNot, X: x, Y: y} })
				for _, b := range []struct {
					name string
					op   lower.Op
				}{{"plus", lower.Add}, {"times", lower.Mul}, {"left", lower.Shl}, {"right", lower.Shr}} {
					op(b.name+name, typ, typ, func(x, y lower.Expr) lower.Expr { return &lower.Binary{Op: b.op, X: x, Y: y} })
				}
				for _, width := range []int{8, 16, 32, 64} {
					if to := smallInt(true, width); width != bits || !signed {
						op(fmt.Sprintf("to%d_%s", width, name), typ, to, func(x, _ lower.Expr) lower.Expr { return &lower.Convert{To: to, X: x} })
					}
				}
				if to := smallInt(false, 32); bits < 32 {
					op("grown"+name, typ, to, func(x, _ lower.Expr) lower.Expr { return &lower.Convert{To: to, X: x} })
				}
				if to := smallInt(true, 32); bits < 32 && !signed {
					op("turned_after32_"+name, typ, to, func(x, _ lower.Expr) lower.Expr {
						return &lower.Unary{Op: lower.Compl, X: &lower.Convert{To: to, X: x}}
					})
				}
				if to := smallInt(true, 64); bits < 64 && !signed {
					op("turned_after"+name, typ, to, func(x, _ lower.Expr) lower.Expr {
						return &lower.Unary{Op: lower.Compl, X: &lower.Convert{To: to, X: x}}
					})
				}
			}
		}
		op("high", lower.UintType, lower.UintType, func(x, y lower.Expr) lower.Expr { return &lower.Binary{Op: lower.MulHigh, X: x, Y: y} })
		// The three values of a panic are int64_t.
		ctx, low, high := context(), &lower.Local{Name: "low", Type: lower.Int64Type}, &lower.Local{Name: "high", Type: lower.UintType}
		prog.Funcs = append(prog.Funcs, &lower.Func{Symbol: "main_stop", Name: "main.stop", HasBody: true, Params: []*lower.Local{ctx, low, high}, Body: []lower.Stmt{
			&lower.Panic{Kind: lower.IndexOutOfRange, Args: []lower.Expr{contents(low), contents(high)}}}})
		op("differ", lower.BoolType, lower.BoolType, func(x, y lower.Expr) lower.Expr { return &lower.Binary{Op: lower.Xor, X: x, Y: y} })

		frame := &lower.Struct{Name: "runtime_CallFrame", Fields: []lower.Field{{Name: "Fn", Type: lower.RawPtr}, {Name: "Shape", Type: lower.UintType}, {Name: "N", Type: lower.UintType},
			{Name: "Words", Type: lower.RawPtr}, {Name: "Classes", Type: lower.RawPtr}, {Name: "Ret", Type: lower.UintType}, {Name: "RetF", Type: lower.UintType}}}
		prog.Types = append(prog.Types, frame)
		prog.Funcs = append(prog.Funcs, &lower.Func{Symbol: "runtime_call", Name: "runtime.call", Extern: lower.ReflectCallExtern,
			Params: []*lower.Local{{Name: "ctx", Type: lower.RawPtr}, {Name: "fr", Type: &lower.Ptr{Elem: frame}}}})
		types := []lower.Type{lower.Int64Type, smallInt(true, 8), smallInt(false, 16), lower.BoolType, lower.BytePtr, lower.Float64Type, &lower.Float{Bits: 32}, pair, empty}
		if vectors {
			types = append(types, wide)
		}
		all := []lower.Type{lower.ContextPtr, lower.RawPtr}
		prog.CallShapes = append(prog.CallShapes, &lower.FuncPtr{Params: all}, &lower.FuncPtr{Params: append(slices.Clone(all), types...)})
		for _, typ := range types {
			prog.CallShapes = append(prog.CallShapes, &lower.FuncPtr{Params: append(slices.Clone(all), typ), Result: typ})
		}
		return prog
	}
	for _, strict := range []bool{false, true} {
		name := "numbers.c"
		if strict {
			name = "numbers_strict.c"
		}
		t.Run(name, func(t *testing.T) {
			var out bytes.Buffer
			if err := cgen.Generate(&out, program(!strict), cgen.Options{StrictC: strict}); err != nil {
				t.Fatal(err)
			}
			_, code, _ := strings.Cut(out.String(), "/* Functions. */\n")
			compare(t, "../../testdata/cgen/"+name, code)
			if testing.Short() {
				return // the text alone
			}
			src := filepath.Join(t.TempDir(), "a.c")
			if err := os.WriteFile(src, out.Bytes(), 0o600); err != nil {
				t.Fatal(err)
			}
			for _, cc := range []string{"gcc", "clang"} {
				args := append(cgen.Flags(strict), "-O1", "-c", "-o", src+"."+cc+".o", src)
				if strict {
					args = append(args, cgen.StrictWarnings(true)...)
				}
				if out, err := exec.Command(cc, args...).CombinedOutput(); err != nil {
					t.Errorf("%s: %v\n%s", cc, err, out)
				}
			}
		})
	}
}

// TestLinkageOfCalls: the function that makes a call by an address is one of its own
// file in strict C, when nothing outside of it calls it.
// covers: VR-2082
func TestLinkageOfCalls(t *testing.T) {
	frame := &lower.Struct{Name: "runtime_CallFrame", Fields: []lower.Field{{Name: "Fn", Type: lower.RawPtr}, {Name: "Shape", Type: lower.UintType}, {Name: "N", Type: lower.UintType},
		{Name: "Words", Type: lower.RawPtr}, {Name: "Classes", Type: lower.RawPtr}, {Name: "Ret", Type: lower.UintType}, {Name: "RetF", Type: lower.UintType}}}
	caller := &lower.Func{Symbol: "runtime_call", Name: "runtime.call", Extern: lower.ReflectCallExtern,
		Params: []*lower.Local{{Name: "ctx", Type: lower.RawPtr}, {Name: "fr", Type: &lower.Ptr{Elem: frame}}}}
	start := &lower.Func{Symbol: "main_begin", Name: "main.begin", HasBody: true, Params: []*lower.Local{context(), {Name: "argc", Type: lower.Int32Type}, {Name: "argv", Type: lower.RawPtr}}}
	start.Locals = []*lower.Local{{Name: "fr", Type: frame}}
	start.Body = []lower.Stmt{call(caller, nil, contents(start.Params[2]), &lower.AddrOf{X: &lower.LocalRef{Local: start.Locals[0]}}), &lower.Return{}}
	for _, tt := range []struct {
		strict bool
		want   string
	}{{false, "\nvoid runtime_call(void *ctx, runtime_CallFrame *fr) {\n"}, {true, "\nstatic void vr_reflect_call(void *ctx, runtime_CallFrame *fr) {\n"}} {
		var out bytes.Buffer
		if err := cgen.Generate(&out, &lower.Program{Types: append(lower.BuiltinStructs(), frame), Funcs: []*lower.Func{caller, start}, Start: start,
			CallShapes: []*lower.FuncPtr{{Params: []lower.Type{lower.ContextPtr, lower.RawPtr}}}}, cgen.Options{Main: true, StrictC: tt.strict}); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(out.String(), tt.want) {
			t.Errorf("strict %t: the C does not have %q:\n%s", tt.strict, tt.want, out.String()[strings.Index(out.String(), "/* Functions. */"):])
		}
	}
}

// TestCPUCheck compares the file of C that a program with -cpu starts with, with
// a golden file.
func TestCPUCheck(t *testing.T) {
	need, unknown := cpu.Parse("avx2,aes")
	if len(unknown) != 0 {
		t.Fatalf("no features: %q", unknown)
	}
	compare(t, "../../testdata/cgen/cpu_check.c", cgen.CPUCheck(need))
}

// TestFlags: the flags of the C compilers, word for word (SPEC §16.5, §22.11).
func TestFlags(t *testing.T) {
	for _, tt := range []struct {
		name string
		got  []string
		want string
	}{
		{"Flags(false)", cgen.Flags(false), "-std=c11 -Wall -Wextra -Werror -Wno-overflow -Wno-type-limits -Wno-tautological-compare -fwrapv -fno-strict-aliasing -ffp-contract=off -fno-math-errno " +
			"-fno-builtin-malloc -fno-builtin-calloc -fno-builtin-realloc -fno-builtin-aligned_alloc -fno-builtin-free"},
		{"Flags(true)", cgen.Flags(true), "-std=c11 -pedantic-errors -Wall -Wextra -Werror -Wconversion -Wsign-conversion -Wmissing-prototypes -fno-strict-aliasing -ffp-contract=off -fno-builtin"},
		{"StrictWarnings(false)", cgen.StrictWarnings(false), "-Wno-unknown-warning-option -Wno-infinite-recursion -Wno-dangling-pointer -Wno-type-limits -Wno-tautological-compare"},
		{"StrictWarnings(true)", cgen.StrictWarnings(true), "-Wno-unknown-warning-option -Wno-infinite-recursion -Wno-dangling-pointer -Wno-type-limits -Wno-tautological-compare " +
			"-Wno-stringop-overflow -Wno-stringop-overread -Wno-array-bounds -Wno-nonnull -Wno-return-local-addr -Wno-return-stack-address"},
	} {
		if got := strings.Join(tt.got, " "); got != tt.want {
			t.Errorf("%s = %s, want %s", tt.name, got, tt.want)
		}
	}
}
