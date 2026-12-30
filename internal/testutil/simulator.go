package testutil

import (
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/build"
)

// IOSVariants builds device executables without installing them. A missing
// simulator leaves both builds available, with an explicit execution skip.
// Pass a target to check just its SDK and avoid booting an unused simulator.
func IOSVariants(t testing.TB, targets ...string) []Variant {
	t.Helper()
	if runtime.GOOS != "darwin" || runtime.GOARCH != "arm64" {
		t.Log("iOS requires Xcode on an Apple silicon Mac")
		return nil
	}
	var list []Variant
	for _, item := range []struct{ name, target, sdk string }{
		{"ios-device", build.TargetIOS, "iphoneos"},
		{"ios-simulator", build.TargetSimulator, "iphonesimulator"},
	} {
		if len(targets) > 0 && !slices.Contains(targets, item.target) {
			continue
		}
		if out, err := Timed(t, 30, "xcrun", "--sdk", item.sdk, "--show-sdk-path").CombinedOutput(); err != nil {
			t.Logf("Xcode needs the %s SDK: %v %s", item.sdk, err, out)
			continue
		}
		v := Variant{Name: item.name, Target: item.target, Flags: []string{"-target", item.target, "-backend", "c"}, BuildOnly: true}
		if item.target == build.TargetSimulator {
			runner, err := (&build.Options{Target: item.target, Context: t.Context()}).FindRunner("", exec.LookPath)
			if err != nil {
				t.Log(err)
			} else {
				v.runner = &runner
				v.BuildOnly = false
			}
		}
		list = append(list, v)
	}
	return list
}

// Check the version and platform of the same load command.
var iosVersion = regexp.MustCompile(`cmd LC_BUILD_VERSION\s+cmdsize [0-9]+\s+platform (\w+)\s+minos ([0-9.]+)`)

func checkIOS(t testing.TB, program, target string) {
	t.Helper()
	out, err := Timed(t, 30, "xcrun", "otool", "-l", program).CombinedOutput()
	if err != nil {
		t.Fatalf("otool: %v %s", err, out)
	}
	want := "2"
	if target == build.TargetSimulator {
		want = "7"
	}
	if m := iosVersion.FindStringSubmatch(string(out)); len(m) != 3 || m[1] != want || m[2] != "15.0" {
		t.Fatalf("%s: expected Mach-O platform %s and minimum 15.0, got %v", target, want, m)
	}
}

var execImport = regexp.MustCompile(`(?m)^\s*(?:import\s+)?(?:\w+\s+)?"os/exec"`)

func importsExec(t testing.TB, dir string) bool {
	files, err := filepath.Glob(filepath.Join(dir, "*.vare"))
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range files {
		if !strings.HasSuffix(file, build.TestSuffix) && execImport.Match(readOptional(t, file)) {
			return true
		}
	}
	return false
}
