package build

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/cpu"
	"github.com/rm4n0s/varemara/internal/hosttest"
)

// TestCPUFlags checks what a C compiler is told for -cpu.
func TestCPUFlags(t *testing.T) {
	tests := []struct {
		f    cpu.Features
		arch string
		mac  bool
		want []string
	}{
		{0, "amd64", false, nil},
		{cpu.AVX2 | cpu.SSE41 | cpu.AES, "amd64", false, []string{"-msse4.1", "-mavx2", "-maes"}},
		{cpu.AVX2, "amd64", true, []string{"-mavx2"}},
		{cpu.AES | cpu.SHA2, "arm64", false, []string{"-march=armv8-a+aes+sha2"}},
		{cpu.AES | cpu.SHA2, "arm64", true, nil},
		{cpu.PMULL, "arm64", false, []string{"-march=armv8-a+aes"}},
		{cpu.AVX2, "riscv64", false, nil},
	}
	for _, tt := range tests {
		if got := cpuFlags(tt.f, tt.arch, tt.mac); !slices.Equal(got, tt.want) {
			t.Errorf("cpuFlags(%v, %s, %t) = %q, want %q", tt.f, tt.arch, tt.mac, got, tt.want)
		}
	}
}

// TestCPUCheck builds the check of the processor for features that no
// processor of this target has: the program ends before its function main.
// For those of this machine it goes on.
func TestCPUCheck(t *testing.T) {
	missing, want := cpu.PMULL|cpu.SHA2, "this program needs a processor with pmull, sha2\n"
	if runtime.GOARCH == "arm64" {
		missing, want = cpu.AVX2|cpu.SHA, "this program needs a processor with avx2, sha\n"
	}
	have, err := cpu.Host()
	if err != nil {
		t.Skip(err)
	}
	system, err := systemFlags(targetOf("", ""), "")
	if err != nil {
		t.Fatal(err)
	}
	for _, cc := range []string{"gcc", "clang"} {
		if why := hosttest.MissingCC(cc); why != "" {
			t.Log(why)
			continue
		}
		flags := append(CCFlags(cc, ModePlain), system...)
		run := func(f cpu.Features) (int, string) {
			t.Helper()
			work := t.TempDir()
			object, err := compileCheck(t.Context(), Compiler{Path: cc}, work, "", flags, f)
			if err != nil {
				t.Fatal(err)
			}
			src, program := filepath.Join(work, "main.c"), filepath.Join(work, "program")
			if err := os.WriteFile(src, []byte("int main(void) { return 7; }\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := RunCC(t.Context(), t.TempDir(), Compiler{Path: cc}, flags, []string{src, object}, program, work); err != nil {
				t.Fatal(err)
			}
			cmd := hosttest.Timed(t, 20, program)
			var stderr bytes.Buffer
			cmd.Stderr = &stderr
			_ = cmd.Run() // the exit code says it
			return cmd.ProcessState.ExitCode(), stderr.String()
		}
		if code, text := run(have | missing); code != 2 || text != want {
			t.Errorf("%s: the exit code %d and %q, want 2 and %q", cc, code, text, want)
		}
		if code, text := run(have); code != 7 || text != "" {
			t.Errorf("%s: the exit code %d and %q for the features of this machine (%v)", cc, code, text, have)
		}
	}

	_, err = compileCheck(t.Context(), Compiler{Path: "cc"}, t.TempDir(), filepath.Join(t.TempDir(), "none"), nil, cpu.AVX2)
	wantError(t, err, TagCheckWriteFailed, "compileCheck->writeText->WriteFile->Output.create.CheckWriteFailed")
}

// TestCPUFeaturesOfMac: what the file of C of a program for macOS on arm64 may use
// is the same with -cpu and without, and has the features that were asked.
func TestCPUFeaturesOfMac(t *testing.T) {
	if runtime.GOOS != "darwin" || runtime.GOARCH != "arm64" {
		t.Skipf("the test asks clang what an arm64 processor of Apple has, and this machine is %s/%s", runtime.GOOS, runtime.GOARCH)
	}
	dir := writeTree(t, map[string]string{"main.vare": "package main\n\nfunc main() {}\n"})
	macros := func(f cpu.Features) string {
		t.Helper()
		cc, commands := loggingCC(t, hosttest.OpenCC(t, "clang"))
		res, err := Build(Options{Dir: dir, Output: filepath.Join(t.TempDir(), "program"), CC: cc, Backend: BackendC, CPU: f})
		if err != nil || res.Diags.Len() > 0 {
			t.Fatalf("%v %v", res.Diags, err)
		}
		lines := commands()
		at := slices.IndexFunc(lines, func(l string) bool { return strings.Contains(l, "program.c") })
		if at < 0 {
			t.Fatalf("no command compiles program.c: %q", lines)
		}
		flags := []string{"-dM", "-E", "-x", "c", os.DevNull}
		for _, w := range strings.Fields(lines[at]) {
			if strings.HasPrefix(w, "-m") {
				flags = append(flags, w)
			}
		}
		out, err := exec.Command("clang", append([]string{"-arch", "arm64"}, flags...)...).Output()
		if err != nil {
			t.Fatal(err)
		}
		return string(out)
	}
	plain, with := macros(0), macros(cpu.AES|cpu.PMULL|cpu.SHA2)
	if plain != with {
		t.Error("the C compiler may use something else with -cpu than without")
	}
	for _, name := range []string{"__ARM_FEATURE_AES", "__ARM_FEATURE_SHA2", "__ARM_NEON"} {
		if !strings.Contains(with, "#define "+name+" 1\n") {
			t.Errorf("the C compiler does not say %s", name)
		}
	}
}

// TestCPUKey checks that a program of the cache belongs to its -cpu.
func TestCPUKey(t *testing.T) {
	plain := entryName(Options{}, "app", "id")
	if entryName(Options{CPU: cpu.AVX2}, "app", "id") == plain {
		t.Error("the entry of a program built with -cpu is the one without")
	}
}
