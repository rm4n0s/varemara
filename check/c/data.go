package c

import (
	"fmt"
	"slices"

	"github.com/rm4n0s/varemara/check/lowered"
	"github.com/rm4n0s/varemara/check/meaning"
	"github.com/rm4n0s/varemara/check/x86"
)

// nameVariables pairs the variables with the constant bytes and then with the
// variables of the lowered form, in their order. A variable may be declared
// before, without its value, when another one has its address.
func (p *program) nameVariables(r *Report) {
	type wanted struct {
		symbol string
		extern bool
		of     *lowered.Global // nil for constant bytes
	}
	var names []wanted
	for _, d := range p.low.Data {
		names = append(names, wanted{d.Name, false, nil})
	}
	for _, g := range p.low.Globals {
		if g.Extern != "" {
			names = append(names, wanted{g.Extern, true, g})
			r.outside = append(r.outside, g.Extern)
		} else {
			names = append(names, wanted{g.Name, false, g})
		}
	}
	early := map[string]*variable{}
	for _, v := range p.f.variables {
		if v.value == nil && !v.extern {
			if early[v.name] != nil {
				r.say("line %d: %s is declared twice", v.line, v.name)
			}
			early[v.name] = v
			continue
		}
		if len(names) == 0 {
			r.say("line %d: the lowered form has no variable for %s", v.line, v.name)
			return
		}
		want := names[0]
		names = names[1:]
		more := moreNames(v.name, want.of)
		switch before := early[v.name]; {
		case p.variables[v.name] != nil || p.prototypes[v.name] != nil:
			r.say("line %d: two things have the name %s", v.line, v.name)
		case v.extern != want.extern || v.extern && v.name != want.symbol:
			r.say("line %d: %s stands where the lowered form has %s", v.line, v.name, want.symbol)
		case !v.extern && !v.static && len(more) == 0 && !p.shared[v.name]:
			r.say("line %d: other files can use %s", v.line, v.name)
		case v.static && len(more) > 0:
			r.say("line %d: a C compiler may leave out %s, which others find by another name", v.line, v.name)
		case !slices.Equal(v.more, more):
			r.say("line %d: the other names of %s are given by %q, and the lowered form wants %q", v.line, v.name, v.more, more)
		case before != nil && (!sameType(before.typ, v.typ) || before.static != v.static || before.constant != v.constant):
			r.say("line %d: %s was declared with another type", v.line, v.name)
		}
		delete(early, v.name)
		p.variables[v.name] = v
		p.symbols[v.name] = want.symbol
	}
	for _, want := range names {
		r.say("the file has no variable for %s", want.symbol)
	}
	for _, v := range p.f.variables {
		if early[v.name] == v {
			r.say("line %d: %s has no value", v.line, v.name)
		}
	}
}

// moreNames are the lines of assembly that give the variable with the name in C
// its other names.
func moreNames(name string, g *lowered.Global) []string {
	if g == nil {
		return nil
	}
	var lines []string
	for _, more := range g.Names {
		lines = append(lines, fmt.Sprintf(".globl %s\n\t.set %s, %s", more, more, name))
	}
	for _, more := range g.EndNames {
		lines = append(lines, fmt.Sprintf(".globl %s\n\t.set %s, %s + %d", more, more, name, g.Type.Size()))
	}
	return lines
}

// tables compares what every variable starts with.
func (p *program) tables(r *Report) []Table {
	names := map[string]*variable{}
	for name, v := range p.variables {
		names[p.symbols[name]] = v
	}
	var list []Table
	add := func(name, why string) { list = append(list, Table{Name: name, Shown: why == "", Why: why}) }
	for _, d := range p.low.Data {
		add(d.Name, constantBytes(names[d.Name], d.Bytes))
	}
	for _, g := range p.low.Globals {
		if g.Extern != "" {
			if why := p.ts.pair(names[g.Extern].typ, g.Type); why != "" {
				r.say("%s: %s", g.Extern, why)
			}
			continue
		}
		add(g.Name, p.starts(names[g.Name], g))
	}
	return list
}

// written is what stands for constant bytes: a string, or for a long one
// a list of numbers. C11 (6.7.9) makes what is behind them 0.
func written(v *initial) (string, bool) {
	if v.bytes != nil {
		return *v.bytes, true
	}
	b := make([]byte, 0, len(v.list))
	for _, x := range v.list {
		if x.value == nil || x.value.op != castExpr || x.value.typ.kind != u8Kind || x.value.x.op != numberExpr || x.value.x.bits > 255 {
			return "", false
		}
		b = append(b, byte(x.value.x.bits))
	}
	return string(b), true
}

