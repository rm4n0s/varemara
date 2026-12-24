package main

import (
	"fmt"
	"regexp"
	"strconv"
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

	on       map[string]bool // the features that the programs may have
	ifaces   []*iface
	uses     map[string]bool
	locals   []*function     // the function values and the methods of interfaces that the scope has
	made     map[string]*typ // the types that have no declaration, by their names
	literals int             // how many function literals are around the statement
	steady   bool            // parts leaves out what may move: the elements of a dynamic array
	indexes  int             // how many indexes are around the expression
	bound    *typ            // what the last call of a generic function was for
	arena    bool            // the function has an arena for its context
}

// A variable is a parameter, a variable or a constant that an expression may
// use.
type variable struct {
	name  string
	t     *typ
	busy  bool // a loop goes over it: it must not grow
	fixed bool // nothing assigns to the variable itself: the counter of a loop, whose end depends on it, and a constant
}

// A function is one that was written, which later ones may call.
type function struct {
	name    string
	params  []*typ
	results []*typ
	work    int

	recv   *typ     // the type whose method it is, or nil
	byPtr  bool     // with recv: the receiver is a pointer
	open   *typ     // its type parameter, or nil
	cant   bool     // it can fail
	tags   []string // of the errors that it makes itself
	local  bool     // a variable holds it, or an interface: a route literal cannot name it
	shared bool     // several types have a method of the name
	iface  *iface   // with local: the interface whose method it is
	method string   // with iface: the name of the method
	moves  bool     // with local: it reads a dynamic array, which a clone would keep where it was
}

// generate returns the program of a seed. With pure, a function that is called
// in an expression changes nothing that another part of the expression reads: the
// program then means the same in Go, which leaves the order of the two open.
//
// The program has the features that are on, besides integers, truth values,
// arrays, structs, control flow and functions.
func generate(seed uint64, size int, pure bool, on map[string]bool) string {
	g := &generator{source: source{seed}, left: size, times: 1, pure: pure, on: on, uses: map[string]bool{}, made: map[string]*typ{}}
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
	g.interfaceTypes()
	for n := g.below(2 + size/20); n > 0 && g.left > size/3; n-- {
		g.function()
	}
	g.inits()
	g.main()
	body := g.out.String()
	g.out.Reset()
	g.linef("// Written by varesmith -seed %d -size %d.", seed, size)
	g.linef("package main")
	g.linef("")
	// The text says which packages it uses: an expression that was made is not always written.
	body += g.helpers()
	var imports []string
	for _, name := range []string{"math", "mem", "simd", "strings"} {
		if regexp.MustCompile(`\b` + name + `\.[A-Z]`).MatchString(body) {
			imports = append(imports, strconv.Quote(name))
		}
	}
	if len(imports) > 0 {
		g.linef("import (\n\t%s\n)\n", strings.Join(imports, "\n\t"))
	}
	return g.out.String() + body
}

// has reports whether the programs may have a feature.
func (g *generator) has(feature string) bool { return g.on[feature] }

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
		g.arrays = append(g.arrays, g.arrayOf(g.scalar()))
	}
	for range g.below(4) {
		g.structType()
	}
}

// structType declares a struct.
func (g *generator) structType() {
	t := &typ{kind: kindStruct, name: g.name("S")}
	for i := range g.between(1, 5) {
		f := g.scalar()
		if g.oneIn(4) {
			f = g.anyType()
		}
		if i == 0 && g.has("embedding") && len(g.structs) > 0 && !g.oneIn(3) {
			f = pick(&g.source, g.structs)
			t.fields = append(t.fields, field{f.name, f, true})
			continue
		}
		t.fields = append(t.fields, field{g.name("e"), f, false})
	}
	g.linef("")
	g.linef("type %s struct {", t.name)
	for _, f := range t.fields {
		if f.embedded {
			g.linef("\t%s", f.t.name)
		} else {
			g.linef("\t%s %s", f.name, f.t.name)
		}
	}
	g.linef("}")
	g.structs = append(g.structs, t)
	if g.oneIn(3) {
		g.arrays = append(g.arrays, g.arrayOf(t))
	}
}

