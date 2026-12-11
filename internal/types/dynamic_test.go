package types

import (
	"strings"
	"testing"
)

// TestDynamicTypes checks what the expressions of a dynamic array are
// (SPEC §5): an element has the type of the elements and an address; a
// slice expression is a slice, a view; len and cap are ints that are no
// constants; append has the type of the array; make gives the array, and
// a second value when two are asked for; nil is its zero value.
func TestDynamicTypes(t *testing.T) {
	const src = `package p

type Vec struct{ X, Y float64 }

type Names [dynamic]string

var a [dynamic]int

var v [dynamic]Vec

var names Names

func f(i, j int) {
	_ = a[i]
	_ = v[i].X
	_ = &v[i]
	_ = a[i:j]
	_ = a[:j:j]
	_ = names[1:]
	_ = len(a)
	_ = cap(names)
	_ = a == nil
	a = append(a, i)
	names = append(names, "x")
	a = a[:j]
	for k, e := range v {
		_, _ = k, e
	}
	m := make([dynamic]Vec, i, j)
	n, ok := make(Names, i)
	_, _, _ = m, n, ok
	_ = copy(a, a[1:])
}
`
	res, diags := checkSource(t, src)
	if len(diags) != 0 {
		t.Fatalf("diagnostics:\n%s", strings.Join(diags, "\n"))
	}
	type fact struct {
		typ         string
		addressable bool
		constant    bool
	}
	got := map[string]fact{}
	for e, tv := range res.Info.Types {
		got[ExprString(e)] = fact{tv.Type.String(), tv.Addressable(), tv.IsConst()}
	}
	for expr, want := range map[string]fact{
		"a[i]":                     {"int", true, false},
		"v[i].X":                   {"float64", true, false},
		"&v[i]":                    {"*p.Vec", false, false},
		"a[i:j]":                   {"[]int", false, false},
		"a[:j:j]":                  {"[]int", false, false},
		"names[1:]":                {"[]string", false, false},
		"len(a)":                   {"int", false, false},
		"cap(names)":               {"int", false, false},
		"append(a, i)":             {"[dynamic]int", false, false},
		"append(names, \"x\")":     {"p.Names", false, false},
		"a[:j]":                    {"[]int", false, false},
		"make([dynamic]Vec, i, j)": {"[dynamic]p.Vec", false, false},
		"make(Names, i)":           {"(p.Names, bool)", false, false},
		"copy(a, a[1:])":           {"int", false, false},
	} {
		if got[expr] != want {
			t.Errorf("%s: %+v, want %+v", expr, got[expr], want)
		}
	}
	for name, want := range map[string]string{"k": "int", "e": "p.Vec", "m": "[dynamic]p.Vec", "n": "p.Names", "ok": "bool"} {
		found := false
		for id, obj := range res.Info.Defs {
			if id.Name == name && obj != nil {
				found = true
				if obj.Type().String() != want {
					t.Errorf("%s has the type %s, want %s", name, obj.Type(), want)
				}
			}
		}
		if !found {
			t.Errorf("no variable %s", name)
		}
	}
}
