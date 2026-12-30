package lower_test

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/parser"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/types"
)

var update = flag.Bool("update", false, "rewrite the golden files")

// lowerPath parses, checks and lowers the package at path, which must
// have no diagnostic, and returns the dump of its lowered form.
func lowerPath(t *testing.T, path string, opts lower.Options) string {
	t.Helper()
	prog, _ := lowerProgram(t, path, opts)
	var out bytes.Buffer
	if err := lower.Dump(&out, prog); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func lowerProgram(t *testing.T, path string, opts lower.Options) (*lower.Program, *types.Result) {
	t.Helper()
	return lowerIn(t, source.NewSet(), path, opts)
}

// lowerIn is lowerProgram with the set that gets the file.
func lowerIn(t *testing.T, set *source.Set, path string, opts lower.Options) (*lower.Program, *types.Result) {
	t.Helper()
	var diags source.Diagnostics
	files, err := build.ParsePackage(path, set, &diags)
	if err != nil {
		t.Fatal(err)
	}
	var res *types.Result
	if diags.Len() == 0 {
		res = types.Check(files, set, &diags)
	}
	var prog *lower.Program
	if diags.Len() == 0 {
		prog, err = lower.Lower([]lower.Package{{Path: res.Pkg.Name(), Result: res}}, set, &diags, opts)
		if err != nil {
			t.Fatal(err)
		}
	}
	if diags.Len() != 0 {
		var msg bytes.Buffer
		diags.Sort(set)
		if err := diags.Print(&msg, set); err != nil {
			t.Fatal(err)
		}
		t.Fatalf("%s has diagnostics:\n%s", path, msg.String())
	}
	return prog, res
}

// lowerSource lowers one file given as text.
func lowerSource(t *testing.T, src string, opts lower.Options) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "a.vare")
	if err := os.WriteFile(path, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	return lowerPath(t, path, opts)
}

// TestGolden lowers every file of testdata/lower and compares the dump
// with the .lir file next to it.
func TestGolden(t *testing.T) {
	files, err := filepath.Glob("../../testdata/lower/*.vare")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("no file in testdata/lower")
	}
	for _, path := range files {
		t.Run(filepath.Base(path), func(t *testing.T) {
			got := lowerPath(t, path, lower.Options{})
			golden := strings.TrimSuffix(path, ".vare") + ".lir"
			if *update {
				if err := os.WriteFile(golden, []byte(got), 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			want, err := os.ReadFile(golden)
			if err != nil {
				t.Fatalf("%v (run the test with -update to write it)", err)
			}
			if got != string(want) {
				t.Errorf("the dump differs from %s:\n%s", golden, got)
			}
		})
	}
}

// TestEvaluationOrder is the test of SPEC §7.1 that the plan asks for:
// "f(a(), b()) + c()" calls a, b, f and c, in that order, each in a
// statement of its own.
func TestEvaluationOrder(t *testing.T) {
	src := `package main

func a() int { return 1 }
func b() int { return 2 }
func c() int { return 3 }
func f(x, y int) int { return x + y }

func order() int {
	return f(a(), b()) + c()
}
`
	path := filepath.Join(t.TempDir(), "a.vare")
	if err := os.WriteFile(path, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	prog, _ := lowerProgram(t, path, lower.Options{})
	var order *lower.Func
	for _, fn := range prog.Funcs {
		if fn.Symbol == "main_order" {
			order = fn
		}
	}
	if order == nil {
		t.Fatal("no function main_order")
	}
	var calls []string
	for _, s := range order.Body {
		if call, ok := s.(*lower.CallStmt); ok {
			calls = append(calls, call.Fn.(*lower.FuncAddr).Fn.Symbol)
		}
	}
	want := "main_a main_b main_f main_c"
	if got := strings.Join(calls, " "); got != want {
		t.Errorf("calls in the order %q, want %q", got, want)
	}
	if n := len(order.Body); n != 5 {
		t.Errorf("%d statements, want the four calls and the return", n)
	}
}

// TestOrderOfReads checks the part of SPEC §7.1 that Go leaves open: a
// variable that stands left of a call is read before the call runs.
func TestOrderOfReads(t *testing.T) {
	tests := []struct {
		name string
		body string
		want []string // lines of the dump, in this order
	}{
		{
			"an operand before a call",
			"return g + bump()",
			[]string{"t = @main_g", "t_1 = call main_bump(ctx)", "return (t + t_1)"},
		},
		{
			"an argument before a call",
			"return add(g, bump())",
			[]string{"t = @main_g", "t_1 = call main_bump(ctx)", "t_2 = call main_add(ctx, t, t_1)"},
		},
		{
			"the index of the left side before the right side",
			"arr[g] = bump()\n\treturn 0",
			[]string{"t = @main_g", "t_1 = call main_bump(ctx)", "@main_arr[t] = t_1"},
		},
		{
			"the pointer of the left side before the right side",
			"p.x = bump()\n\treturn 0",
			[]string{"t = @main_p", "t_1 = call main_bump(ctx)", "(*t).x = t_1"},
		},
		{
			"the left side of an operator with = is read before the right side",
			"g += bump()\n\treturn 0",
			[]string{"t = @main_g", "t_1 = call main_bump(ctx)", "@main_g = (t + t_1)"},
		},
		{
			"nothing is copied when no call follows",
			"return g + arr[1] + p.x",
			[]string{"return ((@main_g + @main_arr[1]) + (*@main_p).x)"},
		},
		{
			"a constant and a parameter need no copy",
			"return add(3, bump()) + n",
			[]string{"t = call main_bump(ctx)", "t_1 = call main_add(ctx, 3, t)", "return (t_1 + n)"},
		},
		{
			"a swap reads both before it writes",
			"g, n = n, g\n\treturn 0",
			[]string{"t = n", "t_1 = @main_g", "@main_g = t", "n = t_1"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := "package main\n\ntype P struct{ x int }\n\nvar g int\n\nvar arr [4]int\n\nvar p *P\n\n" +
				"func bump() int { g++; return g }\n\nfunc add(a, b int) int { return a + b }\n\n" +
				"func f(n int) int {\n\t" + tt.body + "\n}\n"
			dump := lowerSource(t, src, lower.Options{NoBoundsCheck: true})
			body := dump[strings.Index(dump, "func main_f("):]
			at := 0
			for _, line := range tt.want {
				i := strings.Index(body[at:], "\t"+line+"\n")
				if i < 0 {
					t.Fatalf("no line %q after the ones before it:\n%s", line, body)
				}
				at += i + len(line)
			}
		})
	}
}

// TestNoBoundsCheck checks that the option leaves out the checks of
// indexes and of slice bounds, and nothing else.
func TestNoBoundsCheck(t *testing.T) {
	src := `package main

func f(a [4]int, s []int, d [dynamic]int, text string, i, j int) int {
	t := s[i:j]
	u := d[i:j]
	d = d[:j]
	return a[i] + s[j] + t[0] + a[i]/j + d[i] + u[0] + int(text[i]) + len(text[i:j])
}
`
	with := lowerSource(t, src, lower.Options{})
	without := lowerSource(t, src, lower.Options{NoBoundsCheck: true})
	// An index of an array (twice), of two slices, of a dynamic array,
	// of a view of it and of a string; a slice expression of a slice, of
	// a dynamic array and of a string, and the statement that sets the
	// length of a dynamic array.
	for kind, want := range map[string]int{"panic IndexOutOfRange": 7, "SliceOutOfRange": 4} {
		if got := strings.Count(with, kind); got != want {
			t.Errorf("%d times %s in the dump with checks, want %d:\n%s", got, kind, want, with)
		}
		if strings.Contains(without, kind) {
			t.Errorf("%s in the dump without checks:\n%s", kind, without)
		}
	}
	if !strings.Contains(without, "panic DivideByZero") {
		t.Errorf("the check of the division is gone too:\n%s", without)
	}
}

// checkPackage checks one file as the package with the path given.
func checkPackage(t *testing.T, set *source.Set, name, src string) *types.Result {
	t.Helper()
	var diags source.Diagnostics
	file := set.Add(&source.File{Name: name, Content: []byte(src)})
	res := types.Check([]*ast.File{parser.ParseFile(file, &diags)}, set, &diags)
	if diags.Len() != 0 {
		t.Fatalf("%s has %d diagnostics", name, diags.Len())
	}
	return res
}

// TestNamesInC: a function or a variable whose symbol is the name in C of another
// function of the program gets a number behind it.
func TestNamesInC(t *testing.T) {
	set := source.NewSet()
	pkgs := []lower.Package{{Path: "a", Result: checkPackage(t, set, "a.vare", "package a\n\n//vare:export a_get\nfunc Get() int32 { return get() }\n\n"+
		"func get() int32 { return total + size() }\n\n//vare:export a_total\nfunc Total() int32 { return 1 }\n\nvar total int32\n\n"+
		"//vare:extern a_size\nfunc sizeInC() int32\n\nfunc size() int32 { return sizeInC() }\n\n//vare:export a_own\nfunc own() {}\n")}}
	var diags source.Diagnostics
	prog, err := lower.Lower(pkgs, set, &diags, lower.Options{})
	if err != nil || diags.Len() != 0 {
		t.Fatalf("%v, %d diagnostics", err, diags.Len())
	}
	symbols := map[string]string{}
	for _, fn := range prog.Funcs {
		symbols[fn.Name] = fn.Symbol
	}
	for _, g := range prog.Globals {
		if strings.HasPrefix(g.Symbol, "a_total") {
			symbols["a.total"] = g.Symbol
		}
	}
	for name, want := range map[string]string{"a.Get": "a_Get", "a.get": "a_get_1", "a.total": "a_total_1", "a.size": "a_size_1", "a.own": "a_own_1"} {
		if symbols[name] != want {
			t.Errorf("the symbol of %s is %q, want %q", name, symbols[name], want)
		}
	}
}

// TestSymbolClash checks the error of two things with one symbol: the
// path a/b gives the prefix a__b, and so does the package a for a name
// that starts with _b.
func TestSymbolClash(t *testing.T) {
	tests := []struct {
		name      string
		first     string // the package a/b
		second    string // the package a
		wantRoute string
		wantFirst string
	}{
		{
			"two functions",
			"package b\n\nfunc c() {}\n", "package a\n\nfunc _b_c() {}\n",
			"Lower->lowerer.declareFuncs->lowerer.declare.SymbolClash", "the function a/b.c",
		},
		{
			"two variables",
			"package b\n\nvar c int\n", "package a\n\nvar _b_c int\n",
			"Lower->lowerer.declareGlobals->lowerer.declare.SymbolClash", "the variable a/b.c",
		},
		{
			"a function and a variable",
			"package b\n\nfunc c() {}\n", "package a\n\nvar _b_c int\n",
			"Lower->lowerer.declareGlobals->lowerer.declare.SymbolClash", "the function a/b.c",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			set := source.NewSet()
			pkgs := []lower.Package{
				{Path: "a/b", Result: checkPackage(t, set, "b.vare", tt.first)},
				{Path: "a", Result: checkPackage(t, set, "a.vare", tt.second)},
			}
			var diags source.Diagnostics
			_, err := lower.Lower(pkgs, set, &diags, lower.Options{})
			appErr, ok := errors.FromError(err)
			if !ok {
				t.Fatalf("expected *errors.Error, got %T: %v", err, err)
			}
			if appErr.Tag != lower.TagSymbolClash {
				t.Errorf("tag = %q, want %q", appErr.Tag, lower.TagSymbolClash)
			}
			if !appErr.HasRoute(tt.wantRoute) {
				t.Errorf("unexpected failure path: %s", appErr.Route())
			}
			if appErr.Metadata["symbol"] != "a__b_c" || appErr.Metadata["first"] != tt.wantFirst {
				t.Errorf("metadata = %v", appErr.Metadata)
			}
		})
	}

	// A method has the symbol <package>_<Type>_<method> (SPEC §16.5): a
	// function with that name in the same package is the same symbol.
	t.Run("a method and a function", func(t *testing.T) {
		set := source.NewSet()
		pkgs := []lower.Package{{Path: "a", Result: checkPackage(t, set, "a.vare", "package a\n\ntype T int\n\nfunc (t T) m() {}\n\nfunc T_m() {}\n")}}
		var diags source.Diagnostics
		_, err := lower.Lower(pkgs, set, &diags, lower.Options{})
		appErr, ok := errors.FromError(err)
		if !ok {
			t.Fatalf("expected *errors.Error, got %T: %v", err, err)
		}
		if appErr.Tag != lower.TagSymbolClash || !appErr.HasRoute("Lower->lowerer.declareFuncs->lowerer.declare.SymbolClash") {
			t.Errorf("tag %q, unexpected failure path: %s", appErr.Tag, appErr.Route())
		}
		if appErr.Metadata["symbol"] != "a_T_m" || appErr.Metadata["first"] != "the method a.T.m" || appErr.Metadata["second"] != "the function a.T_m" {
			t.Errorf("metadata = %v", appErr.Metadata)
		}
	})

	// Two packages whose names do not meet are one program.
	set := source.NewSet()
	pkgs := []lower.Package{
		{Path: "a/b", Result: checkPackage(t, set, "b.vare", "package b\n\nvar c = 1\n\nfunc get() int { return c }\n")},
		{Path: "a", Result: checkPackage(t, set, "a.vare", "package a\n\nvar c = 2\n\nfunc get() int { return c }\n")},
	}
	var diags source.Diagnostics
	prog, err := lower.Lower(pkgs, set, &diags, lower.Options{})
	if err != nil || diags.Len() != 0 {
		t.Fatalf("err = %v, %d diagnostics", err, diags.Len())
	}
	var out bytes.Buffer
	if err := lower.Dump(&out, prog); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"global a__b_c int64 = 1\n", "global a_c int64 = 2\n", "func a__b_get(ctx *Context) int64 {\n\treturn @a__b_c\n", "func a_get(ctx *Context) int64 {\n\treturn @a_c\n"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("no %q in:\n%s", want, out.String())
		}
	}
}

