package routes_test

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/routes"
	"github.com/rm4n0s/varemara/internal/source"
)

// loadSet loads the program in path as load does, with the set of its
// files, to say where a place is.
func loadSet(t *testing.T, path string) (*routes.Graph, *source.Set) {
	t.Helper()
	set := source.NewSet()
	var diags source.Diagnostics
	pkgs, err := build.Load(path, set, &diags)
	if err != nil {
		t.Fatal(err)
	}
	if diags.Len() != 0 {
		t.Fatalf("%d diagnostics", diags.Len())
	}
	return build.CallGraph(pkgs), set
}

// places writes places as "file:line:col" with the name of the file
// alone, joined by ",".
func places(set *source.Set, ps []source.Pos) string {
	var out []string
	for _, p := range ps {
		at := set.Position(p)
		out = append(out, filepath.Base(at.File)+":"+strconv.Itoa(at.Line)+":"+strconv.Itoa(at.Col))
	}
	return strings.Join(out, ",")
}

// describe writes a route of EachRoute on one line: its steps by package
// and name, the places of the calls out of each step, the function that
// declares the tag, the tag and its fails.
func describe(set *source.Set, r *routes.Route) string {
	var steps, calls []string
	for _, n := range r.Steps {
		steps = append(steps, n.Pkg+"."+n.Name)
	}
	for _, c := range r.Calls {
		calls = append(calls, "["+places(set, c)+"]")
	}
	return strings.Join(steps, " -> ") + " | " + strings.Join(calls, " ") + " | " + r.Decl.Pkg + "." + r.Decl.Name + " : " + r.Tag + " | " + places(set, r.Fails)
}

