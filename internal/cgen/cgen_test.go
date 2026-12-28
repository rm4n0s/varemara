package cgen_test

import (
	"bytes"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/cgen"
	"github.com/rm4n0s/varemara/internal/hosttest"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/parser"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/types"
)

var update = flag.Bool("update", false, "rewrite the golden files")

// generate parses, checks and lowers the package at path, which must have
// no diagnostic, and returns the C that the backend writes for it, with strict
// the C of -strict-c, with a type for the slices of each type of element.
func generate(t *testing.T, path string, lines, strict bool) string {
	t.Helper()
	return generateAs(t, path, lines, cgen.Options{StrictC: strict}, lower.Options{TypedSlices: strict})
}

// generateAs is generate with the options of the lowering and of the backend.
func generateAs(t *testing.T, path string, lines bool, opts cgen.Options, how lower.Options) string {
	t.Helper()
	return generateFor(t, types.Config{}, path, lines, opts, how)
}

// generateFor is generateAs with the configuration of the checker.
func generateFor(t *testing.T, conf types.Config, path string, lines bool, opts cgen.Options, how lower.Options) string {
	t.Helper()
	set := source.NewSet()
	var diags source.Diagnostics
	files, err := build.ParsePackage(path, set, &diags)
	if err != nil {
		t.Fatal(err)
	}
	var prog *lower.Program
	if diags.Len() == 0 {
		// The compiler puts the vectors into the package simd. The file of
		// this one is empty: the functions of the library would be in every
		// golden file.
		empty := set.Add(&source.File{Name: "simd.vare", Content: []byte("package simd\n")})
		simd := (&types.Config{Path: types.SimdPath, Std: true}).Check([]*ast.File{parser.ParseFile(empty, &diags)}, set, &diags)
		conf.Imports = map[string]*types.Package{types.SimdPath: simd.Pkg}
		res := conf.Check(files, set, &diags)
		if diags.Len() == 0 {
			prog, err = lower.Lower([]lower.Package{{Path: types.SimdPath, Result: simd}, {Path: res.Pkg.Name(), Result: res}}, set, &diags, how)
			if err != nil {
				t.Fatal(err)
			}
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
	var out bytes.Buffer
	if lines {
		opts.Set = set
	}
	if err := cgen.Generate(&out, prog, opts); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

// hostPrefix returns what the object files of this machine have in front of the
// names of C (cgen.Options.SymbolPrefix), for the C that a test builds here.
func hostPrefix() string {
	if runtime.GOOS == "darwin" {
		return "_"
	}
	return ""
}

// compare compares got with the golden file, or writes the file with
// -update.
func compare(t *testing.T, golden, got string) {
	t.Helper()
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
		t.Fatalf("the output differs from %s:\n%s", golden, got)
	}
}

// The flags of SPEC §16.5 and the three ways in which the tests build:
// plain, with the sanitizers, and with the optimizer of a release.
var (
	modes = []struct {
		name  string
		flags []string
	}{
		{"plain", []string{"-O0", "-g"}},
		{"sanitize", []string{"-O1", "-g", "-fsanitize=address,undefined", "-fno-omit-frame-pointer", "-fno-sanitize-recover=all"}},
		{"release", []string{"-O2"}},
	}
)

// TestPrograms is the test of the backend from end to end. For every file
// of testdata/cgen it compares the C with <name>.c, then builds that C
// together with the driver driver_<name>.c, which calls the functions and
// prints what they return, with gcc and with clang in every mode, runs
// the program and compares what it prints, and its exit code, with
// <name>.out. The C of -strict-c is built with the same driver and prints the
// same; for the program flow it is compared with flow_strict.c, which has it
// without the prelude and the #line directives, and the C of the checked mode with
// flow_checked.c. (The program vectors has no
// strict C here: with -strict-c the lowering makes loops of the operations, and
// the driver knows the vector types of C.)
func TestPrograms(t *testing.T) {
	ccs := needCCs(t)
	dir, err := filepath.Abs("../../testdata/cgen")
	if err != nil {
		t.Fatal(err)
	}
	files, err := filepath.Glob(filepath.Join(dir, "*.vare"))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("no file in testdata/cgen")
	}
	for _, path := range files {
		name := strings.TrimSuffix(filepath.Base(path), ".vare")
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			// The golden C has the #line directives with the path as
			// the test names it, which is the same on every machine.
			rel := "../../testdata/cgen/" + name + ".vare"
			code := generate(t, rel, true, false)
			compare(t, filepath.Join(dir, name+".c"), code)
			if prefix := hostPrefix(); prefix != "" {
				code = generateAs(t, rel, true, cgen.Options{SymbolPrefix: prefix}, lower.Options{})
			}
			driver, err := os.ReadFile(filepath.Join(dir, "driver_"+name+".c"))
			if err != nil {
				t.Fatal(err)
			}
			// A driver that makes slices knows one type for all of them.
			typed := !strings.Contains(string(driver), "vr_slice") && !strings.Contains(string(driver), "vr_dynamic")
			strict := generateAs(t, rel, true, cgen.Options{StrictC: true}, lower.Options{TypedSlices: typed})
			if name == "flow" {
				plain := generate(t, rel, false, true)
				compare(t, filepath.Join(dir, "flow_strict.c"), plain[strings.Index(plain, "/* Types. */"):])
				checked := generateAs(t, rel, true, cgen.Options{StrictC: true, Checked: true}, lower.Options{TypedSlices: true})
				compare(t, filepath.Join(dir, "flow_checked.c"), checked[strings.Index(checked, "/* Functions. */"):])
			}

			if testing.Short() {
				return // the text alone
			}

			// One file: the driver sees the types and the prototypes
			// of the generated C above it.
			work := t.TempDir()
			var first string
			for _, kind := range []struct{ name, code string }{{"", code}, {"strict-", strict}} {
				isStrict := kind.name != ""
				if isStrict && name == "vectors" {
					continue
				}
				if isStrict {
					// The driver is no strict C.
					kind.code += "#pragma GCC diagnostic ignored \"-Wpedantic\"\n#pragma GCC diagnostic ignored \"-Wconversion\"\n#pragma GCC diagnostic ignored \"-Wsign-conversion\"\n"
				}
				src := filepath.Join(work, kind.name+"program.c")
				whole := kind.code + "\n#line 1 \"driver_" + name + ".c\"\n" + string(driver)
				if err := os.WriteFile(src, []byte(whole), 0o600); err != nil {
					t.Fatal(err)
				}
				for _, mode := range modes {
					for _, cc := range ccs {
						bin := filepath.Join(work, kind.name+cc+"-"+mode.name)
						args := append(cgen.Flags(isStrict), mode.flags...)
						if isStrict {
							args = append(args, cgen.StrictWarnings(mode.name != "plain")...)
						}
						if mode.name == "sanitize" {
							args = append(args, trapFlags(t, cc)...)
						}
						args = append(args, "-I", dir, "-o", bin, src)
						if out, err := exec.Command(cc, args...).CombinedOutput(); err != nil {
							t.Fatalf("%s%s %s: %v\n%s", kind.name, cc, mode.name, err, out)
						}
						got := runProgram(t, bin)
						if first == "" {
							first = got
							compare(t, filepath.Join(dir, name+".out"), got)
						} else if got != first {
							t.Errorf("%s%s %s prints something else than gcc plain:\n%s", kind.name, cc, mode.name, got)
						}
					}
				}
			}
		})
	}
}

