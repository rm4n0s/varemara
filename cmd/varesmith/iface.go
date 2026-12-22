package main

import (
	"fmt"
	"strings"
)

// innerWork is how much a function literal does at most.
const innerWork = 300

// funcType is the type of the function values that are passed to functions.
var funcType = &typ{kind: kindFunc, name: "func(int) int"}

// An iface is an interface type of the program.
type iface struct {
	t       *typ
	methods []*function
	impl    []*typ
	byValue map[*typ]bool // no method of the type has a pointer receiver
}

// implements reports whether *t has the methods of the interface: its own, or
// those of the struct that it embeds.
func (i *iface) implements(t *typ) bool {
	for _, s := range i.impl {
		if s == t {
			return true
		}
	}
	return len(t.fields) > 0 && t.fields[0].embedded && i.implements(t.fields[0].t)
}

func (g *generator) ifaceOf(t *typ) *iface {
	for _, i := range g.ifaces {
		if i.t == t {
			return i
		}
	}
	panic("varesmith: " + t.name + " is no interface")
}

// interfaceTypes declares the interfaces and the methods that satisfy them.
func (g *generator) interfaceTypes() {
	if !g.has("interfaces") {
		return
	}
	if len(g.structs) == 0 {
		g.structType()
	}
	for range g.between(1, 2) {
		i := &iface{t: &typ{kind: kindInterface, name: g.name("I")}, byValue: map[*typ]bool{}}
		for range g.between(1, 2) {
			m := &function{name: g.name("m")}
			for range g.below(4) {
				m.params = append(m.params, g.anyType())
			}
			for range g.below(3) {
				m.results = append(m.results, g.anyType())
			}
			if g.has("errors") && g.oneIn(2) {
				g.tags(m)
			}
			i.methods = append(i.methods, m)
		}
		g.linef("")
		g.linef("type %s interface {", i.t.name)
		for _, m := range i.methods {
			params := make([]string, len(m.params))
			for k, t := range m.params {
				params[k] = fmt.Sprintf("a%d %s", k, t.name)
			}
			g.linef("\t%s", strings.TrimSpace(fmt.Sprintf("%s(%s) %s", m.name, strings.Join(params, ", "), g.result(m))))
		}
		g.linef("}")
		for _, s := range g.structs {
			if len(i.impl) > 0 && g.oneIn(3) {
				continue
			}
			i.byValue[s] = true
			for _, m := range i.methods {
				f := &function{name: m.name, recv: s, byPtr: g.oneIn(2), results: m.results, shared: true}
				// A method that cannot fail satisfies one that can.
				if m.cant && (len(i.impl) == 0 || !g.oneIn(3)) {
					f.cant, f.tags = true, m.tags
				}
				g.start(f, functionWork)
				g.receiver(f)
				var params []string
				for _, t := range m.params {
					params = append(params, g.param(f, t))
				}
				g.write(f, params)
				m.work = max(m.work, f.work)
				i.byValue[s] = i.byValue[s] && !f.byPtr
			}
			i.impl = append(i.impl, s)
		}
		g.ifaces = append(g.ifaces, i)
	}
}

// callable adds the functions that a variable holds to those that may be called.
func (g *generator) callable(v *variable) {
	switch v.t.kind {
	case kindInterface:
		i := g.ifaceOf(v.t)
		for _, m := range i.methods {
			g.locals = append(g.locals, &function{name: v.name + "." + m.name, method: m.name, params: m.params, results: m.results, cant: m.cant, tags: m.tags, work: m.work, local: true, iface: i})
		}
	case kindFunc:
		if v.t == funcType {
			g.locals = append(g.locals, &function{name: v.name, params: []*typ{intType}, results: []*typ{intType}, work: innerWork, local: true})
		}
	}
}

// callables returns the functions that a statement may call.
func (g *generator) callables() []*function {
	return append(append([]*function{}, g.funcs...), g.locals...)
}

// reaches reports whether there is a receiver for f.
func (g *generator) reaches(f *function) bool { return !f.byPtr || g.address(f.recv) != "" }

// calleeOf returns what stands in front of the arguments of a call of f.
func (g *generator) calleeOf(f *function) string {
	if f.recv == nil {
		return f.name
	}
	var x string
	if f.byPtr {
		x = g.address(f.recv)
		for x == "" { // reaches has found one; an index may be another now
			x = g.address(f.recv)
		}
	} else if x = g.expr(f.recv, 1).text; strings.Contains(x, "{") {
		x = "(" + x + ")"
	}
	// The method is one of the struct around the embedded one too.
	if !f.shared && g.oneIn(2) {
		x = strings.TrimSuffix(x, "."+f.recv.name)
	}
	return x + "." + f.name
}

