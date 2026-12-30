package cgen

import (
	"math"
	"strconv"
	"strings"

	"github.com/rm4n0s/varemara/internal/lower"
)

// place writes a place as a C expression that can be assigned to.
func (g *generator) place(p lower.Place) string {
	if g.checked {
		return g.checkedPlace(p)
	}
	switch p := p.(type) {
	case *lower.LocalRef:
		return g.locals[p.Local]
	case *lower.GlobalRef:
		return g.symbols[p.Global]
	case *lower.Deref:
		return "(*" + g.expr(p.Ptr) + ")"
	case *lower.FieldOf:
		s := p.X.Type().(*lower.Struct)
		if d, ok := p.X.(*lower.Deref); ok && g.readable() {
			base := g.expr(d.Ptr)
			// A member binds more tightly than a cast. A load already
			// names a place, including parentheses for a dereference.
			if _, ok := d.Ptr.(*lower.Load); !ok {
				base = "(" + base + ")"
			}
			return base + "->" + g.fields[s][p.Index]
		}
		return g.place(p.X) + "." + g.fields[s][p.Index]
	case *lower.IndexOf:
		if c, ok := p.Index.(*lower.Const); ok {
			return g.place(p.X) + ".a[" + strconv.FormatUint(c.Bits, 10) + "]"
		}
		return g.place(p.X) + ".a[" + g.value(p.Index) + "]"
	case *lower.VecElem:
		return g.place(p.X) + "[" + g.value(p.Index) + "]"
	}
	return "/* ? */"
}

// value writes an expression where C needs no parentheses around it: the
// right side of an assignment, an argument, a condition.
func (g *generator) value(e lower.Expr) string {
	return unwrap(g.expr(e))
}

// unwrap takes off the parentheses around the whole of s.
func unwrap(s string) string {
	if len(s) >= 2 && s[0] == '(' && closes(s) {
		return s[1 : len(s)-1]
	}
	return s
}

// closes reports whether the parenthesis that opens s closes at its end.
func closes(s string) bool {
	depth := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return i == len(s)-1
			}
		case '"', '\'':
			return false // no text of this backend has one inside parentheses
		}
	}
	return false
}

// callee writes the function of a call.
func (g *generator) callee(e lower.Expr) string {
	if f, ok := e.(*lower.FuncAddr); ok {
		return g.symbols[f.Fn]
	}
	return "(" + g.expr(e) + ")"
}

// expr writes an expression as a C expression that can be the operand of
// any operator with two operands and of a cast: it is a name, a literal,
// a call, a cast, or in parentheses.
func (g *generator) expr(e lower.Expr) string {
	if g.checked {
		return g.checkedExpr(e)
	}
	switch e := e.(type) {
	case *lower.Const:
		return g.constant(e)
	case *lower.Zero:
		return "(" + g.typeName(e.Typ) + ")" + g.zeroValue(e.Typ)
	case *lower.Load:
		return g.place(e.X)
	case *lower.AddrOf:
		if g.strict && ofConstant(e.X) {
			// A pointer to a table of constants says nothing of "const".
			return "(" + g.typeName(e.Type()) + ")(&" + g.place(e.X) + ")"
		}
		return "(&" + g.place(e.X) + ")"
	case *lower.Unary:
		return g.unary(e)
	case *lower.Binary:
		return g.binary(e)
	case *lower.Convert:
		return g.convert(e)
	case *lower.FuncAddr:
		return g.symbols[e.Fn]
	case *lower.DataAddr:
		return "(uint8_t *)" + g.symbols[e.Data]
	case lower.VecExpr:
		return g.vector(e)
	case *lower.CPUFeatures:
		return g.use(cpuFeatures) + "()"
	}
	return "/* ? */"
}

// constant writes a constant with the C type of its lowered type. An int
// that fits C's int is written as it is: C widens it where it is used.
func (g *generator) constant(c *lower.Const) string {
	if g.strict {
		return g.strictConstant(c)
	}
	return g.typedConstant(c)
}

