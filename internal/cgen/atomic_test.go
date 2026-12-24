package cgen_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/cgen"
	"github.com/rm4n0s/varemara/internal/lower"
)

// TestAtomic generates C for every atomic operation of the lowered form
// (SPEC §12.2), built by hand: the lines that are written, and a program
// of them that gives the numbers the operations must give, with gcc and with clang.
// covers: VR-1576
func TestAtomic(t *testing.T) {
	needCCs(t)
	ctx := func() *lower.Local { return &lower.Local{Name: "ctx", Type: lower.ContextPtr} }
	load := func(l *lower.Local) lower.Expr { return &lower.Load{X: &lower.LocalRef{Local: l}} }
	ref := func(l *lower.Local) lower.Place { return &lower.LocalRef{Local: l} }
	i64 := func(n int64) lower.Expr { return &lower.Const{Typ: lower.Int64Type, Bits: uint64(n)} }
	int64Ptr := &lower.Ptr{Elem: lower.Int64Type}

	// ops(p): *p starts as 5.
	p := &lower.Local{Name: "p", Type: int64Ptr}
	a := &lower.Local{Name: "a", Type: lower.Int64Type}
	b := &lower.Local{Name: "b", Type: lower.Int64Type}
	c := &lower.Local{Name: "c", Type: lower.Int64Type}
	d := &lower.Local{Name: "d", Type: lower.Int64Type}
	e := &lower.Local{Name: "e", Type: lower.Int64Type}
	swapped := &lower.Local{Name: "swapped", Type: lower.BoolType}
	kept := &lower.Local{Name: "kept", Type: lower.BoolType}
	ops := &lower.Func{Symbol: "pkg_ops", Name: "pkg.ops", HasBody: true, Result: lower.Int64Type,
		Params: []*lower.Local{ctx(), p}, Locals: []*lower.Local{a, b, c, d, e, swapped, kept}}
	atomic := func(op lower.AtomicOp, dst *lower.Local, args ...lower.Expr) lower.Stmt {
		s := &lower.Atomic{Op: op, Addr: load(p), Args: args}
		if dst != nil {
			s.Dst = ref(dst)
		}
		return s
	}
	ops.Body = []lower.Stmt{
		atomic(lower.AtomicLoad, a),                                    // a = 5
		atomic(lower.AtomicAdd, b, i64(10)),                            // *p = 15, b = 15
		atomic(lower.AtomicSwap, c, i64(0x0f)),                         // *p = 15, c = 15
		atomic(lower.AtomicAnd, d, i64(0x06)),                          // *p = 6, d = 15
		atomic(lower.AtomicOr, e, i64(0x10)),                           // *p = 22, e = 6
		atomic(lower.AtomicCompareAndSwap, swapped, i64(22), i64(100)), // *p = 100
		atomic(lower.AtomicCompareAndSwap, kept, i64(22), i64(7)),      // stays 100
		atomic(lower.AtomicStore, nil, &lower.Binary{Op: lower.Add, X: load(a), Y: &lower.Binary{Op: lower.Add, X: load(b),
			Y: &lower.Binary{Op: lower.Add, X: load(c), Y: &lower.Binary{Op: lower.Add, X: load(d), Y: load(e)}}}}), // 5+15+15+15+6 = 56
		&lower.If{Cond: load(kept), Then: []lower.Stmt{&lower.Return{Value: i64(-1)}}},
		&lower.If{Cond: &lower.Unary{Op: lower.Not, X: load(swapped)}, Then: []lower.Stmt{&lower.Return{Value: i64(-2)}}},
		atomic(lower.AtomicLoad, a),
		&lower.Return{Value: load(a)},
	}

	// set(pp, old, new): a pointer, compared and swapped.
	pp := &lower.Local{Name: "pp", Type: &lower.Ptr{Elem: lower.RawPtr}}
	old := &lower.Local{Name: "old", Type: lower.RawPtr}
	next := &lower.Local{Name: "next", Type: lower.RawPtr}
	done := &lower.Local{Name: "done", Type: lower.BoolType}
	set := &lower.Func{Symbol: "pkg_set", Name: "pkg.set", HasBody: true, Result: lower.BoolType,
		Params: []*lower.Local{ctx(), pp, old, next}, Locals: []*lower.Local{done}}
	set.Body = []lower.Stmt{
		&lower.Atomic{Op: lower.AtomicCompareAndSwap, Dst: ref(done), Addr: load(pp), Args: []lower.Expr{load(old), load(next)}},
		&lower.Return{Value: load(done)},
	}

	prog := &lower.Program{Funcs: []*lower.Func{ops, set}}
	var out bytes.Buffer
	if err := cgen.Generate(&out, prog, cgen.Options{}); err != nil {
		t.Fatal(err)
	}
	code := out.String()
	for _, want := range []string{
		"    a = __atomic_load_n(p, __ATOMIC_SEQ_CST);\n",
		"    b = __atomic_add_fetch(p, 10, __ATOMIC_SEQ_CST);\n",
		"    c = __atomic_exchange_n(p, 15, __ATOMIC_SEQ_CST);\n",
		"    d = __atomic_fetch_and(p, 6, __ATOMIC_SEQ_CST);\n",
		"    e = __atomic_fetch_or(p, 16, __ATOMIC_SEQ_CST);\n",
		"    {\n        int64_t vr_old = 22;\n        swapped = __atomic_compare_exchange_n(p, &vr_old, 100, 0, __ATOMIC_SEQ_CST, __ATOMIC_SEQ_CST);\n    }\n",
		"    __atomic_store_n(p, a + (b + (c + (d + e))), __ATOMIC_SEQ_CST);\n",
		"        void *vr_old = old;\n        done = __atomic_compare_exchange_n(pp, &vr_old, next, 0, __ATOMIC_SEQ_CST, __ATOMIC_SEQ_CST);\n",
	} {
		if !strings.Contains(code, want) {
			t.Errorf("the C has no %q", want)
		}
	}
	if t.Failed() {
		t.Logf("the C:\n%s", code[strings.Index(code, "/* Functions. */"):])
	}

	if testing.Short() {
		return // the text alone
	}

	driver := `
#include <stdlib.h>
_Noreturn void vr_panic(vr_ctx *ctx, int32_t kind, int64_t a, int64_t b, int64_t c) {
    (void)ctx; (void)kind; (void)a; (void)b; (void)c;
    exit(2);
}
int main(void) {
    vr_ctx ctx = {0};
    int64_t n = 5;
    int x = 0, y = 0;
    void *at = &x;
    if (pkg_ops(&ctx, &n) != 56 || n != 56) return 1;
    if (!pkg_set(&ctx, &at, &x, &y) || at != &y) return 3;
    if (pkg_set(&ctx, &at, &x, &x) || at != &y) return 4;
    return 0;
}
`
	work := t.TempDir()
	src := filepath.Join(work, "program.c")
	if err := os.WriteFile(src, []byte(code+driver), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, cc := range []string{"gcc", "clang"} {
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

// TestStrictAtomic compares the C11 of every atomic operation, on a number with
// a sign, one without, and a pointer, with and without a place for the result,
// with a golden file, and builds it with gcc and clang. The C of the checked mode
// has a golden file too.
// covers c: VR-1576
func TestStrictAtomic(t *testing.T) {
	needCCs(t)
	var funcs []*lower.Func
	for _, typ := range []struct {
		name string
		elem lower.Type
		ops  []lower.AtomicOp
	}{
		{"int32", lower.Int32Type, []lower.AtomicOp{lower.AtomicLoad, lower.AtomicStore, lower.AtomicSwap, lower.AtomicAdd, lower.AtomicAnd, lower.AtomicOr, lower.AtomicCompareAndSwap}},
		{"uint", lower.UintType, []lower.AtomicOp{lower.AtomicAdd, lower.AtomicOr}},
		{"pointer", lower.RawPtr, []lower.AtomicOp{lower.AtomicLoad, lower.AtomicStore, lower.AtomicSwap, lower.AtomicCompareAndSwap}},
	} {
		at := &lower.Local{Name: "at", Type: &lower.Ptr{Elem: typ.elem}}
		x := &lower.Local{Name: "x", Type: typ.elem}
		got := &lower.Local{Name: "got", Type: typ.elem}
		done := &lower.Local{Name: "done", Type: lower.BoolType}
		f := &lower.Func{Symbol: "pkg_" + typ.name, Name: "pkg." + typ.name, HasBody: true, Params: []*lower.Local{context(), at, x}, Locals: []*lower.Local{got, done}}
		for _, op := range typ.ops {
			args := []lower.Expr{contents(x)}
			dst := got
			switch op {
			case lower.AtomicLoad:
				args = nil
			case lower.AtomicCompareAndSwap:
				args, dst = append(args, contents(got)), done
			}
			f.Body = append(f.Body, &lower.Atomic{Op: op, Addr: contents(at), Args: args})
			if op != lower.AtomicStore {
				f.Body = append(f.Body, &lower.Atomic{Op: op, Dst: &lower.LocalRef{Local: dst}, Addr: contents(at), Args: args})
			}
		}
		f.Body = append(f.Body, &lower.Return{})
		funcs = append(funcs, f)
	}
	var checked bytes.Buffer
	if err := cgen.Generate(&checked, &lower.Program{Funcs: funcs}, cgen.Options{StrictC: true, Checked: true}); err != nil {
		t.Fatal(err)
	}
	_, code, _ := strings.Cut(checked.String(), "/* Functions. */\n")
	compare(t, "../../testdata/cgen/checked_atomic.c", code)

	var out bytes.Buffer
	if err := cgen.Generate(&out, &lower.Program{Funcs: funcs}, cgen.Options{StrictC: true}); err != nil {
		t.Fatal(err)
	}
	_, code, _ = strings.Cut(out.String(), "#include <stdint.h>\n")
	compare(t, "../../testdata/cgen/strict_atomic.c", code)
	if testing.Short() {
		return // the text alone
	}
	src := filepath.Join(t.TempDir(), "a.c")
	if err := os.WriteFile(src, out.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, cc := range []string{"gcc", "clang"} {
		args := append(append(cgen.Flags(true), cgen.StrictWarnings(true)...), "-c", "-o", src+"."+cc+".o", src)
		if out, err := exec.Command(cc, args...).CombinedOutput(); err != nil {
			t.Errorf("%s: %v\n%s", cc, err, out)
		}
	}
}