// TestOuterTestSymbols checks that the names of an outer test package
// (SPEC §15) never meet the names of the package that it tests: the symbol
// of the function Helper of x_test is x_test_Helper, and so is the one of
// test_Helper in x. The name of the outer package gets a number, and the names that a route prints stay as they are.
// covers: VR-1258 VR-1307
func TestOuterTestSymbols(t *testing.T) {
	const inner = `package x

func test_Helper() int { return 1 }

var test_count = 3

type test struct{ n int }

func (t test) run() int { return t.n }

func test_init() {}
`
	const outer = `package x_test

func Helper() int { return 100 }

var count = 300

var computed = Helper() + 1

func run() int { return 200 }

func use() int { return Helper() + count + run() + computed }
`
	set := source.NewSet()
	pkgs := []lower.Package{
		{Path: "x", Result: checkPackage(t, set, "x.vare", inner)},
		{Path: "x_test", Result: checkPackage(t, set, "x_test.vare", outer)},
	}
	var diags source.Diagnostics
	prog, err := lower.Lower(pkgs, set, &diags, lower.Options{})
	if err != nil || diags.Len() != 0 {
		t.Fatalf("err = %v, %d diagnostics", err, diags.Len())
	}
	var out bytes.Buffer
	if err := lower.Dump(&out, prog); err != nil {
		t.Fatal(err)
	}
	symbols := map[string]bool{}
	for _, fn := range prog.Funcs {
		if symbols[fn.Symbol] {
			t.Errorf("the symbol %s is the symbol of two functions", fn.Symbol)
		}
		symbols[fn.Symbol] = true
	}
	for _, g := range prog.Globals {
		if symbols[g.Symbol] {
			t.Errorf("the symbol %s is the symbol of two things", g.Symbol)
		}
		symbols[g.Symbol] = true
	}
	// The package under test keeps the plain symbols, and the outer package
	// has its own, which route steps do not show.
	for _, want := range []string{
		"func x_test_Helper(", "func x_test_Helper_1(", "global x_test_count int64 = 3\n", "global x_test_count_1 int64",
		"func x_test_run(", "func x_test_run_1(",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("no %q in:\n%s", want, out.String())
		}
	}
	for _, fn := range prog.Funcs {
		if strings.HasSuffix(fn.Name, "_1") {
			t.Errorf("the name %s shows the number of its symbol", fn.Name)
		}
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, os.ErrClosed }

// TestDumpWriteFailed checks the error of Dump when its writer fails.
func TestDumpWriteFailed(t *testing.T) {
	prog, _ := lowerProgram(t, "../../testdata/lower/arith.vare", lower.Options{})
	err := lower.Dump(failingWriter{}, prog)
	appErr, ok := errors.FromError(err)
	if !ok {
		t.Fatalf("expected *errors.Error, got %T: %v", err, err)
	}
	if appErr.Tag != lower.TagDumpWriteFailed || !appErr.HasRoute("Dump.DumpWriteFailed") {
		t.Errorf("tag %q, route %s", appErr.Tag, appErr.Route())
	}
}

