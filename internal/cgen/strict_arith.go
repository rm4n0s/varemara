package cgen

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/rm4n0s/varemara/internal/lower"
)

// The arithmetic of strict C (SPEC §22.11, SC-2 and SC-7). The file is built
// without -fwrapv, so nothing here may leave the range of a signed type of C:
//
//   - Arithmetic on signed numbers is a call of a helper function, which works
//     with the unsigned type of the same width, or of 32 bits when that is
//     wider, and hands the result to vr_s8 to vr_s64: the signed number with
//     the same bits, by a way that C11 defines for every value. (A cast is not
//     one: C11, 6.3.1.3, leaves the result to the compiler when the number does
//     not fit.)
//   - C widens a number below 32 bits to an int before any operation, also one
//     without a sign: the product of two uint16 and a shift of one can leave the
//     range of an int. So their arithmetic is written with uint32_t.
//   - A constant has the type of its use, and each side of an operation the
//     same type.
//
// The helper functions are written out one by one, and a file has the ones that
// it calls (strictHelpers).

// intName returns the C name of the integer type of the given width.
func intName(signed bool, bits int) string {
	if signed {
		return "int" + strconv.Itoa(bits) + "_t"
	}
	return "uint" + strconv.Itoa(bits) + "_t"
}

// workName returns the C name of the type without a sign that the arithmetic
// on numbers of the given width is done in.
func workName(bits int) string {
	return intName(false, max(bits, 32))
}

// castTo writes x as a value of the type to, which has the type from.
func castTo(to, from, x string) string {
	if to == from {
		return x
	}
	return "(" + to + ")" + x
}

// use notes that the file calls the helper function name, and returns the
// name. A file of strict C has the ones that it calls and no other: clang warns
// about a function that is not used.
func (g *generator) use(name string) string {
	g.helpers[name] = true
	return name
}

// strictHelper writes a call of the helper function for op on numbers of the
// type t.
func (g *generator) strictHelper(op string, t *lower.Int, args ...string) string {
	kind := "_u"
	if t.Signed {
		kind = "_s"
	}
	for i, a := range args {
		args[i] = unwrap(a)
	}
	return g.use("vr_"+op+kind+strconv.Itoa(t.Bits)) + "(" + strings.Join(args, ", ") + ")"
}

// strictConstant writes a constant with exactly the type t.
func (g *generator) strictConstant(c *lower.Const) string {
	t, ok := c.Typ.(*lower.Int)
	if !ok || !t.Signed || t.Bits != 64 {
		return g.typedConstant(c)
	}
	switch v := int64(c.Bits); {
	case v == math.MinInt64:
		return "INT64_MIN" // C has no literal for it
	case v < 0:
		return "(-INT64_C(" + strconv.FormatInt(-v, 10) + "))"
	default:
		return "INT64_C(" + strconv.FormatInt(v, 10) + ")"
	}
}

// strictOps are the names of the helper functions for signed numbers.
var strictOps = map[lower.Op]string{
	lower.Add: "add", lower.Sub: "sub", lower.Mul: "mul", lower.Div: "div", lower.Rem: "rem",
	lower.Shl: "shl", lower.Shr: "shr",
}

// strictUnary writes the operations on one number that differ in strict C, and
// false for the others.
func (g *generator) strictUnary(e *lower.Unary) (string, bool) {
	t, isInt := e.X.Type().(*lower.Int)
	if !isInt || e.Op == lower.Compl && t.Signed {
		return "", false
	}
	x := g.expr(e.X)
	switch e.Op {
	case lower.BitLen:
		return g.use("vr_bitlen_u64") + "(" + unwrap(x) + ")", true
	case lower.TrailingZeros:
		return g.use("vr_zeros_u64") + "(" + unwrap(x) + ")", true
	case lower.Compl:
		return castNarrow(t, "(~"+castTo(workName(t.Bits), g.typeName(t), x)+")"), true
	}
	if t.Signed {
		return g.strictHelper("neg", t, x), true
	}
	zero := "UINT64_C(0)"
	if t.Bits < 64 {
		zero = "(uint32_t)0"
	}
	return castNarrow(t, "("+zero+" - "+castTo(workName(t.Bits), g.typeName(t), x)+")"), true
}

