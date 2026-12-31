package c

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/rm4n0s/varemara/check/lowered"
	"github.com/rm4n0s/varemara/check/meaning"
	"github.com/rm4n0s/varemara/check/x86"
)

// A Verdict is what the validator says of a function.
type Verdict struct {
	Function *lowered.Function
	Shown    bool
	Taken    bool // the function has no body here: it is taken as written

	// Of a function that is not shown: the line of the C file, the statement of
	// the source, and what differs.
	Line int
	Pos  lowered.Pos
	Why  string
}

// String is the verdict for people, without the name of the function.
func (v *Verdict) String() string {
	switch {
	case v.Taken:
		return "taken as written"
	case v.Shown:
		return "shown"
	case v.Line == 0:
		return "not shown: " + v.Why
	}
	return fmt.Sprintf("not shown: line %d: %s", v.Line, v.Why)
}

// A flag is a variable of a function that says that a `break` or a `return` ran.
type flag struct {
	name  string
	label string // of the loop or the block that was left, or "" for the function
}

// A body compares one function.
type body struct {
	p       *program
	f       *function
	low     *lowered.Function
	want    *meaning.Meaning // of the lowered form
	eval    *evaluator       // of C
	locals  map[string]object
	private map[string]bool // the result and the flags: the lowered form has no name for them
	flags   []flag
	line    int
	pos     lowered.Pos
	why     string
}

// fail says why the function is not shown. What is wrong with a value itself
// comes before what differs because of it.
func (b *body) fail(format string, args ...any) {
	if !b.failed() {
		b.why = fmt.Sprintf(format, args...)
	}
}

// failed says whether something is wrong already. What comes behind it is not
// looked at then: the line of the verdict is the one where it is wrong.
func (b *body) failed() bool {
	if b.why == "" {
		b.why = b.eval.why
	}
	return b.why != ""
}

// compare compares the C function with the function of the lowered form.
func (p *program) compare(low *lowered.Function, f *function) Verdict {
	b := &body{p: p, f: f, low: low, line: f.line, locals: map[string]object{}, private: map[string]bool{}}
	t := x86.NewTerms()
	places := map[*lowered.Local]*x86.Term{}
	names := map[string]*x86.Term{}
	symbol := func(name string) (*x86.Term, bool) {
		if names[name] == nil {
			names[name] = t.Start("&"+name, 8*int(p.low.Word))
		}
		return names[name], true
	}
	b.want = &meaning.Meaning{T: t, AnyCount: true, Unsized: true, Name: symbol, Local: func(v *lowered.Local) *x86.Term {
		if places[v] == nil {
			places[v] = t.Start("&"+v.Name, 8*int(p.low.Word))
		}
		return places[v]
	}}
	b.eval = p.evaluator(&meaning.Meaning{T: t, AnyCount: true}, symbol)
	file := b.eval.find
	b.eval.find = func(name string) (object, bool) {
		if o, ok := b.locals[name]; ok {
			return o, true
		}
		if b.private[name] {
			b.fail("the value of %s is used, which the lowered form does not have", name)
			return object{}, false
		}
		return file(name)
	}
	if bad := low.CheckTypes(); len(bad) > 0 {
		b.pos = bad[0].Pos
		b.fail("the lowered form does not fit its types: %s", bad[0].Why)
	} else {
		b.start()
	}
	if b.why == "" {
		b.list(low.Body, f.body)
	}
	if b.why == "" && (f.result != "") != (low.Result.Kind != lowered.Void) {
		b.fail("the function ends without its result, or with one that it does not have")
	}
	v := Verdict{Function: low, Shown: !b.failed(), Why: b.why}
	if !v.Shown {
		v.Line, v.Pos = b.line, b.pos
	}
	return v
}

// copiedName starts the name of a parameter that the function copies into a variable; its
// number among the parameters follows.
const copiedName = "vr_p"

