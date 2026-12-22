package main

import (
	"fmt"
	"strings"
)

// step returns the name that f has in a route.
func (f *function) step() string {
	if f.recv != nil {
		return f.recv.name + "." + f.name
	}
	return f.name
}

// tags gives f the names of what it cannot do.
func (g *generator) tags(f *function) {
	f.cant = true
	for range g.between(1, 2) {
		f.tags = append(f.tags, g.name("T"))
	}
}

// failures writes a condition for each tag of f, under which f fails.
func (g *generator) failures(f *function) {
	for _, tag := range f.tags {
		g.linef("if %s && %s {", g.operand(boolType, 1).text, g.operand(boolType, 1).text)
		g.indent++
		g.fail(tag)
		g.indent--
		g.linef("}")
	}
}

// fail writes the statement that makes an error.
func (g *generator) fail(tag string) {
	var pairs strings.Builder
	for _, key := range []string{"a", "b"}[:g.below(3)] {
		t := g.scalar()
		if t.kind == kindComplex {
			t = intType // which metadata does not have
		}
		fmt.Fprintf(&pairs, ", %s: %s", key, g.operand(t, 1).text)
	}
	g.linef("fail %s(%q%s)", tag, "it is "+tag, pairs.String())
}

// tryCall writes a call of a function that can fail, and what looks at its
// error.
func (g *generator) tryCall(f *function) {
	call := g.callOf(f, nil, 2)
	var names []string
	var results []*variable
	for i := range f.results {
		v := &variable{name: g.name("v"), t: g.resultOf(f, i)}
		names, results = append(names, v.name), append(results, v)
	}
	left := func(err string) string { return strings.Join(append(names, err), ", ") }
	switch {
	case g.fn != nil && g.fn.cant && g.oneIn(3):
		if len(names) == 0 {
			g.linef("try %s", call)
			return
		}
		g.linef("%s := try %s", strings.Join(names, ", "), call)
	case g.oneIn(8):
		op := ":="
		if len(names) == 0 {
			op = "="
		}
		g.linef("%s %s %s", left("_"), op, call)
	default:
		err := g.name("e")
		g.linef("%s := %s", left(err), call)
		g.look(err, f)
	}
	for _, v := range results {
		g.enter(v)
	}
}

// look writes statements that print what an error holds.
func (g *generator) look(err string, f *function) {
	if !f.local && len(f.tags) > 0 && g.oneIn(4) && !g.deep() {
		g.linef("switch %s {", err)
		g.linef("case nil:")
		g.block(1)
		for _, tag := range f.tags {
			g.linef("case %s.%s:", f.step(), tag)
			g.linef("\tprintln(%q, %s.Message)", tag, err)
			g.block(1)
		}
		g.linef("default:")
		g.linef("\tprintln(\"another\", string(%s.Route()))", err)
		g.linef("}")
		return
	}
	g.linef("if %s != nil {", err)
	g.indent++
	g.linef("println(\"error\", string(%[1]s.Route()), %[1]s.Tag.Name, %[1]s.Tag.Func)", err)
	switch g.below(4) {
	case 0:
		g.linef("for _, k := range %s.Keys() {", err)
		g.linef("\tprintln(k)")
		g.linef("}")
	case 1:
		if !f.local && len(f.tags) > 0 {
			g.linef("println(%s.HasRoute(route(%q)))", err, f.step()+"."+pick(&g.source, f.tags))
		}
	case 2:
		if f.iface != nil && len(f.tags) > 0 {
			g.linef("println(%s.Tag == %s.%s.%s)", err, f.iface.t.name, f.method, f.tags[0])
		}
	}
	for _, key := range []string{"a", "b"} {
		get, x := pick(&g.source, []string{"Int", "Int", "Bool", "String", "Float"}), "x"
		if get == "Float" {
			x = g.bits(x, float64Type)
		}
		g.linef("if x, ok := %s.%s(%q); ok {", err, get, key)
		g.linef("\tprintln(%q, %s)", key, x)
		g.linef("}")
	}
	if g.fn != nil && g.fn.cant && g.oneIn(3) {
		g.linef("fail %s", err)
	}
	g.indent--
	g.linef("}")
}
