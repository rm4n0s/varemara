package amd64_test

import (
	"bytes"
	"encoding/hex"
	"flag"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/cpu"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/native/amd64"
	"github.com/rm4n0s/varemara/internal/rewrite"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/testutil/listed"
)

// copies returns the first functions of TestListing. One generator writes them, one
// after the other, so that what it keeps of a function shows in the next.
func copies() []*lower.Func {
	local := func(name string, typ lower.Type) *lower.Local { return &lower.Local{Name: name, Type: typ} }
	load := func(l *lower.Local) lower.Expr { return &lower.Load{X: &lower.LocalRef{Local: l}} }
	set := func(l *lower.Local, x lower.Expr) lower.Stmt {
		return &lower.Assign{Dst: &lower.LocalRef{Local: l}, Src: x}
	}
	through := func(p *lower.Local) lower.Place { return &lower.Deref{Ptr: load(p)} }
	bytes := func(n int64) lower.Type { return &lower.Array{Len: n, Elem: lower.Int8Type} }
	lanes := func(name string, n int) *lower.Struct {
		return &lower.Struct{Name: name, Vec: &lower.Vec{Elem: lower.Float64Type, N: n}, Fields: []lower.Field{{Name: "e", Type: &lower.Array{Len: int64(n), Elem: lower.Float64Type}}}}
	}
	aligned32, aligned16 := lanes("main_Lanes4", 4), lanes("main_Lanes2", 2)
	empty := &lower.Struct{Name: "main_Empty"}

	// moves copies and clears a value of the type through two pointers.
	moves := func(name string, typ lower.Type) *lower.Func {
		to, from, own := local("to", &lower.Ptr{Elem: typ}), local("from", &lower.Ptr{Elem: typ}), local("own", typ)
		return &lower.Func{Symbol: name, Name: "main." + name, HasBody: true, Params: []*lower.Local{local("ctx", lower.ContextPtr), to, from}, Locals: []*lower.Local{own},
			Body: []lower.Stmt{set(own, &lower.Load{X: through(from)}), &lower.Assign{Dst: through(to), Src: load(own)}, &lower.Assign{Dst: through(from), Src: &lower.Zero{Typ: typ}}, &lower.Return{}}}
	}
	// sums has more arguments than registers for them, a struct in memory among
	// them, and a condition, so that its labels are made twice when its frame
	// turns out to be a wide one.
	sums := func(name string, typ lower.Type) *lower.Func {
		f := &lower.Func{Symbol: name, Name: "main." + name, HasBody: true, Result: typ, Params: []*lower.Local{local("ctx", lower.ContextPtr)}}
		for i := range 6 {
			f.Params = append(f.Params, local(fmt.Sprintf("p%d", i), lower.Int64Type))
		}
		v, none, n := local("v", typ), local("none", empty), local("n", lower.Int64Type)
		w := local("w", typ)
		f.Params = append(f.Params, none, v)
		f.Locals = []*lower.Local{n, w}
		f.Body = []lower.Stmt{
			set(n, &lower.Binary{Op: lower.Add, X: load(f.Params[1]), Y: load(f.Params[6])}),
			&lower.If{Cond: &lower.Binary{Op: lower.Eq, X: load(n), Y: load(f.Params[5])}, Then: []lower.Stmt{&lower.Return{Value: &lower.Zero{Typ: typ}}}},
			set(w, load(v)),
			&lower.Return{Value: load(w)},
		}
		return f
	}
	// calls calls a function that returns a struct in memory with n arguments, the
	// first of them the context.
	calls := func(n int) *lower.Func {
		ctx, v := local("ctx", lower.ContextPtr), local("v", aligned16)
		callee := &lower.Func{Symbol: fmt.Sprintf("takes%d", n), Result: aligned16, Params: []*lower.Local{ctx}}
		args := []lower.Expr{load(ctx)}
		for i := range n - 1 {
			callee.Params = append(callee.Params, local(fmt.Sprintf("p%d", i), lower.Int64Type))
			args = append(args, &lower.Const{Typ: lower.Int64Type, Bits: uint64(i + 1)})
		}
		return &lower.Func{Symbol: fmt.Sprintf("call%d", n), Name: "main.call", HasBody: true, Params: []*lower.Local{ctx}, Locals: []*lower.Local{v},
			Body: []lower.Stmt{&lower.CallStmt{Dst: &lower.LocalRef{Local: v}, Fn: &lower.FuncAddr{Fn: callee}, Args: args}, &lower.Return{}}}
	}
	x := local("x", lower.Int64Type)
	// The address of a parameter without a size is one too.
	odd, none := local("odd", bytes(3)), local("none", empty)
	nowhere := &lower.Func{Symbol: "nowhere", Name: "main.nowhere", HasBody: true, Result: &lower.Ptr{Elem: empty}, Params: []*lower.Local{local("ctx", lower.ContextPtr), odd, none},
		Body: []lower.Stmt{&lower.Return{Value: &lower.AddrOf{X: &lower.LocalRef{Local: none}}}}}
	return []*lower.Func{
		moves("move63", bytes(63)), moves("move64", bytes(64)), moves("move65", bytes(65)),
		{Symbol: "same", Name: "main.same", HasBody: true, Result: lower.Int64Type, Params: []*lower.Local{local("ctx", lower.ContextPtr), local("none", empty), x}, Body: []lower.Stmt{&lower.Return{Value: load(x)}}},
		nowhere, calls(1), calls(2), calls(3), sums("sum16", aligned16), sums("sum32", aligned32),
		moves("after", bytes(3)),
	}
}

