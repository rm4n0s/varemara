package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// An expr is an expression of the program.
type expr struct {
	text     string
	constant bool // the compiler works it out: what stands around it must not overflow
}

// number returns a constant of a type of numbers or of truth values, often one at
// a limit.
func (g *generator) number(t *typ) string {
	if t.kind == kindBool {
		return strconv.FormatBool(g.oneIn(2))
	}
	if t.open {
		return strconv.Itoa(g.below(100))
	}
	low, high := int64(0), uint64(math.MaxUint64)>>(64-t.bits)
	if t.signed {
		high >>= 1
		low = -int64(high) - 1
	}
	power := uint64(1) << g.below(t.bits)
	switch g.below(12) {
	case 0:
		return "0"
	case 1:
		return strconv.FormatInt(low, 10)
	case 2:
		return strconv.FormatUint(high, 10)
	case 3:
		return strconv.FormatUint(min(power, high), 10)
	case 4:
		return strconv.FormatUint(min(power-1, high), 10)
	case 5:
		return strconv.FormatUint(g.next()&high, 10)
	case 6, 7:
		if t.signed {
			return strconv.Itoa(-g.between(1, 100))
		}
	}
	return strconv.Itoa(g.below(100))
}

// literal returns a constant, or a composite literal of constants.
func (g *generator) literal(t *typ) string {
	switch t.kind {
	case kindStruct:
		if g.oneIn(5) {
			return t.name + "{}"
		}
		var list []string
		for _, f := range t.fields {
			if !g.oneIn(5) {
				list = append(list, f.name+": "+g.literal(f.t))
			}
		}
		return t.name + "{" + strings.Join(list, ", ") + "}"
	case kindVector:
		list := make([]string, t.n)
		for i := range list {
			list[i] = g.literal(t.elem)
		}
		return t.name + "{" + strings.Join(list, ", ") + "}"
	case kindFloat, kindComplex, kindString:
		return g.otherLiteral(t)
	case kindArray:
		list := make([]string, g.between(0, t.n))
		for i := range list {
			list[i] = g.literal(t.elem)
		}
		return t.name + "{" + strings.Join(list, ", ") + "}"
	}
	return g.number(t)
}

// typed returns a constant with its type written out, where the text around it
// does not give it one.
func (g *generator) typed(t *typ) expr {
	if t.kind == kindBool {
		return expr{g.number(t), true}
	}
	return expr{t.name + "(" + g.literal(t) + ")", true}
}

// expr returns an expression of the type t with operations nested up to depth.
func (g *generator) expr(t *typ, depth int) expr {
	if depth > 0 && g.has("generics") && g.oneIn(30) {
		g.uses["either"] = true
		return expr{fmt.Sprintf("either[%s](%s, %s, %s)", t.name, g.expr(boolType, depth-1).text, g.expr(t, depth-1).text, g.expr(t, depth-1).text), false}
	}
	if depth > 0 && !g.oneIn(5) {
		var e expr
		switch t.kind {
		case kindInt:
			e = g.intExpr(t, depth-1)
		case kindBool:
			e = g.boolExpr(depth - 1)
		case kindFloat:
			e = g.floatExpr(t, depth-1)
		case kindComplex:
			e = g.complexExpr(t, depth-1)
		case kindString:
			e = g.stringExpr(depth - 1)
		case kindVector:
			e = g.vectorExpr(t, depth-1)
		default:
			e = g.composite(t, depth-1)
		}
		if e.text != "" {
			return e
		}
	}
	if !g.oneIn(4) {
		if e := g.read(t, depth); e.text != "" {
			return e
		}
	}
	if t.isScalar() {
		return g.typed(t)
	}
	return expr{g.literal(t), false}
}

