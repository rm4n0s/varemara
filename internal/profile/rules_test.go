package profile_test

import (
	"path/filepath"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/build"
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
// covers: VR-2020 VR-3220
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
