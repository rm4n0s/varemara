package e2e

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/testutil"
)

// arm64Dir holds the program and the package of TestArm64.
const arm64Dir = "../../testdata/e2e/arm64"

// TestArm64 builds a program and a package of tests for Linux on arm64 and starts
// them with the commands run and test, which find the emulator themselves (SPEC
// §23.5): the program asks the processor for its features, and uses an
// instruction that only some processors for arm64 have.
// covers c: VR-3304 VR-3306 VR-0393
func TestArm64(t *testing.T) {
	variants := testutil.CrossVariants(t)
	if len(variants) == 0 {
		t.Skip("no sysroot and no cross compiler for linux/arm64 is named, or there is no emulator")
	}
	compiler := testutil.BuildCompiler(t)
	keep := t.TempDir()
	for _, tt := range []struct {
		name string
		args []string
		want string
	}{
		{"run", []string{"run", "-keep", keep}, "neon true avx2 false\naes true pmull true sha2 true\nproduct 9 0\nsum 45\nO_DIRECTORY 16384 1 arguments\n"},
		{"run -cpu", []string{"run", "-cpu", "aes,sha2,avx2"}, "neon true avx2 false\naes true pmull true sha2 true\nproduct 9 0\nsum 45\nO_DIRECTORY 16384 1 arguments\n"},
		{"test", []string{"test"}, "PASS\nok  \tarm64/sums\n"},
		{"test of the library", []string{"test"}, "PASS\nok  \tpath\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := arm64Dir
			switch tt.name {
			case "test":
				dir = filepath.Join(arm64Dir, "sums")
			case "test of the library":
				dir = "../../std/path"
			}
			cmd := exec.Command("timeout", append(append(append([]string{"-k", "5", "600", compiler}, tt.args...), variants[0].Flags...), dir)...)
			cmd.Env = append(testutil.CompilerEnv(compiler), testutil.PrintFDVar)
			out, err := cmd.CombinedOutput()
			if err != nil || string(out) != tt.want {
				t.Errorf("%s: %v\n%swant\n%s", strings.Join(cmd.Args, " "), err, out, tt.want)
			}
		})
	}
	// The instruction itself, and not the function that does the same.
	text, err := os.ReadFile(filepath.Join(keep, "program.c"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(text), "= VR_CLMul(") && !strings.Contains(string(text), "return VR_CLMul(") {
		t.Error("the C for arm64 has no pmull in the function that may use it")
	}
}
