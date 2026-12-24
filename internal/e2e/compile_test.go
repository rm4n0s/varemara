package e2e

import (
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"testing"

	"github.com/rm4n0s/varemara/internal/testutil"
)

// noLink is a C compiler that reads the C that it is given, with the flags and
// the warnings of the build, and links nothing: the program is an empty file.
func noLink(cc string) string {
	return `#!/bin/sh
out= last=
for a in "$@"; do
	case $last in -o) out=$a ;; esac
	last=$a
done
` + cc + ` -fsyntax-only -Wno-unused-command-line-argument "$@" || exit
[ -z "$out" ] || : > "$out"
`
}

// linuxC has the test programs whose own C is written for Linux: no C compiler of
// another system takes it.
var linuxC = map[string]string{
	"20.2-layout": "addr.c compares the addresses and the numbers of the sockets of Linux (TCP_KEEPIDLE, MSG_CMSG_CLOEXEC)",
}

// needLinuxC skips the test of the program in dir on a system that is not Linux
// when its own C is for Linux.
func needLinuxC(t *testing.T, dir string) {
	t.Helper()
	if why := linuxC[filepath.Base(dir)]; why != "" && runtime.GOOS != "linux" {
		t.Skipf("the C of this program is for Linux, and this system is %s: %s", runtime.GOOS, why)
	}
}

// TestCompiles: where no program of Varemara can be linked yet, as on a Mac
// before step 50.2, the C compiler of the machine still takes the C of every
// test program and of every example, with the warnings of the build as errors.
// Where a program can be linked, TestRun builds and runs them all.
func TestCompiles(t *testing.T) {
	if testutil.HasRuntime(t) {
		t.Skip("programs are linked and run on this system: TestRun builds all of these")
	}
	cc := filepath.Join(t.TempDir(), "cc")
	if err := os.WriteFile(cc, []byte(noLink(testutil.AnyCC(t))), 0o755); err != nil {
		t.Fatal(err)
	}
	dirs := map[string]string{}
	for root, prefix := range map[string]string{runDir: "", examplesDir: "examples/"} {
		mains, err := filepath.Glob(filepath.Join(root, "*", "*.vare"))
		if err != nil {
			t.Fatal(err)
		}
		if len(mains) == 0 {
			t.Fatalf("no program in %s", root)
		}
		for _, main := range mains {
			dir := filepath.Dir(main)
			if _, err := os.Stat(filepath.Join(dir, "run.sh")); err != nil {
				dirs[prefix+filepath.Base(dir)] = dir
			}
		}
	}
	compiler := testutil.BuildCompiler(t)
	for _, name := range slices.Sorted(maps.Keys(dirs)) {
		t.Run(name, func(t *testing.T) {
			needLinuxC(t, dirs[name])
			t.Parallel()
			args := []string{"-k", "5", "300", compiler, "build", "-no-cache", "-no-debug", "-backend", "c", "-cc", cc, "-o", filepath.Join(t.TempDir(), "program")}
			args = append(append(args, testutil.ReadFlags(t, dirs[name])...), dirs[name])
			if out, err := exec.Command("timeout", args...).CombinedOutput(); err != nil {
				t.Errorf("build: %v\n%.3000s", err, out)
			}
		})
	}
}
