package types

import (
	"sort"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/ast"
)

// TestInitOrderThroughFunctions checks that a variable is initialized
// after the variables that the functions it calls use.
func TestInitOrderThroughFunctions(t *testing.T) {
	res := mustCheck(t, `package p

var a = f() + 1
var b = 2
var c = g(b)
var d, e = pair()
var z = 0

func f() int { return c * h() }
func g(x int) int { return x + z }
func h() int { return z }
func pair() (int, int) { return a, b }
func unused() int { return a + d + e }
`)
	var order []string
	for _, init := range res.Info.InitOrder {
		var names []string
		for _, v := range init.Lhs {
			names = append(names, v.Name())
		}
		order = append(order, strings.Join(names, ","))
	}
	if got := strings.Join(order, " "); got != "b z c a d,e" {
		t.Errorf("initialization order: %s, want b z c a d,e", got)
	}
}

// TestInitOrderConstants: a variable whose value needs a constant, itself
// or through a function, waits for nothing (go.dev/issue/66575). The
// constant counted as something to wait for, so a later variable that
// needs nothing came first.
func TestInitOrderConstants(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string
	}{
		{"through a function, the constant last", "var a = f()\nvar b = g()\nconst c = 1\nfunc f() int { return c }\nfunc g() int { return 2 }", "a b"},
		{"the constant itself", "var a = c + g()\nvar b = g()\nconst c = 1\nfunc g() int { return 2 }", "a b"},
		{"a constant that needs a constant", "var a = f()\nvar b = g()\nconst c = d + 1\nconst d = 1\nfunc f() int { return c }\nfunc g() int { return 2 }", "a b"},
		{"a variable is still waited for", "var a = f()\nvar b = g()\nconst c = 1\nfunc f() int { return c + b }\nfunc g() int { return 2 }", "b a"},
		{"the constant first", "const c = 1\nvar a = f()\nvar b = g()\nfunc f() int { return c }\nfunc g() int { return 2 }", "a b"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := mustCheck(t, "package p\n\n"+tt.src+"\n")
			var order []string
			for _, init := range res.Info.InitOrder {
				for _, v := range init.Lhs {
					order = append(order, v.Name())
				}
			}
			if got := strings.Join(order, " "); got != tt.want {
				t.Errorf("initialization order: %s, want %s", got, tt.want)
			}
		})
	}
}

func TestInitCyclesThroughFunctions(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want []string
	}{
		{"a variable and the function that reads it", "var a = f()\nfunc f() int { return a }", []string{"a.vare:3:5: initialization cycle for a: a refers to f, f refers to a"}},
		{"through two functions", "var a = f()\nfunc f() int { return g() }\nfunc g() int { return a }", []string{"a.vare:3:5: initialization cycle for a: a refers to f, f refers to g, g refers to a"}},
		{"two variables and a function", "var a = b\nvar b = f()\nfunc f() int { return a }", []string{"a.vare:3:5: initialization cycle for a: a refers to b, b refers to f, f refers to a"}},
		{"a function value", "var a = f\nfunc f() { _ = a }", []string{"a.vare:3:5: initialization cycle for a: a refers to f, f refers to a"}},
		{"a function that calls itself is no cycle", "var a = f(3)\nfunc f(n int) int { if n == 0 { return 0 }; return f(n - 1) }", nil},
		{"functions that call each other are no cycle", "var a = f(3)\nfunc f(n int) int { return g(n) }\nfunc g(n int) int { if n == 0 { return 0 }; return f(n - 1) }", nil},
		{"a function that assigns the variable reads it not, but depends on it", "var a = f()\nfunc f() int { a = 1; return 2 }", []string{"a.vare:3:5: initialization cycle for a: a refers to f, f refers to a"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, diags := checkSource(t, "package p\n\n"+tt.src+"\n")
			if !sameLines(diags, tt.want) {
				t.Errorf("diagnostics:\n%s\nwant:\n%s", strings.Join(diags, "\n"), strings.Join(tt.want, "\n"))
			}
		})
	}
}

