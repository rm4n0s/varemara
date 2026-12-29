package testutil

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/cpu"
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
	// Parallel lets an independent variant use the shared Go test worker pool.
	Parallel bool

	Name    string   // "gcc", "clang-sanitize"
	Flags   []string // the flags of "varemara build" that make it
	Threads bool     // only for the test programs that start threads: the ones with a file "tsan"
	Native  bool     // not for the programs with a file "skip-native"
	Vectors bool     // only for the test programs with vectors: the ones with a file "simd"
	Strict  bool     // built with -strict-c (StrictVariants, SPEC §22.11)
	Checked bool     // built with -checked (CheckedVariants, SPEC §22.4)
	Target  string   // built for this target, and run by its emulator (CrossVariants); "" for this machine
	Env     []string // with Target: the variables that the emulator needs
}

// CheckedVariants returns the three ways in which every test program is also
// built in the checked mode (SPEC §22.4): natively, and through strict C with gcc
// and with clang. A C compiler that is not installed is left out, with a note in
// the log of the test.
func CheckedVariants(t testing.TB) []Variant {
	t.Helper()
	var list []Variant
	if Native() {
		list = append(list, Variant{Name: "native-checked", Flags: []string{"-backend", "native", "-checked"}, Native: true, Checked: true})
	}
	for _, cc := range []string{"gcc", "clang"} {
		if _, err := exec.LookPath(cc); err != nil {
			t.Logf("the C compiler %s is not installed: the test programs are not built with it and -checked", cc)
			continue
		}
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
// the log of the test.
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
func Variants(t testing.TB) []Variant {
	t.Helper()
	var list []Variant
	if runtime.GOOS == "linux" && runtime.GOARCH == "amd64" {
		list = append(list,
			Variant{Name: "native", Flags: []string{"-backend", "native"}, Native: true},
			Variant{Name: "native-nosimd", Flags: []string{"-backend", "native", "-no-simd"}, Native: true, Vectors: true})
	}
	var installed []string
	for _, cc := range []string{"gcc", "clang"} {
		if _, err := exec.LookPath(cc); err != nil {
			t.Logf("the C compiler %s is not installed: the test programs are not built with it", cc)
			continue
		}
		installed = append(installed, cc)
		list = append(list,
			Variant{Name: cc, Flags: []string{"-backend", "c", "-cc", cc}},
			Variant{Name: cc + "-sanitize", Flags: []string{"-backend", "c", "-cc", cc, "-sanitize"}},
			Variant{Name: cc + "-release", Flags: []string{"-backend", "c", "-cc", cc, "-release"}})
		for _, v := range list[len(list)-3:] {
			list = append(list, Variant{Name: v.Name + "-nosimd", Flags: append(slices.Clone(v.Flags), "-no-simd"), Vectors: true})
		}
	}
	if have, err := cpu.Host(); err != nil || !have.Has(cpu.AVX2) {
		t.Logf("the processor has no avx2: the test programs with vectors are not built with -cpu avx2")
	} else {
		if len(list) > 0 && list[0].Native {
			list = append(list, Variant{Name: "native-avx2", Flags: []string{"-backend", "native", "-cpu", "avx2"}, Native: true, Vectors: true})
		}
		if len(installed) > 0 {
			list = append(list, Variant{Name: installed[0] + "-avx2", Flags: []string{"-backend", "c", "-cc", installed[0], "-cpu", "avx2"}, Vectors: true})
		}
	}
	if len(installed) > 0 && len(list) > 0 && list[0].Native {
		// The flag is for this harness: a program that uses C has that layer
		// to the system, and the others are to do the same on it.
		list = append(list, Variant{Name: nativeLibc, Flags: []string{"-backend", "native", "-layer", "libc"}})
	}
	// clang first: its thread sanitizer is part of the compiler, the one
	// of gcc is a library that is often not installed.
	for i := len(installed) - 1; i >= 0; i-- {
		cc := installed[i]
		if runsThreadSanitizer(t, cc) {
			return append(list, Variant{Name: cc + "-threads", Flags: []string{"-backend", "c", "-cc", cc, "-sanitize-threads"}, Threads: true})
		}
	}
	if len(installed) > 0 {
		t.Logf("no C compiler here builds a program that runs with -fsanitize=thread: the programs with threads are not run under the thread sanitizer")
	}
	return list
}

// NeedCC skips the test on a machine without the C compilers named, or when
// none is named, without any: gcc and clang are the ones that the compiler
// looks for.
func NeedCC(t testing.TB, names ...string) {
	t.Helper()
	if len(names) == 0 {
		for _, cc := range []string{"gcc", "clang"} {
			if _, err := exec.LookPath(cc); err == nil {
				return
			}
		}
		t.Skip("no C compiler is installed: gcc or clang is needed for this test")
	}
	for _, cc := range names {
		if _, err := exec.LookPath(cc); err != nil {
			t.Skipf("the C compiler %s is not installed", cc)
		}
	}
}

// For reports whether the test program or the package in dir is built in
// this variant: the variant of the thread sanitizer is for the
// directories that have a file "tsan", the ones with -no-simd for those that
// have a file "simd", and the native ones for those that have no file
// "skip-native".
func (v Variant) For(dir string) bool {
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

// runsThreadSanitizer reports whether the C compiler cc builds a program
// with the thread sanitizer and whether that program runs: on some
// systems the sanitizer cannot place its memory and ends the program
// before main.
func runsThreadSanitizer(t testing.TB, cc string) bool {
	t.Helper()
	dir := t.TempDir()
	src := filepath.Join(dir, "probe.c")
	if err := os.WriteFile(src, []byte("int main(void) { return 0; }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	program := filepath.Join(dir, "probe")
	if err := exec.Command(cc, "-fsanitize=thread", "-pthread", "-o", program, src).Run(); err != nil {
		return false
	}
	return exec.Command("timeout", "-k", "5", "30", program).Run() == nil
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
	if prebuilt != "" {
		if err := os.CopyFS(dir, os.DirFS(prebuilt)); err != nil {
			t.Fatal(err)
		}
	} else {
		// The validator lies beside the compiler (SPEC §22.4).
		for file, command := range map[string]string{binary: command, filepath.Join(dir, "varecheck"): validator} {
			cmd := exec.Command("go", compilerBuildArgs(cover, file, command)...)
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
	for _, name := range strings.Fields(string(list)) {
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
// whether a statement ran) when cover is true.
func compilerBuildArgs(cover bool, path, command string) []string {
	if cover {
		return []string{"build", "-cover", "-covermode=set", "-o", path, command}
	}
	return []string{"build", "-o", path, command}
}

// CompilerEnv returns the environment for a run of the compiler that
// BuildCompiler made: its cache is beside it, and not that of the user.
func CompilerEnv(compiler string) []string {
	return append(os.Environ(), "XDG_CACHE_HOME="+filepath.Join(filepath.Dir(compiler), "cache"))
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
		diffs = append(diffs, "exit code: got "+strconv.Itoa(got.Exit)+", want "+strconv.Itoa(want.Exit))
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

// needCPU skips the test when the test program in dir is not for the processor of this
// machine (its file "skip-targets"), and when the processor lacks a feature of its file
// "cpu": "aes, pclmul" (SPEC §5.4).
func needCPU(t testing.TB, dir string) {
	t.Helper()
	if why := notFor(t, dir, runtime.GOARCH); why != "" {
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
	have, err := cpu.Host()
	if err != nil {
		t.Skipf("%s needs %s, and this system does not say what its processor has: %v", dir, need, err)
	}
	if missing := need.On(runtime.GOARCH) &^ have; missing != 0 {
		t.Skipf("%s needs a processor with %s", dir, missing)
	}
}

// BuildAndRun builds the test program in dir with the compiler at the
// path given and the flags of the variant, and runs it, for at most a
// minute, with print and println sent to the standard output. A program
// that cannot be built fails the test.
func BuildAndRun(t testing.TB, compiler, dir string, v Variant) Outcome {
	t.Helper()
	if v.Target == "" {
		needCPU(t, dir)
	}
	runner, limit := Runner(t, v.Target), "60"
	if runner.Command != nil {
		limit = "600" // an emulator takes its time
	}
	program := filepath.Join(t.TempDir(), "program")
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
		cmd := exec.Command(compiler, args...)
		cmd.Env = CompilerEnv(compiler)
		if out, err := cmd.CombinedOutput(); err != nil {
			if bytes.Contains(out, []byte("."+build.TagCCNotFound+"\n")) {
				t.Skip("no C compiler is installed, and this program uses C")
			}
			t.Fatalf("varemara %s: %v\n%s", strings.Join(args, " "), err, out)
		}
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
	start := runner.Start(program)
	cmd := exec.Command("timeout", append([]string{"-k", "5", limit}, start.Args...)...)
	cmd.Env = append(append(os.Environ(), PrintFDVar), slices.Concat(runner.Env, v.Env)...)
	// A program with a profile to compare writes it next to itself.
	profile := ""
	if _, err := os.Stat(filepath.Join(dir, wantCoverFile)); err == nil {
		profile = filepath.Join(filepath.Dir(program), "cover.out")
		cmd.Env = append(cmd.Env, coverFileVar+"="+profile)
	}
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		t.Fatalf("the program of %s cannot be started: %v", dir, err)
	}
	// Wait fails for every program that does not end with 0: what the
	// program did is in its state.
	_ = cmd.Wait()
	got := Outcome{Output: stdout.Bytes(), Exit: cmd.ProcessState.ExitCode(), Stderr: stderr.Bytes()}
	if v.Target == windowsTarget {
		got.Stderr = withoutWine(got.Stderr, v.Env)
	}
	if profile != "" {
		got.Cover = readOptional(t, profile)
	}
	return got
}

// Native reports whether this machine is one that the native backend writes
// programs for.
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
// cannot be built fails the test; one that needs a feature that the processor
// lacks skips it.
func BuildProgram(t testing.TB, compiler, dir string, flags ...string) string {
	t.Helper()
	needCPU(t, dir)
	program := filepath.Join(t.TempDir(), "program")
	args := append([]string{"build", "-no-cache", "-o", program}, flags...)
	args = append(args, programFlags(t, dir)...)
	args = append(args, dir)
	cmd := exec.Command(compiler, args...)
	cmd.Env = CompilerEnv(compiler)
	if out, err := cmd.CombinedOutput(); err != nil {
		if bytes.Contains(out, []byte("."+build.TagCCNotFound+"\n")) {
			t.Skip("no C compiler is installed, and this program uses C")
		}
		t.Fatalf("varemara %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return program
}

// RunProgram is the harness for one test program that runs: it builds
// the program in dir in every variant, runs each, and compares the
// standard output with want.txt, the exit code with want.exit and the
// standard error output with want.stderr. Each variant is a subtest. The
// variant of the thread sanitizer is only for a program with a file
// "tsan"; a report of that sanitizer is text on the standard error
// output and the exit code 66, so it fails the comparison.
//
// With update set, want.txt and want.exit are first written from what
// the first variant does; the other variants are then compared with
// that. The files must be read afterwards: the harness cannot know that
// the output is right.
func RunProgram(t *testing.T, compiler, dir string, variants []Variant, update bool) {
	t.Helper()
	readAll(t, dir) // the compiler reads the program, not the test: see BuildCompiler
	if update && len(variants) > 0 {
		got := BuildAndRun(t, compiler, dir, variants[0])
		writeExpectation(t, dir, got)
	}
	want := ReadExpectation(t, dir)
	for _, v := range variants {
		if v.Checked {
			if why := uncheckedFor(v, dir); why != "" {
				t.Run(v.Name, func(t *testing.T) { t.Skip(why) })
				continue
			}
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
			for _, diff := range Compare(want, got) {
				t.Error(diff)
			}
		})
	}
}

// writeExpectation writes want.txt and want.exit of the test program in
// dir from the run got, and want.cover when the program has one. An exit code
// of 0 has no file.
func writeExpectation(t testing.TB, dir string, got Outcome) {
	t.Helper()
	if got.Cover != nil {
		if err := os.WriteFile(filepath.Join(dir, wantCoverFile), got.Cover, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, wantOutputFile), got.Output, 0o644); err != nil {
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
