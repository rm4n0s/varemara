package main

import "fmt"

// Things that own memory are variables of a block, with a deferred free on the
// next line. A slice and a dynamic array always have an element, so that an index
// is held inside them with a remainder.

// The most elements that a program puts into a dynamic array or a map.
const mostElements = 24

// typeOf returns the type of a slice, a dynamic array, a pointer or a map: the
// same one each time.
func (g *generator) typeOf(kind kind, elem, key *typ) *typ {
	name := ""
	switch kind {
	case kindSlice:
		name = "[]" + elem.name
	case kindDynamic:
		name = "[dynamic]" + elem.name
	case kindPointer:
		name = "*" + elem.name
	case kindMap:
		name = "map[" + key.name + "]" + elem.name
	}
	if g.made[name] == nil {
		g.made[name] = &typ{kind: kind, name: name, elem: elem, key: key}
	}
	return g.made[name]
}

// keyType returns the type of the keys of a map. (A NaN would be a key that is
// never found again.)
func (g *generator) keyType() *typ {
	if g.has("strings") && g.oneIn(3) {
		return stringType
	}
	return pick(&g.source, scalars)
}

// paramType returns the type of a parameter: one of any, or a view of something
// that the caller has.
func (g *generator) paramType(any func() *typ) *typ {
	switch g.below(12) {
	case 0:
		if g.has("slices") {
			return g.typeOf(kindSlice, g.anyType(), nil)
		}
	case 1:
		if g.has("pointers") && len(g.structs) > 0 {
			return g.typeOf(kindPointer, pick(&g.source, g.structs), nil)
		}
	case 2:
		if g.has("maps") {
			return g.typeOf(kindMap, g.anyType(), g.keyType())
		}
	case 3:
		if g.has("closures") {
			return funcType
		}
	case 4:
		if len(g.ifaces) > 0 {
			return pick(&g.source, g.ifaces).t
		}
	}
	return any()
}

// lent returns an argument for a parameter of a type that paramType gives.
func (g *generator) lent(t *typ) string {
	var list []string
	for _, v := range g.scope {
		if v.t == t {
			list = append(list, v.name)
		}
		if t.kind == kindSlice && !g.steady && v.t.kind == kindDynamic && v.t.elem == t.elem {
			list = append(list, v.name+"[:]")
		}
	}
	if t.kind == kindSlice {
		for _, v := range g.scope {
			if v.t.kind == kindArray && v.t.elem == t.elem {
				list = append(list, v.name+g.bounds(v.t.n))
			}
		}
	}
	if len(list) > 0 && !g.oneIn(4) {
		return pick(&g.source, list)
	}
	switch t.kind {
	case kindSlice:
		return g.sliceLiteral(t)
	case kindPointer:
		if x := g.address(t.elem); x != "" {
			return "&" + x
		}
		return "&" + g.literal(t.elem)
	case kindMap:
		if len(list) > 0 && !g.oneIn(3) {
			return pick(&g.source, list)
		}
		return "nil" // an assignment to it is a panic
	case kindFunc:
		return fmt.Sprintf("func(a int) int { return a * %d }", g.between(2, 9))
	}
	return g.boxed(g.ifaceOf(t))
}

// bounds returns the bounds of a slice expression for an array with n elements:
// at least one is left.
func (g *generator) bounds(n int) string {
	low := g.below(n)
	high := g.between(low+1, n)
	switch g.below(4) {
	case 0:
		return "[:]"
	case 1:
		return fmt.Sprintf("[%d:]", low)
	case 2:
		return fmt.Sprintf("[:%d]", high)
	}
	return fmt.Sprintf("[%d:%d]", low, high)
}

func (g *generator) sliceLiteral(t *typ) string {
	text := t.name + "{" + g.expr(t.elem, 1).text
	for range g.below(4) {
		text += ", " + g.expr(t.elem, 1).text
	}
	return text + "}"
}

// address returns a place of the type t whose address stays the same while the
// block runs, or nothing.
func (g *generator) address(t *typ) string {
	was := g.steady
	g.steady = true
	x := g.place(t)
	g.steady = was
	return x
}

// free writes the deferred free of x. In an arena, that gives the memory back
// too.
func (g *generator) free(x string) {
	if !g.arena || g.oneIn(2) {
		g.linef("defer free(%s)", x)
	}
}

// owned puts a variable into the scope that nothing assigns to.
func (g *generator) owned(name string, t *typ) {
	g.enter(&variable{name: name, t: t, fixed: true})
}

// rest returns an expression for a place inside of x, which has an element.
func (g *generator) rest(x string) string {
	return fmt.Sprintf("uint(%s)%%uint(len(%s))", g.operand(pick(&g.source, ints), 1).text, x)
}

// find returns a variable of a kind, or nil.
func (g *generator) find(kinds ...kind) *variable {
	var list []*variable
	for _, v := range g.scope {
		for _, k := range kinds {
			if v.t.kind == k {
				list = append(list, v)
			}
		}
	}
	if len(list) == 0 {
		return nil
	}
	return pick(&g.source, list)
}

