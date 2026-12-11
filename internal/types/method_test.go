package types

import (
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/ast"
)

// TestMethods checks what the checker keeps of the methods of a package:
// each type has its methods in the order of the source, whatever file
// declares them and whether they stand above or below the type, and a
// call of a method records which method it is and how its receiver is
// passed.
func TestMethods(t *testing.T) {
	res, diags := checkSource(t,
		"package p\n\nfunc (t *T) Set(a int) { t.a = a }\n\ntype T struct{ a int }\n\nfunc (t T) Get() int { return t.a }\n\nfunc (t T) _() {}\n",
		"package p\n\ntype N int\n\nfunc (n N) Twice() N { return n * 2 }\n\nfunc (t T) Sum(n N) int { return t.a + int(n.Twice()) }\n\nfunc use(v T, p *T) int {\n\tv.Set(1)\n\tp.Set(2)\n\treturn v.Get() + p.Get()\n}\n")
	if len(diags) != 0 {
		t.Fatalf("diagnostics: %v", diags)
	}
	names := func(name string) string {
		named := res.Pkg.Scope().Lookup(name).Type().(*Named)
		var list []string
		for i := 0; i < named.NumMethods(); i++ {
			m := named.Method(i)
			sig := m.Signature()
			if sig == nil || sig.Recv() == nil {
				t.Errorf("the method %s.%s has no receiver", name, m.Name())
				continue
			}
			kind := "value"
			if _, ok := sig.Recv().Type().(*Pointer); ok {
				kind = "pointer"
			}
			list = append(list, m.Name()+":"+kind)
		}
		return strings.Join(list, " ")
	}
	if got, want := names("T"), "Set:pointer Get:value Sum:value"; got != want {
		t.Errorf("the methods of T are %q, want %q", got, want)
	}
	if got, want := names("N"), "Twice:value"; got != want {
		t.Errorf("the methods of N are %q, want %q", got, want)
	}
	if res.Pkg.Scope().Lookup("Get") != nil || res.Pkg.Scope().Lookup("Set") != nil {
		t.Errorf("a method is a name of the package")
	}

	// The four calls of the function use: v.Set, p.Set, v.Get, p.Get.
	var got []string
	for _, file := range res.Files() {
		ast.Inspect(file, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			s := res.Info.Selections[sel]
			if s == nil || s.Method() == nil {
				return true
			}
			if s.Obj() != nil {
				t.Errorf("%s is a field and a method", sel.Sel.Name)
			}
			entry := s.Recv().String() + "." + s.Method().Name()
			if s.Indirect() {
				entry += " through the pointer"
			}
			got = append(got, entry)
			return true
		})
	}
	want := "p.N.Twice | p.T.Set | *p.T.Set through the pointer | p.T.Get | *p.T.Get through the pointer"
	if strings.Join(got, " | ") != want {
		t.Errorf("the selections of methods are\n%s\nwant\n%s", strings.Join(got, " | "), want)
	}
}

// TestMethodInitOrder checks that a variable of a package whose value
// comes from a method waits for the variables that the method reads, also
// when the method is declared later and in another file.
func TestMethodInitOrder(t *testing.T) {
	res, diags := checkSource(t,
		"package p\n\nvar a = T{}.get()\n\nvar b = c + 1\n",
		"package p\n\nvar c = 5\n\ntype T struct{}\n\nfunc (T) get() int { return b }\n")
	if len(diags) != 0 {
		t.Fatalf("diagnostics: %v", diags)
	}
	var order []string
	for _, in := range res.Info.InitOrder {
		for _, v := range in.Lhs {
			order = append(order, v.Name())
		}
	}
	if got := strings.Join(order, " "); got != "c b a" {
		t.Errorf("the variables start in the order %q, want %q", got, "c b a")
	}

	// A method that reads the variable it gives a value to is a cycle.
	_, diags = checkSource(t, "package p\n\ntype T struct{}\n\nfunc (T) get() int { return x }\n\nvar x = T{}.get()\n")
	if len(diags) == 0 || !strings.Contains(diags[0], "initialization cycle") {
		t.Errorf("diagnostics: %v, want an initialization cycle", diags)
	}
}
