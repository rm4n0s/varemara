package build

import (
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

// TestApplicationHost exercises the same C interface with a linked
// archive and with entry points resolved only after dlopen.
//
// covers native: VR-3548
// covers c: VR-3548
func TestApplicationHost(t *testing.T) {
	needCC(t)
	cc, err := FindCC("")
	if err != nil {
		t.Fatal(err)
	}
	for _, backend := range hostBackends(t) {
		for _, kind := range []string{LibStatic, LibShared} {
			t.Run(backend+"/"+kind, func(t *testing.T) {
				t.Parallel()
				needRun(t, backend)
				dir := t.TempDir()
				lib := filepath.Join(dir, LibraryOutput(kind, "applib", runtime.GOOS+"/"+runtime.GOARCH))
				res, err := Build(Options{Dir: "../../examples/applib", Output: lib, Lib: kind, Backend: backend})
				if err != nil {
					t.Fatal(err)
				}
				if res.Diags.Len() != 0 {
					t.Fatal(diagnostics(t, res.Set, res.Diags))
				}
				exe := filepath.Join(dir, "host")
				args := []string{"-k", "2", "40", cc, "-std=c11", "-Wall", "-Wextra", "-Werror", "-I", dir, "-o", exe, "../../testdata/e2e/76.3-host/main.c", "-pthread"}
				run := []string{"-k", "2", "20", exe}
				if kind == LibStatic {
					args = append(args, lib, "-lm")
				} else {
					args = append(args, "-DLOADED", "-ldl")
					run = append(run, lib)
				}
				if out, err := exec.Command("timeout", args...).CombinedOutput(); err != nil {
					t.Fatalf("compile host: %v\n%s", err, out)
				}
				const want = "50 cycles, owner and worker bytes match, drained, stale events rejected\n"
				if out, err := exec.Command("timeout", run...).CombinedOutput(); err != nil || string(out) != want {
					t.Fatalf("run host: %v\n%s", err, out)
				}
			})
		}
	}
}
