package testutil

import (
	"io/fs"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/std"
)

// What the machine that runs the tests has: which C compilers, and whether a
// program of Varemara can run on it (docs/IMPLEMENTATION.md, step 50.1).

// clangBehind returns the first line of what "cc --version" says when the
// compiler that answers is clang, and "" when it is another. On a Mac the
// command gcc is Apple's clang under another name.
func clangBehind(version string) string {
	first, _, _ := strings.Cut(strings.TrimSpace(version), "\n")
	if strings.Contains(first, "clang version ") {
		return strings.TrimSpace(first)
	}
	return ""
}

// missingCC says why the C compiler with the name cc cannot be used under that
// name, or returns "": it is not installed, or it is a gcc that is clang.
func missingCC(cc string) string {
	if _, err := exec.LookPath(cc); err != nil {
		return "the C compiler " + cc + " is not installed"
	}
	if cc != "gcc" {
		return ""
	}
	version, err := exec.Command(cc, "--version").Output()
	if err != nil {
		return "" // a compiler that does not say what it is counts as what it is called
	}
	if clang := clangBehind(string(version)); clang != "" {
		return "the command gcc of this machine is clang (" + clang + "), and gcc itself is not installed"
	}
	return ""
}

// CCs returns the C compilers that the tests build with, gcc before clang. One
// that is not here is left out, with a note in the log of the test, and so is a
// gcc that is clang: what it builds is what the variants of clang build.
func CCs(t testing.TB) []string {
	t.Helper()
	var list []string
	for _, cc := range []string{"gcc", "clang"} {
		if why := missingCC(cc); why != "" {
			t.Logf("%s: the test programs are not built with it", why)
			continue
		}
		list = append(list, cc)
	}
	return list
}

// AnyCC returns the C compiler for a test that needs one and does not ask
// which: gcc, or clang where there is no gcc. Without any the test is skipped.
func AnyCC(t testing.TB) string {
	t.Helper()
	list := CCs(t)
	if len(list) == 0 {
		t.Skip("no C compiler is installed: gcc or clang is needed for this test")
	}
	return list[0]
}

// HasRuntime reports whether a program of Varemara can be linked and run on this
// system, as NeedRuntime says.
func HasRuntime(t testing.TB) bool {
	t.Helper()
	have, err := hasRuntime(std.FS, runtime.GOOS, runtime.GOARCH)
	if err != nil {
		t.Fatal(err)
	}
	return have
}

// NeedRuntime skips the test on a system that the runtime of Varemara has no
// layer for: a program is compiled there, and cannot be linked. The layer is
// looked for in std/runtime and the program is not tried, so that a layer that
// does not work fails the tests.
func NeedRuntime(t testing.TB) {
	t.Helper()
	if !HasRuntime(t) {
		t.Skipf("no program of Varemara runs on %s/%s yet: std/runtime has no file *_libc_%s.vare or *_libc_%s_%s.vare, the layer over the C library of this system (for macOS docs/IMPLEMENTATION.md, step 50.2)", runtime.GOOS, runtime.GOARCH, runtime.GOOS, runtime.GOOS, runtime.GOARCH)
	}
}

// NeedNative skips the test on a machine that the native backend does not write
// programs for.
func NeedNative(t testing.TB) {
	t.Helper()
	if !Native() {
		t.Skip(missingNative(runtime.GOOS, runtime.GOARCH))
	}
}

// missingNative says why the tests that run what the native backend writes do not on a
// machine that is not Native. It writes programs for Linux on arm64 too, which these
// tests run in the emulator (NativeCrossVariants), and for macOS from step 51.1 on.
func missingNative(goos, goarch string) string {
	return "the tests run the programs of the native backend on linux/amd64, and this machine is " + goos + "/" + goarch
}

// needAssembly skips the test when the program in dir has assembly that is not for
// the processor of this machine: no linker puts it into a program that runs here.
func needAssembly(t testing.TB, dir string) {
	t.Helper()
	why, err := missingAssembly(os.DirFS(dir), runtime.GOARCH)
	if err != nil {
		t.Fatal(err)
	}
	if why != "" {
		t.Skipf("%s is not run: %s", dir, why)
	}
}

