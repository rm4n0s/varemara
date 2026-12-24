package arm64_test

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/native/arm64"
	"github.com/rm4n0s/varemara/internal/testutil/listed"
)

// more returns the functions of the group "more" of TestListing, whose code is only of
// arm64 what it is: numbers that take two instructions there, comparisons with numbers
// that no instruction has, jumps on a comparison of floats, with a NaN among them, where
// the address for a large result comes in, and a call with arguments on the stack from a
// frame at a multiple of 32.
func more() []*lower.Func {
	i32, i64, truth, f64 := lower.Int32Type, lower.Int64Type, lower.BoolType, lower.Type(&lower.Float{Bits: 64})
	var funcs []*lower.Func

	m := listed.New("distances")
	p, q := m.Param(lower.RawPtr), m.Param(lower.RawPtr)
	for _, n := range []int64{4095, 4096, 4097, 0x123456, 1<<24 - 1, 1 << 24, 1<<24 + 1, -4095, -4097} {
		m.Set(q, listed.Bin(lower.PtrAdd, listed.Get(p), listed.Num(i64, n)))
	}
	funcs = append(funcs, m.Func)

	m = listed.New("comparisons")
	n, small, b := m.Param(i64), m.Param(i32), m.Param(truth)
	for _, x := range []int64{4095, 4097, -4097, 1 << 40} {
		m.Set(b, listed.Bin(lower.Lt, listed.Get(n), listed.Num(i64, x)))
		m.Set(b, listed.Bin(lower.Ge, listed.Get(small), listed.Num(i32, x)))
		m.Add(&lower.If{Cond: listed.Bin(lower.Eq, listed.Get(n), listed.Num(i64, x)), Then: []lower.Stmt{&lower.Assign{Dst: n, Src: listed.Num(i64, 1)}}})
	}
	funcs = append(funcs, m.Func)

	m = listed.New("float_jumps")
	x, y, n := m.Param(f64), m.Param(f64), m.Param(i64)
	set := func(v int64) []lower.Stmt { return []lower.Stmt{&lower.Assign{Dst: n, Src: listed.Num(i64, v)}} }
	for _, op := range []lower.Op{lower.Eq, lower.Ne, lower.Lt, lower.Le, lower.Gt, lower.Ge} {
		m.Add(
			&lower.If{Cond: listed.Bin(op, listed.Get(x), listed.Get(y)), Then: set(1), Else: set(2)},
			&lower.If{Cond: &lower.Unary{Op: lower.Not, X: listed.Bin(op, listed.Get(x), listed.Get(y))}, Then: set(3)},
		)
	}
	funcs = append(funcs, m.Func)

	// The address for a large result is the second argument, also of a function that has
	// one argument or none, and what has no size takes no register.
	large, empty := &lower.Array{Len: 5, Elem: i64}, &lower.Struct{Name: "main_Empty"}
	for i, params := range [][]lower.Type{{}, {lower.ContextPtr}, {lower.ContextPtr, i64}, {empty}, {lower.ContextPtr, empty, i64}} {
		f := &lower.Func{Symbol: fmt.Sprintf("large_%d", i), Name: fmt.Sprintf("main.large_%d", i), HasBody: true, Result: large}
		for _, t := range params {
			f.Params = append(f.Params, &lower.Local{Name: "p", Type: t})
		}
		caller := listed.New(fmt.Sprintf("calls_%d", i))
		var args []lower.Expr
		for _, t := range params {
			args = append(args, listed.Get(caller.Local(t)))
		}
		caller.Add(&lower.CallStmt{Dst: caller.Local(large), Fn: &lower.FuncAddr{Fn: f}, Args: args})
		f.Body = []lower.Stmt{&lower.Return{Value: &lower.Zero{Typ: large}}}
		funcs = append(funcs, f, caller.Func)
	}

	m = listed.New("shifts_by_one")
	for _, elem := range []lower.Type{listed.Int(true, 16), listed.Int(false, 64)} {
		x := m.Local(listed.Vec(elem, 16))
		for _, op := range []lower.Op{lower.Shl, lower.Shr} {
			m.Set(x, &lower.VecShift{Op: op, X: listed.Get(x), Count: listed.Num(lower.UintType, 1), Wide: true})
		}
	}
	funcs = append(funcs, m.Func)

	// A frame at a multiple of 32, with one argument on the stack, whose place has to be larger then.
	f := &lower.Func{Symbol: "takes_9", Name: "main.takes_9"}
	caller := listed.New("aligned_calls")
	wide := listed.Vec(i64, 32)
	from, v := caller.Param(i64), caller.Param(listed.Pointer(wide))
	caller.Set(caller.Local(wide), listed.Get(listed.Behind(v)))
	var args []lower.Expr
	for range 9 {
		f.Params = append(f.Params, &lower.Local{Name: "p", Type: i64})
		args = append(args, listed.Get(from))
	}
	caller.Add(&lower.CallStmt{Fn: &lower.FuncAddr{Fn: f}, Args: args})
	return append(funcs, caller.Func)
}

