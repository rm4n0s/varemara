package cgen_test

import (
	"fmt"
	"math"
	"math/bits"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/cgen"
	"github.com/rm4n0s/varemara/internal/hosttest"
	"github.com/rm4n0s/varemara/internal/testutil"
)

// TestStrictHelpers runs every helper function of strict C (SPEC §22.11, SC-2)
// with every pair of numbers of 8 bits, with the limits of the wider types and
// with counts around the width, and compares it with Go's arithmetic, which
// wraps around as Varemara's does (SPEC §7.1). It is built without -fwrapv, by
// gcc and by clang, plain, with the sanitizers and with the optimizer.
// covers: VR-2075 VR-2093
func TestStrictHelpers(t *testing.T) {
	ccs := needCCs(t)
	text := cgen.StrictHelpers(cgen.StrictHelperNames()...)
	tokens, err := testutil.TokenizeC("helpers.c", []byte(text))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range append(testutil.CheckArithmetic(tokens), testutil.CheckConversions(tokens)...) {
		t.Errorf("line %d: %s", f.Line, f.Text)
	}
	dir := t.TempDir()
	src := filepath.Join(dir, "helpers.c")
	if err := os.WriteFile(src, []byte("#include <stdbool.h>\n#include <stddef.h>\n#include <stdint.h>\n#include <stdio.h>\n"+text+strictDriver), 0o644); err != nil {
		t.Fatal(err)
	}
	want := strictWant()
	for _, cc := range ccs {
		for _, mode := range modes {
			t.Run(cc+"-"+mode.name, func(t *testing.T) {
				t.Parallel()
				program := filepath.Join(dir, cc+"-"+mode.name)
				args := append(append(cgen.Flags(true), mode.flags...), "-o", program, src)
				if out, err := exec.Command(cc, args...).CombinedOutput(); err != nil {
					t.Fatalf("%v\n%s", err, out)
				}
				out, err := hosttest.Timed(t, 60, program).CombinedOutput()
				if err != nil {
					t.Fatalf("%v\n%.2000s", err, out)
				}
				got, wanted := strings.Split(string(out), "\n"), strings.Split(want, "\n")
				if len(got) != len(wanted) {
					t.Fatalf("%d lines, want %d", len(got), len(wanted))
				}
				wrong := 0
				for i := range got {
					if got[i] != wanted[i] && wrong < 10 {
						t.Errorf("line %d: %s, want %s", i+1, got[i], wanted[i])
						wrong++
					}
				}
			})
		}
	}
}

// TestStrictHelpersNeeded: a file has the helper functions that it calls and
// the ones that those call, and no other: clang warns about a function that is
// not used.
// covers: VR-2082 VR-2093
func TestStrictHelpersNeeded(t *testing.T) {
	tests := []struct {
		names []string
		want  []string
	}{
		{nil, nil},
		{[]string{"vr_shr_u8"}, []string{"vr_shr_u8"}},
		{[]string{"vr_zeros_u64"}, []string{"vr_bitlen_u64", "vr_zeros_u64"}},
		{[]string{"vr_add_s32"}, []string{"vr_s32", "vr_add_s32"}},
		{[]string{"vr_div_s16", "vr_s8"}, []string{"vr_s8", "vr_s16", "vr_neg_s16", "vr_div_s16"}},
	}
	for _, tt := range tests {
		var got []string
		for _, line := range strings.Split(cgen.StrictHelpers(tt.names...), "\n") {
			if head, _, ok := strings.Cut(line, "("); ok && strings.HasPrefix(line, "static inline ") {
				got = append(got, head[strings.LastIndex(head, " ")+1:])
			}
		}
		if strings.Join(got, " ") != strings.Join(tt.want, " ") {
			t.Errorf("StrictHelpers(%v) has %v, want %v", tt.names, got, tt.want)
		}
	}
}

