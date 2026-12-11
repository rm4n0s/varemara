package types

import (
	"testing"

	"github.com/rm4n0s/varemara/internal/ast"
)

// exprPrelude declares the variables that the expressions of the tests
// use.
const exprPrelude = `package p

type Celsius float64
type ID int
type Flag bool
type Name string

const N = 10
const K int8 = 100

var (
	i, j  int
	i8    int8
	i64   int64
	u     uint
	u8    uint8
	f     float64
	f32   float32
	s     string
	b     bool
	c     Celsius
	id    ID
	fl    Flag
	name  Name
	r     rune
	p     *int
)
`

// TestExpressions checks the type of expressions whose operands are not
// all constants, and the value of those that are constants.
func TestExpressions(t *testing.T) {
	tests := []struct {
		expr string
		typ  string
		val  string // the value of a constant, or ""
	}{
		// Arithmetic keeps the type of its operands.
		{"i + j", "int", ""},
		{"i - 1", "int", ""},
		{"1 + i", "int", ""},
		{"i * j / 2 % 3", "int", ""},
		{"i8 + 1", "int8", ""},
		{"i8 * K", "int8", ""},
		{"u8 + 'a'", "uint8", ""},
		{"u << 3", "uint", ""},
		{"i64 >> u", "int64", ""},
		{"i8 << i", "int8", ""},
		{"i & j | i ^ j &^ 1", "int", ""},
		{"f + 1", "float64", ""},
		{"f * 2.5", "float64", ""},
		{"f / 3", "float64", ""},
		{"f32 - 0.5", "float32", ""},
		{"c + 1.5", "p.Celsius", ""},
		{"c * c", "p.Celsius", ""},
		{"id + 1", "p.ID", ""},
		{"id % N", "p.ID", ""},
		{"r + 1", "rune", ""},
		{"r - 'a'", "rune", ""},
		{"-i", "int", ""},
		{"+f", "float64", ""},
		{"^u8", "uint8", ""},
		{"-c", "p.Celsius", ""},
		{"-(i + j)", "int", ""},
		{"(i)", "int", ""},
		{"((f))", "float64", ""},
		{"i + N", "int", ""},
		{"f + N", "float64", ""},
		{"i8 + K", "int8", ""},
		{"f + N/4", "float64", ""},

		// Comparisons give a bool when the result is not given a type.
		{"i < j", "bool", ""},
		{"i == 1", "bool", ""},
		{"1 != i", "bool", ""},
		{"f >= 1.5", "bool", ""},
		{"s == \"a\"", "bool", ""},
		{"s < s", "bool", ""},
		{"b == true", "bool", ""},
		{"c > 30", "bool", ""},
		{"p == nil", "bool", ""},
		{"nil != p", "bool", ""},
		{"r == 'a'", "bool", ""},
		{"fl == fl", "bool", ""},
		{"name != \"\"", "bool", ""},

		// Logic.
		{"b && b", "bool", ""},
		{"b || i < j", "bool", ""},
		{"!b", "bool", ""},
		{"!(i < j)", "bool", ""},
		{"i < j && f > 0 || !b", "bool", ""},
		{"fl && fl", "p.Flag", ""},
		{"!fl", "p.Flag", ""},
		{"fl || true", "p.Flag", ""},
		{"b && true", "bool", ""},

		// Conversions.
		{"float64(i)", "float64", ""},
		{"int(f)", "int", ""},
		{"int8(i) + 1", "int8", ""},
		{"float64(i) / 2", "float64", ""},
		{"Celsius(f) + c", "p.Celsius", ""},
		{"float64(c) * f", "float64", ""},
		{"ID(i) + id", "p.ID", ""},
		{"int(id) + i", "int", ""},
		{"Name(s)", "p.Name", ""},
		{"string(name)", "string", ""},
		{"Flag(b) && fl", "p.Flag", ""},
		{"uint8(i) << 1", "uint8", ""},
		{"int64(i) + i64", "int64", ""},
		{"float32(f) + f32", "float32", ""},
		{"(*ID)(p)", "*p.ID", ""},
		{"any(i)", "any", ""},
		{"any(1.5)", "any", ""},
		{"uintptr(u)", "uintptr", ""},
		{"rune(i) + r", "rune", ""},
		{"byte(i)", "byte", ""},

		// Constants, whose default type shows when a variable takes them.
		{"1", "int", "1"},
		{"1.5", "float64", "1.5"},
		{"'a'", "rune", "97"},
		{"\"s\"", "string", "\"s\""},
		{"true", "bool", "true"},
		{"1 < 2", "bool", "true"},
		{"N", "int", "10"},
		{"N * 2.5", "float64", "25"},
		{"K", "int8", "100"},
		{"K / 3", "int8", "33"},
		{"1 << 3", "int", "8"},
		{"'a' + 1", "rune", "98"},
		{"\"a\" + \"b\"", "string", "\"ab\""},
		{"int64(N)", "int64", "10"},
		{"Celsius(N) / 4", "p.Celsius", "2.5"},
		{"string('x')", "string", "\"x\""},
		{"float32(1) / 3", "float32", "0.333333"},
		{"ID(N) + 1", "p.ID", "11"},
	}
	for _, tt := range tests {
		t.Run(tt.expr, func(t *testing.T) {
			res := mustCheck(t, exprPrelude+"var result = "+tt.expr+"\n")
			v := lookup(t, res, "result").(*Var)
			if got := v.Type().String(); got != tt.typ {
				t.Errorf("type = %s, want %s", got, tt.typ)
			}
			// The value of the expression is in Info, under the
			// expression that initializes the variable.
			init := res.Info.InitOrder[len(res.Info.InitOrder)-1]
			if len(init.Lhs) != 1 || init.Lhs[0] != v {
				t.Fatalf("the last initializer is not the one of result")
			}
			tv, ok := res.Info.Types[init.Rhs]
			if !ok {
				t.Fatalf("no type recorded for %s", ExprString(init.Rhs))
			}
			if got := tv.Type.String(); got != tt.typ {
				t.Errorf("recorded type = %s, want %s", got, tt.typ)
			}
			val := ""
			if tv.IsConst() {
				val = tv.Value.String()
			}
			if val != tt.val {
				t.Errorf("value = %q, want %q", val, tt.val)
			}
			if !tv.IsValue() || tv.IsType() || tv.IsVoid() || tv.IsBuiltin() || tv.IsNil() {
				t.Errorf("%s is not recorded as a value", tt.expr)
			}
		})
	}
}

