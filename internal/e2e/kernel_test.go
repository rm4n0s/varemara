package e2e

import (
	"bytes"
	"debug/elf"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/rm4n0s/varemara/internal/testutil"
)

// TestKernel builds the example examples/kernel with its scripts, natively and
// through C, and starts it in the emulator: what it writes to its serial port
// is in its want.txt, the same for each.
func TestKernel(t *testing.T) {
	if _, err := exec.LookPath("qemu-system-x86_64"); err != nil {
		t.Skip("qemu-system-x86_64 is not installed")
	}
	dir := filepath.Join(examplesDir, "kernel")
	compiler := testutil.BuildCompiler(t)
	for _, tt := range []struct {
		name, script, cc string
		flags            []string
	}{
		{"native", "run.sh", "", nil},
		{"gcc", "run-c.sh", "gcc", nil},
		{"gcc, release", "run-c.sh", "gcc", []string{"-release"}},
		{"clang", "run-c.sh", "clang", nil},
		{"clang, release", "run-c.sh", "clang", []string{"-release"}},
		{"gcc, strict", "run-c.sh", "gcc", []string{"-strict-c"}},
		{"clang, strict", "run-c.sh", "clang", []string{"-strict-c"}},
		{"gcc, strict, release", "run-c.sh", "gcc", []string{"-strict-c", "-release"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if tt.cc != "" {
				testutil.NeedCC(t, tt.cc)
				if _, err := exec.LookPath("ld"); err != nil {
					t.Skip("ld is not installed")
				}
			}
			// The script works in a directory below this one, which is in
			// the command of the emulator: no process may be left with it.
			work := t.TempDir()
			cmd := exec.Command(filepath.Join(dir, tt.script), tt.flags...)
			cmd.Env = append(os.Environ(), "VAREMARA="+compiler, "TMPDIR="+work, "XDG_CACHE_HOME="+work, "CC="+tt.cc)
			var out, said bytes.Buffer
			cmd.Stdout, cmd.Stderr = &out, &said
			if err := cmd.Run(); err != nil {
				t.Fatalf("%v\n%s%s", err, &out, &said)
			}
			want, err := os.ReadFile(filepath.Join(dir, "want.txt"))
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(out.Bytes(), want) {
				t.Errorf("the kernel writes\n%swant\n%s", &out, want)
			}
			if left, err := exec.Command("pgrep", pgrepLines(), work).Output(); err == nil {
				t.Errorf("still running:\n%s", left)
			}
		})
	}
}

// kernelBase is the address that buildKernel puts the kernel at.
const kernelBase = 0x100000

// buildKernel builds the example examples/kernel with the native backend and the
// flags given, as its run.sh does, and returns the path of the executable.
func buildKernel(t *testing.T, compiler string, flags ...string) string {
	t.Helper()
	kernel := filepath.Join(t.TempDir(), "kernel.elf")
	args := append([]string{"-k", "5", "120", compiler, "build", "-no-cache", "-target", "freestanding/amd64", "-backend", "native",
		"-entry", "start32", "-base", fmt.Sprintf("%#x", kernelBase), "-o", kernel}, flags...)
	cmd := exec.Command("timeout", append(args, filepath.Join(examplesDir, "kernel"))...)
	cmd.Env = testutil.CompilerEnv(compiler)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("varemara build: %v\n%s", err, out)
	}
	return kernel
}

// TestKernelBuild builds the example examples/kernel natively twice, on any
// machine and without the emulator: the kernel is an executable for x86-64 that
// starts at the base that the build gives it or behind it, and the two are the
// same bytes. It is the one program that a machine that is not Linux on x86-64
// builds with the native backend.
func TestKernelBuild(t *testing.T) {
	compiler := testutil.BuildCompiler(t)
	var built [2][]byte
	for i := range built {
		data, err := os.ReadFile(buildKernel(t, compiler))
		if err != nil {
			t.Fatal(err)
		}
		built[i] = data
	}
	if !bytes.Equal(built[0], built[1]) {
		t.Error("two builds of the kernel give two executables")
	}
	f, err := elf.NewFile(bytes.NewReader(built[0]))
	if err != nil {
		t.Fatal(err)
	}
	if f.Type != elf.ET_EXEC || f.Machine != elf.EM_X86_64 || f.Entry < kernelBase {
		t.Errorf("the kernel is a file %v for %v that starts at %#x, want an executable for x86-64 from %#x on", f.Type, f.Machine, f.Entry, kernelBase)
	}
}

