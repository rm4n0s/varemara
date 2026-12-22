package native

import (
	"math"
	"math/big"
	"math/rand/v2"
	"testing"

	"github.com/rm4n0s/varemara/check/lowered"
	"github.com/rm4n0s/varemara/check/x86"
)

// TestWays builds a program with jumps, checks, divisions, shifts, floats and
// atomic operations: each function is shown, and with one instruction changed
// only where that makes no difference.
func TestWays(t *testing.T) {
	p, img := build(t, "ways")
	list := functions(p)
	if len(list) != 17 {
		t.Errorf("the program has %d functions", len(list))
	}
	for _, f := range list {
		if v := Function(p, img, f); !v.Shown {
			t.Errorf("%s: %s", f.Text, v.String())
		}
	}
	if !t.Failed() {
		allFaults(t, p, img)
	}
}

// TestWaysReasons looks at the reason that the validator gives for wrong code.
func TestWaysReasons(t *testing.T) {
	p, img := build(t, "ways")
	reasons(t, p, img, []wrong{
		{"sign", "setl al", "setge al", "jumps on", "if (%x < 0) {"},
		{"sign", "je ", "the opposite condition", "reads memory that the lowered form does not read", ""},
		{"sign", "je ", "a jump to a neighbour", "", ""},
		{"sum", "jmp ", "a jump to a neighbour", "", "call"},
		{"either", "test rax, rax", "taken out", "jumps on", "if "},
		{"divide", "cmp rcx, -1", "cmp rcx, 0", "divides by a number that may be -1", "/"},
		{"divide", "cqo", "taken out", "the upper half of what idiv divides is not the sign of the lower one", "(%a / %b)"},
		{"divide", "idiv rcx", "div rcx", "the upper half of what div divides is not zero", "(%a / %b)"},
		{"divide", "idiv rcx", "idiv rax", "and the lowered form does not", "(%a / %b)"},
		{"divide", "je ", "the opposite condition", "divides by a number that may be -1", "(%a / %b)"},
		{"unsigned", "xor rdx, rdx", "taken out", "the upper half of what div divides is not zero", "(%a / %b)"},
		{"unsigned", "div rcx", "idiv rcx", "the upper half of what idiv divides", "(%a / %b)"},
		{"shifts", "cmp rcx, rdx", "cmp rdx, rcx", "writes", ">>?"},
		{"shifts", "sbb rdx, rdx", "taken out", "writes", "<<?"},
		{"floats", "seta al", "setne al", "writes", "convert(float64, %z)"},
		{"floats", "mulsd xmm0, xmm1", "addsd xmm0, xmm1", "fadd64", "(%x * %y)"},
		{"floats", "setp cl", "setnp cl", "writes", "(%x != %y)"},
		{"convert", "js ", "a jump to a neighbour", "writes", "convert(float32, %n)"},
		{"convert", "jp ", "the opposite condition", "writes", "saturate("},
		{"convert", "jae ", "a jump to a neighbour", "come together in another order", "saturate("},
		{"SwapUint32", "xchg dword [r8], ecx", "taken out", "", "atomic"},
		{"SwapUint32", "xchg dword [r8], ecx", "another size", "", "atomic"},
		{"CompareAndSwapUint32", "sete al", "setne al", "writes", "atomic"},
		{"AddInt64", "add rax, rcx", "taken out", "writes", "atomic"},
		{"AndUint32", "jne ", "the opposite condition", "tries an atomic operation again on another condition", "atomic"},
		{"AndUint32", "jne ", "a jump to a neighbour", "tries an atomic operation again in another way", "atomic"},
	})
}