// typedConstant is constant without strict C.
func (g *generator) typedConstant(c *lower.Const) string {
	switch t := c.Typ.(type) {
	case *lower.Bool:
		if c.Bits != 0 {
			return "true"
		}
		return "false"
	case *lower.Float:
		return floatLiteral(c.Float, t.Bits)
	case *lower.Int:
		if !t.Signed {
			if t.Bits == 64 {
				return "UINT64_C(" + strconv.FormatUint(c.Bits, 10) + ")"
			}
			return "(" + g.typeName(t) + ")" + strconv.FormatUint(c.Bits, 10)
		}
		v := int64(c.Bits)
		if t.Bits < 64 {
			shift := 64 - uint(t.Bits)
			v = int64(c.Bits<<shift) >> shift
			return "(" + g.typeName(t) + ")" + strconv.FormatInt(v, 10)
		}
		switch {
		case v == math.MinInt64:
			return "INT64_MIN" // C has no literal for it
		case v >= 0 && v <= math.MaxInt32:
			return strconv.FormatInt(v, 10)
		case v < 0 && v >= math.MinInt32:
			return "(" + strconv.FormatInt(v, 10) + ")"
		case v < 0:
			return "(-INT64_C(" + strconv.FormatInt(-v, 10) + "))"
		}
		return "INT64_C(" + strconv.FormatInt(v, 10) + ")"
	case *lower.Ptr, *lower.FuncPtr:
		if c.Bits == 0 {
			return "NULL"
		}
		return "(" + g.typeName(c.Typ) + ")UINT64_C(" + strconv.FormatUint(c.Bits, 10) + ")"
	}
	return "0"
}

// floatLiteral writes a float so that C reads the same bits: in
// hexadecimal, which is exact.
func floatLiteral(f float64, bits int) string {
	s := strconv.FormatFloat(f, 'x', -1, bits)
	if bits == 32 {
		s += "f"
	}
	if strings.HasPrefix(s, "-") {
		return "(" + s + ")"
	}
	return s
}

// narrow returns the cast that brings the result of an operation back to
// its type when C worked it out as an int: for the integers below 32
// bits, whose values C widens before any operation.
func (g *generator) narrow(t lower.Type) string {
	if it, ok := t.(*lower.Int); ok && it.Bits < 32 {
		return "(" + g.typeName(t) + ")"
	}
	return ""
}

// The arithmetic of signed integers wraps around because the file is
// built with -fwrapv (SPEC §16.5), so "+", "-", "*" and the negation are
// C's own. What -fwrapv does not define has a helper in the prelude. Strict C
// is built without that flag (strict_arith.go).

func (g *generator) unary(e *lower.Unary) string {
	if g.strict {
		if s, ok := g.strictUnary(e); ok {
			return s
		}
	}
	x := g.expr(e.X)
	switch e.Op {
	case lower.Not:
		return "(!" + x + ")"
	case lower.Compl:
		if t, ok := e.X.Type().(*lower.Int); ok && t.Signed && t.Bits >= 32 && wasUnsigned(e.X) {
			// gcc warns when "~x" is compared and x was a smaller number without a
			// sign, for which it is never 0: a program may ask that.
			name := "vr_turned_s" + strconv.Itoa(t.Bits)
			if g.strict {
				name = g.use(name)
			}
			return name + "(" + unwrap(x) + ")"
		}
		return g.narrow(e.X.Type()) + "(~" + x + ")"
	case lower.Neg:
		return g.narrow(e.X.Type()) + "(-" + x + ")"
	case lower.Sqrt:
		if g.strict {
			return g.use(sqrtHelper) + "(" + unwrap(x) + ")"
		}
		// The instruction of the processor: with -fno-math-errno the
		// C compiler writes it in place, and calls no library.
		return "__builtin_sqrt(" + x + ")"
	case lower.BitLen:
		// The builtins say nothing about 0. The operand is a constant or a
		// variable: it may stand there twice.
		return "(" + x + " == 0 ? UINT64_C(0) : 64 - (uint64_t)__builtin_clzll(" + x + "))"
	case lower.TrailingZeros:
		return "(" + x + " == 0 ? UINT64_C(64) : (uint64_t)__builtin_ctzll(" + x + "))"
	}
	return "/* ? */"
}

var cOps = map[lower.Op]string{
	lower.Add: "+", lower.Sub: "-", lower.Mul: "*", lower.Div: "/", lower.Rem: "%",
	lower.And: "&", lower.Or: "|", lower.Xor: "^", lower.Shl: "<<", lower.Shr: ">>",
	lower.Eq: "==", lower.Ne: "!=", lower.Lt: "<", lower.Le: "<=", lower.Gt: ">", lower.Ge: ">=",
	lower.PtrAdd: "+",
}

