package c

import (
	"github.com/rm4n0s/varemara/check/lowered"
	"github.com/rm4n0s/varemara/check/meaning"
	"github.com/rm4n0s/varemara/check/x86"
)

// A helper is a function of the head: what it takes and gives, and what that
// is, as a term. TestHelpers calls each of them with many values, built by a C
// compiler from the text of the head, and compares what they give with the
// terms.
type helper struct {
	params []kind
	result kind
	do     func(m *meaning.Meaning, args []*x86.Term) *x86.Term
}

// helpers are the functions of the head that the shapes of SHAPES-c.md use, by
// their names, for a word of so many bytes.
func helpers(word int64) map[string]helper {
	list := map[string]helper{}
	of := map[string]kind{"s8": s8Kind, "s16": s16Kind, "s32": s32Kind, "s64": s64Kind, "u8": u8Kind, "u16": u16Kind, "u32": u32Kind, "u64": u64Kind,
		"f32": f32Kind, "f64": f64Kind, "bool": boolKind, "ptr": wordKind(word)}
	one := func(name, word string, t kind) {
		list["vr_"+name] = helper{[]kind{t}, t, func(m *meaning.Meaning, args []*x86.Term) *x86.Term {
			return m.OnOne((&ctype{kind: t}).basic(), word, args[0])
		}}
	}
	two := func(name, word string, x, y, result kind) {
		list["vr_"+name] = helper{[]kind{x, y}, result, func(m *meaning.Meaning, args []*x86.Term) *x86.Term {
			e := &lowered.Expr{Op: lowered.Binary, Word: word, Type: (&ctype{kind: result}).basic(),
				X: &lowered.Expr{Type: (&ctype{kind: x}).basic()}, Y: &lowered.Expr{Type: (&ctype{kind: y}).basic()}}
			return m.Binary(e, args[0], args[1])
		}}
	}
	for suffix, t := range of {
		integer := suffix != "ptr" && !(&ctype{kind: t}).float() && t != boolKind
		number := integer || (&ctype{kind: t}).float()
		if number {
			for name, word := range map[string]string{"add": "+", "sub": "-", "mul": "*", "div": "/"} {
				two(name+"_"+suffix, word, t, t, t)
			}
			one("neg_"+suffix, "neg", t)
		}
		if integer {
			for name, word := range map[string]string{"rem": "%", "andnot": "&^"} {
				two(name+"_"+suffix, word, t, t, t)
			}
			two("shl_"+suffix, "<<?", t, u64Kind, t)
			two("shr_"+suffix, ">>?", t, u64Kind, t)
			one("compl_"+suffix, "compl", t)
			list["vr_float_to_"+suffix] = helper{[]kind{f64Kind}, t, func(m *meaning.Meaning, args []*x86.Term) *x86.Term {
				return m.Saturate((&ctype{kind: t}).basic(), &lowered.Type{Kind: lowered.Float64}, args[0])
			}}
		}
		if integer || t == boolKind {
			for name, word := range map[string]string{"and": "&", "or": "|", "xor": "^"} {
				two(name+"_"+suffix, word, t, t, t)
			}
		}
		for name, word := range map[string]string{"eq": "==", "ne": "!=", "lt": "<", "le": "<=", "gt": ">", "ge": ">="} {
			if t != boolKind || word == "==" || word == "!=" {
				two(name+"_"+suffix, word, t, t, boolKind)
			}
		}
		if (&ctype{kind: t}).signed() {
			from := t - s8Kind + u8Kind
			list["vr_"+suffix] = helper{[]kind{from}, t, func(m *meaning.Meaning, args []*x86.Term) *x86.Term {
				return m.Extend((&ctype{kind: t}).basic(), args[0])
			}}
		}
	}
	one("not_bool", "not", boolKind)
	one("sqrt", "sqrt", f64Kind)
	one("bitlen_u64", "bitlen", u64Kind)
	one("zeros_u64", "trailingzeros", u64Kind)
	two("mulhigh_u64", "*high", u64Kind, u64Kind, u64Kind)
	return list
}