// TestLayout checks the sizes, alignments and offsets against the layouts
// of SPEC §21 and of C on a machine with 64-bit pointers.
func TestLayout(t *testing.T) {
	mixed := &lower.Struct{Name: "mixed", Fields: []lower.Field{
		{Name: "a", Type: lower.Uint8Type}, {Name: "b", Type: lower.Int32Type},
		{Name: "c", Type: lower.Uint8Type}, {Name: "d", Type: lower.Int64Type}, {Name: "e", Type: lower.BoolType},
	}}
	packed := &lower.Struct{Name: "packed", Packed: true, Fields: mixed.Fields}
	nested := &lower.Struct{Name: "nested", Fields: []lower.Field{
		{Name: "a", Type: lower.Uint8Type}, {Name: "m", Type: mixed}, {Name: "p", Type: packed},
		{Name: "arr", Type: &lower.Array{Len: 3, Elem: lower.Int16Type}},
	}}
	empty := &lower.Struct{Name: "empty"}
	tests := []struct {
		typ         lower.Type
		size, align int64
		offsets     []int64
	}{
		{lower.BoolType, 1, 1, nil},
		{lower.Int8Type, 1, 1, nil},
		{lower.Uint16Type, 2, 2, nil},
		{lower.Int32Type, 4, 4, nil},
		{lower.Uint64Type, 8, 8, nil},
		{lower.Float32Type, 4, 4, nil},
		{lower.Float64Type, 8, 8, nil},
		{lower.RawPtr, 8, 8, nil},
		{&lower.FuncPtr{}, 8, 8, nil},
		{&lower.Array{Len: 5, Elem: lower.Int16Type}, 10, 2, nil},
		{&lower.Array{Len: 0, Elem: lower.Int64Type}, 0, 8, nil},
		{mixed, 32, 8, []int64{0, 4, 8, 16, 24}},
		{packed, 15, 1, []int64{0, 1, 5, 6, 14}},
		{nested, 64, 8, []int64{0, 8, 40, 56}},
		{empty, 0, 1, nil},
		{lower.StringType, 16, 8, []int64{0, 8}},
		{lower.SliceType, 24, 8, []int64{0, 8, 16}},
		{lower.InterfaceType, 16, 8, []int64{0, 8}},
		{lower.DynamicType, 40, 8, []int64{0, 8, 16, 24}},
		{lower.FuncValueType, 16, 8, []int64{0, 8}},
		{lower.FrameType, 16, 8, []int64{0, 8}},
		{lower.ContextType, 80, 8, []int64{0, 8, 16, 32, 48, 56, 64, 72}},
	}
	for _, tt := range tests {
		t.Run(tt.typ.String(), func(t *testing.T) {
			if got := lower.Sizeof(tt.typ); got != tt.size {
				t.Errorf("Sizeof = %d, want %d", got, tt.size)
			}
			if got := lower.Alignof(tt.typ); got != tt.align {
				t.Errorf("Alignof = %d, want %d", got, tt.align)
			}
			for i, want := range tt.offsets {
				if got := lower.Offsetof(tt.typ.(*lower.Struct), i); got != want {
					t.Errorf("Offsetof(%d) = %d, want %d", i, got, want)
				}
			}
		})
	}
}

// TestSame checks when two lowered types are one type.
func TestSame(t *testing.T) {
	a := &lower.Struct{Name: "a"}
	b := &lower.Struct{Name: "a"}
	tests := []struct {
		x, y lower.Type
		want bool
	}{
		{lower.Int64Type, &lower.Int{Bits: 64, Signed: true}, true},
		{lower.Int64Type, lower.Uint64Type, false},
		{lower.Int64Type, lower.Int32Type, false},
		{lower.Float32Type, lower.Float64Type, false},
		{lower.Float64Type, &lower.Float{Bits: 64}, true},
		{lower.BoolType, &lower.Bool{}, true},
		{lower.BoolType, lower.Uint8Type, false},
		{lower.RawPtr, &lower.Ptr{}, true},
		{lower.RawPtr, lower.BytePtr, false},
		{&lower.Ptr{Elem: a}, &lower.Ptr{Elem: a}, true},
		{&lower.Ptr{Elem: a}, &lower.Ptr{Elem: b}, false},
		{a, a, true},
		{a, b, false},
		{&lower.Array{Len: 2, Elem: a}, &lower.Array{Len: 2, Elem: a}, true},
		{&lower.Array{Len: 2, Elem: a}, &lower.Array{Len: 3, Elem: a}, false},
		{&lower.FuncPtr{Params: []lower.Type{lower.Int8Type}}, &lower.FuncPtr{Params: []lower.Type{lower.Int8Type}}, true},
		{&lower.FuncPtr{Params: []lower.Type{lower.Int8Type}}, &lower.FuncPtr{Params: []lower.Type{lower.Int8Type}, Result: lower.BoolType}, false},
		{&lower.FuncPtr{Params: []lower.Type{lower.Int8Type}}, &lower.FuncPtr{Params: []lower.Type{lower.Uint8Type}}, false},
		{&lower.FuncPtr{}, lower.RawPtr, false},
		{nil, nil, true},
	}
	for _, tt := range tests {
		if got := lower.Same(tt.x, tt.y); got != tt.want {
			t.Errorf("Same(%v, %v) = %v, want %v", tt.x, tt.y, got, tt.want)
		}
	}
}

// A runtime that is as small as the lowering allows: what a program
// always needs, and the function that println calls for a string.
const smallRuntime = `package runtime

import "unsafe"

var started = flag()

func flag() bool { return true }

func rt0(argc int32, argv unsafe.Pointer) { runMain() }

func runMain() { started = false }

func panicCheck(kind int32, a, b, c int) {}

type FuncDesc struct {
	Name, Pkg, File string
	Line            int
}

func printString(s string) {}

func printNewline() {}
`

// TestStart checks what the lowering makes of a program that has the
// package runtime: the function that starts it, the function that a
// Panic calls, and the body of runMain, which calls the init function of
// every package in the order given and then main.main. What runMain has
// in the source is gone.
func TestStart(t *testing.T) {
	set := source.NewSet()
	pkgs := []lower.Package{
		{Path: "runtime", Result: checkPackage(t, set, "runtime.vare", smallRuntime)},
		{Path: "lib", Result: checkPackage(t, set, "lib.vare", "package lib\n\nfunc one() int { return 1 }\n\nvar x = one()\n")},
		{Path: "main", Result: checkPackage(t, set, "main.vare", "package main\n\nfunc two() int { return 2 }\n\nvar y = two()\n\nfunc main() { println(\"hi\") }\n")},
	}
	var diags source.Diagnostics
	prog, err := lower.Lower(pkgs, set, &diags, lower.Options{})
	if err != nil || diags.Len() != 0 {
		t.Fatalf("err = %v, %d diagnostics", err, diags.Len())
	}
	if prog.Start == nil || prog.Start.Symbol != "runtime_rt0" {
		t.Errorf("Start = %v, want runtime_rt0", prog.Start)
	}
	if prog.Check == nil || prog.Check.Symbol != "runtime_panicCheck" {
		t.Errorf("Check = %v, want runtime_panicCheck", prog.Check)
	}
	var out bytes.Buffer
	if err := lower.Dump(&out, prog); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"func runtime_runMain(ctx *Context) {\n\tcall runtime_init(ctx)\n\tcall lib_init(ctx)\n\tcall main_init(ctx)\n\tcall main_main(ctx)\n\treturn\n}\n",
		// The function of the runtime itself is called, with its body.
		"func runtime_printString(ctx *Context, s String) {\n\treturn\n}\n",
		"\tcall runtime_printString(ctx, @str_8)\n\tcall runtime_printNewline(ctx)\n",
		// Every function of the program is a step (SPEC §8.2): it has a
		// description, puts its frame on the route when it starts and
		// takes it off before it returns. The functions of the runtime
		// are none.
		"global lib_one_step runtime_FuncDesc = {{&str_4_data, 3}, {&str_2_data, 3}, {&str_3_data, 8}, 3} readonly\n",
		"global main_init_step runtime_FuncDesc = {{&str_1_data, 4}, {&str_5_data, 4}, {&str_6_data, 9}, 5} readonly\n",
		"func lib_one(ctx *Context) int64 {\n\tvar frame Frame\n\tframe.parent = (*ctx).route\n\tframe.fn = convert(ptr, &@lib_one_step)\n\t(*ctx).route = &frame\n\t(*ctx).route = frame.parent\n\treturn 1\n}\n",
		"func main_init(ctx *Context) {\n\tvar t int64\n\tvar frame Frame\n\tframe.parent = (*ctx).route\n\tframe.fn = convert(ptr, &@main_init_step)\n\t(*ctx).route = &frame\n\tt = call main_two(ctx)\n\t@main_y = t\n\t(*ctx).route = frame.parent\n\treturn\n}\n",
		"func runtime_flag(ctx *Context) bool {\n\treturn true\n}\n",
		"init runtime_init\ninit lib_init\ninit main_init\nstart runtime_rt0\ncheck runtime_panicCheck\n",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("no %q in:\n%s", want, out.String())
		}
	}

	// A program without the package runtime has no start, and the
	// functions of the runtime that it calls have no body.
	prog, _ = lowerProgram(t, "../../testdata/lower/runtime.vare", lower.Options{})
	if prog.Start != nil || prog.Check != nil {
		t.Errorf("a program without the runtime has Start %v and Check %v", prog.Start, prog.Check)
	}
}