// TestDivisions works out every division and every shift of the lowered form,
// and compares it with the same operation on whole numbers, as SPEC §7.1 has it.
func TestDivisions(t *testing.T) {
	types := numberTypes(t)
	rnd := rand.New(rand.NewPCG(30, 6))
	for _, name := range integerTypes() {
		of := types[name]
		width := uint64(8 * of.Size())
		for _, x := range valuesOf(of, rnd) {
			for _, y := range valuesOf(of, rnd) {
				if y == 0 {
					continue
				}
				q, r := new(big.Int).QuoRem(whole64(of, x), whole64(of, y), new(big.Int))
				for word, want := range map[string]*big.Int{"/": q, "%": r} {
					e := &lowered.Expr{Op: lowered.Binary, Word: word, Type: of, X: &lowered.Expr{Type: of}, Y: &lowered.Expr{Type: of}}
					if got := try(func(m *meaning, a, b *x86.Term) *x86.Term { return m.binary(e, a, b) }, x, y); got != wrap(of, want) {
						t.Fatalf("%s: %#x %s %#x is %#x, want %#x", name, x, word, y, got, wrap(of, want))
					}
				}
			}
			for _, n := range valuesOf(types["uint64"], rnd) {
				count := uint(min(n, 100))
				for word, want := range map[string]*big.Int{
					"<<?": new(big.Int).Lsh(whole64(of, x), count),
					">>?": new(big.Int).Rsh(whole64(of, x), count),
				} {
					for _, word := range []string{word, word[:2]} {
						if len(word) == 2 && n >= width {
							continue
						}
						e := &lowered.Expr{Op: lowered.Binary, Word: word, Type: of, X: &lowered.Expr{Type: of}, Y: &lowered.Expr{Type: types["uint64"]}}
						if got := try(func(m *meaning, a, b *x86.Term) *x86.Term { return m.binary(e, a, b) }, x, n); got != wrap(of, want) {
							t.Fatalf("%s: %#x %s %d is %#x, want %#x", name, x, word, n, got, wrap(of, want))
						}
					}
				}
			}
		}
	}
	for _, x := range valuesOf(types["uint64"], rnd) {
		n := new(big.Int).SetUint64(x)
		zeros := uint64(64)
		if x != 0 {
			zeros = uint64(n.TrailingZeroBits())
		}
		for word, want := range map[string]uint64{"bitlen": uint64(n.BitLen()), "trailingzeros": zeros} {
			if got := try(func(m *meaning, a, _ *x86.Term) *x86.Term { return m.onOne(types["uint64"], word, a) }, x, 0); got != want {
				t.Errorf("%s(%#x) is %d, want %d", word, x, got, want)
			}
		}
	}
}

// nearest is the whole number as the nearest float of so many bits, the even one
// of two, worked out by the package big and not by a conversion.
func nearest(n *big.Int, prec uint) *big.Float {
	return new(big.Float).SetPrec(prec).SetMode(big.ToNearestEven).SetInt(n)
}