// start pairs the parameters and the variables, in their order. What the C has
// behind them is the result and the flags.
func (b *body) start() {
	f, low := b.f, b.low
	if why := b.p.ts.signature(&f.signature, low.Type); why != "" {
		b.fail("%s", why)
		return
	}
	locals := f.locals
	for i, v := range low.Params {
		name := f.names[i]
		// The C for Windows copies some parameters into variables. The variable is the
		// parameter then, and the name in the head is none that a statement may use.
		if len(locals) > 0 && name == copiedName+strconv.Itoa(i) && locals[0].value.op == nameExpr && locals[0].value.text == name {
			if !sameType(locals[0].typ, f.params[i]) {
				b.line = locals[0].line
				b.fail("the variable %s is a copy of a parameter of another type", locals[0].name)
				return
			}
			name, locals = locals[0].name, locals[1:]
		}
		b.locals[name] = object{f.params[i], b.want.Local(v)}
	}
	if len(locals) < len(low.Vars) {
		b.fail("the function has %d variables, and in the lowered form %d", len(locals), len(low.Vars))
		return
	}
	for i, c := range locals {
		b.line = c.line
		first := b.eval.value(c.value)
		zero := first.typ.kind == structKind && first.all.Zero || first.typ.kind != structKind && first.term == b.want.Num(0)
		if !zero || !b.assignable(first.typ, c.typ) {
			b.fail("the variable %s does not start as zero", c.name)
			return
		}
		if len(b.eval.m.Reads) > 0 {
			b.fail("the variable %s starts with what is read from memory", c.name)
			return
		}
		if i < len(low.Vars) {
			if why := b.p.ts.pair(c.typ, low.Vars[i].Type); why != "" {
				b.fail("the variable %s: %s", c.name, why)
				return
			}
			b.locals[c.name] = object{c.typ, b.want.Local(low.Vars[i])}
			continue
		}
		b.private[c.name] = true
		if c.name == f.result {
			if why := b.p.ts.pair(c.typ, low.Result); why != "" {
				b.fail("the variable %s: %s", c.name, why)
				return
			}
			continue
		}
		if c.typ.kind != boolKind {
			b.fail("the lowered form has no variable for %s", c.name)
			return
		}
		b.flags = append(b.flags, flag{name: c.name, label: unknown})
	}
	if f.result != "" && !b.private[f.result] {
		b.fail("the function gives %s, which is not its result", f.result)
	}
}

// unknown is the label of a flag that was not used yet.
const unknown = "?"

// flag is the name of the flag for a label, or for the function. The first use
// decides which one it is.
func (b *body) flag(label, name string) {
	for i := range b.flags {
		f := &b.flags[i]
		switch {
		case f.name == name && (f.label == label || f.label == unknown):
			if f.label == unknown && b.named(label) == "" {
				f.label = label
			}
			if f.label == label {
				return
			}
			fallthrough
		case f.name == name || f.label == label:
			b.fail("the flag %s stands for two things, or two flags for one", name)
			return
		}
	}
	b.fail("sets %s, which is no flag", name)
}

// named is the name of the flag for a label, or "".
func (b *body) named(label string) string {
	for _, f := range b.flags {
		if f.label == label {
			return f.name
		}
	}
	return ""
}

// assignable says whether C takes a value of the one type for an object of the
// other without changing it.
func (b *body) assignable(from, to *ctype) bool {
	t := *to
	t.volatile = false
	return sameType(from, &t) || from.kind == nullKind && t.address() ||
		from.kind == functionKind && from.name == "" && t.kind == functionKind
}

// at says which statements are compared.
func (b *body) at(s *lowered.Stmt, c *stmt) {
	b.line, b.pos = c.line, s.Pos
	b.want.Reset(0)
	b.want.Features = b.want.Num(0) // the C is for no processor
	b.eval.m.Reset(0)
}

// silent says whether a statement has no C.
func silent(s *lowered.Stmt) bool {
	return s.Op == lowered.Assign && s.Place.Type.Size() == 0
}

// list compares statements. It returns the labels whose flag one of them can
// have set when the list is through, "" for the one of the function.
//
// A `break` and a `return` do not leave the C, they set a flag. So behind a
// statement that can have set one, every other statement stands under a question
// for all flags that can be set, and is not run when one is.
func (b *body) list(low []*lowered.Stmt, list []*stmt) []string {
	var set []string
	rest := low
	for i := 0; i < len(list) && b.why == ""; i++ {
		c := list[i]
		if c.op == ifStmt && c.asks {
			b.line = c.line
			b.question(c.flags, set)
			if c.hasElse || len(c.body) == 0 {
				b.fail("a question for the flags has an else, or nothing in it")
			}
			var more []string
			more, rest = b.run(rest, c.body)
			set = union(set, more)
			continue
		}
		if len(set) > 0 {
			b.line = c.line
			b.fail("a statement is run though a `break` or a `return` may have run before it")
			return set
		}
		var n int
		set, rest, n = b.one(rest, list[i:])
		i += n - 1
	}
	for _, s := range rest {
		if b.why == "" && !silent(s) {
			b.pos = s.Pos
			b.fail("the C has nothing for a statement")
		}
	}
	return set
}

