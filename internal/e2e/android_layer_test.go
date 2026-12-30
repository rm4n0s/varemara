package e2e

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/testutil"
)

// ndkClang returns the command of the clang of Android's NDK for the target. It
// skips the test without an NDK.
func ndkClang(t *testing.T, target string) []string {
	t.Helper()
	clang, err := (&build.Options{Target: target}).CompilerPath()
	if err != nil {
		t.Skip(err)
	}
	triple := map[string]string{"android/arm64": "aarch64", "android/amd64": "x86_64"}[target]
	return []string{clang, "--target=" + triple + "-linux-android" + strconv.Itoa(build.DefaultAndroidAPI)}
}

// TestAndroidLayer runs the tests of a few packages with Android's C library linked into
// them and Linux below: what the runtime does by a way of its own for that library (a new
// process with fork and a pipe, struct stat, struct sigaction, the error number) is tried
// without a device. It is no test of Android.
// covers c: VR-3466 VR-3467
func TestAndroidLayer(t *testing.T) {
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("a program for android/amd64 without its shared libraries runs on linux/amd64 alone")
	}
	cc := ndkClang(t, "android/amd64")
	script := filepath.Join(t.TempDir(), "static-clang")
	if err := os.WriteFile(script, []byte("#!/bin/sh\nexec '"+strings.Join(cc, "' '")+"' -static -Wno-unused-command-line-argument \"$@\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	compiler := testutil.BuildCompiler(t)
	for _, pkg := range []string{"os/exec", "os/signal", "thread"} {
		t.Run(pkg, func(t *testing.T) {
			t.Parallel()
			cmd := exec.Command("timeout", "-k", "5", "900", compiler, "test", "-target", "android/amd64", "-cc", script, "-exec", "env", filepath.Join("..", "..", "std", filepath.FromSlash(pkg)))
			cmd.Env = testutil.CompilerEnv(compiler)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Errorf("%v\n%s", err, out)
			}
		})
	}
}