func (g *generator) binary(e *lower.Binary) string {
	if g.strict {
		if s, ok := g.strictBinary(e); ok {
			return s
		}
	}
	x, y := g.expr(e.X), g.expr(e.Y)
	it, isInt := e.X.Type().(*lower.Int)
	suffix := ""
	if isInt {
		suffix = "_u" + strconv.Itoa(it.Bits)
		if it.Signed {
			suffix = "_s" + strconv.Itoa(it.Bits)
		}
	}
	cast := g.narrow(e.X.Type())

	switch e.Op {
	case lower.Eq, lower.Ne, lower.Lt, lower.Le, lower.Gt, lower.Ge, lower.PtrAdd:
		return "(" + x + " " + cOps[e.Op] + " " + y + ")"

	case lower.Shl, lower.Shr:
		if e.Wide {
			name := "vr_shl"
			if e.Op == lower.Shr {
				name = "vr_shr"
			}
			return name + suffix + "(" + unwrap(x) + ", " + unwrap(y) + ")"
		}
		// The count is below the width: C's own shift. To the left it
		// is done without a sign, where no bit can be lost wrongly.
		if e.Op == lower.Shl && it.Signed {
			t := g.typeName(e.X.Type())
			u := g.typeName(&lower.Int{Bits: it.Bits})
			return "(" + t + ")((" + u + ")" + x + " << " + y + ")"
		}

	case lower.Div, lower.Rem:
		if isInt && it.Signed {
			name := "vr_div"
			if e.Op == lower.Rem {
				name = "vr_rem"
			}
			return name + suffix + "(" + unwrap(x) + ", " + unwrap(y) + ")"
		}

	case lower.MulHigh:
		if g.words.Word() != 8 {
			return "vr_mulhigh_u64(" + unwrap(x) + ", " + unwrap(y) + ")" // prelude32
		}
		return "((uint64_t)(((unsigned __int128)" + x + " * " + y + ") >> 64))"

	case lower.AndNot:
		return cast + "(" + x + " & ~" + y + ")"
	}

	op, ok := cOps[e.Op]
	if !ok {
		return "/* ? */"
	}
	return cast + "(" + x + " " + op + " " + y + ")"
}

// throughWord returns the conversion e, and for one between an address and a
// number that is wider than it (an uint64 for a word of 32 bits) the same one
// through a uintptr, as the C compilers ask for it.
func (g *generator) throughWord(e *lower.Convert) *lower.Convert {
	if g.words.Word() == 8 {
		return e
	}
	number, address := e.To, e.X.Type()
	if addressType(number) {
		number, address = address, number
	}
	if t, ok := number.(*lower.Int); !ok || !addressType(address) || t.Bits <= 32 {
		return e
	}
	return &lower.Convert{To: e.To, X: &lower.Convert{To: g.words.UintType, X: e.X, Why: e.Why}, Why: e.Why}
}

// addressType reports whether a value of the type t is an address.
func addressType(t lower.Type) bool {
	switch t.(type) {
	case *lower.Ptr, *lower.FuncPtr:
		return true
	}
	return false
}

func (g *generator) convert(e *lower.Convert) string {
	e = g.throughWord(e)
	if g.strict {
		if s, ok := g.strictConvert(e); ok {
			return s
		}
	}
	x := g.expr(e.X)
	if it, ok := e.To.(*lower.Int); ok && e.Saturating {
		name := "vr_float_to_u"
		if it.Signed {
			name = "vr_float_to_s"
		}
		name += strconv.Itoa(it.Bits)
		if g.strict {
			return g.use(name) + "(" + unwrap(castTo("double", g.typeName(e.X.Type()), x)) + ")"
		}
		return name + "((double)" + x + ")"
	}
	if g.strict {
		g.excuse(e)
		if at, ok := e.X.(*lower.AddrOf); ok && ofConstant(at.X) {
			x = "(&" + g.place(at.X) + ")" // this cast drops "const" as well as its own would
		}
		if word, ok := g.functionWord(e.To, e.X.Type(), x); ok {
			return word
		}
	}
	return "(" + g.typeName(e.To) + ")" + x
}
