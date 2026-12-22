package main

import (
	"fmt"
	"strings"
)

// A source gives random numbers. It is SplitMix64, written here so that a seed
// gives the same program with every version of Go.
type source struct{ state uint64 }

func (s *source) next() uint64 {
	s.state += 0x9e3779b97f4a7c15
	z := s.state
	z = (z ^ z>>30) * 0xbf58476d1ce4e5b9
	z = (z ^ z>>27) * 0x94d049bb133111eb
	return z ^ z>>31
}

// below returns a number from 0 to n-1.
func (s *source) below(n int) int { return int(s.next() % uint64(n)) }

// between returns a number from low to high, both included.
func (s *source) between(low, high int) int { return low + s.below(high-low+1) }

// oneIn is true once in n times.
func (s *source) oneIn(n int) bool { return s.below(n) == 0 }

// pick returns one of the list.
func pick[T any](s *source, list []T) T { return list[s.below(len(list))] }

// The limits of what a program does, in statements that run: each one counts as
// often as the loops around it repeat it, and a call as much as the function that
// it calls. They keep a program below a second also with the sanitizers.
const (
	functionWork = 4000
	mainWork     = 200000
)

// A generator writes one program.
type generator struct {
	source
	out    strings.Builder
	indent int

	left    int // how many statements the program still gets
	structs []*typ
	arrays  []*typ
	globals []*variable
	funcs   []*function
	names   int // how many names were given out

	fn    *function // the function that is being written, or nil for main
	scope []*variable
	loops []string // the labels of the loops around the statement, "" for one without
	times int      // how often the statement that is being written runs, at most
	work  int      // what the function has done, with the calls
	limit int      // of work
	pure  bool
}

// A variable is a parameter, a variable or a constant that an expression may
// use.
type variable struct {
	name  string
	t     *typ
	fixed bool // it is not assigned to: the counter of a loop, whose end depends on it, and a constant
}

// A function is one that was written, which later ones may call.
type function struct {
	name    string
	params  []*typ
	results []*typ
	work    int
}

// generate returns the program of a seed. With pure, a function that is called
// in an expression changes nothing that another part of the expression reads: the
// program then means the same in Go, which leaves the order of the two open.
func generate(seed uint64, size int, pure bool) string {
	g := &generator{source: source{seed}, left: size, times: 1, pure: pure}
	g.linef("// Written by varesmith -seed %d -size %d.", seed, size)
	g.linef("package main")
	g.linef("")
	g.linef("// check is a sum over every variable of the program.")
	g.linef("var check uint64 = 14695981039346656037")
	g.linef("")
	g.linef("// some is a number that the compiler does not know.")
	g.linef("var some uint64 = %d", g.next()>>g.below(64))
	g.linef("")
	g.linef("func mix(v uint64) { check = (check ^ v) * 1099511628211 }")
	g.linef("")
	g.linef("func bit(b bool) uint64 {")
	g.linef("\tif b {")
	g.linef("\t\treturn 1")
	g.linef("\t}")
	g.linef("\treturn 0")
	g.linef("}")
	g.types()
	g.variables()
	for n := g.below(2 + size/20); n > 0 && g.left > size/3; n-- {
		g.function()
	}
	g.main()
	return g.out.String()
}

func (g *generator) linef(format string, args ...any) {
	if format != "" {
		g.out.WriteString(strings.Repeat("\t", g.indent))
	}
	fmt.Fprintf(&g.out, format+"\n", args...)
}

func (g *generator) name(prefix string) string {
	g.names++
	return fmt.Sprintf("%s%d", prefix, g.names)
}

// types declares the structs of the program and chooses the arrays.
func (g *generator) types() {
	for range g.below(4) {
		g.arrays = append(g.arrays, g.arrayOf(pick(&g.source, scalars)))
	}
	for range g.below(4) {
		t := &typ{kind: kindStruct, name: g.name("S")}
		for i := range g.between(1, 5) {
			f := pick(&g.source, scalars)
			if g.oneIn(4) {
				f = g.anyType()
			}
			t.fields = append(t.fields, field{fmt.Sprintf("f%d", i), f})
		}
		g.linef("")
		g.linef("type %s struct {", t.name)
		for _, f := range t.fields {
			g.linef("\t%s %s", f.name, f.t.name)
		}
		g.linef("}")
		g.structs = append(g.structs, t)
		if g.oneIn(3) {
			g.arrays = append(g.arrays, g.arrayOf(t))
		}
	}
}

