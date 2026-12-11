package routes_test

import (
	"testing"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/routes"
	"github.com/rm4n0s/varemara/internal/source"
)

// load checks the program at path and returns its call graph.
func load(t *testing.T, path string) (*routes.Graph, *source.Diagnostics) {
	t.Helper()
	set := source.NewSet()
	var diags source.Diagnostics
	pkgs, err := build.Load(path, set, &diags)
	if err != nil {
		t.Fatal(err)
	}
	var all []routes.Package
	seen := map[*build.Package]bool{}
	var visit func(p *build.Package)
	visit = func(p *build.Package) {
		if p == nil || seen[p] {
			return
		}
		seen[p] = true
		for _, q := range p.Imports {
			visit(q)
		}
		// The package unsafe has no source: the compiler knows it.
		if p.Result != nil && p.Result.Info != nil {
			all = append(all, routes.Package{Path: p.Path, Files: p.Files, Info: p.Result.Info})
		}
	}
	for _, p := range pkgs {
		visit(p)
	}
	return routes.Build(all), &diags
}

// TestGraph checks the edges of the call graph of a program in which
// most calls are hidden (SPEC §8.6): what may stand directly below what
// in a route. Where the graph cannot know, it has the edge.
func TestGraph(t *testing.T) {
	g, diags := load(t, "../../testdata/run/7.7-accepted")
	if diags.Len() != 0 {
		t.Fatalf("%d diagnostics", diags.Len())
	}
	tests := []struct {
		name string
		a, b string
		want bool
	}{
		{"a call", "Door.Handle", "broken", true},
		{"a call of another package", "main", "Run", true},
		{"no call", "main", "broken", false},
		{"the other way round", "broken", "Door.Handle", false},
		{"a method of an interface: a type behind it", "Run", "Door.Handle", true},
		{"a method of an interface: an instance of a generic type", "Run", "Box.Handle", true},
		{"a method of an interface: a method with another name", "Run", "Counter.Check", false},
		{"a function value of that type", "Each", "each", true},
		{"a method value of that type", "Each", "Counter.Check", true},
		{"a method expression has another type", "Each", "Counter.Value", false},
		{"a function literal of that type", "Each", "main.func1", true},
		{"a function literal of another type", "Each", "main.func2", false},
		{"a function that is no value anywhere", "Each", "broken", false},
		{"a generic function, each of its instances", "Map", "each", true},
		{"a generic function, a literal for another instance", "Map", "main.func2", true},
		{"used as a value", "main", "each", true},
		{"a method used as a value", "main", "Counter.Check", true},
		{"returned as a value", "pick", "each", true},
		{"called as the value that was returned", "picked", "each", true},
		{"a function in a field", "Job.Start", "Counter.Check", true},
		{"a function literal", "nested", "nested.func1", true},
		{"a literal in a literal", "nested.func1", "nested.func2", true},
		{"a deferred literal", "late", "late.func1", true},
		{"what the literal calls", "late.func1", "broken", true},
		{"not the function around it", "late", "broken", false},
		{"a function that calls itself", "down", "down", true},
		{"an allocator of the program, under any function", "build", "Counting.Alloc", true},
		{"and under one that allocates nothing", "pick", "Counting.Free", true},
		{"what the allocator calls", "Counting.Alloc", "broken", true},
		{"not what stands above the allocator", "build", "broken", false},
		{"a name that the program does not have", "main", "nothing", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := g.Calls(tt.a, tt.b); got != tt.want {
				t.Errorf("%s -> %s: %v, want %v", tt.a, tt.b, got, tt.want)
			}
		})
	}
}

// TestNodes checks what the graph knows of single functions: the tags
// of a function, of a method and of a function literal, the functions
// that are no steps, and a name that two packages have.
func TestNodes(t *testing.T) {
	g, _ := load(t, "../../testdata/run/7.6-routes")
	tests := []struct {
		name   string
		node   string
		count  int
		tags   string
		noStep bool
	}{
		{"a function", "pay", 1, "", false},
		{"a method with a tag", "Ledger.Post", 1, "TooLarge", false},
		{"a function of a package that main does not import", "Verify", 1, "Fraud", false},
		{"a function literal with a tag", "outer.func1", 1, "Inner", false},
		{"a generic function", "Find", 1, "Missing", false},
		{"a method of a generic type", "Stack.Pop", 1, "Empty", false},
		{"a name of two packages", "Open", 2, "NoName", false},
		{"a function of the runtime", "newError", 1, "", true},
		{"nothing", "missing", 0, "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nodes := g.Nodes(tt.node)
			if len(nodes) != tt.count {
				t.Fatalf("%d nodes with the name %s, want %d", len(nodes), tt.node, tt.count)
			}
			tags := ""
			noStep := len(nodes) > 0
			for _, n := range nodes {
				for _, tag := range n.Tags {
					tags += tag
				}
				if n.NoStep == "" {
					noStep = false
				}
			}
			if tags != tt.tags || noStep != tt.noStep {
				t.Errorf("tags %q, no step %v; want %q, %v", tags, noStep, tt.tags, tt.noStep)
			}
		})
	}
}

// TestBranches checks the names that branch gives (SPEC §8.3), which
// step 10.2 tells the graph: a constant name stands below the function
// that gives it, and what that function calls may stand below the name;
// below a function that gives a name that is not a constant, any name
// may stand.
func TestBranches(t *testing.T) {
	g, _ := load(t, "../../testdata/run/7.6-challenge")
	g.AddBranch(g.Nodes("f4")[0], "retry")
	g.AddBranch(g.Nodes("f3")[0], "")
	tests := []struct {
		a, b string
		want bool
	}{
		{"f4", "retry", true},
		{"retry", "f2", true},
		{"retry", "f1", false},
		{"f2", "retry", false},
		{"f3", "anything", true},
		{"f3", "f2", false},
		{"f2", "anything", false},
	}
	for _, tt := range tests {
		if got := g.Calls(tt.a, tt.b); got != tt.want {
			t.Errorf("%s -> %s: %v, want %v", tt.a, tt.b, got, tt.want)
		}
	}
}