// TestListing compares the code of functions with a golden file for each group of
// them: the bytes of each instruction, beside them the instruction, which is for the
// reader, and behind a function the rewrite rules that it was written with and the
// places where an address is filled in. -update asks llvm-objdump for the text. The functions of copies are written in the checked
// mode too, some of listed.Numbers without a rewrite rule, and the vectors for the processors that have SSE2 alone, up to SSE4.1, and
// AVX2.
// covers: VR-1474 VR-1493 VR-1496 VR-3163
func TestListing(t *testing.T) {
	newer := func(list string) cpu.Features {
		f, unknown := cpu.Parse(list)
		if len(unknown) != 0 {
			t.Fatalf("no such instructions: %v", unknown)
		}
		return f
	}
	for _, tt := range []struct {
		name    string
		funcs   []*lower.Func
		checked bool
		cpu     cpu.Features
	}{
		{"listing", copies(), false, 0},
		{"listing_checked", copies(), true, 0},
		{"listing_numbers", listed.Numbers(), false, 0},
		{"listing_no_rules", slices.DeleteFunc(listed.Numbers(), func(f *lower.Func) bool {
			return !slices.Contains([]string{"numbers_int32", "numbers_uint64", "compared_int64", "truth", "pointers"}, f.Symbol)
		}), false, 0},
		{"listing_floats", listed.Floats(), false, 0},
		{"listing_places", listed.Places(), false, 0},
		{"listing_stmts", listed.Stmts(), false, 0},
		{"listing_vectors", listed.Vectors(16), false, 0},
		{"listing_vectors_avx2", listed.Vectors(32), false, newer("avx2")},
		{"listing_orders", listed.Orders(16, 32), false, 0},
		{"listing_orders_sse4", listed.Orders(16, 32), false, newer("sse4.2")},
		{"listing_orders_avx2", listed.Orders(32), false, newer("avx2")},
		{"listing_operands", []*lower.Func{listed.Operands(32)}, false, 0},
		{"listing_crypto", listed.Crypto(), false, newer("aes, pclmul, sha")},
		{"listing_crypto_avx2", listed.Crypto(), false, newer("aes, pclmul, sha, avx2")},
		{"listing_uses", listed.Uses(), false, 0},
		{"listing_uses_no_rules", listed.Uses(), false, 0},
		{"listing_wide", listed.Vectors(32), false, 0},
		{"listing_ready", listed.Ready(16), false, 0},
		{"listing_ready_wide", listed.Ready(32), false, 0},
		{"listing_ready_avx2", listed.Ready(32), false, newer("avx2")},
		{"listing_orders_small_avx2", listed.Orders(16), false, newer("avx2")},
		{"listing_widened", listed.Widened(), false, 0},
		{"listing_widened_avx2", listed.Widened(), false, newer("avx2")},
		{"listing_shuffles", listed.Shuffles(16), false, 0},
		{"listing_shuffles_wide", listed.Shuffles(32), false, 0},
		{"listing_far", listed.FarPlaces(), false, 0},
		{"listing_unruled", listed.Unruled(), false, 0},
		{"listing_unruled_no_rules", listed.Unruled(), false, 0},
	} {
		t.Run(tt.name+".golden", func(t *testing.T) {
			syms := &named{}
			check := &lower.Func{Symbol: "check", Params: []*lower.Local{{Type: lower.ContextPtr}, {Type: lower.Int32Type}, {Type: lower.Int64Type}, {Type: lower.Int64Type}, {Type: lower.Int64Type}}}
			if strings.HasPrefix(tt.name, "listing_checked") || tt.name == "listing" {
				check = nil
			}
			g := amd64.NewGen(syms, check, tt.cpu)
			g.Checked = tt.checked
			g.Rules.Off = strings.HasSuffix(tt.name, "_no_rules")
			codes, places := map[string][]byte{}, map[string]string{}
			for i, f := range tt.funcs {
				if i == len(tt.funcs)-1 {
					// One that is too large stands between two that have code.
					large := &lower.Local{Name: "l", Type: &lower.Array{Len: 1 << 40, Elem: lower.Int8Type}}
					err := g.Func(&lower.Func{Symbol: "large", Name: "main.large", HasBody: true, Locals: []*lower.Local{large}, Body: []lower.Stmt{&lower.Return{}}})
					if appErr, ok := errors.FromError(err); !ok || appErr.Tag != amd64.TagNativeNotYet {
						t.Fatalf("a function with a terabyte of variables gives %v", err)
					}
				}
				start, fixups := len(g.Buf.Code), len(g.Buf.Fixups)
				used := map[string]bool{}
				g.Rules.Used = func(r *rewrite.Rule) { used[r.Name] = true }
				if err := g.Func(f); err != nil {
					t.Fatal(err)
				}
				for _, rule := range slices.Sorted(maps.Keys(used)) {
					places[f.Symbol] += "@rule " + rule + "\n"
				}
				codes[f.Symbol] = append([]byte(nil), g.Buf.Code[start:]...)
				for _, x := range g.Buf.Fixups[fixups:] {
					places[f.Symbol] += fmt.Sprintf("@%x %s%+d\n", int(x.Offset)-start, syms.names[x.Sym], x.Addend)
				}
			}
			path := filepath.Join("testdata", tt.name+".golden")
			if flag.Lookup("update").Value.String() == "true" { // the flag of the tests in the package itself
				var out strings.Builder
				for _, f := range tt.funcs {
					fmt.Fprintf(&out, "%s:\n%s%s", f.Symbol, listing(t, codes[f.Symbol]), places[f.Symbol])
				}
				if err := os.WriteFile(path, []byte(out.String()), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("%v (run the test with -update to write it)", err)
			}
			want, wantPlaces, in := map[string]string{}, map[string]string{}, ""
			for _, line := range strings.Split(strings.TrimSuffix(string(data), "\n"), "\n") {
				if symbol, isName := strings.CutSuffix(line, ":"); isName {
					in = symbol
					want[in] = ""
					continue
				}
				if strings.HasPrefix(line, "@") {
					wantPlaces[in] += line + "\n"
					continue
				}
				code, _, _ := strings.Cut(line, "\t")
				want[in] += code
			}
			for _, f := range tt.funcs {
				if got := hex.EncodeToString(codes[f.Symbol]); got != want[f.Symbol] {
					t.Errorf("%s is\n%s\nwant\n%s", f.Symbol, got, want[f.Symbol])
				}
				if places[f.Symbol] != wantPlaces[f.Symbol] {
					t.Errorf("%s has the rules and the addresses\n%swant\n%s", f.Symbol, places[f.Symbol], wantPlaces[f.Symbol])
				}
			}
			if len(want) != len(tt.funcs) {
				t.Errorf("%s has %d functions, want %d", path, len(want), len(tt.funcs))
			}
		})
	}
}

var listedLine = regexp.MustCompile(`(?m)^\s+[0-9a-f]+: ([0-9a-f]{2}(?: [0-9a-f]{2})*)\s*\t(.*)$`)

// listing returns a line for each instruction of the code: its bytes and its text.
func listing(t *testing.T, code []byte) string {
	t.Helper()
	var in strings.Builder
	for _, b := range code {
		fmt.Fprintf(&in, ".byte 0x%02x\n", b)
	}
	object := filepath.Join(t.TempDir(), "code.o")
	cmd := exec.Command("llvm-mc", "--filetype=obj", "--triple=x86_64", "-o", object)
	cmd.Stdin = strings.NewReader(in.String())
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("llvm-mc: %v\n%s", err, out)
	}
	text, err := exec.Command("llvm-objdump", "-d", "-M", "intel", object).Output()
	if err != nil {
		t.Fatalf("llvm-objdump: %v", err)
	}
	var out strings.Builder
	n := 0
	for _, m := range listedLine.FindAllStringSubmatch(string(text), -1) {
		bytes := strings.ReplaceAll(m[1], " ", "")
		n += len(bytes) / 2
		fmt.Fprintf(&out, "%s\t%s\n", bytes, strings.TrimSuffix(strings.ReplaceAll(m[2], "\t", " "), " <.text>"))
	}
	if n != len(code) {
		t.Fatalf("llvm-objdump has %d bytes of %d:\n%s", n, len(code), text)
	}
	return out.String()
}

