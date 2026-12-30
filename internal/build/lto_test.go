package build

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/cpu"
	"github.com/rm4n0s/varemara/internal/hosttest"
)

// covers c: VR-3499
func TestLTORejections(t *testing.T) {
	for _, tc := range []struct {
		name string
		opts Options
		tag  string
	}{
		{"plain", Options{}, tagLTOOptions},
		{"native", Options{Backend: BackendNative, Release: true}, tagLTOOptions},
		{"checked", Options{Release: true, Checked: true}, tagLTOOptions},
		{"strict", Options{Release: true, StrictC: true}, tagLTOOptions},
		{"sanitizer", Options{Release: true, Sanitize: true}, tagLTOOptions},
		{"threads", Options{Release: true, Threads: true}, tagLTOOptions},
		{"archive", Options{Release: true, Lib: LibStatic}, tagLTOOptions},
		{"stack", Options{Release: true, Stack: true}, tagLTOStack},
		{"limit", Options{Release: true, StackLimit: 1048576}, tagLTOStack},
		{"profile", Options{Release: true, Profile: "safety"}, tagLTOStack},
		{"flow", Options{Release: true, Flow: "report"}, tagLTOStack},
		{"freestanding", Options{Release: true, Target: TargetFreestanding}, tagLTOOptions},
	} {
		t.Run(tc.name, func(t *testing.T) {
			o := tc.opts
			o.LTO = true
			o.Output = filepath.Join(t.TempDir(), "app")
			_, err := Build(o)
			wantError(t, err, tc.tag, "Build->Options.checkLTO."+tc.tag)
		})
	}
	dir := writeTree(t, map[string]string{"vare.mod": "module example.org/p\n\nprofile safety\n", "main.vare": "package main\nfunc main(){}\n"})
	_, err := Build(Options{Dir: dir, Release: true, LTO: true, Output: filepath.Join(t.TempDir(), "app")})
	wantError(t, err, tagLTOStack, "Build."+tagLTOStack)
	for _, stage := range []string{"compile", "link", "empty"} {
		o := driveC(t, "../../testdata/cperf/tiny")
		o.Release, o.LTO = true, true
		t.Setenv("FAIL_STAGE", stage)
		inspectCC(t, &o, `case " $* " in
 *" -flto"*"-c "*)
    if [ "$FAIL_STAGE" = compile ]; then exit 6; fi ;;
 *" -flto"*)
    if [ "$FAIL_STAGE" = link ]; then exit 7; fi
    if [ "$FAIL_STAGE" = empty ]; then : >probe;exit 0;fi ;;
 esac`)
		_, err := Build(o)
		meta := wantError(t, err, tagLTOUnsupported, "Build->Options.probeLTO."+tagLTOUnsupported)
		if stage != "empty" && meta["stage"] != stage {
			t.Fatalf("expected %s, got %v", stage, meta)
		}
		for _, p := range []string{o.Output, o.Keep} {
			if _, err := os.Stat(p); !os.IsNotExist(err) {
				t.Fatalf("probe left %s: %v", p, err)
			}
		}
	}
}

func TestLTOUnits(t *testing.T) {
	dir := writeTree(t, map[string]string{"main.vare": cryptoMain})
	o := driveC(t, dir)
	o.Release = true
	o.Cache = t.TempDir()
	if runtime.GOARCH == "arm64" {
		o.CPU = cpu.AES
	}
	script, commands := loggingCC(t, o.CC)
	o.CC = script
	for round, enable := range []bool{false, true, true, false} {
		o.LTO = enable
		o.Timings = NewTimings()
		runDriver(t, o)
		runTreeProgram(t, o.Output, "")
		lines := commands()
		flag := ltoFlag(o.units.tree.target)
		if slices.Contains(strings.Fields(lines[len(lines)-1]), flag) != enable {
			t.Fatalf("wrong link flags %v", lines[len(lines)-1])
		}
		misses := o.Timings.units - o.Timings.hits
		if o.Timings.units == 0 || round < 2 && o.Timings.hits != 0 || round == 3 && misses != 0 {
			t.Fatalf("round %d: unexpected cache reuse, hits %d misses %d", round, o.Timings.hits, misses)
		}
		if round == 3 {
			continue
		}
		for _, u := range o.units.tree.units {
			eligible := u.Kind == "generated" && !u.Restricted
			n := slices.IndexFunc(lines, func(l string) bool { return strings.HasSuffix(l, " ./"+u.Path) })
			if n < 0 {
				if enable && eligible {
					t.Fatalf("cached plugin-dependent unit %s", u.Path)
				}
				continue
			}
			if slices.Contains(strings.Fields(lines[n]), flag) != (eligible && enable) {
				t.Fatalf("wrong eligibility %s", lines[n])
			}
		}
	}
	if memoryWorkers(12, 8192, 0, "", "3072", false) != 6 || memoryWorkers(12, 8192, 0, "", "3072", true) != 3 {
		t.Fatal("LTO memory estimate ignored")
	}
}

func TestLTOProgram(t *testing.T) {
	for _, enable := range []bool{false, true} {
		o := driveC(t, "../../testdata/cperf/calls")
		o.LTO, o.Release = enable, true
		runDriver(t, o)
		runTreeProgram(t, o.Output, "17544715296501992603\n")
	}
}

func TestLTOShared(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires a POSIX shared library caller")
	}
	for _, export := range []bool{false, true} {
		o := driveC(t, "../../testdata/standalone/lib")
		o.Release, o.LTO, o.Lib = true, true, LibShared
		dir := t.TempDir()
		include := dir
		o.Output = filepath.Join(dir, LibraryOutput(LibShared, "program", hostTarget()))
		if export {
			root := filepath.Join(t.TempDir(), "export")
			opts := o
			opts.Output, opts.units = root, nil
			res, err := Transpile(opts, false)
			if err != nil || res.Diags.Len() != 0 {
				t.Fatalf("export %v", err)
			}
			configureTree(t, root, dir)
			include = filepath.Join(root, "include")
		} else {
			runDriver(t, o)
		}
		file := write(t, dir, "caller.c", `#include "program.h"
#include <stdio.h>
int main(void){printf("%lld\n",(long long)add(40));return 0;}
`)
		app := filepath.Join(dir, "client")
		if b, err := hosttest.Timed(t, 20, o.CC, "-I", include, file, o.Output, "-Wl,-rpath,"+dir, "-o", app).CombinedOutput(); err != nil {
			t.Fatalf("export=%v %v %s", export, err, b)
		}
		runTreeProgram(t, app, "42\n")
	}
}
