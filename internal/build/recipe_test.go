package build

import (
	"encoding/json"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/cpu"
	"github.com/rm4n0s/varemara/internal/hosttest"
)

func cmakeTool(t *testing.T) string {
	t.Helper()
	cmake, err := exec.LookPath("cmake")
	if err != nil {
		t.Skip("install CMake 3.20 or newer to build standalone exports")
	}
	return cmake
}

func configureTree(t *testing.T, root, build string) {
	t.Helper()
	tool := cmakeTool(t)
	for _, args := range [][]string{{"-S", root, "-B", build}, {"--build", build, "--parallel", "4"}} {
		cmd := hosttest.Timed(t, 110, tool, args...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("cmake %v: %v\n%s", args, err, out[max(0, len(out)-3000):])
		}
	}
}

// covers c: VR-3492
func TestCRecipeBuild(t *testing.T) {
	for _, kind := range []string{"", LibStatic, LibShared} {
		t.Run("lib"+kind, func(t *testing.T) {
			t.Parallel()
			cmakeTool(t)
			dir := treeInputs(t)
			if kind != "" {
				dir = writeTree(t, map[string]string{"vare.mod": "module example.org/lib\n", "main.vare": `package main

var offset int64

func init() { offset = 2 }

//vare:export add
func Add(n int64) int64 { return n + offset }
`})
			}
			opts := Options{Dir: dir, Lib: kind, Release: kind == LibShared}
			tree := gatherTree(t, opts)
			if err := tree.recipe(opts); err != nil {
				t.Fatal(err)
			}
			var index sourceIndex
			if err := json.Unmarshal([]byte(tree.files["sources.json"]), &index); err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(index.Files, slices.Sorted(maps.Keys(tree.files))) || len(index.Units) != len(tree.units) {
				t.Error("wrong inventory")
			}
			root := filepath.Join(t.TempDir(), "editable project")
			put(t, root, tree.files)
			build := filepath.Join(t.TempDir(), "initial build")
			configureTree(t, root, build)
			if kind == "" {
				runTreeProgram(t, filepath.Join(build, "program"), "embedded-value 42\n")
				moved := filepath.Join(t.TempDir(), "after move")
				if err := os.Rename(root, moved); err != nil {
					t.Fatal(err)
				}
				next := filepath.Join(t.TempDir(), "clean build")
				configureTree(t, moved, next)
				runTreeProgram(t, filepath.Join(next, "program"), "embedded-value 42\n")
				return
			}
			caller := write(t, root, "caller.c", `#include <stdio.h>
#include "include/program.h"
int main(void) {
    printf("%lld\n", (long long)add(40));
    return 0;
}
`)
			cc, err := FindCC("")
			if err != nil {
				t.Fatal(err)
			}
			app := filepath.Join(build, "caller")
			args := []string{caller, filepath.Join(build, LibraryOutput(kind, "program", hostTarget())), "-lm", "-pthread", "-o", app}
			if kind == LibShared {
				args = append(args, "-Wl,-rpath,"+build)
			}
			if out, err := hosttest.Timed(t, 30, cc, args...).CombinedOutput(); err != nil {
				t.Fatalf("caller: %v\n%s", err, out)
			}
			runTreeProgram(t, app, "42\n")
		})
	}
}

// covers c: VR-3498
func TestCRecipePolicy(t *testing.T) {
	tree := &cTree{target: targetOf("linux/amd64", "")}
	for _, tc := range []struct {
		from, kind   string
		want, absent []string
	}{
		{"std/crypto/aes/a.vare", "generated", []string{"-O1", "-fno-tree-vectorize", "-fno-tree-slp-vectorize", "-fno-lto", "-mavx2"}, []string{"-O2", "-flto"}},
		{"", "baseline", []string{"-fno-lto", "-O2"}, []string{"-mavx2"}},
		{"main/main.vare", "generated", []string{"-fwrapv", "-O2", "-mavx2", "-ffp-contract=off", "-pthread", "-fno-strict-aliasing"}, []string{"-O1"}},
	} {
		flags, optional := tree.policy(Options{Release: true, CPU: cpu.AVX2}, cUnit{Kind: tc.kind, Source: tc.from})
		for _, f := range append(tc.want, tc.absent...) {
			if slices.Contains(flags, f) != slices.Contains(tc.want, f) {
				t.Errorf("%s unexpected %s in %v", tc.from, f, flags)
			}
		}
		for _, flag := range []string{noCRCLoops, noAggressiveLoops, noFiniteLoops} {
			if !slices.Contains(optional, flag) {
				t.Errorf("missing optional loop flag %s", flag)
			}
		}
	}
	wantError(t, tree.index(make(chan int)), tagProjectIndex, "cTree.index."+tagProjectIndex)
}

func TestCRecipeRequirements(t *testing.T) {
	tool := cmakeTool(t)
	for _, tc := range []struct {
		want                string
		headers, link, args []string
	}{
		{"missing-varemara-header.h", []string{"missing-varemara-header.h"}, nil, nil},
		{"missing_varemara_lib", nil, []string{"-lmissing_varemara_lib"}, nil},
		{"Missing Apple SDK", nil, nil, []string{"-DCMAKE_OSX_SYSROOT=/missing-test-sdk"}},
	} {
		if len(tc.args) > 0 && runtime.GOOS != "darwin" {
			continue
		}
		tree := &cTree{target: targetOf("", "")}
		recipe := tree.cmake(sourceIndex{Target: hostTarget(), Headers: tc.headers, Link: tc.link})
		dir := writeTree(t, map[string]string{"CMakeLists.txt": recipe})
		args := append([]string{"-S", dir, "-B", t.TempDir()}, tc.args...)
		out, err := hosttest.Timed(t, 45, tool, args...).CombinedOutput()
		if err == nil || !strings.Contains(string(out), tc.want) {
			t.Fatalf("expected %q: %v\n%s", tc.want, err, out)
		}
	}
}

func TestCRecipeGolden(t *testing.T) {
	tree := &cTree{target: targetOf("linux/amd64", ""), units: []cUnit{{Kind: "generated", Path: "main/hello.c", Source: "hello.vare"}}}
	if err := tree.add("main/hello.c", "int main(void) { return 0; }\n"); err != nil {
		t.Fatal(err)
	}
	if err := tree.recipe(Options{}); err != nil {
		t.Fatal(err)
	}
	for n, got := range tree.files {
		want, err := os.ReadFile(filepath.Join("testdata/recipe", n))
		if err != nil || string(want) != got {
			t.Errorf("%s: %v\n%s", n, err, got)
		}
	}
}