// TestOperandTypes checks the types that the operands of an expression
// have in the end: a constant without a type takes the type of the other
// operand, or its default type in a comparison.
func TestOperandTypes(t *testing.T) {
	tests := []struct {
		expr string
		want map[string]string // operand, as written -> its type
	}{
		{"i8 + 1", map[string]string{"i8": "int8", "1": "int8", "i8 + 1": "int8"}},
		{"f * 2", map[string]string{"f": "float64", "2": "float64"}},
		{"c + 1.5", map[string]string{"1.5": "p.Celsius"}},
		{"i < 3", map[string]string{"i": "int", "3": "int", "i < 3": "bool"}},
		{"f > 1", map[string]string{"1": "float64"}},
		{"u8 == 'a'", map[string]string{"'a'": "uint8"}},
		{"p == nil", map[string]string{"p": "*int", "nil": "untyped nil"}},
		{"i64 + 1<<u", map[string]string{"1": "int64", "u": "uint", "1 << u": "int64"}},
		{"1 << u", map[string]string{"1": "int", "1 << u": "int"}},
		{"i << 2", map[string]string{"i": "int", "2": "uint"}},
		{"f + (1 + 2)", map[string]string{"(1 + 2)": "float64", "1 + 2": "float64", "1": "untyped int"}},
		{"-(1) + i8", map[string]string{"-(1)": "int8"}},
		{"b && (1 < 2)", map[string]string{"1 < 2": "bool", "1": "untyped int"}},
		{"fl || i < j", map[string]string{"i < j": "p.Flag", "i": "int"}},
		{"any(1)", map[string]string{"1": "int", "any(1)": "any"}},
		{"any('a')", map[string]string{"'a'": "rune"}},
		{"float64(1)", map[string]string{"1": "float64", "float64": "float64"}},
		{"string(65)", map[string]string{"65": "untyped int", "string(65)": "string"}},
		{"int8(i) + 1", map[string]string{"int8(i)": "int8", "i": "int", "1": "int8"}},
	}
	for _, tt := range tests {
		t.Run(tt.expr, func(t *testing.T) {
			res := mustCheck(t, exprPrelude+"var result = "+tt.expr+"\n")
			init := res.Info.InitOrder[len(res.Info.InitOrder)-1]
			got := map[string]string{}
			ast.Inspect(init.Rhs, func(n ast.Node) bool {
				if e, ok := n.(ast.Expr); ok {
					if tv, ok := res.Info.Types[e]; ok {
						got[ExprString(e)] = tv.Type.String()
					}
				}
				return true
			})
			for operand, typ := range tt.want {
				if got[operand] != typ {
					t.Errorf("%s has the type %q, want %q", operand, got[operand], typ)
				}
			}
		})
	}
}

