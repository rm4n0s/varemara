package rewrite

import (
	"fmt"
	"slices"
	"strings"
)

// Variants returns every variant that the rule holds for.
func (r *Rule) Variants() []Variant {
	values := []Type{{Truth, 1}, {Float, 32}, {Float, 64}}
	for _, bits := range []uint8{8, 16, 32, 64} {
		values = append(values, Type{Unsigned, bits}, Type{Signed, bits})
	}
	var list []Variant
	for _, t := range values {
		for _, from := range append([]Type{{}}, values...) {
			for _, cmp := range []Op{0, Eq, Ne, Lt, Le, Gt, Ge} {
				if v := (Variant{t, from, cmp}); r.Holds(v) {
					list = append(list, v)
				}
			}
		}
	}
	return list
}

// SMT returns the file for a solver, in SMT-LIB, that asks for each variant of
// the rule whether the two sides differ, or the right one has no value, for some
// values of the holes that the condition allows. The answer to each question
// must be "unsat".
func (r *Rule) SMT() string {
	var b strings.Builder
	fmt.Fprintf(&b, "; %s: %s\n;   becomes %s\n", r.Name, r.From, r.To)
	if r.When != nil {
		fmt.Fprintf(&b, ";   when %s\n", r.When)
	}
	if r.Given != nil {
		fmt.Fprintf(&b, ";   given %s\n", r.Given)
	}
	b.WriteString("; Written by internal/rewrite. Each question is whether the two sides differ for\n; some value, or the right one has none; each answer must be \"unsat\".\n")
	for _, v := range r.Variants() {
		fmt.Fprintf(&b, "\n; %s\n", v)
		if r.pairs == nil {
			r.question(&b, v, nil)
			continue
		}
		for _, pair := range r.pairs(v) {
			r.question(&b, v, &pair)
		}
		r.noOther(&b, v)
	}
	return b.String()
}

// question writes the question for one variant, and one pair of c and d when
// there is one. A "reset" stands behind each: with "push" and "pop" z3 works in
// another way, which takes it thirty times as long for the rule about floats.
func (r *Rule) question(b *strings.Builder, v Variant, pair *[2]uint64) {
	for _, h := range r.holes() {
		t := (&env{v: v}).typeOf(h.class)
		switch {
		case pair != nil && h.name == "c":
			fmt.Fprintf(b, "(define-fun c () %s %s)\n", sort(t), literal(t, pair[0]))
		case pair != nil && h.name == "d":
			fmt.Fprintf(b, "(define-fun d () %s %s)\n", sort(t), literal(t, pair[1]))
		default:
			fmt.Fprintf(b, "(declare-const %s %s)\n", h.name, sort(t))
		}
	}
	r.conditions(b, v)
	w := smt{v: v}
	from := w.write(r.From).text
	w.plain = nil
	to := w.write(r.To).text
	differ := fmt.Sprintf("(not (= %s %s))", from, to)
	if len(w.plain) > 0 {
		differ = fmt.Sprintf("(or %s %s)", differ, strings.Join(w.plain, " "))
	}
	fmt.Fprintf(b, "(assert %s)\n(check-sat)\n(reset)\n", differ)
}

// noOther writes the question whether the condition allows a c and a d that are
// none of the pairs.
func (r *Rule) noOther(b *strings.Builder, v Variant) {
	b.WriteString("; whether there is another c or d\n")
	types := map[string]Type{}
	for _, h := range r.holes() {
		types[h.name] = (&env{v: v}).typeOf(h.class)
		fmt.Fprintf(b, "(declare-const %s %s)\n", h.name, sort(types[h.name]))
	}
	r.conditions(b, v)
	for _, pair := range r.pairs(v) {
		fmt.Fprintf(b, "(assert (not (and (= c %s) (= d %s))))\n", literal(types["c"], pair[0]), literal(types["d"], pair[1]))
	}
	b.WriteString("(check-sat)\n(reset)\n")
}

func (r *Rule) conditions(b *strings.Builder, v Variant) {
	for _, n := range []*Node{r.When, r.Given} {
		if n != nil {
			w := smt{v: v}
			fmt.Fprintf(b, "(assert %s)\n", w.write(n).text)
		}
	}
}

