package e2e

import (
	"bytes"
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
				for _, tool := range []string{tt.cc, "ld"} {
					if _, err := exec.LookPath(tool); err != nil {
						t.Skip(tool + " is not installed")
					}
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
			if left, err := exec.Command("pgrep", "-af", work).Output(); err == nil {
				t.Errorf("still running:\n%s", left)
			}
		})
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
				for _, tool := range []string{tt.cc, "ld"} {
					if _, err := exec.LookPath(tool); err != nil {
						t.Skip(tool + " is not installed")
					}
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
			if left, err := exec.Command("pgrep", "-af", work).Output(); err == nil {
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

// freestandingDir has the kernel that asks the runtime of a program without an
// operating system for what examples/kernel never does (step 31.9). It is built with
// the files of examples/kernel, but for the three that it has its own kernel.vare in
// place of.
const freestandingDir = "../../testdata/freestanding"

// TestFreestandingRuntime runs it in QEMU, built natively and through gcc: copies
// that overlap, comparisons, the functions that a C compiler calls, threads that wait
// for a word, and threads that there is no room or no memory for.
//
// covers: VR-1125
func TestFreestandingRuntime(t *testing.T) {
	if _, err := exec.LookPath("qemu-system-x86_64"); err != nil {
		t.Skip("qemu-system-x86_64 is not installed")
	}
	want, err := os.ReadFile(filepath.Join(freestandingDir, "want.txt"))
	if err != nil {
		t.Fatal(err)
	}
	compiler := testutil.BuildCompiler(t)
	for _, tt := range []struct{ name, script string }{{"native", "run.sh"}, {"gcc", "run-c.sh"}} {
		t.Run(tt.name, func(t *testing.T) {
			if tt.name == "gcc" {
				testutil.NeedCC(t, "gcc")
				if _, err := exec.LookPath("ld"); err != nil {
					t.Skip("ld is not installed")
				}
			}
			dir, work := t.TempDir(), t.TempDir()
			for _, from := range []string{filepath.Join(examplesDir, "kernel"), freestandingDir} {
				entries, err := os.ReadDir(from)
				if err != nil {
					t.Fatal(err)
				}
				for _, e := range entries {
					if e.Name() == "shell.vare" || e.Name() == "vfs.vare" {
						continue
					}
					data, err := os.ReadFile(filepath.Join(from, e.Name()))
					if err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(filepath.Join(dir, e.Name()), data, 0o755); err != nil {
						t.Fatal(err)
					}
				}
			}
			cmd := exec.Command(filepath.Join(dir, tt.script))
			cmd.Env = append(os.Environ(), "VAREMARA="+compiler, "TMPDIR="+work, "XDG_CACHE_HOME="+work, "CC=gcc")
			var out, said bytes.Buffer
			cmd.Stdout, cmd.Stderr = &out, &said
			if err := cmd.Run(); err != nil {
				t.Fatalf("%v\n%s%s", err, &out, &said)
			}
			if !bytes.Equal(out.Bytes(), want) {
				t.Errorf("the kernel writes\n%swant\n%s", &out, want)
			}
		})
	}
}