// A jumping is an instruction that jumps to another one of its function.
type jumping struct {
	at   int    // which instruction it is
	op   uint32 // without its distance
	dist int    // to the instruction that it goes to
}

const jumpAlways = 0x14000000

// jumpsOf returns the jumps in the code.
func jumpsOf(code []byte) []jumping {
	var list []jumping
	for i := range len(code) / 4 {
		w := binary.LittleEndian.Uint32(code[4*i:])
		switch {
		case w&0xfc000000 == jumpAlways:
			list = append(list, jumping{i, jumpAlways, int(int32(w<<6) >> 6)})
		case w&0xff000010 == 0x54000000, w&0x7e000000 == 0x34000000: // b.cond, cbz and cbnz
			list = append(list, jumping{i, w &^ (1<<19 - 1<<5), int(int32(w<<8) >> 13)})
		}
	}
	return list
}

// TestFarJumps: in a function that is longer than a jump on a condition reaches, 1 MB,
// each of them has the opposite condition and goes over a jump without one, to where the
// jump of a short function goes. The function behind it has the short jumps again.
// covers: VR-3338
func TestFarJumps(t *testing.T) {
	i64, truth := lower.Int64Type, lower.BoolType
	// Three blocks of n statements each, behind the three kinds of conditions, and a check
	// whose code stands behind all of them. With a large variable the frame is large too.
	function := func(n int, large bool) *lower.Func {
		m := listed.New(fmt.Sprintf("far_%d_%v", n, large))
		x, b, f := m.Param(i64), m.Param(truth), m.Param(&lower.Float{Bits: 64})
		if large {
			m.Local(&lower.Array{Len: 5000, Elem: i64})
		}
		block := slices.Repeat([]lower.Stmt{&lower.Assign{Dst: x, Src: listed.Bin(lower.Add, listed.Get(x), listed.Num(i64, 1))}}, n)
		m.Add(
			&lower.If{Cond: listed.Bin(lower.Lt, listed.Get(x), listed.Num(i64, 7)), Then: []lower.Stmt{&lower.Panic{Kind: lower.DivideByZero}}},
			&lower.If{Cond: listed.Bin(lower.Lt, listed.Get(x), listed.Num(i64, 5)), Then: block},
			&lower.If{Cond: listed.Get(b), Then: block},
			&lower.If{Cond: listed.Bin(lower.Eq, listed.Get(f), listed.Get(f)), Then: block},
		)
		return m.Func
	}
	for _, large := range []bool{false, true} {
		t.Run(fmt.Sprintf("a large frame %v", large), func(t *testing.T) {
			g := arm64.NewGen(&named{}, checkFunc)
			code := func(n int) []byte {
				t.Helper()
				start := g.Buf.Len()
				if err := g.Func(function(n, large)); err != nil {
					t.Fatal(err)
				}
				return slices.Clone(g.Buf.Code[start:])
			}
			short, longer := code(1), code(2)
			each := (len(longer) - len(short)) / 4 / 3 // the instructions of a statement
			const n = 100_000
			far := code(n)
			if len(far) < 1<<20 {
				t.Fatalf("the function has %d bytes, no more than a jump reaches", len(far))
			}
			near, got := jumpsOf(short), jumpsOf(far)
			if len(near) != 4 || len(got) != 2*len(near) {
				t.Fatalf("%d jumps in the short function and %d in the far one, want 4 and 8", len(near), len(got))
			}
			blocks := []int{3, 1, 1, 1} // that each jump goes over
			for i, j := range near {
				over, to := got[2*i], got[2*i+1]
				opposite := j.op ^ 1
				if j.op>>24 != 0x54 {
					opposite = j.op ^ 1<<24
				}
				if over.op != opposite || over.dist != 2 || to.at != over.at+1 || to.op != jumpAlways {
					t.Errorf("the jump %d is %+v and %+v, want %08x over a jump", i, over, to, opposite)
				}
				// Behind the first one each of the jumps on the way has an instruction more.
				if want := j.dist + blocks[i]*(n-1)*each + blocks[i]/3*3; to.dist != want {
					t.Errorf("the jump %d goes %d instructions on, want %d", i, to.dist, want)
				}
			}
			if again := code(1); !slices.Equal(again, short) {
				t.Error("the short function has another code behind the far one")
			}
		})
	}
}