// sliceStmt declares a slice, or does something with one.
func (g *generator) sliceStmt() bool {
	if !g.has("slices") {
		return false
	}
	v := g.find(kindSlice)
	if v == nil || g.oneIn(3) {
		t := g.typeOf(kindSlice, g.anyType(), nil)
		x := g.name("s")
		switch g.below(3) {
		case 0:
			g.linef("%s := %s", x, g.sliceLiteral(t))
		case 1:
			if v == nil {
				return false
			}
			t = v.t
			if g.oneIn(2) {
				g.linef("%s := %s[%s:]", x, v.name, g.rest(v.name))
			} else {
				g.linef("%s := %s[:1+%s]", x, v.name, g.rest(v.name))
			}
		default:
			g.work += 10 * g.times
			g.linef("%s := make(%s, %d)", x, t.name, g.between(1, 12))
			g.free(x)
			if g.oneIn(2) {
				i := g.name("i")
				g.linef("for %s := range %s {", i, x)
				g.linef("\t%s[%s] = %s", x, i, g.expr(t.elem, 1).text)
				g.linef("}")
			}
		}
		g.owned(x, t)
		return true
	}
	switch g.below(8) {
	case 0:
		g.linef("clear(%s)", v.name)
	case 1, 2:
		w := g.lent(v.t)
		g.linef("mix(uint64(copy(%s[%s:], %s)))", v.name, g.rest(v.name), w)
	case 3:
		if g.oneIn(4) { // often outside
			g.linef("mix(uint64(len(%s[%s:])))", v.name, g.operand(intType, 0).text)
			return true
		}
		return g.rangeStmt(v)
	case 4, 5:
		return g.rangeStmt(v)
	default:
		g.linef("%s[%s] = %s", v.name, g.rest(v.name), g.expr(v.t.elem, 2).text)
	}
	return true
}

// rangeStmt writes a loop over a slice, a dynamic array or a map.
func (g *generator) rangeStmt(v *variable) bool {
	if g.deep() || g.work+g.times*mostElements*4 > g.limit {
		return false
	}
	k, e := g.name("i"), g.name("v")
	key := intType
	if v.t.kind == kindMap {
		key = v.t.key
	}
	g.linef("for %s, %s := range %s {", k, e, v.name)
	outer, times, busy := len(g.scope), g.times, v.busy
	v.busy = true
	g.times *= mostElements
	g.loops = append(g.loops, "")
	g.indent++
	g.mix(k, key)
	g.mix(e, v.t.elem)
	g.indent--
	g.scope = append(g.scope, &variable{name: k, t: key, fixed: true}, &variable{name: e, t: v.t.elem})
	g.block(g.between(1, 3))
	g.loops = g.loops[:len(g.loops)-1]
	g.scope, g.times, v.busy = g.scope[:outer], times, busy
	g.linef("}")
	return true
}

// dynamicStmt declares a dynamic array, or changes one.
func (g *generator) dynamicStmt() bool {
	if !g.has("dynamic") {
		return false
	}
	v := g.find(kindDynamic)
	if v == nil || g.oneIn(4) {
		t := g.typeOf(kindDynamic, g.anyType(), nil)
		x := g.name("d")
		g.work += 10 * g.times
		if g.oneIn(3) {
			g.linef("%s := make(%s, %d)", x, t.name, g.between(1, 9))
			g.free(x)
		} else {
			g.linef("var %s %s", x, t.name)
			g.free(x)
			g.linef("%s = append(%s, %s)", x, x, g.expr(t.elem, 1).text)
		}
		g.owned(x, t)
		return true
	}
	// A function literal may run while a view of the array is in use.
	still := v.busy || g.literals > 0
	switch g.below(8) {
	case 0, 1, 2:
		if still {
			return false
		}
		more := g.expr(v.t.elem, 2).text
		if g.oneIn(3) {
			more += ", " + g.expr(v.t.elem, 1).text
		} else if g.has("slices") && g.oneIn(3) {
			more = g.lent(g.typeOf(kindSlice, v.t.elem, nil)) + "..."
		}
		g.linef("if len(%s) < %d {", v.name, mostElements/2)
		g.linef("\t%s = append(%s, %s)", v.name, v.name, more)
		g.linef("}")
	case 3:
		if still {
			return false
		}
		g.linef("%[1]s = %[1]s[:1+%[2]s]", v.name, g.rest(v.name))
	case 4:
		g.linef("clear(%s)", v.name)
	case 5:
		return g.rangeStmt(v)
	default:
		g.linef("%s[%s] = %s", v.name, g.rest(v.name), g.expr(v.t.elem, 2).text)
	}
	return true
}