// TestEachRoute checks the routes that EachRoute gives, by their
// functions, with the places of their calls and of their fails (SPEC
// §28.1, step 60.2): two routes that Routes writes alike, through Save of
// store and Save of cache, are two; two calls of one function are one
// route with both places; a method behind an interface, a function
// literal, a generic function, and a tag of a function with no step
// (thread.Start), whose route ends at its caller with the call that leads
// to it.
func TestEachRoute(t *testing.T) {
	g, set := loadSet(t, "testdata/each")
	want := []string{
		"main.all -> main.twice -> example.org/each/store.Save | [main.vare:45:6] [main.vare:18:6,main.vare:19:6] | example.org/each/store.Save : DiskFull | store.vare:7:3,store.vare:10:3",
		"main.all -> main.twice -> example.org/each/cache.Save | [main.vare:45:6] [main.vare:20:6] | example.org/each/cache.Save : DiskFull | cache.vare:7:3",
		"main.all -> main.viaIface -> main.disk.Put -> example.org/each/store.Save | [main.vare:46:6] [main.vare:23:42] [main.vare:15:35] | example.org/each/store.Save : DiskFull | store.vare:7:3,store.vare:10:3",
		"main.all -> main.useFirst -> main.first | [main.vare:47:6] [main.vare:32:39] | main.first : Empty | main.vare:27:3",
		"main.all -> main.literal -> main.literal.func1 -> example.org/each/store.Save | [main.vare:48:6] [main.vare:36:6] [main.vare:35:28] | example.org/each/store.Save : DiskFull | store.vare:7:3,store.vare:10:3",
		"main.all -> main.spawn | [main.vare:49:6] [main.vare:40:11] | thread.Start : StartFailed | thread.vare",
	}
	var got []string
	end := g.EachRoute(find(t, g, "all"), 100, func(r *routes.Route) {
		line := describe(set, r)
		if r.Decl.Through {
			// The places of the library change with it: only that there are some.
			line = line[:strings.LastIndex(line, " | ")+3] + "thread.vare"
			if len(r.Fails) == 0 {
				t.Errorf("%s: no place where %s fails", line, r.Decl.Name)
			}
		}
		got = append(got, line)
	})
	if end != routes.Complete {
		t.Errorf("the search ended with %d", end)
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("the routes are\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if r, _ := g.Routes(find(t, g, "twice"), 100); strings.Join(r, " ") != "twice->Save.DiskFull" {
		t.Errorf("Routes of twice: %s", strings.Join(r, " "))
	}
}

// TestEachRouteLimit checks that the limit counts routes by their functions: twice has two routes that Routes writes as one.
// covers: VR-2777
func TestEachRouteLimit(t *testing.T) {
	g, set := loadSet(t, "testdata/each")
	twice := find(t, g, "twice")
	var got []string
	end := g.EachRoute(twice, 1, func(r *routes.Route) { got = append(got, describe(set, r)) })
	if end != routes.TooMany || len(got) != 1 {
		t.Errorf("limit 1: end %d, %d routes, want TooMany and 1", end, len(got))
	}
	if _, end := g.Routes(twice, 1); end != routes.Complete {
		t.Errorf("Routes with limit 1: end %d, want Complete", end)
	}
	got = nil
	if end := g.EachRoute(twice, 2, func(r *routes.Route) { got = append(got, describe(set, r)) }); end != routes.Complete || len(got) != 2 {
		t.Errorf("limit 2: end %d, %d routes, want Complete and 2", end, len(got))
	}
}

// TestEachRouteIsRoutes checks, for every function that is a step of
// each program of testdata, that the texts of the routes of EachRoute,
// each once in the order they come, are what Routes gives: the same
// search, by functions in place of names.
func TestEachRouteIsRoutes(t *testing.T) {
	for _, dir := range []string{"testdata/pass", "testdata/each", "testdata/dense", "testdata/densecant", "testdata/tangle", "testdata/tanglecant"} {
		g, _ := loadSet(t, dir)
		checked := 0
		for _, n := range g.Functions() {
			if n.NoStep != "" {
				continue
			}
			const limit = 500
			want, wantEnd := g.Routes(n, limit)
			var got []string
			seen := map[string]bool{}
			end := g.EachRoute(n, limit, func(r *routes.Route) {
				if s := r.String(); !seen[s] {
					seen[s] = true
					got = append(got, s)
				}
				if len(r.Calls) != len(r.Steps)-1 && (!r.Decl.Through || len(r.Calls) != len(r.Steps)) {
					t.Errorf("%s: %s: %d steps and %d lists of calls", dir, r.String(), len(r.Steps), len(r.Calls))
				}
				for i, c := range r.Calls {
					if len(c) == 0 {
						t.Errorf("%s: %s: no place for the call out of step %d", dir, r.String(), i)
					}
				}
			})
			if end != routes.Complete || wantEnd != routes.Complete {
				// A bound: the routes by their texts are at most those by their functions.
				if wantEnd == routes.Complete && len(want) > len(got) && end == routes.Complete {
					t.Errorf("%s: %s: %d routes by text, %d by function", dir, n.Name, len(want), len(got))
				}
				continue
			}
			checked++
			if strings.Join(got, " ") != strings.Join(want, " ") {
				t.Errorf("%s: %s:\n%s\nwant\n%s", dir, n.Name, strings.Join(got, " "), strings.Join(want, " "))
			}
		}
		if checked == 0 {
			t.Errorf("%s: no function was compared", dir)
		}
		t.Logf("%s: %d functions compared", dir, checked)
	}
}

// TestEachRouteShapes checks three shapes of testdata/each beside the routes of all: a generic
// function with two instances has its fail once; a function with no step (thread.NewPool) that
// passes on the error of another (thread.Start) gives a route for each declaration, both ending
// at pool with the call of pool that leads there, and two for the limit; a function with two tags
// has the fails of each with its tag.
func TestEachRouteShapes(t *testing.T) {
	g, set := loadSet(t, "testdata/each")
	tests := []struct {
		fn   string
		want []string
	}{
		{"useFirstName", []string{"main.useFirstName -> main.first | [main.vare:58:46] | main.first : Empty | main.vare:27:3"}},
		{"two", []string{
			"main.two |  | main.two : Low | main.vare:70:3",
			"main.two |  | main.two : High | main.vare:73:3",
		}},
	}
	for _, tt := range tests {
		var got []string
		g.EachRoute(find(t, g, tt.fn), 100, func(r *routes.Route) { got = append(got, describe(set, r)) })
		if strings.Join(got, "\n") != strings.Join(tt.want, "\n") {
			t.Errorf("%s:\n%s\nwant\n%s", tt.fn, strings.Join(got, "\n"), strings.Join(tt.want, "\n"))
		}
	}

	pool := find(t, g, "pool")
	decls := map[string]bool{}
	g.EachRoute(pool, 100, func(r *routes.Route) {
		decls[r.Decl.Pkg+"."+r.Decl.Name+" : "+r.Tag] = true
		if len(r.Steps) != 1 || len(r.Calls) != 1 || places(set, r.Calls[0]) != "main.vare:63:11" || !r.Decl.Through {
			t.Errorf("pool: %s", describe(set, r))
		}
	})
	if !decls["thread.NewPool : StartFailed"] || !decls["thread.Start : StartFailed"] {
		t.Errorf("pool: the declarations are %v", decls)
	}
	if end := g.EachRoute(pool, 1, func(*routes.Route) {}); end != routes.TooMany {
		t.Errorf("pool with the limit 1: end %d, want TooMany: the two declarations are two routes", end)
	}
}

// growsText writes a route of EachGrowsRoute as GrowsRoutes writes it: a
// step that names itself with branch in parentheses.
func growsText(r *routes.Route) string {
	names := make([]string, len(r.Steps))
	for i, n := range r.Steps {
		names[i] = n.Name
		if n.Branched() {
			names[i] = "(" + n.Name + ")"
		}
	}
	return strings.Join(names, "->") + "." + r.Tag
}

// TestEachGrowsRouteIsGrowsRoutes checks, for every function that is a
// step of the programs of testdata and of the programs of testdata/run
// that grow outcomes, that the texts of the routes of EachGrowsRoute, each
// once in the order they come, are what GrowsRoutes gives (the search of
// "grows -routes"), and that every route has a place for each edge.
func TestEachGrowsRouteIsGrowsRoutes(t *testing.T) {
	dirs := []string{"testdata/pass", "testdata/each", "testdata/dense", "testdata/tangle"}
	runs, err := filepath.Glob("../../testdata/run/*/main.vare")
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range runs {
		src, err := os.ReadFile(m)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(src), " grows ") {
			dirs = append(dirs, filepath.Dir(m))
		}
	}
	routesSeen := 0
	for _, dir := range dirs {
		set := source.NewSet()
		var diags source.Diagnostics
		pkgs, err := build.Load(dir, set, &diags)
		if err != nil || diags.Len() != 0 {
			continue // a program that is meant to fail to build has no graph here
		}
		g := build.CallGraph(pkgs)
		for _, n := range g.Functions() {
			if n.NoStep != "" {
				continue
			}
			const limit = 300
			want, wantEnd := g.GrowsRoutes(n, limit)
			var got []string
			seen := map[string]bool{}
			end := g.EachGrowsRoute(n, limit, func(r *routes.Route) {
				routesSeen++
				if s := growsText(r); !seen[s] {
					seen[s] = true
					got = append(got, s)
				}
				wantCalls := len(r.Steps) - 1
				if r.Decl != r.Steps[len(r.Steps)-1] {
					wantCalls++
				}
				if len(r.Calls) != wantCalls || len(r.Kinds) != wantCalls {
					t.Errorf("%s: %s: %d steps, %d lists of calls and %d of kinds", dir, growsText(r), len(r.Steps), len(r.Calls), len(r.Kinds))
				}
				for i, c := range r.Calls {
					if len(c) == 0 || len(c) != len(r.Kinds[i]) {
						t.Errorf("%s: %s: edge %d has %d places and %d kinds", dir, growsText(r), i, len(c), len(r.Kinds[i]))
					}
				}
			})
			if end != routes.Complete || wantEnd != routes.Complete {
				continue
			}
			if strings.Join(got, " ") != strings.Join(want, " ") {
				t.Errorf("%s: %s:\n%s\nwant\n%s", dir, n.Name, strings.Join(got, " "), strings.Join(want, " "))
			}
		}
	}
	if routesSeen < 100 {
		t.Errorf("%d routes, want 100 or more", routesSeen)
	}
	t.Logf("%d programs, %d routes", len(dirs), routesSeen)
}

