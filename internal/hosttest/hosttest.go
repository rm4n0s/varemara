// Package hosttest says what the machine that runs the tests can do, for the
// tests of the packages that internal/testutil itself stands on, which cannot
// import that package. Each function skips the test with the reason when the
// machine lacks what it needs.
package hosttest

import (
	"os/exec"
	"runtime"
	"strings"
	"testing"
)

// assemblers are the names of GNU as for x86-64: the one of the system, and
// those of the cross tools of Linux and of Homebrew.
var assemblers = []string{"as", "x86_64-linux-gnu-as", "x86_64-elf-as"}

// GNUAs returns the path of a GNU as that assembles for x86-64 with the flag
// --64, and skips the test when there is none. The as of macOS is clang: it
// has other flags, and it chooses another of two encodings that mean the same,
// so nothing can be compared with it.
func GNUAs(t testing.TB) string {
	t.Helper()
	path, refused := findGNUAs(assemblers)
	if path == "" {
		reason := "none of " + strings.Join(assemblers, ", ") + " is installed"
		if len(refused) > 0 {
			reason = strings.Join(refused, ", ") + " is another assembler"
		}
		t.Skip("the test compares with GNU as for x86-64, which is not here: " + reason)
	}
	return path
}

// findGNUAs returns the path of the first of the names that is a GNU as for
// x86-64, or "" with the paths of the programs that are something else.
func findGNUAs(names []string) (string, []string) {
	var refused []string
	for _, name := range names {
		path, err := exec.LookPath(name)
		if err != nil {
			continue
		}
		// One for another processor does not know --64.
		out, err := exec.Command(path, "--64", "--version").Output()
		if err == nil && strings.Contains(string(out), "GNU assembler") {
			return path, nil
		}
		refused = append(refused, path)
	}
	return "", refused
}

// LinuxAMD64 skips the test on a machine that does not run programs for Linux
// on x86-64. The word what names the thing that the test would run or link.
func LinuxAMD64(t testing.TB, what string) {
	t.Helper()
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skipf("%s is for Linux on x86-64, and this machine is %s on %s", what, runtime.GOOS, runtime.GOARCH)
	}
}