// TestLocalInfo checks what the checker records in a function: the
// objects of local names, their scopes, and the types of expressions.
func TestLocalInfo(t *testing.T) {
	const src = `package p

func f(a int, b float64) (r int) {
	x := a + 1
	var y, z = b * 2, "s"
	const k = 3
	type T struct{ n int }
	if x > k {
		x := y
		_ = x
	}
	for i := 0; i < x; i++ {
		r += i
	}
	switch w := x * 2; w {
	case 1:
		v := z
		_ = v
	}
	var t T
	_ = t
	return
}
`
	res := mustCheck(t, src)
	info := res.Info

	// The declared objects with their types, by the line of the name.
	var defs []string
	for id, obj := range info.Defs {
		if obj == nil {
			continue
		}
		defs = append(defs, lineOf(t, src, id)+":"+obj.String()+" "+obj.Type().String())
	}
	sort.Slice(defs, func(i, j int) bool {
		return defs[i] < defs[j]
	})
	want := []string{
		"12:variable i int",
		"15:variable w int",
		"17:variable v string",
		"20:variable t p.T",
		"3:function f func(a int, b float64) (r int)",
		"3:variable a int",
		"3:variable b float64",
		"3:variable r int",
		"4:variable x int",
		"5:variable y float64",
		"5:variable z string",
		"6:constant k untyped int",
		"7:field n int",
		"7:type T p.T",
		"9:variable x float64",
	}
	if got := strings.Join(defs, "\n"); got != strings.Join(want, "\n") {
		t.Errorf("Defs:\n%s\nwant:\n%s", got, strings.Join(want, "\n"))
	}

	// Every use points to the declaration that is visible there.
	uses := map[string]string{}
	for id, obj := range info.Uses {
		if obj.Pos().IsValid() {
			uses[id.Name+"@"+lineOf(t, src, id)] = lineOf(t, src, &ast.Ident{NamePos: obj.Pos()})
		}
	}
	for use, declLine := range map[string]string{
		"a@4": "3", "b@5": "3", "x@8": "4", "k@8": "6", "y@9": "5",
		"x@10": "9", // the inner x
		"x@12": "4", // the outer x again
		"i@13": "12", "r@13": "3", "x@15": "4", "w@15": "15", "z@17": "5", "v@18": "17",
		"T@20": "7", "t@21": "20",
	} {
		if uses[use] != declLine {
			t.Errorf("%s uses the declaration of line %q, want %s", use, uses[use], declLine)
		}
	}

	// The scopes: the file, the function, and one for every block, if,
	// for, switch and case.
	kinds := map[string]int{}
	for node := range info.Scopes {
		kinds[strings.TrimPrefix(strings.TrimPrefix(strings.ToLower(nodeKind(node)), "*ast."), "ast.")]++
	}
	wantKinds := map[string]int{"file": 1, "functype": 1, "ifstmt": 1, "blockstmt": 2, "forstmt": 1, "switchstmt": 1, "caseclause": 1}
	for kind, n := range wantKinds {
		if kinds[kind] != n {
			t.Errorf("%d scopes of %s, want %d (all: %v)", kinds[kind], kind, n, kinds)
		}
	}

	// The types of some expressions, by their text and line.
	types := map[string]string{}
	for e, tv := range info.Types {
		types[ExprString(e)+"@"+lineOf(t, src, e)] = tv.Type.String()
	}
	for expr, typ := range map[string]string{
		"a + 1@4": "int", "1@4": "int", "b * 2@5": "float64", "2@5": "float64",
		"x > k@8": "bool", "k@8": "int", "i < x@12": "bool", "0@12": "int",
		"x * 2@15": "int", "1@16": "int", "z@17": "string",
	} {
		if types[expr] != typ {
			t.Errorf("%s has the type %q, want %s", expr, types[expr], typ)
		}
	}
}

func nodeKind(n ast.Node) string {
	switch n.(type) {
	case *ast.File:
		return "file"
	case *ast.FuncType:
		return "functype"
	case *ast.IfStmt:
		return "ifstmt"
	case *ast.BlockStmt:
		return "blockstmt"
	case *ast.ForStmt:
		return "forstmt"
	case *ast.SwitchStmt:
		return "switchstmt"
	case *ast.CaseClause:
		return "caseclause"
	}
	return "other"
}