// TestConversions compares the conversions between integers and floats with the
// package math/big.
func TestConversions(t *testing.T) {
	types := numberTypes(t)
	rnd := rand.New(rand.NewPCG(30, 7))
	floats := []float64{0, math.Copysign(0, -1), 0.5, -0.5, 1.5, -1.5, 126.9, 127, 127.5, 128, -128, -128.5, -129, 255, 255.5, 256, 32767, 32768, 65535.5, 65536,
		1<<31 - 1, 1<<31 - 0.5, 1 << 31, -(1 << 31), -(1 << 31) - 1, 1<<32 - 1, 1<<32 - 0.5, 1 << 32, 1<<53 + 2, 9223372036854774784, 1 << 63, -(1 << 63), 1.5 * (1 << 63),
		18446744073709549568, 1 << 64, 1e300, -1e300, math.Inf(1), math.Inf(-1), math.NaN(), math.SmallestNonzeroFloat64}
	for range 300 {
		floats = append(floats, (rnd.Float64()-0.5)*math.Ldexp(1, rnd.IntN(70)))
	}
	for _, name := range integerTypes() {
		of := types[name]
		for _, x := range append(valuesOf(of, rnd), wrap(of, new(big.Int).SetUint64(1<<63+1)), wrap(of, new(big.Int).SetUint64(1<<63+1025)), wrap(of, new(big.Int).SetUint64(1<<63+(1<<39)+1))) {
			d, _ := nearest(whole64(of, x), 53).Float64()
			f, _ := nearest(whole64(of, x), 24).Float32()
			if got := try(func(m *meaning, a, _ *x86.Term) *x86.Term { return m.convert(types["float64"], of, a) }, x, 0); got != math.Float64bits(d) {
				t.Errorf("%s %#x as a float64 is %v, want %v", name, x, math.Float64frombits(got), d)
			}
			if got := try(func(m *meaning, a, _ *x86.Term) *x86.Term { return m.convert(types["float32"], of, a) }, x, 0); got != uint64(math.Float32bits(f)) {
				t.Errorf("%s %#x as a float32 is %v, want %v", name, x, math.Float32frombits(uint32(got)), f)
			}
		}
		bits := uint(8 * of.Size())
		least, most := big.NewInt(0), new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), bits), big.NewInt(1))
		if of.Signed() {
			most.Rsh(most, 1)
			least.Not(most)
		}
		for _, f := range floats {
			var want *big.Int
			fits := false
			switch {
			case f != f:
				want = big.NewInt(0)
			case math.IsInf(f, 1):
				want = most
			case math.IsInf(f, -1):
				want = least
			default:
				want, _ = big.NewFloat(f).Int(nil)
				fits = want.Cmp(least) >= 0 && want.Cmp(most) <= 0
				if want.Cmp(least) < 0 {
					want = least
				} else if want.Cmp(most) > 0 {
					want = most
				}
			}
			if got := try(func(m *meaning, a, _ *x86.Term) *x86.Term { return m.saturate(of, types["float64"], a) }, math.Float64bits(f), 0); got != wrap(of, want) {
				t.Errorf("saturate(%s, %v) is %#x, want %#x", name, f, got, wrap(of, want))
			}
			if !fits {
				continue
			}
			if got := try(func(m *meaning, a, _ *x86.Term) *x86.Term { return m.convert(of, types["float64"], a) }, math.Float64bits(f), 0); got != wrap(of, want) {
				t.Errorf("convert(%s, %v) is %#x, want %#x", name, f, got, wrap(of, want))
			}
		}
	}
}

// TestFloats compares the comparisons of floats with those of Go.
func TestFloats(t *testing.T) {
	types := numberTypes(t)
	values := []float64{0, math.Copysign(0, -1), 1, -1, 1.5, math.Inf(1), math.Inf(-1), math.NaN(), math.MaxFloat32}
	for _, name := range []string{"float32", "float64"} {
		of := types[name]
		bits := func(f float64) uint64 {
			if name == "float32" {
				return uint64(math.Float32bits(float32(f)))
			}
			return math.Float64bits(f)
		}
		for _, x := range values {
			for _, y := range values {
				for word, want := range map[string]bool{"==": x == y, "!=": x != y, "<": x < y, "<=": x <= y, ">": x > y, ">=": x >= y} {
					e := &lowered.Expr{Op: lowered.Binary, Word: word, Type: types["bool"], X: &lowered.Expr{Type: of}, Y: &lowered.Expr{Type: of}}
					if got := try(func(m *meaning, a, b *x86.Term) *x86.Term { return m.binary(e, a, b) }, bits(x), bits(y)); got != 0 != want {
						t.Errorf("%s: %v %s %v is %d", name, x, word, y, got)
					}
				}
			}
			if got := try(func(m *meaning, a, _ *x86.Term) *x86.Term { return m.onOne(of, "neg", a) }, bits(x), 0); x == x && got != bits(-x) {
				t.Errorf("neg(%v) of %s is %#x", x, name, got)
			}
		}
	}
}