// castNarrow writes the result x of an operation done in workName as a value
// of the type t.
func castNarrow(t *lower.Int, x string) string {
	return castTo(intName(t.Signed, t.Bits), workName(t.Bits), x)
}

// strictBinary writes the operations on two numbers that differ in strict C,
// and false for the others.
func (g *generator) strictBinary(e *lower.Binary) (string, bool) {
	if _, isBool := e.X.Type().(*lower.Bool); isBool {
		// C makes a number of "a | b". Neither side does anything, so it is
		// the same not to look at the second one.
		op, ok := map[lower.Op]string{lower.And: "&&", lower.Or: "||", lower.Xor: "!="}[e.Op]
		if !ok {
			return "", false
		}
		return "(" + g.expr(e.X) + " " + op + " " + g.expr(e.Y) + ")", true
	}
	t, isInt := e.X.Type().(*lower.Int)
	if !isInt {
		return "", false
	}
	name, isOp := strictOps[e.Op]
	small := e.Op == lower.AndNot && t.Bits < 32
	if !isOp && !small && e.Op != lower.MulHigh {
		return "", false // and nothing is written yet: binary writes the sides
	}
	x, y := g.expr(e.X), g.expr(e.Y)
	if e.Op == lower.MulHigh {
		return g.use("vr_mulhigh_u64") + "(" + unwrap(x) + ", " + unwrap(y) + ")", true
	}
	if small {
		// "~y" is an int.
		own := "(" + g.typeName(t) + ")"
		return own + "(" + x + " & " + own + "~" + y + ")", true
	}
	shift := e.Op == lower.Shl || e.Op == lower.Shr
	if shift && (e.Wide || t.Signed) {
		return g.strictHelper(name, t, x, castTo("uint64_t", g.typeName(e.Y.Type()), y)), true
	}
	if t.Signed {
		return g.strictHelper(name, t, x, y), true
	}
	work, own := workName(t.Bits), g.typeName(t)
	if !shift {
		y = castTo(work, own, y)
	}
	return castNarrow(t, "("+castTo(work, own, x)+" "+cOps[e.Op]+" "+y+")"), true
}

// strictConvert writes a conversion to a signed integer from a number that may
// not fit, and false for the others, which C11 defines as they stand: to a type
// without a sign, to a wider one, to a float, and between pointers.
func (g *generator) strictConvert(e *lower.Convert) (string, bool) {
	to, ok := e.To.(*lower.Int)
	if !ok || e.Saturating {
		return "", false
	}
	if !to.Signed {
		if from, ok := e.X.Type().(*lower.Int); ok && from.Signed && from.Bits < 32 && to.Bits == 32 {
			return g.use("vr_u32_s16") + "(" + unwrap(castTo("int16_t", g.typeName(from), g.expr(e.X))) + ")", true
		}
		return "", false
	}
	switch from := e.X.Type().(type) {
	case *lower.Int:
		if from.Bits < to.Bits || from.Bits == to.Bits && from.Signed {
			return "", false
		}
	case *lower.Ptr, *lower.FuncPtr:
	default:
		return "", false
	}
	return g.signedWord(to, g.typeName(e.X.Type()), g.expr(e.X)), true
}

// signedWord writes x, a value of the C type from, as the signed integer t with
// its lowest bits.
func (g *generator) signedWord(t *lower.Int, from, x string) string {
	return g.use("vr_s"+strconv.Itoa(t.Bits)) + "(" + unwrap(castTo(intName(false, t.Bits), from, x)) + ")"
}

// A strictFunction is a helper function of strict C.
type strictFunction struct {
	name string
	note string   // what it does, for a group of them: before the first one that the file has
	uses []string // the helper functions that it calls, which stand before it
	text string
}

