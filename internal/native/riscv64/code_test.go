package riscv64_test

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/native/riscv64"
	"github.com/rm4n0s/varemara/internal/testutil/listed"
)

// more returns the functions of the group "more" of TestListing, whose code is only of
// RISC-V what it is: numbers that take one instruction, two or more there, comparisons with
// numbers that no instruction has, jumps on a comparison of floats, with a NaN among them, where
// the address for a large result comes in, numbers of 32 bits that are passed, atomic
// operations on 16 bits, floats that lie far, copies at the sizes where they get a loop,
// values that wait behind a variable of one byte, and a call with arguments on the stack from a frame at a multiple of 32.
func more() []*lower.Func {
	i32, i64, truth, f64 := lower.Int32Type, lower.Int64Type, lower.BoolType, lower.Type(&lower.Float{Bits: 64})
	var funcs []*lower.Func

	m := listed.New("distances")
	p, q := m.Param(lower.RawPtr), m.Param(lower.RawPtr)
	for _, n := range []int64{2047, 2048, 2049, -2048, -2049, 0x123456, 0x123800, 1<<31 - 2048, 1<<31 - 1, 1 << 31, -1 << 31, 1 << 40} {
		m.Set(q, listed.Bin(lower.PtrAdd, listed.Get(p), listed.Num(i64, n)))
	}
	funcs = append(funcs, m.Func)

	m = listed.New("comparisons")
	n, small, b := m.Param(i64), m.Param(i32), m.Param(truth)
	for _, x := range []int64{0, 2047, 2048, -2048, -2049, 1 << 40} {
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

	// A number of 32 bits is passed and returned with its sign, also without one of its
	// type, from every kind of place and on the stack.
	u32, u16 := listed.Int(false, 32), listed.Int(false, 16)
	words := &lower.Func{Symbol: "words", Name: "main.words", Result: u32}
	passes := listed.New("passes_words")
	passes.Result = u32
	w, s, h := passes.Param(u32), passes.Param(i32), passes.Param(u16)
	var few []lower.Expr
	for i := range 3 {
		sum := listed.Bin(lower.Add, listed.Get(w), listed.Num(u32, int64(i)))
		few = append(few, listed.Get(w), sum, listed.Num(u32, 1<<31), listed.Get(s), listed.Get(h))
	}
	for _, x := range few {
		words.Params = append(words.Params, &lower.Local{Name: "p", Type: x.Type()})
	}
	passes.Add(&lower.CallStmt{Dst: w, Fn: &lower.FuncAddr{Fn: words}, Args: few}, &lower.Return{Value: listed.Get(w)})
	funcs = append(funcs, passes.Func)

	// An atomic operation on 16 bits works on the word around them.
	halves := listed.New("atomic_uint16")
	at, half := halves.Param(listed.Pointer(u16)), halves.Param(u16)
	for _, op := range []lower.AtomicOp{lower.AtomicSwap, lower.AtomicAdd, lower.AtomicAnd, lower.AtomicOr} {
		halves.Add(&lower.Atomic{Op: op, Dst: half, Addr: listed.Get(at), Args: []lower.Expr{listed.Get(half)}})
	}
	halves.Add(&lower.Atomic{Op: lower.AtomicCompareAndSwap, Dst: halves.Local(truth), Addr: listed.Get(at), Args: []lower.Expr{listed.Get(half), listed.Num(u16, 7)}})
	funcs = append(funcs, halves.Func)

	// Floats at a name, and further from a register than an instruction reaches.
	single := lower.Type(listed.Single)
	placed := listed.New("float_places")
	for _, t := range []lower.Type{single, f64} {
		name := "global_" + t.String()
		list := &lower.Array{Len: 1000, Elem: t}
		v, behind, own := placed.Param(t), placed.Param(listed.Pointer(list)), placed.Local(list)
		at := func(x lower.Place, i int64) lower.Place { return &lower.IndexOf{X: x, Index: listed.Num(i64, i)} }
		for _, place := range []lower.Place{
			&lower.GlobalRef{Global: &lower.Global{Symbol: name, Type: t}}, at(&lower.GlobalRef{Global: &lower.Global{Symbol: name + "_list", Type: list}}, 3),
			at(listed.Behind(behind), 255), at(listed.Behind(behind), 256), at(listed.Behind(behind), 512), at(own, 1), at(own, 999),
		} {
			placed.Set(v, listed.Get(place))
			placed.Set(place, listed.Get(v))
			placed.Set(place, listed.Bin(lower.Mul, listed.Get(v), listed.Get(v)))
			placed.Set(v, listed.Bin(lower.Add, listed.Get(place), listed.Get(place)))
		}
	}
	funcs = append(funcs, placed.Func)

	// Copies whose size is the last one without a loop, the first one with a loop, and that
	// of one round of it, and small ones that begin or end where no instruction reaches.
	u8 := lower.Type(listed.Int(false, 8))
	copied := listed.New("copy_sizes")
	for _, list := range []*lower.Array{{Len: 17, Elem: u8}, {Len: 32, Elem: u8}, {Len: 33, Elem: u16}, {Len: 16, Elem: i64}, {Len: 17, Elem: i64}, {Len: 21, Elem: i64}} {
		to := listed.Behind(copied.Param(listed.Pointer(list)))
		copied.Set(to, listed.Get(listed.Behind(copied.Param(listed.Pointer(list)))))
		copied.Set(to, &lower.Zero{Typ: list})
	}
	pair := &lower.Array{Len: 2, Elem: i64}
	copiedFar := listed.New("copy_far")
	for _, before := range []int64{2024, 2032, 2040, 2048, 4096, 6000} {
		t := &lower.Struct{Name: fmt.Sprintf("main_Before%d", before), Fields: []lower.Field{{Name: "before", Type: &lower.Array{Len: before / 8, Elem: i64}}, {Name: "x", Type: pair}}}
		from := &lower.FieldOf{X: listed.Behind(copiedFar.Param(listed.Pointer(t))), Index: 1}
		to := &lower.FieldOf{X: copiedFar.Local(t), Index: 1}
		copiedFar.Set(to, listed.Get(from))
		copiedFar.Set(from, listed.Get(to))
		copiedFar.Set(from, &lower.Zero{Typ: pair})
	}
	funcs = append(funcs, copied.Func, copiedFar.Func)

	// Operations with a number, and elements of a vector, which lies in memory as an array.
	numbered := listed.New("with_numbers")
	for _, t := range []lower.Type{i32, u32, i64, u8} {
		x := numbered.Param(t)
		for _, op := range []lower.Op{lower.Add, lower.Sub, lower.And, lower.Or, lower.Xor, lower.AndNot} {
			for _, v := range []int64{5, 100} {
				numbered.Set(x, listed.Bin(op, listed.Get(x), listed.Num(t, v)))
			}
			numbered.Set(x, listed.Bin(op, listed.Get(x), listed.Num(t, -2048)))
		}
	}
	lanes := listed.Behind(numbered.Param(listed.Pointer(listed.Vec(i64, 32))))
	lane, number := &lower.VecElem{X: lanes, Index: listed.Num(i64, 3)}, numbered.Param(i64)
	numbered.Set(number, listed.Get(lane))
	numbered.Set(lane, listed.Get(number))
	numbered.Set(lane, listed.Bin(lower.Add, listed.Get(number), listed.Num(i64, 1)))
	funcs = append(funcs, numbered.Func)

	// Values that wait in the frame behind a variable of one byte: a place of 8 bytes that
	// took less would lie over it.
	for _, t := range []lower.Type{f64, i64} {
		odd := listed.New("waits_behind_a_byte_" + t.String())
		a, b, n, on := odd.Param(t), odd.Param(t), odd.Param(i64), odd.Local(truth)
		op := func(o lower.Op, x, y lower.Expr) lower.Expr { return listed.Bin(o, x, y) }
		sum := func() lower.Expr { return op(lower.Add, listed.Get(a), listed.Get(b)) }
		odd.Set(on, op(lower.Gt, listed.Get(n), listed.Num(i64, 3)))
		product := op(lower.Mul, sum(), op(lower.Sub, listed.Get(a), listed.Get(b)))
		cubes := op(lower.Mul, op(lower.Mul, listed.Get(b), listed.Get(b)), sum())
		less := op(lower.Lt, product, op(lower.Sub, op(lower.Mul, listed.Get(a), listed.Get(a)), cubes))
		odd.Add(&lower.If{Cond: less, Then: []lower.Stmt{&lower.Assign{Dst: n, Src: listed.Num(i64, 1)}}})
		odd.Add(&lower.If{Cond: listed.Get(on), Then: []lower.Stmt{&lower.Assign{Dst: n, Src: listed.Num(i64, 2)}}})
		funcs = append(funcs, odd.Func)
	}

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

// A sameName gives every symbol the same number.
type sameName int32

func (n sameName) Symbol(any) int32 { return int32(n) }

// TestFirstSymbol: the symbol with the number 0 is one like any other. Every function of
// the listings has the same code with it.
// covers: VR-1474
func TestFirstSymbol(t *testing.T) {
	for _, f := range slices.Concat(listed.Moves(), listed.Floats(), listed.Places(), listed.Stmts(), listed.FarPlaces(), more()) {
		first, other := riscv64.NewGen(sameName(0), checkFunc), riscv64.NewGen(sameName(7), checkFunc)
		for _, g := range []*riscv64.Gen{first, other} {
			if err := g.Func(f); err != nil {
				t.Fatalf("%s: %v", f.Symbol, err)
			}
		}
		for i := range other.Buf.Fixups {
			other.Buf.Fixups[i].Sym -= 7
		}
		if !slices.Equal(first.Buf.Code, other.Buf.Code) || !slices.Equal(first.Buf.Fixups, other.Buf.Fixups) {
			t.Errorf("%s has another code with the first symbol than with the eighth", f.Symbol)
		}
	}
}

// A jumping is a jump of a function to another place in it.
type jumping struct {
	at, to int    // the instruction, and the one that it goes to
	op     uint32 // the instruction without its distance
}

const (
	jumpShort = 0x6f    // jal zero
	jumpLong  = 0xf97   // auipc t6, with the next one:
	jumpRest  = 0xf8067 // jalr zero, t6
)

// jumpsOf returns the jumps in the code, but for calls.
func jumpsOf(code []byte) []jumping {
	word := func(i int) uint32 { return binary.LittleEndian.Uint32(code[4*i:]) }
	var list []jumping
	for i := range len(code) / 4 {
		switch w := word(i); {
		case w&0x7f == 0x63:
			dist := int32(w)>>31<<12 | int32(w>>7&1<<11|w>>25&0x3f<<5|w>>8&0xf<<1)
			list = append(list, jumping{i, i + int(dist)/4, w & 0x1fff07f})
		case w&0xfff == jumpShort:
			dist := int32(w)>>31<<20 | int32(w>>12&0xff<<12|w>>20&1<<11|w>>21&0x3ff<<1)
			list = append(list, jumping{i, i + int(dist)/4, jumpShort})
		case w&0xfff == jumpLong && word(i+1)&0xfffff == jumpRest:
			list = append(list, jumping{i, i + int(int32(w&^0xfff)+int32(word(i+1))>>20)/4, jumpLong})
		}
	}
	return list
}

// TestFarJumps: in a function that is longer than a jump on a condition reaches, 4 KB,
// each of them has the opposite condition and goes over a jump without one, to where the
// jump of a short function goes; and in one that is longer than that jump reaches, 1 MB,
// it is two instructions, also where there is no condition. The function behind it has the
// short jumps again.
// covers: VR-3406
func TestFarJumps(t *testing.T) {
	i64, truth := lower.Int64Type, lower.BoolType
	// Four blocks of n statements each, behind the three kinds of conditions and behind an
	// "else", and a check whose code stands behind all of them. With a large variable the
	// frame is large too.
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
			&lower.If{Cond: listed.Bin(lower.Eq, listed.Get(f), listed.Get(f)), Then: block},
			&lower.If{Cond: listed.Get(b), Then: block, Else: block},
		)
		return m.Func
	}
	for _, tt := range []struct {
		n     int
		least int    // the size of the function, in bytes
		op    uint32 // the jump without a condition
		size  int    // how many instructions that is
	}{{400, 4 << 10, jumpShort, 1}, {100_000, 1 << 20, jumpLong, 2}} {
		for _, large := range []bool{false, true} {
			t.Run(fmt.Sprintf("%d statements, a large frame %v", tt.n, large), func(t *testing.T) {
				g := riscv64.NewGen(&named{}, checkFunc)
				code := func(n int) []byte {
					t.Helper()
					start := g.Buf.Len()
					if err := g.Func(function(n, large)); err != nil {
						t.Fatal(err)
					}
					return slices.Clone(g.Buf.Code[start:])
				}
				short, longer := code(1), code(2)
				each := (len(longer) - len(short)) / 4 / 4 // the instructions of a statement
				far := code(tt.n)
				if len(far)/4 < tt.least {
					t.Fatalf("the function has %d bytes, and each block no more than a jump reaches", len(far))
				}
				near, got := jumpsOf(short), jumpsOf(far)
				if len(near) != 5 || near[4].op != jumpShort || len(got) != 9 {
					t.Fatalf("%d jumps in the short function and %d in the far one, want 5 and 9", len(near), len(got))
				}
				// place is where the instruction i of the short function is in the far one: each
				// block before it is longer, and each jump.
				place := func(i int) int {
					to := i
					for n, j := range near {
						if n > 0 && j.at+each < i { // a block stands behind each jump but the first one
							to += (tt.n - 1) * each
						}
						if j.at < i && n < 4 {
							to += tt.size
						} else if j.at < i {
							to += tt.size - 1
						}
					}
					return to
				}
				for i, j := range near {
					want := []jumping{{place(j.at), place(j.to), tt.op}}
					if i < 4 {
						over := jumping{place(j.at), place(j.at) + 1 + tt.size, j.op ^ 1<<12}
						want = []jumping{over, {over.at + 1, place(j.to), tt.op}}
					}
					if have := got[2*i : 2*i+len(want)]; !slices.Equal(have, want) {
						t.Errorf("the jump %d is %+v, want %+v", i, have, want)
					}
				}
				if again := code(1); !slices.Equal(again, short) {
					t.Error("the short function has another code behind the far one")
				}
			})
		}
	}
}

