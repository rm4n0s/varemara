package riscv64_test

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/native/riscv64"
	"github.com/rm4n0s/varemara/internal/native/walk"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/testutil/listed"
)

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
func TestNotYet(t *testing.T) {
	i64, f64 := lower.Int64Type, lower.Type(listed.Double)
	ints := listed.Vec(listed.Int(true, 32), 16)
	takes := &lower.Func{Symbol: "takes", Name: "main.takes", Params: []*lower.Local{{Type: ints}}}
	zero := func(typ lower.Type) lower.Expr { return &lower.Zero{Typ: typ} }
	ended := &lower.Label{Name: "ended"}
	// The next function has a jump, which the one before it leaves near.
	next := func() *lower.Func {
		m := listed.New("next")
		m.Add(&lower.If{Cond: listed.Get(m.Param(lower.BoolType)), Then: []lower.Stmt{&lower.Return{}}})
		return m.Func
	}
	long := slices.Repeat([]lower.Stmt{&lower.Return{}}, 1000)
	vector := func(op lower.Op, typ lower.Type) lower.Expr {
		return &lower.VecBinary{Op: op, X: zero(typ), Y: zero(typ)}
	}
	for _, tt := range []struct {
		what string
		want string
		x    lower.Expr // is assigned, or nil
		s    []lower.Stmt
	}{
		{"a value", "a value", unknownExpr{zero(i64)}, nil},
		{"a value of one side", "the operation sqrt ", &lower.Unary{Op: lower.Sqrt, X: zero(i64)}, nil},
		{"a value of two sides", "the operation +sat", listed.Bin(lower.AddSat, zero(i64), zero(i64)), nil},
		{"a float", "a float", unknownExpr{zero(f64)}, nil},
		{"a float of one side", "the operation ^", &lower.Unary{Op: lower.Compl, X: zero(f64)}, nil},
		{"a float of two sides", "the operation %", listed.Bin(lower.Rem, zero(f64), zero(f64)), nil},
		{"a truth value of a float", "the conversion of a float", &lower.Convert{To: lower.BoolType, X: zero(f64)}, nil},
		{"a place", "a place", listed.Get(unknownPlace{typ: i64}), nil},
		{"a statement", "a statement", nil, []lower.Stmt{unknownStmt{&lower.Return{}}}},
		{"a break", "a break out of no block", nil, []lower.Stmt{&lower.Break{Label: ended}}},
		{"a break behind its block", "a break out of no block", nil, []lower.Stmt{&lower.Block{Label: &lower.Label{Name: "outer"}, Stmts: []lower.Stmt{&lower.Block{Label: ended}, &lower.Break{Label: ended}}}}},
		{"a break behind its loop", "a break out of no block", nil, []lower.Stmt{&lower.Block{Label: &lower.Label{Name: "outer"}, Stmts: []lower.Stmt{&lower.Loop{Label: ended}, &lower.Break{Label: ended}}}}},
		{"a break behind a jump that does not reach", "a break out of no block", nil, []lower.Stmt{&lower.If{Cond: zero(lower.BoolType), Then: long}, &lower.Break{Label: ended}}},
		{"the first of two", "a break out of no block", &lower.Unary{Op: lower.Sqrt, X: zero(i64)}, []lower.Stmt{&lower.Break{Label: ended}}},
		{"a vector", "a vector", unknownVec{&lower.VecCast{To: ints, X: zero(ints)}}, nil},
		{"a vector that is passed", "a vector", nil, []lower.Stmt{&lower.CallStmt{Fn: &lower.FuncAddr{Fn: takes}, Args: []lower.Expr{unknownVec{&lower.VecCast{To: ints, X: zero(ints)}}}}}},
		{"a vector that is returned", "a vector", nil, []lower.Stmt{&lower.Return{Value: vector(lower.Add, ints)}}},
	} {
		t.Run(tt.what, func(t *testing.T) {
			g := riscv64.NewGen(&named{}, nil)
			m := listed.New("f")
			m.Add(tt.s...)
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
			start, alone := g.Buf.Len(), riscv64.NewGen(&named{}, nil)
			if err := g.Func(next()); err != nil {
				t.Fatalf("the next function: %v", err)
			}
			if err := alone.Func(next()); err != nil || !bytes.Equal(g.Buf.Code[start:], alone.Buf.Code) {
				t.Errorf("the next function is another one than without the first (%v)", err)
			}
		})
	}
}

