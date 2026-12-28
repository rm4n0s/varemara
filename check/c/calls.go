package c

import (
	"github.com/rm4n0s/varemara/check/lowered"
	"github.com/rm4n0s/varemara/check/meaning"
	"github.com/rm4n0s/varemara/check/x86"
)

// callee compares the function that is called, and returns what the C says that
// it takes and gives.
func (b *body) callee(c *expr, want *lowered.Expr) *signature {
	x := b.eval.value(c)
	if x.typ.kind != functionKind {
		b.fail("calls a %s", x.typ)
		return nil
	}
	if at := b.want.Value(want); x.term != at {
		b.fail("calls %s, and the lowered form %s", b.want.T.Text(x.term), b.want.T.Text(at))
		return nil
	}
	if x.typ.name != "" {
		if why := b.p.ts.pair(x.typ, want.Type); why != "" {
			b.fail("%s", why)
			return nil
		}
		return b.p.f.functions[x.typ.name]
	}
	return &b.p.prototypes[c.text].signature
}

// arguments compares the values that a function gets.
func (b *body) arguments(s *signature, have []*expr, want []*lowered.Expr) {
	if len(have) != len(want) || len(have) < len(s.params) || len(have) > len(s.params) && !s.variadic {
		b.fail("the call has %d arguments, and in the lowered form %d", len(have), len(want))
		return
	}
	for i, c := range have {
		x := b.eval.value(c)
		if i < len(s.params) && !b.assignable(x.typ, s.params[i]) {
			b.fail("argument %d is a %s and the parameter a %s, which C would convert", i+1, x.typ, s.params[i])
			return
		}
		if i >= len(s.params) {
			// No prototype converts what stands behind the "...": the function finds
			// it where its own type puts it.
			if why := b.p.ts.pair(x.typ, want[i].Type); why != "" {
				b.fail("argument %d, behind the ...: %s", i+1, why)
				return
			}
		}
		if text, ok := b.eval.equal(x, b.want, want[i]); !ok {
			b.fail("argument %d of the call is %s", i+1, text)
			return
		}
	}
}

// call compares a call. Its result goes to a variable of the function, or is
// dropped with `(void)`.
func (b *body) call(s *lowered.Stmt, c *stmt) {
	e := c.value
	var cast *ctype
	if c.op != assignStmt && c.op != valueStmt {
		b.fail("the C has no call for one of the lowered form")
		return
	}
	dropped := c.op == valueStmt && e.op == castExpr && isVoid(e.typ)
	// What C makes of the result: a cast, or the function of the head that gives
	// the number with a sign.
	var made *expr
	if h, ok := b.eval.helpers[calledName(e)]; ok && h.result != boolKind && len(e.args) == 1 {
		made, e = e, e.args[0]
	} else if e.op == castExpr {
		cast, e = e.typ, e.x
	}
	if e.op != callExpr {
		b.fail("the C has no call for one of the lowered form")
		return
	}
	sig := b.callee(e.x, s.Value)
	if sig == nil {
		return
	}
	b.arguments(sig, e.args, s.Args)
	given := s.Value.Type.Result
	switch {
	case s.Place == nil || s.Place.Type.Size() == 0:
		if c.op == assignStmt || !dropped && !isVoid(sig.result) {
			b.fail("the C keeps the result of a call, and the lowered form does not")
		}
	case c.op != assignStmt:
		b.fail("the C drops the result of a call, and the lowered form keeps it")
	default:
		to := b.place(c.place, s.Place)
		got := *sig.result
		switch {
		case made != nil:
			got = ctype{kind: b.eval.helpers[calledName(made)].result}
		case cast != nil:
			got = *cast
		}
		if !b.assignable(&got, to) {
			b.fail("a %s is kept as a %s, which C would convert", &got, to)
		}
		b.given(sig.result, cast, made, given)
	}
	b.same()
}

