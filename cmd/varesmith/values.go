package main

import (
	"fmt"
	"strconv"
	"strings"
)

var (
	texts    = []string{"", "a", "b", "hello", "héllo", "日本", "\x00\xff", "The quick brown fox", " x ", "aé\xc3"}
	floats64 = []string{"0", "1", "-1", "0.5", "-2.25", "0.1", "3.141592653589793", "1e300", "-1e300", "5e-324", "1e-310", "4294967296", "9007199254740993", "1e19", "-1e19"}
	floats32 = []string{"0", "1", "-1", "0.5", "-2.25", "0.1", "3.1415927", "3.4e38", "-1e38", "1e-45", "1e-39", "16777217", "4294967296", "1e19"}
)

// otherLiteral returns a constant of a type of floats, complex numbers or
// strings.
func (g *generator) otherLiteral(t *typ) string {
	switch t.kind {
	case kindString:
		return strconv.Quote(pick(&g.source, texts))
	case kindComplex:
		return fmt.Sprintf("complex(%s, %s)", g.otherLiteral(t.part()), g.otherLiteral(t.part()))
	}
	switch {
	case g.oneIn(3):
		return fmt.Sprintf("%d.%d", g.between(-99, 99), g.below(1000))
	case t == float32Type:
		return pick(&g.source, floats32)
	}
	return pick(&g.source, floats64)
}

// bits returns the bits of a float as a number. All NaNs have one: which of them
// an operation gives is not defined (SPEC §7.1).
func (g *generator) bits(x string, t *typ) string {
	g.uses["bits"], g.uses["math"] = true, true
	if t == float32Type {
		x = "float64(" + x + ")"
	}
	return "bits(" + x + ")"
}

// printed returns the arguments of println that show x: a float is shown by its
// bits, so that no way to print one hides a difference.
func (g *generator) printed(x string, t *typ) string {
	switch t.kind {
	case kindFloat:
		return g.bits(x, t)
	case kindComplex:
		return g.bits("real("+x+")", t.part()) + ", " + g.bits("imag("+x+")", t.part())
	}
	return x
}

// mixMore adds a value to the sum that is neither a number without a fraction
// nor made of a fixed number of parts.
func (g *generator) mixMore(x string, t *typ) {
	switch t.kind {
	case kindFloat:
		g.linef("mix(%s)", g.bits(x, t))
	case kindComplex:
		g.linef("mix(%s)", g.bits("real("+x+")", t.part()))
		g.linef("mix(%s)", g.bits("imag("+x+")", t.part()))
	case kindString:
		g.uses["sum"] = true
		g.linef("mix(sum(%s))", x)
	case kindSlice, kindDynamic, kindMap:
		k, v := g.name("k"), g.name("k")
		g.linef("for %s, %s := range %s {", k, v, x)
		g.indent++
		if t.kind == kindMap {
			g.mix(k, t.key)
		} else {
			g.linef("mix(uint64(%s))", k)
		}
		g.mix(v, t.elem)
		g.indent--
		g.linef("}")
	case kindPointer:
		if t.elem.kind == kindStruct {
			g.mix(x, t.elem)
		} else {
			g.mix("(*"+x+")", t.elem)
		}
	default:
		g.linef("_ = %s", x) // a function or an interface
	}
}

