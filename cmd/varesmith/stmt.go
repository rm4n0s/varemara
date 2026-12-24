package main

import (
	"fmt"
	"strings"
)

// body writes up to n statements, and prints a value after each few.
func (g *generator) body(n int) {
	for range n {
		if g.left <= 0 || g.work >= g.limit {
			break
		}
		g.left--
		g.work += g.times
		// A statement with others inside gets a part of the ones that are left:
		// otherwise a program is often one "if" whose condition is false.
		rest := g.left
		if g.indent == 1 {
			g.left = min(g.left, g.between(2, 14))
		}
		inside := g.left
		g.stmt()
		g.left = rest - (inside - g.left)
		if g.oneIn(5) || g.indent == 1 && g.oneIn(3) {
			g.print()
		}
	}
	if g.work >= g.limit && g.fn == nil {
		g.left = 0 // the program has enough to do
	}
}

// block writes up to n statements between "{" and "}", which its caller writes,
// and adds the variables of the block to the sum at its end.
func (g *generator) block(n int) {
	outer, locals := len(g.scope), len(g.locals)
	g.indent++
	g.body(n)
	g.finish(outer)
	g.indent--
	g.scope, g.locals = g.scope[:outer], g.locals[:locals]
}

// deep reports whether the statement stands in enough others.
func (g *generator) deep() bool { return g.indent > 5 }

func (g *generator) stmt() {
	if g.oneIn(3) && g.otherStmt() {
		return
	}
	switch n := g.below(24); {
	case n < 5:
		g.declare()
	case n < 12:
		g.assign()
	case n < 13:
		g.swap()
	case n < 15:
		g.callStmt()
	case g.deep():
		g.assign()
	case n < 18:
		g.ifStmt()
	case n < 21:
		g.forStmt()
	case n < 23:
		g.switchStmt()
	default:
		g.linef("{")
		g.block(g.between(1, 4))
		g.linef("}")
	}
}

// declare writes the declaration of a variable.
func (g *generator) declare() {
	v := &variable{name: g.name("v"), t: g.anyType()}
	switch e := g.expr(v.t, 3); {
	case g.oneIn(5):
		g.linef("var %s %s", v.name, v.t.name)
	case g.oneIn(3):
		g.linef("var %s %s = %s", v.name, v.t.name, e.text)
	default:
		g.linef("%s := %s", v.name, e.text)
	}
	g.scope = append(g.scope, v)
}

// place returns something of the type t that can be assigned to.
func (g *generator) place(t *typ) string {
	var list []string
	for _, v := range g.scope {
		// What a fixed variable leads to is another place than the variable.
		if !v.fixed || v.t.kind >= kindSlice && v.t != t {
			g.parts(v.name, v.t, t, 1, true, &list)
		}
	}
	if !g.pure || g.fn == nil {
		for _, v := range g.globals {
			if !v.fixed {
				g.parts(v.name, v.t, t, 1, true, &list)
			}
		}
	}
	if len(list) == 0 {
		return ""
	}
	return pick(&g.source, list)
}

// assign writes an assignment to a variable or to a part of one.
func (g *generator) assign() {
	t := g.anyType()
	x := g.place(t)
	if x == "" {
		g.declare()
		return
	}
	switch {
	case t.kind != kindInt || g.oneIn(2):
		g.linef("%s = %s", x, g.expr(t, 3).text)
	case g.oneIn(4):
		g.linef("%s%s", x, pick(&g.source, []string{"++", "--"}))
	case g.oneIn(4):
		g.linef("%s %s %s", x, pick(&g.source, []string{"/=", "%="}), g.divisor(t, 2))
	case g.oneIn(4):
		g.linef("%s %s %s", x, pick(&g.source, []string{"<<=", ">>="}), g.count(t, 2))
	default:
		g.linef("%s %s %s", x, pick(&g.source, []string{"+=", "-=", "*=", "&=", "|=", "^=", "&^="}), g.expr(t, 2).text)
	}
}

// swap writes an assignment to several places at once.
func (g *generator) swap() {
	var left, right []string
	for range g.between(2, 3) {
		t := g.anyType()
		if x := g.place(t); x != "" {
			left, right = append(left, x), append(right, g.expr(t, 2).text)
		}
	}
	if len(left) == 0 {
		g.declare()
		return
	}
	g.linef("%s = %s", strings.Join(left, ", "), strings.Join(right, ", "))
}

// callStmt writes a call as a statement of its own, with a variable for each
// result.
func (g *generator) callStmt() {
	var list []*function
	for _, f := range g.callables() {
		if (len(f.results) != 1 || f.cant || g.oneIn(6)) && g.affords(f) && g.reaches(f) {
			list = append(list, f)
		}
	}
	if len(list) == 0 {
		g.assign()
		return
	}
	f := pick(&g.source, list)
	if f.cant {
		g.tryCall(f)
		return
	}
	call := g.callOf(f, nil, 2)
	if len(f.results) == 0 {
		g.linef("%s", call)
		return
	}
	names := make([]string, len(f.results))
	for i := range names {
		names[i] = "_"
		if i == 0 || !g.oneIn(4) {
			v := &variable{name: g.name("v"), t: g.resultOf(f, i)}
			names[i] = v.name
			g.scope = append(g.scope, v)
		}
	}
	g.linef("%s := %s", strings.Join(names, ", "), call)
}