func TestExprString(t *testing.T) {
	// Each expression is written back as it is.
	exprs := []string{
		"x",
		"42",
		`"s"`,
		"(a + b) * c",
		"-x",
		"!ok",
		"^mask",
		"&v",
		"*p",
		"a.b.c",
		"a[i]",
		"m[k][0]",
		"s[1:n]",
		"s[:n]",
		"s[1:]",
		"s[:]",
		"s[1:n:m]",
		"x.(T)",
		"f()",
		"f(a, b + 1)",
		"f(a, rest...)",
		"pkg.F[int](8)",
		"Pair[string, int]",
		"try f(x)",
		"context.allocator",
		"a->b->c.Tag",
		"T.m->U.n",
		"[]int",
		"[4]byte",
		"[...]int",
		"[dynamic]*Orc",
		"map[string][]int",
		"struct{}",
		"struct{x, y int; name string}",
		"func()",
		"func(a, b int) bool",
		"func(args ...any)",
		"func(s string, sep string = \",\") []string",
		"func(p []byte) (n int, ok bool) cant EOF, Bad grows Read",
		"func() cant",
		"interface{}",
		"interface{Close(); Read(p []byte) int cant EOF}",
		"a < b && c >= d || !e",
		"1 << n",
	}
	for _, src := range exprs {
		t.Run(src, func(t *testing.T) {
			res, _ := checkSource(t, "package p\nvar x = "+src+"\n")
			var init ast.Expr
			for _, f := range res.files {
				for _, d := range f.Decls {
					if gen, ok := d.(*ast.GenDecl); ok {
						init = gen.Specs[0].(*ast.ValueSpec).Values[0]
					}
				}
			}
			if got := ExprString(init); got != src {
				t.Errorf("ExprString = %s, want %s", got, src)
			}
		})
	}

	// What is shortened.
	short := []struct{ src, want string }{
		{"Point{1, 2}", "Point{…}"},
		{"[]int{1, 2, 3}", "[]int{…}"},
		{"func(a int) int { return a }", "(func(a int) int literal)"},
		{"f(func() {})", "f((func() literal))"},
		{"T{a: 1}.a", "T{…}.a"},
	}
	for _, tt := range short {
		res, _ := checkSource(t, "package p\nvar x = "+tt.src+"\n")
		init := res.files[0].Decls[0].(*ast.GenDecl).Specs[0].(*ast.ValueSpec).Values[0]
		if got := ExprString(init); got != tt.want {
			t.Errorf("ExprString(%s) = %s, want %s", tt.src, got, tt.want)
		}
	}
}