// floatExpr returns an operation that gives a float.
func (g *generator) floatExpr(t *typ, depth int) expr {
	switch g.below(16) {
	case 0, 1, 2, 3, 4, 5:
		return expr{fmt.Sprintf("(%s %s %s)", g.operand(t, depth).text, pick(&g.source, []string{"+", "-", "*", "/"}), g.expr(t, depth).text), false}
	case 6:
		return expr{"(-" + g.signed(g.operand(t, depth)) + ")", false}
	case 7, 8:
		return expr{t.name + "(" + g.operand(pick(&g.source, ints), depth).text + ")", false}
	case 9:
		return expr{t.name + "(" + g.operand(pick(&g.source, []*typ{float32Type, float64Type}), depth).text + ")", false}
	case 10:
		return expr{fmt.Sprintf("%s(%s, %s)", pick(&g.source, []string{"min", "max"}), g.operand(t, depth).text, g.expr(t, depth).text), false}
	case 11:
		g.uses["math"] = true
		return expr{fmt.Sprintf("%s(math.%s(float64(%s)))", t.name, pick(&g.source, []string{"Sqrt", "Floor", "Trunc", "Abs"}), g.operand(t, depth).text), false}
	case 12:
		g.uses["math"] = true
		return expr{t.name + "(math." + pick(&g.source, []string{"Inf(1)", "Inf(-1)", "NaN()"}) + ")", false}
	case 13:
		if g.has("complex") {
			c := pick(&g.source, []*typ{complex64Type, complex128Type})
			return expr{fmt.Sprintf("%s(%s(%s))", t.name, pick(&g.source, []string{"real", "imag"}), g.operand(c, depth).text), false}
		}
	case 14:
		return g.sumOf(t, depth)
	}
	return g.call(t, depth)
}

// complexExpr returns an operation that gives a complex number.
func (g *generator) complexExpr(t *typ, depth int) expr {
	switch g.below(10) {
	case 0, 1, 2, 3:
		return expr{fmt.Sprintf("(%s %s %s)", g.operand(t, depth).text, pick(&g.source, []string{"+", "-", "*", "/"}), g.expr(t, depth).text), false}
	case 4:
		return expr{"(-" + g.signed(g.operand(t, depth)) + ")", false}
	case 5, 6, 7:
		return expr{fmt.Sprintf("complex(%s, %s)", g.operand(t.part(), depth).text, g.expr(t.part(), depth).text), false}
	case 8:
		return expr{t.name + "(" + g.operand(pick(&g.source, []*typ{complex64Type, complex128Type}), depth).text + ")", false}
	}
	return g.call(t, depth)
}

// stringExpr returns an operation that gives a string.
func (g *generator) stringExpr(depth int) expr {
	s := g.operand(stringType, depth).text
	switch g.below(12) {
	case 0, 1, 2:
		g.uses["join"], g.uses["strings"] = true, true
		return expr{fmt.Sprintf("join(%s, %s)", s, g.expr(stringType, depth).text), false}
	case 3, 4:
		g.uses["cut"] = true
		return expr{fmt.Sprintf("cut(%s, int(%s))", s, g.operand(pick(&g.source, ints), depth).text), false}
	case 5:
		if x := g.read(stringType, 0); x.text != "" && !x.constant {
			return expr{fmt.Sprintf("%[1]s[:uint(%[2]s)%%uint(len(%[1]s)+1)]", x.text, g.operand(pick(&g.source, ints), 0).text), false}
		}
	case 6:
		if g.oneIn(12) { // often outside, which is a panic
			return expr{fmt.Sprintf("%s[%s:%s]", s, g.operand(intType, 0).text, g.operand(intType, 0).text), false}
		}
	case 7:
		g.uses["strings"] = true
		return expr{"strings.TrimSpace(" + s + ")", false}
	case 8:
		g.uses["strings"] = true
		return expr{"strings.ToUpper(" + s + ", context.temp)", false}
	case 9:
		return expr{fmt.Sprintf("%s(%s, %s)", pick(&g.source, []string{"min", "max"}), s, g.expr(stringType, depth).text), false}
	}
	return g.call(stringType, depth)
}

// short returns the name of a vector type without its package.
func (t *typ) short() string { return strings.TrimPrefix(t.name, "simd.") }

// vector returns a vector that a method is called on: a literal stands in
// parentheses, since its "{" may start a block.
func (g *generator) vector(t *typ, depth int) string { return "(" + g.expr(t, depth).text + ")" }

