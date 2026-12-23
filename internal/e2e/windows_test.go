package e2e

import (
	stderrors "errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"unsafe"

	"github.com/rm4n0s/varemara/internal/testutil"
)

const windowsTarget = "windows/amd64"

// windowsDir holds the programs that are for Windows alone.
const windowsDir = "../../testdata/e2e/windows/"

// lastWindowsProgram is the milestone of the last test programs that are built for
// Windows: the programs before a step of it ask for what is there.
// TODO(step 48.4): every program, in TestRun.
const lastWindowsProgram = 12

// forWindows reports whether the test program of the directory is run for Windows.
func forWindows(name string) bool {
	milestone, _, _ := strings.Cut(name, ".")
	n, err := strconv.Atoi(milestone)
	return err == nil && n <= lastWindowsProgram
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
		{"arguments", "0 \"a b\"\n1 \"c\\\"d\\\\\"\n2 \"Größe\"\n3 \"\"\nж 語\n", []string{"run", "-target", windowsTarget, windowsDir + "console", "--", "a b", `c"d\`, "Größe", ""}},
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
	{"internal/errno", ""}, {"time", ""}, {"sync", ""}, {"thread", ""}, {"path/filepath", ""},
	{"os", "Windows"}, {"os", "Root"}, {"os", "Symlink"}, {"os", "Read"}, {"os", "Remove"}, {"os", "Positions"}, {"os", "Chmod"}, {"os", "Mkdir"}, {"os", "Seek"}, {"os", "CmdArgs"},
}

// TestWindowsPackages runs the tests of packages of the library under Wine. The list of
// the tags that no test asks for is made on Linux: some tags are not for Windows.
// covers c: VR-3429 VR-3430 VR-3431 VR-3432 VR-3433
func TestWindowsPackages(t *testing.T) {
	v := windowsVariant(t)
	compiler := testutil.BuildCompiler(t)
	for _, p := range windowsPackages {
		t.Run(p.name+"/"+p.run, func(t *testing.T) {
			args := []string{"-k", "5", "3600", compiler, "test", "-no-ledger", "-target", windowsTarget}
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

// TestWindowsConsole runs a program in a console, which Wine makes of a terminal: its
// pages are those of UTF-8, whatever they were, and so the text arrives.
// covers c: VR-3434
func TestWindowsConsole(t *testing.T) {
	v := windowsVariant(t)
	compiler := testutil.BuildCompiler(t)
	program := filepath.Join(t.TempDir(), "console.exe")
	build := exec.Command(compiler, "build", "-target", windowsTarget, "-o", program, windowsDir+"console")
	build.Env = testutil.CompilerEnv(compiler)
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	terminal, other := openTerminal(t)
	cmd := exec.Command("timeout", "-k", "5", "100", "wine", program)
	cmd.Env = append(os.Environ(), v.Env...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = other, other, other
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	if err := other.Close(); err != nil {
		t.Error(err)
	}
	out, err := io.ReadAll(terminal) // it ends with EIO, when nobody has the other side open
	if err != nil && !stderrors.Is(err, syscall.EIO) {
		t.Error(err)
	}
	if err := cmd.Wait(); err != nil {
		t.Error(err)
	}
	for _, want := range []string{"ж 語", "the pages of the console: 65001 65001"} {
		if !strings.Contains(string(out), want) {
			t.Errorf("the console shows %q, which has no %q", out, want)
		}
	}
}

// openTerminal returns the two sides of a new terminal of Linux: the one that shows it, and the one of its programs.
func openTerminal(t *testing.T) (terminal, other *os.File) {
	t.Helper()
	terminal, err := os.OpenFile("/dev/ptmx", os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		t.Skipf("no terminal: %v", err)
	}
	t.Cleanup(func() {
		if err := terminal.Close(); err != nil {
			t.Error(err)
		}
	})
	var locked, number int32
	ask := func(what uintptr, at *int32) {
		if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, terminal.Fd(), what, uintptr(unsafe.Pointer(at))); e != 0 {
			t.Fatal(e)
		}
	}
	ask(syscall.TIOCSPTLCK, &locked)
	ask(syscall.TIOCGPTN, &number)
	if other, err = os.OpenFile("/dev/pts/"+strconv.Itoa(int(number)), os.O_RDWR|syscall.O_NOCTTY, 0); err != nil {
		t.Fatal(err)
	}
	return terminal, other
}