// TestNoLabelsLeft: a function that is written leaves no label and no jump behind, so the
// next one counts its labels from the first number again, and the end of each has looked
// for jumps without a target.
// covers: VR-1474
func TestNoLabelsLeft(t *testing.T) {
	g := riscv64.NewGen(&named{}, checkFunc)
	first := new(riscv64.Buf).NewLabel()
	for _, f := range slices.Concat(listed.Stmts(), more()) {
		if err := g.Func(f); err != nil {
			t.Fatalf("%s: %v", f.Symbol, err)
		}
		if got := g.Buf.NewLabel(); got != first {
			t.Fatalf("behind %s the next label is %d, want %d", f.Symbol, got, first)
		}
		g.Buf.DropLabels()
	}
}

// TestNotes compares what a debugger is told of some functions with a golden file: the
// place in the source of each statement, how the frame of the caller is found and how
// large it is, and where each variable lives and is visible. The code is the same as
// without the notes.
// covers: VR-1485 VR-3420
func TestNotes(t *testing.T) {
	i64, truth := lower.Int64Type, lower.BoolType
	files := source.NewSet()
	at := files.Add(&source.File{Name: "a.vare", Content: bytes.Repeat([]byte("x"), 1000)}).Pos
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
	num := func(v int64) lower.Expr { return listed.Num(i64, v) }
	get := listed.Get

	bare := listed.New("bare")
	bare.Pos = at(10)
	alone := &lower.Func{Symbol: "alone", Name: "main.alone", HasBody: true}

	plain := listed.New("plain")
	plain.Pos = at(100)
	n, yes, big := debug(plain.Param(i64), 0, 0), debug(plain.Param(truth), 0, 0), debug(plain.Param(&lower.Array{Len: 5, Elem: i64}), 0, 0)
	debug(plain.Param(&lower.Struct{Name: "main_Empty"}), 0, 0)
	all, inner, never, late := debug(plain.Local(i64), 110, 190), debug(plain.Local(i64), 130, 150), debug(plain.Local(i64), 181, 182), debug(plain.Local(i64), 180, 190)
	plain.Add(
		&lower.Assign{At: plain.Pos, Dst: never, Src: num(3)}, // by the compiler
		set(110, all, get(&lower.IndexOf{X: big, Index: num(1)})),
		&lower.If{At: at(120), Cond: get(yes), Then: []lower.Stmt{
			set(130, inner, num(1)), set(140, all, get(inner)),
			&lower.If{At: at(145), Cond: get(yes), Then: []lower.Stmt{&lower.Panic{At: at(146), Kind: lower.DivideByZero}}},
		}},
		&lower.Assign{Dst: n, Src: get(all)}, // without a place
		set(180, late, get(n)),
		&lower.Return{At: at(185)},
	)

	// The large frame, and one with arguments of a call on the stack.
	wide := listed.New("wide")
	wide.Pos = at(200)
	aligned := &lower.Struct{Name: "main_Aligned", Vec: &lower.Vec{Elem: lower.Float64Type, N: 4}, Fields: []lower.Field{{Name: "e", Type: &lower.Array{Len: 4, Elem: lower.Float64Type}}}}
	x, y := debug(wide.Param(aligned), 0, 0), debug(wide.Local(aligned), 210, 230)
	wide.Add(set(210, y, get(x)), &lower.If{At: at(220), Cond: listed.Num(truth, 1), Then: []lower.Stmt{&lower.Return{At: at(221)}}})

	many := listed.New("many")
	many.Pos = at(300)
	callee := &lower.Func{Symbol: "callee", Name: "main.callee", Params: []*lower.Local{{Type: lower.ContextPtr}}}
	args := []lower.Expr{many.Context()}
	for i := range 10 {
		p := debug(many.Param(i64), 0, 0)
		callee.Params, args = append(callee.Params, &lower.Local{Type: i64}), append(args, get(p))
		if i == 5 {
			many.Add(set(310, p, num(1)))
		}
	}
	many.Add(&lower.CallStmt{At: at(320), Fn: &lower.FuncAddr{Fn: callee}, Args: args}, &lower.If{At: at(330), Cond: listed.Num(truth, 1), Then: []lower.Stmt{&lower.Return{At: at(331)}}})

	var want []byte
	for _, notes := range []*walk.Notes{nil, {}} {
		g := riscv64.NewGen(&named{}, checkFunc)
		g.Notes = notes
		var starts []int
		for _, f := range []*lower.Func{bare.Func, plain.Func, wide.Func, alone, many.Func} {
			starts = append(starts, g.Buf.Len())
			if err := g.Func(f); err != nil {
				t.Fatal(err)
			}
		}
		if notes == nil {
			want = g.Buf.Code
			continue
		}
		if !bytes.Equal(g.Buf.Code, want) {
			t.Errorf("the code with notes is\n%x\nwant\n%x", g.Buf.Code, want)
		}
		var out strings.Builder
		fmt.Fprintf(&out, "starts %x\n", starts)
		for _, n := range notes.Lines {
			fmt.Fprintf(&out, "line %x %d start %t cold %t\n", n.Off, files.Offset(n.Pos), n.BodyStart, n.Cold)
		}
		for _, n := range notes.Frame {
			fmt.Fprintf(&out, "frame %x %d\n", n.Off, n.Rule)
		}
		for _, n := range notes.Sizes {
			fmt.Fprintf(&out, "size above %d whole %d\n", n.Above, n.Size)
		}
		for _, n := range notes.Vars {
			fmt.Fprintf(&out, "variable %s %d indirect %t wide %t from %x to %x\n", n.Debug.Name, n.Off, n.Indirect, n.Wide, n.Low, n.High)
		}
		compareGolden(t, filepath.Join("testdata", "notes.golden"), out.String())
	}
}