// strictHelpers returns the helper functions of strict C, each after the ones
// that it calls.
func strictHelpers() []strictFunction {
	var list []strictFunction
	widths := []int{8, 16, 32, 64}
	add := func(note, name, result, params, body string, uses ...string) {
		if strings.HasSuffix(result, "int8_t") || strings.HasSuffix(result, "int16_t") {
			// C makes an int of "c ? a : b" too.
			if before, choice, ok := strings.Cut(body, "    return "); ok && strings.Contains(choice, " ? ") {
				body = before + "    return (" + result + ")(" + strings.TrimSuffix(choice, ";\n") + ");\n"
			}
		}
		list = append(list, strictFunction{name: name, note: note, uses: uses,
			text: fmt.Sprintf("static inline %s %s(%s) {\n%s}\n", result, name, params, body)})
	}
	for _, n := range widths {
		s, u := intName(true, n), intName(false, n)
		rest := "~x"
		if n < 32 {
			rest = "(" + u + ")~x" // C widens x to an int, and "~x" is a negative one
		}
		add("The signed number with the bits of x.", fmt.Sprintf("vr_s%d", n), s, u+" x",
			fmt.Sprintf("    return x <= (%s)INT%d_MAX ? (%s)x : %s;\n", u, n, s, narrowed(n, minusOne(n)+" - ("+s+")"+rest)))
	}
	add("The bits of a smaller number with a sign. (gcc takes the cast for a change of\n * the sign, and warns, where it is a side of \"^\", \"|\" or \"&\".)", "vr_u32_s16", "uint32_t", "int16_t x", "    return (uint32_t)x;\n")
	for _, n := range []int{32, 64} {
		s := intName(true, n)
		add("Every bit turned, of a number that was a smaller one without a sign. (gcc warns\n * where \"~x\" is compared then.)", fmt.Sprintf("vr_turned_s%d", n), s, s+" x", "    return ~x;\n")
	}
	// Each works with numbers without a sign of 32 or 64 bits.
	for _, op := range []struct{ name, note, body string }{
		{"add", "Arithmetic on signed numbers wraps around (section 7.1).", "(%[1]s)x + (%[1]s)y"},
		{"sub", "", "(%[1]s)x - (%[1]s)y"},
		{"mul", "", "(%[1]s)x * (%[1]s)y"},
	} {
		for _, n := range widths {
			s := intName(true, n)
			add(op.note, fmt.Sprintf("vr_%s_s%d", op.name, n), s, s+" x, "+s+" y",
				"    return "+signedOf(n, fmt.Sprintf(op.body, workName(n)))+";\n", fmt.Sprintf("vr_s%d", n))
		}
	}
	for _, n := range widths {
		s := intName(true, n)
		add("", fmt.Sprintf("vr_neg_s%d", n), s, s+" x",
			"    return "+signedOf(n, fmt.Sprintf("(%[1]s)0 - (%[1]s)x", workName(n)))+";\n", fmt.Sprintf("vr_s%d", n))
	}
	const division = "The smallest number divided by -1 is itself, with the remainder 0. The\n * statements before a division checked that y is not 0."
	for _, n := range widths {
		s := intName(true, n)
		add(division, fmt.Sprintf("vr_div_s%d", n), s, s+" x, "+s+" y",
			fmt.Sprintf("    return y == %s ? vr_neg_s%d(x) : %s;\n", minusOne(n), n, narrowed(n, "x / y")), fmt.Sprintf("vr_neg_s%d", n))
	}
	for _, n := range widths {
		s := intName(true, n)
		add(division, fmt.Sprintf("vr_rem_s%d", n), s, s+" x, "+s+" y",
			fmt.Sprintf("    return y == %s ? (%s)0 : %s;\n", minusOne(n), s, narrowed(n, "x % y")))
	}
	const shifts = "Shifts by any count: 0 when it is the width or more, and -1 for a negative\n * number shifted to the right."
	for _, n := range widths {
		u, w := intName(false, n), workName(n)
		add(shifts, fmt.Sprintf("vr_shl_u%d", n), u, u+" x, uint64_t n",
			fmt.Sprintf("    return n >= UINT64_C(%d) ? (%s)0 : %s;\n", n, u, castTo(u, w, "("+castTo(w, u, "x")+" << n)")))
	}
	for _, n := range widths {
		s, w := intName(true, n), workName(n)
		add(shifts, fmt.Sprintf("vr_shl_s%d", n), s, s+" x, uint64_t n",
			fmt.Sprintf("    return n >= UINT64_C(%d) ? (%s)0 : %s;\n", n, s, signedOf(n, "("+w+")x << n")), fmt.Sprintf("vr_s%d", n))
	}
	for _, n := range widths {
		u, w := intName(false, n), workName(n)
		add(shifts, fmt.Sprintf("vr_shr_u%d", n), u, u+" x, uint64_t n",
			fmt.Sprintf("    return n >= UINT64_C(%d) ? (%s)0 : %s;\n", n, u, castTo(u, w, "("+castTo(w, u, "x")+" >> n)")))
	}
	for _, n := range widths {
		// C11 says what ">>" does for a number that is not negative: ~x is
		// not when x is.
		s := intName(true, n)
		add(shifts, fmt.Sprintf("vr_shr_s%d", n), s, s+" x, uint64_t n",
			fmt.Sprintf("    const uint64_t m = n >= UINT64_C(%d) ? UINT64_C(%d) : n;\n    return x < (%s)0 ? %s : %s;\n", n, n-1, s, narrowed(n, "~(~x >> m)"), narrowed(n, "x >> m")))
	}
	const floats = "A float as an integer: the fraction is cut, a value that does not fit gives\n * the nearest one, and NaN gives 0. A double holds each limit, or rounds it up\n * to one more, which is why the second test is \">=\"."
	for _, signed := range []bool{true, false} {
		for _, n := range widths {
			t := intName(signed, n)
			// The limits of the types below 32 bits are ints.
			cast := ""
			if n < 32 {
				cast = "(" + t + ")"
			}
			name, low, lowest, high := fmt.Sprintf("vr_float_to_u%d", n), "0x0p+0", "("+t+")0", cast+fmt.Sprintf("UINT%d_MAX", n)
			if signed {
				limit := cast + fmt.Sprintf("INT%d_M", n)
				name, low, lowest, high = fmt.Sprintf("vr_float_to_s%d", n), "(double)"+limit+"IN", limit+"IN", limit+"AX"
			}
			add(floats, name, t, "double x", fmt.Sprintf(`    %[1]s r = (%[1]s)0;
    if (x <= %[2]s) {
        r = %[3]s;
    } else if (x >= (double)%[4]s) {
        r = %[4]s;
    } else if (x == x) {
        r = (%[1]s)x;
    }
    return r;
`, t, low, lowest, high))
		}
	}
	add("The upper 64 bits of the product of two numbers of 64 bits, from the\n * products of their halves. The time does not depend on the numbers.",
		"vr_mulhigh_u64", "uint64_t", "uint64_t x, uint64_t y", `    const uint64_t low = UINT64_C(0xffffffff);
    const uint64_t a = x & low;
    const uint64_t b = x >> 32;
    const uint64_t c = y & low;
    const uint64_t d = y >> 32;
    const uint64_t m = b * c + ((a * c) >> 32);
    const uint64_t n = a * d + (m & low);
    return b * d + (m >> 32) + (n >> 32);
`)
	add("How many bits a number needs: 0 for 0.", "vr_bitlen_u64", "uint64_t", "uint64_t x", `    uint64_t rest = x;
    uint64_t n = UINT64_C(0);
    uint64_t half = UINT64_C(32);
    while (half != UINT64_C(0)) {
        if ((rest >> half) != UINT64_C(0)) {
            rest = rest >> half;
            n = n + half;
        }
        half = half >> 1;
    }
    return n + rest;
`)
	add("How many bits are 0 below the lowest 1: 64 for 0.", "vr_zeros_u64", "uint64_t", "uint64_t x",
		"    return x == UINT64_C(0) ? UINT64_C(64) : vr_bitlen_u64(x & (UINT64_C(0) - x)) - UINT64_C(1);\n", "vr_bitlen_u64")
	add("The square root, correctly rounded. The number is taken as m * s * s, with a\n * power of two for s and m from 1 to 4; the root of m is worked out bit by bit,\n * to one bit more than a double has, and the last one rounds it: a remainder\n * says that the root is above it, and no root lies in the middle.",
		sqrtHelper, "double", "double x", `    double r = x; /* 0, infinity and NaN are their own */
    if (x < 0x0p+0) {
        r = (x - x) / (x - x); /* NaN */
    } else if (x > 0x0p+0 && x <= 0x1.fffffffffffffp+1023) {
        double m = x;
        double s = 0x1p+0;
        uint64_t rest = UINT64_C(0);
        uint64_t root = UINT64_C(0);
        uint64_t sum = UINT64_C(0);
        uint64_t bit = UINT64_C(1) << 53;
        while (m >= 0x1p+64) {
            m = m * 0x1p-64;
            s = s * 0x1p+32;
        }
        while (m < 0x1p-64) {
            m = m * 0x1p+64;
            s = s * 0x1p-32;
        }
        while (m >= 0x1p+2) {
            m = m * 0x1p-2;
            s = s * 0x1p+1;
        }
        while (m < 0x1p+0) {
            m = m * 0x1p+2;
            s = s * 0x1p-1;
        }
        rest = (uint64_t)(m * 0x1p+53);
        while (bit != UINT64_C(0)) {
            if (sum + bit <= rest) {
                sum = sum + bit;
                rest = rest - sum;
                sum = sum + bit;
                root = root + bit;
            }
            rest = rest << 1;
            bit = bit >> 1;
        }
        if (rest != UINT64_C(0)) {
            root = root + (root & UINT64_C(1));
        }
        r = (double)(root >> 1) * 0x1p-52 * s;
    }
    return r;
`)
	return list
}

