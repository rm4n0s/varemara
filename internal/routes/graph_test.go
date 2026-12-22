package routes_test

import (
	"os"
	"path/filepath"
	"strings"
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
	return build.CallGraph(pkgs), &diags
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

// TestInterfaceValue has a method of an interface as a value: the function
// that calls the value may run every method behind the interface, also the one of a type that stands in the same package.
// covers: VR-0602 VR-0617 VR-1424
func TestInterfaceValue(t *testing.T) {
	g, diags := load(t, "../../testdata/run/14.6-interface-value")
	if diags.Len() != 0 {
		t.Fatalf("%d diagnostics", diags.Len())
	}
	for _, edge := range []struct {
		a, b string
		want bool
	}{
		{"call", "File.Read", true},
		{"use", "File.Read", true},
		{"use", "call", true},
		{"main", "File.Read", false},
	} {
		if got := g.Calls(edge.a, edge.b); got != edge.want {
			t.Errorf("%s -> %s: %v, want %v", edge.a, edge.b, got, edge.want)
		}
	}
}

// TestPromotedGraph checks the edges of a call of a method that an embedded
// field has (SPEC §24.3): the step is the method of the embedded type, also
// through an interface, where the small function of the Itab is no step, and
// when the embedded field is an interface itself.
func TestPromotedGraph(t *testing.T) {
	g, diags := load(t, "../../testdata/run/38.2-promoted-routes")
	if diags.Len() != 0 {
		t.Fatalf("%d diagnostics", diags.Len())
	}
	tests := []struct {
		name string
		a, b string
		want bool
	}{
		{"by the outer type", "direct", "Purse.Take", true},
		{"through a pointer in the middle", "deep", "Purse.Take", true},
		{"a value receiver", "peek", "Purse.Peek", true},
		{"the outer type is no step", "direct", "Wallet.Take", false},
		{"through an interface", "spend", "Purse.Take", true},
		{"through an interface that has more methods, the embedded interface", "useBoth", "Purse.Take", true},
		{"not a method of another name", "useBoth", "Purse.Peek", false},
		{"a method value", "value", "Purse.Take", true},
		{"a method expression", "expr", "Purse.Take", true},
		{"not the other way round", "Purse.Take", "direct", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := g.Calls(tt.a, tt.b); got != tt.want {
				t.Errorf("%s -> %s: %v, want %v", tt.a, tt.b, got, tt.want)
			}
		})
	}
	if nodes := g.Nodes("Wallet.Take"); len(nodes) != 0 {
		t.Errorf("%d nodes for Wallet.Take, which is no function", len(nodes))
	}
}