// given compares the result of a call, and what a cast makes of it, with the
// result that the lowered form has.
func (b *body) given(c, cast *ctype, made *expr, want *lowered.Type) {
	if want.Aggregate() {
		if cast != nil || made != nil {
			b.fail("C has no cast of the struct that the call gives")
		} else if why := b.p.ts.pair(c, want); why != "" {
			b.fail("the result of the call: %s", why)
		}
		return
	}
	if c.kind == structKind || isVoid(c) || c.float() != want.Float() || b.p.ts.size(c) != want.Size() {
		b.fail("the result of the call is a %s, and in the lowered form a %s", c, want)
		return
	}
	raw := b.want.T.Start("what the call gives", 8*int(want.Size()))
	have := b.eval.m.Extend(b.p.ts.basic(c), raw)
	switch {
	case made != nil:
		h := b.eval.helpers[calledName(made)]
		if len(h.params) != 1 || h.params[0] != c.kind {
			b.fail("%s gets a %s", calledName(made), c)
			return
		}
		have = h.do(b.eval.m, []*x86.Term{have})
	case cast != nil:
		have = b.eval.converted(value{typ: c, term: have}, cast, b.line).term
	}
	if have != b.want.Extend(want, raw) {
		b.fail("the result of the call is %s", b.want.T.Text(have))
	}
}

// panic compares a call of vr_panic with the context, the number of the kind and
// three numbers.
func (b *body) panic(s *lowered.Stmt, c *stmt) {
	if c.op != valueStmt || c.value.op != callExpr || c.value.x.op != nameExpr || c.value.x.text != panicName || len(c.value.args) != 5 {
		b.fail("the C has no %s for a `panic`", panicName)
		return
	}
	if _, ok := b.locals[panicName]; ok {
		b.fail("%s is a variable here", panicName)
		return
	}
	args := c.value.args
	ctx := b.eval.value(args[0])
	want := b.want.Num(0)
	if v := meaning.Context(b.low); v != nil {
		want = b.want.Load(v.Type, b.want.Local(v))
	}
	if ctx.typ.kind != nullKind && ctx.typ.kind != pointerKind || ctx.term != want {
		b.fail("the context of the `panic` is %s, and in the lowered form %s", b.want.T.Text(ctx.term), b.want.T.Text(want))
	}
	number := b.eval.value(args[1])
	if number.typ.kind != s32Kind || number.term != b.want.Num(int64(s.Number())) {
		b.fail("the kind of the `panic` is %s, and in the lowered form %s", b.want.T.Text(number.term), s.Word)
	}
	for i, a := range args[2:] {
		x := b.eval.value(a)
		value := b.want.Num(0)
		if i < len(s.Args) {
			value = b.want.Value(s.Args[i])
		}
		if x.typ.kind != s64Kind || x.term != value {
			b.fail("value %d of the `panic` is %s, and in the lowered form %s", i+1, b.want.T.Text(x.term), b.want.T.Text(value))
		}
	}
	b.same()
}

// An atomicForm is how C writes an atomic operation: a function of
// <stdatomic.h> with the address and so many values more.
type atomicForm struct {
	function string
	values   int
}

func atomicForms() map[string]atomicForm {
	return map[string]atomicForm{
		"load": {"atomic_load", 0}, "store": {"atomic_store", 1}, "swap": {"atomic_exchange", 1}, "add": {"atomic_fetch_add", 1},
		"and": {"atomic_fetch_and", 1}, "or": {"atomic_fetch_or", 1}, "cas": {"atomic_compare_exchange_strong", 2},
	}
}

// atomic compares an atomic operation. Each has a form of its own.
func (b *body) atomic(s *lowered.Stmt, c *stmt) {
	of := s.Args[0].Type.Elem
	if s.Word == "registerload" || s.Word == "registerstore" {
		b.register(s, c, of)
		return
	}
	form := atomicForms()[s.Word]
	var first *local
	if c.op == blockStmt && c.local != nil && len(c.body) == 1 {
		// The variable has the value of `add`, or the expected one of `cas`. No
		// other one of the function has its name: the parser refuses that.
		first, c = c.local, c.body[0]
	}
	if (first != nil) != (s.Word == "add" || s.Word == "cas") {
		b.fail("the C has a variable for an atomic %s, or none", s.Word)
		return
	}
	if first != nil {
		b.stores(first.value, first.typ, s.Args[1], "keeps")
		if why := b.p.ts.pair(first.typ, of); why != "" {
			b.fail("%s", why)
		}
	}
	e := c.value
	if c.op == valueStmt && e.op == castExpr && isVoid(e.typ) {
		e = e.x
	} else if c.op == valueStmt && s.Word != "store" {
		b.fail("the C has no statement for an atomic %s", s.Word)
		return
	}
	if s.Word == "add" {
		// vr_add_T(atomic_fetch_add(...), value): the new value, also where
		// nobody wants it.
		add := "vr_add_" + suffix(of)
		if e.op != callExpr || e.x.op != nameExpr || e.x.text != add || len(e.args) != 2 || !isName(e.args[1], first.name) {
			b.fail("the C does not work out what an atomic add gives")
			return
		}
		e = e.args[0]
	}
	if e.op != callExpr || !isName(e.x, form.function) || len(e.args) != 1+form.values {
		b.fail("the C has no %s for an atomic %s", form.function, s.Word)
		return
	}
	b.object(e.args[0], s.Args[0], func(t *ctype) bool { return t.atomic })
	values := e.args[1:]
	switch s.Word {
	case "add":
		if !isName(values[0], first.name) {
			b.fail("adds something else than the value")
		}
	case "cas":
		if values[0].op != addressExpr || !isName(values[0].x, first.name) {
			b.fail("does not expect the value")
		}
		b.gets(values[1], s.Args[2], of)
	default:
		for i, a := range values {
			b.gets(a, s.Args[i+1], of)
		}
	}
	switch {
	case c.op == assignStmt && s.Place != nil:
		b.place(c.place, s.Place)
	case c.op == assignStmt || s.Place != nil:
		b.fail("one side keeps the result of the atomic operation, and the other does not")
	}
	b.same()
}