// strictDriver calls every helper function and prints what it returns: for the
// numbers of 8 bits a sum of all results for each x, for the others each
// result; and for the root and the operations on bits the results for the bits of
// some numbers and of many that come out of a calculation.
const strictDriver = `
static void bits(uint64_t x, uint64_t y) {
    union { double f; uint64_t u; } v = {0}, r = {0};
    v.u = x;
    r.f = vr_sqrt(v.f);
    printf("%llu %llu %llu ", (unsigned long long)vr_mulhigh_u64(x, y), (unsigned long long)vr_bitlen_u64(x >> (y & 63)), (unsigned long long)vr_zeros_u64(x << (y & 63)));
    if (r.f != r.f) { printf("nan\n"); } else { printf("%llx\n", (unsigned long long)r.u); }
}
static const int16_t v16[] = {INT16_MIN, INT16_MIN + 1, -256, -2, -1, 0, 1, 2, 181, 255, INT16_MAX - 1, INT16_MAX};
static const int32_t v32[] = {INT32_MIN, INT32_MIN + 1, -65536, -2, -1, 0, 1, 2, 46341, 65535, INT32_MAX - 1, INT32_MAX};
static const int64_t v64[] = {INT64_MIN, INT64_MIN + 1, INT32_MIN, -2, -1, 0, 1, 2, INT64_C(3037000500), UINT32_MAX, INT64_MAX - 1, INT64_MAX};
static const uint64_t counts[] = {0, 1, 6, 7, 8, 9, 15, 16, 17, 31, 32, 33, 63, 64, 65, UINT64_C(256), UINT64_C(4294967296), UINT64_MAX};
static const double floats[] = {0.0, -0.0, 0.9, -0.9, 1.5, -1.5, 127.0, 127.9, 128.0, -128.0, -128.9, -129.0, 255.0, 255.9, 256.0,
    32767.5, 32768.0, -32768.5, -32769.0, 65535.5, 65536.0, 2147483647.5, 2147483648.0, -2147483648.5, -2147483649.0, 4294967295.5, 4294967296.0,
    0x1.fffffffffffffp+62, 0x1p+63, -0x1p+63, -0x1.0000000000001p+63, 0x1.fffffffffffffp+63, 0x1p+64, 1e300, -1e300, 1.0 / 0.0, -1.0 / 0.0, 0.0 / 0.0};
#define N(a) (sizeof(a) / sizeof((a)[0]))
#define P(x) printf("%lld\n", (long long)(x))
#define U(x) printf("%llu\n", (unsigned long long)(x))
#define WIDE(n, v) \
    for (size_t i = 0; i < N(v); i++) { \
        const int##n##_t x = v[i]; \
        P(vr_s##n((uint##n##_t)x)); P(vr_neg_s##n(x)); \
        for (size_t j = 0; j < N(v); j++) { \
            const int##n##_t y = v[j]; \
            P(vr_add_s##n(x, y)); P(vr_sub_s##n(x, y)); P(vr_mul_s##n(x, y)); \
            if (y != 0) { P(vr_div_s##n(x, y)); P(vr_rem_s##n(x, y)); } \
        } \
        for (size_t j = 0; j < N(counts); j++) { \
            P(vr_shl_s##n(x, counts[j])); P(vr_shr_s##n(x, counts[j])); \
            U(vr_shl_u##n((uint##n##_t)x, counts[j])); U(vr_shr_u##n((uint##n##_t)x, counts[j])); \
        } \
    }
int main(void) {
    for (int a = -128; a < 128; a++) {
        const int8_t x = (int8_t)a;
        P(vr_s8((uint8_t)x)); P(vr_neg_s8(x));
        for (int b = -128; b < 128; b++) {
            const int8_t y = (int8_t)b;
            printf("%d %d %d", vr_add_s8(x, y), vr_sub_s8(x, y), vr_mul_s8(x, y));
            if (y != 0) { printf(" %d %d", vr_div_s8(x, y), vr_rem_s8(x, y)); }
            printf("\n");
        }
        for (size_t j = 0; j < N(counts); j++) {
            printf("%d %d %d %d\n", vr_shl_s8(x, counts[j]), vr_shr_s8(x, counts[j]), vr_shl_u8((uint8_t)x, counts[j]), vr_shr_u8((uint8_t)x, counts[j]));
        }
    }
    WIDE(16, v16) WIDE(32, v32) WIDE(64, v64)
    for (size_t i = 0; i < N(v16); i++) { U(vr_u32_s16(v16[i])); P(vr_turned_s32(v32[i])); P(vr_turned_s64(v64[i])); }
    for (size_t i = 0; i < N(floats); i++) {
        const double x = floats[i];
        P(vr_float_to_s8(x)); P(vr_float_to_s16(x)); P(vr_float_to_s32(x)); P(vr_float_to_s64(x));
        U(vr_float_to_u8(x)); U(vr_float_to_u16(x)); U(vr_float_to_u32(x)); U(vr_float_to_u64(x));
    }
    /* 0, 1, all ones; the least and greatest floats, the normal and the others, 1, 2, 4 and the ones beside, infinity, -0, -1 */
    static const uint64_t edges[] = {0, 1, 2, 3, UINT64_MAX, UINT64_C(0xfffffffffffff), UINT64_C(0x10000000000000), UINT64_C(0x10000000000001), UINT64_C(0x7fefffffffffffff),
        UINT64_C(0x3ff0000000000000), UINT64_C(0x3fefffffffffffff), UINT64_C(0x3ff0000000000001), UINT64_C(0x4000000000000000), UINT64_C(0x4010000000000000), UINT64_C(0x400fffffffffffff),
        UINT64_C(0x7ff0000000000000), UINT64_C(0x8000000000000000), UINT64_C(0xbff0000000000000), UINT64_C(0xfff0000000000000), UINT64_C(0xffffffff), UINT64_C(0x100000000)};
    for (size_t i = 0; i < N(edges); i++) {
        for (size_t j = 0; j < N(edges); j++) { bits(edges[i], edges[j]); }
    }
    uint64_t x = 1;
    for (int i = 0; i < 40000; i++) {
        x = x * UINT64_C(6364136223846793005) + UINT64_C(1442695040888963407);
        bits(x, x * x);
    }
    return 0;
}
`