// arrayOf returns an array type: the same one for the same elements and length.
func (g *generator) arrayOf(elem *typ) *typ {
	n := g.between(1, 9)
	name := fmt.Sprintf("[%d]%s", n, elem.name)
	if g.made[name] == nil {
		g.made[name] = &typ{kind: kindArray, name: name, elem: elem, n: n}
	}
	return g.made[name]
}

// scalar returns a type that println writes.
func (g *generator) scalar() *typ {
	switch g.below(6) {
	case 0:
		if g.has("floats") {
			return pick(&g.source, []*typ{float64Type, float64Type, float32Type})
		}
	case 1:
		if g.has("strings") {
			return stringType
		}
	case 2:
		if g.has("complex") && g.oneIn(2) {
			return pick(&g.source, []*typ{complex128Type, complex64Type})
		}
	}
	return pick(&g.source, scalars)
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
	case 2:
		if g.has("vectors") {
			return pick(&g.source, vectors)
		}
	}
	return g.scalar()
}

// variables declares the variables of the package and its constants.
func (g *generator) variables() {
	g.linef("")
	for range g.between(1, 5) {
		v := &variable{name: g.name("g"), t: g.anyType()}
		switch {
		case (v.t.kind == kindInt || v.t.kind == kindBool) && g.oneIn(4):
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
	g.shape(f)
	any := g.anyType
	var params []string
	if f.open != nil {
		any = func() *typ {
			if g.oneIn(2) {
				return f.open
			}
			return g.anyType()
		}
		params = append(params, g.param(f, f.open))
	}
	for range g.below(6) {
		params = append(params, g.param(f, g.paramType(any)))
	}
	for range pick(&g.source, []int{0, 1, 1, 1, 1, 2, 3}) {
		f.results = append(f.results, any())
	}
	g.write(f, params)
}

// param gives f one more parameter and returns its declaration.
func (g *generator) param(f *function, t *typ) string {
	v := &variable{name: g.name("p"), t: t, fixed: t.kind >= kindSlice}
	f.params = append(f.params, t)
	g.enter(v)
	return v.name + " " + t.name
}

// result returns what stands between the parameters of f and its body.
func (g *generator) result(f *function) string {
	names := make([]string, len(f.results))
	for i, t := range f.results {
		names[i] = t.name
	}
	text := strings.Join(names, ", ")
	if len(names) > 1 {
		text = "(" + text + ")"
	}
	if f.cant {
		text += " cant " + strings.Join(f.tags, ", ")
	}
	return strings.TrimSpace(text)
}

// write writes the function f, whose parameters are in the scope.
func (g *generator) write(f *function, params []string) {
	name := f.name
	switch {
	case f.byPtr:
		name = "(r *" + f.recv.name + ") " + name
	case f.recv != nil:
		name = "(r " + f.recv.name + ") " + name
	case f.open != nil:
		name += "[" + f.open.name + " " + openTypes + "]"
	}
	g.linef("")
	g.linef("%s {", strings.TrimSpace(fmt.Sprintf("func %s(%s) %s", name, strings.Join(params, ", "), g.result(f))))
	g.indent++
	g.arenaOf(f)
	g.failures(f)
	g.body(g.between(1, 14))
	g.finish(0)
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
	g.arenaOf(nil)
	for g.left > 0 {
		g.body(g.left)
	}
	g.finish(0)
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
	g.arena = false
	g.fn, g.scope, g.locals, g.loops, g.times, g.work, g.limit = f, nil, nil, nil, 1, 0, limit
}

// enter puts a variable into the scope.
func (g *generator) enter(v *variable) {
	g.scope = append(g.scope, v)
	g.callable(v)
}

// finish adds the variables of the scope from the given one on to the sum.
func (g *generator) finish(from int) {
	for _, v := range g.scope[from:] {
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
	case kindArray, kindVector:
		i := g.name("k")
		g.linef("for %s := range %d {", i, t.n)
		g.indent++
		g.mix(x+"["+i+"]", t.elem)
		g.indent--
		g.linef("}")
	default:
		g.mixMore(x, t)
	}
}