// An unknown expression, place or statement is one that the generator does not know.
type (
	unknownExpr struct{ lower.Expr }
	unknownVec  struct{ lower.VecExpr }
	unknownStmt struct{ lower.Stmt }
)

type unknownPlace struct {
	lower.Place
	typ lower.Type
}

func (p unknownPlace) Type() lower.Type { return p.typ }

// TestNotYet: what the generator cannot do is an error that names it, the first of a
// function, and the next function is written.
// covers: VR-1474
func TestNotYet(t *testing.T) {
	i64, f64 := lower.Int64Type, lower.Type(listed.Double)
	ints, floats, longs := listed.Vec(listed.Int(true, 32), 16), listed.Vec(listed.Single, 16), listed.Vec(listed.Double, 16)
	zero := func(typ lower.Type) lower.Expr { return &lower.Zero{Typ: typ} }
	label := &lower.Label{Name: "l"}
	vector := func(op lower.Op, typ lower.Type) lower.Expr {
		return &lower.VecBinary{Op: op, X: zero(typ), Y: zero(typ)}
	}
	for _, tt := range []struct {
		what string
		want string
		x    lower.Expr // is assigned, or nil
		s    lower.Stmt
	}{
		{"a value", "a value", unknownExpr{zero(i64)}, nil},
		{"a value of one side", "the operation sqrt ", &lower.Unary{Op: lower.Sqrt, X: zero(i64)}, nil},
		{"a value of two sides", "the operation +sat", listed.Bin(lower.AddSat, zero(i64), zero(i64)), nil},
		{"a float", "a float", unknownExpr{zero(f64)}, nil},
		{"a float of one side", "the operation ^", &lower.Unary{Op: lower.Compl, X: zero(f64)}, nil},
		{"a float of two sides", "the operation %", listed.Bin(lower.Rem, zero(f64), zero(f64)), nil},
		{"a truth value of a float", "the conversion of a float", &lower.Convert{To: lower.BoolType, X: zero(f64)}, nil},
		{"a place", "a place", listed.Get(unknownPlace{typ: i64}), nil},
		{"a statement", "a statement", nil, unknownStmt{&lower.Return{}}},
		{"a break", "a break out of no block", nil, &lower.Break{Label: label}},
		{"the first of two", "a break out of no block", &lower.Unary{Op: lower.Sqrt, X: zero(i64)}, &lower.Break{Label: label}},
		{"a vector", "a vector", unknownVec{&lower.VecCast{To: ints, X: zero(ints)}}, nil},
		{"an operation on vectors of floats", "the operation % on vectors", vector(lower.Rem, floats), nil},
		{"an operation on vectors of integers", "the operation / on vectors", vector(lower.Div, ints), nil},
		{"a sum with a limit", "the operation +sat on vectors of this type", vector(lower.AddSat, ints), nil},
		{"a vector of one side", "the operation ! on vectors", &lower.VecUnary{Op: lower.Not, X: zero(ints)}, nil},
		{"a conversion of vectors", "the conversion of a vector of float64", &lower.VecConvert{To: listed.Vec(i64, 16), X: zero(longs)}, nil},
		{"an instruction", "the instruction none", &lower.VecInstr{Name: "none", Typ: ints, Args: []lower.Expr{zero(ints)}}, nil},
	} {
		t.Run(tt.what, func(t *testing.T) {
			g := amd64.NewGen(&named{}, nil, 0)
			m := listed.New("f")
			if tt.s != nil {
				m.Add(tt.s)
			}
			if tt.x != nil {
				m.Set(m.Local(tt.x.Type()), tt.x)
			}
			err := g.Func(m.Func)
			appErr, ok := errors.FromError(err)
			if !ok {
				t.Fatalf("expected *errors.Error, got %T", err)
			}
			if !appErr.HasRoute("Gen.Func.NativeNotYet") {
				t.Errorf("unexpected failure path: %s", appErr.Route())
			}
			if what := appErr.Metadata["construct"]; what != tt.want {
				t.Errorf("the construct is %q, want %q", what, tt.want)
			}
			if err := g.Func(listed.New("next").Func); err != nil {
				t.Errorf("the next function: %v", err)
			}
		})
	}
}

