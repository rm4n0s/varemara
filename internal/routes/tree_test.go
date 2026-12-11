package routes_test

import (
	"strings"
	"testing"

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
			got := strings.Join(g.Routes(find(t, g, tt.fn)), " ")
			if got != tt.want {
				t.Errorf("routes of %s:\n%s\nwant:\n%s", tt.fn, got, tt.want)
			}
		})
	}
}

// TestTree checks the drawing of what a function can't do.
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
