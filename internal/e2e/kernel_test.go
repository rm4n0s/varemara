package e2e

import (
	"bytes"
	"debug/elf"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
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
				needLinkerELF(t)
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

// linkerForELF says why the command ld cannot link the kernel, or returns "": it
// is not installed, or it is a linker for another system, as the one of Apple,
// which takes no linker script of GNU's and writes no ELF file. GNU's linker says
// in its version that it is GNU's, and the others that work as it does name it.
func linkerForELF() string {
	path, err := exec.LookPath("ld")
	if err != nil {
		return "ld is not installed"
	}
	out, err := exec.Command(path, "--version").CombinedOutput()
	first, _, _ := strings.Cut(strings.TrimSpace(string(out)), "\n")
	if err != nil || !strings.Contains(first, "GNU") {
		return "the command ld of this machine is not a linker for ELF files that takes the scripts of GNU's (ld --version: " + first + ")"
	}
	return ""
}

// needLinkerELF skips the test on a machine whose ld cannot link the kernel.
func needLinkerELF(t *testing.T) {
	t.Helper()
	if why := linkerForELF(); why != "" {
		t.Skip(why)
	}
}

// TestLinkerForELF: which command ld the kernel is linked with.
func TestLinkerForELF(t *testing.T) {
	for _, tt := range []struct{ name, script, want string }{
		{"GNU", "echo 'GNU ld (GNU Binutils) 2.45.1'; echo more", ""},
		{"LLVM", "echo 'LLD 21.1.6 (compatible with GNU linkers)'", ""},
		{"Apple", "echo 'ld: unknown options: --version ' >&2; exit 1", "the command ld of this machine is not a linker for ELF files that takes the scripts of GNU's (ld --version: ld: unknown options: --version)"},
		{"none", "", "ld is not installed"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			if tt.script != "" {
				if err := os.WriteFile(filepath.Join(dir, "ld"), []byte("#!/bin/sh\n"+tt.script+"\n"), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			t.Setenv("PATH", dir)
			if got := linkerForELF(); got != tt.want {
				t.Errorf("got  %q\nwant %q", got, tt.want)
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
	args := append([]string{"build", "-no-cache", "-target", "freestanding/amd64", "-backend", "native",
		"-entry", "start32", "-base", fmt.Sprintf("%#x", kernelBase), "-o", kernel}, flags...)
	cmd := testutil.CompilerCommand(t, compileLimit, compiler, append(args, filepath.Join(examplesDir, "kernel"))...)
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

// kernelCC compiles each source for x86-64 ELF even on a Mac. In place of
// an ELF linker, keep all the C objects in link order beside the output for
// TestKernelC and TestReproC. The first stands in for the linked object.
const kernelCC = `#!/bin/sh
set -e
out= last= join=
for a in "$@"; do
	case $last in -o) out=$a ;; esac
	case $a in -r) join=1 ;; esac
	last=$a
done
if [ -n "$join" ]; then
	dir=${out%/*}
	n=0
	for a in "$@"; do
		case $a in
		*.c.o) n=$((n + 1)); cp "$a" "$dir/part-$n.o" ;;
		esac
	done
	exec cp "$dir/part-1.o" "$out"
fi
exec clang --target=x86_64-unknown-linux-gnu "$@"
`

// TestKernelC compiles the kernel twice with Clang in each mode, including
// coverage. The C objects must be identical across builds, define kmain and
// resolve every reference except those supplied by the assembly.
func TestKernelC(t *testing.T) {
	testutil.NeedCC(t, "clang")
	dir := filepath.Join(examplesDir, "kernel")
	var assembly []byte
	for _, pattern := range []string{filepath.Join(dir, "*.s"), filepath.Join(stdDir, "runtime", "*_freestanding_amd64.s")} {
		sources, err := filepath.Glob(pattern)
		if err != nil || len(sources) == 0 {
			t.Fatalf("no assembly in %s: %v", pattern, err)
		}
		for _, source := range sources {
			assembly = append(append(assembly, '\n'), readFile(t, source)...)
		}
	}
	cc := filepath.Join(t.TempDir(), "cc")
	if err := os.WriteFile(cc, []byte(kernelCC), 0o755); err != nil {
		t.Fatal(err)
	}
	compiler := testutil.BuildCompiler(t)
	for name, flags := range map[string][]string{
		"plain":           nil,
		"release":         {"-release"},
		"strict":          {"-strict-c"},
		"strict, release": {"-strict-c", "-release"},
		"cover":           {"-cover"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var built [2][][]byte
			for i := range built {
				object := filepath.Join(t.TempDir(), "kernel.o")
				args := append([]string{"build", "-no-cache", "-no-debug", "-target", "freestanding/amd64", "-backend", "c", "-cc", cc, "-o", object}, flags...)
				if out, err := testutil.CompilerCommand(t, compileLimit, compiler, append(args, dir)...).CombinedOutput(); err != nil {
					t.Fatalf("varemara build: %v\n%s", err, out)
				}
				parts, err := filepath.Glob(filepath.Join(filepath.Dir(object), "part-*.o"))
				if err != nil || len(parts) < 2 {
					t.Fatalf("expected separate C objects, got %d: %v", len(parts), err)
				}
				for _, path := range parts {
					built[i] = append(built[i], readFile(t, path))
				}
			}
			if !slices.EqualFunc(built[0], built[1], bytes.Equal) {
				t.Error("two builds of the kernel give different object files")
			}
			defined, needed := map[string]bool{}, map[string]bool{}
			for _, data := range built[0] {
				f, err := elf.NewFile(bytes.NewReader(data))
				if err != nil {
					t.Fatal(err)
				}
				if f.Type != elf.ET_REL || f.Machine != elf.EM_X86_64 {
					t.Errorf("the kernel has a file %v for %v, want an object file for x86-64", f.Type, f.Machine)
				}
				symbols, err := f.Symbols()
				if err != nil {
					t.Fatal(err)
				}
				for _, s := range symbols {
					if s.Section == elf.SHN_UNDEF && s.Name != "" {
						needed[s.Name] = true
					} else if elf.ST_BIND(s.Info) != elf.STB_LOCAL {
						defined[s.Name] = true
					}
				}
			}
			for name := range needed {
				if !defined[name] && !bytes.Contains(assembly, []byte("\n"+name+":")) {
					t.Errorf("the kernel needs %s, which neither its assembly nor that of the runtime has", name)
				}
			}
			if !defined["kmain"] {
				t.Error("the object files have no kmain")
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
				testutil.NeedCC(t, tt.cc)
				needLinkerELF(t)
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
			profile, err := testutil.CompilerCommand(t, compileLimit, compiler, "cover", "-raw", raw, elf).Output()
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