// TestKernelCover builds the kernel with -cover, natively and through gcc and
// clang (step 27.11, SPEC §22.3): what it writes before the line "--- cover <n>
// bytes ---" is its output without -cover, the n bytes behind it are its
// counters, and "varemara cover -raw" makes of them and of the executable a
// profile in which the start of kmain ran once, the same with each backend.
// covers: VR-1961 VR-1962
func TestKernelCover(t *testing.T) {
	if _, err := exec.LookPath("qemu-system-x86_64"); err != nil {
		t.Skip("qemu-system-x86_64 is not installed")
	}
	dir := filepath.Join(examplesDir, "kernel")
	compiler := testutil.BuildCompiler(t)
	want, err := os.ReadFile(filepath.Join(dir, "want.txt"))
	if err != nil {
		t.Fatal(err)
	}
	profiles := map[string]string{}
	for _, tt := range []struct{ name, script, cc string }{
		{"native", "run.sh", ""},
		{"gcc", "run-c.sh", "gcc"},
		{"clang", "run-c.sh", "clang"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if tt.cc != "" {
				testutil.NeedCC(t, tt.cc)
				if _, err := exec.LookPath("ld"); err != nil {
					t.Skip("ld is not installed")
				}
			}
			work := t.TempDir()
			elf := filepath.Join(work, "kernel.elf")
			cmd := exec.Command(filepath.Join(dir, tt.script), "-cover")
			cmd.Env = append(os.Environ(), "VAREMARA="+compiler, "TMPDIR="+work, "XDG_CACHE_HOME="+work, "CC="+tt.cc, "KERNEL_ELF="+elf)
			var out, said bytes.Buffer
			cmd.Stdout, cmd.Stderr = &out, &said
			if err := cmd.Run(); err != nil {
				t.Fatalf("%v\n%s%s", err, &out, &said)
			}
			before, rest, ok := bytes.Cut(out.Bytes(), []byte("--- cover "))
			if !ok {
				t.Fatalf("no line of the counters in\n%s", &out)
			}
			if !bytes.Equal(before, want) {
				t.Errorf("before the counters the kernel writes\n%swant\n%s", before, want)
			}
			head, counts, _ := bytes.Cut(rest, []byte("\n"))
			var n int
			if _, err := fmt.Sscanf(string(head), "%d bytes ---", &n); err != nil || n != len(counts) {
				t.Fatalf("the line %q announces other bytes than the %d that follow", head, len(counts))
			}
			raw := filepath.Join(work, "raw")
			if err := os.WriteFile(raw, counts, 0o644); err != nil {
				t.Fatal(err)
			}
			profile, err := exec.Command(compiler, "cover", "-raw", raw, elf).Output()
			if err != nil {
				t.Fatalf("cover -raw: %v", err)
			}
			if !bytes.HasPrefix(profile, []byte("mode: statement\n")) || !bytes.Contains(profile, []byte("\nkernel/kernel.vare:20.2,")) {
				t.Errorf("the profile is\n%s", profile)
			}
			profiles[tt.name] = string(profile)
			if left, err := exec.Command("pgrep", pgrepLines(), work).Output(); err == nil {
				t.Errorf("still running:\n%s", left)
			}
		})
	}
	for name, p := range profiles {
		if p != profiles["native"] {
			t.Errorf("the profile of %s is not the native one:\n%s", name, p)
		}
	}
}