func (g *generator) arrayOf(elem *typ) *typ {
	n := g.between(1, 9)
	return &typ{kind: kindArray, name: fmt.Sprintf("[%d]%s", n, elem.name), elem: elem, n: n}
}

// anyType returns a type that a variable may have.
func (g *generator) anyType() *typ {
	switch g.below(6) {
	case 0:
		if len(g.structs) > 0 {
			return pick(&g.source, g.structs)
		}
	case 1:
		if len(g.arrays) > 0 {
			return pick(&g.source, g.arrays)
		}
	}
	return pick(&g.source, scalars)
}

// variables declares the variables of the package and its constants.
func (g *generator) variables() {
	g.linef("")
	for range g.between(1, 5) {
		v := &variable{name: g.name("g"), t: g.anyType()}
		switch {
		case v.t.isScalar() && g.oneIn(4):
			v.name, v.fixed = g.name("C"), true
			g.linef("const %s %s = %s", v.name, v.t.name, g.number(v.t))
		case g.oneIn(3):
			g.linef("var %s %s", v.name, v.t.name)
		default:
			g.linef("var %s %s = %s", v.name, v.t.name, g.literal(v.t))
		}
		g.globals = append(g.globals, v)
	}
}

// function writes a function that the ones behind it may call.
func (g *generator) function() {
	f := &function{name: g.name("f")}
	g.start(f, functionWork)
	var params []string
	for range g.below(6) {
		v := &variable{name: g.name("p"), t: g.anyType()}
		g.scope = append(g.scope, v)
		f.params = append(f.params, v.t)
		params = append(params, v.name+" "+v.t.name)
	}
	var results []string
	for range pick(&g.source, []int{0, 1, 1, 1, 1, 2, 3}) {
		t := g.anyType()
		f.results = append(f.results, t)
		results = append(results, t.name)
	}
	result := strings.Join(results, ", ")
	if len(results) > 1 {
		result = "(" + result + ")"
	}
	if result != "" {
		result += " "
	}
	g.linef("")
	g.linef("func %s(%s) %s{", f.name, strings.Join(params, ", "), result)
	g.indent++
	g.body(g.between(1, 14))
	g.finish()
	g.ret()
	g.indent--
	g.linef("}")
	f.work = g.work
	g.funcs = append(g.funcs, f)
}

// main writes the function main with the statements that are left.
func (g *generator) main() {
	g.start(nil, mainWork)
	g.linef("")
	g.linef("func main() {")
	g.indent++
	for g.left > 0 {
		g.body(g.left)
	}
	g.finish()
	for _, v := range g.globals {
		if !v.fixed { // a constant, which may not fit where it is converted
			g.mix(v.name, v.t)
		}
	}
	g.linef("println(\"check\", check)")
	g.indent--
	g.linef("}")
}

func (g *generator) start(f *function, limit int) {
	g.fn, g.scope, g.loops, g.times, g.work, g.limit = f, nil, nil, 1, 0, limit
}

// finish adds the variables of the function to the sum.
func (g *generator) finish() {
	for _, v := range g.scope {
		g.mix(v.name, v.t)
	}
}

// ret writes a return with values for the results of the function.
func (g *generator) ret() {
	if g.fn == nil || len(g.fn.results) == 0 {
		return
	}
	values := make([]string, len(g.fn.results))
	for i, t := range g.fn.results {
		values[i] = g.expr(t, 2).text
	}
	g.linef("return %s", strings.Join(values, ", "))
}

// mix adds the value x of the type t to the sum.
func (g *generator) mix(x string, t *typ) {
	switch t.kind {
	case kindBool:
		g.linef("mix(bit(%s))", x)
	case kindInt:
		g.linef("mix(uint64(%s))", x)
	case kindStruct:
		for _, f := range t.fields {
			g.mix(x+"."+f.name, f.t)
		}
	case kindArray:
		i := g.name("k")
		g.linef("for %s := range %d {", i, t.n)
		g.indent++
		g.mix(x+"["+i+"]", t.elem)
		g.indent--
		g.linef("}")
	}
}
