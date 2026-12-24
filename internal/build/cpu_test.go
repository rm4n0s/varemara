package build

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"

	"github.com/rm4n0s/varemara/internal/cpu"
	"github.com/rm4n0s/varemara/internal/hosttest"
)

// TestCPUFlags checks what a C compiler is told for -cpu.
func TestCPUFlags(t *testing.T) {
	tests := []struct {
		f    cpu.Features
		arch string
		want []string
	}{
		{0, "amd64", nil},
		{cpu.AVX2 | cpu.SSE41 | cpu.AES, "amd64", []string{"-msse4.1", "-mavx2", "-maes"}},
		{cpu.AES | cpu.SHA2, "arm64", []string{"-march=armv8-a+aes+sha2"}},
		{cpu.PMULL, "arm64", []string{"-march=armv8-a+aes"}},
		{cpu.AVX2, "riscv64", nil},
	}
	for _, tt := range tests {
		if got := cpuFlags(tt.f, tt.arch); !slices.Equal(got, tt.want) {
			t.Errorf("cpuFlags(%v, %s) = %q, want %q", tt.f, tt.arch, got, tt.want)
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
	system, err := systemFlags("", runtime.GOOS+"/"+runtime.GOARCH, "")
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
			object, err := compileCheck(cc, work, "", flags, f)
			if err != nil {
				t.Fatal(err)
			}
			src, program := filepath.Join(work, "main.c"), filepath.Join(work, "program")
			if err := os.WriteFile(src, []byte("int main(void) { return 7; }\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := RunCC(cc, flags, []string{src, object}, program); err != nil {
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

	_, err = compileCheck("cc", t.TempDir(), filepath.Join(t.TempDir(), "none"), nil, cpu.AVX2)
	wantError(t, err, TagCheckWriteFailed, "compileCheck.CheckWriteFailed")
}

// TestCPUKey checks that a program of the cache belongs to its -cpu.
func TestCPUKey(t *testing.T) {
	plain := entryName(Options{}, "app", "id")
	if entryName(Options{CPU: cpu.AVX2}, "app", "id") == plain {
		t.Error("the entry of a program built with -cpu is the one without")
	}
}