// TestCallEqual checks that the lowering writes the body of
// runtime.callEqual, the call of a function that the runtime has as an
// unsafe.Pointer, in place of what the source has; and that a program
// that compares no interfaces gets no function Equal in its descriptions,
// while one that does gets them for the types whose values can be
// compared.
func TestCallEqual(t *testing.T) {
	const withEqual = smallRuntime + `
type Type struct {
	Name  string
	Size  uintptr
	Align uintptr
	Kind  uint8
	Methods bool
	Shape unsafe.Pointer
	Hash  unsafe.Pointer
	Equal unsafe.Pointer
	Itabs []unsafe.Pointer
}

func callEqual(fn, a, b unsafe.Pointer) bool { return false }

func ifaceEqual(tabA, dataA, tabB, dataB unsafe.Pointer) bool { return callEqual(tabA, dataA, dataB) }
`
	tests := []struct {
		name    string
		main    string
		want    []string
		wantNot []string
	}{
		{
			"no comparison",
			"package main\n\nvar held any = 1\n\nfunc main() {}\n",
			[]string{
				"global type_2 runtime_Type = {{&str_2_data, 3}, 8:uint64, 8:uint64, 2:uint8, zero, zero, zero, zero, zero} readonly\n",
			},
			// Nothing reaches the functions that compare: they are
			// no part of the program.
			[]string{"_equal", "return false", "runtime_callEqual", "runtime_ifaceEqual"},
		},
		{
			"a comparison",
			"package main\n\nvar held any = 1\n\nvar list any = []int{1}\n\nfunc main() {\n\tsame := held == list\n\t_ = same\n}\n",
			[]string{
				"func runtime_callEqual(ctx *Context, fn ptr, a ptr, b ptr) bool {\n\tvar result bool\n\tresult = call convert(func(*Context, ptr, ptr) bool, fn)(ctx, a, b)\n\treturn result\n}\n",
				"global type_2 runtime_Type = {{&str_2_data, 3}, 8:uint64, 8:uint64, 2:uint8, zero, zero, zero, type_2_equal, zero} readonly\n",
				// A slice cannot be compared: no function.
				"global type_3 runtime_Type = {{&str_3_data, 5}, 24:uint64, 8:uint64, 20:uint8, zero, zero, zero, zero, zero} readonly\n",
				"func type_2_equal(ctx *Context, a ptr, b ptr) bool {\n\treturn (*convert(*int64, a) == *convert(*int64, b))\n}\n",
				"call runtime_ifaceEqual(ctx, @main_held.tab, @main_held.data, @main_list.tab, @main_list.data)",
			},
			[]string{"type_3_equal"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			set := source.NewSet()
			pkgs := []lower.Package{
				{Path: "runtime", Result: checkPackage(t, set, "runtime.vare", withEqual)},
				{Path: "main", Result: checkPackage(t, set, "main.vare", tt.main)},
			}
			var diags source.Diagnostics
			prog, err := lower.Lower(pkgs, set, &diags, lower.Options{})
			if err != nil || diags.Len() != 0 {
				t.Fatalf("err = %v, %d diagnostics", err, diags.Len())
			}
			var out bytes.Buffer
			if err := lower.Dump(&out, prog); err != nil {
				t.Fatal(err)
			}
			for _, want := range tt.want {
				if !strings.Contains(out.String(), want) {
					t.Errorf("no %q in:\n%s", want, out.String())
				}
			}
			for _, wantNot := range tt.wantNot {
				if strings.Contains(out.String(), wantNot) {
					t.Errorf("%q in:\n%s", wantNot, out.String())
				}
			}
		})
	}
}

// TestRuntimeMismatch checks the error of a package runtime that is not
// the one the lowering is written for: a function that is missing, and
// one with another signature.
func TestRuntimeMismatch(t *testing.T) {
	const decl, typeDesc, funcDesc, current, other = "lowerer.runtimeDecl", "lowerer.typeDescType", "lowerer.funcDescType", "lowerer.writeCurrentContext", "lowerer.runtimeStruct"
	const outcomes = "lowerer.writeOutcomes"
	const outside = "lowerer.writeOutsideTags"
	const sites = "lowerer.writeSites" // asked for with Options.Sites
	// A program that fails, and what a runtime needs for it.
	const failing = "package main\n\nfunc f() cant Bad { fail Bad(\"bad\", n: 1) }\n\nfunc main() { _ = f() }\n"
	const errors73 = "\ntype Tag struct{ Name, Func, Pkg string }\n\ntype Site struct {\n\tTag *Tag\n\tMessage, File string\n\tLine int\n\tFn *FuncDesc\n}\n\ntype Meta struct {\n\tKey string\n\tKind uint8\n\tBits uint64\n}\n\nfunc newError(site *Site, metas *Meta, n int) error { return nil }\n\nfunc freeError(e error) {}\n"
	tests := []struct {
		name      string
		main      string // the package main, or "" for one that prints
		runtime   string
		wantRoute string // the function that finds the mismatch
		wantFunc  string // the function of the runtime, or
		wantType  string // its type
		wantMsg   string
		wantHave  string
		wantWant  string
	}{
		{
			"a function that println needs is missing",
			"",
			strings.Replace(smallRuntime, "func printNewline() {}\n", "", 1), decl,
			"runtime.printNewline", "", "the package runtime does not have a function that the compiler calls",
			"", "func(*Context)",
		},
		{
			"a function with other parameters",
			"",
			strings.Replace(smallRuntime, "func printString(s string) {}", "func printString(s string, n int) {}", 1), decl,
			"runtime.printString", "", "a function of the package runtime does not have the signature that the compiler calls it with",
			"func(*Context, String, int64)", "func(*Context, String)",
		},
		{
			"a function with a result",
			"",
			strings.Replace(smallRuntime, "func printNewline() {}", "func printNewline() int { return 0 }", 1), decl,
			"runtime.printNewline", "", "a function of the package runtime does not have the signature that the compiler calls it with",
			"func(*Context) int64", "func(*Context)",
		},
		{
			"a description of a type with other fields",
			"",
			smallRuntime + "\ntype Type struct {\n\tName string\n\tSize uintptr\n}\n", typeDesc,
			"", "runtime.Type", "the type Type of the package runtime does not have the fields that the compiler writes (SPEC §21)",
			"", "",
		},
		{
			"the function that calls Equal has other parameters",
			"",
			smallRuntime + "\nfunc callEqual(fn unsafe.Pointer) bool { return false }\n", decl,
			"runtime.callEqual", "", "a function of the package runtime does not have the signature that the compiler calls it with",
			"func(*Context, ptr) bool", "func(*Context, ptr, ptr, ptr) bool",
		},
		{
			"no start",
			"",
			strings.Replace(smallRuntime, "func rt0(argc int32, argv unsafe.Pointer) { runMain() }", "var _ unsafe.Pointer", 1), decl,
			"runtime.rt0", "", "the package runtime does not have a function that the compiler calls",
			"", "func(*Context, int32, ptr)",
		},
		{
			"no description of a step",
			"",
			strings.Replace(smallRuntime, "type FuncDesc struct {", "type OtherDesc struct {", 1), funcDesc,
			"", "runtime.FuncDesc", "the type FuncDesc of the package runtime does not have the fields that the compiler writes (SPEC §21)",
			"", "",
		},
		{
			"a description of a step with other fields",
			"",
			strings.Replace(smallRuntime, "\tLine            int\n", "\tLine            int32\n", 1), funcDesc,
			"", "runtime.FuncDesc", "the type FuncDesc of the package runtime does not have the fields that the compiler writes (SPEC §21)",
			"", "",
		},
		{
			"the function that gives the context returns no pointer",
			"",
			strings.Replace(smallRuntime, "func runMain() { started = false }", "func runMain() { started = currentContext() == 0 }\n\nfunc currentContext() int { return 0 }", 1), current,
			"runtime.currentContext", "", "a function of the package runtime does not have the signature that the compiler writes it with",
			"func(*Context) int64", "func(*Context) *Context",
		},
		{
			"the function that gives the outcomes returns no address",
			"",
			strings.Replace(smallRuntime, "func runMain() { started = false }", "func runMain() { started = outcomeList() == outcomeCount() }\n\nfunc outcomeList() int { return 0 }\n\nfunc outcomeCount() int { return 0 }", 1), outcomes,
			"runtime.outcomeList", "", "a function of the package runtime does not have the signature that the compiler writes it with",
			"func(*Context) int64", "func(*Context) ptr",
		},
		{
			"the function that counts the outcomes returns no number",
			"",
			strings.Replace(smallRuntime, "func runMain() { started = false }", "func runMain() { started = outcomeList() == nil && outcomeCount() }\n\nfunc outcomeList() unsafe.Pointer { return nil }\n\nfunc outcomeCount() bool { return false }", 1), outcomes,
			"runtime.outcomeCount", "", "a function of the package runtime does not have the signature that the compiler writes it with",
			"func(*Context) bool", "func(*Context) int64",
		},
		{
			"the function that gives the tags from outside returns no address",
			"",
			strings.Replace(smallRuntime, "func runMain() { started = false }", "func runMain() { started = outsideTags() == outsideTagCount() }\n\nfunc outsideTags() int { return 0 }\n\nfunc outsideTagCount() int { return 0 }", 1), outside,
			"runtime.outsideTags", "", "a function of the package runtime does not have the signature that the compiler writes it with",
			"func(*Context) int64", "func(*Context) ptr",
		},
		{
			"the function that counts the tags from outside returns no number",
			"",
			strings.Replace(smallRuntime, "func runMain() { started = false }", "func runMain() { started = outsideTags() == nil && outsideTagCount() }\n\nfunc outsideTags() unsafe.Pointer { return nil }\n\nfunc outsideTagCount() bool { return false }", 1), outside,
			"runtime.outsideTagCount", "", "a function of the package runtime does not have the signature that the compiler writes it with",
			"func(*Context) bool", "func(*Context) int64",
		},
		{
			"the function that counts the sites returns no number",
			"",
			strings.Replace(smallRuntime, "func runMain() { started = false }", "func runMain() { started = siteCount() && sitePositions() == nil }\n\nfunc siteCount() bool { return false }\n\nfunc sitePositions() unsafe.Pointer { return nil }", 1), sites,
			"runtime.siteCount", "", "a function of the package runtime does not have the signature that the compiler writes it with",
			"func(*Context) bool", "func(*Context) int64",
		},
		{
			"the function that gives the table of the sites returns no address",
			"",
			strings.Replace(smallRuntime, "func runMain() { started = false }", "func runMain() { started = siteCount() == sitePositions() }\n\nfunc siteCount() int { return 0 }\n\nfunc sitePositions() int { return 0 }", 1), sites,
			"runtime.sitePositions", "", "a function of the package runtime does not have the signature that the compiler writes it with",
			"func(*Context) int64", "func(*Context) ptr",
		},
		{
			"a program that fails, and a runtime with what it needs",
			failing,
			smallRuntime + strings.Replace(errors73, "func newError(site *Site, metas *Meta, n int) error { return nil }", "", 1), decl,
			"runtime.newError", "", "the package runtime does not have a function that the compiler calls",
			"", "func(*Context, *runtime_Site, *runtime_Meta, int64) ptr",
		},
		{
			"a program that holds an error, and a runtime that cannot free one",
			failing,
			smallRuntime + strings.Replace(errors73, "func freeError(e error) {}", "", 1), decl,
			"runtime.freeError", "", "the package runtime does not have a function that the compiler calls",
			"", "func(*Context, ptr)",
		},
		{
			"a tag with other fields",
			failing,
			smallRuntime + strings.Replace(errors73, "type Tag struct{ Name, Func, Pkg string }", "type Tag struct{ Name string }", 1), other,
			"", "runtime.Tag", "a type of the package runtime does not have the fields that the compiler writes (SPEC §21)",
			"", "",
		},
		{
			"a fail statement with other fields",
			failing,
			smallRuntime + strings.Replace(errors73, "\tLine int\n", "", 1), other,
			"", "runtime.Site", "a type of the package runtime does not have the fields that the compiler writes (SPEC §21)",
			"", "",
		},
		{
			"no pair of the metadata",
			failing,
			smallRuntime + strings.Replace(strings.Replace(errors73, "type Meta struct {", "type Pair struct {", 1), "metas *Meta", "metas *Pair", 1), other,
			"", "runtime.Meta", "a type of the package runtime does not have the fields that the compiler writes (SPEC §21)",
			"", "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			set := source.NewSet()
			pkgs := []lower.Package{
				{Path: "runtime", Result: checkPackage(t, set, "runtime.vare", tt.runtime)},
				{Path: "main", Result: checkPackage(t, set, "main.vare", "package main\n\nfunc main() { println(\"hi\") }\n")},
			}
			if tt.wantType == "runtime.Type" {
				// A program that puts a value into an interface.
				pkgs[1].Result = checkPackage(t, set, "held.vare", "package main\n\nvar held any = 1\n\nfunc main() {}\n")
			}
			if tt.main != "" {
				pkgs[1].Result = checkPackage(t, set, "fails.vare", tt.main)
			}
			var diags source.Diagnostics
			_, err := lower.Lower(pkgs, set, &diags, lower.Options{Sites: tt.wantRoute == sites})
			appErr, ok := errors.FromError(err)
			if !ok {
				t.Fatalf("expected *errors.Error, got %T: %v", err, err)
			}
			if appErr.Tag != lower.TagRuntimeMismatch {
				t.Errorf("tag = %q, want %q", appErr.Tag, lower.TagRuntimeMismatch)
			}
			if !appErr.HasRoute("Lower->") || !appErr.HasRoute(tt.wantRoute+".RuntimeMismatch") {
				t.Errorf("unexpected failure path: %s", appErr.Route())
			}
			if appErr.Message != tt.wantMsg {
				t.Errorf("message = %q, want %q", appErr.Message, tt.wantMsg)
			}
			if tt.wantType != "" {
				if appErr.Metadata["type"] != tt.wantType {
					t.Errorf("metadata %v, want the type %s", appErr.Metadata, tt.wantType)
				}
				return
			}
			have, _ := appErr.Metadata["have"].(string)
			if appErr.Metadata["function"] != tt.wantFunc || have != tt.wantHave || appErr.Metadata["want"] != tt.wantWant {
				t.Errorf("metadata = %v", appErr.Metadata)
			}
		})
	}
}

