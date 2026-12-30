package build

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/source"
)

// covers c: VR-3482 VR-3483
func TestCProjectSources(t *testing.T) {
	files := map[string]string{
		"vare.mod":         "module example.org/app\n",
		"app.vare":         "package main\nimport \"example.org/app/lib\"\nfunc main(){println(lib.Count)}\n",
		"lib/app.vare":     "package lib\nconst Count = 2\n",
		"app.c":            "int x;\n",
		"types.vare":       "package main\ntype Unused struct { N int }\n",
		"only_linux.vare":  "package main\n",
		"only_darwin.vare": "package main\n",
		"special.vare":     "//vare:build special\n\npackage main\n",
		"x_test.vare":      "package main\nimport \"testing\"\nfunc TestX(t *testing.T) {}\n",
		"outer_test.vare":  "package main_test\nimport \"testing\"\nfunc TestOuter(t *testing.T) {}\n",
	}
	for _, tc := range []struct {
		name  string
		tests bool
		tags  []string
		want  string
	}{
		{"app", false, nil, "foreign/main/app.c main/app.c main/lib/app.c main/only_darwin.c main/types.c"},
		{"test", true, []string{"special"}, "foreign/main/app.c main/app.c main/lib/app.c main/only_darwin.c main/outer_test.c main/special.c main/types.c main/x_test.c"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var first []string
			for i := 0; i < 2; i++ {
				dir := writeTree(t, files)
				config := Config{Target: "darwin/arm64", Tags: tc.tags}
				load := config.LoadProgram
				if tc.tests {
					load = config.LoadTest
				}
				set := source.NewSet()
				var diags source.Diagnostics
				pkgs, err := load(dir, set, &diags)
				if err != nil || diags.Len() != 0 {
					t.Fatalf("%v %s", err, diagnostics(t, set, &diags))
				}
				if i == 1 {
					slices.Reverse(pkgs)
				}
				units, err := CProjectSources(pkgs, set)
				if err != nil {
					t.Fatal(err)
				}
				var own, all []string
				n := 1 // app.c
				for _, p := range pkgs {
					if !p.testMain {
						n += len(p.Files)
					}
				}
				if len(units) != n {
					t.Errorf("%d units for %d files", len(units), n)
				}
				for _, u := range units {
					if strings.Contains(u.Source, dir) || strings.Contains(u.Path, dir) || (u.File == nil) != (u.Foreign != "") {
						t.Errorf("invalid identity %+v", u)
					}
					all = append(all, u.Source+"="+u.Path)
					if !strings.HasPrefix(u.Path, "std/") {
						own = append(own, u.Path)
					}
				}
				if got := strings.Join(own, " "); got != tc.want {
					t.Errorf("got %s, want %s", got, tc.want)
				}
				if i == 0 {
					first = all
				} else if !slices.Equal(first, all) {
					t.Error("changed after relocation and order reversal")
				}
			}
		})
	}
}

// covers c: VR-3483
func TestCProjectDependencies(t *testing.T) {
	for _, version := range []string{"v1.2.0", "local"} {
		w := newDepsWorld(t)
		if version == "local" {
			put(t, w.app, map[string]string{"vare.mod": "module example.org/app\nrequire example.org/a v1.0.0\nreplace example.org/b => ../b-local\n"})
			put(t, filepath.Join(w.app, "../b-local"), map[string]string{"vare.mod": "module example.org/b\n", "lower/b.vare": "package lower\nfunc Name() string {return \"local\"}\n"})
		}
		set := source.NewSet()
		var diags source.Diagnostics
		pkgs, err := (&Config{ModDir: w.mods}).Load(w.app, set, &diags)
		if err != nil || diags.Len() != 0 {
			t.Fatalf("%v %s", err, diagnostics(t, set, &diags))
		}
		units, err := CProjectSources(pkgs, set)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, u := range units {
			got = append(got, u.Path)
		}
		want := []string{"deps/example.org/a/v1.0.0/pkg/a.c", "deps/example.org/b/" + version + "/lower/b.c", "main/main.c"}
		if !slices.Equal(got, want) {
			t.Errorf("got %v, want %v", got, want)
		}
	}
}

func TestCProjectSourceErrors(t *testing.T) {
	for _, tc := range []struct {
		p   Package
		tag string
	}{
		{Package{Source: "outside", Module: "app"}, tagUnitOutsideModule},
		{Package{Source: "app", Module: "app", Files: []*ast.File{{}}}, tagMissingUnitSource},
	} {
		_, err := CProjectSources([]*Package{&tc.p}, source.NewSet())
		wantError(t, err, tc.tag, "CProjectSources."+tc.tag)
	}
}