// strictCounts are the counts of strictDriver.
var strictCounts = []uint64{0, 1, 6, 7, 8, 9, 15, 16, 17, 31, 32, 33, 63, 64, 65, 256, 1 << 32, math.MaxUint64}

// wide writes what the macro WIDE prints for the numbers v of one type, whose
// unsigned one is U.
func wide[S int16 | int32 | int64, U uint16 | uint32 | uint64](b *strings.Builder, v []S) {
	p := func(x S) { fmt.Fprintln(b, x) }
	for _, x := range v {
		p(x)
		p(-x)
		for _, y := range v {
			p(x + y)
			p(x - y)
			p(x * y)
			if y != 0 {
				p(x / y)
				p(x % y)
			}
		}
		for _, n := range strictCounts {
			p(x << n)
			p(x >> n)
			fmt.Fprintln(b, U(x)<<n)
			fmt.Fprintln(b, U(x)>>n)
		}
	}
}

// strictWant is what strictDriver prints, worked out by Go.
func strictWant() string {
	var b strings.Builder
	for a := -128; a < 128; a++ {
		x := int8(a)
		fmt.Fprintf(&b, "%d\n%d\n", x, -x)
		for c := -128; c < 128; c++ {
			y := int8(c)
			fmt.Fprintf(&b, "%d %d %d", x+y, x-y, x*y)
			if y != 0 {
				fmt.Fprintf(&b, " %d %d", x/y, x%y)
			}
			b.WriteByte('\n')
		}
		for _, n := range strictCounts {
			fmt.Fprintf(&b, "%d %d %d %d\n", x<<n, x>>n, uint8(x)<<n, uint8(x)>>n)
		}
	}
	small := []int16{math.MinInt16, math.MinInt16 + 1, -256, -2, -1, 0, 1, 2, 181, 255, math.MaxInt16 - 1, math.MaxInt16}
	wide[int16, uint16](&b, small)
	v32 := []int32{math.MinInt32, math.MinInt32 + 1, -65536, -2, -1, 0, 1, 2, 46341, 65535, math.MaxInt32 - 1, math.MaxInt32}
	wide[int32, uint32](&b, v32)
	v64 := []int64{math.MinInt64, math.MinInt64 + 1, math.MinInt32, -2, -1, 0, 1, 2, 3037000500, math.MaxUint32, math.MaxInt64 - 1, math.MaxInt64}
	wide[int64, uint64](&b, v64)
	for i, x := range small {
		fmt.Fprintln(&b, uint32(x))
		fmt.Fprintln(&b, ^v32[i])
		fmt.Fprintln(&b, ^v64[i])
	}
	for _, x := range []float64{0, 0, 0.9, -0.9, 1.5, -1.5, 127, 127.9, 128, -128, -128.9, -129, 255, 255.9, 256,
		32767.5, 32768, -32768.5, -32769, 65535.5, 65536, 2147483647.5, 2147483648, -2147483648.5, -2147483649, 4294967295.5, 4294967296,
		0x1.fffffffffffffp+62, 0x1p+63, -0x1p+63, -0x1.0000000000001p+63, 0x1.fffffffffffffp+63, 0x1p+64, 1e300, -1e300, math.Inf(1), math.Inf(-1), math.NaN()} {
		for _, bits := range []int{8, 16, 32, 64} {
			fmt.Fprintln(&b, nearest(x, -math.Ldexp(1, bits-1), math.Ldexp(1, bits-1), math.MinInt64>>(64-bits), math.MaxInt64>>(64-bits)))
		}
		for _, bits := range []int{8, 16, 32, 64} {
			switch {
			case !(x > 0):
				fmt.Fprintln(&b, 0)
			case x >= math.Ldexp(1, bits):
				fmt.Fprintln(&b, uint64(math.MaxUint64)>>(64-bits))
			default:
				fmt.Fprintln(&b, uint64(x))
			}
		}
	}
	edges := []uint64{0, 1, 2, 3, math.MaxUint64, 0xfffffffffffff, 0x10000000000000, 0x10000000000001, 0x7fefffffffffffff,
		0x3ff0000000000000, 0x3fefffffffffffff, 0x3ff0000000000001, 0x4000000000000000, 0x4010000000000000, 0x400fffffffffffff,
		0x7ff0000000000000, 0x8000000000000000, 0xbff0000000000000, 0xfff0000000000000, 0xffffffff, 0x100000000}
	for _, x := range edges {
		for _, y := range edges {
			strictBits(&b, x, y)
		}
	}
	x := uint64(1)
	for range 40000 {
		x = x*6364136223846793005 + 1442695040888963407
		strictBits(&b, x, x*x)
	}
	return b.String()
}

