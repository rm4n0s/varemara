package e2e

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"testing"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/testutil"
)

// TestIOSLibraries checks both archives even without a running simulator.
// The same C consumer as on the desktop calls the exports from two threads.
func TestIOSLibraries(t *testing.T) {
	if runtime.GOOS != "darwin" || runtime.GOARCH != "arm64" {
		t.Skip("iOS requires Xcode on an Apple silicon Mac")
	}
	for _, sdk := range []string{"iphoneos", "iphonesimulator"} {
		if out, err := testutil.Timed(t, 30, "xcrun", "--sdk", sdk, "--show-sdk-path").CombinedOutput(); err != nil {
			t.Skipf("Xcode needs %s: %v %s", sdk, err, out)
		}
	}
	compiler := testutil.BuildCompiler(t)
	fixture, err := filepath.Abs(filepath.Join(libDir, "34.5-tally"))
	if err != nil {
		t.Fatal(err)
	}
	read := func(t *testing.T, name string) []byte {
		t.Helper()
		text, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		return text
	}
	run := func(t *testing.T, dir, program string, args ...string) []byte {
		t.Helper()
		cmd := testutil.Timed(t, 300, program, args...)
		cmd.Dir = dir
		cmd.Env = append(testutil.CompilerEnv(compiler), "VAREMARA="+compiler)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%v: %v\n%s", cmd, err, out)
		}
		return out
	}
	check := func(t *testing.T, lib, platform, minOS string) {
		t.Helper()
		out := run(t, fixture, "xcrun", "otool", "-l", lib)
		mark := regexp.MustCompile(`cmd LC_BUILD_VERSION\s+cmdsize [0-9]+\s+platform (\w+)\s+minos ([0-9.]+)`).FindAllSubmatch(out, -1)
		if len(mark) != 1 || string(mark[0][1]) != platform || string(mark[0][2]) != minOS {
			t.Fatalf("%s: wrong platform or deployment version: %q", lib, mark)
		}
	}
	want := read(t, filepath.Join(fixture, "want.h"))
	for _, backend := range []string{build.BackendC, build.BackendNative} {
		for _, tc := range []struct{ target, platform string }{{build.TargetIOS, "2"}, {build.TargetSimulator, "7"}} {
			t.Run(backend+"/"+tc.target, func(t *testing.T) {
				t.Parallel()
				out := t.TempDir()
				library := filepath.Join(out, "libtally.a")
				run(t, fixture, compiler, "build", "-target", tc.target, "-backend", backend, "-lib", "static", "-min-os", "16.2", "-o", library, "./tally")
				if got := read(t, filepath.Join(out, "tally.h")); !bytes.Equal(got, want) {
					t.Fatalf("header: %s", got)
				}
				check(t, library, tc.platform, "16.2")
				if tc.target == build.TargetIOS {
					return
				}
				program := filepath.Join(out, "client")
				run(t, fixture, "xcrun", "--sdk", "iphonesimulator", "clang", "-target", "arm64-apple-ios16.2-simulator", "-std=c11", "-Wall", "-Wextra", "-Werror", "-I", out, "main.c", library, "-o", program)
				runner := testutil.Runner(t, tc.target)
				command := runner.Start(program)
				got := run(t, fixture, command.Path, command.Args[1:]...)
				if !bytes.Equal(got, read(t, filepath.Join(fixture, "want.txt"))) {
					t.Fatalf("two threads: %s", got)
				}
			})
		}
	}
	t.Run("xcframework", func(t *testing.T) {
		out := t.TempDir()
		script, err := filepath.Abs("../../scripts/xcframework.sh")
		if err != nil {
			t.Fatal(err)
		}
		run(t, out, script, filepath.Join(fixture, "tally"), "tally")
		for _, tc := range []struct{ slice, platform string }{{"ios-arm64", "2"}, {"ios-arm64-simulator", "7"}} {
			dir := filepath.Join(out, "tally.xcframework", tc.slice)
			// A distributed archive cannot refer dsymutil to temporary objects.
			symbols := run(t, fixture, "xcrun", "nm", "-ap", filepath.Join(dir, "libtally.a"))
			if bytes.Contains(symbols, []byte(" OSO ")) {
				t.Errorf("%s has references to the build directory", tc.slice)
			}
			check(t, filepath.Join(dir, "libtally.a"), tc.platform, "15.0")
			if got := read(t, filepath.Join(dir, "Headers", "tally.h")); !bytes.Equal(got, want) {
				t.Fatalf("framework header: %s", got)
			}
			if got := read(t, filepath.Join(dir, "Headers", "module.modulemap")); !bytes.Contains(got, []byte(`header "tally.h"`)) {
				t.Fatalf("module map: %s", got)
			}
		}
	})
}
