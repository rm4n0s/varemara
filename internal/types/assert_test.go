package types

import (
	"sort"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/ast"
)

// TestTypeAssertions checks what the checker records for a type
// assertion: the type of the value, and the pair of the value and a bool
// for the form with two values on the left.
func TestTypeAssertions(t *testing.T) {
	const src = `package p

type Shape interface{ Area() int }

type Rect struct{}

func (*Rect) Area() int { return 0 }

func f(a any, s Shape) {
	one := a.(int)
	two, ok := a.(string)
	var three, ok3 = (s.(*Rect))
	four := s.(any)
	var five Shape
	five, ok = a.(*Rect)
	_, _, _, _, _, _, _ = one, two, ok, three, ok3, four, five
}
`
	res, diags := checkSource(t, src)
	if len(diags) != 0 {
		t.Fatalf("unexpected diagnostics:\n%s", strings.Join(diags, "\n"))
	}
	var got []string
	for e, tv := range res.Info.Types {
		if _, ok := e.(*ast.TypeAssertExpr); ok {
			got = append(got, ExprString(e)+": "+tv.Type.String())
		}
	}
	sort.Strings(got)
	want := []string{
		"a.(*Rect): (*p.Rect, bool)",
		"a.(int): int",
		"a.(string): (string, bool)",
		"s.(*Rect): (*p.Rect, bool)",
		"s.(any): any",
	}
	if !sameLines(got, want) {
		t.Errorf("the types of the assertions:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}

	// The variables have the types of the values, not the pair.
	scope := res.Info.Scopes[funcDecl(t, res, "f").Type]
	if scope == nil {
		t.Fatal("no scope for the function f")
	}
	body := scope
	if len(scope.children) == 1 {
		body = scope.children[0]
	}
	for name, typ := range map[string]string{
		"one": "int", "two": "string", "ok": "bool", "three": "*p.Rect", "ok3": "bool", "four": "any", "five": "p.Shape",
	} {
		obj := body.Lookup(name)
		if obj == nil {
			obj = scope.Lookup(name)
		}
		if obj == nil {
			t.Errorf("the variable %s is not declared", name)
			continue
		}
		if have := obj.Type().String(); have != typ {
			t.Errorf("the variable %s has the type %s, want %s", name, have, typ)
		}
	}
}

// funcDecl returns the declaration of the function with the name.
func funcDecl(t *testing.T, res *Result, name string) *ast.FuncDecl {
	t.Helper()
	for _, file := range res.Files() {
		for _, d := range file.Decls {
			if fd, ok := d.(*ast.FuncDecl); ok && fd.Name.Name == name {
				return fd
			}
		}
	}
	t.Fatalf("no function %s", name)
	return nil
}

// TestTypeSwitchVariables checks the variable of a type switch: every
// case has its own, of the type of the case when the case names one type
// and of the type of the value otherwise, and the name in the header
// declares nothing.
func TestTypeSwitchVariables(t *testing.T) {
	const src = `package p

type Shape interface{ Area() int }

type Rect struct{}

func (*Rect) Area() int { return 0 }

func f(s Shape) {
	switch v := s.(type) {
	case *Rect:
		_ = v
	case Shape:
	case nil:
	case interface{ Area() int; Name() string }, *Rect:
	default:
	}
	switch s.(type) {
	case *Rect:
	}
}
`
	res, diags := checkSource(t, src)
	want := []string{"a.vare:15:47: duplicate case *Rect in type switch (previous case at a.vare:11:7)"}
	if !sameLines(diags, want) {
		t.Fatalf("diagnostics:\n%s\nwant:\n%s", strings.Join(diags, "\n"), strings.Join(want, "\n"))
	}

	var switches []*ast.TypeSwitchStmt
	ast.Inspect(funcDecl(t, res, "f"), func(n ast.Node) bool {
		if s, ok := n.(*ast.TypeSwitchStmt); ok {
			switches = append(switches, s)
		}
		return true
	})
	if len(switches) != 2 {
		t.Fatalf("%d type switches, want 2", len(switches))
	}

	types := []string{"*p.Rect", "p.Shape", "p.Shape", "p.Shape", "p.Shape"}
	clauses := switches[0].Body.List
	if len(clauses) != len(types) {
		t.Fatalf("%d cases, want %d", len(clauses), len(types))
	}
	seen := map[*Var]bool{}
	for i, c := range clauses {
		clause := c.(*ast.CaseClause)
		v := res.Info.Implicits[clause]
		if v == nil {
			t.Errorf("case %d has no variable", i)
			continue
		}
		if seen[v] {
			t.Errorf("case %d shares its variable with another case", i)
		}
		seen[v] = true
		if v.Name() != "v" || v.Type().String() != types[i] {
			t.Errorf("case %d: the variable is %s %s, want v %s", i, v.Name(), v.Type(), types[i])
		}
		if scope := res.Info.Scopes[clause]; scope == nil || scope.Lookup("v") != v {
			t.Errorf("case %d: the variable is not in the scope of the case", i)
		}
	}

	// The name in the header declares nothing by itself.
	guard := switches[0].Assign.(*ast.AssignStmt).Lhs[0].(*ast.Ident)
	if obj, declared := res.Info.Defs[guard]; !declared || obj != nil {
		t.Errorf("the name in the header: %v, declared %v; want a nil object", obj, declared)
	}

	// A switch without a variable has none in its cases.
	for _, c := range switches[1].Body.List {
		if v := res.Info.Implicits[c.(*ast.CaseClause)]; v != nil {
			t.Errorf("a case of a switch without a variable has the variable %s", v.Name())
		}
	}
}