// mask returns a comparison of two vectors like t.
func (g *generator) mask(t *typ, depth int) string {
	m := fmt.Sprintf("%s.%s(%s)", g.vector(t, depth), pick(&g.source, []string{"Eq", "Ne", "Lt", "Le", "Gt", "Ge"}), g.expr(t, depth).text)
	if g.oneIn(5) {
		m += ".Not()"
	}
	return m
}

// vectorExpr returns an operation that gives a vector.
func (g *generator) vectorExpr(t *typ, depth int) expr {
	isFloat := t.elem.kind == kindFloat
	ops := []string{"+", "-", "*", "&", "|", "^", "&^"}
	if isFloat {
		ops = []string{"+", "-", "*", "/"}
	}
	switch g.below(14) {
	case 0, 1, 2, 3, 4:
		return expr{fmt.Sprintf("(%s %s %s)", g.vector(t, depth), pick(&g.source, ops), g.vector(t, depth)), false}
	case 5:
		if !isFloat {
			return expr{fmt.Sprintf("(%s %s %s)", g.vector(t, depth), pick(&g.source, []string{"<<", ">>"}), g.count(t.elem, depth)), false}
		}
		return expr{g.vector(t, depth) + ".Sqrt()", false}
	case 6:
		return expr{"(-" + g.vector(t, depth) + ")", false}
	case 7, 8:
		return expr{fmt.Sprintf("simd.Splat%s(%s)", t.short(), g.expr(t.elem, depth).text), false}
	case 9, 10:
		return expr{fmt.Sprintf("%s.%s(%s)", g.vector(t, depth), pick(&g.source, []string{"Min", "Max"}), g.expr(t, depth).text), false}
	case 11, 12:
		return expr{fmt.Sprintf("%s.Select(%s, %s)", g.mask(t, depth), g.expr(t, depth).text, g.expr(t, depth).text), false}
	}
	return g.call(t, depth)
}

// sumOf returns one number out of the elements of a vector with elements of the
// type t, or nothing when no vector has them.
func (g *generator) sumOf(t *typ, depth int) expr {
	if !g.has("vectors") {
		return expr{}
	}
	var list []*typ
	for _, v := range vectors {
		if v.elem == t {
			list = append(list, v)
		}
	}
	if len(list) == 0 {
		return expr{}
	}
	g.uses["simd"] = true
	return expr{g.vector(pick(&g.source, list), depth) + "." + pick(&g.source, []string{"Sum", "MinOf", "MaxOf"}) + "()", false}
}

// otherInt returns an integer that comes from a value of another kind, or nothing
// when the program has no such values.
func (g *generator) otherInt(t *typ, depth int) expr {
	switch g.below(6) {
	case 0, 1:
		if g.has("floats") && !g.pure {
			// (What does not fit becomes the nearest number, SPEC §7.1. In Go it is
			// any.)
			return expr{t.name + "(" + g.operand(pick(&g.source, []*typ{float32Type, float64Type}), depth).text + ")", false}
		}
	case 2:
		if g.has("strings") {
			s := g.operand(stringType, depth).text
			switch g.below(3) {
			case 0:
				return expr{t.name + "(len(" + s + "))", false}
			case 1:
				g.uses["at"] = true
				return expr{fmt.Sprintf("%s(at(%s, uint(%s)))", t.name, s, g.operand(pick(&g.source, ints), depth).text), false}
			}
			g.uses["strings"] = true
			return expr{fmt.Sprintf("%s(strings.Index(%s, %s))", t.name, s, g.expr(stringType, depth).text), false}
		}
	case 3:
		if e := g.sumOf(t, depth); e.text != "" {
			return e
		}
	case 4:
		if g.has("vectors") {
			g.uses["simd"] = true
			return expr{fmt.Sprintf("%s(%s.%s())", t.name, g.mask(pick(&g.source, vectors), depth), pick(&g.source, []string{"Count", "Bits"})), false}
		}
	case 5:
		var list []string
		for _, v := range g.scope {
			switch v.t.kind {
			case kindSlice, kindDynamic, kindMap:
				list = append(list, v.name)
			}
		}
		if len(list) > 0 {
			return expr{t.name + "(len(" + pick(&g.source, list) + "))", false}
		}
	}
	return expr{}
}