// run compares the statements under a question for the flags with as many of the
// lowered form. Only the last one may set a flag.
func (b *body) run(low []*lowered.Stmt, list []*stmt) (set []string, rest []*lowered.Stmt) {
	rest = low
	for i := 0; i < len(list) && b.why == ""; i++ {
		if len(set) > 0 {
			b.line = list[i].line
			b.fail("a statement is run though a `break` or a `return` may have run before it")
			return set, rest
		}
		var n int
		set, rest, n = b.one(rest, list[i:])
		i += n - 1
	}
	return set, rest
}

// question compares the flags of a question with those that can be set.
func (b *body) question(flags, set []string) {
	var want []string
	for _, label := range set {
		want = append(want, b.named(label))
	}
	have := slices.Clone(flags)
	slices.Sort(have)
	slices.Sort(want)
	if len(set) == 0 || !slices.Equal(have, want) {
		b.fail("asks for %s, and what can be set is %s", flagNames(have), flagNames(want))
	}
}

func flagNames(list []string) string {
	if len(list) == 0 {
		return "no flag"
	}
	return strings.Join(list, ", ")
}

func union(a, b []string) []string {
	out := slices.Clone(a)
	for _, x := range b {
		if !slices.Contains(out, x) {
			out = append(out, x)
		}
	}
	return out
}

func without(list []string, label string) []string {
	return slices.DeleteFunc(slices.Clone(list), func(x string) bool { return x == label })
}

// one compares the next statement of the lowered form with the ones of C that it
// has. It returns the labels whose flags can be set, what is left of the lowered
// form, and how many statements of C it took.
func (b *body) one(low []*lowered.Stmt, list []*stmt) (set []string, rest []*lowered.Stmt, n int) {
	for len(low) > 0 && silent(low[0]) {
		low = low[1:]
	}
	if len(low) == 0 {
		b.line = list[0].line
		b.fail("the C has a statement that the lowered form does not have")
		return nil, nil, 1
	}
	s, c := low[0], list[0]
	b.at(s, c)
	n = 1
	switch s.Op {
	case lowered.Assign:
		b.assign(s, c)
	case lowered.Call:
		b.call(s, c)
	case lowered.Atomic:
		b.atomic(s, c)
	case lowered.Panic:
		b.panic(s, c)
	case lowered.If:
		if c.op != ifStmt || c.asks {
			b.fail("an `if` of the lowered form is no `if` in the C")
			break
		}
		b.asks(c.value, s.Value)
		b.same()
		if b.failed() {
			break
		}
		set = union(b.list(s.Body, c.body), b.list(s.Else, c.other))
	case lowered.Loop, lowered.Block:
		set, n = b.loop(s, list)
	case lowered.Break:
		set = []string{s.Word}
		b.sets(c, s.Word)
	case lowered.Return:
		set = []string{""}
		if s.Value != nil && s.Value.Type.Size() > 0 {
			b.result(s, c)
			if b.failed() {
				break
			}
			if len(list) < 2 {
				b.fail("the C goes on behind a `return`")
				break
			}
			n = 2
			c = list[1]
		}
		b.sets(c, "")
	}
	b.failed()
	return set, low[1:], n
}

// same says that both sides read the same memory. What is read changes nothing,
// but a read that only one side does could stop the program.
func (b *body) same() {
	if x := b.only(b.eval.m.Reads, b.want.Reads); x != "" {
		b.fail("reads memory that the lowered form does not read: %s", x)
	}
	if x := b.only(b.want.Reads, b.eval.m.Reads); x != "" {
		b.fail("does not read what the lowered form reads: %s", x)
	}
}

// only is one of the reads that the other side does not have, or "": of several the
// first by its text, so that the message is the same every time.
func (b *body) only(reads, other map[*x86.Term]bool) string {
	least := ""
	for x := range reads {
		if _, ok := other[x]; ok {
			continue
		}
		if text := b.want.T.Text(x); least == "" || text < least {
			least = text
		}
	}
	return least
}

