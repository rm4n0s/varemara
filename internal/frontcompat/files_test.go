package frontcompat

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/testutil"
)

// TestFiles asks both loaders which files of std/runtime and std/os a build for each target takes, with each layer to
// the system that the target can have, and which of a directory that has every ending and names that are wrong.
// covers: VR-3286 VR-3287 VR-3288 VR-3289 VR-3290 VR-3291
func TestFiles(t *testing.T) {
	compiler := testutil.BuildCompiler(t)
	env := loadEnv(t, compiler)
	dump := buildDump(t, compiler, env)

	root, err := filepath.Abs(repoRoot)
	if err != nil {
		t.Fatal(err)
	}
	names := t.TempDir()
	for _, base := range []string{
		"a", "a_libc", "a_sys", "a_hosted", "a_freestanding", "b_linux", "b_android", "b_darwin", "b_ios", "c_amd64", "c_arm64",
		"d_libc_linux", "d_sys_linux_amd64", "d_hosted_ios_arm64", "d_libc_darwin", "e_test", "e_linux_test", "g_unix", "linux", "sys_linux", "g_linux_x", "g_windows", "d_libc_windows_amd64", "windows",
		"w_linux_libc", "w_amd64_linux", "w_arm64_hosted", "w_libc_sys", "w_ios_ios", "w_android_linux_arm64", "w_amd64_arm64",
	} {
		if err := os.WriteFile(filepath.Join(names, base+build.SourceExt), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	taken := map[string]bool{} // the lists of std/runtime that differ
	for _, target := range build.Targets() {
		first, err := build.ParseTarget(target)
		if err != nil {
			t.Fatal(err)
		}
		layers := []string{first.Layer}
		if first.Layer == build.LayerLibc {
			layers = append(layers, build.LayerSys)
		}
		for _, layer := range layers {
			for _, dir := range []string{filepath.Join(root, "std", "runtime"), filepath.Join(root, "std", "os"), names} {
				of := first
				of.Layer = layer
				files, wrong, err := of.Files(dir)
				if err != nil {
					t.Fatal(err)
				}
				if (dir == names) != (len(wrong) == 7) || len(files) == 0 {
					t.Errorf("%s: %d files and %d wrong names", dir, len(files), len(wrong))
				}
				want := strings.Join(append(files, wrong...), "\n") + "\n"
				out, err := run(env, repoRoot, dump, "files", target, layer, dir)
				if err != nil {
					t.Fatal(err)
				}
				if out.exit != 0 || string(out.stdout) != want {
					t.Errorf("%s with the layer %s takes of %s (exit code %d, %s)\n%swant\n%s", target, layer, dir, out.exit, out.stderr, out.stdout, want)
				}
				if filepath.Base(dir) == "runtime" {
					taken[want] = true
				}
			}
		}
	}
	if len(taken) < 4 {
		t.Errorf("%d lists of std/runtime: the layers and the systems have their own files", len(taken))
	}
}

// buildLineFiles are the files of the directory of TestBuildLines: a line that is right, by the words that it has, and
// lines that are wrong.
var buildLineFiles = map[string]string{
	"linux":      "//vare:build linux && !android\n\npackage p\n",
	"unix":       "// p\n\n//vare:build unix\npackage p\n",
	"arm":        "//vare:build (arm64 || riscv64) && wordsize64\n\npackage p\n",
	"tagged":     "//vare:build fast || (a.b && !slow)\n\npackage p\n",
	"hosted_sys": "//vare:build hosted && !test\n\npackage p\n",
	"free":       "/* a\n b */ //vare:build freestanding\n\npackage p\n",
	"comment":    "/*\n//vare:build never\n*/\npackage p\n",
	"other":      "//vare:builder never\n// vare:build never\npackage p\n",
	"wrong1":     "//vare:build linux &&\n\npackage p\n",
	"wrong2":     "//vare:build linux !unix\n\npackage p\n",
	"wrong3":     "//vare:build a\n//vare:build b\n\npackage p\n",
	"wrong4":     "//vare:build !(x || !x)\n\npackage p\n",
	"wrong5":     "//vare:build\n\npackage p\n",
	"wrong6":     "//vare:build (αx & y)\n\npackage p\n",
	"wrong7":     "//vare:build ((a) || !!b)\n\npackage p\n",
	"wrong8":     "//vare:build αx²\n\npackage p\n",
	"wrong9":     "//vare:build a,b\n\npackage p\n",
}

// TestBuildLines asks both loaders which files of a directory a build for each target takes by their lines //vare:build
// (SPEC §24.4), with tags and without, and then for the diagnostics of the directory as a package.
// covers: VR-2131 VR-2132 VR-2133 VR-2134 VR-3296 VR-3297
func TestBuildLines(t *testing.T) {
	compiler := testutil.BuildCompiler(t)
	env := loadEnv(t, compiler)
	dump := buildDump(t, compiler, env)

	dir := t.TempDir()
	for name, content := range buildLineFiles {
		if err := os.WriteFile(filepath.Join(dir, name+build.SourceExt), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	lists := map[string]bool{}
	for _, target := range build.Targets() {
		for _, tags := range []string{"", "fast", "a.b", "slow,a.b"} {
			of, err := build.ParseTarget(target)
			if err != nil {
				t.Fatal(err)
			}
			if of.Tags, err = build.ParseTags(tags); err != nil {
				t.Fatal(err)
			}
			files, wrong, err := of.Files(dir)
			if err != nil {
				t.Fatal(err)
			}
			if len(wrong) != 9 {
				t.Errorf("%d lines are wrong, want 9: %q", len(wrong), wrong)
			}
			want := strings.Join(append(files, wrong...), "\n") + "\n"
			out, err := run(env, repoRoot, dump, "files", "-tags", tags, target, of.Layer, dir)
			if err != nil {
				t.Fatal(err)
			}
			if out.exit != 0 || string(out.stdout) != want {
				t.Errorf("%s with the tags %q takes (exit code %d, %s)\n%swant\n%s", target, tags, out.exit, out.stderr, out.stdout, want)
			}
			lists[want] = true
		}
	}
	if len(lists) < 8 {
		t.Errorf("%d lists: the targets and the tags have their own files", len(lists))
	}

	want, err := run(env, repoRoot, compiler, "dev", "check", dir)
	if err != nil {
		t.Fatal(err)
	}
	got, err := run(env, repoRoot, dump, "check", "-load", dir)
	if err != nil {
		t.Fatal(err)
	}
	// The nine lines that are wrong, and the directive of other.vare, which is no line of a build and stands above nothing.
	if want.exit != 1 || got.exit != 1 || string(got.stderr) != string(want.stderr) || strings.Count(string(want.stderr), "\n") != 10 {
		t.Errorf("the diagnostics (exit code %d) are\n%swant (%d)\n%s", got.exit, got.stderr, want.exit, want.stderr)
	}

	for _, tags := range []string{"a,,b", "linux", "x-y"} {
		if _, err := build.ParseTags(tags); err == nil {
			t.Errorf("-tags %s is taken", tags)
		}
		out, err := run(env, repoRoot, dump, "files", "-tags", tags, "linux/amd64", "libc", dir)
		if err != nil {
			t.Fatal(err)
		}
		if out.exit != 2 {
			t.Errorf("-tags %s: vare/load takes it (exit code %d)", tags, out.exit)
		}
	}
}
