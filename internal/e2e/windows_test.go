package e2e

import (
	"bytes"
	"debug/pe"
	stderrors "errors"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"

	"github.com/rm4n0s/varemara/internal/testutil"
)

const windowsTarget = "windows/amd64"

// windowsDir holds the programs that are for Windows alone.
const windowsDir = "../../testdata/e2e/windows/"

// TestWindowsOthers builds the Windows-only programs twice, even on a
// machine without MinGW or Wine. TestWindows runs them when it can.
func TestWindowsOthers(t *testing.T) {
	_, _, programs := otherPrograms(t)
	for _, name := range []string{"asm", "console", "layer"} {
		if programs["e2e/windows/"+name] == "" {
			t.Errorf("missing Windows program %s", name)
		}
	}
	compiler := testutil.BuildCompiler(t)
	for _, name := range slices.Sorted(maps.Keys(programs)) {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			build := func() []byte {
				return readFile(t, testutil.BuildProgram(t, compiler, programs[name], "-backend", "native", "-target", windowsTarget))
			}
			program := build()
			if !bytes.Equal(program, build()) {
				t.Error("two builds of the program give different files")
			}
			f, err := pe.NewFile(bytes.NewReader(program))
			if err != nil {
				t.Fatal(err)
			}
			header, ok := f.OptionalHeader.(*pe.OptionalHeader64)
			if f.Machine != pe.IMAGE_FILE_MACHINE_AMD64 || !ok || header.AddressOfEntryPoint == 0 {
				t.Error("expected a Windows x86-64 executable with an entry point")
			}
		})
	}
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

