package arm64_test

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/native/arm64"
	"github.com/rm4n0s/varemara/internal/native/walk"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/testutil/listed"
)

// TestListingCrypto is TestListing for the instructions of cryptography that simd has on
// arm64: AES, and the product without carries of each pair of halves.
// covers: VR-3347
func TestListingCrypto(t *testing.T) {
	m := listed.New("crypto")
	b, l := listed.Vec(listed.Int(false, 8), 16), listed.Vec(listed.Int(false, 64), 16)
	x, y, p, q := m.Local(b), m.Local(b), m.Local(l), m.Local(l)
	for _, name := range []string{"AESEnc", "AESEncLast", "AESDec", "AESDecLast"} {
		m.Set(x, &lower.VecInstr{Name: name, Typ: b, Args: []lower.Expr{listed.Get(x), listed.Get(y)}})
	}
	for choice := range 4 {
		m.Set(p, &lower.VecInstr{Name: "CLMul", Typ: l, Args: []lower.Expr{listed.Get(p), listed.Get(q)}, Choice: choice})
	}
	g := arm64.NewGen(&named{}, checkFunc)
	if err := g.Func(m.Func); err != nil {
		t.Fatal(err)
	}
	compareListing(t, "listing_crypto", []*lower.Func{m.Func}, map[string][]byte{m.Symbol: g.Buf.Code}, nil)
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
func TestNotYet(t *testing.T) {
	i64, f64 := lower.Int64Type, lower.Type(listed.Double)
	ints, floats := listed.Vec(listed.Int(true, 32), 16), listed.Vec(listed.Single, 16)
	zero := func(typ lower.Type) lower.Expr { return &lower.Zero{Typ: typ} }
	ended := &lower.Label{Name: "ended"}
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
		{"the first of two", "a break out of no block", &lower.Unary{Op: lower.Sqrt, X: zero(i64)}, []lower.Stmt{&lower.Break{Label: ended}}},
		{"a vector", "a vector", unknownVec{&lower.VecCast{To: ints, X: zero(ints)}}, nil},
		{"an operation on vectors of floats", "the operation % on vectors", vector(lower.Rem, floats), nil},
		{"an operation on vectors of integers", "the operation / on vectors", vector(lower.Div, ints), nil},
		{"a vector of one side", "the operation ! on vectors", &lower.VecUnary{Op: lower.Not, X: zero(ints)}, nil},
		{"an instruction", "the instruction SHA1Msg1", &lower.VecInstr{Name: "SHA1Msg1", Typ: ints, Args: []lower.Expr{zero(ints)}}, nil},
	} {
		t.Run(tt.what, func(t *testing.T) {
			g := arm64.NewGen(&named{}, nil)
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
			if err := g.Func(listed.New("next").Func); err != nil {
				t.Errorf("the next function: %v", err)
			}
		})
	}
}

// TestNotes compares what a debugger is told of some functions with a golden file: the
// place in the source of each statement, how the frame of the caller is found and how
// large it is, and where each variable lives and is visible. The code is the same as
// without the notes.
// covers: VR-1485 VR-3351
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
		g := arm64.NewGen(&named{}, checkFunc)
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
// instruction makes, and beyond the limits the large one, up to a gigabyte. What
// varemara stack says of it is the most that the instructions take.
// covers: VR-3338
func TestFrameSizes(t *testing.T) {
	const gigabyte = 1 << 30
	for _, tt := range []struct {
		name  string
		sizes []int64 // of the variables
		args  int     // of a call, all of them integers
		want  string  // the first instruction that makes the frame, or "" for an error
	}{
		{"nothing", nil, 0, "sub sp, sp, #16"},
		{"one byte", []int64{1}, 0, "sub sp, sp, #32"},
		{"sixteen", []int64{16}, 0, "sub sp, sp, #32"},
		{"seventeen", []int64{17}, 0, "sub sp, sp, #48"},
		{"the largest of one instruction", []int64{4080 - 16}, 0, "sub sp, sp, #4080"},
		{"one byte more", []int64{4080 - 16 + 1}, 0, "large 4089"}, // with the 8 bytes of the old stack pointer
		{"one byte at the end of 16 others", []int64{4080 - 16 + 9}, 0, "large 4097"},
		{"the most arguments", nil, 8 + 62, "sub sp, sp, #512"}, // 63 take a multiple of 16 bytes, which is 512
		{"one argument more", nil, 8 + 63, "large 536"},
		{"a gigabyte with the old stack pointer", []int64{gigabyte - 8}, 0, "large 1073741840"},
		{"one byte more than that", []int64{gigabyte - 7}, 0, ""},
		{"two that fit", []int64{600 << 20, 400 << 20}, 0, "large 1048576024"},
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
			g := arm64.NewGen(&named{}, nil)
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
			taken := int64(word(0) >> 10 & 0xfff)
			got := fmt.Sprintf("sub sp, sp, #%d", taken)
			if word(0)>>10 != 0xd10003ff>>10|word(0)>>10&0xfff || word(0)&0x3ff != 0x3ff {
				// mov x17, sp; mov w16, #low; movk w16, #high, lsl #16
				size := int64(word(1)>>5&0xffff | word(2)>>5&0xffff<<16)
				got, taken = fmt.Sprintf("large %d", size), 0
				// sp is a multiple of 16 before, and the frame ends at one of 32.
				for _, sp := range []int64{1 << 40, 1<<40 + 16} {
					taken = max(taken, sp-(sp-size)&^31)
				}
			}
			if int64(g.Stack.Size) != taken {
				t.Errorf("the frame is said to take %d bytes, and takes %d", g.Stack.Size, taken)
			}
			if got != tt.want {
				t.Errorf("%s, want %s (%08x %08x %08x)", got, tt.want, word(0), word(1), word(2))
			}
		})
	}
}
