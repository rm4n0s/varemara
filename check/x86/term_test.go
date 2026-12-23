package x86

import (
	"math"
	"testing"
)

// TestText makes each kind of term, and compares its text and how many of its bits
// can be other than 0 with what a person wrote down. The text has every part of a
// term but the name of its size where all sizes mean the same.
func TestText(t *testing.T) {
	terms := NewTerms()
	x, y, z := terms.Start("x", 64), terms.Start("y", 64), terms.Start("z", 64)
	b, c := terms.Start("b", 1), terms.Start("c", 1)
	w, h := terms.Start("w", 32), terms.Start("h", 16)
	two, nine, fifteen := terms.Start("two", 2), terms.Start("nine", 9), terms.Start("fifteen", 15)
	n := terms.Num
	const all = math.MaxUint64
	for _, k := range []struct {
		term *Term
		text string
		bits uint8
	}{
		{n(0), "0", 0},
		{n(1), "1", 1},
		{n(65535), "65535", 16},
		{n(65536), "0x10000", 17},
		{n(1 << 63), "0x8000000000000000", 64},
		{n(1<<63 + 1), "-9223372036854775807", 64},
		{n(all), "-1", 64},
		{terms.Undefined(), "undefined", 64},

		{terms.Load(0, x, 1), "mem8[x]", 8},
		{terms.Load(3, terms.Add(x, n(8)), 2), "mem16[(x + 8)]", 16},
		{terms.Load(0, x, 4), "mem32[x]", 32},
		{terms.Load(0, x, 8), "mem64[x]", 64},

		{terms.Add(x, y), "(x + y)", 64},
		{terms.Add(x, n(0)), "x", 64},
		{terms.Add(n(0), x), "x", 64},
		{terms.Add(n(5), x), "(x + 5)", 64},
		{terms.Add(n(5), n(7)), "12", 4},
		{terms.Add(terms.Add(x, n(5)), n(7)), "(x + 12)", 64},
		{terms.Add(terms.Add(x, n(5)), n(all-4)), "x", 64},
		{terms.Add(terms.Add(x, n(5)), y), "((x + y) + 5)", 64},
		{terms.Add(x, terms.Add(y, n(5))), "((x + y) + 5)", 64},
		{terms.Add(terms.Add(x, n(5)), terms.Add(y, n(7))), "((x + y) + 12)", 64},
		{terms.Add(terms.Add(x, y), z), "((x + y) + z)", 64},
		{terms.Add(terms.Add(x, y), n(5)), "((x + y) + 5)", 64},
		{terms.Add(z, terms.Add(x, y)), "(z + (x + y))", 64},
		{terms.Add(z, terms.Sub(x, y)), "(z + (x - y))", 64},

		{terms.Sub(x, y), "(x - y)", 64},
		{terms.Sub(x, x), "0", 0},
		{terms.Sub(x, n(5)), "(x + -5)", 64},
		{terms.Sub(n(5), x), "(5 - x)", 64},
		{terms.Sub(n(0), x), "neg(x)", 64},
		{terms.Sub(n(12), n(5)), "7", 3},
		{terms.Neg(x), "neg(x)", 64},
		{terms.Neg(n(5)), "-5", 64},
		{terms.Mul(x, y), "(x * y)", 64},
		{terms.Mul(x, n(3)), "(x * 3)", 64},
		{terms.Mul(n(3), x), "(3 * x)", 64},
		{terms.Mul(n(3), n(7)), "21", 5},
		{terms.MulHigh(x, y), "mulhigh(x, y)", 64},
		{terms.MulHigh(x, n(3)), "mulhigh(x, 3)", 64},
		{terms.MulHigh(n(1<<63), n(6)), "3", 2},
		{terms.Not(x), "not(x)", 64},
		{terms.Not(n(1)), "-2", 64},

		{terms.And(x, y), "(x & y)", 64},
		{terms.And(x, x), "x", 64},
		{terms.And(x, n(all)), "x", 64},
		{terms.And(x, n(0)), "0", 0},
		{terms.And(n(12), n(10)), "8", 4},
		{terms.And(x, n(1<<40)), "(x & 0x10000000000)", 41},
		{terms.And(x, n(1<<31)), "(low32(x) & 0x80000000)", 32},
		{terms.And(x, n(1<<32)), "(x & 0x100000000)", 33},
		{terms.And(x, n(1<<15)), "(low16(x) & 32768)", 16},
		{terms.And(x, n(1<<16)), "(low32(x) & 0x10000)", 17},
		{terms.And(x, n(255)), "(low8(x) & 255)", 8},
		{terms.And(x, n(256)), "(low16(x) & 256)", 9},
		{terms.And(b, x), "(b & low8(x))", 1},
		{terms.And(h, x), "(h & low16(x))", 16},
		{terms.And(w, x), "(w & low32(x))", 32},
		{terms.And(w, h), "(low16(w) & h)", 16},
		{terms.And(x, terms.Neg(b)), "(b ? x : 0)", 64},
		{terms.And(x, terms.Neg(h)), "(x & neg(h))", 64},
		{terms.And(x, terms.Neg(two)), "(x & neg(two))", 64},
		{terms.And(nine, b), "(low8(nine) & b)", 1},
		{terms.And(b, nine), "(b & low8(nine))", 1},
		{terms.And(nine, x), "(nine & low16(x))", 9},
		{terms.And(x, terms.Not(b)), "(x & not(b))", 64},
		{terms.Or(x, y), "(x | y)", 64},
		{terms.Or(x, x), "x", 64},
		{terms.Or(b, h), "(b | h)", 16},
		{terms.Or(n(12), n(10)), "14", 4},
		{terms.Or(x, n(1)), "(x | 1)", 64},
		{terms.Xor(x, y), "(x ^ y)", 64},
		{terms.Xor(x, x), "0", 0},
		{terms.Xor(b, h), "(b ^ h)", 16},
		{terms.Xor(n(12), n(10)), "6", 3},
		{terms.Xor(x, n(1)), "(x ^ 1)", 64},

		{terms.Shift(ShiftLeft, x, y), "(x << y)", 64},
		{terms.Shift(ShiftRight, x, y), "(x >> y)", 64},
		{terms.Shift(ShiftSign, x, y), "(x >>s y)", 64},
		{terms.Shift(ShiftLeft, n(3), n(4)), "48", 6},
		{terms.Shift(ShiftLeft, n(3), n(68)), "48", 6},
		{terms.Shift(ShiftLeft, n(3), n(1)), "6", 3},
		{terms.Shift(ShiftRight, n(1<<63), n(63)), "1", 1},
		{terms.Shift(ShiftSign, n(1<<63), n(63)), "-1", 64},
		{terms.Shift(ShiftRight, n(1<<63), n(62)), "2", 2},
		{terms.Shift(ShiftSign, n(1<<63), n(62)), "-2", 64},
		{terms.Shift(ShiftLeft, n(3), x), "(3 << x)", 64},
		{terms.Shift(ShiftLeft, x, n(3)), "(x << 3)", 64},

		{terms.Divide(Quotient, x, y), "(x / y)", 64},
		{terms.Divide(Remainder, x, y), "(x % y)", 64},
		{terms.Divide(SignedQuotient, x, y), "(x /s y)", 64},
		{terms.Divide(SignedRemainder, x, y), "(x %s y)", 64},
		{terms.Divide(Quotient, n(6), n(0)), "(6 / 0)", 64},
		{terms.Bit(LowestBit, x), "lowest(x)", 6},
		{terms.Bit(HighestBit, x), "highest(x)", 6},

		{terms.Zero(1, x), "low8(x)", 8},
		{terms.Zero(2, x), "low16(x)", 16},
		{terms.Zero(4, x), "low32(x)", 32},
		{terms.Zero(8, x), "x", 64},
		{terms.Zero(1, h), "low8(h)", 8},
		{terms.Zero(2, h), "h", 16},
		{terms.Zero(1, n(0x1234)), "52", 6},
		{terms.Zero(1, n(0x1ff)), "255", 8},
		{terms.Zero(2, n(0x38000)), "32768", 16},
		{terms.Zero(1, terms.Zero(2, x)), "low8(x)", 8},
		{terms.Zero(2, terms.Zero(1, x)), "low8(x)", 8},
		{terms.Zero(2, terms.Sign(2, x)), "low16(x)", 16},
		{terms.Zero(4, terms.Sign(2, x)), "low32(signed16(x))", 32},
		{terms.Zero(1, terms.Join(1, x, y)), "low8(y)", 8},
		{terms.Zero(1, terms.Join(2, x, y)), "low8(y)", 8},
		{terms.Zero(4, terms.Join(2, x, y)), "low32(join16(x, low16(y)))", 32},
		{terms.Zero(1, terms.And(x, y)), "(low8(x) & low8(y))", 8},
		{terms.Zero(1, terms.Or(x, y)), "(low8(x) | low8(y))", 8},
		{terms.Zero(1, terms.Xor(x, y)), "low8((x ^ y))", 8},
		{terms.Zero(1, terms.Choose(b, x, y)), "(b ? low8(x) : low8(y))", 8},
		{terms.Zero(4, terms.Add(x, y)), "low32((x + y))", 32},

		{terms.Sign(1, x), "signed8(x)", 64},
		{terms.Sign(2, x), "signed16(x)", 64},
		{terms.Sign(4, x), "signed32(x)", 64},
		{terms.Sign(8, x), "x", 64},
		{terms.Sign(2, h), "signed16(h)", 64},
		{terms.Sign(4, h), "h", 16},
		{terms.Sign(2, fifteen), "fifteen", 15},
		{terms.Sign(1, n(127)), "127", 7},
		{terms.Sign(1, n(128)), "-128", 64},
		{terms.Sign(2, n(0x18000)), "-32768", 64},
		{terms.Sign(1, terms.Sign(2, x)), "signed8(x)", 64},
		{terms.Sign(2, terms.Sign(1, x)), "signed16(signed8(x))", 64},
		{terms.Sign(1, terms.Zero(1, x)), "signed8(x)", 64},
		{terms.Sign(2, terms.Join(2, x, y)), "signed16(y)", 64},
		{terms.Sign(4, terms.Join(2, x, y)), "signed32(join16(x, low16(y)))", 64},
		{terms.Sign(1, terms.And(x, y)), "(signed8(x) & signed8(y))", 64},
		{terms.Sign(1, terms.Or(x, y)), "(signed8(x) | signed8(y))", 64},
		{terms.Sign(1, terms.Xor(x, y)), "signed8((x ^ y))", 64},
		{terms.Sign(1, terms.Choose(b, x, y)), "(b ? signed8(x) : signed8(y))", 64},

		{terms.Join(1, x, y), "join8(x, low8(y))", 64},
		{terms.Join(1, terms.Join(1, x, y), z), "join8(x, low8(z))", 64},
		{terms.Join(2, terms.Join(1, x, y), z), "join16(x, low16(z))", 64},
		{terms.Join(1, terms.Join(2, x, y), z), "join8(join16(x, low16(y)), low8(z))", 64},
		{terms.Join(1, n(255), y), "low8(y)", 8},
		{terms.Join(1, n(256), y), "join8(256, low8(y))", 64},
		{terms.Join(4, n(1<<32-1), y), "low32(y)", 32},
		{terms.Join(4, n(1<<32), y), "join32(0x100000000, low32(y))", 64},
		{terms.Join(4, x, w), "join32(x, w)", 64},

		{terms.Choose(b, x, y), "(b ? x : y)", 64},
		{terms.Choose(b, h, c), "(b ? h : c)", 16},
		{terms.Choose(b, c, h), "(b ? c : h)", 16},
		{terms.Choose(b, x, x), "x", 64},
		{terms.Choose(n(1), x, y), "x", 64},
		{terms.Choose(n(0), x, y), "y", 64},
		{terms.Choose(b, terms.Choose(b, x, y), z), "(b ? x : z)", 64},
		{terms.Choose(b, x, terms.Choose(b, y, z)), "(b ? x : z)", 64},
		{terms.Choose(b, terms.Choose(c, x, y), z), "(b ? (c ? x : y) : z)", 64},
		{terms.Choose(b, x, terms.Choose(c, y, z)), "(b ? x : (c ? y : z))", 64},
		{terms.Choose(b, terms.Choose(b, x, y), terms.Choose(b, y, x)), "x", 64},
		{terms.Choose(terms.Compare(Same, x, y), x, z), "((x == y) ? x : z)", 64},
		{terms.Choose(terms.Compare(Below|AboveLess|AboveGreater, x, y), z, x), "((x == y) ? x : z)", 64},
		{terms.Choose(terms.CompareF(8, FloatSame, x, y), x, z), "((x == y) ? x : z)", 64},
		{terms.Choose(terms.CompareF(8, FloatLess|FloatGreater|FloatUnordered, x, y), z, x), "((x == y) ? x : z)", 64},

		{terms.Compare(Same, x, y), "(x == y)", 1},
		{terms.Compare(BelowLess, x, y), "(x below+less y)", 1},
		{terms.Compare(BelowLess, y, x), "(x above+greater y)", 1},
		{terms.Compare(AboveGreater, y, x), "(x below+less y)", 1},
		{terms.Compare(BelowGreater, y, x), "(x above+less y)", 1},
		{terms.Compare(AboveLess, y, x), "(x below+greater y)", 1},
		{terms.Compare(Same|BelowLess|BelowGreater, x, y), "(x ==|below+less|below+greater y)", 1},
		{terms.Compare(Same|Below, y, x), "(x ==|above+less|above+greater y)", 1},
		{terms.Compare(0, x, y), "0", 0},
		{terms.Compare(allWays, x, y), "1", 1},
		{terms.Compare(Same, x, x), "1", 1},
		{terms.Compare(Below, x, x), "0", 0},
		{terms.Compare(Same, n(3), n(3)), "1", 1},
		{terms.Compare(Same, n(3), n(4)), "0", 0},
		{terms.Compare(BelowLess, n(3), n(4)), "1", 1},
		{terms.Compare(BelowGreater, n(3), n(all)), "1", 1},
		{terms.Compare(AboveLess, n(all), n(3)), "1", 1},
		{terms.Compare(AboveGreater, n(4), n(3)), "1", 1},
		{terms.Compare(Same, x, n(3)), "(x == 3)", 1},

		{terms.CompareF(8, FloatLess, x, y), "(x < y)", 1},
		{terms.CompareF(8, FloatLess, y, x), "(x > y)", 1},
		{terms.CompareF(8, FloatGreater, y, x), "(x < y)", 1},
		{terms.CompareF(8, FloatSame|FloatUnordered, y, x), "(x ==|unordered y)", 1},
		{terms.CompareF(4, FloatLess, x, y), "(low32(x) < low32(y))", 1},
		{terms.CompareF(8, 0, x, y), "0", 0},
		{terms.CompareF(8, allFloatWays, x, y), "1", 1},
		{terms.CompareF(8, FloatSame, n(3), n(3)), "(3 == 3)", 1},
		{terms.CompareF(8, FloatSame, n(3), n(4)), "(3 == 4)", 1},
		{terms.CompareF(8, FloatSame|FloatLess, x, x), "(x == x)", 1},
		{terms.CompareF(8, allFloatWays, x, x), "(x ==|unordered x)", 1},

		{terms.Xor(terms.Compare(Same, x, y), n(1)), "(x below+less|below+greater|above+less|above+greater y)", 1},
		{terms.Xor(terms.CompareF(8, FloatSame, x, y), n(1)), "(x <|>|unordered y)", 1},
		{terms.Xor(terms.CompareF(4, FloatSame, w, w), n(1)), "(w unordered w)", 1},
		{terms.Xor(terms.Compare(Same, x, y), n(2)), "((x == y) ^ 2)", 2},
		{terms.Xor(terms.Compare(Same, x, y), b), "((x == y) ^ b)", 1},
		{terms.Or(terms.Compare(Below, x, y), terms.Compare(Same, x, y)), "(x ==|below+less|below+greater y)", 1},
		{terms.And(terms.Compare(Below, x, y), terms.Compare(Less, x, y)), "(x below+less y)", 1},
		{terms.Xor(terms.Compare(Below, x, y), terms.Compare(Less, x, y)), "(x below+greater|above+less y)", 1},
		{terms.Or(terms.CompareF(8, FloatLess, x, y), terms.CompareF(8, FloatSame, x, y)), "(x ==|< y)", 1},
		{terms.Or(terms.CompareF(8, FloatLess, w, h), terms.CompareF(4, FloatSame, w, h)), "((w < h) | (w == h))", 1},
		{terms.Or(terms.Compare(Below, x, y), terms.Compare(Same, x, z)), "((x below+less|below+greater y) | (x == z))", 1},
		{terms.Or(terms.Compare(Below, x, z), terms.Compare(Same, y, z)), "((x below+less|below+greater z) | (y == z))", 1},
		{terms.Or(terms.Compare(Below, x, y), terms.CompareF(8, FloatSame, x, y)), "((x below+less|below+greater y) | (x == y))", 1},
		{terms.Or(terms.Compare(Below, x, y), b), "((x below+less|below+greater y) | b)", 1},

		{terms.Flag(SubSign, x, y), "subsign(x, y)", 1},
		{terms.Flag(SubOver, x, y), "subover(x, y)", 1},
		{terms.Flag(AddOver, x, y), "addover(x, y)", 1},
		{terms.Flag(EvenBits, x, nil), "even(x)", 1},
		{terms.Xor(terms.Flag(SubSign, x, y), terms.Flag(SubOver, x, y)), "(x below+less|above+less y)", 1},
		{terms.Xor(terms.Flag(SubSign, x, y), terms.Flag(SubOver, x, z)), "(subsign(x, y) ^ subover(x, z))", 1},
		{terms.Xor(terms.Flag(SubSign, x, y), terms.Flag(SubOver, z, y)), "(subsign(x, y) ^ subover(z, y))", 1},
		{terms.Xor(terms.Flag(SubSign, x, y), terms.Flag(AddOver, x, y)), "(subsign(x, y) ^ addover(x, y))", 1},

		{terms.Float(AddF, 8, x, y), "fadd64(x, y)", 64},
		{terms.Float(SubF, 8, x, y), "fsub64(x, y)", 64},
		{terms.Float(MulF, 8, x, y), "fmul64(x, y)", 64},
		{terms.Float(DivF, 4, x, y), "fdiv32(low32(x), low32(y))", 32},
		{terms.Float(RootF, 8, x, nil), "fsqrt64(x)", 64},
		{terms.Float(WidenF, 8, x, nil), "widen64(low32(x))", 64},
		{terms.Float(NarrowF, 4, x, nil), "narrow32(x)", 32},
		{terms.Float(FromInt, 4, x, nil), "tofloat32(x)", 32},
		{terms.Float(FromInt, 8, x, nil), "tofloat64(x)", 64},
		{terms.Float(ToInt, 8, x, nil), "toint64(x)", 64},
		{nil, "nothing", 0},
	} {
		if got := terms.Text(k.term); got != k.text {
			t.Errorf("the text is %s, want %s", got, k.text)
			continue
		}
		if k.term != nil && k.term.Bits != k.bits {
			t.Errorf("%s has %d bits, want %d", k.text, k.term.Bits, k.bits)
		}
	}
	deep := x
	for range 10 {
		deep = terms.Not(deep)
	}
	if got := terms.Text(deep); got != "not(not(not(not(not(not(not(not(...))))))))" {
		t.Errorf("a deep term is %s", got)
	}
}

