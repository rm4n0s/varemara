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
	return expr{t.name + "(" + g.number(t) + ")", true}
}

// expr returns an expression of the type t with operations nested up to depth.
func (g *generator) expr(t *typ, depth int) expr {
	if depth > 0 && !g.oneIn(5) {
		var e expr
		switch t.kind {
		case kindInt:
			e = g.intExpr(t, depth-1)
		case kindBool:
			e = g.boolExpr(depth - 1)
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
	if t.kind == kindBool {
		return expr{"(some != 0)", false}
	}
	return expr{t.name + "(some)", false}
}

// read returns a variable of the type t, or a part of one, or nothing when
// there is none.
func (g *generator) read(t *typ, depth int) expr {
	var list []string
	for _, v := range g.visible() {
		g.parts(v.name, v.t, t, min(depth, 1), &list)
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
// index is an expression of the given depth.
func (g *generator) parts(x string, of, t *typ, depth int, list *[]string) {
	if of == t {
		*list = append(*list, x)
		return
	}
	switch of.kind {
	case kindStruct:
		for _, f := range of.fields {
			g.parts(x+"."+f.name, f.t, t, depth, list)
		}
	case kindArray:
		if of.has(t) {
			g.parts(x+"["+g.index(of.n, depth)+"]", of.elem, t, depth, list)
		}
	}
}

// has reports whether a part of a value of the type t has the type u.
func (t *typ) has(u *typ) bool {
	if t == u {
		return true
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
		return expr{pick(&g.source, []string{"-", "^"}) + g.inside(g.operand(t, depth)), false}
	case 11, 12, 13:
		return expr{t.name + "(" + g.operand(pick(&g.source, ints), depth).text + ")", false}
	case 14:
		return expr{fmt.Sprintf("%s(%s, %s)", pick(&g.source, []string{"min", "max"}), g.operand(t, depth).text, g.expr(t, depth).text), false}
	}
	return g.call(t, depth)
}

// inside returns an operand with a sign in front of it in parentheses.
func (g *generator) inside(e expr) string {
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
	switch g.below(12) {
	case 0, 1, 2:
		return expr{fmt.Sprintf("(%s %s %s)", g.operand(boolType, depth).text, pick(&g.source, []string{"&&", "||"}), g.expr(boolType, depth).text), false}
	case 3:
		return expr{"!" + g.operand(boolType, depth).text, false}
	case 4:
		t := g.anyType()
		op := pick(&g.source, []string{"==", "!="})
		return expr{fmt.Sprintf("(%s %s %s)", g.compared(t, depth), op, g.compared(t, depth)), false}
	case 5:
		return g.call(boolType, depth)
	}
	t := pick(&g.source, ints)
	op := pick(&g.source, []string{"==", "!=", "<", "<=", ">", ">="})
	return expr{fmt.Sprintf("(%s %s %s)", g.operand(t, depth).text, op, g.expr(t, depth).text), false}
}

// compared returns one side of a comparison. A composite literal stands in
// parentheses, since a "{" may start a block there.
func (g *generator) compared(t *typ, depth int) string {
	if t.isScalar() {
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
	for _, f := range g.funcs {
		if len(f.results) == 1 && f.results[0] == t && g.affords(f) {
			list = append(list, f)
		}
	}
	if len(list) == 0 {
		return expr{}
	}
	return expr{g.callOf(pick(&g.source, list), depth), false}
}

// affords reports whether a call of f here stays within the work that the
// function may do.
func (g *generator) affords(f *function) bool { return g.work+g.times*(f.work+1) <= g.limit }

func (g *generator) callOf(f *function, depth int) string {
	g.work += g.times * (f.work + 1)
	args := make([]string, len(f.params))
	for i, t := range f.params {
		args[i] = g.expr(t, depth).text
	}
	return f.name + "(" + strings.Join(args, ", ") + ")"
}
