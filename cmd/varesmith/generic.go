package main

// openTypes is the constraint of the type parameter of a generic function.
const openTypes = "int8 | int16 | int32 | int64 | uint8 | uint16 | uint32 | uint64 | int | uint"

// shape decides what kind of function f is: a method, a generic one, one that can
// fail.
func (g *generator) shape(f *function) {
	switch {
	case g.has("methods") && len(g.structs) > 0 && g.oneIn(3):
		f.recv = pick(&g.source, g.structs)
		// Go leaves open whether a call or the variable beside it comes first.
		f.byPtr = !g.pure && g.oneIn(2)
		g.receiver(f)
	case g.has("generics") && g.oneIn(3):
		f.open = &typ{name: "T", bits: 8, open: true}
	}
	if g.has("errors") && g.oneIn(2) {
		g.tags(f)
	}
}

// receiver puts the receiver of f into the scope.
func (g *generator) receiver(f *function) {
	if f.byPtr {
		g.owned("r", g.typeOf(kindPointer, f.recv, nil))
		return
	}
	g.enter(&variable{name: "r", t: f.recv})
}

// stackStmt uses a generic type with memory of its own.
func (g *generator) stackStmt() bool {
	if !g.has("generics") || g.pure {
		return false
	}
	g.uses["Stack"] = true
	t := g.anyType()
	x := g.name("s")
	g.work += 20 * g.times
	g.linef("var %s Stack[%s]", x, t.name)
	g.linef("defer %s.Free()", x)
	for range g.between(0, 3) {
		g.linef("%s.Push(%s)", x, g.expr(t, 2).text)
	}
	for range g.between(1, 2) {
		v := &variable{name: g.name("v"), t: t}
		g.linef("%s := %s.Pop()", v.name, x)
		g.enter(v)
	}
	return true
}
