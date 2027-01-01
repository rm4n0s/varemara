package build

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/rm4n0s/varemara/internal/source"
)

// TestDynamicLibrary loads a newly built library by its absolute path.
// No entry from the fixture is linked into the executable.
//
// covers: VR-3529 VR-3530
func TestDynamicLibrary(t *testing.T) {
	needCC(t)
	cc, err := FindCC("")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	lib := filepath.Join(dir, LibraryOutput(LibShared, "probe", runtime.GOOS+"/"+runtime.GOARCH))
	mode := "-shared"
	if runtime.GOOS == "darwin" {
		mode = "-dynamiclib"
	}
	if out, err := exec.Command("timeout", "-k", "2", "40", cc, "-fPIC", mode, "-o", lib, "../../testdata/dynlib/library.c").CombinedOutput(); err != nil {
		t.Fatalf("building fixture: %v\n%s", err, out)
	}
	for _, fixture := range []struct{ dir, want string }{
		{"../../testdata/dynlib/load", "value 41, live blocks 0 double frees 0\n"},
		{"../../examples/dynlib", ""},
		{"../../testdata/run/74.3-callback", ""},
	} {
		want := fixture.want
		if want == "" {
			data, err := os.ReadFile(filepath.Join(fixture.dir, "want.txt"))
			if err != nil {
				t.Fatal(err)
			}
			want = string(data)
		}
		for _, backend := range hostBackends(t) {
			t.Run(filepath.Base(fixture.dir)+"/"+backend, func(t *testing.T) {
				t.Parallel()
				needRun(t, backend)
				bin := filepath.Join(t.TempDir(), "lookup")
				res, err := Build(Options{Dir: fixture.dir, Backend: backend, Output: bin})
				if err != nil {
					t.Fatal(err)
				}
				if res.Diags.Len() != 0 {
					t.Fatal(diagnostics(t, res.Set, res.Diags))
				}
				out, err := exec.Command("timeout", "-k", "2", "15", bin, lib).CombinedOutput()
				if err != nil || string(out) != want {
					t.Fatalf("loading fixture: %v\n%s", err, out)
				}
			})
		}
	}
}

// TestLoaderTargets checks the platform definitions independently of the
// availability of the desktop and mobile linkers.
func TestLoaderTargets(t *testing.T) {
	for _, target := range []string{"darwin/arm64", "darwin/amd64", windowsTarget, TargetIOS, TargetSimulator, "android/arm64", TargetWasi, TargetPage} {
		t.Run(target, func(t *testing.T) {
			set := source.NewSet()
			var diags source.Diagnostics
			cfg := Config{Target: target}
			if _, err := cfg.LoadTest("../../std/dynlib", set, &diags); err != nil {
				t.Fatal(err)
			}
			if diags.Len() != 0 {
				t.Fatal(diagnostics(t, set, &diags))
			}
		})
	}
}
