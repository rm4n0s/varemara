package types

import (
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/ast"
)

// TestAllocTypes checks the types that new and make give (SPEC §11.2): a
// pointer to the type and the slice; with two places on the left a second
// value, a bool, and the expression itself is then recorded with both; an
// allocator as the last argument changes nothing of that.
func TestAllocTypes(t *testing.T) {
	rt, diags := checkConfig(t, &Config{Path: RuntimePath}, allocatorRuntime)
	if len(diags) != 0 {
		t.Fatalf("the runtime has diagnostics:\n%s", strings.Join(diags, "\n"))
	}
	const src = `package p

type Vec struct{ X, Y float64 }

type Bytes []byte

var n = 3

var (
	a = new(int)
	b = new(Vec, context.allocator)
	c = new([4]*Vec)
	d = make([]int, n)
	e = make([]Vec, n, 2*n)
	f = make(Bytes, 4, context.temp)
	g = make([][]string, n, n, context.allocator)
	h = make([]int, n, nil)
)

var i, iok = new(Vec)
var j, jok = make([]uint8, n, context.allocator)

func fn() {
	k, kok := new(*int)
	var l []Vec
	var lok bool
	l, lok = (make([]Vec, 1))
	_, _, _, _ = k, kok, l, lok
}
`
	res, diags := checkConfig(t, &Config{Path: "p", Runtime: rt.Pkg}, src)
	if len(diags) != 0 {
		t.Fatalf("diagnostics:\n%s", strings.Join(diags, "\n"))
	}
	for name, want := range map[string]string{
		"a": "*int", "b": "*p.Vec", "c": "*[4]*p.Vec",
		"d": "[]int", "e": "[]p.Vec", "f": "p.Bytes", "g": "[][]string", "h": "[]int",
		"i": "*p.Vec", "iok": "bool", "j": "[]uint8", "jok": "bool",
	} {
		obj := res.Pkg.Scope().Lookup(name)
		if obj == nil {
			t.Errorf("no variable %s", name)
			continue
		}
		if got := obj.Type().String(); got != want {
			t.Errorf("%s has the type %s, want %s", name, got, want)
		}
	}

	// What the checker recorded for each call of new and make: one
	// value, or the pair when two were asked for.
	got := map[string]string{}
	for e, tv := range res.Info.Types {
		call, ok := e.(*ast.CallExpr)
		if !ok {
			continue
		}
		if id, ok := call.Fun.(*ast.Ident); ok && (id.Name == "new" || id.Name == "make") {
			got[ExprString(call)] = tv.Type.String()
		}
	}
	for expr, want := range map[string]string{
		"new(int)":                            "*int",
		"make([]int, n)":                      "[]int",
		"make(Bytes, 4, context.temp)":        "p.Bytes",
		"new(Vec)":                            "(*p.Vec, bool)",
		"make([]uint8, n, context.allocator)": "([]uint8, bool)",
		"new(*int)":                           "(**int, bool)",
		"make([]Vec, 1)":                      "([]p.Vec, bool)",
	} {
		if got[expr] != want {
			t.Errorf("%s is recorded with the type %q, want %q", expr, got[expr], want)
		}
	}
}

// TestAllocWithoutRuntime checks that new, make and free need the runtime
// only for an allocator that the call names: the type of that argument is
// the runtime's.
func TestAllocWithoutRuntime(t *testing.T) {
	const src = `package p

func f(a any) {
	p := new(int)
	s := make([]int, 2)
	free(p)
	free(s)
	q := new(int, a)
	free(q, a)
	freeAll(a)
	_ = make([]int, 2, a)
}
`
	_, diags := checkConfig(t, &Config{Path: "p"}, src)
	want := []string{
		"a.vare:8:16: an allocator for new needs the package runtime, which this package is checked without",
		"a.vare:9:10: an allocator for free needs the package runtime, which this package is checked without",
		"a.vare:10:10: an allocator for freeAll needs the package runtime, which this package is checked without",
		"a.vare:11:21: an allocator for make needs the package runtime, which this package is checked without",
	}
	if strings.Join(diags, "\n") != strings.Join(want, "\n") {
		t.Errorf("diagnostics:\n%s\nwant:\n%s", strings.Join(diags, "\n"), strings.Join(want, "\n"))
	}
}