// TestSizesAgree checks that the checker and the lowered form give every
// type the same size and the same alignment, and every field the same
// place: unsafe.Sizeof is a constant of the checker, and the memory is
// laid out by the lowered form.
func TestSizesAgree(t *testing.T) {
	const src = `package p

import "unsafe"

type pair struct {
	a int8
	b int64
	c int16
}

//vare:packed
type tight struct {
	a int8
	b int64
	c int16
}

type nested struct {
	flag bool
	in   pair
	t    tight
	arr  [3]pair
	name string
	list []int8
	p    *nested
	u    unsafe.Pointer
	f    float32
	g    float64
	none struct{}
	last uint8
}

type named int16

type link *link

var (
	v1  bool
	v2  int8
	v3  uint8
	v4  int16
	v5  uint16
	v6  int32
	v7  uint32
	v8  int64
	v9  uint64
	v10 int
	v11 uint
	v12 uintptr
	v13 float32
	v14 float64
	v15 string
	v16 []string
	v17 *int
	v18 unsafe.Pointer
	v19 [5]int16
	v20 [0]int64
	v21 pair
	v22 tight
	v23 nested
	v24 named
	v25 link
	v26 struct {
		a byte
		b rune
	}
	v27 [2][3]tight
	v28 any
	v29 func(int) int
	v30 map[string]int
	v31 [dynamic]int
	v32 error
)
`
	set := source.NewSet()
	res := checkPackage(t, set, "p.vare", src)
	var diags source.Diagnostics
	prog, err := lower.Lower([]lower.Package{{Path: "p", Result: res}}, set, &diags, lower.Options{})
	if err != nil || diags.Len() != 0 {
		t.Fatalf("err = %v, %d diagnostics", err, diags.Len())
	}
	globals := map[string]*lower.Global{}
	for _, g := range prog.Globals {
		globals[g.Symbol] = g
	}
	checked := 0
	for _, name := range res.Pkg.Scope().Names() {
		v, ok := res.Pkg.Scope().Lookup(name).(*types.Var)
		if !ok {
			continue
		}
		g := globals["p_"+name]
		if g == nil {
			t.Fatalf("no global for %s", name)
		}
		checked++
		if got, want := types.Sizes64.Sizeof(v.Type()), lower.Sizeof(g.Type); got != want {
			t.Errorf("%s %s: the checker says the size %d, the lowered form %d", name, v.Type(), got, want)
		}
		if got, want := types.Sizes64.Alignof(v.Type()), lower.Alignof(g.Type); got != want {
			t.Errorf("%s %s: the checker says the alignment %d, the lowered form %d", name, v.Type(), got, want)
		}
		st, isStruct := v.Type().Underlying().(*types.Struct)
		ls, isLowered := g.Type.(*lower.Struct)
		if !isStruct || !isLowered {
			continue
		}
		for i, offset := range types.Sizes64.Offsetsof(st) {
			if want := lower.Offsetof(ls, i); offset != want {
				t.Errorf("%s: the field %s is at %d for the checker and at %d in the lowered form", name, st.Field(i).Name(), offset, want)
			}
		}
	}
	if checked != 32 {
		t.Errorf("%d variables were compared, want 32", checked)
	}
}

