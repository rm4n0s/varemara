package e2e

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/testutil"
)

// wasmDir holds the program of TestWasm, and wasmStackDir the one of TestWasmStack.
const (
	wasmDir      = "../../testdata/e2e/wasm"
	wasmStackDir = "../../testdata/e2e/wasm-stack"
)

// wasmOf returns the compiler and the flags for a module, and skips the test on a
// machine that cannot build and run one.
func wasmOf(t *testing.T) (compiler string, flags []string) {
	t.Helper()
	variants := testutil.WasmVariants(t)
	if len(variants) == 0 {
		t.Skip("clang, wasm-ld or something that runs a module is not installed")
	}
	return testutil.BuildCompiler(t), variants[0].Flags
}

// TestWasm runs a program in what the machine has for modules (SPEC §23.5), with
// the command run: the arguments, the environment, the standard streams, the
// clocks, random bytes and files in the current directory; and what a module
// cannot have, with the tags that say so.
//
// covers c: VR-3374 VR-3375 VR-3376 VR-3377 VR-3379 VR-3380
func TestWasm(t *testing.T) {
	compiler, flags := wasmOf(t)
	dir, err := filepath.Abs(wasmDir)
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile(filepath.Join(wasmDir, "want.txt"))
	if err != nil {
		t.Fatal(err)
	}
	for _, more := range [][]string{nil, {"-release"}} {
		t.Run(strings.Join(append([]string{"run"}, more...), " "), func(t *testing.T) {
			args := append(append(append([]string{"-k", "5", "600", compiler, "run"}, flags...), more...), dir, "--", "x", "-y")
			cmd := exec.Command("timeout", args...)
			cmd.Dir = t.TempDir()
			cmd.Env = append(testutil.CompilerEnv(compiler), "WASM_TEST=set")
			cmd.Stdin = strings.NewReader("hi\n")
			var out, errOut strings.Builder
			cmd.Stdout, cmd.Stderr = &out, &errOut
			err := cmd.Run()
			if out.String() != string(want) {
				t.Errorf("the output is\n%s\nwant\n%s", out.String(), want)
			}
			if errOut.String() != "to the standard error output\n" {
				t.Errorf("the standard error output is %q", errOut.String())
			}
			if err == nil || cmd.ProcessState.ExitCode() != 7 {
				t.Errorf("the program ends with 7, and the command with %v", err)
			}
			left, err := os.ReadDir(cmd.Dir)
			if err != nil || len(left) != 0 {
				t.Errorf("the program removes what it made, and left %v, %v", left, err)
			}
		})
	}
}

// TestWasmStack: a function that calls itself without end stops the module, and the
// data below which the stack lies is as it was when it stops.
//
// covers c: VR-3372 VR-3378
func TestWasmStack(t *testing.T) {
	compiler, flags := wasmOf(t)
	for _, tt := range []struct{ arg, out, err string }{
		{"stack", "start 1 2 3\n", ""},
		{"lock", "start 1 2 3\n", "panic: all threads are asleep: a module of WebAssembly has one\nroute: main"},
	} {
		t.Run(tt.arg, func(t *testing.T) {
			args := append(append([]string{"-k", "5", "600", compiler, "run"}, flags...), wasmStackDir, "--", tt.arg)
			cmd := exec.Command("timeout", args...)
			cmd.Env = testutil.CompilerEnv(compiler)
			var out, errOut strings.Builder
			cmd.Stdout, cmd.Stderr = &out, &errOut
			if err := cmd.Run(); err == nil {
				t.Error("the program went on to its end")
			}
			if out.String() != tt.out || !strings.Contains(errOut.String(), tt.err) {
				t.Errorf("the output is %q and %q, want %q and %q", out.String(), errOut.String(), tt.out, tt.err)
			}
		})
	}
}
