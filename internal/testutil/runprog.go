package testutil

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/cpu"
	"github.com/rm4n0s/varemara/internal/obj"
	"github.com/rm4n0s/varemara/internal/variant"
)

// The files of a test program that runs (docs/IMPLEMENTATION.md,
// "Conventions of this guide").
const (
	wantOutputFile = "want.txt"    // what the program writes to the standard output
	wantExitFile   = "want.exit"   // its exit code, when that is not 0
	wantStderrFile = "want.stderr" // lines that its standard error output has, each as a whole line; one that ends with "..." is the start of a line
	flagsFile      = "flags"       // more flags for "varemara build", one a line
	tsanFile       = "tsan"        // the program starts threads: it is built with the thread sanitizer too
	simdFile       = "simd"        // the program has vectors: it is built with -no-simd too
	cpuFile        = "cpu"         // features that the processor needs for the program, as -cpu takes them: without one of its kind the test is skipped
	skipNativeFile = "skip-native" // the native backend cannot build the program yet; the file names the step after which it can
	wantCoverFile  = "want.cover"  // the profile of its counters (SPEC §22.3): the program is run with VAREMARA_COVER_FILE, and its flags have -cover
)

// coverFileVar is the variable of the environment that names the file that a
// program built with -cover writes its profile to (SPEC §22.3).
const coverFileVar = "VAREMARA_COVER_FILE"

// PrintFDVar is the variable of the environment that sends print and
// println of a Varemara program to the standard output (SPEC §4.4). The
// harness sets it, so that the output of a test program is one stream.
const PrintFDVar = "VAREMARA_PRINT_FD=1"

// A Variant is one way to build a test program: a C compiler and a mode.
type Variant struct {
	Static    bool          // only for the programs that need nothing of the system but its C library (AndroidVariants)
	NotStatic bool          // only for the others
	BuildOnly bool          // built and not run: no device is there
	runner    *build.Runner // what starts the programs, when the caller has asked for it already; nil for the one of Target
	// Parallel lets an independent variant use the shared Go test worker pool.
	Parallel bool

	Name    string   // "gcc", "clang-sanitize"
	Flags   []string // the flags of "varemara build" that make it
	Threads bool     // only for the test programs that start threads: the ones with a file "tsan"
	Native  bool     // not for the programs with a file "skip-native"
	Vectors bool     // only for the test programs with vectors: the ones with a file "simd"
	Strict  bool     // built with -strict-c (StrictVariants, SPEC §22.11)
	Checked bool     // built with -checked (CheckedVariants, SPEC §22.4)
	Leaks   bool     // a program that ends with 0 is run once more under the command leaks of macOS (macLeaks)
	Target  string   // built for this target, and run by its emulator (CrossVariants); "" for this machine
	Env     []string // with Target: the variables that the emulator needs
}

// CheckedVariants returns the three ways in which every test program is also
// built in the checked mode (SPEC §22.4): natively, and through strict C with gcc
// and with clang. A C compiler that is not installed is left out, with a note in
// the log of the test, and so is a gcc that is clang, as on a Mac (CCs).
func CheckedVariants(t testing.TB) []Variant {
	t.Helper()
	var list []Variant
	if Native() {
		list = append(list, Variant{Name: "native-checked", Flags: []string{"-backend", "native", "-checked"}, Native: true, Checked: true})
	}
	for _, cc := range CCs(t) {
		list = append(list, Variant{Name: cc + "-checked", Flags: []string{"-backend", "c", "-cc", cc, "-checked"}, Checked: true})
	}
	return list
}

// uncheckedFor returns why the program in dir has no build in the variant v of
// the checked mode, or "" when it has one.
func uncheckedFor(v Variant, dir string) string {
	flags, err := os.ReadFile(filepath.Join(dir, flagsFile))
	for _, flag := range []string{"-cpu", "-layer"} {
		if err == nil && strings.Contains(string(flags), flag) {
			return "the program is built with " + flag + ", which the checked mode does not have"
		}
	}
	if v.Native && !NativeFor(dir) {
		return "the native backend does not build the program (" + skipNativeFile + ")"
	}
	return ""
}

// nativeLibc is the name, or the start of it, of the variant of the native backend with the C
// library under the runtime.
const nativeLibc = "native-libc"