// mapStmt declares a map, or does something with one.
func (g *generator) mapStmt() bool {
	if !g.has("maps") {
		return false
	}
	v := g.find(kindMap)
	if v == nil || g.oneIn(4) {
		t := g.typeOf(kindMap, g.anyType(), g.keyType())
		x := g.name("m")
		g.work += 10 * g.times
		g.linef("%s := make(%s)", x, t.name)
		g.free(x)
		g.linef("%s[%s] = %s", x, g.expr(t.key, 1).text, g.expr(t.elem, 1).text)
		g.owned(x, t)
		return true
	}
	key := g.expr(v.t.key, 1).text
	switch g.below(8) {
	case 0, 1, 2:
		if v.busy {
			return false
		}
		// (A parameter may be nil, and an assignment to that is a panic.)
		g.linef("if n := len(%s); n > 0 && n < %d {", v.name, mostElements)
		if v.t.elem.kind == kindInt && g.oneIn(2) {
			g.linef("\t%s[%s] %s %s", v.name, key, pick(&g.source, []string{"+=", "^=", "*="}), g.expr(v.t.elem, 1).text)
		} else {
			g.linef("\t%s[%s] = %s", v.name, key, g.expr(v.t.elem, 2).text)
		}
		g.linef("}")
	case 3:
		if v.busy {
			return false
		}
		if g.oneIn(2) {
			g.linef("%s[%s] = %s", v.name, key, g.literal(v.t.elem))
			return true
		}
		g.linef("delete(%s, %s)", v.name, key)
	case 4:
		if v.busy || !g.oneIn(4) {
			return false
		}
		g.linef("clear(%s)", v.name)
	case 5:
		return g.rangeStmt(v)
	default:
		x, ok := &variable{name: g.name("v"), t: v.t.elem}, &variable{name: g.name("v"), t: boolType}
		g.linef("%s, %s := %s[%s]", x.name, ok.name, v.name, key)
		g.scope = append(g.scope, x, ok)
	}
	return true
}

// pointerStmt declares a pointer to a variable that lives as long.
func (g *generator) pointerStmt() bool {
	if !g.has("pointers") {
		return false
	}
	t := g.anyType()
	x := g.address(t)
	if x == "" {
		return false
	}
	p := g.name("a")
	g.linef("%s := &%s", p, x)
	g.owned(p, g.typeOf(kindPointer, t, nil))
	return true
}

// newStmt takes a block of memory and gives it back.
func (g *generator) newStmt() bool {
	if !g.has("memory") && !g.arena {
		return false
	}
	g.work += 5 * g.times
	t := g.anyType()
	p := g.name("a")
	if g.has("strings") && g.oneIn(4) {
		g.uses["strings"], g.uses["sum"] = true, true
		g.linef("%s := strings.Clone(%s)", p, g.expr(stringType, 2).text)
		g.free(p)
		g.linef("mix(sum(%s))", p) // no other variable gets it: it would be gone
		return true
	}
	if g.oneIn(4) && !g.deep() {
		g.linef("{")
		g.linef("\t%s := new(%s)", p, t.name)
		g.linef("\t*%s = %s", p, g.expr(t, 2).text)
		g.indent++
		g.mix("(*"+p+")", t)
		g.indent--
		g.linef("\tfree(%s)", p)
		g.linef("}")
		return true
	}
	if g.oneIn(4) {
		g.linef("%s := new(%s, context.temp)", p, t.name)
	} else {
		g.linef("%s := new(%s)", p, t.name)
		g.free(p)
	}
	if !g.oneIn(3) {
		g.linef("*%s = %s", p, g.expr(t, 2).text)
	}
	g.owned(p, g.typeOf(kindPointer, t, nil))
	return true
}

// arenaOf lets a function take its memory from an arena, which is gone when the
// function ends: an error must not leave it.
func (g *generator) arenaOf(f *function) {
	if !g.has("arenas") || f != nil && f.cant || !g.oneIn(4) {
		return
	}
	g.uses["mem"] = true
	x := g.name("a")
	g.work += 10
	g.linef("%s := mem.NewArena(%d)", x, pick(&g.source, []int{64, 1000, 4096}))
	g.linef("defer %s.Destroy()", x)
	g.linef("context.allocator = %s.Allocator()", x)
	g.arena = true
}

// deferStmt writes a call that runs when the block ends.
func (g *generator) deferStmt() bool {
	if !g.has("defer") {
		return false
	}
	switch g.below(3) {
	case 0:
		t := g.scalar()
		g.linef("defer println(%q, %s)", g.name("q"), g.printed(g.operand(t, 1).text, t))
		return true
	case 1:
		var list []*function
		for _, f := range g.callables() {
			if !f.cant && f.iface == nil && g.affords(f) && g.reaches(f) {
				list = append(list, f)
			}
		}
		if len(list) == 0 {
			return false
		}
		was := g.steady
		g.steady = true // a view would be of what the array was here
		call := g.callOf(pick(&g.source, list), nil, 1)
		g.steady = was
		g.linef("defer %s", call)
		return true
	}
	if g.deep() || g.work+g.times*innerWork > g.limit {
		return false
	}
	f := &function{}
	g.linef("defer func() {")
	g.literalBody(f, len(g.scope), g.between(1, 3))
	g.linef("}()")
	g.work += g.times * f.work
	return true
}