// TestFacts compares what the generator says of some functions with a golden file: how
// much stack each takes, and where its calls and its loops are (SPEC §22.9). Without
// Track it says nothing of those, and the code is the same.
// covers: VR-2035 VR-3250
func TestFacts(t *testing.T) {
	m := listed.New("nil_check")
	p, n := m.Param(listed.Pointer(lower.Int64Type)), m.Param(lower.Int64Type)
	m.Add(&lower.NilCheck{Ptr: listed.Get(p)})
	m.Set(n, listed.Get(listed.Behind(p)))
	m.Add(&lower.NilCheck{Ptr: listed.Get(p)})
	wide := listed.New("wide_frame")
	wide.Local(listed.Vec(lower.Int64Type, 32))
	wide.Add(&lower.Loop{Label: &lower.Label{Name: "ever"}, Body: []lower.Stmt{&lower.Panic{Kind: lower.DivideByZero}}})
	asks := listed.New("features")
	asks.Set(asks.Local(lower.Uint32Type), &lower.CPUFeatures{})
	funcs := slices.Concat(listed.Stmts(), listed.Uses()[:3], []*lower.Func{m.Func, asks.Func, wide.Func})

	statement := func(s lower.Stmt) string {
		if s == nil {
			return "none"
		}
		return strings.TrimPrefix(fmt.Sprintf("%T", s), "*lower.")
	}
	g, without := arm64.NewGen(&named{}, checkFunc), arm64.NewGen(&named{}, checkFunc)
	g.Track = true
	g.FeaturesStack, without.FeaturesStack = 48, 48
	var out strings.Builder
	for _, f := range funcs {
		if err := g.Func(f); err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&out, "%s: %d bytes of stack, %d pushed\n", f.Symbol, g.Stack.Size, g.Stack.Pushed)
		for _, c := range g.Flow.Calls {
			name := c.Name
			if c.Fn != nil {
				name = c.Fn.Symbol
			}
			fmt.Fprintf(&out, "\tcall at %#x of %q for a %s\n", c.At, name, statement(c.Stmt))
		}
		for _, l := range g.Flow.Loops {
			label := "none"
			if l.Stmt != nil {
				label = l.Stmt.Label.Name
			}
			fmt.Fprintf(&out, "\tloop %s at %#x, back from %#x\n", label, l.Start, l.Back)
		}
		if err := without.Func(f); err != nil {
			t.Fatal(err)
		}
		if without.Stack != g.Stack || without.Flow.Calls != nil || without.Flow.Loops != nil {
			t.Errorf("%s: without Track there are %+v and %+v", f.Symbol, without.Stack, without.Flow)
		}
	}
	if !slices.Equal(g.Buf.Code, without.Buf.Code) {
		t.Error("the code is another one with Track")
	}
	g.Track = false
	if err := g.Func(funcs[0]); err != nil || len(g.Flow.Calls)+len(g.Flow.Loops) > 0 {
		t.Errorf("behind the others, without Track: %v, %+v", err, g.Flow)
	}
	compareGolden(t, filepath.Join("testdata", "facts.golden"), out.String())
}

// compareGolden compares a text with a golden file, which -update writes.
func compareGolden(t *testing.T, path, got string) {
	t.Helper()
	if updating() {
		if err := os.WriteFile(path, []byte(got), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%v (run the test with -update to write it)", err)
	}
	if got != string(want) {
		t.Errorf("it is\n%s\nwant\n%s", got, want)
	}
}