var (
	trapOnce  sync.Mutex
	trapKnown = map[string][]string{}
)

// trapFlags returns the flags that cc needs besides -fsanitize=undefined.
// The checks of undefined behaviour call a library of the compiler; where
// it is not installed (libubsan, for gcc), they are built as traps, which
// need none: the program then dies of an illegal instruction where it
// would have printed a report, and the test fails all the same.
func trapFlags(t *testing.T, cc string) []string {
	t.Helper()
	trapOnce.Lock()
	defer trapOnce.Unlock()
	if flags, known := trapKnown[cc]; known {
		return flags
	}
	dir := t.TempDir()
	src := filepath.Join(dir, "probe.c")
	if err := os.WriteFile(src, []byte("int main(void) { return 0; }\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var flags []string
	if err := exec.Command(cc, "-fsanitize=undefined", "-o", filepath.Join(dir, "probe"), src).Run(); err != nil {
		flags = []string{"-fsanitize-trap=undefined"}
		t.Logf("%s cannot link the library of -fsanitize=undefined: its checks are built as traps", cc)
	}
	trapKnown[cc] = flags
	return flags
}

// runProgram runs a test program under timeout and returns its output,
// with a last line for its exit code.
func runProgram(t *testing.T, bin string) string {
	t.Helper()
	cmd := hosttest.Timed(t, 60, bin)
	out, err := cmd.CombinedOutput()
	code := 0
	if err != nil {
		exit, ok := err.(*exec.ExitError)
		if !ok {
			t.Fatalf("%s: %v", bin, err)
		}
		code = exit.ExitCode()
	}
	return string(out) + "exit code " + strconv.Itoa(code) + "\n"
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, os.ErrClosed }

// TestCWriteFailed checks the error of Generate when its writer fails.
func TestCWriteFailed(t *testing.T) {
	err := cgen.Generate(failingWriter{}, &lower.Program{}, cgen.Options{})
	appErr, ok := errors.FromError(err)
	if !ok {
		t.Fatalf("expected *errors.Error, got %T: %v", err, err)
	}
	if appErr.Tag != cgen.TagCWriteFailed || !appErr.HasRoute("Generate.CWriteFailed") {
		t.Errorf("tag %q, route %s", appErr.Tag, appErr.Route())
	}
}

// TestHandBuilt generates C for a program that is built by hand, with
// what the lowering does not make yet: a pointer to a function and a call
// through it, a struct that is known only through a pointer, globals that
// start as the address of a function and as an array, and a function
// whose body is somewhere else. Without a set of source files the C has
// no #line directive.
func TestHandBuilt(t *testing.T) {
	ccs := needCCs(t)
	ctx := func() *lower.Local { return &lower.Local{Name: "ctx", Type: lower.ContextPtr} }
	load := func(l *lower.Local) lower.Expr { return &lower.Load{X: &lower.LocalRef{Local: l}} }
	i64 := func(n int64) lower.Expr { return &lower.Const{Typ: lower.Int64Type, Bits: uint64(n)} }

	node := &lower.Struct{Name: "pkg_Node"}
	node.Fields = []lower.Field{{Name: "next", Type: &lower.Ptr{Elem: node}}, {Name: "value", Type: lower.Int32Type}}
	fnType := &lower.FuncPtr{Params: []lower.Type{lower.ContextPtr, lower.Int64Type}, Result: lower.Int64Type}
	table := &lower.Array{Len: 3, Elem: lower.Int16Type}

	x := &lower.Local{Name: "x", Type: lower.Int64Type}
	double := &lower.Func{Symbol: "pkg_double", Name: "pkg.double", HasBody: true, Result: lower.Int64Type, Params: []*lower.Local{ctx(), x}}
	double.Body = []lower.Stmt{&lower.Return{Value: &lower.Binary{Op: lower.Mul, X: load(x), Y: i64(2)}}}

	outside := &lower.Func{Symbol: "pkg_outside", Name: "pkg.outside", Params: []*lower.Local{ctx(), {Name: "n", Type: &lower.Ptr{Elem: node}}}}

	handler := &lower.Global{Symbol: "pkg_handler", Type: fnType, Init: &lower.FuncAddr{Fn: double}}
	values := &lower.Global{Symbol: "pkg_values", Type: table, Init: &lower.StaticList{Typ: table, Elems: []lower.Static{
		&lower.Const{Typ: lower.Int16Type, Bits: 1}, nil, &lower.Const{Typ: lower.Int16Type, Bits: 3},
	}}}
	head := &lower.Global{Symbol: "pkg_head", Type: &lower.Ptr{Elem: node}}

	y := &lower.Local{Name: "y", Type: lower.Int64Type}
	f := &lower.Local{Name: "f", Type: fnType}
	r := &lower.Local{Name: "r", Type: lower.Int64Type}
	applyCtx := ctx()
	apply := &lower.Func{Symbol: "pkg_apply", Name: "pkg.apply", HasBody: true, Result: lower.Int64Type,
		Params: []*lower.Local{applyCtx, y}, Locals: []*lower.Local{f, r}}
	apply.Body = []lower.Stmt{
		&lower.Assign{Dst: &lower.LocalRef{Local: f}, Src: &lower.Load{X: &lower.GlobalRef{Global: handler}}},
		&lower.CallStmt{Dst: &lower.LocalRef{Local: r}, Fn: load(f), Args: []lower.Expr{load(applyCtx), load(y)}},
		&lower.If{
			Cond: &lower.Binary{Op: lower.Ne, X: &lower.Load{X: &lower.GlobalRef{Global: head}}, Y: &lower.Const{Typ: &lower.Ptr{Elem: node}}},
			Then: []lower.Stmt{&lower.CallStmt{Fn: &lower.FuncAddr{Fn: outside}, Args: []lower.Expr{load(applyCtx), &lower.Load{X: &lower.GlobalRef{Global: head}}}}},
		},
		&lower.Return{Value: &lower.Binary{Op: lower.Add, X: load(r), Y: &lower.Convert{To: lower.Int64Type,
			X: &lower.Load{X: &lower.IndexOf{X: &lower.GlobalRef{Global: values}, Index: i64(2)}}}}},
	}

	prog := &lower.Program{
		Globals: []*lower.Global{handler, values, head},
		Funcs:   []*lower.Func{double, outside, apply},
	}
	var out bytes.Buffer
	if err := cgen.Generate(&out, prog, cgen.Options{}); err != nil {
		t.Fatal(err)
	}
	code := out.String()
	for _, want := range []string{
		"typedef int64_t (*vr_fn_1)(vr_ctx *, int64_t);\n",
		"struct pkg_Node {\n    pkg_Node *next;\n    int32_t value;\n};\n",
		"void pkg_outside(vr_ctx *ctx, pkg_Node *n);\n",
		"vr_fn_1 pkg_handler = pkg_double;\n",
		"vr_array_1 pkg_values = {{(int16_t)1, (int16_t)0, (int16_t)3}};\n",
		"pkg_Node *pkg_head = NULL;\n",
		"    vr_fn_1 f = NULL;\n",
		"    r = (f)(ctx, y);\n",
		"    return r + (int64_t)pkg_values.a[2];\n",
	} {
		if !strings.Contains(code, want) {
			t.Errorf("the C has no %q", want)
		}
	}
	if strings.Contains(code, "#line") {
		t.Errorf("the C has a #line directive without a set of source files")
	}
	if t.Failed() {
		t.Logf("the C:\n%s", code[strings.Index(code, "/* Types. */"):])
	}

	if testing.Short() {
		return // the text alone
	}

	// It builds without a warning and gives the right number: 20 * 2 + 3.
	driver := `
#include <stdlib.h>
_Noreturn void vr_panic(vr_ctx *ctx, int32_t kind, int64_t a, int64_t b, int64_t c) {
    (void)ctx; (void)kind; (void)a; (void)b; (void)c;
    exit(2);
}
void pkg_outside(vr_ctx *ctx, pkg_Node *n) { (void)ctx; (void)n; }
int main(void) {
    vr_ctx ctx = {0};
    return pkg_apply(&ctx, 20) == 43 ? 0 : 1;
}
`
	work := t.TempDir()
	src := filepath.Join(work, "program.c")
	if err := os.WriteFile(src, []byte(code+driver), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, cc := range ccs {
		bin := filepath.Join(work, cc)
		args := append(append([]string{}, cgen.Flags(false)...), "-O2", "-o", bin, src)
		if out, err := exec.Command(cc, args...).CombinedOutput(); err != nil {
			t.Fatalf("%s: %v\n%s", cc, err, out)
		}
		if got := runProgram(t, bin); got != "exit code 0\n" {
			t.Errorf("%s: the program ends with %q", cc, got)
		}
	}
}

// TestStart checks the start of a program that has a runtime: the
// function vr_panic, which hands a check that failed to the runtime, and
// the C function main, which calls rt0. A program without a runtime cannot have the function main: that is the error NoStart.
// covers: VR-1580 VR-1583
func TestStart(t *testing.T) {
	ctx := func() *lower.Local { return &lower.Local{Name: "ctx", Type: lower.ContextPtr} }
	rt0 := &lower.Func{Symbol: "runtime_rt0", Name: "runtime.rt0", HasBody: true,
		Params: []*lower.Local{ctx(), {Name: "argc", Type: lower.Int32Type}, {Name: "argv", Type: lower.RawPtr}}}
	rt0.Body = []lower.Stmt{&lower.Panic{Kind: lower.Unreachable}}
	check := &lower.Func{Symbol: "runtime_panicCheck", Name: "runtime.panicCheck", HasBody: true, Params: []*lower.Local{
		ctx(), {Name: "kind", Type: lower.Int32Type}, {Name: "a", Type: lower.IntType}, {Name: "b", Type: lower.IntType}, {Name: "c", Type: lower.IntType},
	}}
	check.Body = []lower.Stmt{&lower.Return{}}
	exit := &lower.Func{Symbol: "runtime_exit", Name: "runtime.exit", Extern: "exit", Params: []*lower.Local{{Name: "code", Type: lower.Int32Type}}}
	prog := &lower.Program{Funcs: []*lower.Func{exit, rt0, check}, Start: rt0, Check: check}

	var out bytes.Buffer
	if err := cgen.Generate(&out, prog, cgen.Options{Main: true}); err != nil {
		t.Fatal(err)
	}
	code := out.String()
	for _, want := range []string{
		"__attribute__((unused)) static _Noreturn void vr_panic(vr_ctx *ctx, int32_t kind, int64_t a, int64_t b, int64_t c);\n",
		"void runtime_exit(int32_t code) __asm__(\"exit\");\n",
		"static _Noreturn void vr_panic(vr_ctx *ctx, int32_t kind, int64_t a, int64_t b, int64_t c) {\n    runtime_panicCheck(ctx, kind, a, b, c);\n    __builtin_trap(); /* the runtime does not come back */\n}\n",
		"    vr_panic(ctx, 5, 0, 0, 0); /* Unreachable */\n",
		// A program built with the address sanitizer tells it to return
		// nil for a block that is too large (SPEC §11.4).
		"#if defined(VR_ASAN)\nconst char *__asan_default_options(void);\nconst char *__asan_default_options(void) {\n    return \"allocator_may_return_null=1\";\n}\n#endif\n",
		// And so does one built with the thread sanitizer.
		"#if defined(VR_TSAN)\nconst char *__tsan_default_options(void);\nconst char *__tsan_default_options(void) {\n    return \"allocator_may_return_null=1\";\n}\n#endif\n",
	} {
		if !strings.Contains(code, want) {
			t.Errorf("the C has no %q", want)
		}
	}
	start := "\n/* The start of the program. */\nint main(int argc, char **argv) {\n    vr_ctx ctx = {0};\n    runtime_rt0(&ctx, (int32_t)argc, (void *)argv);\n    return 0;\n}\n"
	if !strings.HasSuffix(code, start) {
		t.Errorf("the C does not end with the start of the program:\n%s", code[max(0, len(code)-300):])
	}

	// Without Main there is no function main.
	out.Reset()
	if err := cgen.Generate(&out, prog, cgen.Options{}); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "int main(") || strings.Contains(out.String(), "__asan_default_options") || strings.Contains(out.String(), "__tsan_default_options") {
		t.Errorf("the C has a function main, or the options of a program, that nobody asked for")
	}

	// No runtime, no start.
	err := cgen.Generate(&out, &lower.Program{}, cgen.Options{Main: true})
	appErr, ok := errors.FromError(err)
	if !ok {
		t.Fatalf("expected *errors.Error, got %T: %v", err, err)
	}
	if appErr.Tag != cgen.TagNoStart || !appErr.HasRoute("Generate.NoStart") {
		t.Errorf("tag %q, unexpected failure path: %s", appErr.Tag, appErr.Route())
	}
}

// TestTaken: a type and a variable whose names the headers of a target define get other
// ones, at every place of the C.
// covers c: VR-3423
func TestTaken(t *testing.T) {
	const path = "../../testdata/cgen/data.vare"
	plain := generate(t, path, false, false)
	taken := generateAs(t, path, false, cgen.Options{Taken: []string{"main_Point", "main_primes"}}, lower.Options{})
	for _, text := range []string{"struct main_Point {", " main_primes = "} {
		if !strings.Contains(plain, text) || strings.Contains(taken, text) {
			t.Errorf("%q is in the C without a header that has the name: %t, and with one: %t", text, strings.Contains(plain, text), strings.Contains(taken, text))
		}
	}
}

// needCCs returns the C compilers that the C of the backend is built with, gcc
// and clang, and skips the test on a machine without one of them. Where the
// command gcc is clang, as on a Mac, that is clang alone, with a note in the log.
func needCCs(t *testing.T) []string {
	t.Helper()
	for _, cc := range []string{"gcc", "clang"} {
		if _, err := exec.LookPath(cc); err != nil {
			t.Skipf("%s is not installed: the C backend is tested with gcc and clang", cc)
		}
	}
	if why := hosttest.MissingCC("gcc"); why != "" {
		t.Log(why + ": the C is built with clang alone")
		return []string{"clang"}
	}
	return []string{"gcc", "clang"}
}