// TestEdgeKinds checks the names of the kinds of an edge.
func TestEdgeKinds(t *testing.T) {
	names := []string{"call", "literal", "value", "interface", "through", "resume"}
	for i, name := range names {
		if got := routes.EdgeKind(i).String(); got != name {
			t.Errorf("kind %d is %s, want %s", i, got, name)
		}
	}
	if routes.EdgeKind(len(names)).String() != "unknown" {
		t.Error("a kind out of range has a name")
	}
}

// TestWalkBounds checks what WalkRoutes and WalkGrowsRoutes give of
// testdata/bounds (SPEC §28.2, step 60.4): a recursion of a function and
// of two at the call that leads back, where the search stops; a diamond
// with its two routes; a call of an interface that no type has and of a
// function value of a type that no function is a value of, as unresolved
// calls with what they call; an unresolved call that passes no error on
// is one of outcomes alone.
func TestWalkBounds(t *testing.T) {
	g, set := loadSet(t, "testdata/bounds")
	line := func(prefix string, r *routes.Route) string {
		return prefix + " " + describe(set, r) + " " + r.Callee
	}
	tests := []struct {
		grows bool
		want  []string
	}{
		{false, []string{
			"route main.all -> main.self | [main.vare:70:6] | main.self : Deep | main.vare:13:3 ",
			"recursion main.all -> main.self | [main.vare:70:6] [main.vare:15:6] | main.self :  |  ",
			"route main.all -> main.pong -> main.ping | [main.vare:71:6] [main.vare:27:29] | main.ping : Lost | main.vare:21:3 ",
			"recursion main.all -> main.pong -> main.ping | [main.vare:71:6] [main.vare:27:29] [main.vare:23:6] | main.pong :  |  ",
			"route main.all -> main.top -> main.left -> main.bottom | [main.vare:72:6] [main.vare:31:6] [main.vare:36:24] | main.bottom : Bottom | main.vare:42:29 ",
			"route main.all -> main.top -> main.right -> main.bottom | [main.vare:72:6] [main.vare:32:6] [main.vare:39:25] | main.bottom : Bottom | main.vare:42:29 ",
			"unresolved main.all -> main.never | [main.vare:73:6] [main.vare:45:32] | main.never :  |  Never.Do",
			"unresolved main.all -> main.hook | [main.vare:74:6] [main.vare:49:9] | main.hook :  |  func(int, string) bool cant",
		}},
		{true, []string{
			"route main.all -> main.spin | [main.vare:75:2] | main.spin : Spun | main.vare:56:2 ",
			"recursion main.all -> main.spin | [main.vare:75:2] [main.vare:58:3] | main.spin :  |  ",
			"route main.all -> main.watch | [main.vare:76:2] | main.watch : Watched | main.vare:64:2 ",
			"unresolved main.all -> main.watch | [main.vare:76:2] [main.vare:65:9] | main.watch :  |  Never.Do",
		}},
	}
	for _, tt := range tests {
		var got []string
		w := &routes.Walk{
			Limit:      100,
			Route:      func(r *routes.Route) { got = append(got, line("route", r)) },
			Recursion:  func(r *routes.Route) { got = append(got, line("recursion", r)) },
			Unresolved: func(r *routes.Route) { got = append(got, line("unresolved", r)) },
		}
		var end routes.End
		if tt.grows {
			end = g.WalkGrowsRoutes(find(t, g, "all"), w)
		} else {
			end = g.WalkRoutes(find(t, g, "all"), w)
		}
		if end != routes.Complete || w.Steps == 0 {
			t.Errorf("grows %v: end %d after %d steps", tt.grows, end, w.Steps)
		}
		if strings.Join(got, "\n") != strings.Join(tt.want, "\n") {
			t.Errorf("grows %v:\n%s\nwant\n%s", tt.grows, strings.Join(got, "\n"), strings.Join(tt.want, "\n"))
		}
	}
}