// boxed returns a value for a variable of an interface type.
func (g *generator) boxed(i *iface) string {
	var list []string
	for _, s := range g.structs {
		if !i.implements(s) {
			continue
		}
		if x := g.address(s); x != "" {
			list = append(list, "&"+x)
		}
		if i.byValue[s] {
			list = append(list, g.expr(s, 1).text)
		}
	}
	if len(list) == 0 {
		return "&" + g.literal(i.impl[0])
	}
	return pick(&g.source, list)
}

// interfaceStmt declares a variable of an interface type, or asks one what it
// holds.
func (g *generator) interfaceStmt() bool {
	if !g.has("interfaces") {
		return false
	}
	if len(g.ifaces) == 0 || g.oneIn(3) { // the methods of the first one are being written
		return g.anyStmt()
	}
	v := g.find(kindInterface)
	if v == nil || g.oneIn(2) || g.deep() {
		i := pick(&g.source, g.ifaces)
		x := g.name("i")
		g.linef("var %s %s = %s", x, i.t.name, g.boxed(i))
		if g.oneIn(3) {
			g.linef("if %s {", g.expr(boolType, 1).text)
			g.linef("\t%s = %s", x, g.boxed(i))
			g.linef("}")
		}
		g.owned(x, i.t)
		return true
	}
	i := g.ifaceOf(v.t)
	x := g.name("x")
	g.linef("switch %s := %s.(type) {", x, v.name)
	for _, s := range g.structs {
		if i.implements(s) && !g.oneIn(4) {
			g.typeCase(x, g.typeOf(kindPointer, s, nil))
		}
	}
	g.linef("default:")
	g.linef("\tmix(bit(%s != nil))", x)
	g.linef("}")
	return true
}

// typeCase writes a case of a type switch, whose variable x has the type t in
// it.
func (g *generator) typeCase(x string, t *typ) {
	g.linef("case %s:", t.name)
	g.indent++
	g.mix(x, t)
	g.indent--
	outer := len(g.scope)
	g.enter(&variable{name: x, t: t, fixed: t.kind == kindPointer})
	g.block(g.between(1, 2))
	g.scope = g.scope[:outer]
}

// anyStmt puts a value into an "any" and takes it out.
func (g *generator) anyStmt() bool {
	t := g.anyType()
	a := g.name("a")
	g.linef("var %s any = %s", a, g.typedExpr(t))
	switch g.below(4) {
	case 0:
		x := &variable{name: g.name("v"), t: t}
		if g.oneIn(12) { // another type is a panic
			x.t = g.anyType()
		}
		g.linef("%s := %s.(%s)", x.name, a, x.t.name)
		g.enter(x)
	case 1:
		u := g.anyType()
		x, ok := &variable{name: g.name("v"), t: u}, &variable{name: g.name("v"), t: boolType}
		g.linef("%s, %s := %s.(%s)", x.name, ok.name, a, u.name)
		g.enter(x)
		g.enter(ok)
	case 2:
		if t.compares() {
			g.linef("println(%q, %s == any(%s))", a, a, g.typedExpr(t))
			return true
		}
		g.linef("_ = %s", a)
	default:
		if g.deep() {
			g.linef("_ = %s", a)
			return true
		}
		x := g.name("x")
		g.linef("switch %s := %s.(type) {", x, a)
		seen := map[*typ]bool{}
		for range g.between(1, 3) {
			if u := g.anyType(); !seen[u] {
				seen[u] = true
				g.typeCase(x, u)
			}
		}
		if !seen[t] {
			g.typeCase(x, t)
		}
		g.linef("default:")
		g.linef("\tmix(bit(%s == nil))", x)
		g.linef("}")
	}
	return true
}

// typedExpr returns an expression that has the type t also where nothing gives
// it one.
func (g *generator) typedExpr(t *typ) string {
	if t.isScalar() {
		return t.name + "(" + g.expr(t, 2).text + ")"
	}
	return g.expr(t, 2).text
}

