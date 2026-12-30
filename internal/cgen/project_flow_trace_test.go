package cgen_test

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/cgen"
	"github.com/rm4n0s/varemara/internal/hosttest"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/source"
)

func TestCProjectTraces(t *testing.T) {
	for _, name := range []string{"3.5-order", "7.1-panic-deferred", "10.2-branch"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := "../../testdata/run/" + name
			set := source.NewSet()
			var diags source.Diagnostics
			config := build.Config{Target: runtime.GOOS + "/" + runtime.GOARCH}
			pkgs, err := config.LoadProgram(dir, set, &diags)
			if err != nil || diags.Len() != 0 {
				t.Fatalf("load: %v, %d diagnostics", err, diags.Len())
			}
			units, err := build.CProjectSources(pkgs, set)
			if err != nil {
				t.Fatal(err)
			}
			var list []lower.Package
			for _, pkg := range pkgs {
				list = append(list, lower.Package{Path: pkg.Path, Result: pkg.Result, Assembled: pkg.Assembled()})
			}
			files := map[string]string{}
			for _, u := range units {
				if u.File != nil {
					files[u.File.Name] = u.Source
				}
			}
			positions := map[*lower.Global]source.Pos{}
			prog, err := lower.Lower(list, set, &diags, lower.Options{Debug: true, GlobalPositions: positions, Arch: runtime.GOARCH, Files: files})
			if err != nil || diags.Len() != 0 {
				t.Fatalf("lower: %v, %d diagnostics", err, diags.Len())
			}
			p, err := cgen.Plan(prog, units, positions, cgen.Options{Main: true, Set: set, SymbolPrefix: hostPrefix()})
			if err != nil {
				t.Fatal(err)
			}
			tmp := t.TempDir()
			src, exe := filepath.Join(tmp, "trace.c"), filepath.Join(tmp, "trace")
			if err := os.WriteFile(src, []byte(p.FlowTrace()), 0600); err != nil {
				t.Fatal(err)
			}
			read := func(file string) []byte {
				b, err := os.ReadFile(filepath.Join(dir, file))
				if err != nil {
					t.Fatal(err)
				}
				return b
			}
			want := read("want.txt")
			var stderr []byte
			status := 0
			if name == "7.1-panic-deferred" {
				stderr = read("want.stderr")
				status = 2
			}
			sources := []string{src}
			if prog.Thread != nil {
				threads := filepath.Join(tmp, "threads.c")
				if err := os.WriteFile(threads, []byte(cgen.Threads), 0600); err != nil {
					t.Fatal(err)
				}
				sources = append(sources, threads)
			}
			for _, cc := range needCCs(t) {
				for _, mode := range []string{"-O0", "-O2", "-fsanitize=address,undefined"} {
					args := append(cgen.Flags(false), mode, "-o", exe, "-lm", "-pthread")
					args = append(args, sources...)
					if out, err := hosttest.Timed(t, 60, cc, args...).CombinedOutput(); err != nil {
						t.Fatalf("%s %s: %v\n%s", cc, mode, err, out)
					}
					cmd := hosttest.Timed(t, 20, exe)
					cmd.Env = append(os.Environ(), "VAREMARA_PRINT_FD=1")
					var stdout, diagnostics bytes.Buffer
					cmd.Stdout, cmd.Stderr = &stdout, &diagnostics
					err := cmd.Run()
					if (err != nil) != (status != 0) || cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != status || !bytes.Equal(stdout.Bytes(), want) || !bytes.Equal(diagnostics.Bytes(), stderr) {
						t.Fatalf("%s %s: %v output %q, stderr %q", cc, mode, err, stdout.String(), diagnostics.String())
					}
				}
			}
		})
	}
}