// TestSplit takes the number off a sum.
func TestSplit(t *testing.T) {
	terms := NewTerms()
	x, y := terms.Start("x", 64), terms.Start("y", 64)
	for _, c := range []struct {
		term, base *Term
		offset     int64
	}{
		{x, x, 0},
		{terms.Add(x, terms.Num(24)), x, 24},
		{terms.Sub(x, terms.Num(24)), x, -24},
		{terms.Num(24), nil, 24},
		{terms.Add(x, y), terms.Add(x, y), 0},
		{terms.Mul(x, terms.Num(24)), terms.Mul(x, terms.Num(24)), 0},
	} {
		if base, offset := terms.Split(c.term); base != c.base || offset != c.offset {
			t.Errorf("%s is %s and %d", terms.Text(c.term), terms.Text(base), offset)
		}
	}
}

// TestReset uses the terms anew: what was made before is forgotten, with its names.
func TestReset(t *testing.T) {
	terms := NewTerms()
	x := terms.Start("x", 64)
	sum := terms.Add(x, terms.Num(1))
	if terms.Add(x, terms.Num(1)) != sum {
		t.Error("one sum is two terms")
	}
	terms.Reset()
	y := terms.Start("y", 8)
	if y == x || y.Num != 0 || y.id != 1 || terms.Text(y) != "y" || len(terms.have) != 1 {
		t.Errorf("behind Reset, the first term is %+v with the text %s, and there are %d", y, terms.Text(y), len(terms.have))
	}
}

