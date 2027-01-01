package e2e

import (
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"
	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/hosttest"
	"github.com/rm4n0s/varemara/internal/testutil"
)

// TestTargetSmoke gives evidence.sh one result per hosted target. A missing
// runner still exercises the build, then skips execution. The kernel and the
// two WebAssembly targets have their own programs and evidence rows.
func TestTargetSmoke(t *testing.T) {
	compiler := testutil.BuildCompiler(t)
	dir := filepath.Join(runDir, "3.4-hello")
	want := testutil.ReadExpectation(t, dir)
	for _, target := range build.Targets() {
		switch target {
		case build.TargetFreestanding, build.TargetWasi, build.TargetPage:
			continue
		}
		t.Run(strings.ReplaceAll(target, "/", "-"), func(t *testing.T) {
			v := smokeVariant(t, compiler, dir, target)
			got := testutil.BuildAndRun(t, compiler, dir, v)
			for _, diff := range testutil.Compare(want, got) {
				t.Error(diff)
			}
		})
	}
}

func smokeVariant(t *testing.T, compiler, dir, target string) testutil.Variant {
	t.Helper()
	opts := build.Options{Target: target, Context: t.Context()}
	backend := "native"
	why := ""
	switch target {
	case build.TargetIOS, build.TargetSimulator:
		if variants := testutil.IOSVariants(t, target); len(variants) != 0 {
			return variants[0]
		}
		t.Skipf("%s requires Xcode with the corresponding SDK on Apple silicon", target)
	case "darwin/amd64":
		if runtime.GOOS != "darwin" {
			t.Skip("Intel Mac builds require Apple clang on macOS")
		}
		testutil.NeedCC(t, "clang")
		backend = "c"
		if runtime.GOARCH == "arm64" {
			why = hosttest.NoIntel(t)
		}
	case "android/amd64":
		if _, err := opts.CompilerPath(); err != nil {
			t.Skipf("cannot build %s without NDK Clang: %v", target, err)
		}
		backend = "c"
	}
	runner, err := opts.FindRunner("", exec.LookPath)
	if err != nil {
		appErr, ok := errors.FromError(err)
		if !ok || (appErr.Tag != build.TagNoRunner && appErr.Tag != build.TagNoDevice) {
			t.Fatal(err)
		}
		why = appErr.Message
	} else if target == "android/arm64" && slices.Contains(runner.Env, "VAREMARA_EMULATOR=android-translator") {
		// The translator runs only programs linked against bionic.
		if _, err := opts.CompilerPath(); err != nil {
			why = "the Android translator requires an NDK build"
		} else {
			backend = "c"
		}
	}
	var environment []string
	if why == "" && target == "windows/amd64" && runtime.GOOS != "windows" {
		environment, why = testutil.WineEnv(t)
	}
	flags := []string{"-target", target, "-backend", backend}
	if why != "" {
		testutil.BuildProgram(t, compiler, dir, flags...)
		t.Skipf("built %s with %s, execution unavailable: %s", target, backend, why)
	}
	return testutil.Variant{Target: target, Flags: flags, Native: backend == "native", Env: environment}
}