// TestWalkLimits checks the limit of routes at the diamond of
// testdata/bounds (two routes: the limit 2 is complete, 1 is TooMany
// after one route), and the budget of steps on a dense graph: a search
// that runs out of it ends TooLong after exactly that many steps, the
// same each time.
func TestWalkLimits(t *testing.T) {
	g, _ := loadSet(t, "testdata/bounds")
	top := find(t, g, "top")
	for _, tt := range []struct {
		limit  int
		end    routes.End
		routes int
	}{{2, routes.Complete, 2}, {1, routes.TooMany, 1}, {3, routes.Complete, 2}} {
		n := 0
		w := &routes.Walk{Limit: tt.limit, Route: func(*routes.Route) { n++ }}
		if end := g.WalkRoutes(top, w); end != tt.end || n != tt.routes {
			t.Errorf("limit %d: end %d with %d routes, want %d with %d", tt.limit, end, n, tt.end, tt.routes)
		}
	}

	// One route reached by two ways, by name and through an interface, is
	// one route for the limit.
	visits := 0
	if end := g.WalkRoutes(find(t, g, "both"), &routes.Walk{Limit: 1, Route: func(*routes.Route) { visits++ }}); end != routes.Complete || visits != 2 {
		t.Errorf("both with the limit 1: end %d after %d visits, want Complete after 2", end, visits)
	}

	dense, _ := loadSet(t, "testdata/tanglecant")
	var steps []int
	for range 2 {
		for _, n := range dense.Functions() {
			if n.NoStep != "" {
				continue
			}
			w := &routes.Walk{Limit: 1, Route: func(*routes.Route) {}}
			if dense.WalkRoutes(n, w) == routes.TooLong {
				steps = append(steps, w.Steps)
				break
			}
		}
	}
	if len(steps) != 2 || steps[0] != steps[1] || steps[0] < 10000 {
		t.Errorf("the searches that ran out of steps took %v steps", steps)
	}

	// A recursion is reported once for each call back: the nine functions of
	// tanglecant each call the eight others and World.Run, 81 calls back,
	// which the search meets on more than a million ways.
	recursions := 0
	w := &routes.Walk{Limit: 10000, Route: func(*routes.Route) {}, Recursion: func(*routes.Route) { recursions++ }}
	if end := dense.WalkRoutes(find(t, dense, "World.Run"), w); end != routes.TooLong || recursions != 81 || w.Steps != 2010000 {
		t.Errorf("World.Run: end %d, %d recursions in %d steps, want TooLong, 81 and 2010000", end, recursions, w.Steps)
	}
}
