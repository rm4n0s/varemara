package routes_test

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/rm4n0s/varemara/internal/routes"
)

// find returns the one function of the graph with the name.
func find(t *testing.T, g *routes.Graph, name string) *routes.Node {
	t.Helper()
	found := g.Find(name)
	if len(found) != 1 {
		t.Fatalf("%d functions %s, want one", len(found), name)
	}
	return found[0]
}

// TestRoutes checks what a function passes on (SPEC §16.1), by the
// routes from it to every tag that it can fail with.
func TestRoutes(t *testing.T) {
	g, diags := load(t, "testdata/pass")
	if diags.Len() != 0 {
		t.Fatalf("%d diagnostics", diags.Len())
	}
	tests := []struct {
		name string
		fn   string
		want string // the routes, with a space between them
	}{
		{"its own tag", "a", "a.A"},
		{"under try", "tried", "tried->a.A tried->c.C"},
		{"the same function twice stands once", "twice", "twice->a.A"},
		{"fail f()", "failCall", "failCall->b.B"},
		{"a variable and fail e", "failVar", "failVar->a.A"},
		{"a variable that is returned", "result", "result->b.B"},
		{"a call that is returned", "whole", "whole->result->b.B"},
		{"a call that is all the results", "pair", "pair->moved->a.A"},
		{"from a variable to another", "moved", "moved->a.A"},
		{"a result with a name", "named", "named->b.B"},
		{"a variable that gets two errors", "later", "later->b.B later->c.C"},
		{"in the head of an if", "head", "head->b.B"},
		{"handled", "handled", ""},
		{"one handled, one passed on", "half", "half->c.C"},
		{"thrown away", "dropped", ""},
		{"a failure of its own in place of the other's", "own", "own.Own"},
		{"a method", "method", "method->Slow.Do.Stuck method->Slow.Do.Late"},
		{"a method of an interface", "through", "through->Slow.Do.Stuck through->Slow.Do.Late through->Chain.Do.Stuck through->Chain.Do->Slow.Do.Stuck through->Chain.Do->Slow.Do.Late"},
		{"a method that calls its interface", "Chain.Do", "Chain.Do.Stuck Chain.Do->Slow.Do.Stuck Chain.Do->Slow.Do.Late"},
		{"a function value", "value", "value->literal.func1.Small value->literal.func1->a.A value->a.A value->c.C"},
		{"a function literal", "literal.func1", "literal.func1.Small literal.func1->a.A"},
		{"a generic function", "generic", "generic->first->a.A"},
		{"nothing at all", "main", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			routes, _ := g.Routes(find(t, g, tt.fn), 100)
			got := strings.Join(routes, " ")
			if got != tt.want {
				t.Errorf("routes of %s:\n%s\nwant:\n%s", tt.fn, got, tt.want)
			}
		})
	}
}

// TestTree checks the drawing of what a function can't do.
// covers: VR-1426 VR-1433 VR-1436
func TestTree(t *testing.T) {
	g, diags := load(t, "testdata/pass")
	if diags.Len() != 0 {
		t.Fatalf("%d diagnostics", diags.Len())
	}
	tests := []struct {
		name string
		fn   string
		want string
	}{
		{"a function that passes nothing on and has no tag", "handled", "handled"},
		{"tags only", "Slow.Do", `Slow.Do
├── [Stuck]
└── [Late]`},
		{"functions, in the order of the source", "tried", `tried
├── a
│   └── [A]
└── c
    └── [C]`},
		{"a function below a function", "whole", `whole
└── result
    └── b
        └── [B]`},
		{"an interface, and a function that is on the way already", "through", `through
└── Step.Do
    ├── Slow.Do
    │   ├── [Stuck]
    │   └── [Late]
    └── Chain.Do
        ├── [Stuck]
        └── Step.Do
            ├── Slow.Do
            │   ├── [Stuck]
            │   └── [Late]
            └── Chain.Do (recursive)`},
		{"a function value, by its type", "value", `value
└── func(int) int cant
    ├── literal.func1
    │   ├── [Small]
    │   └── a
    │       └── [A]
    ├── a
    │   └── [A]
    └── c
        └── [C]`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := g.Tree(find(t, g, tt.fn)); got != tt.want {
				t.Errorf("tree of %s:\n%s\nwant:\n%s", tt.fn, got, tt.want)
			}
		})
	}
}