// holes returns the holes of the rule, each once.
func (r *Rule) holes() []*Node {
	var list []*Node
	var walk func(n *Node)
	walk = func(n *Node) {
		if n == nil {
			return
		}
		if n.op == hole && !slices.ContainsFunc(list, func(h *Node) bool { return h.name == n.name }) {
			list = append(list, n)
		}
		walk(n.x)
		walk(n.y)
		walk(n.z)
	}
	for _, n := range []*Node{r.From, r.To, r.When, r.Given} {
		walk(n)
	}
	return list
}

// sort returns the name of a type in SMT-LIB.
func sort(t Type) string {
	switch {
	case t.Kind == Truth:
		return "Bool"
	case t.Kind == Float && t.Bits == 32:
		return "(_ FloatingPoint 8 24)"
	case t.Kind == Float:
		return "(_ FloatingPoint 11 53)"
	}
	return fmt.Sprintf("(_ BitVec %d)", t.Bits)
}

func literal(t Type, n uint64) string {
	if t.Kind == Truth {
		return fmt.Sprint(n != 0)
	}
	return fmt.Sprintf("(_ bv%d %d)", n&t.mask(), t.Bits)
}

// An smt writes the trees of one variant.
type smt struct {
	v     Variant
	plain []string // the conditions for which an operation of a processor gives nothing
}

// A term is a tree in SMT-LIB with its type.
type term struct {
	text string
	t    Type
}

func (w *smt) write(n *Node) term {
	e := env{v: w.v}
	truth := Type{Truth, 1}
	switch n.op {
	case hole:
		return term{n.name, e.typeOf(n.class)}
	case number, least, greatest, width:
		v, _ := e.eval(n)
		return term{literal(v.t, v.bits), v.t}
	case choose:
		x, y, z := w.write(n.x), w.write(n.y), w.write(n.z)
		return term{fmt.Sprintf("(ite %s %s %s)", x.text, y.text, z.text), y.t}
	}
	x := w.write(n.x)
	bits := int(x.t.Bits)
	switch n.op {
	case compl:
		return term{"(bvnot " + x.text + ")", x.t}
	case not:
		return term{"(not " + x.text + ")", x.t}
	case addrOf, deref:
		return x
	case convert, back:
		to := w.v.T
		if n.op == back {
			to = w.v.From
		}
		switch more := int(to.Bits) - bits; {
		case to.Kind == Float:
			return term{fmt.Sprintf("((_ to_fp %s) RNE %s)", strings.TrimSuffix(strings.TrimPrefix(sort(to), "(_ FloatingPoint "), ")"), x.text), to}
		case more < 0:
			return term{fmt.Sprintf("((_ extract %d 0) %s)", to.Bits-1, x.text), to}
		case more == 0:
			return term{x.text, to}
		case x.t.Kind == Signed:
			return term{fmt.Sprintf("((_ sign_extend %d) %s)", more, x.text), to}
		default:
			return term{fmt.Sprintf("((_ zero_extend %d) %s)", more, x.text), to}
		}
	}
	y := w.write(n.y)
	two := func(name string) string { return "(" + name + " " + x.text + " " + y.text + ")" }
	signed := x.t.Kind == Signed
	name := map[Op]string{add: "bvadd", sub: "bvsub", mul: "bvmul", and: "bvand", or: "bvor", xor: "bvxor"}[n.op]
	if x.t.Kind == Truth {
		name = map[Op]string{and: "and", or: "or"}[n.op]
	}
	if name != "" {
		return term{two(name), x.t}
	}
	switch op := n.op; op {
	case div, rem, plainDiv, plainRem:
		// SMT-LIB has the quotient of the least number by -1 as SPEC §7.1 does,
		// and the remainder.
		if op == plainDiv || op == plainRem {
			w.plain = append(w.plain, fmt.Sprintf("(= %s %s)", y.text, literal(y.t, 0)))
			if least, _ := x.t.limits(); signed {
				w.plain = append(w.plain, fmt.Sprintf("(and (= %s %s) (= %s %s))", x.text, literal(x.t, least), y.text, literal(y.t, y.t.mask())))
			}
		}
		name := map[Op]string{div: "div", plainDiv: "div", rem: "rem", plainRem: "rem"}[op]
		if signed {
			return term{two("bvs" + name), x.t}
		}
		return term{two("bvu" + name), x.t}
	case shl, shr, plainShl, plainShr:
		inside := fmt.Sprintf("(bvult %s %s)", y.text, literal(y.t, uint64(bits)))
		by := y.text
		if bits < int(y.t.Bits) {
			by = fmt.Sprintf("((_ extract %d 0) %s)", bits-1, by)
		}
		name, all := "bvlshr", literal(x.t, 0)
		switch {
		case op == shl || op == plainShl:
			name = "bvshl"
		case signed:
			name, all = "bvashr", fmt.Sprintf("(bvashr %s %s)", x.text, literal(x.t, uint64(bits-1)))
		}
		shifted := fmt.Sprintf("(%s %s %s)", name, x.text, by)
		if op == plainShl || op == plainShr {
			w.plain = append(w.plain, "(not "+inside+")")
			return term{shifted, x.t}
		}
		return term{fmt.Sprintf("(ite %s %s %s)", inside, shifted, all), x.t}
	case assign:
		return y
	}
	op := n.op
	switch op {
	case compare:
		op = w.v.Cmp
	case opposite:
		op = Opposite(w.v.Cmp)
	case mirrored:
		op = Mirrored(w.v.Cmp)
	}
	equal := "="
	order := map[Op]string{Lt: "bvult", Le: "bvule", Gt: "bvugt", Ge: "bvuge"}[op]
	switch {
	case x.t.Kind == Float:
		equal, order = "fp.eq", map[Op]string{Lt: "fp.lt", Le: "fp.leq", Gt: "fp.gt", Ge: "fp.geq"}[op]
	case signed && order != "":
		order = strings.Replace(order, "bvu", "bvs", 1)
	}
	switch op {
	case Eq:
		return term{two(equal), truth}
	case Ne:
		return term{"(not " + two(equal) + ")", truth}
	}
	return term{two(order), truth}
}

