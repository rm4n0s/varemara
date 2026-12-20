package routes_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/routes"
)

// walkOpen writes what a walk with Open gives for the function: a line for
// each route and each open call, by their names.
func walkOpen(t *testing.T, g *routes.Graph, name string, grows bool, limit int) ([]string, routes.End) {
	t.Helper()
	var out []string
	names := func(r *routes.Route) string {
		var s []string
		for _, n := range r.Steps {
			s = append(s, n.Name)
		}
		return strings.Join(s, "->")
	}
	w := &routes.Walk{
		Limit:      limit,
		Route:      func(r *routes.Route) { out = append(out, names(r)+"."+r.Tag) },
		Open:       func(r *routes.Route) { out = append(out, names(r)+"->"+r.Callee+".*") },
		Recursion:  func(r *routes.Route) { out = append(out, "recursion "+names(r)) },
		Unresolved: func(r *routes.Route) { out = append(out, "unresolved "+names(r)+"->"+r.Callee) },
	}
	if grows {
		return out, g.WalkGrowsRoutes(find(t, g, name), w)
	}
	end := g.WalkRoutes(find(t, g, name), w)
	return out, end
}

// TestOpenCalls checks where a route ends (SPEC §28.9, step 63.6), for the
// functions of testdata/open.
func TestOpenCalls(t *testing.T) {
	g, _ := loadSet(t, "testdata/open")
	for _, c := range []struct {
		name  string
		grows bool
		want  []string
	}{
		{"fetch", false, []string{"fetch->Reader.Read.*"}},
		{"fetch", true, []string{"fetch->Reader.Read.*"}},
		{"fetchTwice", false, []string{"fetchTwice->Reader.Read.*"}},
		{"shutIt", false, []string{"shutIt->file.Latch.Stuck"}},
		{"shutIt", true, []string{"shutIt->file.Latch.Shut"}},
		{"seek", false, []string{"unresolved seek->Lost.Find"}},
		{"hear", false, nil},
		{"hear", true, []string{"hear->Quiet.Tell.*"}},
		{"pair", false, []string{"pair->applyTo->func(int) cant.*"}},
		{"rest", false, nil},
		{"nearby", false, []string{"nearby->nearby.func1.Near"}},
		{"filter.Read", false, []string{"filter.Read.Odd", "filter.Read->Reader.Read.*"}},
	} {
		got, end := walkOpen(t, g, c.name, c.grows, 100)
		if end != routes.Complete || fmt.Sprint(got) != fmt.Sprint(c.want) {
			t.Errorf("%s, outcomes %t: end %d\n%s\nwant\n%s", c.name, c.grows, end, strings.Join(got, "\n"), strings.Join(c.want, "\n"))
		}
	}
	for _, c := range []struct {
		name  string
		grows bool
		has   string
		no    string
	}{
		{"background", true, "background->background.func1.Began", ".*"},
		{"launch", true, "launch->func() cant.*", "func1"},
	} {
		got, _ := walkOpen(t, g, c.name, c.grows, 100)
		text := strings.Join(got, "\n")
		if !strings.Contains(text, c.has) || strings.Contains(text, c.no) {
			t.Errorf("%s, outcomes %t: want %q and no %q in\n%s", c.name, c.grows, c.has, c.no, text)
		}
	}
	// What Routes writes for cant -routes is as before: every order of the
	// wrappers.
	all, _ := g.Routes(find(t, g, "fetch"), 10000)
	if len(all) < 10 {
		t.Errorf("Routes gives %d routes of fetch, want the orders of the wrappers: %v", len(all), all)
	}
	// The limit counts open routes too.
	if got, end := walkOpen(t, g, "filter.Read", false, 1); end != routes.TooMany || len(got) != 1 {
		t.Errorf("limit 1: end %d, %v", end, got)
	}
}