// otherBool is otherInt for a truth value.
func (g *generator) otherBool(depth int) expr {
	switch g.below(3) {
	case 0:
		if g.has("strings") {
			g.uses["strings"] = true
			return expr{fmt.Sprintf("strings.%s(%s, %s)", pick(&g.source, []string{"HasPrefix", "HasSuffix", "Contains"}), g.operand(stringType, depth).text, g.expr(stringType, depth).text), false}
		}
	case 1:
		if g.has("vectors") {
			g.uses["simd"] = true
			return expr{g.mask(pick(&g.source, vectors), depth) + "." + pick(&g.source, []string{"Any", "All"}) + "()", false}
		}
	case 2:
		var list []string
		for _, v := range g.scope {
			if v.t.kind >= kindSlice {
				list = append(list, v.name)
			}
		}
		if len(list) > 0 {
			return expr{fmt.Sprintf("(%s %s nil)", pick(&g.source, list), pick(&g.source, []string{"==", "!="})), false}
		}
	}
	return expr{}
}

// textStmt writes a loop over the characters of a string, or a switch over
// strings.
func (g *generator) textStmt() bool {
	if !g.has("strings") || g.deep() {
		return false
	}
	s := g.operand(stringType, 1).text
	if g.oneIn(2) {
		g.linef("switch %s {", s)
		for i := range g.between(1, 3) {
			g.linef("case %q:", texts[g.below(3)+3*i])
			g.block(g.between(1, 2))
		}
		g.linef("default:")
		g.block(1)
		g.linef("}")
		return true
	}
	i, r := g.name("i"), g.name("i")
	g.work += 100 * g.times
	g.linef("for %s, %s := range %s {", i, r, s)
	g.linef("\tmix(uint64(%s)<<32 ^ uint64(%s))", i, r)
	g.linef("}")
	return true
}

// helpers returns the functions that the program uses besides its own.
func (g *generator) helpers() string {
	var b strings.Builder
	for _, h := range []struct{ name, text string }{
		{"bits", `// bits returns the bits of x, and 1 for every NaN.
func bits(x float64) uint64 {
	if x != x {
		return 1
	}
	return math.Float64bits(x)
}`},
		{"sum", `// sum returns a number that is made of the bytes of s.
func sum(s string) uint64 {
	h := uint64(len(s))
	for i := range len(s) {
		h = h*31 + uint64(s[i])
	}
	return h
}`},
		{"at", `// at returns a byte of s, and 0 when it has none.
func at(s string, n uint) byte {
	if s == "" {
		return 0
	}
	return s[n%uint(len(s))]
}`},
		{"cut", `// cut returns s without its first bytes.
func cut(s string, n int) string { return s[uint(n)%uint(len(s)+1):] }`},
		{"join", `// join returns a and b as one string, as long as that is short.
func join(a, b string) string {
	if len(a)+len(b) > 100 {
		return b
	}
	return strings.Concat(context.temp, a, b)
}`},
		{"either", `// either returns a or b.
func either[T any](c bool, a, b T) T {
	if c {
		return a
	}
	return b
}`},
		{"Stack", `// A Stack is a generic type with memory of its own.
type Stack[T any] struct {
	items [dynamic]T
}

func (s *Stack[T]) Push(x T) { s.items = append(s.items, x) }

func (s *Stack[T]) Pop() T {
	var x T
	if n := len(s.items); n > 0 {
		x = s.items[n-1]
		s.items = s.items[:n-1]
	}
	return x
}

func (s *Stack[T]) Free() { free(s.items) }`},
	} {
		if g.uses[h.name] {
			b.WriteString("\n" + h.text + "\n")
		}
	}
	return b.String()
}
