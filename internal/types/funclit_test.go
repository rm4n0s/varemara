package types

import (
	"sort"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/ast"
)

// TestCaptures checks which variables of the functions around it the
// checker finds for every function literal (SPEC §5.2): the variables,
// parameters and results of those functions that the literal uses, itself
// or in a literal inside it, in the order of their first use; never a variable of the package, and never one that the literal declares.
// covers: VR-0977
func TestCaptures(t *testing.T) {
	const src = `package p

var global int

func f(param int) (result int) {
	local := 1
	other := 2
	_ = other
	a := func() int { return 42 }
	b := func(n int) int {
		own := n + global
		return own + local + param + local
	}
	c := func() {
		result = param
		d := func() int {
			inner := local
			e := func() int { return inner + other }
			return e()
		}
		_ = d
	}
	shadow := func(local int) int { return local }
	_, _, _, _ = a, b, c, shadow
	return 0
}

var v = func() int {
	x := 1
	return func() int { return x + global }()
}
`
	res, diags := checkSource(t, src)
	if len(diags) != 0 {
		t.Fatalf("unexpected diagnostics:\n%s", strings.Join(diags, "\n"))
	}
	got := map[string]string{}
	for lit, vars := range res.Info.Captures {
		var names []string
		for _, v := range vars {
			names = append(names, v.Name())
		}
		got[lineOf(t, src, lit)] = strings.Join(names, " ")
	}
	want := map[string]string{
		"9":  "",
		"10": "local param",
		"14": "result param local other",
		"16": "local other",
		"18": "inner other",
		"23": "",
		"28": "",
		"30": "x",
	}
	if len(got) != len(want) {
		t.Errorf("%d function literals, want %d", len(got), len(want))
	}
	for line, names := range want {
		have, found := got[line]
		if !found {
			t.Errorf("no function literal on line %s", line)
		} else if have != names {
			t.Errorf("the literal on line %s uses %q, want %q", line, have, names)
		}
	}
}

// TestMethodsAsValues checks the types of "x.m" and "T.m" and what the
// checker records for them.
func TestMethodsAsValues(t *testing.T) {
	const src = `package p

type T struct{}

func (T) value(n int) string { return "" }

func (*T) pointer(a, b int) (int, bool) { return 0, false }

type I interface {
	value(n int) string
}

func f(t T, p *T, i I) {
	_ = t.value
	_ = p.value
	_ = p.pointer
	_ = i.value
	_ = T.value
	_ = (*T).value
	_ = (*T).pointer
	_ = I.value
}
`
	res, diags := checkSource(t, src)
	if len(diags) != 0 {
		t.Fatalf("unexpected diagnostics:\n%s", strings.Join(diags, "\n"))
	}
	var got []string
	for e, s := range res.Info.Selections {
		if s.Method() == nil {
			continue
		}
		kind := "value"
		if s.MethodExpr() {
			kind = "expression"
		}
		if s.Indirect() {
			kind += " through a pointer"
		}
		got = append(got, ExprString(e)+": "+res.Info.TypeOf(ast.Expr(e)).String()+" ("+kind+")")
	}
	sort.Strings(got)
	want := []string{
		"(*T).pointer: func(*p.T, a int, b int) (int, bool) (expression through a pointer)",
		"(*T).value: func(*p.T, n int) string (expression through a pointer)",
		"I.value: func(p.I, n int) string (expression)",
		"T.value: func(p.T, n int) string (expression)",
		"i.value: func(n int) string (value)",
		"p.pointer: func(a int, b int) (int, bool) (value through a pointer)",
		"p.value: func(n int) string (value through a pointer)",
		"t.value: func(n int) string (value)",
	}
	if !sameLines(got, want) {
		t.Errorf("the methods as values:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}