// operand returns an expression that is no constant, for an operation that a
// constant would let overflow while the program is compiled.
func (g *generator) operand(t *typ, depth int) expr {
	if e := g.expr(t, depth); !e.constant {
		return e
	}
	if e := g.read(t, 0); e.text != "" && !e.constant {
		return e
	}
	// A value that the compiler does not know: the first variable there is.
	switch t.kind {
	case kindBool:
		return expr{"(some != 0)", false}
	case kindString:
		g.uses["cut"] = true
		return expr{"cut(\"unknown\", int(some))", false}
	case kindComplex:
		return expr{fmt.Sprintf("complex(%s(some), 1)", t.part().name), false}
	case kindInt, kindFloat:
		return expr{t.name + "(some)", false}
	}
	return expr{g.literal(t), false}
}

// read returns a variable of the type t, or a part of one, or nothing when
// there is none.
func (g *generator) read(t *typ, depth int) expr {
	var list []string
	for _, v := range g.visible() {
		g.parts(v.name, v.t, t, min(depth, 1), false, &list)
	}
	if len(list) == 0 {
		return expr{}
	}
	text := pick(&g.source, list)
	for _, v := range g.globals {
		if v.fixed && v.name == text {
			return expr{text, true}
		}
	}
	return expr{text, false}
}

// visible returns the variables that an expression may use.
func (g *generator) visible() []*variable {
	return append(append([]*variable{}, g.globals...), g.scope...)
}

// parts adds the parts of x, a value of the type of, that have the type t. An
// index is an expression of the given depth. With place they are to be assigned
// to.
func (g *generator) parts(x string, of, t *typ, depth int, place bool, list *[]string) {
	if of == t {
		*list = append(*list, x)
		return
	}
	if !of.has(t) {
		return
	}
	switch of.kind {
	case kindStruct:
		for _, f := range of.fields {
			if f.embedded && f.t != t && g.oneIn(2) {
				g.parts(x, f.t, t, depth, place, list) // by the names that the outer one has too
				continue
			}
			g.parts(x+"."+f.name, f.t, t, depth, place, list)
		}
	case kindVector:
		if !g.steady { // an element of a vector has no address
			g.parts(fmt.Sprintf("%s[%d]", x, g.below(of.n)), of.elem, t, depth, place, list)
		}
	case kindArray:
		g.parts(x+"["+g.index(of.n, depth)+"]", of.elem, t, depth, place, list)
	case kindSlice, kindDynamic:
		if g.steady && of.kind == kindDynamic {
			return
		}
		// There is always one element.
		g.parts(fmt.Sprintf("%s[uint(%s)%%uint(len(%s))]", x, g.within(pick(&g.source, ints), true), x), of.elem, t, depth, place, list)
	case kindMap:
		if !place { // mapStmt writes to one
			g.parts(x+"["+g.within(of.key, false)+"]", of.elem, t, depth, place, list)
		}
	case kindPointer:
		if of.elem.kind == kindStruct && of.elem != t {
			g.parts(x, of.elem, t, depth, place, list) // "p.f"
			return
		}
		g.parts("(*"+x+")", of.elem, t, depth, place, list)
	}
}

// within returns an index for a part of a slice, a dynamic array or a map. One
// inside another is simple: they would have no end. With varies it is no constant.
func (g *generator) within(t *typ, varies bool) string {
	if g.indexes > 0 {
		if varies || t.kind == kindInt && g.oneIn(2) {
			return t.name + "(some)"
		}
		return g.typed(t).text
	}
	g.indexes++
	e := g.expr(t, 0)
	if varies && e.constant {
		e = g.operand(t, 0)
	}
	g.indexes--
	return e.text
}

// has reports whether a part of a value of the type t has the type u.
func (t *typ) has(u *typ) bool {
	if t == u || t.key == u && u != nil {
		return t == u || t.elem.has(u)
	}
	for _, f := range t.fields {
		if f.t.has(u) {
			return true
		}
	}
	return t.elem != nil && t.elem.has(u)
}