// TestReached checks that a program with a start is what the start
// reaches (SPEC §16.5): the functions that the values of the variables
// and main name, and what those name. The others are no part of it,
// with what only they use; a piece that the compiler cannot lower yet is reported only when the program has it.
// covers: VR-1520
func TestReached(t *testing.T) {
	const runtimeWithType = smallRuntime + `
type Type struct {
	Name  string
	Size  uintptr
	Align uintptr
	Kind  uint8
	Methods bool
	Shape unsafe.Pointer
	Hash  unsafe.Pointer
	Equal unsafe.Pointer
	Itabs []unsafe.Pointer
}

func never() {}
`
	tests := []struct {
		name      string
		main      string
		want      []string // the functions of main and of the instances, in their order
		wantDiags int
	}{
		{
			"calls",
			"func a() int { return b() }\nfunc lost() int { return lost2() }\nfunc b() int { return 1 }\nfunc lost2() int { return 2 }\nfunc main() { a() }",
			[]string{"main_a", "main_b", "main_main"}, 0,
		},
		{
			"the order of the source, whatever is reached first",
			"func main() { z(); y() }\nfunc y() {}\nfunc z() { x() }\nfunc x() {}",
			[]string{"main_main", "main_y", "main_z", "main_x"}, 0,
		},
		{
			"the value of a variable",
			"var v = start()\nfunc start() int { return 1 }\nfunc main() {}",
			[]string{"main_start", "main_main", "main_init"}, 0,
		},
		{
			"a function as a value",
			"func f(n int) int { return n }\nfunc g(n int) int { return n }\nfunc main() {\n\th := f\n\th(1)\n}",
			[]string{"main_f", "main_main", "main_f_value"}, 0,
		},
		{
			"a default value",
			"func d() int { return 1 }\nfunc e() int { return 2 }\nfunc f(n int = d()) int { return n }\nfunc main() { f() }",
			[]string{"main_d", "main_f", "main_main"}, 0,
		},
		{
			"a function literal",
			"func in() int { return 1 }\nfunc out() int { return 2 }\nfunc main() {\n\tf := func() int { return in() }\n\tf()\n}",
			[]string{"main_in", "main_main", "main_main_func1"}, 0,
		},
		{
			"a deferred call",
			"func last() {}\nfunc never() {}\nfunc main() { defer last() }",
			[]string{"main_last", "main_main"}, 0,
		},
		{
			"a method through an interface",
			"type S interface{ Len() int }\ntype P struct{ n int }\nfunc (p P) Len() int { return size(p.n) }\nfunc (p P) Other() int { return 0 }\nfunc size(n int) int { return n }\nfunc main() {\n\tvar s S = P{}\n\ts.Len()\n}",
			[]string{"main_P_Len", "main_size", "main_main", "main_P_Len_iface_1"}, 0,
		},
		{
			"instances",
			"func Id[T any](v T) T { return v }\nfunc lost() float64 { return Id(1.5) }\nfunc main() { Id(1); Id(\"s\") }",
			[]string{"main_main", "main_Id__int", "main_Id__string"}, 0,
		},
		{
			"methods of an instance",
			"type B[T any] struct{ v T }\nfunc (b B[T]) Get() T { return b.v }\nfunc (b B[T]) Set(v T) {}\nfunc lost() { B[bool]{}.Get() }\nfunc main() { B[int]{}.Get() }",
			[]string{"main_main", "main_B__int_Get"}, 0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			set := source.NewSet()
			pkgs := []lower.Package{
				{Path: "runtime", Result: checkPackage(t, set, "runtime.vare", runtimeWithType)},
				{Path: "main", Result: checkPackage(t, set, "main.vare", "package main\n\n"+tt.main+"\n")},
			}
			var diags source.Diagnostics
			prog, err := lower.Lower(pkgs, set, &diags, lower.Options{})
			if err != nil {
				t.Fatal(err)
			}
			if diags.Len() != tt.wantDiags {
				t.Errorf("%d diagnostics, want %d", diags.Len(), tt.wantDiags)
			}
			var got []string
			for _, fn := range prog.Funcs {
				if strings.HasPrefix(fn.Symbol, "main_") {
					got = append(got, fn.Symbol)
				}
				prints := strings.Contains(tt.main, "println")
				if fn.Symbol == "runtime_never" || (fn.Symbol == "runtime_printString" && !prints) {
					t.Errorf("the program has %s, which nothing reaches", fn.Symbol)
				}
			}
			if strings.Join(got, " ") != strings.Join(tt.want, " ") {
				t.Errorf("functions %v, want %v", got, tt.want)
			}
			// The start is always there.
			for _, symbol := range []string{"runtime_rt0", "runtime_runMain", "runtime_panicCheck", "runtime_flag"} {
				found := false
				for _, fn := range prog.Funcs {
					found = found || fn.Symbol == symbol
				}
				if !found {
					t.Errorf("the program has no %s", symbol)
				}
			}
		})
	}
}

// TestUnused checks that a program with a start has the variables of
// its packages that it reaches, and no others (SPEC §16.5): the ones
// that the code of a reached function names, the ones whose address is
// in the start value of a reached one, the hidden array behind a slice
// literal of such a value, and the bytes of the strings in it. A
// variable that gets its value when the program starts stays, since the
// function that starts the package names it.
func TestUnused(t *testing.T) {
	const tables = "type T struct{ r []int }\n\nvar _a = T{r: []int{1, 2}}\nvar _b = T{r: []int{3}}\nvar A = &_a\nvar B = &_b\n\ntype N struct {\n\tname string\n\tt    *T\n}\n\nvar list = [...]N{{\"first\", &_a}, {\"second\", &_b}}\n\nfunc use(n int) {}\n"
	tests := []struct {
		name     string
		main     string
		want     []string // the variables of main, in their order
		wantData []string // the texts of the program
	}{
		{
			"a variable that nothing names is not there",
			"var lost = 5\nvar kept = 7\nvar zero int\nfunc use(n int) {}\nfunc main() { use(kept) }",
			[]string{"main_kept"}, nil,
		},
		{
			"a variable that only a lost function names",
			"var only = 3\nvar both = 4\nfunc lost() int { return only + both }\nfunc use(n int) {}\nfunc main() { use(both) }",
			[]string{"main_both"}, nil,
		},
		{
			"a variable that is written to, and one whose address is taken",
			"var w int\nvar n int\nvar lost int\nfunc main() {\n\tw = 1\n\tp := &n\n\t*p = 2\n}",
			[]string{"main_w", "main_n"}, nil,
		},
		{
			"a variable that gets its value when the program starts stays",
			"var v = start()\nvar lost = 1\nfunc start() int { return 1 }\nfunc main() {}",
			[]string{"main_v"}, nil,
		},
		{
			"a table behind its name, with the array of its slice",
			tables + "func main() { use(len(A.r)) }",
			[]string{"main__a", "main_A", "main_hidden_1"}, nil,
		},
		{
			"the other table",
			tables + "func main() { use(len(B.r)) }",
			[]string{"main__b", "main_B", "main_hidden_2"}, nil,
		},
		{
			"a table that is named itself, without its name",
			tables + "func main() { use(len(_b.r)) }",
			[]string{"main__b", "main_hidden_2"}, nil,
		},
		{
			"a list of tables has them all, and its texts",
			tables + "func main() { use(len(list[1].t.r)) }",
			[]string{"main__a", "main__b", "main_list", "main_hidden_1", "main_hidden_2"}, []string{"first", "second"},
		},
		{
			"none of them",
			tables + "func main() {}",
			nil, nil,
		},
		{
			"a text goes with its variable, and stays for another",
			"var a = \"one\"\nvar b = \"two\"\nvar c = [...]string{\"two\", \"three\"}\nvar d = []string{\"four\"}\nfunc use(n int) {}\nfunc main() { use(len(b)) }",
			[]string{"main_b"}, []string{"two"},
		},
		{
			"a text of the code stays",
			"var a = \"one\"\nfunc use(s string) {}\nfunc main() { use(\"two\") }",
			nil, []string{"two"},
		},
		{
			"a slice with nothing in it",
			"var none = []int{}\nvar lost = []int{}\nfunc use(n int) {}\nfunc main() { use(len(none)) }",
			[]string{"main_none", "main_hidden_1"}, nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			set := source.NewSet()
			pkgs := []lower.Package{
				{Path: "runtime", Result: checkPackage(t, set, "runtime.vare", smallRuntime)},
				{Path: "main", Result: checkPackage(t, set, "main.vare", "package main\n\n"+tt.main+"\n")},
			}
			var diags source.Diagnostics
			prog, err := lower.Lower(pkgs, set, &diags, lower.Options{})
			if err != nil {
				t.Fatal(err)
			}
			if diags.Len() != 0 {
				t.Errorf("%d diagnostics, want none", diags.Len())
			}
			var got []string
			started := false
			for _, g := range prog.Globals {
				if strings.HasPrefix(g.Symbol, "main_") && !strings.HasSuffix(g.Symbol, "_step") {
					got = append(got, g.Symbol)
				}
				started = started || g.Symbol == "runtime_started"
			}
			if strings.Join(got, " ") != strings.Join(tt.want, " ") {
				t.Errorf("variables %v, want %v", got, tt.want)
			}
			if !started {
				t.Errorf("the program has no runtime_started, which the function that starts the runtime sets")
			}
			// The texts of the program, without the names of its
			// packages, files and functions, which its steps have.
			names := map[string]bool{"runtime": true, "main": true, "init": true, "main.vare": true, "runtime.vare": true, "use": true, "start": true}
			var data []string
			for _, d := range prog.Data {
				if text := string(d.Bytes); !names[text] {
					data = append(data, text)
				}
			}
			if strings.Join(data, " ") != strings.Join(tt.wantData, " ") {
				t.Errorf("texts %q, want %q", data, tt.wantData)
			}
		})
	}

	// A piece of a program without a start keeps every variable, as it
	// keeps every function.
	t.Run("a piece without a start", func(t *testing.T) {
		set := source.NewSet()
		pkgs := []lower.Package{{Path: "p", Result: checkPackage(t, set, "p.vare", "package p\n\nvar lost = 5\nvar text = \"one\"\n")}}
		var diags source.Diagnostics
		prog, err := lower.Lower(pkgs, set, &diags, lower.Options{})
		if err != nil {
			t.Fatal(err)
		}
		if len(prog.Globals) != 2 || len(prog.Data) != 1 {
			t.Errorf("%d variables and %d texts, want 2 and 1", len(prog.Globals), len(prog.Data))
		}
	})
}

