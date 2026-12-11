package types

import (
	"testing"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/parser"
	"github.com/rm4n0s/varemara/internal/source"
)

// TestPrintsFloat checks that the checker says where a package first
// writes a float with print or println (SPEC §4.4), and that it says
// nothing for a package that writes none: the program of the first needs
// the package that formats the float.
func TestPrintsFloat(t *testing.T) {
	tests := []struct {
		name string
		src  string
		line int // of the float, 0 for none
		col  int
	}{
		{"a float64", "package a\n\nfunc f(x float64) {\n\tprintln(\"x\", x)\n}\n", 4, 15},
		{"a float32", "package a\n\nfunc f(x float32) {\n\tprint(x)\n}\n", 4, 8},
		{"a type made of a float", "package a\n\ntype Celsius float32\n\nfunc f(c Celsius) {\n\tprintln(c)\n}\n", 6, 10},
		{"a constant", "package a\n\nfunc f() {\n\tprintln(1, 2.5)\n}\n", 4, 13},
		{"a constant with a name", "package a\n\nconst half = 0.5\n\nfunc f() {\n\tprintln(half)\n}\n", 6, 10},
		{"a result of a call", "package a\n\nfunc pair() (int, float64) { return 1, 2 }\n\nfunc f() {\n\tprintln(pair())\n}\n", 6, 10},
		{"the first of two", "package a\n\nfunc f(x, y float64) {\n\tprintln(x)\n\tprintln(y)\n}\n", 4, 10},
		{"in a function literal", "package a\n\nvar g = func(x float64) {\n\tprintln(x)\n}\n", 4, 10},
		{"a type parameter that is a float", "package a\n\nfunc show[T any](x T) {\n\tprintln(x)\n}\n\nfunc f() {\n\tshow(1)\n\tshow(1.5)\n}\n", 4, 10},
		{"a type parameter that is none", "package a\n\nfunc show[T any](x T) {\n\tprintln(x)\n}\n\nfunc f() {\n\tshow(1)\n\tshow(\"s\")\n}\n", 0, 0},
		{"a float that is not printed", "package a\n\nfunc f(x float64) int {\n\tprintln(int(x), x > 0, \"x\")\n\treturn int(x * 2)\n}\n", 0, 0},
		{"integers, strings and pointers", "package a\n\nfunc f(n int, s string, p *float64, list []float64) {\n\tprintln(n, s, p, list, true, 'x')\n}\n", 0, 0},
		{"no print at all", "package a\n\nfunc f(x float64) float64 { return x + 0.5 }\n", 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			set := source.NewSet()
			var diags source.Diagnostics
			file := set.Add(&source.File{Name: "a.vare", Content: []byte(tt.src)})
			res := Check([]*ast.File{parser.ParseFile(file, &diags)}, set, &diags)
			if diags.Len() != 0 {
				t.Fatalf("the source has %d diagnostics", diags.Len())
			}
			at := res.Info.PrintsFloat
			if tt.line == 0 {
				if at.IsValid() {
					p := set.Position(at)
					t.Errorf("PrintsFloat = %d:%d, want no position", p.Line, p.Col)
				}
				return
			}
			if !at.IsValid() {
				t.Fatalf("PrintsFloat is no position, want %d:%d", tt.line, tt.col)
			}
			if p := set.Position(at); p.Line != tt.line || p.Col != tt.col {
				t.Errorf("PrintsFloat = %d:%d, want %d:%d", p.Line, p.Col, tt.line, tt.col)
			}
		})
	}
}