// TestFind checks how a function is named for the command.
// covers: VR-1421
func TestFind(t *testing.T) {
	g, diags := load(t, "../../testdata/run/7.6-routes")
	if diags.Len() != 0 {
		t.Fatalf("%d diagnostics", diags.Len())
	}
	tests := []struct {
		name string
		fn   string
		want string // the packages of the functions that are found
	}{
		{"a function", "pay", "main"},
		{"a method", "Ledger.Post", "example.com/bank/ledger"},
		{"a function of two packages", "Open", "example.com/bank/ledger main"},
		{"the one of the program itself", "main.Open", "main"},
		{"with the name of its package", "ledger.Open", "example.com/bank/ledger"},
		{"with the path of its package", "example.com/bank/ledger.Open", "example.com/bank/ledger"},
		{"a method with its package", "ledger.Ledger.Post", "example.com/bank/ledger"},
		{"a method with the path of its package", "example.com/bank/ledger.Ledger.Post", "example.com/bank/ledger"},
		{"another package", "audit.Open", ""},
		{"a package that the program does not have", "disk.Open", ""},
		{"a function that the program does not have", "close", ""},
		{"a function of C is no step", "write", ""},
		{"no name", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var pkgs []string
			for _, n := range g.Find(tt.fn) {
				pkgs = append(pkgs, n.Pkg)
			}
			if got := strings.Join(pkgs, " "); got != tt.want {
				t.Errorf("Find(%q): %q, want %q", tt.fn, got, tt.want)
			}
		})
	}
}

// TestTreeOfADenseGraph checks that the drawing of what a function can't
// do is as long as the call graph is, as the drawing of what grows is
// (below): 16 layers of two functions that each pass on the errors of both functions of the next layer.
// covers: VR-1435 VR-1454 VR-1455 VR-2493
func TestTreeOfADenseGraph(t *testing.T) {
	g, diags := load(t, "testdata/densecant")
	if diags.Len() != 0 {
		t.Fatalf("%d diagnostics", diags.Len())
	}
	tree := g.Tree(find(t, g, "Run"))
	lines := strings.Split(tree, "\n")
	if len(lines) > 120 {
		t.Errorf("the drawing has %d lines, want at most 120", len(lines))
	}
	for i := 0; i < 16; i++ {
		for _, k := range []string{"a", "b"} {
			tag := "[T" + strconv.Itoa(i) + k + "]"
			want := 1
			if i == 15 {
				want = 2 // a function with nothing below it is drawn where it is called
			}
			if n := strings.Count(tree, tag); n != want {
				t.Errorf("%s is drawn %d times, want %d", tag, n, want)
			}
		}
	}
	depth := func(line string) int { return utf8.RuneCountInString(line[:strings.Index(line, "── ")]) }
	again := 0
	for i, line := range lines {
		if !strings.HasSuffix(line, " (drawn above)") {
			continue
		}
		again++
		if i+1 < len(lines) && depth(lines[i+1]) > depth(line) {
			t.Errorf("a function that is drawn above has a drawing below it:\n%s\n%s", line, lines[i+1])
		}
	}
	if again == 0 || !strings.Contains(tree, "f9b (drawn above)\n") {
		t.Errorf("no function is drawn above in:\n%s", tree)
	}
}

// TestRoutesLimit checks that the list of routes stops at the limit, and
// says that it did.
func TestRoutesLimit(t *testing.T) {
	g, diags := load(t, "testdata/densecant")
	if diags.Len() != 0 {
		t.Fatalf("%d diagnostics", diags.Len())
	}
	root := find(t, g, "Run")
	const all = 1<<17 - 2
	for _, tt := range []struct {
		name    string
		limit   int
		wantLen int
		wantEnd routes.End
	}{
		{"every route", all, all, routes.Complete},
		{"one route too many", all - 1, all - 1, routes.TooMany},
		{"a hundred", 100, 100, routes.TooMany},
		{"one", 1, 1, routes.TooMany},
		{"a limit that no number holds", math.MaxInt, all, routes.Complete},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, end := g.Routes(root, tt.limit)
			if len(got) != tt.wantLen || end != tt.wantEnd {
				t.Errorf("Routes(%d) = %d routes, end %v; want %d routes, end %v", tt.limit, len(got), end, tt.wantLen, tt.wantEnd)
			}
			if len(got) > 0 && got[0] != "Run->f0a.T0a" {
				t.Errorf("the first route is %s", got[0])
			}
		})
	}
}

// TestGrowsTreeOfADenseGraph checks that the drawing of what grows is as
// long as the call graph is, and not as long as the number of ways
// through it: 16 layers of two functions that each call both functions of
// the next layer have 2 to the power of 16 ways, and the drawing used to
// be 262141 lines long, and to double with each layer (a real program
// that calls net/http filled the memory of the machine).
func TestGrowsTreeOfADenseGraph(t *testing.T) {
	g, diags := load(t, "testdata/dense")
	if diags.Len() != 0 {
		t.Fatalf("%d diagnostics", diags.Len())
	}
	tree := g.GrowsTree(find(t, g, "World.Step"))
	if lines := strings.Count(tree, "\n") + 1; lines > 120 {
		t.Errorf("the drawing has %d lines, want at most 120", lines)
	}
	// Each outcome is drawn once, but those of the last layer: a function
	// with nothing below it is drawn in full where it is called, and both
	// functions of the layer before call both of them.
	for i := 0; i < 16; i++ {
		for _, k := range []string{"a", "b"} {
			outcome := "[Out" + strconv.Itoa(i) + k + "]"
			want := 1
			if i == 15 {
				want = 2
			}
			if n := strings.Count(tree, outcome); n != want {
				t.Errorf("%s is drawn %d times, want %d", outcome, n, want)
			}
		}
	}
	// A function that was drawn is named again, and not drawn again: the
	// line after it is no deeper than it.
	depth := func(line string) int { return utf8.RuneCountInString(line[:strings.Index(line, "── ")]) }
	lines := strings.Split(tree, "\n")
	again := 0
	for i, line := range lines {
		if !strings.HasSuffix(line, " (drawn above)") {
			continue
		}
		again++
		if i+1 < len(lines) && depth(lines[i+1]) > depth(line) {
			t.Errorf("a function that is drawn above has a drawing below it:\n%s\n%s", line, lines[i+1])
		}
	}
	if again == 0 || !strings.Contains(tree, "f9b (drawn above)\n") {
		t.Errorf("no function is drawn above in:\n%s", tree)
	}
}