// TestPlacesLieApart looks at the frame of functions with a vector of 256 bits, which copy
// the arguments that came on the stack: whatever stands in front of a truth value, no
// variable lies over another one.
// covers: VR-1491
func TestPlacesLieApart(t *testing.T) {
	double := listed.Vec(listed.Double, 32)
	for before := range 8 {
		m := listed.New(fmt.Sprintf("apart%d", before))
		sizes := map[string]int32{}
		noted := func(p *lower.LocalRef) *lower.LocalRef {
			p.Local.Debug = &lower.VarDebug{Name: p.Local.Name}
			sizes[p.Local.Name] = int32(lower.Sizeof(p.Local.Type))
			return p
		}
		for range before {
			noted(m.Param(lower.Int64Type))
		}
		on, last, v := noted(m.Param(lower.BoolType)), noted(m.Param(lower.Int64Type)), noted(m.Local(double))
		m.Set(v, &lower.Zero{Typ: double})
		m.Set(on, listed.Num(lower.BoolType, 1))
		m.Set(last, listed.Num(lower.Int64Type, 1))

		g := amd64.NewGen(&named{}, nil, 0)
		g.Notes = &amd64.Notes{}
		if err := g.Func(m.Func); err != nil {
			t.Fatal(err)
		}
		if len(g.Notes.Vars) != len(sizes) {
			t.Fatalf("%s: %d variables have a place, want %d", m.Symbol, len(g.Notes.Vars), len(sizes))
		}
		for i, a := range g.Notes.Vars {
			if !a.Wide {
				t.Errorf("%s: the frame does not lie at a multiple of 32", m.Symbol)
			}
			for _, b := range g.Notes.Vars[:i] {
				if a.Off < b.Off+sizes[b.Debug.Name] && b.Off < a.Off+sizes[a.Debug.Name] {
					t.Errorf("%s: %s at %d lies over %s at %d", m.Symbol, a.Debug.Name, a.Off, b.Debug.Name, b.Off)
				}
			}
		}
	}
}