// TestFacts compares what the generator says of some functions with a golden file: how
// much stack each takes, and where its calls and its loops are (SPEC §22.9). Without
// Track it says nothing of those, and the code is the same.
// covers: VR-2035 VR-3250 VR-3418 VR-3419
func TestFacts(t *testing.T) {
	m := listed.New("nil_check")
	p, n := m.Param(listed.Pointer(lower.Int64Type)), m.Param(lower.Int64Type)
	m.Add(&lower.NilCheck{Ptr: listed.Get(p)})
	m.Set(n, listed.Get(listed.Behind(p)))
	m.Add(&lower.NilCheck{Ptr: listed.Get(p)})
	wide := listed.New("wide_frame")
	wide.Local(listed.Vec(lower.Int64Type, 32))
	wide.Add(&lower.Loop{Label: &lower.Label{Name: "ever"}, Body: []lower.Stmt{&lower.Panic{Kind: lower.DivideByZero}}})
	funcs := slices.Concat(listed.Stmts(), listed.Uses()[:3], []*lower.Func{m.Func, wide.Func})

	statement := func(s lower.Stmt) string {
		if s == nil {
			return "none"
		}
		return strings.TrimPrefix(fmt.Sprintf("%T", s), "*lower.")
	}
	g, without := riscv64.NewGen(&named{}, checkFunc), riscv64.NewGen(&named{}, checkFunc)
	g.Track = true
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
