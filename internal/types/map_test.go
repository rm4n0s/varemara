package types

import (
	"strings"
	"testing"
)

// TestMapTypes checks what the expressions of a map are (SPEC §5): an
// element is a value of the type of the elements, without an address,
// and with a second value when two are asked for; len is an int; make
// gives the map; range gives a key and a value; nil is a map.
func TestMapTypes(t *testing.T) {
	const src = `package p

type Point struct{ X, Y int }

type Index map[string][]Point

var m map[Point]float64

var index Index

var empty map[string]bool = nil

func f(k Point, s string) {
	_ = m[k]
	_ = index[s]
	_ = index[s][0].X
	v, ok := m[k]
	list, found := (index[s])
	_, _, _, _ = v, ok, list, found
	m[k] = 1
	m[k] += 2
	_ = len(index)
	_ = m == nil
	for key, value := range index {
		_, _ = key, value
	}
	made := make(Index, 10)
	lit := map[Point]string{{1, 2}: "a"}
	_, _ = made, lit
	delete(m, k)
}
`
	res, diags := checkSource(t, src)
	if len(diags) != 0 {
		t.Fatalf("diagnostics:\n%s", strings.Join(diags, "\n"))
	}
	type fact struct {
		typ         string
		addressable bool
	}
	got := map[string][]fact{}
	for e, tv := range res.Info.Types {
		text := ExprString(e)
		got[text] = append(got[text], fact{tv.Type.String(), tv.Addressable()})
	}
	has := func(expr string, want fact) {
		t.Helper()
		for _, f := range got[expr] {
			if f == want {
				return
			}
		}
		t.Errorf("%s: %+v, want %+v among them", expr, got[expr], want)
	}
	has("m[k]", fact{"float64", false})
	has("m[k]", fact{"(float64, bool)", false}) // in "v, ok := m[k]"
	has("index[s]", fact{"[]p.Point", false})
	has("index[s]", fact{"([]p.Point, bool)", false})
	has("index[s][0].X", fact{"int", true}) // an element of the slice, which has its own memory
	has("len(index)", fact{"int", false})
	has("make(Index, 10)", fact{"p.Index", false})
	has("map[Point]string{…}", fact{"map[p.Point]string", false})

	for name, want := range map[string]string{
		"v": "float64", "ok": "bool", "list": "[]p.Point", "found": "bool",
		"key": "string", "value": "[]p.Point", "made": "p.Index", "lit": "map[p.Point]string",
	} {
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
