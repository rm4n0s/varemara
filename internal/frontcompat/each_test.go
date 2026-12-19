package frontcompat

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/routes"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/testutil"
)

// TestEachRouteOfPrograms is step 60.2's test of the two front ends: for every function of the
// programs that routesFunctions lists (those of testdata/functions.txt of vare/routes) whose
// signature has cant, and for the function all of internal/routes/testdata/each (two functions
// Save of two packages, a method behind an interface, a literal, a generic function and a tag of
// a function with no step), "dump each" writes, from EachRoute of vare/routes, the lines that
// EachRoute of internal/routes gives: the same routes by their functions, in the same order, with
// the same places of their calls and fails.
func TestEachRouteOfPrograms(t *testing.T) {
	compiler := testutil.BuildCompiler(t)
	env := loadEnv(t, compiler)
	dump := buildDump(t, compiler, env)
	var keys []string
	for _, key := range routesFunctions(t) {
		dir, name, _ := strings.Cut(strings.TrimPrefix(key, "../../../"), " ")
		if cantOf(t, dir, name) {
			keys = append(keys, dir+" "+name)
		}
	}
	keys = append(keys, "internal/routes/testdata/each all")
	if len(keys) < 40 {
		t.Fatalf("%d functions, want 40 or more", len(keys))
	}
	forEach(t, keys, func(key string) string {
		dir, name, _ := strings.Cut(key, " ")
		want, fails := eachText(dir, name)
		got, rerr := run(env, repoRoot, dump, "each", dir, name)
		if rerr != nil {
			return rerr.Error()
		}
		if fails != "" {
			// Both find no function of the name, or both stop at the limit.
			if got.exit == 0 || !strings.Contains(string(got.stderr), fails) {
				return fmt.Sprintf("the compiler: %s; dump: exit code %d, stderr %q", fails, got.exit, got.stderr)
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

// eachText writes what "dump each <dir> <name>" writes, from internal/routes: the program in dir
// (from the root of the repository) is loaded, and the function is the one of the package that was
// asked for when several have the name. When that cannot be done, it returns the part of the
// message that dump writes for it instead.
func eachText(dir, name string) (string, string) {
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
	end := g.EachRoute(found[0], 10000, func(r *routes.Route) {
		for i, n := range r.Steps {
			if i > 0 {
				b.WriteString(" -> ")
			}
			b.WriteString(n.Pkg + "." + n.Name)
		}
		b.WriteString(" |")
		for _, c := range r.Calls {
			b.WriteString(" [" + eachPlaces(set, c) + "]")
		}
		b.WriteString(" | " + r.Decl.Pkg + "." + r.Decl.Name + " : " + r.Tag + " | " + eachPlaces(set, r.Fails) + "\n")
	})
	switch end {
	case routes.TooMany:
		return "", "the function has more routes to a tag than the limit"
	case routes.TooLong:
		return "", "the search for the routes of the function took more steps than the limit allows"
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
