package main

import (
	"bytes"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/hosttest"
	"github.com/rm4n0s/varemara/internal/testutil"
)

// TestGenBench writes a small program of "dev gen-bench" and runs it with
// every backend that the machine has: it prints the same number.
func TestGenBench(t *testing.T) {
	t.Setenv("VAREMARA_PRINT_FD", "1")
	for _, funcs := range []string{"100", "237"} {
		dir := filepath.Join(t.TempDir(), "bench")
		var stdout, stderr bytes.Buffer
		if code := run([]string{"dev", "gen-bench", "-funcs", funcs, "-o", dir}, &stdout, &stderr); code != exitOK || stdout.Len()+stderr.Len() != 0 {
			t.Fatalf("exit code %d, output:\n%s%s", code, stdout.String(), stderr.String())
		}
		var backends []string
		if _, err := build.FindCC(""); err == nil {
			backends = append(backends, build.BackendC)
		}
		if testutil.NativeHost() {
			backends = append(backends, build.BackendNative)
		}
		if len(backends) == 0 {
			t.Skip("no C compiler is installed, and the native backend writes programs for linux/amd64")
		}
		if !hosttest.HasRuntime(t) {
			// Built here, and run where there is a runtime.
			buildInPlace(t, []string{"run", "-backend", build.BackendC, dir})
			continue
		}
		want := ""
		for _, backend := range backends {
			stdout.Reset()
			if code := run([]string{"run", "-backend", backend, dir}, &stdout, &stderr); code != exitOK {
				t.Fatalf("%s: exit code %d, stderr:\n%s", backend, code, stderr.String())
			}
			if want == "" {
				want = stdout.String()
			}
			if stdout.String() != want || !regexp.MustCompile(`^-?[0-9]{2,}\n$`).MatchString(want) {
				t.Errorf("%s functions, %s: prints %q, want the number %q", funcs, backend, stdout.String(), want)
			}
		}
	}
	hosttest.NeedRuntime(t) // the programs were built; without one nothing ran
}

// TestTimings has the stages of each build, in their order.
func TestTimings(t *testing.T) {
	free := t.TempDir()
	putFiles(t, free, map[string]string{"main.vare": freeProgram})
	tests := []struct {
		name   string
		args   []string
		stages []string
	}{
		{"freestanding", []string{"-target", build.TargetFreestanding, "-entry", "kmain"}, []string{"parse", "check", "routes", "lower", "generate", "link", "write", "total"}},
		{"c", []string{"-backend", "c"}, []string{"parse", "check", "routes", "lower", "write C", "lookup C", "compile C", "link", "units", "total"}},
		{"native", []string{"-backend", "native", "-no-cache"}, []string{"parse", "check", "routes", "lower", "generate", "link", "write", "total"}},
		{"native, not in the cache", []string{"-backend", "native"}, []string{"cache", "parse", "check", "routes", "lower", "generate", "link", "write", "total"}},
		{"native, in the cache", []string{"-backend", "native"}, []string{"cache", "total"}},
	}
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	if !testutil.NativeHost() || toldLinux() {
		openCC(t)
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			needCC(t, tt.args)
			if strings.HasPrefix(tt.name, "native") {
				builtNative(t)
			}
			var stdout, stderr bytes.Buffer
			args := append([]string{"build", "-timings", "-o", filepath.Join(t.TempDir(), "app")}, tt.args...)
			dir := buildData + "app"
			if tt.name == "freestanding" {
				dir = free
			}
			if code := run(append(args, dir), &stdout, &stderr); code != exitOK {
				t.Fatalf("exit code %d, stderr:\n%s", code, stderr.String())
			}
			lines := strings.Split(strings.TrimSuffix(stderr.String(), "\n"), "\n")
			if len(lines) != len(tt.stages) {
				t.Fatalf("%d lines, want %d:\n%s", len(lines), len(tt.stages), stderr.String())
			}
			for i, line := range lines {
				if tt.stages[i] == "units" {
					if !regexp.MustCompile(`^C units [1-9][0-9]* hits 0 misses [1-9][0-9]*$`).MatchString(line) {
						t.Errorf("unexpected job counts: %q", line)
					}
					continue
				}
				if !regexp.MustCompile(`^` + tt.stages[i] + ` +[0-9]+\.[0-9] ms$`).MatchString(line) {
					t.Errorf("line %d is %q, want the stage %s", i, line, tt.stages[i])
				}
			}
		})
	}
	_, err := dispatch([]string{"build", "-timings", "-o", filepath.Join(t.TempDir(), "app"), buildData + "app"}, ok.writer(), fails.writer())
	appErr, isApp := errors.FromError(err)
	if !isApp {
		t.Fatalf("expected *errors.Error, got %T: %v", err, err)
	}
	if !appErr.HasRoute("dispatch->cmdBuild->runBuild->Timings.Print.TimingsWriteFailed") {
		t.Errorf("unexpected failure path: %s", appErr.Route())
	}
}