// index returns an index for n elements. Once in a while it may lie outside,
// which is a panic.
func (g *generator) index(n, depth int) string {
	switch {
	case g.oneIn(3) || depth == 0:
		return strconv.Itoa(g.below(n))
	case g.oneIn(50):
		return g.operand(pick(&g.source, ints), 0).text
	case g.oneIn(3):
		// (A number without a sign and its remainder are never outside.)
		t := pick(&g.source, []*typ{ints[4], ints[5], ints[6], ints[7], uintType})
		return fmt.Sprintf("%s%%%d", g.operand(t, 0).text, n)
	}
	return fmt.Sprintf("uint(%s)%%%d", g.operand(pick(&g.source, ints), depth-1).text, n)
}

// intExpr returns an operation that gives an integer.
func (g *generator) intExpr(t *typ, depth int) expr {
	if g.oneIn(8) {
		if e := g.otherInt(t, depth); e.text != "" {
			return e
		}
	}
	switch g.below(16) {
	case 0, 1, 2, 3, 4:
		op := pick(&g.source, []string{"+", "-", "*", "&", "|", "^", "&^"})
		return expr{fmt.Sprintf("(%s %s %s)", g.operand(t, depth).text, op, g.expr(t, depth).text), false}
	case 5:
		op := pick(&g.source, []string{"+", "-", "*", "&", "|", "^", "&^"})
		return expr{fmt.Sprintf("(%s %s %s)", g.expr(t, depth).text, op, g.operand(t, depth).text), false}
	case 6, 7:
		return expr{fmt.Sprintf("(%s %s %s)", g.operand(t, depth).text, pick(&g.source, []string{"/", "%"}), g.divisor(t, depth)), false}
	case 8, 9:
		return expr{fmt.Sprintf("(%s %s %s)", g.operand(t, depth).text, pick(&g.source, []string{"<<", ">>"}), g.count(t, depth)), false}
	case 10:
		return expr{pick(&g.source, []string{"-", "^"}) + g.signed(g.operand(t, depth)), false}
	case 11, 12, 13:
		return expr{t.name + "(" + g.operand(pick(&g.source, ints), depth).text + ")", false}
	case 14:
		return expr{fmt.Sprintf("%s(%s, %s)", pick(&g.source, []string{"min", "max"}), g.operand(t, depth).text, g.expr(t, depth).text), false}
	}
	return g.call(t, depth)
}

// signed returns an operand with a sign in front of it in parentheses.
func (g *generator) signed(e expr) string {
	if e.text[0] == '-' || e.text[0] == '^' {
		return "(" + e.text + ")"
	}
	return e.text
}

// divisor returns the right side of a division. Once in a while it may be 0.
func (g *generator) divisor(t *typ, depth int) string {
	if g.oneIn(2) {
		for {
			if n := g.number(t); n != "0" {
				return t.name + "(" + n + ")"
			}
		}
	}
	if g.oneIn(50) {
		return g.operand(t, depth).text
	}
	return fmt.Sprintf("(%s | 1)", g.operand(t, depth).text)
}

// count returns the count of a shift. Once in a while it may be negative.
func (g *generator) count(t *typ, depth int) string {
	switch {
	case g.oneIn(2):
		return strconv.Itoa(pick(&g.source, []int{0, 1, t.bits / 2, t.bits - 1, t.bits, t.bits + 1, 64, 200, g.below(t.bits)}))
	case g.oneIn(40):
		return g.operand(pick(&g.source, ints), 0).text
	case g.oneIn(3):
		return g.operand(pick(&g.source, []*typ{ints[4], ints[5], ints[6], ints[7], uintType}), 0).text
	}
	u := pick(&g.source, ints)
	return fmt.Sprintf("(%s & %d)", g.operand(u, depth).text, pick(&g.source, []int{7, 31, 63, 127}))
}