// Variants returns the ways in which the harness builds every test
// program: with gcc and with clang, each plain, with the sanitizers and
// with the optimizer (-release). The optimizer is where a C compiler uses
// what C leaves undefined, so a program must do the same with it (SPEC
// §7.1). A C compiler that is not installed is left out, with a note in
// the log of the test, and so is a gcc that is clang, as on a Mac (CCs).
//
// The first variant on Linux on x86-64 is the native backend, which needs no C
// compiler for a program without C: every program does the same with both
// backends (SPEC §16.3). "native-libc" is that backend with the C library
// under the runtime (SPEC §16.6), linked by a C compiler.
//
// A program with vectors, which has a file "simd", is built once more in each
// of the ways through C and natively with -no-simd, where every operation on
// a vector is a loop over its elements (SPEC §5.4): "gcc-nosimd",
// "native-nosimd" and the others. On a machine whose processor has AVX2 it is
// also built with -cpu avx2, natively and with the first C compiler:
// "native-avx2" and "gcc-avx2".
//
// The last variant is the one of the thread sanitizer, which reports two
// threads that use the same memory without a lock. Only the programs
// that start threads are built with it (Variant.For). It is left out,
// with a note, where no C compiler can build and run a program with that
// sanitizer.
//
// On a Mac, where the address sanitizer reports no leaks, the plain variant of the
// first C compiler looks for them (Variant.Leaks) in the programs that end with 0.
// The tests of a package have the leak check of std/testing on every system.
func Variants(t testing.TB) []Variant {
	t.Helper()
	host := hostParts{native: NativeHost(), ccs: CCs(t)}
	if why := missingCPU(cpu.AVX2, runtime.GOARCH, cpu.Host); why != "" {
		t.Logf("%s: the test programs with vectors are not built with -cpu avx2", why)
	} else {
		host.avx2 = true
	}
	if why := missingLeaks(runtime.GOOS, have); why != "" {
		t.Logf("%s: the test programs are not looked at for memory that they never free", why)
	} else {
		host.leaks = onMac
	}
	// clang first: its thread sanitizer is part of the compiler, the one
	// of gcc is a library that is often not installed.
	for _, cc := range slices.Backward(host.ccs) {
		why := noThreadSanitizer(t, cc)
		if why == "" {
			host.threads = cc
			break
		}
		t.Logf("%s: the programs with threads are not run under its thread sanitizer", why)
	}
	return host.variants()
}

// hostParts is what the variants of a machine depend on.
type hostParts struct {
	native  bool     // the native backend writes programs for it
	ccs     []string // its C compilers (CCs)
	avx2    bool     // its processor has AVX2
	leaks   bool     // it has the command leaks of macOS, and no report of leaks of a sanitizer
	threads string   // the C compiler whose thread sanitizer works, or ""
}

// variants returns the variants of the machine, in the order that Variants
// describes.
func (h hostParts) variants() []Variant {
	var list []Variant
	if h.native {
		list = append(list,
			Variant{Name: "native", Flags: []string{"-backend", "native"}, Native: true},
			Variant{Name: "native-nosimd", Flags: []string{"-backend", "native", "-no-simd"}, Native: true, Vectors: true})
	}
	for i, cc := range h.ccs {
		list = append(list,
			Variant{Name: cc, Flags: []string{"-backend", "c", "-cc", cc}, Leaks: h.leaks && i == 0},
			Variant{Name: cc + "-sanitize", Flags: []string{"-backend", "c", "-cc", cc, "-sanitize"}},
			Variant{Name: cc + "-release", Flags: []string{"-backend", "c", "-cc", cc, "-release"}})
		for _, v := range list[len(list)-3:] {
			list = append(list, Variant{Name: v.Name + "-nosimd", Flags: append(slices.Clone(v.Flags), "-no-simd"), Vectors: true})
		}
	}
	if h.avx2 && h.native {
		list = append(list, Variant{Name: "native-avx2", Flags: []string{"-backend", "native", "-cpu", "avx2"}, Native: true, Vectors: true})
	}
	if h.avx2 && len(h.ccs) > 0 {
		list = append(list, Variant{Name: h.ccs[0] + "-avx2", Flags: []string{"-backend", "c", "-cc", h.ccs[0], "-cpu", "avx2"}, Vectors: true})
	}
	if h.native && len(h.ccs) > 0 {
		// The flag is for this harness: a program that uses C has that layer
		// to the system, and the others are to do the same on it.
		list = append(list, Variant{Name: nativeLibc, Flags: []string{"-backend", "native", "-layer", "libc"}})
	}
	if h.threads != "" {
		list = append(list, Variant{Name: h.threads + "-threads", Flags: []string{"-backend", "c", "-cc", h.threads, "-sanitize-threads"}, Threads: true})
	}
	return list
}

// NeedCC skips the test on a machine without the C compilers named, or when
// none is named, without any: gcc and clang are the ones that the compiler
// looks for. A gcc that is clang is not gcc (CCs); a test that takes either
// asks AnyCC.
func NeedCC(t testing.TB, names ...string) {
	t.Helper()
	if len(names) == 0 {
		AnyCC(t)
	}
	for _, cc := range names {
		if why := missingCC(cc); why != "" {
			t.Skip(why)
		}
	}
}

// For reports whether the test program or the package in dir is built in
// this variant: the variant of the thread sanitizer is for the
// directories that have a file "tsan", the ones with -no-simd for those that
// have a file "simd", and the native ones for those that have no file
// "skip-native".
func (v Variant) For(dir string) bool {
	if v.Static && needsSystem(dir) || v.NotStatic && !needsSystem(dir) {
		return false
	}
	has := func(name string) bool {
		_, err := os.Stat(filepath.Join(dir, name))
		return err == nil
	}
	if v.Strict {
		// Strict C has no instructions of one processor: with -cpu there is
		// none (SPEC §22.11).
		if flags, err := os.ReadFile(filepath.Join(dir, flagsFile)); err == nil && strings.Contains(string(flags), "-cpu") {
			return false
		}
	}
	return (!v.Threads || has(tsanFile)) && (!v.Vectors || has(simdFile)) && (!v.ofNative() || !has(skipNativeFile))
}