func (g *generator) ifStmt() {
	g.linef("if %s {", g.expr(boolType, 3).text)
	g.arm()
	for g.oneIn(4) {
		g.linef("} else if %s {", g.expr(boolType, 2).text)
		g.arm()
	}
	if g.oneIn(2) {
		g.linef("} else {")
		g.arm()
	}
	g.linef("}")
}

// arm writes the statements of one side of a choice. Some leave the loop or the
// function.
func (g *generator) arm() {
	g.block(g.between(1, 4))
	if !g.oneIn(8) {
		return
	}
	g.indent++
	switch {
	case len(g.loops) > 0 && !g.oneIn(4):
		// Without a label it is the innermost loop, or the switch around this.
		label := pick(&g.source, g.loops)
		g.linef("%s", strings.TrimSpace(pick(&g.source, []string{"break", "continue"})+" "+label))
	case g.fn != nil && len(g.fn.tags) > 0 && g.oneIn(2):
		g.fail(pick(&g.source, g.fn.tags))
	case g.fn != nil:
		if len(g.fn.results) == 0 {
			g.linef("return")
		} else {
			g.ret()
		}
	}
	g.indent--
}

// forStmt writes a loop that ends: it counts to a constant, and nothing assigns
// to its counter.
func (g *generator) forStmt() {
	n := pick(&g.source, []int{0, 1, 2, 3, 5, 8, 10, 17})
	if g.work+g.times*n*4 > g.limit {
		g.assign()
		return
	}
	label := ""
	if g.oneIn(5) {
		label = g.name("L")
	}
	var counter *variable
	head := ""
	switch g.below(4) {
	case 0:
		head = fmt.Sprintf("for range %d {", n)
	case 1:
		counter = &variable{name: g.name("i"), t: intType, fixed: true}
		head = fmt.Sprintf("for %s := range %d {", counter.name, n)
	case 2:
		t := pick(&g.source, ints)
		counter = &variable{name: g.name("i"), t: t, fixed: true}
		head = fmt.Sprintf("for %[1]s := %[2]s(0); %[1]s < %[3]d; %[1]s++ {", counter.name, t.name, n)
	default:
		t := pick(&g.source, ints)
		counter = &variable{name: g.name("i"), t: t, fixed: true}
		step := g.between(1, 3)
		head = fmt.Sprintf("for %[1]s := %[2]s(%[3]d); %[1]s > 0; %[1]s -= %[4]d {", counter.name, t.name, n*step, step)
	}
	if label != "" {
		// A label that nothing goes to is a mistake: the first statement of the
		// loop may go there.
		g.linef("%s:", label)
	}
	g.linef("%s", head)
	outer, times := len(g.scope), g.times
	if counter != nil {
		g.scope = append(g.scope, counter)
	}
	g.times *= max(n, 1)
	g.loops = append(g.loops, label)
	if label != "" {
		g.linef("\tif %s {", g.expr(boolType, 1).text)
		g.linef("\t\t%s %s", pick(&g.source, []string{"break", "continue"}), label)
		g.linef("\t}")
	}
	if counter != nil {
		g.linef("\tmix(uint64(%s))", counter.name) // a variable that nothing uses is a mistake
	}
	g.block(g.between(1, 5))
	g.loops = g.loops[:len(g.loops)-1]
	g.scope, g.times = g.scope[:outer], times
	g.linef("}")
}

// switchStmt writes a switch over a number, or one whose cases are conditions.
func (g *generator) switchStmt() {
	if g.oneIn(3) {
		g.linef("switch {")
		for range g.between(1, 4) {
			g.linef("case %s:", g.operand(boolType, 2).text)
			g.block(g.between(1, 3))
		}
	} else {
		t := pick(&g.source, ints)
		x := g.operand(t, 1).text
		small := g.oneIn(2) // so that a case is often the right one
		if small {
			x = fmt.Sprintf("(%s & 3)", x)
		}
		g.linef("switch %s {", x)
		seen := map[string]bool{}
		for range g.between(1, 4) {
			var list []string
			for range g.between(1, 3) {
				n := g.number(t)
				if small {
					n = fmt.Sprint(g.below(4))
				}
				if !seen[n] {
					seen[n] = true
					list = append(list, n)
				}
			}
			if len(list) == 0 {
				continue
			}
			g.linef("case %s:", strings.Join(list, ", "))
			g.block(g.between(1, 3))
		}
	}
	if g.oneIn(2) {
		g.linef("default:")
		g.block(g.between(1, 3))
	}
	g.linef("}")
}

// print writes some of the variables.
func (g *generator) print() {
	args := []string{fmt.Sprintf("%q", fmt.Sprintf("p%d", g.names))}
	for range g.between(1, 3) {
		t := g.scalar()
		if e := g.read(t, 1); e.text != "" {
			args = append(args, g.printed(e.text, t))
		}
	}
	g.linef("println(%s)", strings.Join(args, ", "))
}