// strictBits writes what the function bits of strictDriver prints. Go's root is
// the instruction of the processor.
func strictBits(b *strings.Builder, x, y uint64) {
	high, _ := bits.Mul64(x, y)
	fmt.Fprintf(b, "%d %d %d ", high, bits.Len64(x>>(y&63)), bits.TrailingZeros64(x<<(y&63)))
	if r := math.Sqrt(math.Float64frombits(x)); r != r {
		b.WriteString("nan\n")
	} else {
		fmt.Fprintf(b, "%x\n", math.Float64bits(r))
	}
}

// nearest is x as an integer from smallest to largest, which as floats are low
// and one below high.
func nearest(x, low, high float64, smallest, largest int64) int64 {
	switch {
	case x != x:
		return 0
	case x <= low:
		return smallest
	case x >= high:
		return largest
	}
	return int64(x)
}

// TestStrictNesting: each side of an operation is written once, however deep
// the operations are nested.
func TestStrictNesting(t *testing.T) {
	const depth = 60
	x := strings.Repeat("(a & ^", depth) + "a" + strings.Repeat(")", depth)
	path := filepath.Join(t.TempDir(), "deep.vare")
	src := "package main\n\nfunc f(a int32, b uint8) (int32, bool) {\n\treturn " + x + ", " + strings.ReplaceAll(x, "a", "b") + " == b\n}\n"
	if err := os.WriteFile(path, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	code := generate(t, path, false, true)
	if n := strings.Count(code, "a & "); n != depth {
		t.Errorf("the C has %d times \"a & \", want %d", n, depth)
	}
}
