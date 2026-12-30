package frontcompat

import (
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/routes"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/testutil"
)

// TestEachRouteOfPrograms is the test of the two front ends of steps 60.2 and 60.3: for every
// function of the programs that routesFunctions lists (those of testdata/functions.txt of
// vare/routes) whose signature has cant, and for the function all of internal/routes/testdata/each
// (two functions Save of two packages, a method behind an interface, a literal, a generic function
// and a tag of a function with no step), "dump each" writes, from EachRoute of vare/routes, the
// lines that EachRoute of internal/routes gives: the same routes by their functions, in the same
// order, with the same places and kinds of their calls and the same fails; and for every one of
// them whose signature has grows, and six functions of testdata/coverage/outcomes (a thread, a
// function value, two outcomes spelled alike, a kept place, an interface, a computed branch),
// "dump each -grows" writes what EachGrowsRoute gives. Each of them is compared once more with -open,
// where a route ends at a call that several functions may stand behind (step 63.6).
func TestEachRouteOfPrograms(t *testing.T) {
	testutil.NeedRuntime(t)
	compiler := testutil.BuildCompiler(t)
	env := loadEnv(t, compiler)
	dump := buildDump(t, compiler, env)
	var keys []string
	for _, key := range routesFunctions(t) {
		dir, name, _ := strings.Cut(strings.TrimPrefix(key, "../../../"), " ")
		if cantOf(t, dir, name) {
			keys = append(keys, "cant "+dir+" "+name)
		}
		for _, g := range growsFunctionNames(t, dir) {
			if g == name {
				keys = append(keys, "grows "+dir+" "+name)
			}
		}
	}
	keys = append(keys, "cant internal/routes/testdata/each all", "grows testdata/coverage/outcomes/game Spawn", "grows testdata/coverage/outcomes/game UseValue", "grows testdata/coverage/outcomes/game Same", "grows testdata/coverage/outcomes/game Keep", "grows testdata/coverage/outcomes/game Via", "grows testdata/coverage/outcomes/game Computed", "cant internal/routes/testdata/bounds all", "grows internal/routes/testdata/bounds all", "cant internal/routes/testdata/densecant main", "cant internal/routes/testdata/open all", "grows internal/routes/testdata/open all")
	for _, key := range slices.Clone(keys) {
		keys = append(keys, "open "+key)
	}
	if len(keys) < 60 {
		t.Fatalf("%d functions, want 60 or more", len(keys))
	}
	forEach(t, keys, func(key string) string {
		key, open := strings.CutPrefix(key, "open ")
		kind, rest, _ := strings.Cut(key, " ")
		dir, name, _ := strings.Cut(rest, " ")
		want, fails := eachText(dir, name, kind == "grows", open)
		args := []string{"each"}
		if kind == "grows" {
			args = append(args, "-grows")
		}
		if open {
			args = append(args, "-open")
		}
		args = append(args, dir, name)
		got, rerr := run(env, repoRoot, dump, args...)
		if rerr != nil {
			return rerr.Error()
		}
		if fails != "" {
			// Both find no function of the name, or both stop at the limit, after the same
			// routes and the same steps.
			if got.exit == 0 || !strings.Contains(string(got.stderr), fails) || string(got.stdout) != want {
				return fmt.Sprintf("the compiler: %s; dump: exit code %d, stderr %q: %s", fails, got.exit, got.stderr, firstDifference([]byte(want), got.stdout))
			}
			return ""
		}
		if got.exit != 0 || string(got.stdout) != want {
			return fmt.Sprintf("exit code %d, stderr %q: %s", got.exit, got.stderr, firstDifference([]byte(want), got.stdout))
		}
		return ""
	})
}

// cantOf reports whether the function of the package main in dir has cant in its signature.
func cantOf(t *testing.T, dir, name string) bool {
	t.Helper()
	for _, n := range cantFunctions(t, dir) {
		if n == name {
			return true
		}
	}
	return false
}

// eachText writes what "dump each [-grows] <dir> <name>" writes, from internal/routes: the program in dir
// (from the root of the repository) is loaded, and the function is the one of the package that was
// asked for when several have the name. When that cannot be done, it returns the part of the
// message that dump writes for it instead.
func eachText(dir, name string, grows, open bool) (string, string) {
	set := source.NewSet()
	var diags source.Diagnostics
	pkgs, err := build.Load(filepath.Join(repoRoot, dir), set, &diags)
	if err != nil {
		return "", err.Error()
	}
	if diags.Len() != 0 {
		return "", fmt.Sprintf("%d diagnostics", diags.Len())
	}
	g := build.CallGraph(pkgs)
	found := g.Find(name)
	if len(found) > 1 {
		var own []*routes.Node
		for _, n := range found {
			if n.Pkg == pkgs[len(pkgs)-1].Path {
				own = append(own, n)
			}
		}
		found = own
	}
	switch len(found) {
	case 0:
		return "", "the program has no function with that name"
	case 1:
	default:
		return "", "several packages have a function with that name"
	}
	var b strings.Builder
	write := func(what string, r *routes.Route) {
		b.WriteString(what + " ")
		for i, n := range r.Steps {
			if i > 0 {
				b.WriteString(" -> ")
			}
			b.WriteString(n.Pkg + "." + n.Name)
		}
		b.WriteString(" |")
		for i, c := range r.Calls {
			var edges []string
			for j := range c {
				edges = append(edges, eachPlaces(set, c[j:j+1])+" "+r.Kinds[i][j].String())
			}
			b.WriteString(" [" + strings.Join(edges, ",") + "]")
		}
		b.WriteString(" | " + r.Decl.Pkg + "." + r.Decl.Name + " : " + r.Tag + " | " + eachPlaces(set, r.Fails))
		if r.Callee != "" {
			b.WriteString(" | " + r.Callee)
		}
		b.WriteString("\n")
	}
	w := &routes.Walk{
		Limit:      10000,
		Route:      func(r *routes.Route) { write("route", r) },
		Recursion:  func(r *routes.Route) { write("recursion", r) },
		Unresolved: func(r *routes.Route) { write("unresolved", r) },
	}
	if open {
		w.Open = func(r *routes.Route) { write("open", r) }
	}
	var end routes.End
	if grows {
		end = g.WalkGrowsRoutes(found[0], w)
	} else {
		end = g.WalkRoutes(found[0], w)
	}
	b.WriteString("steps " + strconv.Itoa(w.Steps) + "\n")
	switch end {
	case routes.TooMany:
		return b.String(), "the function has more routes to a tag than the limit"
	case routes.TooLong:
		return b.String(), "the search for the routes of the function took more steps than the limit allows"
	}
	return b.String(), ""
}

// eachPlaces writes places as "file:line:col", the file by its name alone, joined by ",".
func eachPlaces(set *source.Set, ps []source.Pos) string {
	out := make([]string, len(ps))
	for i, p := range ps {
		at := set.Position(p)
		out[i] = filepath.Base(at.File) + ":" + strconv.Itoa(at.Line) + ":" + strconv.Itoa(at.Col)
	}
	return strings.Join(out, ",")
}
