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
		"d_libc_linux", "d_sys_linux_amd64", "d_hosted_ios_arm64", "d_libc_darwin", "e_test", "e_linux_test", "g_unix", "linux", "sys_linux", "g_linux_x", "g_windows",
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