// ofNative reports whether the native backend writes the program of the variant,
// also when a C compiler links it.
func (v Variant) ofNative() bool { return v.Native || strings.HasPrefix(v.Name, nativeLibc) }

// noThreadSanitizer says why no program runs under the thread sanitizer of the C
// compiler cc, or returns "" when one does: the compiler may have no library for
// it, and on some systems the sanitizer cannot place its memory and ends the
// program before main.
func noThreadSanitizer(t testing.TB, cc string) string {
	t.Helper()
	dir := t.TempDir()
	src := filepath.Join(dir, "probe.c")
	if err := os.WriteFile(src, []byte("int main(void) { return 0; }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	program := filepath.Join(dir, "probe")
	if out, err := exec.Command(cc, "-fsanitize=thread", "-pthread", "-o", program, src).CombinedOutput(); err != nil {
		return cc + " builds no program with -fsanitize=thread (" + failure(err, out) + ")"
	}
	if out, err := Timed(t, 30, program).CombinedOutput(); err != nil {
		return "a program that " + cc + " built with -fsanitize=thread does not run (" + failure(err, out) + ")"
	}
	return ""
}

// NeedThreadSanitizer skips the test on a machine without the C compiler cc, or
// where no program runs under its thread sanitizer, with the reason.
func NeedThreadSanitizer(t testing.TB, cc string) {
	t.Helper()
	NeedCC(t, cc)
	if why := noThreadSanitizer(t, cc); why != "" {
		t.Skip(why)
	}
}

// failure returns how a command failed: its error and the first line of what it
// said.
func failure(err error, said []byte) string {
	first, _, _ := strings.Cut(strings.TrimSpace(string(said)), "\n")
	if first == "" {
		return err.Error()
	}
	return err.Error() + ": " + first
}

// BuildCompiler builds the command varemara into a temporary directory
// of the test, with the validator beside it, and returns its path. The test must run inside the module
// of the compiler. When the variable VAREMARA_TEST_COVER of the environment
// is 1 (scripts/coverage.sh, SPEC §22.3) the compiler is built with Go's
// counters of statements, and writes them where GOCOVERDIR says. go test -cover
// gives the program of a test a GOCOVERDIR of its own, in a directory that it
// removes, and every command that the test starts inherits it; so when
// VAREMARA_TEST_COVERDIR names a directory, the path returned is that of a
// script that starts each compiler with a private GOCOVERDIR inside it (coverWrapper).
func BuildCompiler(t testing.TB) string {
	t.Helper()
	return buildCompiler(t, "")
}

// buildCompiler is BuildCompiler with a working directory and flags for "go build".
func buildCompiler(t testing.TB, workDir string, flags ...string) string {
	t.Helper()
	const (
		command   = "github.com/rm4n0s/varemara/cmd/varemara"
		validator = "github.com/rm4n0s/varemara/cmd/varecheck"
	)
	dir := t.TempDir()
	path := filepath.Join(dir, "varemara")
	cover := os.Getenv(coverVariable) == "1"
	counters := os.Getenv(coverDirVariable)
	binary := path
	if cover && counters != "" {
		// Both callers of the wrapper and the compiler itself look for
		// the validator beside the command they use.
		binary = filepath.Join(dir, "varemara-coverage")
	}
	// The runner builds both tools once per instrumentation mode. Every
	// test gets its own directory, coverage wrapper and native cache.
	prebuilt := os.Getenv("VAREMARA_TEST_TOOLS")
	if cover {
		prebuilt = ""
		if counters != "" {
			prebuilt = os.Getenv("VAREMARA_TEST_COVER_TOOLS")
		}
	}
	if workDir != "" || len(flags) > 0 {
		prebuilt = ""
	}
	if prebuilt != "" {
		if err := os.CopyFS(dir, os.DirFS(prebuilt)); err != nil {
			t.Fatal(err)
		}
	} else {
		// The validator lies beside the compiler (SPEC §22.4).
		for file, command := range map[string]string{binary: command, filepath.Join(dir, "varecheck"): validator} {
			cmd := exec.Command("go", compilerBuildArgs(cover, file, command, flags...)...)
			cmd.Dir = workDir
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("go build of %s: %v\n%s", command, err, out)
			}
		}
	}
	if binary != path {
		if err := os.WriteFile(path, []byte(coverWrapper(counters, binary)), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if prebuilt != "" {
		return path
	}
	// "go test" keeps the result of a test until something that the test
	// looked at has changed. The test itself is not all of the compiler, even
	// where it imports the packages: the linker leaves out what the test does
	// not call, such as the backends. So it looks at every file here.
	const files = `{{if .Module}}{{if .Module.Main}}{{$d := .Dir}}{{range .GoFiles}}{{$d}}/{{.}}{{"\n"}}{{end}}{{range .EmbedFiles}}{{$d}}/{{.}}{{"\n"}}{{end}}{{end}}{{end}}`
	list, err := exec.Command("go", "list", "-deps", "-f", files, command, validator).Output()
	if err != nil {
		t.Fatalf("go list of the compiler: %v", err)
	}
	// A line for each file, whose directory may have a blank in its name.
	for line := range strings.Lines(string(list)) {
		name := strings.TrimSuffix(line, "\n")
		if name == "" {
			continue // of a package of Go
		}
		if _, err := os.Stat(name); err != nil {
			t.Fatal(err)
		}
	}
	return path
}

// coverVariable is the variable of the environment that asks BuildCompiler
// for a compiler with Go's counters of statements, and coverDirVariable the
// one with the directory that they go to.
const (
	coverVariable    = "VAREMARA_TEST_COVER"
	coverDirVariable = "VAREMARA_TEST_COVERDIR"
)

// coverWrapper starts the compiler at binary with its own counters directory
// under dir. The Go runtime can reuse temporary metadata names across processes.
func coverWrapper(dir, binary string) string {
	quote := func(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }
	template := quote(filepath.Join(dir, "varemara-coverage.XXXXXXXX"))
	return "#!/bin/sh\ncounters=$(mktemp -d " + template + ") || exit 1\nGOCOVERDIR=\"$counters\" exec " + quote(binary) + " \"$@\"\n"
}

// compilerBuildArgs are the arguments of go that build the compiler command
// into path, with the counters of statements (in the mode set, which says
// whether a statement ran) when cover is true, and with the flags given.
func compilerBuildArgs(cover bool, path, command string, flags ...string) []string {
	args := []string{"build"}
	if cover {
		args = append(args, "-cover", "-covermode=set")
	}
	return append(append(args, flags...), "-o", path, command)
}

// CompilerEnv returns the environment for a run of the compiler that
// BuildCompiler made: its cache is beside it, and not that of the user.
func CompilerEnv(compiler string) []string {
	env := append(os.Environ(), sanitizerEnv()...)
	if os.Getenv("VAREMARA_C_JOBS") == "" {
		env = append(env, "VAREMARA_C_JOBS=1")
	}
	return append(env, "XDG_CACHE_HOME="+filepath.Join(filepath.Dir(compiler), "cache"))
}

// CompilerCommand returns the command that runs the compiler at the path given
// with the arguments, as Timed does for so many seconds and with CompilerEnv. A
// test runs the compiler in no other way: without that environment "varemara
// test" and "varemara routes" write the sources of the tools, 12 MB for each
// compiler that was built, into the cache of the user, and nothing removes them.
func CompilerCommand(t testing.TB, seconds int, compiler string, args ...string) *exec.Cmd {
	t.Helper()
	cmd := Timed(t, seconds, compiler, args...)
	cmd.Env = CompilerEnv(compiler)
	return cmd
}

// readAll reads every file under dir, so that the test depends on them:
// a later run of "go test" does not take its result from the cache when
// one of them has changed.
func readAll(t testing.TB, dir string) {
	t.Helper()
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		_, err = os.ReadFile(path)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

// An Expectation is what a test program must do.
type Expectation struct {
	Output []byte   // the standard output, byte for byte
	Exit   int      // the exit code
	Stderr []string // lines that the standard error output has, each as a whole line; when there is none, it is empty
	Cover  []byte   // the profile of the counters, byte for byte, when the program has a file want.cover; nil otherwise
}

// An Outcome is what a run of a test program did.
type Outcome struct {
	Output []byte
	Exit   int
	Stderr []byte
	Cover  []byte // the profile that the program wrote, when it has a file want.cover
	Leaks  string // the report of the memory that the program never freed (Variant.Leaks), or ""
	Late   string // how long the program ran and what it used of the processor when it was ended for its time, or ""
}

// ReadExpectation reads the files want.txt, want.exit, want.stderr and
// want.cover of the test program in dir. A file that is not there expects
// nothing: no output, the exit code 0, an empty standard error output, no
// profile.
func ReadExpectation(t testing.TB, dir string) Expectation {
	t.Helper()
	var want Expectation
	want.Output = readOptional(t, filepath.Join(dir, wantOutputFile))
	if text := strings.TrimSpace(string(readOptional(t, filepath.Join(dir, wantExitFile)))); text != "" {
		code, err := strconv.Atoi(text)
		if err != nil {
			t.Fatalf("%s: %q is not an exit code", filepath.Join(dir, wantExitFile), text)
		}
		want.Exit = code
	}
	for _, line := range strings.Split(string(readOptional(t, filepath.Join(dir, wantStderrFile))), "\n") {
		if strings.TrimSpace(line) != "" {
			want.Stderr = append(want.Stderr, line)
		}
	}
	want.Cover = readOptional(t, filepath.Join(dir, wantCoverFile))
	return want
}

// readOptional returns the content of a file, and nothing for a file
// that does not exist.
func readOptional(t testing.TB, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(name)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return data
}

// Compare returns what got did that want does not allow, one line for
// each difference, and nothing when the run is as expected.
func Compare(want Expectation, got Outcome) []string {
	var diffs []string
	if !bytes.Equal(want.Output, got.Output) {
		diffs = append(diffs, "standard output:\n--- got\n"+string(got.Output)+"--- want\n"+string(want.Output)+"---")
	}
	if want.Cover != nil && !bytes.Equal(want.Cover, got.Cover) {
		diffs = append(diffs, "profile of the counters:\n--- got\n"+string(got.Cover)+"--- want\n"+string(want.Cover)+"---")
	}
	if want.Exit != got.Exit {
		diff := "exit code: got " + strconv.Itoa(got.Exit) + ", want " + strconv.Itoa(want.Exit)
		if got.Late != "" {
			diff += ": " + got.Late
		}
		diffs = append(diffs, diff)
	}
	if got.Leaks != "" {
		diffs = append(diffs, "memory that is never freed:\n"+got.Leaks+"---")
	}
	if len(want.Stderr) == 0 && len(got.Stderr) > 0 {
		diffs = append(diffs, "standard error output: got\n"+string(got.Stderr)+"--- want nothing")
	}
	// A wanted line is a whole line of the output: "route: main->f" is
	// not found in "route: main->f->g". Other lines may stand around it
	// (a sanitizer writes its own).
	// A wanted line that ends with "..." is the start of a line.
	lines := strings.Split(string(got.Stderr), "\n")
	for _, line := range want.Stderr {
		found := false
		start, open := strings.CutSuffix(line, "...")
		for _, have := range lines {
			have = strings.TrimRight(have, "\r")
			if have == line || (open && strings.HasPrefix(have, start)) {
				found = true
				break
			}
		}
		if !found {
			diffs = append(diffs, "standard error output: no line "+strconv.Quote(line)+" in\n"+string(got.Stderr)+"---")
		}
	}
	return diffs
}

// ReadFlags returns the flags of the file "flags" of the test program or the
// package in dir, which every run of it gets.
func ReadFlags(t testing.TB, dir string) []string {
	t.Helper()
	return programFlags(t, dir)
}

// programFlags returns the flags of the file "flags" of a test program.
func programFlags(t testing.TB, dir string) []string {
	t.Helper()
	var flags []string
	for _, line := range strings.Split(string(readOptional(t, filepath.Join(dir, flagsFile))), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			flags = append(flags, line)
		}
	}
	return flags
}

// needCPU skips the test when the test program in dir is not for the system or the
// processor of this machine (its file "skip-targets"), and when the processor lacks a feature of its file
// "cpu": "aes, pclmul" (SPEC §5.4).
func needCPU(t testing.TB, dir string) {
	t.Helper()
	if why := notFor(t, dir, runtime.GOOS, runtime.GOARCH); why != "" {
		t.Skip(why)
	}
	list := strings.TrimSpace(string(readOptional(t, filepath.Join(dir, cpuFile))))
	if list == "" {
		return
	}
	need, unknown := cpu.Parse(list)
	if len(unknown) > 0 {
		t.Fatalf("%s: there is no feature %q", filepath.Join(dir, cpuFile), unknown[0])
	}
	if why := missingCPU(need, runtime.GOARCH, cpu.Host); why != "" {
		t.Skipf("%s needs a processor with %s: %s", dir, need, why)
	}
}

// missingCPU says why a program that needs the features need does not run on a
// processor of the architecture arch, whose features host returns, or returns "":
// the system does not say what the processor has, or this one lacks them. A feature
// of another kind of processor does nothing here (SPEC §5.4) and is not asked for.
func missingCPU(need cpu.Features, arch string, host func() (cpu.Features, error)) string {
	need = need.On(arch)
	if need == 0 {
		return ""
	}
	have, err := host()
	if err != nil {
		return "the system does not say what its processor has (" + err.Error() + ")"
	}
	if missing := need &^ have; missing != 0 {
		return "the processor of this machine has no " + missing.String()
	}
	return ""
}

// BuildAndRun builds the test program in dir with the compiler at the
// path given and the flags of the variant, and runs it, for at most
// programTime seconds (emulatorTime in an emulator), with print and println sent
// to the standard output. A program that cannot be built fails the test.
func BuildAndRun(t testing.TB, compiler, dir string, v Variant) Outcome {
	t.Helper()
	if v.Target == "" {
		NeedRuntime(t)
		needCPU(t, dir)
		needAssembly(t, dir)
	}
	return buildAndRun(t, compiler, dir, v)
}

// programTime is how many seconds a test program may run, against one that hangs. The
// longest uses 2 to 3 seconds of the processor. The limit was 60, and beside the runs
// of other work, at a load average of 85 on 12 processors, a Mac gave 21.9-ecdsa 2.3
// seconds of the processor in 32 and ended it in another run: it is three times as
// long now, as those of the packages are (timeLimit).
const programTime = 180

// emulatorTime is the same for a program that an emulator runs, which takes its time.
const emulatorTime = 600

// buildAndRun is BuildAndRun for a compiler that may be any program: whether this
// machine runs programs of Varemara is no matter.
func buildAndRun(t testing.TB, compiler, dir string, v Variant) Outcome {
	t.Helper()
	work := t.TempDir()
	profile := ""
	var dirs []string
	if _, err := os.Stat(filepath.Join(dir, wantCoverFile)); err == nil {
		profile = filepath.Join(work, "cover.out")
		// GOTMPDIR can put work outside the temporary directory opened for WASI.
		dirs = append(dirs, work)
	} else if !os.IsNotExist(err) {
		t.Fatal(err)
	}
	var runner build.Runner
	limit := programTime
	switch {
	case v.runner != nil:
		runner = *v.runner
	case !v.BuildOnly:
		runner = Runner(t, v.Target, dirs...)
	}
	if runner.Command != nil {
		limit = emulatorTime
	}
	program := filepath.Join(work, "program")
	if strings.HasPrefix(v.Target, "windows/") {
		program += ".exe" // without which it cannot start itself by its name
	}
	// Without debug information, which build writes unless told not to
	// (SPEC §25.5): what these variants look at is what the program does, and
	// a sanitizer with the whole of -g takes minutes on a long function.
	args := append([]string{"build", "-no-debug", "-o", program}, v.Flags...)
	args = append(args, programFlags(t, dir)...)
	args = append(args, dir)
	validationCC(args, v)
	run := func() []byte {
		runBuild(t, compiler, buildLimit(dir), args)
		if !v.Native {
			return nil
		}
		data, err := os.ReadFile(program)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	if built := run(); v.Native && !bytes.Equal(built, run()) {
		// The second build takes the program from the cache (SPEC §16.2). One
		// that uses C has no place there and is built again: the same bytes too
		// (SPEC §22.12).
		t.Errorf("varemara %s: the second build gives another program than the first", strings.Join(args, " "))
	}

	var stdout, stderr bytes.Buffer
	if v.Target == build.TargetIOS || v.Target == build.TargetSimulator {
		checkIOS(t, program, v.Target)
		if v.Target == build.TargetIOS {
			t.Skip("verified iOS device build only, a phone requires the owner’s signing identity")
		}
		if v.BuildOnly {
			t.Skip("built without a running iPhone simulator: xcrun simctl boot <iPhone-UDID>")
		}
	}
	if v.BuildOnly {
		t.Skip("no device in adb devices: built for " + v.Target + " without running")
	}
	if profile != "" {
		runner = runner.With("", false, profile)
	}
	ran := runner.Start(program)
	cmd := Timed(t, limit, ran.Args[0], ran.Args[1:]...)
	cmd.Env = append(append(append(os.Environ(), sanitizerEnv()...), PrintFDVar), slices.Concat(runner.Env, v.Env)...)
	if profile != "" {
		cmd.Env = append(cmd.Env, coverFileVar+"="+profile)
	}
	cmd.Env = runner.ChildEnv(cmd.Env)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	again := ""
	if v.Leaks {
		again = secondName(t, program)
	}
	start := time.Now()
	if err := cmd.Start(); err != nil {
		t.Fatalf("the program of %s cannot be started: %v", dir, err)
	}
	// Wait fails for every program that does not end with 0: what the
	// program did is in its state.
	_ = cmd.Wait()
	got := Outcome{Output: stdout.Bytes(), Exit: ExitCode(cmd.ProcessState), Stderr: stderr.Bytes()}
	if TimedOut(cmd.ProcessState) && time.Since(start) >= time.Duration(limit)*time.Second { // and it did not end so by itself
		got.Late = lateText(limit, cmd.ProcessState.UserTime(), cmd.ProcessState.SystemTime())
	}
	if v.Target == windowsTarget {
		got.Stderr = withoutWine(got.Stderr, v.Env)
	}
	if why := deviceLacks(v, got); why != "" && len(readOptional(t, filepath.Join(dir, cpuFile))) > 0 {
		t.Skip(why)
	}
	if profile != "" {
		got.Cover = readOptional(t, profile)
	}
	if v.Leaks && got.Exit == 0 {
		// A program that panics ends without its deferred calls and frees nothing.
		got.Leaks = macLeaks(t, again, cmd.Env)
	}
	return got
}

// secondName gives the program another name, in a directory of its own, and returns
// it: a program that removes itself while it runs is still there under that name.
func secondName(t testing.TB, program string) string {
	t.Helper()
	name := filepath.Join(t.TempDir(), filepath.Base(program))
	if err := os.Link(program, name); err != nil {
		t.Fatal(err)
	}
	return name
}

// lateText says that a program was ended after so many seconds and how much of the
// processor it had until then, which tells a slow machine from a program that hangs.
func lateText(seconds int, user, system time.Duration) string {
	return fmt.Sprintf("the program was ended after %d s, in which it had the processor for %.1f s and the system for %.1f s", seconds, user.Seconds(), system.Seconds())
}

// NativeHost reports whether the program matrix can execute native
// builds on this host.
func NativeHost() bool {
	return Native() || runtime.GOOS == "darwin" && runtime.GOARCH == "arm64"
}

// Native reports whether this is the original Linux/amd64 host. Tests
// that require its ELF layout, system calls or validator use this check.
func Native() bool { return runtime.GOOS == "linux" && runtime.GOARCH == "amd64" }

// NativeFor reports whether the native backend builds the program in dir: it
// has no file "skip-native".
func NativeFor(dir string) bool { return Variant{Name: "native", Native: true}.For(dir) }

// IsPage reports whether the example in dir is a library for a web page (SPEC §23.3):
// it has an index.html. It has no main, and its script run.sh alone builds it.
func IsPage(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, "index.html"))
	return err == nil
}

// BuildProgram builds the program in dir with the compiler at the path given,
// the flags of the program (its file "flags") and the flags given, and returns
// the path of the program that it wrote. The cache is not used. A program that
// cannot be built fails the test. For a build with -target, the target
// determines whether to skip the program. Only a host build needs the
// runtime and processor features of this machine.
func BuildProgram(t testing.TB, compiler, dir string, flags ...string) string {
	t.Helper()
	if i := slices.Index(flags, "-target"); i >= 0 && i+1 < len(flags) {
		if why := SkippedOn(t, flags[i+1], dir); why != "" {
			t.Skip(why)
		}
	} else {
		NeedRuntime(t)
		needCPU(t, dir)
		needAssembly(t, dir)
	}
	return buildOnly(t, compiler, dir, flags...)
}

// buildOnly is BuildProgram on any machine: whether the program can run is
// no matter.
func buildOnly(t testing.TB, compiler, dir string, flags ...string) string {
	t.Helper()
	program := filepath.Join(t.TempDir(), "program")
	args := append([]string{"build", "-no-cache", "-o", program}, flags...)
	args = append(args, programFlags(t, dir)...)
	args = append(args, dir)
	runBuild(t, compiler, buildLimit(dir), args)
	return program
}

// runBuild runs the compiler with the arguments given, which build a program, and
// fails the test when it does not. A build that is still going after so many
// seconds is ended with all that it started, and the test says which one it was: a
// C compiler or a linker that hangs would hold the whole run otherwise. Without a C
// compiler for a program that uses C the test is skipped.
func runBuild(t testing.TB, compiler, seconds string, args []string) {
	t.Helper()
	limit, err := strconv.Atoi(seconds)
	if err != nil {
		t.Fatalf("the time limit of a build is no number: %v", err)
	}
	cmd := CompilerCommand(t, limit, compiler, args...)
	out, err := cmd.CombinedOutput()
	switch {
	case err == nil:
	case bytes.Contains(out, []byte("."+build.TagCCNotFound+"\n")):
		t.Skip("no C compiler is installed, and this program uses C")
	case noMachO(string(out)):
		NeedMachO(t, string(out))
	case cmd.ProcessState != nil && TimedOut(cmd.ProcessState):
		t.Fatalf("varemara %s: the build was ended after %d s\n%s", strings.Join(args, " "), limit, out)
	default:
		t.Fatalf("varemara %s: %v\n%s", strings.Join(args, " "), err, out)
	}
}

// noMachO reports whether what a build said is that the assembler writes no object
// file of macOS for the processor of the program (obj.WriteMachO, whose error has its
// number as "machine"). The compiler is asked, and not the name of the system, so
// that nothing is skipped any more once the assembler writes them. The other reasons
// of the same tag are about what stands in a file, and are failures.
func noMachO(said string) bool {
	_, rest, found := strings.Cut(said, "."+obj.TagNotInMachO+"\n")
	return found && strings.HasPrefix(strings.TrimSpace(rest), "machine: ")
}

// NeedMachO skips the test when a build that failed said that the assembler of the
// compiler writes no object file of macOS for this processor yet (noMachO).
func NeedMachO(t testing.TB, said string) {
	t.Helper()
	if noMachO(said) {
		t.Skipf("the assembler of the compiler writes no object file for macOS on this processor yet, and this program has assembly\n%s", said)
	}
}

// variantSystem is the system the variant builds for.
func variantSystem(v Variant) string {
	system, _, _ := strings.Cut(v.Target, "/")
	if system == "" {
		return runtime.GOOS
	}
	return system
}

// outputFileFor selects a platform-specific golden when one exists.
func outputFileFor(t testing.TB, dir string, v Variant) string {
	t.Helper()
	name := "want." + variantSystem(v) + ".txt"
	if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
		return name
	} else if !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return wantOutputFile
}

// RunProgram is the harness for one test program that runs: it builds
// the program in dir in every variant, runs each, and compares the
// standard output with want.txt (or want.<system>.txt when present),
// the exit code with want.exit and the
// standard error output with want.stderr. Each variant is a subtest. The
// variant of the thread sanitizer is only for a program with a file
// "tsan"; a report of that sanitizer is text on the standard error
// output and the exit code 66, so it fails the comparison.
//
// With update set, the output golden and want.exit are first written from what
// the first variant does; the other variants are then compared with
// that. The files must be read afterwards: the harness cannot know that
// the output is right.
func RunProgram(t *testing.T, compiler, dir string, variants []Variant, update bool) {
	t.Helper()
	inTable(t, variants)
	readAll(t, dir) // the compiler reads the program, not the test: see BuildCompiler
	if update && len(variants) > 0 {
		got := BuildAndRun(t, compiler, dir, variants[0])
		writeExpectation(t, dir, outputFileFor(t, dir, variants[0]), got)
	}
	want := ReadExpectation(t, dir)
	for _, v := range variants {
		if v.Checked {
			if why := uncheckedFor(v, dir); why != "" {
				t.Run(v.Name, func(t *testing.T) { t.Skip(why) })
				continue
			}
		}
		if (v.Target == build.TargetIOS || v.Target == build.TargetSimulator) && importsExec(t, dir) {
			t.Run(v.Name, func(t *testing.T) { t.Skip("iOS does not start programs with os/exec") })
			continue
		}
		if why := LeftOut(t, v, dir); why != "" {
			t.Run(v.Name, func(t *testing.T) { t.Skip(why) })
			continue
		}
		if !v.For(dir) {
			continue
		}
		t.Run(v.Name, func(t *testing.T) {
			if v.Parallel {
				t.Parallel()
			}
			got := BuildAndRun(t, compiler, dir, v)
			expected := want
			if name := outputFileFor(t, dir, v); name != wantOutputFile {
				expected.Output = readOptional(t, filepath.Join(dir, name))
			}
			for _, diff := range Compare(expected, got) {
				t.Error(diff)
			}
		})
	}
}

// writeExpectation writes the output golden and want.exit of the test program in
// dir from the run got, and want.cover when the program has one. An exit code
// of 0 has no file.
func writeExpectation(t testing.TB, dir, output string, got Outcome) {
	t.Helper()
	if got.Cover != nil {
		if err := os.WriteFile(filepath.Join(dir, wantCoverFile), got.Cover, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, output), got.Output, 0o644); err != nil {
		t.Fatal(err)
	}
	exitFile := filepath.Join(dir, wantExitFile)
	if got.Exit == 0 {
		if err := os.Remove(exitFile); err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		return
	}
	if err := os.WriteFile(exitFile, []byte(strconv.Itoa(got.Exit)+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

// validationCC substitutes the validation-only object cache for host C
// variants. Checked mode and tests of the compiler driver use the real tool.
func validationCC(args []string, v Variant) {
	dir := os.Getenv("VAREMARA_TEST_CC")
	if dir == "" || v.Native || v.Checked || v.Target != "" || slices.Contains(args, "-checked") || slices.Contains(args, "-target") {
		return
	}
	for i, arg := range args {
		if arg == "-cc" && i+1 < len(args) && (args[i+1] == "gcc" || args[i+1] == "clang") {
			args[i+1] = filepath.Join(dir, args[i+1])
		}
	}
}

// deviceLacks returns what the processor of a device of Android has not, when the
// program ended for that (SPEC §5.4): the program asks its processor itself, and what
// needCPU asks this machine for says nothing about a device.
func deviceLacks(v Variant, got Outcome) string {
	line, _, _ := strings.Cut(string(got.Stderr), "\n")
	if !v.OnDevice() || got.Exit != 2 || !strings.HasPrefix(line, "this program needs a processor with ") {
		return ""
	}
	return "on the device: " + line
}

// inTable fails the test for a variant that is not in the table of the variants,
// from which cmd/reqtrace takes what a test covers.
func inTable(t testing.TB, variants []Variant) {
	t.Helper()
	// The harness is used by tests of packages at several depths.
	dir := "."
	for range 6 {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			break
		}
		dir = filepath.Join(dir, "..")
	}
	table, err := variant.Read(filepath.Join(dir, filepath.FromSlash(variant.File)))
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range variants {
		row, ok := variant.Find(table, v.Name)
		if !ok {
			t.Fatalf("the variant %s is not in %s, by which scripts/trace.sh knows what a test covers", v.Name, variant.File)
		}
		target := v.Target
		if target == "" {
			target = runtime.GOOS + "/" + runtime.GOARCH
		}
		if (row.Backend == variant.Native) != v.ofNative() || row.Target != target {
			t.Fatalf("%s says that the variant %s is of the backend %s for %s", variant.File, v.Name, row.Backend, row.Target)
		}
	}
}

// IsProgram reports whether the package in dir is a program that this machine can
// start: it has a function main. A library that a program of C loads has none, nor
// has one for a machine without an operating system.
func IsProgram(t testing.TB, dir string) bool {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(dir, "*.vare"))
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range files {
		if data := readOptional(t, file); !strings.HasSuffix(file, build.TestSuffix) && bytes.Contains(data, []byte("\nfunc main()")) {
			return true
		}
	}
	return false
}