// TestReturnedAddress checks what a return statement may not return: the address of a variable of the function or of a literal, and, from step
// 53.7 on, a slice literal and a slice of an array of the function, also
// through an address that stands in front of the array (SPEC §11.2). Each case is a function of its own; want is a part of its one
// diagnostic, or empty when the function is right.
// covers: VR-0974
func TestReturnedAddress(t *testing.T) {
	const (
		literal = "cannot return a slice literal: its elements are a variable of this function, which is gone after the return (SPEC §11.2); take the memory from an allocator with make"
		ofLit   = "cannot return a slice of a literal: the literal is a variable of this function, which is gone after the return (SPEC §11.2); take the memory from an allocator with make"
		gone    = " is a variable of this function, which is gone after the return (SPEC §11.2); take the memory from an allocator with make"
	)
	const decls = `package p

type List []int

type Row [4]int

type Box struct {
	rows [2][4]int
	p    *[4]int
}

var global [4]int

`
	for _, tc := range []struct{ name, src, want string }{
		{"address", `func f() *int { var x int; return &x }`, "cannot return the address of x: x is a variable of this function"},
		{"address of a literal", `func f() *Row { return &Row{} }`, "cannot return the address of a literal"},
		{"slice literal", `func f() []int { return []int{1} }`, literal},
		{"empty slice literal", `func f() []int { return []int{} }`, literal},
		{"named slice literal", `func f() List { return List{1} }`, literal},
		{"in parentheses", `func f() []int { return ([]int{1}) }`, literal},
		{"second result", `func f() (int, []int) { return 1, []int{1} }`, literal},
		{"array", `func f() []int { var a [4]int; return a[:] }`, "cannot return a slice of a: a" + gone},
		{"part", `func f() []int { var a [4]int; return a[1:3] }`, "cannot return a slice of a: a" + gone},
		{"three indexes", `func f() []int { var a Row; return (a[0:1:2]) }`, "cannot return a slice of a: a" + gone},
		{"field", `func f() []int { var b Box; return b.rows[1][:] }`, "cannot return a slice of b.rows[1]: b" + gone},
		{"parameter", `func f(a [4]int) []int { return a[:] }`, "cannot return a slice of a: a" + gone},
		{"receiver", `func (r Row) f() []int { return r[:] }`, "cannot return a slice of r: r" + gone},
		{"array literal", `func f() []int { return [2]int{1, 2}[:] }`, ofLit},
		{"named array literal", `func f() []int { return (Row{1})[1:] }`, ofLit},
		{"in a function literal", `func f() { _ = func() []int { var a [4]int; return a[:] } }`, "cannot return a slice of a: a" + gone},
		{"address of an array", `func f() []int { var a [4]int; return (&a)[:] }`, "cannot return a slice of a: a" + gone},
		{"address of a part", `func f() []int { var b Box; return (&(b.rows[1]))[1:] }`, "cannot return a slice of b.rows[1]: b" + gone},
		{"address of an array literal", `func f() []int { return (&[3]int{1, 2, 3})[:] }`, ofLit},
		{"address of a named array literal", `func f() []int { return ((&Row{}))[:2] }`, ofLit},
		{"address of the package", `func f() []int { return (&global)[:] }`, ""},
		{"address through a pointer", `func f(p *Box) []int { return (&p.rows[0])[:] }`, ""},
		{"address of what a pointer leads to", `func f(q *[4]int) []int { return (&*q)[:] }`, ""},
		{"address kept", `func f() []int { var a [4]int; p := &a; return p[:] }`, ""},
		{"slice of a slice of an array", `func f() []int { var a [4]int; return a[:][1:] }`, ""},
		{"literal elsewhere", `func f() int { s := [2]int{1, 2}[:]; return len(s) }`, "(slice of unaddressable value)"},
		{"literal in a call", `func g(s []int) int { return len(s) }; func f() int { return g([2]int{1, 2}[:]) }`, "(slice of unaddressable value)"},

		{"through a variable", `func f() []int { s := []int{1}; return s }`, ""},
		{"inside a call", `func g(s []int) []int { return s }; func f() []int { return g([]int{1}) }`, ""},
		{"slice of a slice", `func f(s []int) []int { return s[1:] }`, ""},
		{"through a pointer", `func f(p *Box) []int { return p.rows[0][:] }`, ""},
		{"pointer to an array", `func f(q *[4]int) []int { return q[:] }`, ""},
		{"pointer in a field", `func f() []int { var b Box; return b.p[:] }`, ""},
		{"of the package", `func f() []int { return global[:] }`, ""},
		{"array value", `func f() [2]int { return [2]int{1, 2} }`, ""},
		{"dynamic literal", `func f() [dynamic]int { return [dynamic]int{1} }`, ""},
		{"dynamic array", `func f() []int { d := [dynamic]int{1}; return d[:] }`, ""},
		{"string", `func f(s string) string { return s[1:] }`, ""},
		{"of the function around", `func f() int { var a [4]int; g := func() []int { return a[:] }; return len(g()) }`, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, diags := checkConfig(t, &Config{Path: "p"}, decls+tc.src+"\n")
			if tc.want == "" {
				if len(diags) != 0 {
					t.Errorf("diagnostics:\n%s", strings.Join(diags, "\n"))
				}
				return
			}
			if len(diags) != 1 || !strings.Contains(diags[0], tc.want) {
				t.Errorf("diagnostics:\n%s\nwant one with %q", strings.Join(diags, "\n"), tc.want)
			}
		})
	}
}
