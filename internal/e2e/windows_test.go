package e2e

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/testutil"
)

const windowsTarget = "windows/amd64"

// windowsDir holds the programs that are for Windows alone.
const windowsDir = "../../testdata/e2e/windows/"

// lastWindowsProgram is the milestone of the last test programs that are built for
// Windows: the programs before a step of it ask for what is there.
// TODO(step 48.4): every program, in TestRun.
const lastWindowsProgram = 12

// windowsLater are programs of these milestones that ask for what a later step
// brings: path/filepath is built for Windows from step 48.3 on.
var windowsLater = []string{"11.27-config", "11.27-words"}

// forWindows reports whether the test program of the directory is run for Windows.
func forWindows(name string) bool {
	milestone, _, _ := strings.Cut(name, ".")
	n, err := strconv.Atoi(milestone)
	return err == nil && n <= lastWindowsProgram && !slices.Contains(windowsLater, name)
}

// windowsVariant returns the way to build for Windows, and skips the test without
// MinGW or without Wine.
func windowsVariant(t *testing.T) testutil.Variant {
	t.Helper()
	variants := testutil.CrossVariants(t, windowsTarget)
	if len(variants) == 0 {
		t.Skip("no C compiler for windows/amd64 is installed (x86_64-w64-mingw32-gcc), or there is no wine that runs")
	}
	return variants[0]
}

// TestWindows builds test programs for Windows and runs them under Wine (SPEC §23.5).
// covers c: VR-3422 VR-3423 VR-3424 VR-3425 VR-3426 VR-3428
func TestWindows(t *testing.T) {
	v := windowsVariant(t)
	entries, err := os.ReadDir(runDir)
	if err != nil {
		t.Fatal(err)
	}
	compiler := testutil.BuildCompiler(t)
	t.Run("programs", func(t *testing.T) {
		for _, entry := range entries {
			dir := filepath.Join(runDir, entry.Name())
			if !entry.IsDir() || !forWindows(entry.Name()) {
				continue
			}
			if why := testutil.SkippedOn(t, windowsTarget, dir); why != "" {
				t.Logf("%s is not for Windows: %s", entry.Name(), why)
				continue
			}
			t.Run(entry.Name(), func(t *testing.T) {
				t.Parallel()
				testutil.RunProgram(t, compiler, dir, []testutil.Variant{v}, false)
			})
		}
	})
	t.Run("hello", func(t *testing.T) {
		t.Parallel()
		testutil.RunProgram(t, compiler, filepath.Join(runDir, "3.4-hello"), []testutil.Variant{v}, false)
	})
	// The command run starts the program with wine itself. The programs of windowsDir ask for what only this layer has:
	// texts of 16 bits, the jump back, and assembly.
	const assembly = "14 1 2 3 0 77\n2 21 21 10000000\ntrue\n"
	for _, tt := range []struct {
		name, want string
		args       []string
	}{
		{"run", "hello\n", []string{"run", "-target", windowsTarget, filepath.Join(runDir, "3.4-hello")}},
		{"layer", "texts, blocks and jumps\n", []string{"run", "-target", windowsTarget, windowsDir + "layer"}},
		{"layer release", "texts, blocks and jumps\n", []string{"run", "-release", "-target", windowsTarget, windowsDir + "layer"}},
		{"layer strict", "texts, blocks and jumps\n", []string{"run", "-strict-c", "-target", windowsTarget, windowsDir + "layer"}},
		{"assembly", assembly, []string{"run", "-target", windowsTarget, windowsDir + "asm"}},
		{"assembly clang", assembly, []string{"run", "-cc", "clang", "-target", windowsTarget, windowsDir + "asm"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if slices.Contains(tt.args, "clang") {
				testutil.NeedCC(t, "clang")
			}
			cmd := exec.Command("timeout", append([]string{"-k", "5", "600", compiler}, tt.args...)...)
			cmd.Env = append(append(testutil.CompilerEnv(compiler), testutil.PrintFDVar), v.Env...)
			out, err := cmd.CombinedOutput()
			if err != nil || string(out) != tt.want {
				t.Errorf("%s: %v\n%swant\n%s", strings.Join(cmd.Args, " "), err, out, tt.want)
			}
		})
	}
}

// windowsPackages are packages of std whose tests run under Wine, those that have
// something of their own for Windows and those that stand on them. With run only the
// tests with that text in their name are run.
// TODO(step 48.4): the whole of os, whose other tests start processes.
var windowsPackages = []struct{ name, run string }{
	{"internal/errno", ""}, {"time", ""}, {"sync", ""}, {"thread", ""},
	{"os", "Windows"}, {"os", "Root"}, {"os", "Symlink"}, {"os", "Read"}, {"os", "Remove"}, {"os", "Positions"}, {"os", "Chmod"}, {"os", "Mkdir"}, {"os", "Seek"},
}

// TestWindowsPackages runs the tests of packages of the library under Wine. The list of
// the tags that no test asks for is made on Linux: some tags are not for Windows.
// covers c: VR-3429 VR-3430 VR-3431
func TestWindowsPackages(t *testing.T) {
	v := windowsVariant(t)
	compiler := testutil.BuildCompiler(t)
	for _, p := range windowsPackages {
		t.Run(p.name+"/"+p.run, func(t *testing.T) {
			args := []string{"-k", "5", "1500", compiler, "test", "-no-ledger", "-target", windowsTarget}
			if p.run != "" {
				args = append(args, "-run", p.run)
			}
			cmd := exec.Command("timeout", append(args, "../../std/"+p.name)...)
			cmd.Env = append(append(testutil.CompilerEnv(compiler), testutil.PrintFDVar), v.Env...)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Errorf("%v\n%s", err, out)
			}
		})
	}
}