// constantBytes compares constant bytes. The C has a 0 behind them.
func constantBytes(v *variable, want string) string {
	have, ok := written(v.value)
	switch {
	case v.typ.kind != arrayKind || v.typ.elem.kind != u8Kind || !ok:
		return fmt.Sprintf("line %d: %s is no array of bytes", v.line, v.name)
	case v.typ.count != int64(len(want))+1 || have != want:
		return fmt.Sprintf("line %d: has %q in %d bytes, and the lowered form %q and a 0", v.line, have, v.typ.count, want)
	}
	return ""
}

// starts compares the value that a variable starts with.
func (p *program) starts(v *variable, g *lowered.Global) string {
	if v.constant && !g.ReadOnly {
		return fmt.Sprintf("line %d: %s is constant, and the program may write to it", v.line, v.name)
	}
	if why := p.ts.pair(v.typ, g.Type); why != "" {
		return fmt.Sprintf("line %d: %s", v.line, why)
	}
	t := x86.NewTerms()
	names := map[string]*x86.Term{}
	symbol := func(name string) (*x86.Term, bool) {
		if names[name] == nil {
			names[name] = t.Start("&"+name, 8*int(p.low.Word))
		}
		return names[name], true
	}
	c := &constants{p: p, want: &meaning.Meaning{T: t, Unsized: true, Name: symbol}, eval: p.evaluator(&meaning.Meaning{T: t}, symbol)}
	c.compare(v.typ, v.value, g.Type, g.Value)
	if len(c.eval.m.Reads) > 0 {
		c.eval.fail("reads a variable")
	}
	if c.eval.why != "" {
		return fmt.Sprintf("line %d: %s", c.line, c.eval.why)
	}
	return ""
}

// constants compares the start values of one variable.
type constants struct {
	p    *program
	want *meaning.Meaning
	eval *evaluator
	line int
}

func zeroList(v *initial) bool {
	return len(v.list) == 1 && v.list[0].value != nil && v.list[0].value.op == numberExpr && v.list[0].value.typ.kind == s32Kind && v.list[0].value.bits == 0
}

// compare compares the value of a part of the variable. The lowered form has
// nil for one whose bytes are 0.
func (c *constants) compare(typ *ctype, v *initial, l *lowered.Type, e *lowered.Expr) {
	if c.eval.why != "" {
		return
	}
	c.line = v.line
	if e != nil && (e.Op == lowered.Zero || l.Aggregate() && l.Size() == 0) {
		e = nil // a list without elements is no value either: a program that cannot panic has no places
	}
	if !l.Aggregate() {
		if v.value == nil {
			c.eval.fail("a list stands for a %s", l)
			return
		}
		have, want := c.eval.value(v.value), c.want.Num(0)
		if e != nil {
			want = c.want.Value(e)
		}
		same := sameType(have.typ, typ) || have.typ.kind == nullKind && typ.address() || have.typ.kind == functionKind && typ.kind == functionKind
		if have.term != want || !same {
			c.eval.fail("has %s as a %s, and the lowered form %s", c.want.T.Text(have.term), have.typ, c.want.T.Text(want))
		}
		return
	}
	if v.value != nil && v.value.op == zeroExpr && sameType(v.value.typ, typ) || zeroList(v) {
		if e != nil {
			c.eval.fail("has zeros, and the lowered form a value")
		}
		return
	}
	if v.list == nil {
		c.eval.fail("a value stands for a %s", l)
		return
	}
	c.list(typ, v, l, e)
}

// list compares the parts of a struct or an array. The parts that stand not in
// the list are 0.
func (c *constants) list(typ *ctype, v *initial, l *lowered.Type, e *lowered.Expr) {
	part := func(i int) *lowered.Expr {
		if e == nil {
			return nil
		}
		return e.List[i]
	}
	s := c.p.ts.f.structs[typ.name]
	if l.Kind == lowered.Array {
		if len(v.list) != 1 || v.list[0].list == nil {
			c.eval.fail("an array has no list of its own")
			return
		}
		elements := v.list[0].list
		if int64(len(elements)) > l.Len {
			c.eval.fail("has %d elements", len(elements))
			return
		}
		for i := range int(l.Len) {
			if i < len(elements) {
				c.compare(s.fields[0].typ.elem, elements[i], l.Elem, part(i))
			} else if !zero(part(i)) {
				c.eval.fail("has no element %d, and the lowered form a value", i)
			}
		}
		return
	}
	n := 0
	for i, f := range l.Struct.Fields {
		switch {
		case f.Type.Size() == 0:
		case n < len(v.list):
			c.compare(s.fields[n].typ, v.list[n], f.Type, part(i))
			n++
		case !zero(part(i)):
			c.eval.fail("has no value for %s, and the lowered form has one", f.Name)
		}
	}
	if n < len(v.list) {
		c.eval.fail("has a value for more fields than there are")
	}
}

// zero says whether every byte of a start value is 0.
func zero(e *lowered.Expr) bool {
	return e == nil || e.Op == lowered.Zero || e.Op == lowered.List && !slices.ContainsFunc(e.List, func(x *lowered.Expr) bool { return !zero(x) })
}
