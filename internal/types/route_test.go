package types

import (
	"sort"
	"strings"
	"testing"
)

// TestInitOutcomeAsRoute checks that init.Name, an outcome of a function
// init of the package, is a route of one step in every place where a route
// is expected (SPEC §6, §8.6), as the name of any function is: a variable
// declaration (local and of the package, one or several), a default value,
// an argument, a result, a field, an element, a key of a map and an
// argument of delete.
func TestInitOutcomeAsRoute(t *testing.T) {
	const prelude = `package p

func init() grows Started { grow Started(n: 1) }

func register() grows Registered { grow Registered(n: 2) }

type holder struct{ r route }

func take(r route) {}

func result() route { return init.Started }

func results() (int, route) { return 1, init.Started }
`
	tests := []struct {
		name string
		src  string
		want []string // the routes that the source names, sorted
	}{
		{"variable of the package", "var r route = init.Started\n", []string{"init.Started"}},
		{"variables of the package", "var r, s route = register.Registered, init.Started\n", []string{"init.Started", "register.Registered"}},
		{"local variable", "func f() { var r route = init.Started; _ = r }\n", []string{"init.Started"}},
		{"local variables", "func f() { var r, s route = register.Registered, init.Started; _, _ = r, s }\n", []string{"init.Started", "register.Registered"}},
		{"default value", "func f(r route = init.Started) {}\n", []string{"init.Started"}},
		{"argument", "func f() { take(init.Started) }\n", []string{"init.Started"}},
		{"assignment", "func f() { var r route; r = init.Started; _ = r }\n", []string{"init.Started"}},
		{"field", "func f() { _ = holder{r: init.Started} }\n", []string{"init.Started"}},
		{"element", "func f() { _ = []route{init.Started} }\n", []string{"init.Started"}},
		{"key and value of a literal", "func f() { _ = map[route]route{init.Started: init.Started} }\n", []string{"init.Started", "init.Started"}},
		{"key of a map", "func f(m map[route]int) int { m[init.Started] = 1; return m[init.Started] }\n", []string{"init.Started", "init.Started"}},
		{"delete", "func f(m map[route]int) { delete(m, init.Started) }\n", []string{"init.Started"}},
		{"method of the error", "func f(err error) bool { return err.HasRoute(init.Started) }\n", []string{"init.Started"}},
		// A function literal of init is a step, as Outer.func1 is.
		{"literal of init", "func f() { var r route = init.func1; _ = r }\n", []string{"init.func1"}},
		{"outcome of a literal of init", "func f() { var r route = init.func1.Broken; _ = r }\n", []string{"init.func1.Broken"}},
		{"literal of a function", "func outer() {}\nfunc f() { var r route = outer.func1.Broken; _ = r }\n", []string{"outer.func1.Broken"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			res, diags := checkSource(t, prelude+tc.src)
			if len(diags) != 0 {
				t.Fatalf("diagnostics:\n%s", strings.Join(diags, "\n"))
			}
			// The routes of the prelude (the result of "result" and
			// "results") come first and are the same in every source.
			var got []string
			for _, r := range res.Info.Routes {
				got = append(got, r.Text())
			}
			sort.Strings(got)
			want := append([]string{"init.Started", "init.Started"}, tc.want...)
			sort.Strings(want)
			if strings.Join(got, " ") != strings.Join(want, " ") {
				t.Errorf("routes %v, want %v", got, want)
			}
		})
	}
}

// TestInitOutcomeOfThePackage checks what init.Name is not: no outcome of
// a function init of the package, a value that is no route, or a name that
// the package does not have.
func TestInitOutcomeOfThePackage(t *testing.T) {
	tests := []struct {
		name string
		src  string
	}{
		{"no such outcome", "func init() grows Started { grow Started(n: 1) }\nvar r route = init.Stopped\n"},
		{"no function init", "var r route = init.Started\n"},
		{"init alone", "func init() {}\nvar r route = init\n"},
		{"where no route is expected", "func init() grows Started { grow Started(n: 1) }\nvar n = init.Started\n"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, diags := checkSource(t, "package p\n\n"+tc.src)
			if len(diags) != 1 || !strings.HasSuffix(diags[0], ": undefined: init") {
				t.Errorf("diagnostics %q, want one \"undefined: init\"", diags)
			}
		})
	}
}