// TestAnonymousGraph checks the edges of a call through an interface that has
// a struct type without a name behind it, which embeds a type with the method
// (SPEC §8.6, §24.3): the type is in a variable, in the field of a declared
// struct and in a slice, and the call reaches Purse.Take in each.
func TestAnonymousGraph(t *testing.T) {
	g, diags := load(t, "../../testdata/run/38.2-anon-routes")
	if diags.Len() != 0 {
		t.Fatalf("%d diagnostics", diags.Len())
	}
	tests := []struct {
		name string
		a, b string
		want bool
	}{
		{"a variable", "anon", "Purse.Take", true},
		{"the field of a struct", "field", "Purse.Take", true},
		{"a slice", "slice", "Purse.Take", true},
		{"a method that is no step", "anon", "Eye.Look", false},
		{"not the other way round", "Purse.Take", "anon", false},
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

// TestBranches checks the names that branch gives (SPEC §8.3). A
// constant name is a step of the function that gives it: it stands below
// what calls that function, and below the function and its other names;
// what the function calls stands below the name. A function that gives a
// name that is not a constant may give any name that no function has,
// the constant names of other functions too.
// In the program, main calls f4, f4 calls f2 and f3, and both call f1.
func TestBranches(t *testing.T) {
	type pair struct {
		a, b string
		want bool
	}
	check := func(t *testing.T, g *routes.Graph, tests []pair) {
		t.Helper()
		for _, tt := range tests {
			if got := g.Calls(tt.a, tt.b); got != tt.want {
				t.Errorf("%s -> %s: %v, want %v", tt.a, tt.b, got, tt.want)
			}
		}
	}

	t.Run("constant names", func(t *testing.T) {
		g, _ := load(t, "../../testdata/run/7.6-challenge")
		g.AddBranch(g.Nodes("f4")[0], "retry")
		g.AddBranch(g.Nodes("f4")[0], "again")
		check(t, g, []pair{
			{"main", "retry", true},
			{"f4", "retry", true},
			{"retry", "again", true},
			{"again", "retry", true},
			{"retry", "f2", true},
			{"retry", "f3", true},
			{"retry", "f1", false},
			{"f2", "retry", false},
			{"f1", "retry", false},
			{"retry", "anything", false},
			{"f4", "anything", false},
		})
	})

	t.Run("any name", func(t *testing.T) {
		g, _ := load(t, "../../testdata/run/7.6-challenge")
		g.AddBranch(g.Nodes("f4")[0], "retry")
		g.AddBranch(g.Nodes("f2")[0], "")
		g.AddBranch(g.Nodes("f2")[0], "")
		check(t, g, []pair{
			// A step of f2 may have any name.
			{"f4", "anything", true},
			{"retry", "anything", true},
			{"anything", "f1", true},
			{"anything", "other", true},
			{"f2", "anything", true},
			{"anything", "f3", false},
			{"f3", "anything", false},
			{"main", "anything", false},
			// The name that f4 gives too.
			{"retry", "f1", true},
			{"f2", "retry", true},
			{"f3", "retry", false},
			// A name that a function has is that function.
			{"f3", "f2", false},
			{"f4", "f1", false},
		})
	})
}

// TestPlaces checks the edges that places give the graph (SPEC §8.4,
// P9): what a resume block calls stands below every function that keeps
// a place with here(), and not below the function that the block stands in.
// covers: VR-1448 VR-1449
func TestPlaces(t *testing.T) {
	tests := []struct {
		name string
		dir  string
		a, b string
		want bool
	}{
		{"what a resume block calls, below the function that called here", "9.1-events", "Quest.onKill", "Door.onQuestCompleted", true},
		{"not below the function that the block stands in", "9.1-events", "World.Flush", "Door.onQuestCompleted", false},
		{"nor below the one above the place", "9.1-events", "World.Step", "Door.onQuestCompleted", false},
		{"the calls outside the block are as ever", "9.1-events", "World.Step", "Quest.onKill", true},
		{"a place made by a function", "9.1-resume", "keep", "broken", true},
		{"and by a method", "9.1-resume", "Game.Save", "show", true},
		{"any block may run under any place", "9.1-resume", "Game.Save", "broken", true},
		{"the function of the block", "9.1-resume", "under", "broken", false},
		{"a function that keeps a place and has a block", "9.1-resume", "ways", "broken", true},
		{"a function that calls neither", "9.1-resume", "deep", "broken", false},
	}
	graphs := map[string]*routes.Graph{}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := graphs[tt.dir]
			if g == nil {
				var diags *source.Diagnostics
				g, diags = load(t, "../../testdata/run/"+tt.dir)
				if diags.Len() != 0 {
					t.Fatalf("%d diagnostics", diags.Len())
				}
				graphs[tt.dir] = g
			}
			if got := g.Calls(tt.a, tt.b); got != tt.want {
				t.Errorf("%s -> %s: %v, want %v", tt.a, tt.b, got, tt.want)
			}
		})
	}
}

// TestResumeTree checks how the tree of a function shows what a resume block passes on: under a line of its own, and in no route.
// covers: VR-2785 VR-3094
func TestResumeTree(t *testing.T) {
	g, diags := load(t, "../../testdata/run/9.1-events")
	if diags.Len() != 0 {
		t.Fatalf("%d diagnostics", diags.Len())
	}
	flush := g.Find("World.Flush")
	if len(flush) != 1 {
		t.Fatalf("%d functions World.Flush", len(flush))
	}
	want := "World.Flush\n└── resume\n    └── Door.onQuestCompleted\n        └── [Unlocking]"
	if got := g.Tree(flush[0]); got != want {
		t.Errorf("tree:\n%s\nwant:\n%s", got, want)
	}
	if got, _ := g.Routes(flush[0], 100); len(got) != 0 {
		t.Errorf("routes: %q, want none", got)
	}
}