// TestInstruction checks that the compiler writes math.Sqrt as one
// operation, the instruction of the processor, in place of the body
// that the function has in the source (intrinsic.go), that nothing else
// with that name is touched, and the error for a function Sqrt of the
// library that does not have the parameter and the result.
func TestInstruction(t *testing.T) {
	const body = "{\n\tz := x\n\tfor i := 0; i < 9; i++ {\n\t\tz -= (z*z - x) / (2 * z)\n\t}\n\treturn z\n}\n"
	tests := []struct {
		name string
		path string
		src  string
		want string // the dump of the function Sqrt, or "" when it is the body of the source
		fail string // the function that the error names
	}{
		{"math.Sqrt", "math", "package math\n\nfunc Sqrt(x float64) float64 " + body, "func math_Sqrt(ctx *Context, x float64) float64 {\n\treturn sqrt x\n}\n", ""},
		{"the function next to it stays as it is", "math", "package math\n\nfunc sqrt(x float64) float64 " + body, "", ""},
		{"a method with the name", "math", "package math\n\ntype F float64\n\nfunc (f F) Sqrt(x float64) float64 " + body, "", ""},
		{"the same name in another package", "mymath", "package mymath\n\nfunc Sqrt(x float64) float64 " + body, "", ""},
		{"another parameter", "math", "package math\n\nfunc Sqrt(x float32) float64 { return float64(x) }\n", "", "math.Sqrt"},
		{"a parameter too many", "math", "package math\n\nfunc Sqrt(x, y float64) float64 { return x + y }\n", "", "math.Sqrt"},
		{"another result", "math", "package math\n\nfunc Sqrt(x float64) int { return int(x) }\n", "", "math.Sqrt"},
		{"no result", "math", "package math\n\nfunc Sqrt(x float64) {}\n", "", "math.Sqrt"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			set := source.NewSet()
			pkgs := []lower.Package{{Path: tt.path, Result: checkPackage(t, set, "a.vare", tt.src)}}
			var diags source.Diagnostics
			prog, err := lower.Lower(pkgs, set, &diags, lower.Options{})
			if tt.fail == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				var text strings.Builder
				if err := lower.Dump(&text, prog); err != nil {
					t.Fatal(err)
				}
				dump := text.String()
				if tt.want != "" && !strings.Contains(dump, tt.want) {
					t.Errorf("the dump has no:\n%s\nit is:\n%s", tt.want, dump)
				}
				if tt.want == "" && (strings.Contains(dump, "sqrt x") || !strings.Contains(dump, "z = ")) {
					t.Errorf("the function does not have the body of the source:\n%s", dump)
				}
				return
			}
			appErr, ok := errors.FromError(err)
			if !ok {
				t.Fatalf("expected *errors.Error, got %T: %v", err, err)
			}
			if appErr.Tag != lower.TagInstructionMismatch {
				t.Errorf("tag = %q, want %q", appErr.Tag, lower.TagInstructionMismatch)
			}
			if !appErr.HasRoute("Lower->") || !appErr.HasRoute("lowerer.writeInstruction.InstructionMismatch") {
				t.Errorf("unexpected failure path: %s", appErr.Route())
			}
			if appErr.Metadata["function"] != tt.fail {
				t.Errorf("function = %v, want %q", appErr.Metadata["function"], tt.fail)
			}
		})
	}
}

// TestAtomicMismatch checks the error for a function of the library
// that is named as an atomic operation and does not have its parameters: the compiler would write a body that does not fit.
// covers: VR-1577
func TestAtomicMismatch(t *testing.T) {
	tests := []struct {
		name string
		path string
		src  string
		want string // the function, or "" when the lowering goes through
	}{
		{"the address of another type", "sync/atomic", "package atomic\n\nfunc LoadInt32(addr *int64) int32 { return 0 }\n", "sync/atomic.LoadInt32"},
		{"a parameter too many", "sync/atomic", "package atomic\n\nfunc StoreUint64(addr *uint64, val, more uint64) { *addr = val + more }\n", "sync/atomic.StoreUint64"},
		{"another result", "sync/atomic", "package atomic\n\nfunc CompareAndSwapInt32(addr *int32, old, new int32) int32 { return 0 }\n", "sync/atomic.CompareAndSwapInt32"},
		{"arithmetic on a pointer", "sync/atomic", "package atomic\n\nimport \"unsafe\"\n\nfunc AddPointer(addr *unsafe.Pointer, delta unsafe.Pointer) unsafe.Pointer { return delta }\n", "sync/atomic.AddPointer"},
		{"a function that fits", "sync/atomic", "package atomic\n\nfunc AddInt32(addr *int32, delta int32) (new int32) {\n\t*addr += delta\n\treturn *addr\n}\n", ""},
		{"a name of another kind", "sync/atomic", "package atomic\n\nfunc LoadConfig(addr *int64) int32 { return 0 }\n", ""},
		{"the same name in another package", "atomics", "package atomics\n\nfunc LoadInt32(addr *int64) int32 { return 0 }\n", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			set := source.NewSet()
			pkgs := []lower.Package{{Path: tt.path, Result: checkPackage(t, set, "a.vare", tt.src)}}
			var diags source.Diagnostics
			prog, err := lower.Lower(pkgs, set, &diags, lower.Options{})
			if tt.want == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if tt.path == "sync/atomic" && strings.HasPrefix(tt.src, "package atomic\n\nfunc AddInt32") {
					if _, ok := prog.Funcs[0].Body[0].(*lower.Atomic); !ok {
						t.Error("the body is not the atomic operation")
					}
				}
				return
			}
			appErr, ok := errors.FromError(err)
			if !ok {
				t.Fatalf("expected *errors.Error, got %T: %v", err, err)
			}
			if appErr.Tag != lower.TagAtomicMismatch {
				t.Errorf("tag = %q, want %q", appErr.Tag, lower.TagAtomicMismatch)
			}
			if !appErr.HasRoute("Lower->") || !appErr.HasRoute("lowerer.writeAtomic.AtomicMismatch") {
				t.Errorf("unexpected failure path: %s", appErr.Route())
			}
			if appErr.Metadata["function"] != tt.want {
				t.Errorf("metadata = %v, want the function %s", appErr.Metadata, tt.want)
			}
		})
	}
}

// TestGrow checks the lowering of a grow statement in a piece of a
// program (SPEC §10.1): the statement is a condition on the tree of the
// context, with the values worked out inside it and a call of
// destiny.growLeaf, which a piece without the package destiny has
// without a body; with NoFate the statement is gone, values included;
// and a package destiny whose function has another signature is an
// error of the compiler.
func TestGrow(t *testing.T) {
	const src = "package p\n\nfunc cost(n int) int { return n * 3 }\n\nfunc buy(n int) grows Bought {\n\tgrow Bought(n: n, cost: cost(n))\n}\n"
	lowered := func(t *testing.T, opts lower.Options, more ...lower.Package) (string, error) {
		t.Helper()
		set := source.NewSet()
		pkgs := append(more, lower.Package{Path: "p", Result: checkPackage(t, set, "p.vare", src)})
		var diags source.Diagnostics
		prog, err := lower.Lower(pkgs, set, &diags, opts)
		if err != nil {
			return "", err
		}
		if diags.Len() != 0 {
			t.Fatalf("the lowering has %d diagnostics", diags.Len())
		}
		var out bytes.Buffer
		if err := lower.Dump(&out, prog); err != nil {
			t.Fatal(err)
		}
		return out.String(), nil
	}

	tests := []struct {
		name    string
		opts    lower.Options
		want    []string
		without []string
	}{
		{
			"a grow statement", lower.Options{},
			[]string{
				"\tif ((*ctx).fate != nil) {\n",
				"\t\tt = call p_cost(ctx, n)\n",
				"\t\tcall destiny_growLeaf(ctx, (*ctx).fate, convert(*runtime_Site_1, convert(ptr, &@p_buy_grow_1)), convert(*runtime_Meta_1, &meta), 2)\n",
				"func destiny_growLeaf(ctx *Context, fate ptr, site *runtime_Site_1, metas *runtime_Meta_1, n int64)\n",
			},
			nil,
		},
		{
			"with -no-fate", lower.Options{NoFate: true},
			[]string{"func p_buy(ctx *Context, n int64) {\n"},
			[]string{"fate", "destiny_growLeaf", "call p_cost", "p_buy_grow"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := lowered(t, tt.opts)
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range tt.want {
				if !strings.Contains(got, want) {
					t.Errorf("the program has no %q:\n%s", want, got)
				}
			}
			for _, without := range tt.without {
				if strings.Contains(got, without) {
					t.Errorf("the program has %q:\n%s", without, got)
				}
			}
		})
	}

	// A package destiny that is not the one the lowering is written for.
	mismatches := []struct {
		name    string
		destiny string
	}{
		{"fewer parameters", "package destiny\n\nimport \"unsafe\"\n\nfunc growLeaf(fate unsafe.Pointer, n int) {}\n"},
		{"a result", "package destiny\n\nimport \"unsafe\"\n\nfunc growLeaf(fate, site, metas unsafe.Pointer, n int) bool { return false }\n"},
		{"a number in place of the tree", "package destiny\n\nimport \"unsafe\"\n\nfunc growLeaf(fate int, site, metas unsafe.Pointer, n int) {}\n"},
	}
	for _, tt := range mismatches {
		t.Run(tt.name, func(t *testing.T) {
			set := source.NewSet()
			_, err := lowered(t, lower.Options{}, lower.Package{Path: "destiny", Result: checkPackage(t, set, "destiny.vare", tt.destiny)})
			appErr, ok := errors.FromError(err)
			if !ok {
				t.Fatalf("expected *errors.Error, got %T: %v", err, err)
			}
			if appErr.Tag != lower.TagRuntimeMismatch {
				t.Errorf("tag = %q, want %q", appErr.Tag, lower.TagRuntimeMismatch)
			}
			if !appErr.HasRoute("Lower->") || !appErr.HasRoute("lowerer.growStmt->lowerer.destinyGrow.RuntimeMismatch") {
				t.Errorf("unexpected failure path: %s", appErr.Route())
			}
			if appErr.Metadata["function"] != "destiny.growLeaf" {
				t.Errorf("metadata = %v, want the function destiny.growLeaf", appErr.Metadata)
			}
		})
	}
}

