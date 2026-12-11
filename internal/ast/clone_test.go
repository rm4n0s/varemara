package ast_test

import (
	"fmt"
	"testing"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/parser"
	"github.com/rm4n0s/varemara/internal/source"
)

// TestClone copies a function declaration and checks that the copy has
// the same nodes in the same order at the same positions, and shares none
// of them with the original.
func TestClone(t *testing.T) {
	const src = `package a

// Map applies f to every element.
func Map[T, U any](s []T, f func(T) U, a mem.Allocator = context.allocator) []U {
	out := make([]U, len(s), a)
	for i, v := range s {
		out[i] = f(v)
	}
	if len(out) > 0 {
		defer free(out)
		switch x := any(out[0]).(type) {
		case int:
			println(x, "int", 'c', 1.5)
		default:
			return nil
		}
	}
	g := func(n int) int { return n * 2 }
	p := &struct{ a, b int }{1, g(2)}
	return out[p.a:p.b]
}
`
	tests := []struct {
		name string
		decl int // the index of the declaration to copy
	}{
		{"a generic function", 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			set := source.NewSet()
			var diags source.Diagnostics
			file := parser.ParseFile(set.Add(&source.File{Name: "a.vare", Content: []byte(src)}), &diags)
			if diags.Len() != 0 {
				t.Fatalf("the source does not parse: %d diagnostics", diags.Len())
			}
			orig, ok := file.Decls[tt.decl].(*ast.FuncDecl)
			if !ok {
				t.Fatalf("declaration %d is a %T", tt.decl, file.Decls[tt.decl])
			}
			copied := ast.Clone(orig)

			var a, b []ast.Node
			ast.Inspect(orig, func(n ast.Node) bool {
				if n != nil {
					a = append(a, n)
				}
				return true
			})
			ast.Inspect(copied, func(n ast.Node) bool {
				if n != nil {
					b = append(b, n)
				}
				return true
			})
			if len(a) != len(b) || len(a) < 50 {
				t.Fatalf("the original has %d nodes and the copy %d", len(a), len(b))
			}
			seen := map[ast.Node]bool{}
			for _, n := range a {
				seen[n] = true
			}
			for i := range a {
				if seen[b[i]] {
					t.Fatalf("node %d of the copy, a %T, is a node of the original", i, b[i])
				}
				if at, bt := typeName(a[i]), typeName(b[i]); at != bt {
					t.Fatalf("node %d is a %s in the original and a %s in the copy", i, at, bt)
				}
				if a[i].Pos() != b[i].Pos() || a[i].End() != b[i].End() {
					t.Errorf("node %d, a %T, is at another position in the copy", i, a[i])
				}
				if x, isIdent := a[i].(*ast.Ident); isIdent && x.Name != b[i].(*ast.Ident).Name {
					t.Errorf("node %d: the name %s became %s", i, x.Name, b[i].(*ast.Ident).Name)
				}
			}

			// A change of the copy does not reach the original.
			copied.Name.Name = "Changed"
			copied.Body.List = copied.Body.List[:1]
			if orig.Name.Name != "Map" || len(orig.Body.List) != 6 {
				t.Errorf("the original changed with its copy: %s with %d statements", orig.Name.Name, len(orig.Body.List))
			}
		})
	}
	if got := ast.Clone((*ast.FuncDecl)(nil)); got != nil {
		t.Errorf("the copy of nil is %v", got)
	}
}

func typeName(n ast.Node) string {
	return fmt.Sprintf("%T", n)
}
