package profile_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/hosttest"
)

// TestChecksRemoved: SP-5, a build without the checks of the bounds is refused for a
// program with the profile, also when only its vare.mod asks for it, and for its tests.
//
// covers: VR-2018 VR-3228
func TestChecksRemoved(t *testing.T) {
	files := map[string]string{
		"main.vare":      "package main\n\nfunc main() { context.allocator = nil }\n",
		"main_test.vare": "package main\n\nimport \"testing\"\n\nfunc TestNothing(t *testing.T) {}\n",
	}
	for _, tt := range []struct {
		name, mod string
		opts      build.Options
		refused   bool
	}{
		{"the option", "module a\n", build.Options{Profile: "safety", NoBoundsCheck: true}, true},
		{"the line", "module a\nprofile safety\n", build.Options{NoBoundsCheck: true}, true},
		{"the tests", "module a\nprofile safety\n", build.Options{NoBoundsCheck: true, Test: true}, true},
		{"no profile", "module a\n", build.Options{NoBoundsCheck: true}, false},
		{"the checks stay", "module a\nprofile safety\n", build.Options{}, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			files["vare.mod"] = tt.mod
			opts := tt.opts
			opts.Dir, opts.CheckOnly = program(t, files), true
			res, err := build.Build(opts)
			if !tt.refused {
				if err != nil || res.Diags.Len() > 0 {
					t.Fatalf("got the error %v and %d diagnostics, want none", err, res.Diags.Len())
				}
				return
			}
			appErr, ok := errors.FromError(err)
			if !ok {
				t.Fatalf("expected *errors.Error, got %T", err)
			}
			if !appErr.HasRoute("Build.ChecksRemoved") {
				t.Errorf("unexpected failure path: %s", appErr.Route())
			}
			if appErr.Metadata["profile"] != "safety" {
				t.Errorf("the error names the profile %v, want safety", appErr.Metadata["profile"])
			}
		})
	}
}

// TestUnsafeOfAModule: SP-7 holds for a package of a module that the program needs,
// and the line of the program's vare.mod alone allows it.
//
// covers: VR-2020 VR-2426 VR-3220
func TestUnsafeOfAModule(t *testing.T) {
	const diagnostic = "reg.vare:3:8: profile safety (SP-7): example.org/lib/reg imports unsafe, and no line \"unsafe example.org/lib/reg\" of the program's vare.mod allows it"
	for _, tt := range []struct {
		name, app, lib, want string
	}{
		{"no line", "profile safety\n", "", diagnostic},
		{"the line of the program", "profile safety\nunsafe example.org/lib/reg\n", "", ""},
		{"one of several names", "profile safety\nunsafe app example.org/lib/reg\n", "", ""},
		{"the line of the module", "profile safety\n", "unsafe example.org/lib/reg\n", diagnostic},
		{"another package", "profile safety\nunsafe example.org/lib\n", "", diagnostic},
		{"no profile", "", "", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := program(t, map[string]string{
				"app/vare.mod":     "module app\nreplace example.org/lib => ../lib\nrequire example.org/lib v1.0.0\n" + tt.app,
				"app/main.vare":    "package main\n\nimport \"example.org/lib/reg\"\n\nfunc main() {\n\tcontext.allocator = nil\n\tprintln(reg.Size())\n}\n",
				"lib/vare.mod":     "module example.org/lib\n" + tt.lib,
				"lib/reg/reg.vare": "package reg\n\nimport \"unsafe\"\n\nfunc Size() int { return int(unsafe.Sizeof(uint32(0))) }\n",
			})
			if got := check(t, build.Options{Dir: filepath.Join(dir, "app")}); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

// TestHandlerNeeded: only a program with the profile, or without an operating system,
// has to have a panic handler of its own.
//
// covers: VR-2022 VR-2051 VR-2069
func TestHandlerNeeded(t *testing.T) {
	const none = "main.vare:3:6: profile safety (SP-9): the program has no panic handler: a function func(p *runtime.Panic) with //vare:panic in the package main"
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "main.vare"), []byte("package main\n\nfunc main() { context.allocator = nil }\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name string
		opts build.Options
		want string
	}{
		{"hosted", build.Options{}, ""},
		{"checked", build.Options{Checked: true}, ""},
		{"with the profile", build.Options{Profile: "safety"}, none},
		{"checked, with the profile", build.Options{Profile: "safety", Checked: true}, none},
	} {
		t.Run(tt.name, func(t *testing.T) {
			opts := tt.opts
			// The native validator accepts only Linux x86-64 programs.
			if opts.Checked && !hosttest.RunsLinuxAMD64() {
				opts.Backend = build.BackendC
			}
			opts.Dir = dir
			if got := check(t, opts); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

// TestLibraryPlaces: a place in the library that breaks a rule is printed for a program
// that reaches it, as std:<path>, and none for one that does not.
//
// covers: VR-2029 VR-3205 VR-3253 VR-3256
func TestLibraryPlaces(t *testing.T) {
	tests := []struct{ name, text, want string }{
		{"a function that breaks a rule", "import \"math\"\n\nfunc main() {\n\tcontext.allocator = nil\n\tprintln(math.Pow(2, 3))\n}\n",
			"std:math/pow.vare:50:6: profile safety (SP-2): recursion: math.Pow->math.pow->math.Pow\n"},
		{"another function of the package", "import \"math\"\n\nfunc main() {\n\tcontext.allocator = nil\n\tprintln(math.Sqrt(4))\n}\n", ""},
		{"a cycle that goes through the program", "import \"sort\"\n\nfunc main() {\n\tcontext.allocator = nil\n\tprintln(sort.Search(3, found))\n}\n\nfunc found(i int) bool { return sort.Search(i, found) > 0 }\n",
			"main.vare:10:6: profile safety (SP-2): recursion: found->sort.Search->found\n"},
		{"two values that hold their like", "type box struct{ in any }\n\nfunc main() {\n\tcontext.allocator = nil\n\tvar a, b any = box{1}, box{2}\n\tprintln(a == b)\n}\n",
			"std:runtime/iface.vare:119:6: profile safety (SP-2): recursion: runtime.ifaceEqual->runtime.callEqual->equal(main.box)->runtime.ifaceEqual\n"},
		{"two values in interfaces", "func main() {\n\tcontext.allocator = nil\n\tvar a, b any = 1, 2\n\tprintln(a == b)\n\tseen := map[any]int(nil)\n\tprintln(seen[a])\n}\n", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := program(t, map[string]string{"main.vare": "package main\n\n" + tt.text})
			res, err := build.Build(build.Options{Dir: dir, Profile: "safety", CheckOnly: true})
			if err != nil {
				t.Fatal(err)
			}
			res.Diags.Sort(res.Set)
			var b strings.Builder
			if err := res.Diags.Print(&b, res.Set); err != nil {
				t.Fatal(err)
			}
			if got := strings.ReplaceAll(b.String(), dir+"/", ""); got != tt.want {
				t.Errorf("\n%swant\n%s", got, tt.want)
			}
		})
	}
}