// calledName is the name of the function that an expression calls, or "".
func calledName(e *expr) string {
	if e.op != callExpr || e.x.op != nameExpr {
		return ""
	}
	return e.x.text
}

func isName(e *expr, name string) bool { return e.op == nameExpr && e.text == name }

// suffix names a type as the functions of the head do.
func suffix(t *lowered.Type) string {
	return map[lowered.Kind]string{lowered.Int8: "s8", lowered.Int16: "s16", lowered.Int32: "s32", lowered.Int64: "s64",
		lowered.Uint8: "u8", lowered.Uint16: "u16", lowered.Uint32: "u32", lowered.Uint64: "u64"}[t.Kind]
}

// gets compares a value of an atomic operation, which has the type of the
// object.
func (b *body) gets(c *expr, want *lowered.Expr, of *lowered.Type) {
	x := b.eval.value(c)
	if x.typ.kind != nullKind {
		if why := b.p.ts.pair(x.typ, of); why != "" {
			b.fail("%s", why)
		}
	}
	if text, ok := b.eval.equal(x, b.want, want); !ok {
		b.fail("the value of the atomic operation is %s", text)
	}
}

// object compares the address of an atomic operation or of a register: a cast to
// a pointer to an object of the type, which is atomic or volatile.
func (b *body) object(c *expr, want *lowered.Expr, right func(t *ctype) bool) *ctype {
	if c.op != castExpr || c.typ.kind != pointerKind || !right(c.typ.elem) {
		b.fail("the object of the operation is not taken for an atomic or a volatile one")
		return nil
	}
	typ := *c.typ.elem
	typ.atomic, typ.volatile = false, false
	if why := b.p.ts.pair(&typ, want.Type.Elem); why != "" {
		b.fail("%s", why)
	}
	x := b.eval.value(c.x)
	if at := b.want.Value(want); !x.typ.address() || x.term != at {
		b.fail("the operation is on %s, and in the lowered form on %s", b.want.T.Text(x.term), b.want.T.Text(at))
	}
	return &typ
}

// register compares one access to a register of a device: through a pointer to a
// volatile object.
func (b *body) register(s *lowered.Stmt, c *stmt, of *lowered.Type) {
	volatile := func(t *ctype) bool { return t.volatile && !t.atomic }
	if c.op != assignStmt {
		b.fail("the C has no access for an atomic %s", s.Word)
		return
	}
	if s.Word == "registerstore" {
		if c.place.op != derefExpr {
			b.fail("the C has no access for an atomic %s", s.Word)
			return
		}
		b.object(c.place.x, s.Args[0], volatile)
		b.gets(c.value, s.Args[1], of)
		b.same()
		return
	}
	if c.value.op != derefExpr || s.Place == nil {
		b.fail("the C has no access for an atomic %s", s.Word)
		return
	}
	typ := b.object(c.value.x, s.Args[0], volatile)
	if to := b.place(c.place, s.Place); typ != nil && !b.assignable(typ, to) {
		b.fail("a %s is kept as a %s, which C would convert", typ, to)
	}
	b.same()
}