// TestCalledLiteral: a function literal that is called where it stands runs
// there and nowhere else (SPEC §16.1). It is no value that a call of a function value could run, and its call runs no value.
// covers: VR-0620 VR-3088
func TestCalledLiteral(t *testing.T) {
	const program = `package main

var n int

func quiet() { n++ }

func run(f func()) { f() }

func late() { defer func() { n++ }() }

func now() { func() { n++ }() }

func main() {
	run(quiet)
	late()
	now()
}
`
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "main.vare"), []byte(program), 0o644); err != nil {
		t.Fatal(err)
	}
	g, diags := load(t, dir)
	if diags.Len() != 0 {
		t.Fatalf("%d diagnostics", diags.Len())
	}
	for _, tt := range []struct {
		name string
		a, b string
		want bool
	}{
		{"the function value that is given", "run", "quiet", true},
		{"a deferred literal is below its function", "late", "late.func1", true},
		{"a called literal is below its function", "now", "now.func1", true},
		{"a deferred literal is no value", "run", "late.func1", false},
		{"a called literal is no value", "run", "now.func1", false},
		{"deferring a literal runs no value", "late", "quiet", false},
		{"calling a literal runs no value", "now", "quiet", false},
		{"nor another literal", "now", "late.func1", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := g.Calls(tt.a, tt.b); got != tt.want {
				t.Errorf("%s -> %s: %v, want %v", tt.a, tt.b, got, tt.want)
			}
		})
	}
}

// TestCalledLiteralUnderAPlace: a function literal that is called where it
// stands, inside a resume block, runs under the place (SPEC §8.4, §8.6): it
// stands below the function that kept the place, as what any other call in
// the block does, and not only below the function that the block is in. A
// route literal that the program can take is not refused (the compiler of
// 0.6.1 took it, and the commit that made a called literal no value lost it).
func TestCalledLiteralUnderAPlace(t *testing.T) {
	const program = `package main

func work() {}

func keep() place { return here() }

func later(p place) {
	resume p {
		func() { work() }()
	}
}

func outside() { func() { work() }() }

func main() {
	later(keep())
	outside()
}
`
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "main.vare"), []byte(program), 0o644); err != nil {
		t.Fatal(err)
	}
	g, diags := load(t, dir)
	if diags.Len() != 0 {
		t.Fatalf("%d diagnostics", diags.Len())
	}
	for _, tt := range []struct {
		name string
		a, b string
		want bool
	}{
		{"the literal of the block is below the place", "keep", "later.func1", true},
		{"and below the function that it is written in", "later", "later.func1", true},
		{"what it calls is below it", "later.func1", "work", true},
		{"a literal called outside a block is not below the place", "keep", "outside.func1", false},
		{"nor what it calls", "keep", "work", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := g.Calls(tt.a, tt.b); got != tt.want {
				t.Errorf("%s -> %s: %v, want %v", tt.a, tt.b, got, tt.want)
			}
		})
	}
}

// TestInit checks the step init (SPEC §6, §8.1): the functions init of a
// package and the values of its variables are one node. Nothing calls it,
// its function literals are numbered behind those of the variables, and an
// outcome that two of its functions have stands in it once.
func TestInit(t *testing.T) {
	g, diags := load(t, "../../testdata/run/37.2-init")
	if diags.Len() != 0 {
		t.Fatalf("%d diagnostics", diags.Len())
	}
	tests := []struct {
		a, b string
		want bool
	}{
		{"init", "load", true},
		{"init", "register", true},
		{"init", "init.func2", true},
		{"init", "init.func3", true},
		{"main", "init", false},
		{"main", "load", false},
	}
	for _, tt := range tests {
		if got := g.Calls(tt.a, tt.b); got != tt.want {
			t.Errorf("%s -> %s: %v, want %v", tt.a, tt.b, got, tt.want)
		}
	}
	grows := []string{}
	for _, n := range g.Nodes("init") {
		grows = append(grows, n.Grows...)
	}
	if strings.Join(grows, " ") != "Started" {
		t.Errorf("the outcomes of the functions init are %q, want Started once", grows)
	}
}