// TestValue works out terms with numbers from outside, one operation at a time, and
// asks for each value once.
func TestValue(t *testing.T) {
	f64 := math.Float64bits
	f32 := func(f float32) uint64 { return uint64(math.Float32bits(f)) }
	nan := f64(math.NaN())
	const all = math.MaxUint64
	for _, c := range []struct {
		op         TermOp
		size       int
		ways       uint64
		a, b, want uint64
	}{
		{Sum, 0, 0, 5, all, 4},
		{Difference, 0, 0, 4, 5, all},
		{Product, 0, 0, 3, 7, 21},
		{HighProduct, 0, 0, 1 << 63, 6, 3},
		{Conjunction, 0, 0, 12, 10, 8},
		{Disjunction, 0, 0, 12, 10, 14},
		{Exclusive, 0, 0, 12, 10, 6},
		{Complement, 0, 0, 1, 0, all - 1},
		{Negative, 0, 0, 5, 0, all - 4},
		{ShiftLeft, 0, 0, 3, 68, 48},
		{ShiftRight, 0, 0, 1 << 63, 126, 2},
		{ShiftSign, 0, 0, 1 << 63, 126, all - 1},
		{Quotient, 0, 0, all, 10, all / 10},
		{Quotient, 0, 0, 7, 0, 0},
		{Remainder, 0, 0, all, 10, 5},
		{SignedQuotient, 0, 0, all - 20, 10, all - 1}, // -21 / 10
		{SignedRemainder, 0, 0, all - 20, 10, all},    // -21 % 10
		{LowestBit, 0, 0, 0x50, 0, 4},
		{LowestBit, 0, 0, 0x60, 0, 5},
		{HighestBit, 0, 0, 0x50, 0, 6},
		{HighestBit, 0, 0, 0x30, 0, 5},
		{Zeros, 1, 0, 0x1234, 0, 0x34},
		{Zeros, 4, 0, all, 0, 0xffffffff},
		{Zeros, 8, 0, all, 0, all},
		{Signs, 1, 0, 0x1280, 0, all - 127},
		{Signs, 2, 0, 0x7fff, 0, 0x7fff},
		{Joined, 2, 0, 0x12345678, 0x9abcdef0, 0x1234def0},
		{Compared, 0, Same, 3, 3, 1},
		{Compared, 0, Below | AboveLess | AboveGreater, 3, 3, 0},
		{Compared, 0, BelowLess, 3, 4, 1},
		{Compared, 0, BelowGreater, 3, all, 1},
		{Compared, 0, AboveLess, all, 3, 1},
		{Compared, 0, AboveGreater, 4, 3, 1},
		{SubSign, 0, 0, 3, 4, 1},
		{SubSign, 0, 0, 4, 3, 0},
		{SubOver, 0, 0, 1 << 63, 1, 1},
		{SubOver, 0, 0, 1<<63 - 1, all, 1},
		{SubOver, 0, 0, 1, 1 << 62, 0},
		{SubOver, 0, 0, 1<<63 + 5, all, 0},
		{SubOver, 0, 0, 3, 5, 0},
		{AddOver, 0, 0, 1<<63 - 1, 1, 1},
		{AddOver, 0, 0, 1 << 63, all, 1},
		{AddOver, 0, 0, all, 1, 0},
		{AddOver, 0, 0, 1, all - 5, 0},
		{EvenBits, 0, 0, 0x103, 0, 1},
		{EvenBits, 0, 0, 0x101, 0, 0},
		{AddF, 8, 0, f64(1.5), f64(2.25), f64(3.75)},
		{SubF, 8, 0, f64(1.5), f64(2.25), f64(-0.75)},
		{MulF, 8, 0, f64(1.5), f64(2.25), f64(3.375)},
		{DivF, 8, 0, f64(1.5), f64(4), f64(0.375)},
		{RootF, 8, 0, f64(2.25), 0, f64(1.5)},
		{AddF, 4, 0, f32(1.5), f32(2.25), f32(3.75)},
		{SubF, 4, 0, f32(1.5), f32(2.25), f32(-0.75)},
		{MulF, 4, 0, f32(1.5), f32(2.25), f32(3.375)},
		{DivF, 4, 0, f32(1.5), f32(4), f32(0.375)},
		{WidenF, 8, 0, f32(1.5), 0, f64(1.5)},
		{NarrowF, 4, 0, f64(1.5), 0, f32(1.5)},
		{FromInt, 4, 0, all, 0, f32(-1)},
		{FromInt, 8, 0, all, 0, f64(-1)},
		{ToInt, 8, 0, f64(-2.5), 0, all - 1},
		{ToInt, 8, 0, f64(-1 << 63), 0, 1 << 63},
		{ToInt, 8, 0, f64(1 << 63), 0, 1 << 63},
		{ToInt, 8, 0, f64(-1 << 64), 0, 1 << 63},
		{ToInt, 8, 0, f64(1 << 62), 0, 1 << 62},
		{ToInt, 8, 0, nan, 0, 1 << 63},
		{ComparedF, 8, FloatSame, f64(1), f64(1), 1},
		{ComparedF, 8, FloatLess, f64(1), f64(2), 1},
		{ComparedF, 8, FloatGreater, f64(2), f64(1), 1},
		{ComparedF, 8, FloatUnordered, nan, nan, 1},
		{ComparedF, 8, FloatSame | FloatLess | FloatGreater, nan, f64(1), 0},
		{ComparedF, 8, FloatSame, f64(math.Copysign(0, -1)), 0, 1},
		{ComparedF, 4, FloatLess, f32(1), f32(2), 1},
		{ComparedF, 4, FloatGreater, f32(1), f32(2), 0},
		{ComparedF, 4, FloatSame, f32(2), f32(2), 1},
	} {
		x := &Term{Op: c.op, Size: uint8(c.size), Num: c.ways, X: &Term{Op: Start}, Y: &Term{Op: Undefined}}
		asked := 0
		got := Value(x, func(leaf *Term, _ uint64) uint64 {
			asked++
			if leaf.Op == Start {
				return c.a
			}
			return c.b
		})
		if got != c.want {
			t.Errorf("the operation %d of %d bytes with %#x on %#x and %#x is %#x, want %#x", c.op, c.size, c.ways, c.a, c.b, got, c.want)
		}
		if asked != 2 {
			t.Errorf("the operation %d asks for %d values", c.op, asked)
		}
	}

	terms := NewTerms()
	p, q, b := terms.Start("p", 64), terms.Start("q", 64), terms.Start("b", 1)
	load := terms.Load(0, terms.Add(p, terms.Num(8)), 8)
	x := terms.Choose(b, terms.Add(load, load), terms.Mul(q, q))
	for _, c := range []struct {
		b, want uint64
		asked   string
	}{{1, 216, "b p 108 "}, {0, 49, "b q "}, {2, 216, "b p 108 "}} {
		asked := ""
		got := Value(x, func(leaf *Term, addr uint64) uint64 {
			switch leaf {
			case b:
				asked += "b "
				return c.b
			case p:
				asked += "p "
				return 100
			case q:
				asked += "q "
				return 7
			}
			if leaf != load || addr != 108 {
				t.Errorf("asks for %s at %d", terms.Text(leaf), addr)
			}
			asked += "108 "
			return addr
		})
		if got != c.want || asked != c.asked {
			t.Errorf("with b = %d the value is %d, and asks for %s", c.b, got, asked)
		}
	}
}