// missingAssembly says why a program with the files given does not run on a
// processor of the architecture arch, or returns "": it has an assembly file for
// x86-64, NAME_amd64.s (SPEC §14.3), and none with that name for arch beside it.
func missingAssembly(program fs.FS, arch string) (string, error) {
	why := ""
	err := fs.WalkDir(program, ".", func(path string, d fs.DirEntry, err error) error {
		base, isAssembly := strings.CutSuffix(path, "_amd64.s")
		if err != nil || d.IsDir() || !isAssembly || arch == "amd64" {
			return err
		}
		if _, err := fs.Stat(program, base+"_"+arch+".s"); err == nil {
			return nil
		}
		why = path + " is assembly for amd64, and the program has none for " + arch
		return fs.SkipAll
	})
	return why, err
}

// macAsan are the options with which the address sanitizer of a Mac does what the
// one of clang does on Linux without any: it ends the program with an exit code
// and not with a signal, and it reports the use of a variable of a function that has
// returned, which Apple's compiles in and leaves off.
const macAsan = ":abort_on_error=0:detect_stack_use_after_return=1"

// AsanLeaks returns the variable of the environment that asks the address
// sanitizer for its report of leaks. Apple's clang has none, and a program that
// asks for it there ends at its start: the variable then says no, and what
// sanitizerEnv says of this sanitizer.
func AsanLeaks() string {
	if onMac {
		return AsanNoLeaks()
	}
	return "ASAN_OPTIONS=detect_leaks=1"
}

// AsanNoLeaks returns the variable of the environment that asks the address
// sanitizer for no report of leaks, for a program that is ended on purpose with
// memory of its own; on a Mac also for what sanitizerEnv says of this sanitizer.
func AsanNoLeaks() string {
	const none = "ASAN_OPTIONS=detect_leaks=0"
	if onMac {
		return symbolized(none+macAsan, NoAttach())
	}
	return none
}

// sanitizerEnv returns the variables of the environment with which a program that
// a sanitizer reports something in ends as on Linux: with the exit code 1, or 66
// for the thread sanitizer. On a Mac it aborts otherwise, which is the signal 6
// for all of them, and the system writes a report of a crash each time. Where no tool
// may read another process (NoAttach) the reports have no names of functions.
func sanitizerEnv() []string {
	if !onMac {
		return nil
	}
	why := NoAttach()
	return []string{
		symbolized("ASAN_OPTIONS=detect_leaks=0"+macAsan, why),
		symbolized("UBSAN_OPTIONS=abort_on_error=0", why),
		symbolized("TSAN_OPTIONS=abort_on_error=0", why),
	}
}

// ReportHangs is what a test says when a program with a mistake that a sanitizer
// reports was ended for its time (TimedOut). The mistake is there and the program
// waits in the report: the sanitizer asks a tool for the names of the functions,
// on a Mac atos, which hangs for every program when the service behind it does.
const ReportHangs = "the program was ended for its time inside the report of the sanitizer, which asks a tool of this machine for the names of functions (llvm-symbolizer or addr2line, on a Mac atos); when that tool hangs for every program, it is the machine and not the test"

// hasRuntime reports whether the runtime in library, the files of std, has a
// layer for the system goos on the processor goarch: the files without a system in
// their names are written for Linux, and another system has files of its own (SPEC
// §23.2), which can have a processor behind it. A layer for another processor of
// the system, such as that of an Intel Mac, is none for this one.
func hasRuntime(library fs.FS, goos, goarch string) (bool, error) {
	if goos == "linux" {
		return true, nil
	}
	entries, err := fs.ReadDir(library, "runtime")
	if err != nil {
		return false, err
	}
	return slices.ContainsFunc(entries, func(e fs.DirEntry) bool {
		name, isSource := strings.CutSuffix(e.Name(), ".vare")
		return isSource && (strings.HasSuffix(name, "_libc_"+goos) || strings.HasSuffix(name, "_libc_"+goos+"_"+goarch))
	}), nil
}
