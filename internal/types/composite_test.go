package types

import (
	"sort"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/ast"
)

// TestCompositeTypes checks the types of expressions with pointers,
// arrays, slices and structs, whether they have an address, and the
// constants that len makes.
func TestCompositeTypes(t *testing.T) {
	const prelude = `package p

type Point struct{ X, Y int }
type Line struct{ From, To Point; Name string }
type IDs []int

func mk() Point      { return Point{} }
func mkp() *Point    { return nil }
func mka() [3]int    { return [3]int{} }
func mks() []int     { return nil }

var (
	i    int
	pt   Point
	pp   *Point
	ln   Line
	pl   *Line
	arr  [3]int
	parr *[3]int
	sl   []int
	ids  IDs
	grid [2][3]Point
	pts  []Point
	ptrs []*Point
)
`
	tests := []struct {
		expr string
		typ  string
		kind string // variable, value or constant
		val  string
	}{
		{"&i", "*int", "value", ""},
		{"&pt", "*p.Point", "value", ""},
		{"*pp", "p.Point", "variable", ""},
		{"*&i", "int", "variable", ""},
		{"&*pp", "*p.Point", "value", ""},
		{"&Point{1, 2}", "*p.Point", "value", ""},
		{"&arr", "*[3]int", "value", ""},
		{"&arr[0]", "*int", "value", ""},
		{"&pt.X", "*int", "value", ""},
		{"&sl", "*[]int", "value", ""},

		{"pt.X", "int", "variable", ""},
		{"pp.Y", "int", "variable", ""},
		{"ln.From", "p.Point", "variable", ""},
		{"ln.From.X", "int", "variable", ""},
		{"pl.To.Y", "int", "variable", ""},
		{"(*pl).Name", "string", "variable", ""},
		{"mk().X", "int", "value", ""},
		{"mkp().X", "int", "variable", ""},
		{"Point{1, 2}.X", "int", "value", ""},
		{"(&pt).X", "int", "variable", ""},

		{"arr[0]", "int", "variable", ""},
		{"arr[i]", "int", "variable", ""},
		{"parr[1]", "int", "variable", ""},
		{"sl[i]", "int", "variable", ""},
		{"ids[0]", "int", "variable", ""},
		{"mka()[0]", "int", "value", ""},
		{"mks()[0]", "int", "variable", ""},
		{"grid[1]", "[3]p.Point", "variable", ""},
		{"grid[1][2]", "p.Point", "variable", ""},
		{"grid[1][2].X", "int", "variable", ""},
		{"pts[0].Y", "int", "variable", ""},
		{"ptrs[0].Y", "int", "variable", ""},
		{"[3]int{1, 2, 3}[1]", "int", "value", ""},
		{"[]int{1, 2, 3}[1]", "int", "variable", ""},

		{"arr[:]", "[]int", "value", ""},
		{"arr[1:2]", "[]int", "value", ""},
		{"parr[1:]", "[]int", "value", ""},
		{"sl[1:]", "[]int", "value", ""},
		{"sl[:i:i]", "[]int", "value", ""},
		{"ids[1:]", "p.IDs", "value", ""},
		{"grid[:]", "[][3]p.Point", "value", ""},
		{"grid[0][1:]", "[]p.Point", "value", ""},

		{"Point{}", "p.Point", "value", ""},
		{"Line{From: Point{1, 2}}", "p.Line", "value", ""},
		{"[3]int{}", "[3]int", "value", ""},
		{"[...]int{1, 2, 3, 4}", "[4]int", "value", ""},
		{"[...]int{9: 1}", "[10]int", "value", ""},
		{"[...]string{}", "[0]string", "value", ""},
		{"[]int{1, 2}", "[]int", "value", ""},
		{"[]Point{{1, 2}}", "[]p.Point", "value", ""},
		{"[]*Point{{1, 2}}", "[]*p.Point", "value", ""},
		{"[][]int{{1}, {2}}", "[][]int", "value", ""},
		{"IDs{1, 2}", "p.IDs", "value", ""},
		{"struct{ a int }{1}", "struct{a int}", "value", ""},

		{"len(arr)", "int", "constant", "3"},
		{"cap(arr)", "int", "constant", "3"},
		{"len(parr)", "int", "constant", "3"},
		{"len(grid[0])", "int", "constant", "3"},
		{"len(grid)", "int", "constant", "2"},
		{"len([...]int{1, 2})", "int", "constant", "2"},
		{"len(arr) * 2", "int", "constant", "6"},
		{"len(mka())", "int", "value", ""},
		{"len(grid[mks()[0]])", "int", "value", ""},
		{"len(sl)", "int", "value", ""},
		{"cap(sl)", "int", "value", ""},
		{"len(ids)", "int", "value", ""},
		{"len(arr[:])", "int", "value", ""},
		{"len(pts[0:1])", "int", "value", ""},
		{"copy(sl, ids)", "int", "value", ""},

		{"pt == pt", "bool", "value", ""},
		{"arr == [3]int{}", "bool", "value", ""},
		{"pp == nil", "bool", "value", ""},
		{"sl != nil", "bool", "value", ""},
		{"pp == &pt", "bool", "value", ""},
	}
	for _, tt := range tests {
		t.Run(tt.expr, func(t *testing.T) {
			res := mustCheck(t, prelude+"var result = "+tt.expr+"\n")
			init := res.Info.InitOrder[len(res.Info.InitOrder)-1]
			tv, ok := res.Info.Types[init.Rhs]
			if !ok {
				t.Fatalf("no type recorded for %s", tt.expr)
			}
			if got := tv.Type.String(); got != tt.typ {
				t.Errorf("type = %s, want %s", got, tt.typ)
			}
			kind := "value"
			switch {
			case tv.IsConst():
				kind = "constant"
			case tv.Addressable():
				kind = "variable"
			}
			if kind != tt.kind {
				t.Errorf("%s is a %s, want a %s", tt.expr, kind, tt.kind)
			}
			val := ""
			if tv.IsConst() {
				val = tv.Value.String()
			}
			if val != tt.val {
				t.Errorf("value = %q, want %q", val, tt.val)
			}
		})
	}
}

