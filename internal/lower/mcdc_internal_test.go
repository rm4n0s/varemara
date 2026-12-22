package lower

import (
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/parser"
	"github.com/rm4n0s/varemara/internal/source"
)

// TestMCDCWays lists the ways through decisions (step 27.10, SPEC §22.3): from
// left to right, at every condition the way with false before the way with
// true; ! and parentheses go through to the conditions, and a ! of no && or
// || is a condition with its value: in !(a && b) || !c, the third condition
// is !c, and its false gives the result false. The weight of a condition is how far the
// number of the way moves when it is true, and the sum of the weights of the
// conditions that were true is the number of the way, for every way.
func TestMCDCWays(t *testing.T) {
	tests := []struct {
		expr string
		ways string
	}{
		{"a && b", "F-:F;TF:F;TT:T"},
		{"a || b", "FF:F;FT:T;T-:T"},
		{"a && (b || c)", "F--:F;TFF:F;TFT:T;TT-:T"},
		{"(a || b) && (c || d)", "FF--:F;FTFF:F;FTFT:T;FTT-:T;T-FF:F;T-FT:T;T-T-:T"},
		{"!(a && b) || !c", "F--:T;TF-:T;TTF:F;TTT:T"},
		{"a && b && c && d && e && f", "F-----:F;TF----:F;TTF---:F;TTTF--:F;TTTTF-:F;TTTTTF:F;TTTTTT:T"},
	}
	for _, tt := range tests {
		t.Run(tt.expr, func(t *testing.T) {
			src := "package p\n\nvar x = " + tt.expr + "\n"
			file := &source.File{Name: "p.vare", Content: []byte(src)}
			set := source.NewSet()
			set.Add(file)
			var diags source.Diagnostics
			f := parser.ParseFile(file, &diags)
			if diags.Len() > 0 {
				t.Fatalf("%d mistakes in %q", diags.Len(), src)
			}
			e := f.Decls[0].(*ast.GenDecl).Specs[0].(*ast.ValueSpec).Values[0]
			leaves := mcdcLeaves(e)
			index := map[ast.Expr]int{}
			for i, c := range leaves {
				index[c] = i
			}
			ways := mcdcWays(e, index)
			l := &lowerer{set: set}
			text := l.mcdcText(leaves, ways)
			if _, got, _ := strings.Cut(text, " "); got != tt.ways {
				t.Errorf("ways %s, want %s", got, tt.ways)
			}
			weights := mcdcWeights(ways, len(leaves))
			for number, w := range ways {
				sum := 0
				for _, s := range w.steps {
					if s.value {
						sum += weights[s.cond]
					}
				}
				if sum != number {
					t.Errorf("the way %d (%v) gets the number %d by the weights %v", number, w, sum, weights)
				}
			}
		})
	}
}