// TestGrowsRoutesLimit checks that the list of routes stops at the limit, and says that it did.
// covers: VR-1458
func TestGrowsRoutesLimit(t *testing.T) {
	g, diags := load(t, "testdata/dense")
	if diags.Len() != 0 {
		t.Fatalf("%d diagnostics", diags.Len())
	}
	root := find(t, g, "World.Step")
	const all = 1<<17 - 2
	tests := []struct {
		name    string
		limit   int
		wantLen int
		wantEnd routes.End
	}{
		{"every route", all, all, routes.Complete},
		{"one route too many", all - 1, all - 1, routes.TooMany},
		{"a hundred", 100, 100, routes.TooMany},
		{"one", 1, 1, routes.TooMany},
		{"a limit that no number holds", math.MaxInt, all, routes.Complete},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, end := g.GrowsRoutes(root, tt.limit)
			if len(got) != tt.wantLen || end != tt.wantEnd {
				t.Errorf("GrowsRoutes(%d) = %d routes, end %v; want %d routes, end %v", tt.limit, len(got), end, tt.wantLen, tt.wantEnd)
			}
			if len(got) > 0 && got[0] != "World.Step->f0a.Out0a" {
				t.Errorf("the first route is %s", got[0])
			}
		})
	}
}

// tangle writes a program of n functions that call each other, and one of
// them that is called by a function with one route: there are n! ways
// through the calls and one route. what is "grows" or "cant".
func tangle(t *testing.T, what string, n int) string {
	t.Helper()
	var b strings.Builder
	call, calls, head := "w.Run()", "w.Run()", "func (w *World) Run() grows Done {\n\tcontext.fate = w.fate\n\tgrow Done()\n"
	fhead := "func f%d() {\n"
	if what == "cant" {
		// every function passes on the errors of the others
		call, calls = "_ = w.Run()", "try w.Run()"
		head = "func (w *World) Run() cant Done {\n\tif w.fate == nil {\n\t\tfail Done(\"done\")\n\t}\n"
		fhead = "func f%d() cant {\n"
	}
	try := ""
	if what == "cant" {
		try = "try "
	}
	b.WriteString("package main\n\nimport \"destiny\"\n\ntype World struct{ fate *destiny.Tree }\n\nfunc main() { w := &World{}; " + call + " }\n\n")
	b.WriteString(head)
	for i := 0; i < n; i++ {
		fmt.Fprintf(&b, "\t%sf%d()\n", try, i)
	}
	b.WriteString("}\n\n")
	for i := 0; i < n; i++ {
		fmt.Fprintf(&b, fhead, i)
		for j := 0; j < n; j++ {
			if j != i {
				fmt.Fprintf(&b, "\t%sf%d()\n", try, j)
			}
		}
		b.WriteString("\tvar w World\n\t" + calls + "\n}\n\n")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "main.vare"), []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

// TestRoutesSearchEnds: a function whose calls come back to each other has
// n! ways through them and one route: the search ends because of its steps
// and says so, and not that there are more routes than the limit, which there are not; with the steps that a larger limit gives it is done.
// covers: VR-1438 VR-1459
func TestRoutesSearchEnds(t *testing.T) {
	for _, what := range []string{"grows", "cant"} {
		t.Run(what, func(t *testing.T) {
			g, diags := load(t, tangle(t, what, 8))
			if diags.Len() != 0 {
				t.Fatalf("%d diagnostics", diags.Len())
			}
			root := find(t, g, "World.Run")
			routesOf := func(limit int) ([]string, routes.End) {
				if what == "grows" {
					return g.GrowsRoutes(root, limit)
				}
				return g.Routes(root, limit)
			}
			got, end := routesOf(10)
			if end != routes.TooLong {
				t.Errorf("limit 10: the end is %v with %d routes, want TooLong", end, len(got))
			}
			got, end = routesOf(10000)
			if end != routes.Complete || len(got) != 1 {
				t.Errorf("limit 10000: the end is %v with %d routes %q, want Complete and one", end, len(got), got)
			}
		})
	}
}