// boolExpr returns an operation that gives a truth value.
func (g *generator) boolExpr(depth int) expr {
	if g.oneIn(8) {
		if e := g.otherBool(depth); e.text != "" {
			return e
		}
	}
	switch g.below(12) {
	case 0, 1, 2:
		return expr{fmt.Sprintf("(%s %s %s)", g.operand(boolType, depth).text, pick(&g.source, []string{"&&", "||"}), g.expr(boolType, depth).text), false}
	case 3:
		return expr{"!" + g.operand(boolType, depth).text, false}
	case 4:
		t := g.anyType()
		if !t.compares() {
			t = g.scalar()
		}
		op := pick(&g.source, []string{"==", "!="})
		return expr{fmt.Sprintf("(%s %s %s)", g.compared(t, depth), op, g.compared(t, depth)), false}
	case 5:
		return g.call(boolType, depth)
	}
	t := pick(&g.source, ints)
	if g.oneIn(4) {
		if s := g.scalar(); s.kind == kindFloat || s.kind == kindString {
			t = s
		}
	}
	op := pick(&g.source, []string{"==", "!=", "<", "<=", ">", ">="})
	return expr{fmt.Sprintf("(%s %s %s)", g.operand(t, depth).text, op, g.expr(t, depth).text), false}
}

// compared returns one side of a comparison. A composite literal stands in
// parentheses, since a "{" may start a block there.
func (g *generator) compared(t *typ, depth int) string {
	if t.isScalar() && t.kind != kindComplex {
		return g.operand(t, depth).text
	}
	return "(" + g.expr(t, depth).text + ")"
}

// composite returns a struct or an array made of expressions, or the result of
// a call.
func (g *generator) composite(t *typ, depth int) expr {
	if g.oneIn(3) {
		return g.call(t, depth)
	}
	if !g.oneIn(3) {
		return g.read(t, depth)
	}
	var list []string
	for _, f := range t.fields {
		if !g.oneIn(6) {
			list = append(list, f.name+": "+g.expr(f.t, depth).text)
		}
	}
	for range t.n {
		list = append(list, g.expr(t.elem, depth).text)
	}
	return expr{t.name + "{" + strings.Join(list, ", ") + "}", false}
}

// call returns a call of a function with one result of the type t, or nothing
// when there is none that the function may still call.
func (g *generator) call(t *typ, depth int) expr {
	var list []*function
	for _, f := range g.callables() {
		if len(f.results) == 1 && (f.results[0] == t || f.results[0] == f.open && t.kind == kindInt) && (!f.cant || g.fn != nil && g.fn.cant) && g.affords(f) && g.reaches(f) {
			list = append(list, f)
		}
	}
	if len(list) == 0 {
		return expr{}
	}
	f := pick(&g.source, list)
	text := g.callOf(f, t, depth)
	if f.cant {
		text = "(try " + text + ")"
	}
	return expr{text, false}
}

// affords reports whether a call of f here stays within the work that the
// function may do.
func (g *generator) affords(f *function) bool { return g.work+g.times*(f.work+1) <= g.limit }

// callOf returns a call of f. With a type parameter it is called for the type t
// when that is one of integers, and otherwise for any of those.
func (g *generator) callOf(f *function, t *typ, depth int) string {
	g.work += g.times * (f.work + 1)
	name := g.calleeOf(f)
	if f.open != nil {
		if t == nil || t.kind != kindInt || len(f.results) != 1 || f.results[0] != f.open {
			t = pick(&g.source, ints)
		}
		name += "[" + t.name + "]"
	}
	bound := t
	args := make([]string, len(f.params))
	for i, p := range f.params {
		switch {
		case p == f.open:
			args[i] = g.expr(t, depth).text
		case p.kind >= kindSlice:
			args[i] = g.lent(p)
		default:
			args[i] = g.expr(p, depth).text
		}
	}
	g.bound = bound
	return name + "(" + strings.Join(args, ", ") + ")"
}

// resultOf returns the type of a result of f, which was just called.
func (g *generator) resultOf(f *function, i int) *typ {
	if f.results[i] == f.open {
		return g.bound
	}
	return f.results[i]
}