// sqrtHelper is the helper function for lower.Sqrt.
const sqrtHelper = "vr_sqrt"

// minusOne is the number -1 with the signed type of n bits.
func minusOne(n int) string {
	switch n {
	case 64:
		return "-INT64_C(1)"
	case 32:
		return "-1"
	}
	return "(" + intName(true, n) + ")-1"
}

// narrowed writes the calculation x on signed numbers of n bits as one of them:
// C did it with an int when they have less than 32.
func narrowed(n int, x string) string {
	if n < 32 {
		return "(" + intName(true, n) + ")(" + x + ")"
	}
	return x
}

// signedOf writes the lowest n bits of the calculation x, done in workName, as
// a signed number.
func signedOf(n int, x string) string {
	if n < 32 {
		x = "(" + intName(false, n) + ")(" + x + ")"
	}
	return fmt.Sprintf("vr_s%d(%s)", n, x)
}

// StrictHelpers returns the C of the helper functions of strict C with the
// names given and of the ones that they call, each once and after what it
// calls, with a comment before each group.
func StrictHelpers(names ...string) string {
	all := strictHelpers()
	needed := map[string]bool{}
	for _, f := range slices.Backward(all) {
		if needed[f.name] || slices.Contains(names, f.name) {
			needed[f.name] = true
			for _, u := range f.uses {
				needed[u] = true
			}
		}
	}
	return helperText(slices.DeleteFunc(all, func(f strictFunction) bool { return !needed[f.name] }))
}

// helperText writes helper functions, with a comment before each group.
func helperText(list []strictFunction) string {
	var b strings.Builder
	said := ""
	for _, f := range list {
		if f.note != "" && f.note != said {
			open, end := "/* ", " */"
			if strings.Contains(f.note, "\n") {
				open, end = "/*\n * ", "\n */"
			}
			b.WriteString("\n" + open + f.note + end + "\n")
			said = f.note
		}
		b.WriteString(f.text)
	}
	return b.String()
}

// StrictHelperNames returns the names of all helper functions of strict C.
func StrictHelperNames() []string {
	var names []string
	for _, f := range strictHelpers() {
		names = append(names, f.name)
	}
	return names
}
