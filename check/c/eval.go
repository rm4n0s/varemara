package c

import (
	"fmt"

	"github.com/rm4n0s/varemara/check/lowered"
	"github.com/rm4n0s/varemara/check/meaning"
	"github.com/rm4n0s/varemara/check/x86"
)

// A value is what an expression of C gives: a term, or, for a struct, the bytes
// at an address.
type value struct {
	typ  *ctype
	term *x86.Term
	all  meaning.Whole
}

// An object is something of C with an address.
type object struct {
	typ  *ctype
	addr *x86.Term
}

// An evaluator works out expressions of C, as C11 defines them. What C11 leaves
// undefined or open is no value here: it fails.
type evaluator struct {
	ts      *types
	m       *meaning.Meaning
	helpers map[string]helper
	find    func(name string) (object, bool)    // a variable
	code    func(name string) (*x86.Term, bool) // the address of a function
	why     string
}

func (v *evaluator) fail(format string, args ...any) {
	if v.why == "" {
		v.why = fmt.Sprintf(format, args...)
	}
}

func (v *evaluator) nothing(t *ctype) value {
	return value{typ: t, term: v.m.T.Undefined()}
}

func isVoid(t *ctype) bool { return t.kind == voidKind }

// place is the object that an expression stands for.
func (v *evaluator) place(e *expr) object {
	none := object{&ctype{kind: voidKind}, v.m.T.Num(0)}
	switch e.op {
	case nameExpr:
		if o, ok := v.find(e.text); ok {
			return o
		}
		v.fail("the C has no variable %s", e.text)
		return none
	case derefExpr:
		p := v.value(e.x)
		if p.typ.kind != pointerKind || isVoid(p.typ.elem) {
			v.fail("reads through a %s", p.typ)
			return none
		}
		return object{p.typ.elem, p.term}
	case fieldExpr:
		x := v.place(e.x)
		if x.typ.kind != structKind {
			v.fail("asks a %s for the field %s", x.typ, e.text)
			return none
		}
		s := v.ts.f.structs[x.typ.name]
		if s == nil {
			v.fail("%s has no body", x.typ)
			return none
		}
		f := s.field(e.text)
		at, ok := s.offsets[e.text]
		if len(s.fields) == 1 {
			ok = true // the only one is the first one, which lies at the start (6.7.2.1)
		}
		if f == nil || !ok {
			v.fail("%s has no field %s with a known place", x.typ, e.text)
			return none
		}
		return object{f.typ, v.m.T.Add(x.addr, v.m.Num(at))}
	case indexExpr:
		x := v.place(e.x)
		i := v.value(e.y)
		if x.typ.kind != arrayKind || !i.typ.signed() && !i.typ.unsigned() {
			v.fail("asks a %s for an element", x.typ)
			return none
		}
		return object{x.typ.elem, v.m.T.Add(x.addr, v.m.T.Mul(i.term, v.m.Num(v.ts.size(x.typ.elem))))}
	default:
		v.fail("line %d stores to what is no place", e.line)
		return none
	}
}

// value is what an expression gives.
func (v *evaluator) value(e *expr) value {
	t := v.m.T
	switch e.op {
	case numberExpr:
		return value{typ: e.typ, term: t.Num(e.bits)}
	case negExpr:
		x := v.value(e.x)
		if e.x.op != numberExpr || !x.typ.signed() && !x.typ.float() {
			v.fail("line %d: a minus stands in front of what is no number with a sign", e.line)
			return x
		}
		// A number that has a type is not the least one of it, so its opposite has
		// that type too.
		x.term = v.m.OnOne(x.typ.basic(), "neg", x.term)
		return x
	case zeroExpr:
		if e.typ.kind != structKind {
			v.fail("line %d: {0} is no value of a %s", e.line, e.typ)
		}
		return value{typ: e.typ, all: meaning.Whole{Zero: true, Size: v.ts.size(e.typ)}}
	case castExpr:
		return v.cast(e)
	case addressExpr:
		o := v.place(e.x)
		if o.typ.volatile || o.typ.atomic {
			v.fail("line %d: takes the address of a %s", e.line, o.typ)
		}
		return value{typ: &ctype{kind: pointerKind, elem: o.typ}, term: o.addr}
	case sumExpr:
		return v.sum(e)
	case nilExpr:
		x := v.value(e.x)
		if !x.typ.address() {
			v.fail("line %d: asks a %s for NULL", e.line, x.typ)
		}
		return value{typ: &ctype{kind: boolKind}, term: t.Compare(x86.Same, v.m.Number(v.ts.address, x.term), t.Num(0))}
	case callExpr:
		return v.help(e)
	case nameExpr:
		if _, ok := v.find(e.text); !ok {
			if at, ok := v.code(e.text); ok {
				return value{typ: &ctype{kind: functionKind}, term: at}
			}
		}
	}
	o := v.place(e)
	return v.load(o)
}

// load is what an object holds.
func (v *evaluator) load(o object) value {
	typ := *o.typ
	typ.volatile = false
	switch {
	case typ.atomic || isVoid(&typ) || typ.kind == arrayKind:
		v.fail("reads a %s as a value", o.typ)
		return v.nothing(&typ)
	case typ.kind == structKind:
		return value{typ: &typ, all: meaning.Whole{Addr: o.addr, Size: v.ts.size(&typ)}}
	}
	return value{typ: &typ, term: v.m.Load(v.ts.basic(&typ), o.addr)}
}