// TestSelectionsAndSliceLits checks what the checker records for the
// lowering: which field a selector names, and the hidden array of every
// slice literal.
func TestSelectionsAndSliceLits(t *testing.T) {
	const src = `package p

type Point struct{ X, Y int }
type Line struct{ From, To Point }

var pl *Line
var global = []int{1, 2, 3}

func f(l Line) int {
	a := l.To.Y
	b := pl.From.X
	s := []Point{{1, 2}, 5: {}}
	t := [][]int{{1}, {}, {2, 3, 4}}
	u := [2]int{}
	_, _, _ = s, t, u
	return a + b
}
`
	res := mustCheck(t, src)

	var sels []string
	for e, sel := range res.Info.Selections {
		s := ExprString(e) + ": field " + sel.Obj().Name() + " #" + string(rune('0'+sel.Index())) + " of " + sel.Recv().String()
		if sel.Indirect() {
			s += " (through the pointer)"
		}
		sels = append(sels, s)
	}
	sort.Strings(sels)
	wantSels := []string{
		"l.To.Y: field Y #1 of p.Point",
		"l.To: field To #1 of p.Line",
		"pl.From.X: field X #0 of p.Point",
		"pl.From: field From #0 of *p.Line (through the pointer)",
	}
	if strings.Join(sels, "\n") != strings.Join(wantSels, "\n") {
		t.Errorf("Selections:\n%s\nwant:\n%s", strings.Join(sels, "\n"), strings.Join(wantSels, "\n"))
	}

	var lits []string
	for e, arr := range res.Info.SliceLits {
		lits = append(lits, lineOf(t, src, e)+": "+litText(e)+" -> "+arr.String())
	}
	sort.Strings(lits)
	wantLits := []string{
		"12: []Point{…} -> [6]p.Point",
		"13: [][]int{…} -> [3][]int",
		"13: {…} -> [0]int",
		"13: {…} -> [1]int",
		"13: {…} -> [3]int",
		"7: []int{…} -> [3]int",
	}
	if strings.Join(lits, "\n") != strings.Join(wantLits, "\n") {
		t.Errorf("SliceLits:\n%s\nwant:\n%s", strings.Join(lits, "\n"), strings.Join(wantLits, "\n"))
	}
}

func litText(e *ast.CompositeLit) string { return ExprString(e) }
