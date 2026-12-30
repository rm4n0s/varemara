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
	variants := testutil.CrossVariants(t, "linux/arm64")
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
	found := false
	err := filepath.WalkDir(keep, func(name string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(name) != ".c" {
			return err
		}
		b, err := os.ReadFile(name)
		if err != nil {
			return err
		}
		found = found || strings.Contains(string(b), "= VR_CLMul(") || strings.Contains(string(b), "return VR_CLMul(")
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if !found {
		t.Error("the C for arm64 has no pmull in the function that may use it")
	}
}

// TestToolsARM64 builds the tools of SPEC §25 for Linux on arm64 with the native backend and
// starts three of them in the emulator in the directory of a module: they write what the ones for this
// machine write. Their own tests, and those of the others, run there with -arm64-only.
func TestToolsARM64(t *testing.T) {
	variants := testutil.NativeCrossVariants(t)
	if len(variants) == 0 || !testutil.Native() {
		t.Skip("the native backend does not build for both processors here")
	}
	compiler := testutil.BuildCompiler(t)
	module := t.TempDir()
	for name, text := range map[string]string{
		"vare.mod":  "module app\n",
		"main.vare": "// Package main counts.\npackage main\nimport \"fmt\"\n// Count returns n, or fails with TooBig.\nfunc Count(n int) int cant TooBig {\nif n>10 {\nfail TooBig(\"n is too big\")\n}\nreturn n\n}\nfunc main(){\nx:=3\nx=x\nn, err := Count(x)\nfmt.Println( n,err==nil )\n}\n",
	} {
		if err := os.WriteFile(filepath.Join(module, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	library, err := filepath.Abs(stdDir)
	if err != nil {
		t.Fatal(err)
	}
	runner := testutil.Runner(t, variants[0].Target)
	bin := t.TempDir()
	for _, tool := range []struct {
		name string
		args []string
		want string // a line of what it writes
	}{
		{"fmt", []string{"-d", "main.vare"}, "+\tfmt.Println(n, err == nil)"},
		{"doc", []string{"strconv.Atoi"}, "can't:"},
		{"vet", []string{"."}, "main.vare:13"},
		{"lsp", nil, ""}, {"play", nil, ""}, {"mod", nil, ""}, {"fuzz", nil, ""}, {"routes", nil, ""}, {"prof", nil, ""},
	} {
		t.Run(tool.name, func(t *testing.T) {
			var wrote [2]string
			for i, flags := range [][]string{{"-backend", "native"}, variants[0].Flags} {
				if tool.want == "" && i == 0 {
					continue
				}
				program := filepath.Join(bin, tool.name)
				args := append(append([]string{"build", "-no-debug", "-o", program}, flags...), filepath.Join(toolsDir, tool.name))
				build := exec.Command(compiler, args...)
				build.Env = testutil.CompilerEnv(compiler)
				if out, err := build.CombinedOutput(); err != nil {
					t.Fatalf("varemara %s: %v\n%s", strings.Join(args, " "), err, out)
				}
				if tool.want == "" {
					continue
				}
				words := append([]string{"-k", "5", "600"}, runner.Command[:i*len(runner.Command)]...)
				cmd := exec.Command("timeout", append(append(words, program), tool.args...)...)
				cmd.Dir = module
				cmd.Env = append(os.Environ(), "VAREMARA="+compiler, "VAREMARA_STD="+library)
				out, _ := cmd.CombinedOutput() // the exit code says that there was something to say
				wrote[i] = string(out)
			}
			if wrote[0] != wrote[1] || !strings.Contains(wrote[1], tool.want) {
				t.Errorf("for this machine:\n%s\nfor arm64:\n%s\nwant the same, with %q", wrote[0], wrote[1], tool.want)
			}
		})
	}
}