// TestWindows builds programs for Windows and runs them under Wine (SPEC §23.5); the
// programs of testdata/run are TestRun's.
// covers c: VR-3422 VR-3423 VR-3424 VR-3425 VR-3426 VR-3428
// covers native-windows: VR-3445 VR-3446 VR-3449 VR-3455
func TestWindows(t *testing.T) {
	v := windowsVariant(t)
	all := append([]testutil.Variant{v}, testutil.NativeWindows(v)...)
	compiler := testutil.BuildCompiler(t)
	t.Run("hello", func(t *testing.T) {
		t.Parallel()
		testutil.RunProgram(t, compiler, filepath.Join(runDir, "3.4-hello"), all, false)
	})
	// The command run starts the program with wine itself. The programs of windowsDir ask for what only this layer has:
	// texts of 16 bits, the jump back, and assembly.
	const arguments = "0 \"a b\"\n1 \"c\\\"d\\\\\"\n2 \"Größe\"\n3 \"\"\nж 語\n"
	const assembly = "14 1 2 3 0 77\n2 21 21 10000000\ntrue\n"
	for _, tt := range []struct {
		name, want string
		args       []string
	}{
		{"run", "hello\n", []string{"run", "-backend", "c", "-target", windowsTarget, filepath.Join(runDir, "3.4-hello")}},
		{"layer", "texts, blocks and jumps\n", []string{"run", "-backend", "c", "-target", windowsTarget, windowsDir + "layer"}},
		{"layer release", "texts, blocks and jumps\n", []string{"run", "-release", "-target", windowsTarget, windowsDir + "layer"}},
		{"run without a backend", "hello\n", []string{"run", "-target", windowsTarget, filepath.Join(runDir, "3.4-hello")}},
		{"layer natively", "texts, blocks and jumps\n", []string{"run", "-backend", "native", "-target", windowsTarget, windowsDir + "layer"}},
		{"assembly natively", assembly, []string{"run", "-backend", "native", "-target", windowsTarget, windowsDir + "asm"}},
		{"assembly natively, linked by clang", assembly, []string{"run", "-backend", "native", "-layer", "libc", "-cc", "clang", "-target", windowsTarget, windowsDir + "asm"}},
		{"layer strict", "texts, blocks and jumps\n", []string{"run", "-strict-c", "-target", windowsTarget, windowsDir + "layer"}},
		{"arguments", arguments, []string{"run", "-backend", "c", "-target", windowsTarget, windowsDir + "console", "--", "a b", `c"d\`, "Größe", ""}},
		{"arguments natively", arguments, []string{"run", "-backend", "native", "-target", windowsTarget, windowsDir + "console", "--", "a b", `c"d\`, "Größe", ""}},
		{"assembly", assembly, []string{"run", "-backend", "c", "-target", windowsTarget, windowsDir + "asm"}},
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

// windowsBackends are the backends that build for Windows.
var windowsBackends = []string{"c", "native"}

// TestWindowsPackages runs the tests of every package of the library under Wine, built
// through C and natively, but for what windowsSkipFile names. The list of the tags that no
// test asks for is made on Linux: some tags are not for Windows.
// covers c: VR-3429 VR-3430 VR-3431 VR-3432 VR-3433 VR-3435 VR-3436 VR-3437 VR-3438 VR-3442
func TestWindowsPackages(t *testing.T) {
	v := windowsVariant(t)
	compiler := testutil.BuildCompiler(t)
	packages, err := passingPackages(map[string]string{stdDir: ""})
	if err != nil {
		t.Fatal(err)
	}
	skips := readSkips(t, windowsSkipFile)
	t.Run("packages", func(t *testing.T) {
		for _, backend := range windowsBackends {
			for dir, name := range packages {
				t.Run(backend+"/"+name, func(t *testing.T) {
					t.Parallel()
					args := []string{"-k", "5", "3600", compiler, "test", "-no-ledger", "-backend", backend, "-target", windowsTarget}
					if skip, listed := skips[name]; listed && len(skip.tests) == 0 {
						t.Skip(skip.reasons[0])
					} else if listed {
						args = append(args, "-skip", strings.Join(skip.tests, ","))
					}
					cmd := exec.Command("timeout", append(args, dir)...)
					cmd.Env = append(append(testutil.CompilerEnv(compiler), testutil.PrintFDVar), v.Env...)
					cmd.Env = append(cmd.Env, "VAREMARA_TEST_UNDER_WINE=1")
					if out, err := cmd.CombinedOutput(); err != nil {
						t.Errorf("%v\n%s", err, out)
					}
				})
			}
		}
	})
}

// TestWindowsConsole runs a program in a console, which Wine makes of a terminal: its
// pages are those of UTF-8, whatever they were, and so the text arrives.
// covers c: VR-3434
func TestWindowsConsole(t *testing.T) {
	v := windowsVariant(t)
	compiler := testutil.BuildCompiler(t)
	for _, backend := range windowsBackends {
		t.Run(backend, func(t *testing.T) { runInConsole(t, compiler, backend, v) })
	}
}

// runInConsole builds the program console with the backend, and runs it in a terminal with the variables of v.
func runInConsole(t *testing.T, compiler, backend string, v testutil.Variant) {
	t.Helper()
	program := filepath.Join(t.TempDir(), "console.exe")
	build := exec.Command(compiler, "build", "-backend", backend, "-target", windowsTarget, "-o", program, windowsDir+"console")
	build.Env = testutil.CompilerEnv(compiler)
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	out := runInTerminal(t, v, program)
	for _, want := range []string{"ж 語", "the pages of the console: 65001 65001"} {
		if !strings.Contains(out, want) {
			t.Errorf("the console shows %q, which has no %q", out, want)
		}
	}
}

// runInTerminal runs the program under Wine in a console, which Wine makes of a new
// terminal, and returns what the terminal showed.
func runInTerminal(t *testing.T, v testutil.Variant, program string, args ...string) string {
	t.Helper()
	terminal, other := openTerminal(t)
	cmd := exec.Command("timeout", append([]string{"-k", "5", "600", "wine", program}, args...)...)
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
	return shownText(string(out))
}

// terminalCode is an order to a terminal: a number, or none, and a letter.
var terminalCode = regexp.MustCompile("\x1b\\[[?]?([0-9;]*)([A-Za-z])")

// shownText is the text that a terminal shows of what a console of Wine wrote to it. The
// console writes what is new since it last looked, on a busy machine each letter for itself,
// with orders between them; for a space it moves the cursor.
func shownText(out string) string {
	return terminalCode.ReplaceAllStringFunc(out, func(code string) string {
		parts := terminalCode.FindStringSubmatch(code)
		if parts[2] != "C" {
			return ""
		}
		n, err := strconv.Atoi(parts[1])
		if err != nil {
			n = 1 // without a number it moves by one
		}
		return strings.Repeat(" ", n)
	})
}

// TestShownText reads what Wine 11.23 wrote for a line at once, and letter by letter.
func TestShownText(t *testing.T) {
	const hide, show = "\x1b[?25l", "\x1b[?25h"
	for _, out := range []string{
		hide + "the page: 1252" + show + "\r\n",
		hide + "the page:" + "\x1b[K\x1b[1C" + show + hide + "1" + show + hide + "252" + show + "\r\n",
		"the page:\x1b[C1252\r\n",
	} {
		if got := shownText(out); got != "the page: 1252\r\n" {
			t.Errorf("%q shows %q", out, got)
		}
	}
}
