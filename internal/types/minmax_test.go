package types

import (
	"strings"
	"testing"
)

// TestMinMaxConstants checks the type and the value of min and max of
// constants (SPEC §4.4), by the rules of Go: the result of constants is a
// constant, untyped constants of different kinds take the larger kind, a
// typed constant keeps its type, and the smaller or the larger of the
// values is the one that stays.
func TestMinMaxConstants(t *testing.T) {
	tests := []struct {
		decl string // what follows "const c"
		typ  string
		val  string
	}{
		{"= min(3, 1, 2)", "untyped int", "1"},
		{"= max(3, 1, 2)", "untyped int", "3"},
		{"= min(7)", "untyped int", "7"},
		{"= max(-1)", "untyped int", "-1"},
		{"= min(1, 2.5)", "untyped float", "1"},
		{"= max(1, 2.5)", "untyped float", "2.5"},
		{"= max('a', 1)", "untyped rune", "97"},
		{"= min(1.5, 'a')", "untyped float", "1.5"},
		{`= min("pear", "apple")`, "untyped string", `"apple"`},
		{`= max("a", "b", "ab")`, "untyped string", `"b"`},
		{"= min(1<<100, 1<<99)", "untyped int", "633825300114114700748351602688"},
		{"int8 = min(100, 120)", "int8", "100"},
		{"float32 = max(1, 2.5)", "float32", "2.5"},
		{"uint8 = min(200, 250)", "uint8", "200"},
		{"= min(T, 9)", "int16", "7"},
		{"= max(T, 3)", "int16", "7"},
		{"= max(T, T)", "int16", "7"},
		{"= max(F, 1)", "float64", "2.5"},
		{"= min(F, 1)", "float64", "1"},
		{"= min(S, \"b\")", "p.Name", `"b"`},
		{"= max(N, 10, 9)", "untyped int", "10"},
		{"= max(min(1, 2), 0) + min(5, 4)", "untyped int", "5"},
		{"= len(min(\"ab\", \"abc\"))", "int", "2"},
	}
	for _, tt := range tests {
		t.Run(tt.decl, func(t *testing.T) {
			res := mustCheck(t, `package p
type Name string
const T int16 = 7
const F float64 = 2.5
const S Name = "x"
const N = 10
const c `+tt.decl+"\n")
			c := lookup(t, res, "c").(*Const)
			if got := c.Type().String(); got != tt.typ {
				t.Errorf("type = %s, want %s", got, tt.typ)
			}
			if got := c.Val().String(); got != tt.val {
				t.Errorf("value = %s, want %s", got, tt.val)
			}
		})
	}
}

// TestMinMaxTypes checks the type of min and max of values: a constant
// among them takes the type of the others, an untyped result takes its default type, and each argument gets the type of the result.
// covers: VR-0290
func TestMinMaxTypes(t *testing.T) {
	const src = `package p

type Meters int

func f(i int, u uint8, x float32, s string, m Meters) {
	_ = min(i, 2)
	_ = max(u, 200)
	_ = min(x, 1)
	_ = max(s, "a", "b")
	_ = min(m, 5)
	_ = min(1, 2.5)
	_ = max('a', 3)
	_ = min(i)
}
`
	res, diags := checkSource(t, src)
	if len(diags) != 0 {
		t.Fatalf("diagnostics:\n%s", strings.Join(diags, "\n"))
	}
	want := map[string]string{
		"min(i, 2)":            "int",
		"max(u, 200)":          "uint8",
		"min(x, 1)":            "float32",
		"max(s, \"a\", \"b\")": "string",
		"min(m, 5)":            "p.Meters",
		"min(1, 2.5)":          "float64",
		"max('a', 3)":          "rune",
		"min(i)":               "int",
	}
	got := map[string]string{}
	for e, tv := range res.Info.Types {
		got[ExprString(e)] = tv.Type.String()
	}
	for expr, typ := range want {
		if got[expr] != typ {
			t.Errorf("%s has the type %q, want %q", expr, got[expr], typ)
		}
	}
	// The constants among the arguments got the type of the result.
	for expr, typ := range map[string]string{"2": "int", "200": "uint8", "5": "p.Meters"} {
		if got[expr] != typ {
			t.Errorf("the argument %s has the type %q, want %q", expr, got[expr], typ)
		}
	}
}

// TestClearOf checks what clear takes (SPEC §4.4): a map, a slice or a
// dynamic array, also through a type parameter and a declared type, and
// no array, no pointer to one, nothing else, and not as a value.
func TestClearOf(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want []string
	}{
		{"map", "func f(m map[string]int) { clear(m) }", nil},
		{"slice", "func f(s []byte) { clear(s) }", nil},
		{"dynamic array", "func f(d [dynamic]string) { clear(d) }", nil},
		{"a part of an array", "func f(a [4]int) { clear(a[1:]) }", nil},
		{"declared types", "type M map[int]bool\ntype S []M\nfunc f(m M, s S) { clear(m); clear(s) }", nil},
		{"type parameters", "func f[S ~[]E, E any](s S) { clear(s) }\nfunc g[M ~map[K]V, K comparable, V any](m M) { clear(m) }\nfunc h() { f([]int{1}); g(map[int]int{}) }", nil},
		{"an array", "func f(a [4]int) { clear(a) }", []string{"a.vare:3:26: invalid argument: cannot clear a (variable of type [4]int): argument must be a map, a slice or a dynamic array"}},
		{"a pointer to an array", "func f(a *[4]int) { clear(a) }", []string{"a.vare:3:27: invalid argument: cannot clear a (variable of type *[4]int): argument must be a map, a slice or a dynamic array"}},
		{"a string", "func f(s string) { clear(s) }", []string{"a.vare:3:26: invalid argument: cannot clear s (variable of type string): argument must be a map, a slice or a dynamic array"}},
		{"nothing", "func f() { clear() }", []string{"a.vare:3:18: not enough arguments for clear (expected 1, found 0)"}},
		{"two", "func f(s []int) { clear(s, s) }", []string{"a.vare:3:28: too many arguments for clear (expected 1, found 2)"}},
		{"as a value", "func f(s []int) { _ = clear(s) }", []string{"a.vare:3:23: clear(s) (no value) used as value"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, diags := checkSource(t, "package p\n\n"+tt.src+"\n")
			if strings.Join(diags, "\n") != strings.Join(tt.want, "\n") {
				t.Errorf("diagnostics:\n%s\nwant:\n%s", strings.Join(diags, "\n"), strings.Join(tt.want, "\n"))
			}
		})
	}
}