// TestNotes compares what a debugger is told of some functions with a golden file: the
// place in the source of each statement, how the frame of the caller is found, and
// where each variable lives and is visible. A function that stands there twice, as a
// generic one can, has the same places in the source both times. The code is the same
// as without the notes.
// covers: VR-1485 VR-2366
func TestNotes(t *testing.T) {
	i64, truth := lower.Int64Type, lower.BoolType
	files := source.NewSet()
	file := files.Add(&source.File{Name: "a.vare", Content: bytes.Repeat([]byte("x"), 1000)})
	at := file.Pos
	debug := func(p *lower.LocalRef, from, to int) *lower.LocalRef {
		p.Local.Debug = &lower.VarDebug{Name: p.Local.Name}
		if to > 0 {
			p.Local.Debug.From, p.Local.Debug.To = at(from), at(to)
		}
		return p
	}
	set := func(pos int, dst lower.Place, x lower.Expr) lower.Stmt {
		return &lower.Assign{At: at(pos), Dst: dst, Src: x}
	}
	plain := func(name string) *lower.Func {
		m := listed.New(name)
		m.Pos = at(100)
		n, yes, big := debug(m.Param(i64), 0, 0), debug(m.Param(truth), 0, 0), debug(m.Param(&lower.Array{Len: 5, Elem: i64}), 0, 0)
		debug(m.Param(&lower.Struct{Name: "main_Empty"}), 0, 0)
		all, inner, never, late := debug(m.Local(i64), 110, 190), debug(m.Local(i64), 130, 150), debug(m.Local(i64), 181, 182), debug(m.Local(i64), 180, 190)
		m.Local(i64)
		m.Add(
			&lower.Assign{At: m.Pos, Dst: never, Src: listed.Num(i64, 3)}, // by the compiler
			set(110, all, listed.Get(&lower.IndexOf{X: big, Index: listed.Num(i64, 1)})),
			&lower.If{At: at(120), Cond: listed.Get(yes), Then: []lower.Stmt{
				set(130, inner, listed.Num(i64, 1)), set(140, all, listed.Get(inner)),
				&lower.If{At: at(145), Cond: listed.Get(yes), Then: []lower.Stmt{&lower.Panic{At: at(146), Kind: lower.DivideByZero}}},
			}},
			&lower.Assign{Dst: n, Src: listed.Get(all)}, // without a place
			set(180, late, listed.Get(n)),
			&lower.Return{At: at(185)},
		)
		return m.Func
	}
	bare := listed.New("bare")
	bare.Pos = at(10)
	alone := &lower.Func{Symbol: "alone", Name: "main.alone", HasBody: true}
	wide := listed.New("wide")
	wide.Pos = at(200)
	four := listed.Vec(listed.Double, 32)
	x, y := debug(wide.Param(four), 0, 0), debug(wide.Local(four), 210, 230)
	var many []lower.Place
	for range 6 {
		many = append(many, debug(wide.Param(i64), 0, 0))
	}
	wide.Add(set(210, y, &lower.VecBinary{Op: lower.Add, X: listed.Get(x), Y: listed.Get(x)}), set(220, many[0], listed.Get(many[5])))

	// Variables whose scope starts with the function, has one statement, starts behind a
	// later place of the source, and has no code.
	scopes := listed.New("scopes")
	scopes.Pos = at(300)
	first, one, back := debug(scopes.Local(i64), 300, 320), debug(scopes.Local(i64), 310, 310), debug(scopes.Local(i64), 330, 335)
	empty := &lower.Struct{Name: "main_Empty"}
	gone, nothing := debug(scopes.Local(i64), 350, 350), scopes.Local(empty)
	scopes.Add(set(310, one, listed.Num(i64, 1)), set(320, first, listed.Num(i64, 2)), set(340, first, listed.Num(i64, 3)), set(330, back, listed.Num(i64, 4)), set(345, back, listed.Num(i64, 5)),
		set(350, nothing, &lower.Zero{Typ: empty}), set(360, gone, listed.Num(i64, 6)))

	var want, code []byte
	for _, notes := range []*amd64.Notes{nil, {}} {
		g := amd64.NewGen(&named{}, &lower.Func{Symbol: "check", Params: []*lower.Local{{Type: lower.ContextPtr}, {Type: lower.Int32Type}}}, 0)
		g.Notes = notes
		for _, f := range []*lower.Func{bare.Func, plain("plain"), plain("twice"), wide.Func, alone, plain("last"), scopes.Func} {
			if err := g.Func(f); err != nil {
				t.Fatal(err)
			}
		}
		if notes == nil {
			want = g.Buf.Code
			continue
		}
		code = g.Buf.Code
		var out strings.Builder
		for _, n := range notes.Lines {
			fmt.Fprintf(&out, "line %x %d start %t cold %t\n", n.Off, files.Offset(n.Pos), n.BodyStart, n.Cold)
		}
		for _, n := range notes.Frame {
			fmt.Fprintf(&out, "frame %x %d\n", n.Off, n.Rule)
		}
		for _, n := range notes.Vars {
			fmt.Fprintf(&out, "variable %s %d indirect %t wide %t from %x to %x\n", n.Debug.Name, n.Off, n.Indirect, n.Wide, n.Low, n.High)
		}
		path := filepath.Join("testdata", "notes.golden")
		if flag.Lookup("update").Value.String() == "true" {
			if err := os.WriteFile(path, []byte(out.String()), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		golden, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("%v (run the test with -update to write it)", err)
		}
		if out.String() != string(golden) {
			t.Errorf("the notes are\n%s\nwant\n%s", out.String(), golden)
		}
	}
	if !bytes.Equal(code, want) {
		t.Errorf("the code with notes is\n%x\nwant\n%x", code, want)
	}
}

// TestFrameLimit: the variables of a function take a gigabyte at most, all of them
// together, and a function without any has a frame of no bytes.
// covers: VR-1474
func TestFrameLimit(t *testing.T) {
	bytesOf := func(n int64) lower.Type { return &lower.Array{Len: n, Elem: lower.Int8Type} }
	const gigabyte = 1 << 30
	for _, tt := range []struct {
		sizes []int64
		want  string // the size of the frame in the prologue, or "" for an error
	}{
		{nil, "4881ec00000000"},
		{[]int64{1}, "4881ec10000000"},
		{[]int64{16}, "4881ec10000000"},
		{[]int64{17}, "4881ec20000000"},
		{[]int64{gigabyte - 1}, "4881ec00000040"},
		{[]int64{gigabyte}, ""},
		{[]int64{600 << 20, 400 << 20}, "4881ec0000803e"},
		{[]int64{600 << 20, 600 << 20}, ""},
		{[]int64{4 * gigabyte}, ""},
		{[]int64{8, 4 * gigabyte, 8}, ""},
	} {
		f := &lower.Func{Symbol: "f", Name: "main.f", HasBody: true}
		for i, n := range tt.sizes {
			f.Locals = append(f.Locals, &lower.Local{Name: fmt.Sprintf("l%d", i), Type: bytesOf(n)})
		}
		g := amd64.NewGen(&named{}, nil, 0)
		err := g.Func(f)
		if tt.want == "" {
			if appErr, ok := errors.FromError(err); !ok || !appErr.HasRoute("Gen.Func.NativeNotYet") {
				t.Errorf("%v bytes give %v", tt.sizes, err)
			}
			continue
		}
		if err != nil {
			t.Errorf("%v bytes: %v", tt.sizes, err)
			continue
		}
		if got := hex.EncodeToString(g.Buf.Code[4:11]); got != tt.want {
			t.Errorf("%v bytes: the prologue has %s, want %s", tt.sizes, got, tt.want)
		}
	}
}

// TestBreakBehindItsBlock: a break names a block or a loop that stands around it. One
// that has ended is an error, as one that never was.
func TestBreakBehindItsBlock(t *testing.T) {
	label := &lower.Label{Name: "ended"}
	for _, ended := range []lower.Stmt{&lower.Block{Label: label}, &lower.Loop{Label: label}} {
		g := amd64.NewGen(&named{}, nil, 0)
		m := listed.New("f")
		m.Add(&lower.Block{Label: &lower.Label{Name: "outer"}, Stmts: []lower.Stmt{ended, &lower.Break{Label: label}}})
		err := g.Func(m.Func)
		appErr, ok := errors.FromError(err)
		if !ok {
			t.Fatalf("%T: expected *errors.Error, got %T", ended, err)
		}
		if !appErr.HasRoute("Gen.Func.NativeNotYet") {
			t.Errorf("unexpected failure path: %s", appErr.Route())
		}
	}
}