// sum is an address and a number of elements. C11 (6.5.6) wants the address to
// stay in the object; the lowered form says the same of `+ptr`.
func (v *evaluator) sum(e *expr) value {
	x, y := v.value(e.x), v.value(e.y)
	if x.typ.kind != pointerKind || isVoid(x.typ.elem) || !y.typ.signed() && !y.typ.unsigned() {
		v.fail("line %d adds a %s and a %s", e.line, x.typ, y.typ)
		return x
	}
	x.term = v.m.T.Add(x.term, v.m.T.Mul(y.term, v.m.Num(v.ts.size(x.typ.elem))))
	return x
}

// help is a call of a function of the head.
func (v *evaluator) help(e *expr) value {
	h, ok := v.helpers[e.x.text]
	if e.x.op != nameExpr || !ok {
		v.fail("line %d calls a function inside of an expression", e.line)
		return v.nothing(&ctype{kind: s32Kind})
	}
	result := &ctype{kind: h.result}
	if len(e.args) != len(h.params) {
		v.fail("%s has %d arguments", e.x.text, len(e.args))
		return v.nothing(result)
	}
	var args []*x86.Term
	for i, a := range e.args {
		x := v.value(a)
		if x.typ.kind != h.params[i] {
			v.fail("%s gets a %s", e.x.text, x.typ)
			return v.nothing(result)
		}
		args = append(args, x.term)
	}
	return value{typ: result, term: h.do(v.m, args)}
}

// cast is C11 6.3 and 6.5.4.
func (v *evaluator) cast(e *expr) value {
	to := e.typ
	if e.x.op == nameExpr && to.kind == pointerKind {
		// The name of constant bytes stands for the address of the first one.
		if o, ok := v.find(e.x.text); ok && o.typ.kind == arrayKind && sameType(o.typ.elem, to.elem) {
			return value{typ: to, term: o.addr}
		}
	}
	return v.converted(v.value(e.x), to, e.line)
}

// converted is a value as another type.
func (v *evaluator) converted(x value, to *ctype, line int) value {
	from := x.typ
	out := value{typ: to, term: x.term}
	word := wordKind(v.ts.address.Size())
	number := func(t *ctype) bool { return t.kind == boolKind || t.signed() || t.unsigned() }
	switch {
	case from.kind == structKind || to.kind == structKind || isVoid(to) || to.volatile || to.atomic:
	case sameType(from, to), from.kind == nullKind && to.address(), from.address() && to.address() && (from.kind == functionKind) == (to.kind == functionKind):
		return out
	case from.address() && to.kind == word:
		out.term = v.m.Number(v.ts.address, x.term) // E-4: the number of an address is the address
		return out
	case from.kind == word && to.address():
		return out // E-4
	case to.kind == boolKind && number(from):
		out.term = v.m.T.Compare(x86.Same, x.term, v.m.T.Num(0))
		out.term = v.m.T.Xor(out.term, v.m.T.Num(1))
		return out
	case number(from) && to.unsigned(), number(from) && to.float(), from.float() && to.float():
		// To a number without a sign the lowest bits stay (6.3.1.3). To a float
		// C11 leaves open which of the two nearest ones it is (6.3.1.4, 6.3.1.5);
		// the compilers take the nearest, as IEEE 754 says (VALIDATION.md).
		out.term = v.m.Convert(to.basic(), from.basic(), x.term)
		return out
	case number(from) && to.signed():
		n, constant := x.term.Num, x.term.Op == x86.Number
		fits := !from.signed() && from.size() < to.size() || from.signed() && from.size() <= to.size() ||
			constant && v.m.Extend(to.basic(), x.term) == x.term && (from.signed() || int64(n) >= 0)
		if fits {
			return out
		}
		v.fail("line %d: a %s may not fit into a %s, and C11 leaves open what the cast gives", line, from, to)
		return out
	}
	v.fail("line %d: C has no cast of a %s to a %s", line, from, to)
	return v.nothing(to)
}

// equal says whether the value is the one of the lowered form, of which the
// meaning is m.
func (v *evaluator) equal(have value, m *meaning.Meaning, e *lowered.Expr) (string, bool) {
	if e.Type.Aggregate() {
		if e.Type.Size() == 0 {
			return "a number in place of a struct", have.typ.kind == structKind
		}
		want := m.All(e)
		switch {
		case have.typ.kind != structKind:
			return "a number in place of a struct", false
		case have.all != want:
			return v.whole(have.all) + ", and the lowered form " + v.whole(want), false
		}
		return "", true
	}
	want := m.Value(e)
	if have.typ.kind == structKind {
		return "a struct in place of a number", false
	}
	return m.T.Text(have.term) + ", and the lowered form " + m.T.Text(want), have.term == want
}

func (v *evaluator) whole(w meaning.Whole) string {
	if w.Zero {
		return fmt.Sprintf("%d zeros", w.Size)
	}
	return fmt.Sprintf("the %d bytes at %s", w.Size, v.m.T.Text(w.Addr))
}