func (b *body) asks(c *expr, want *lowered.Expr) {
	have := b.eval.value(c)
	if text, ok := b.eval.equal(have, b.want, want); !ok || have.typ.kind != boolKind {
		b.fail("asks for %s", text)
	}
}

// sets compares `flag = true`.
func (b *body) sets(c *stmt, label string) {
	b.line = c.line
	if c.op != assignStmt || c.place.op != nameExpr || c.value.op != numberExpr || c.value.typ.kind != boolKind || c.value.bits != 1 {
		b.fail("the C does not set the flag of a `break` or a `return`")
		return
	}
	if _, ok := b.locals[c.place.text]; ok {
		b.fail("sets %s, which is no flag", c.place.text)
		return
	}
	b.flag(label, c.place.text)
}

// result compares `result = value` with the `return` of the lowered form.
func (b *body) result(s *lowered.Stmt, c *stmt) {
	if c.op != assignStmt || c.place.op != nameExpr || c.place.text != b.f.result {
		b.fail("the C does not keep the result of a `return`")
		return
	}
	b.stores(c.value, b.f.signature.result, s.Value, "returns")
	b.same()
}

// stores compares a value that goes to an object of the type.
func (b *body) stores(c *expr, to *ctype, want *lowered.Expr, what string) {
	have := b.eval.value(c)
	if !b.assignable(have.typ, to) {
		b.fail("%s a %s as a %s, which C would convert", what, have.typ, to)
	}
	if text, ok := b.eval.equal(have, b.want, want); !ok {
		b.fail("%s %s", what, text)
	}
}

// place compares the object that a statement stores to, and returns its type.
func (b *body) place(c *expr, want *lowered.Expr) *ctype {
	o := b.eval.place(c)
	if at := b.want.Address(want); o.addr != at {
		b.fail("writes to %s, and the lowered form to %s", b.want.T.Text(o.addr), b.want.T.Text(at))
	}
	typ := *o.typ
	// A volatile scalar local has the same value and address in both forms.
	// The evaluator forbids taking its address, so it can only be used by name.
	if _, local := b.locals[c.text]; c.op == nameExpr && local && typ.kind != structKind && typ.kind != arrayKind {
		typ.volatile = false
	}
	if typ.volatile || typ.atomic {
		b.fail("writes to a %s", o.typ)
	}
	if why := b.p.ts.pair(&typ, want.Type); why != "" {
		b.fail("%s", why)
	}
	return &typ
}

func (b *body) assign(s *lowered.Stmt, c *stmt) {
	if c.op != assignStmt {
		b.fail("the C has no assignment for one of the lowered form")
		return
	}
	b.stores(c.value, b.place(c.place, s.Place), s.Value, "writes")
	b.same()
}

// loop compares a loop or a block. The flag of its label is cleared in front of
// it. CheckTypes has looked at the labels: a `break` stands inside of its loop, and
// no loop in another one with the same label.
func (b *body) loop(s *lowered.Stmt, list []*stmt) (set []string, n int) {
	n = 1
	c := list[0]
	cleared := ""
	if c.op == assignStmt && len(list) > 1 {
		if c.place.op != nameExpr || !b.private[c.place.text] || c.place.text == b.f.result || c.value.op != numberExpr || c.value.typ.kind != boolKind || c.value.bits != 0 {
			b.fail("the C has a statement that the lowered form does not have")
			return nil, n
		}
		cleared = c.place.text
		b.flag(s.Word, cleared)
		if b.failed() {
			return nil, 2
		}
		c, n = list[1], 2
	}
	b.line = c.line
	if want := map[lowered.StmtOp]stmtOp{lowered.Loop: whileStmt, lowered.Block: blockStmt}[s.Op]; c.op != want || c.local != nil {
		b.fail("a loop or a block of the lowered form is none in the C")
		return nil, n
	}
	line := c.line
	set = b.list(s.Body, c.body)
	if b.why != "" {
		return nil, n
	}
	b.line, b.pos = line, s.Pos
	if slices.Contains(set, s.Word) && cleared == "" {
		b.fail("the flag of %s is not cleared in front of it", s.Word)
	}
	if s.Op == lowered.Loop {
		if len(set) > 0 || c.asks {
			b.question(c.flags, set)
		}
	}
	return without(set, s.Word), n
}