// TestInPlace checks that a call of a function of math/bits that the processor
// has instructions for is written where it stands (intrinsic.go), that the
// results are variables of their own, and that a function that is used as a
// value is called.
func TestInPlace(t *testing.T) {
	const body = "func Mul64(x, y uint64) (hi, lo uint64) { return x / 3, y }\n\nfunc Len64(x uint64) int { return 7 }\n\nfunc Mul(x, y uint) (hi, lo uint) { return x / 3, y }\n\nfunc LeadingZeros(x uint) int { return 7 }\n\n"
	tests := []struct {
		name, path, src string
		want            []string // parts of the dump of f
		calls           bool     // f calls a function
		sizes           types.Sizes
	}{
		{"a product", "math/bits", "func f(a, b uint64) uint64 {\n\ta, b = Mul64(a, b)\n\treturn a - b\n}\n", []string{"a *high b", "a * b"}, false, types.Sizes64},
		{"a length", "math/bits", "func f(a uint64) int { return Len64(a) }\n", []string{"bitlen a"}, false, types.Sizes64},
		{"a function value", "math/bits", "func f(a, b uint64) uint64 {\n\tmul := Mul64\n\ta, b = mul(a, b)\n\treturn a - b\n}\n", nil, true, types.Sizes64},
		// A uint of 32 bits: its product is the ported one, and its zeros are counted in 32 bits.
		{"a product of a uint", "math/bits", "func f(a, b uint) uint {\n\ta, b = Mul(a, b)\n\treturn a - b\n}\n", []string{"a *high b"}, false, types.Sizes64},
		{"a product of a uint of 32 bits", "math/bits", "func f(a, b uint) uint {\n\ta, b = Mul(a, b)\n\treturn a - b\n}\n", []string{"call math__bits_Mul("}, true, types.Sizes32},
		{"a product of 64 bits with a word of 32", "math/bits", "func f(a, b uint64) uint64 {\n\ta, b = Mul64(a, b)\n\treturn a - b\n}\n", []string{"a *high b"}, false, types.Sizes32},
		{"the zeros of a uint", "math/bits", "func f(a uint) int { return LeadingZeros(a) }\n", []string{"(64:uint64 - bitlen a)"}, false, types.Sizes64},
		{"the zeros of a uint of 32 bits", "math/bits", "func f(a uint) int { return LeadingZeros(a) }\n", []string{"(32:uint64 - bitlen t)"}, false, types.Sizes32},
		{"the same names in another package", "bits", "func f(a uint64) int { return Len64(a) }\n", nil, true, types.Sizes64},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			set := source.NewSet()
			var diags source.Diagnostics
			file := set.Add(&source.File{Name: "a.vare", Content: []byte("package bits\n\n" + body + tt.src)})
			res := (&types.Config{Path: tt.path, Sizes: tt.sizes}).Check([]*ast.File{parser.ParseFile(file, &diags)}, set, &diags)
			if diags.Len() != 0 {
				t.Fatalf("%d diagnostics", diags.Len())
			}
			pkgs := []lower.Package{{Path: tt.path, Result: res}}
			prog, err := lower.Lower(pkgs, set, &diags, lower.Options{Sizes: tt.sizes})
			if err != nil {
				t.Fatal(err)
			}
			for _, f := range prog.Funcs {
				if !strings.HasSuffix(f.Name, ".f") {
					continue
				}
				var text strings.Builder
				if err := lower.Dump(&text, &lower.Program{Funcs: []*lower.Func{f}}); err != nil {
					t.Fatal(err)
				}
				for _, want := range tt.want {
					if !strings.Contains(text.String(), want) {
						t.Errorf("the dump has no %q:\n%s", want, text.String())
					}
				}
				if got := strings.Contains(text.String(), "bits_Mul(") || strings.Contains(text.String(), "Mul64") || strings.Contains(text.String(), "Len64") || strings.Contains(text.String(), "code("); got != tt.calls {
					t.Errorf("a call: %v, want %v:\n%s", got, tt.calls, text.String())
				}
				return
			}
			t.Error("the program has no function f")
		})
	}
}

// TestInitFunctions checks the functions init (SPEC §24.2, §21): the start
// calls, for each package in the order of the imports, the function that
// gives its variables their values and then each of its functions init, in
// the order of the source. A package may have several: each has the symbol
// <package>_init_<n>, taking the numbers that no declared name has, and the
// function literals of them are numbered on from those of the variables.
func TestInitFunctions(t *testing.T) {
	set := source.NewSet()
	lib := `package lib

func one() int { return 1 }

var x = func() int { return one() }()

func init() { _ = func() {} }

// The name takes the symbol of the first function init.
func init_1() {}

func init() {
	f := func() int { return 2 }
	_ = f()
}
`
	main := `package main

func two() int { return 2 }

func init() {}

var y = two()

func main() {}
`
	pkgs := []lower.Package{
		{Path: "runtime", Result: checkPackage(t, set, "runtime.vare", smallRuntime)},
		{Path: "lib", Result: checkPackage(t, set, "lib.vare", lib)},
		// A package with a function init and nothing that is worked out
		// at the start still has the function.
		{Path: "only", Result: checkPackage(t, set, "only.vare", "package only\n\nvar table = [2]int{1, 2}\n\nfunc init() { table[0] = 3 }\n")},
		{Path: "main", Result: checkPackage(t, set, "main.vare", main)},
	}
	var diags source.Diagnostics
	prog, err := lower.Lower(pkgs, set, &diags, lower.Options{})
	if err != nil || diags.Len() != 0 {
		t.Fatalf("err = %v, %d diagnostics", err, diags.Len())
	}
	var order []string
	for _, f := range prog.Inits {
		order = append(order, f.Symbol+" "+f.Name)
	}
	want := []string{
		"runtime_init runtime.init",
		"lib_init lib.init",
		"lib_init_2 lib.init",
		"lib_init_3 lib.init",
		"only_init_1 only.init",
		"main_init main.init",
		"main_init_1 main.init",
	}
	if strings.Join(order, "\n") != strings.Join(want, "\n") {
		t.Errorf("the start calls\n%s\nwant\n%s", strings.Join(order, "\n"), strings.Join(want, "\n"))
	}
	names := map[string]string{}
	for _, f := range prog.Funcs {
		names[f.Symbol] = f.Name
	}
	for symbol, name := range map[string]string{
		"lib_init_func1": "lib.init.func1", // in the value of x
		"lib_init_func2": "lib.init.func2", // in the first function init
		"lib_init_func3": "lib.init.func3", // in the second
	} {
		if names[symbol] != name {
			t.Errorf("the function %s is named %q, want %q", symbol, names[symbol], name)
		}
	}
}

// TestVariadicExtern checks that the lowered form of a function of C says how
// many parameters stand before its "..." (SPEC §14.1), and that a call of it
// passes every argument as it is declared.
func TestVariadicExtern(t *testing.T) {
	dump := lowerSource(t, `package main

//vare:extern snprintf
//vare:variadic 3
func number(buf *byte, n uintptr, format *byte, x int64) int32

//vare:variadic 2
//vare:extern
func open(path *byte, flags int32) int32

//vare:extern
func close(fd int32) int32

func use(b *byte) int32 { return number(b, 1, b, 2) + close(open(b, 0)) }
`, lower.Options{})
	for _, want := range []string{
		` extern "snprintf" variadic 3` + "\n",
		` extern "open" variadic 2` + "\n",
		` extern "close"` + "\n",
	} {
		if !strings.Contains(dump, want) {
			t.Errorf("no %q in\n%s", want, dump)
		}
	}
}
