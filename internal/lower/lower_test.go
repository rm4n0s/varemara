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
	set := source.NewSet()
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

func f(a [4]int, s []int, i, j int) int {
	t := s[i:j]
	return a[i] + s[j] + t[0] + a[i]/j
}
`
	with := lowerSource(t, src, lower.Options{})
	without := lowerSource(t, src, lower.Options{NoBoundsCheck: true})
	for _, kind := range []string{"IndexOutOfRange", "SliceOutOfRange"} {
		if !strings.Contains(with, "panic "+kind) {
			t.Errorf("no %s in the dump with checks:\n%s", kind, with)
		}
		if strings.Contains(without, kind) {
			t.Errorf("%s in the dump without checks:\n%s", kind, without)
		}
	}
	if !strings.Contains(without, "panic DivideByZero") {
		t.Errorf("the check of the division is gone too:\n%s", without)
	}
}

// TestNotYet checks what the lowering leaves to a later step: it is a
// diagnostic, as in the checker.
func TestNotYet(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string
	}{
		{"a function as a value", "func g() {}\n\nfunc f() {\n\th := g\n\t_ = h\n}", "a.vare:6:7: a function as a value: not implemented yet (step 4.5)\n"},
		{"a call of a function value", "func f(h func() int) int {\n\treturn h()\n}", "a.vare:4:9: a call of a function value: not implemented yet (step 4.5)\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			set := source.NewSet()
			var diags source.Diagnostics
			file := set.Add(&source.File{Name: "a.vare", Content: []byte("package main\n\n" + tt.src + "\n")})
			res := types.Check([]*ast.File{parser.ParseFile(file, &diags)}, set, &diags)
			if diags.Len() != 0 {
				t.Fatalf("the checker has %d diagnostics", diags.Len())
			}
			if _, err := lower.Lower([]lower.Package{{Path: "main", Result: res}}, set, &diags, lower.Options{}); err != nil {
				t.Fatal(err)
			}
			var out bytes.Buffer
			if err := diags.Print(&out, set); err != nil {
				t.Fatal(err)
			}
			if out.String() != tt.want {
				t.Errorf("diagnostics:\n%swant:\n%s", out.String(), tt.want)
			}
		})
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
		{lower.ContextType, 64, 8, []int64{0, 8, 16, 32, 48, 56}},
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