// TestFrameSizes: a function whose variables and arguments fit has the frame that one
// instruction makes, up to 2 KB, and beyond that the large one, up to a gigabyte.
// covers: VR-3406
func TestFrameSizes(t *testing.T) {
	const gigabyte = 1 << 30
	for _, tt := range []struct {
		name  string
		sizes []int64 // of the variables
		args  int     // of a call, all of them integers
		want  string  // which frame, with the room below the saved registers, or "" for an error
	}{
		{"nothing", nil, 0, "small 0"},
		{"one byte", []int64{1}, 0, "small 16"},
		{"sixteen", []int64{16}, 0, "small 16"},
		{"seventeen", []int64{17}, 0, "small 32"},
		{"the largest of one instruction", []int64{2048}, 0, "small 2048"},
		{"one byte more", []int64{2049}, 0, "large 2064"}, // with the 8 bytes of the old stack pointer
		{"the most arguments", nil, 8 + 256, "small 2048"},
		{"one argument more", nil, 8 + 257, "large 2080"},
		{"a gigabyte with the old stack pointer", []int64{gigabyte - 8}, 0, "large 1073741824"},
		{"one byte more than that", []int64{gigabyte - 7}, 0, ""},
		{"two that fit", []int64{600 << 20, 400 << 20}, 0, "large 1048576016"},
		{"two that do not", []int64{600 << 20, 600 << 20}, 0, ""},
		{"four gigabytes", []int64{4 * gigabyte}, 0, ""},
		{"four gigabytes between others", []int64{8, 4 * gigabyte, 8}, 0, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := &lower.Func{Symbol: "f", Name: "main.f", HasBody: true}
			for i, n := range tt.sizes {
				f.Locals = append(f.Locals, &lower.Local{Name: fmt.Sprintf("l%d", i), Type: &lower.Array{Len: n, Elem: lower.Int8Type}})
			}
			if tt.args > 0 {
				callee, args := &lower.Func{Symbol: "callee", Name: "main.callee"}, []lower.Expr(nil)
				for i := range tt.args {
					callee.Params, args = append(callee.Params, &lower.Local{Type: lower.Int64Type}), append(args, listed.Num(lower.Int64Type, int64(i)))
				}
				f.Body = []lower.Stmt{&lower.CallStmt{Fn: &lower.FuncAddr{Fn: callee}, Args: args}}
			}
			g := riscv64.NewGen(&named{}, nil)
			err := g.Func(f)
			if tt.want == "" {
				if appErr, ok := errors.FromError(err); !ok || !appErr.HasRoute("Gen.Func.NativeNotYet") {
					t.Fatalf("%v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			word := func(i int) uint32 { return binary.LittleEndian.Uint32(g.Buf.Code[4*i:]) }
			got := ""
			switch {
			case word(0) == 0xff010113 && word(4)&0xfffff == 0x10113: // addi sp, sp, -16 and, behind three others, addi sp, sp, -n
				got = fmt.Sprintf("small %d", -(int32(word(4)) >> 20))
			case word(7)&0xfff == 0x3b7 && word(8)&0xfffff == 0x38393: // lui t2, high; addi t2, t2, low
				got = fmt.Sprintf("large %d", int32(word(7)&^0xfff)+int32(word(8))>>20)
			}
			if got != tt.want {
				t.Errorf("%s, want %s (% x)", got, tt.want, g.Buf.Code[:36])
			}
		})
	}
}