// literalBody writes the body of a function literal, whose parameters are the
// variables of the scope from the given one on.
func (g *generator) literalBody(f *function, from, n int) {
	fn, loops, times, work, limit, locals := g.fn, g.loops, g.times, g.work, g.limit, len(g.locals)
	g.fn, g.loops, g.times, g.work, g.limit = f, nil, 1, 0, innerWork
	g.literals++
	g.indent++
	g.failures(f)
	g.body(n)
	g.finish(from)
	g.ret()
	g.indent--
	g.literals--
	f.work = g.work
	g.fn, g.loops, g.times, g.work, g.limit = fn, loops, times, work, limit
	g.scope, g.locals = g.scope[:from], g.locals[:locals]
}

// closureStmt declares a variable that holds a function.
func (g *generator) closureStmt() bool {
	if !g.has("closures") || g.deep() {
		return false
	}
	h := g.name("h")
	if g.oneIn(4) {
		if f := g.methodValue(h); f != nil {
			g.hold(h, &typ{kind: kindFunc, name: h}, f)
			return true
		}
	}
	if g.oneIn(4) {
		var list []*function
		for _, f := range g.locals {
			if f.iface == nil && !f.moves {
				list = append(list, f)
			}
		}
		if len(list) > 0 {
			f := *pick(&g.source, list)
			g.work += 5 * g.times
			g.linef("%s := clone(%s)", h, f.name)
			g.free(h)
			f.name = h
			g.hold(h, &typ{kind: kindFunc, name: h}, &f)
			return true
		}
	}
	f := &function{name: h, local: true}
	t := &typ{kind: kindFunc, name: h}
	from, start := len(g.scope), g.out.Len()
	var params []string
	if g.oneIn(2) {
		t = funcType
		params = append(params, g.param(f, intType))
		f.results = []*typ{intType}
	} else {
		for range g.below(4) {
			params = append(params, g.param(f, g.anyType()))
		}
		for range g.below(3) {
			f.results = append(f.results, g.anyType())
		}
		if g.has("errors") && g.oneIn(3) {
			g.tags(f)
		}
	}
	g.linef("%s := %s {", h, strings.TrimSpace(fmt.Sprintf("func(%s) %s", strings.Join(params, ", "), g.result(f))))
	g.literalBody(f, from, g.between(1, 5))
	g.linef("}")
	// A clone has the dynamic array as it is then, and that may move.
	text := g.out.String()[start:]
	for _, v := range g.scope {
		f.moves = f.moves || v.t.kind == kindDynamic && strings.Contains(text, v.name)
	}
	for _, l := range g.locals {
		f.moves = f.moves || l.moves && strings.Contains(text, l.name)
	}
	g.hold(h, t, f)
	return true
}

// hold puts a variable with the function f into the scope.
func (g *generator) hold(name string, t *typ, f *function) {
	g.scope = append(g.scope, &variable{name: name, t: t, fixed: true})
	g.locals = append(g.locals, f)
}

// methodValue writes the declaration of h as a method of a variable, or returns
// nil when there is none.
func (g *generator) methodValue(h string) *function {
	var list []*function
	for _, f := range g.funcs {
		if f.recv != nil && g.reaches(f) {
			list = append(list, f)
		}
	}
	if len(list) == 0 {
		return nil
	}
	f := *pick(&g.source, list)
	g.linef("%s := %s", h, g.calleeOf(&f))
	return &function{name: h, params: f.params, results: f.results, cant: f.cant, tags: f.tags, work: f.work, local: true}
}

// otherStmt writes a statement of the features that are on. It reports whether it
// has written one.
func (g *generator) otherStmt() bool {
	statements := []func() bool{
		g.textStmt, g.sliceStmt, g.sliceStmt, g.dynamicStmt, g.dynamicStmt, g.mapStmt, g.mapStmt, g.pointerStmt,
		g.newStmt, g.deferStmt, g.stackStmt, g.interfaceStmt, g.interfaceStmt, g.closureStmt, g.closureStmt,
	}
	for range 6 {
		if pick(&g.source, statements)() {
			return true
		}
	}
	return false
}

// inits writes functions that run before main.
func (g *generator) inits() {
	if !g.has("init") {
		return
	}
	for range g.between(1, 2) {
		g.start(&function{name: "init"}, functionWork)
		g.linef("")
		g.linef("func init() {")
		g.indent++
		g.body(g.between(1, 5))
		g.finish(0)
		g.indent--
		g.linef("}")
	}
}