// names are the operations as REWRITES.md has them: with "plain" in front where
// the processor's operation is meant, which gives nothing for some values.
var names = map[Op]string{
	add: "+", sub: "-", mul: "*", div: "/", rem: "%", and: "&", or: "|", xor: "^", shl: "<<", shr: ">>",
	plainDiv: "plain/", plainRem: "plain%", plainShl: "plain<<", plainShr: "plain>>",
	Eq: "==", Ne: "!=", Lt: "<", Le: "<=", Gt: ">", Ge: ">=",
	compare: "~", opposite: "opposite~", mirrored: "mirrored~", assign: "=",
}

// String writes the tree as REWRITES.md has it.
func (n *Node) String() string {
	two := func(n *Node) string { return fmt.Sprintf("%s %s %s", n.x.inside(), names[n.op], n.y.inside()) }
	switch n.op {
	case hole:
		return n.name
	case number:
		if n.class == ofTruth {
			return fmt.Sprint(n.n != 0)
		}
		return fmt.Sprint(n.n)
	case least:
		return "least"
	case greatest:
		return "greatest"
	case width:
		return "bits"
	case convert:
		return "T(" + n.x.String() + ")"
	case back:
		return "From(" + n.x.String() + ")"
	case compl:
		return "^" + n.x.inside()
	case not:
		return "!" + n.x.inside()
	case addrOf:
		return "&" + n.x.inside()
	case deref:
		return "*" + n.x.inside()
	case choose:
		return fmt.Sprintf("if %s { %s } else { %s }", n.x, n.y, n.z)
	}
	return two(n)
}

// inside writes the tree as a part of another one.
func (n *Node) inside() string {
	if n.op >= add && n.y != nil && n.op != choose {
		return "(" + n.String() + ")"
	}
	return n.String()
}

func (t Type) String() string {
	return map[Kind]string{Unsigned: "uint", Signed: "int", Truth: "bool", Float: "float"}[t.Kind] + map[bool]string{true: "", false: fmt.Sprint(t.Bits)}[t.Kind == Truth]
}

func (v Variant) String() string {
	s := "T is " + v.T.String()
	if v.From != (Type{}) {
		s += ", From is " + v.From.String()
	}
	if v.Cmp != 0 {
		s += ", ~ is " + names[v.Cmp]
	}
	return s
}
