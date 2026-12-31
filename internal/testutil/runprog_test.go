package testutil

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/cpu"
	"github.com/rm4n0s/varemara/internal/obj"
)

// TestCompare checks what the harness reports for a run that is not the
// one a test program expects.
func TestCompare(t *testing.T) {
	tests := []struct {
		name string
		want Expectation
		got  Outcome
		diff []string // a part of each difference, in order
	}{
		{"as expected", Expectation{Output: []byte("a\n")}, Outcome{Output: []byte("a\n")}, nil},
		{"nothing expected, nothing done", Expectation{}, Outcome{}, nil},
		{
			"a panic as expected",
			Expectation{Output: []byte("a\n"), Exit: 2, Stderr: []string{"panic: boom"}},
			Outcome{Output: []byte("a\n"), Exit: 2, Stderr: []byte("panic: boom\n")}, nil,
		},
		{
			"lines of the standard error output among others",
			Expectation{Exit: 2, Stderr: []string{"panic: index out of range [5] with length 3", "route: main->at"}},
			Outcome{Exit: 2, Stderr: []byte("first\npanic: index out of range [5] with length 3\nroute: main->at\nlast\n")}, nil,
		},
		{
			"the start of a line, marked so",
			Expectation{Exit: 2, Stderr: []string{"panic: index out of range [..."}},
			Outcome{Exit: 2, Stderr: []byte("panic: index out of range [5] with length 3\n")}, nil,
		},
		{
			"the start of no line",
			Expectation{Exit: 2, Stderr: []string{"index out of range [..."}},
			Outcome{Exit: 2, Stderr: []byte("panic: index out of range [5] with length 3\n")},
			[]string{`standard error output: no line "index out of range [..."`},
		},
		{
			"a part of a line is not the line",
			Expectation{Exit: 2, Stderr: []string{"route: main->at"}},
			Outcome{Exit: 2, Stderr: []byte("panic: boom\nroute: main->at->deeper\n")},
			[]string{`standard error output: no line "route: main->at"`},
		},
		{"another output", Expectation{Output: []byte("a\n")}, Outcome{Output: []byte("b\n")}, []string{"standard output:\n--- got\nb\n--- want\na\n---"}},
		{"an output that nobody expects", Expectation{}, Outcome{Output: []byte("b\n")}, []string{"standard output:"}},
		{"another exit code", Expectation{Exit: 2}, Outcome{Exit: 1}, []string{"exit code: got 1, want 2"}},
		{"a program that should have ended with 0", Expectation{}, Outcome{Exit: 124}, []string{"exit code: got 124, want 0"}},
		{"memory that is never freed", Expectation{}, Outcome{Leaks: "1 leak\n"}, []string{"memory that is never freed:\n1 leak\n---"}},
		{"a program that was ended for its time", Expectation{}, Outcome{Exit: 124, Late: lateText(180, 2300*time.Millisecond, 0)}, []string{"exit code: got 124, want 0: the program was ended after 180 s, in which it had the processor for 2.3 s and the system for 0.0 s"}},
		{"a standard error output that nobody expects", Expectation{}, Outcome{Stderr: []byte("warning\n")}, []string{"standard error output: got\nwarning\n--- want nothing"}},
		{
			"a line that is missing",
			Expectation{Exit: 2, Stderr: []string{"panic: boom", "panic: other"}},
			Outcome{Exit: 2, Stderr: []byte("panic: boom\n")},
			[]string{`standard error output: no line "panic: other"`},
		},
		{
			"everything differs",
			Expectation{Output: []byte("a\n"), Exit: 2, Stderr: []string{"panic"}},
			Outcome{Output: []byte(""), Exit: 0, Stderr: []byte("")},
			[]string{"standard output:", "exit code: got 0, want 2", `no line "panic"`},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Compare(tt.want, tt.got)
			if len(got) != len(tt.diff) {
				t.Fatalf("%d differences, want %d: %q", len(got), len(tt.diff), got)
			}
			for i := range got {
				if !strings.Contains(got[i], tt.diff[i]) {
					t.Errorf("difference %d = %q, want it to contain %q", i, got[i], tt.diff[i])
				}
			}
		})
	}
}

// TestReadExpectation checks the files beside a test program: each is
// optional, and what is written from a run is read back as it was.
func TestReadExpectation(t *testing.T) {
	dir := t.TempDir()
	if got := ReadExpectation(t, dir); got.Output != nil || got.Exit != 0 || got.Stderr != nil {
		t.Errorf("a program without files expects %+v", got)
	}
	if got := programFlags(t, dir); got != nil {
		t.Errorf("a program without the file flags has the flags %q", got)
	}

	files := map[string]string{
		wantOutputFile: "one\ntwo\n",
		wantExitFile:   "2\n",
		wantStderrFile: "panic: boom\n\n  second line\n",
		flagsFile:      "-no-bounds-check\n\n  -release  \n",
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	got := ReadExpectation(t, dir)
	if string(got.Output) != "one\ntwo\n" || got.Exit != 2 {
		t.Errorf("the expectation is %q with the exit code %d", got.Output, got.Exit)
	}
	if len(got.Stderr) != 2 || got.Stderr[0] != "panic: boom" || got.Stderr[1] != "  second line" {
		t.Errorf("the lines of the standard error output are %q", got.Stderr)
	}
	if flags := programFlags(t, dir); len(flags) != 2 || flags[0] != "-no-bounds-check" || flags[1] != "-release" {
		t.Errorf("the flags are %q", flags)
	}

	// A run that ends with a code writes it; a run that ends with 0
	// takes the file away.
	writeExpectation(t, dir, wantOutputFile, Outcome{Output: []byte("x\n"), Exit: 3})
	if got := ReadExpectation(t, dir); string(got.Output) != "x\n" || got.Exit != 3 {
		t.Errorf("after an update the expectation is %q with the exit code %d", got.Output, got.Exit)
	}
	writeExpectation(t, dir, wantOutputFile, Outcome{Output: []byte("y\n")})
	if got := ReadExpectation(t, dir); string(got.Output) != "y\n" || got.Exit != 0 {
		t.Errorf("after an update the expectation is %q with the exit code %d", got.Output, got.Exit)
	}
	if _, err := os.Stat(filepath.Join(dir, wantExitFile)); !os.IsNotExist(err) {
		t.Errorf("want.exit is still there after a run that ended with 0 (err %v)", err)
	}
	writeExpectation(t, dir, wantOutputFile, Outcome{}) // no file to take away
}

// TestRunProgram runs the harness on a program of its own, from the
// source to the comparison, and with an update of the files.
func TestRunProgram(t *testing.T) {
	variants := Variants(t)
	if len(variants) == 0 {
		t.Skip("no C compiler is installed: gcc or clang is needed to build a test program")
	}
	// The native backend where there is one, three for each C compiler, the
	// native backend over the C library, then at most the one of the thread
	// sanitizer.
	// Those for programs with vectors are TestNoSIMDVariants'.
	every := slices.DeleteFunc(slices.Clone(variants), func(v Variant) bool { return v.Vectors })
	hasNative := every[0].Native
	if hasNative {
		every = every[1:]
	}
	if len(every) == 0 {
		t.Skip("no C compiler is installed")
	}
	if every[len(every)-1].Threads {
		every = every[:len(every)-1]
	}
	if hasNative {
		if last := every[len(every)-1].Name; last != "native-libc" {
			t.Errorf("the variant before the thread sanitizer is %s, want native-libc", last)
		}
		every = every[:len(every)-1]
	}
	if len(every)%3 != 0 || !strings.HasSuffix(every[1].Name, "-sanitize") || !strings.HasSuffix(every[2].Name, "-release") {
		t.Fatalf("the variants are %+v", variants)
	}
	for _, v := range every {
		if v.Threads || v.Native {
			t.Fatalf("the variant %s is not in its place: %+v", v.Name, variants)
		}
	}
	NeedRuntime(t)
	compiler := BuildCompiler(t)
	dir := t.TempDir()
	src := "// A program of the test of the harness.\npackage main\n\nfunc main() {\n\ta := [2]int{1, 2}\n\ti := 2\n\tprintln(\"before\")\n\tprintln(a[i])\n}\n"
	if err := os.WriteFile(filepath.Join(dir, "main.vare"), []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, wantStderrFile), []byte("panic: index out of range [2] with length 2\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	// The first run writes what the program does.
	RunProgram(t, compiler, dir, variants[:1], true)
	want := ReadExpectation(t, dir)
	if string(want.Output) != "before\n" || want.Exit != 2 {
		t.Fatalf("the update wrote %q and the exit code %d", want.Output, want.Exit)
	}
	// Every variant does the same.
	RunProgram(t, compiler, dir, variants, false)

	// The flags of the program reach the compiler: without the check of
	// the index, this program reads the next field of its struct and
	// ends well. (What it reads is not defined, so a test program of
	// testdata/run never does this, and only the plain build runs.)
	unchecked := t.TempDir()
	src = "package main\n\ntype pair struct {\n\tfirst  [2]int\n\tsecond [2]int\n}\n\nfunc at(p *pair, i int) int { return p.first[i] }\n\nfunc main() {\n\tp := pair{second: [2]int{7, 8}}\n\t_ = at(&p, 2)\n\tprintln(\"quiet\")\n}\n"
	if err := os.WriteFile(filepath.Join(unchecked, "main.vare"), []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(unchecked, flagsFile), []byte("-no-bounds-check\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	got := BuildAndRun(t, compiler, unchecked, variants[0])
	if diffs := Compare(Expectation{Output: []byte("quiet\n")}, got); len(diffs) != 0 {
		t.Errorf("with -no-bounds-check in the file flags: %q", diffs)
	}
	if err := os.Remove(filepath.Join(unchecked, flagsFile)); err != nil {
		t.Fatal(err)
	}
	got = BuildAndRun(t, compiler, unchecked, variants[0])
	if diffs := Compare(Expectation{Exit: 2, Stderr: []string{"panic: index out of range [2] with length 2"}}, got); len(diffs) != 0 {
		t.Errorf("without the file flags: %q", diffs)
	}
}

// TestBuildProgramForTarget checks that a build for another processor does
// not skip a program just because it cannot run on the host.
func TestBuildProgramForTarget(t *testing.T) {
	for _, target := range []string{"windows/amd64", "linux/arm64"} {
		t.Run(target, func(t *testing.T) {
			dir := t.TempDir()
			other := "arm64"
			if strings.HasSuffix(target, "/arm64") {
				other = "amd64"
			}
			if err := os.WriteFile(filepath.Join(dir, skipTargetsFile), []byte(other+": for another processor\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			built := false
			t.Run("build", func(t *testing.T) {
				BuildProgram(t, fakeCompiler(t, ":"), dir, "-debug", "-target", target)
				built = true
			})
			if !built {
				t.Errorf("skipped a build for %s on %s", target, runtime.GOARCH)
			}
		})
	}
}

// TestBuildAndRun checks what the harness does with a program, on every system,
// also where no program of Varemara runs: a script takes the place of the
// compiler, and the program that it writes is another. The program gets the
// variables of the environment, and how it ends reaches the outcome.
func TestBuildAndRun(t *testing.T) {
	const quote = "'"
	tests := []struct {
		name    string
		program string // the program, in the language of the shell, without a "'"
		cover   bool   // the directory has a file want.cover
		want    Outcome
	}{
		{"ends well", `echo out`, false, Outcome{Output: []byte("out\n")}},
		{"a panic", `echo out; echo "panic: no" >&2; exit 2`, false, Outcome{Output: []byte("out\n"), Stderr: []byte("panic: no\n"), Exit: 2}},
		{"print", `echo "$VAREMARA_PRINT_FD"`, false, Outcome{Output: []byte("1\n")}},
		{"a profile", `echo counted > "$VAREMARA_COVER_FILE"`, true, Outcome{Cover: []byte("counted\n")}},
		{"a profile that is not asked for", `echo "[$VAREMARA_COVER_FILE]"`, false, Outcome{Output: []byte("[]\n")}},
		{"a profile that is not written", `:`, true, Outcome{}},
		{"a signal", `kill -TERM $$`, false, Outcome{Exit: 143}},
		{"the code of the time limit, by itself", `exit 124`, false, Outcome{Exit: 124}},
		{"no input", `cat`, false, Outcome{}},
	}
	t.Setenv(coverFileVar, "")
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			if tt.cover {
				if err := os.WriteFile(filepath.Join(dir, wantCoverFile), nil, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.WriteFile(filepath.Join(dir, flagsFile), []byte("-of-the-program\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			// The compiler: "build -no-debug -o <program> <flags of the variant>
			// <flags of the program> <directory>".
			compiler := fakeCompiler(t, `[ "$1 $2 $3 $5 $6 $7" = "build -no-debug -o -of-the-variant -of-the-program `+dir+`" ] || { echo "$@"; exit 1; }
printf "%s\n" "#!/bin/sh" `+quote+tt.program+quote+` > "$4" && chmod +x "$4"`)
			got := buildAndRun(t, compiler, dir, Variant{Name: "fake", Flags: []string{"-of-the-variant"}})
			if !bytes.Equal(got.Output, tt.want.Output) || !bytes.Equal(got.Stderr, tt.want.Stderr) || !bytes.Equal(got.Cover, tt.want.Cover) || got.Exit != tt.want.Exit || got.Late != "" {
				t.Errorf("late: %q", got.Late)
				t.Errorf("got %q, %q, %q and the exit code %d, want %q, %q, %q and %d", got.Output, got.Stderr, got.Cover, got.Exit, tt.want.Output, tt.want.Stderr, tt.want.Cover, tt.want.Exit)
			}
		})
	}
}

// TestWASICoverProfile checks both WASI launchers when the directory of the
// test program is outside the host temporary directory.
func TestWASICoverProfile(t *testing.T) {
	for _, tool := range []string{"node", "wasmtime"} {
		t.Run(tool, func(t *testing.T) {
			bin, dir := t.TempDir(), t.TempDir()
			t.Setenv("TMPDIR", t.TempDir())
			t.Setenv("GOTMPDIR", t.TempDir())
			t.Setenv("PATH", bin)
			if err := os.WriteFile(filepath.Join(dir, wantCoverFile), nil, 0o600); err != nil {
				t.Fatal(err)
			}
			// A stand-in for the host writes the profile only if it was given
			// both the usual temporary directory and the profile directory.
			const host = `#!/bin/sh
set -eu
dirs=${VAREMARA_WASI_DIRS:-}
for arg do
    case "$arg" in --dir=*) dirs="$dirs:${arg#--dir=}" ;; esac
done
for dir in "$TMPDIR" "${VAREMARA_COVER_FILE%/*}"; do
    case ":$dirs:" in *":$dir:"*) ;; *) echo "missing $dir" >&2; exit 1 ;; esac
done
echo counted > "$VAREMARA_COVER_FILE"
`
			if err := os.WriteFile(filepath.Join(bin, tool), []byte(host), 0o755); err != nil {
				t.Fatal(err)
			}
			got := buildAndRun(t, fakeCompiler(t, `: > "$4"`), dir, Variant{Target: build.TargetWasi})
			if diffs := Compare(Expectation{Cover: []byte("counted\n")}, got); len(diffs) != 0 {
				t.Error(diffs)
			}
		})
	}
}

// TestCompilerCommand: the compiler runs with a cache that is beside it, whatever
// the user has, and with the arguments given.
func TestCompilerCommand(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", "/the/cache/of/the/user")
	compiler := fakeCompiler(t, `echo "$XDG_CACHE_HOME: $*"`)
	out, err := CompilerCommand(t, 30, compiler, "test", "a b").Output()
	if want := filepath.Join(filepath.Dir(compiler), "cache") + ": test a b\n"; err != nil || string(out) != want {
		t.Errorf("the compiler ends with %v and says %q, want %q", err, out, want)
	}
}

// TestBuildAndRunWithoutCC: a program that uses C is skipped, and does not fail,
// where the compiler finds no C compiler.
func TestBuildAndRunWithoutCC(t *testing.T) {
	skipped := false
	t.Run("program", func(t *testing.T) {
		defer func() { skipped = t.Skipped() }()
		buildAndRun(t, fakeCompiler(t, `echo "varemara: no C compiler"; echo "  route: Build->FindCC.`+build.TagCCNotFound+`"; exit 1`), t.TempDir(), Variant{Name: "fake"})
	})
	if !skipped {
		t.Error("the test of the program is not skipped")
	}
}

// TestNoMachO: only the error of the assembler for a processor whose object files for
// macOS it does not write is one, and not what is wrong with a file.
func TestNoMachO(t *testing.T) {
	said := func(meta string) string {
		return "varemara: no object file\n  route: dispatch->Build->WriteMachO." + obj.TagNotInMachO + "\n  " + meta + "\n"
	}
	for _, tt := range []struct {
		name, said string
		want       bool
	}{
		{"another processor", said("machine: 1"), true},
		{"too many sections", said("sections: 256"), false},
		{"a reference", said("symbol: machine: 1"), false},
		{"another error", "varemara: no\n  route: dispatch->Build.AsmFailed\n  machine: 1\n", false},
		{"nothing", "", false},
	} {
		if got := noMachO(tt.said); got != tt.want {
			t.Errorf("%s: %t, want %t", tt.name, got, tt.want)
		}
	}
	// The assembler itself says it in this way.
	var out bytes.Buffer
	err := obj.WriteMachO(&out, &obj.Unit{Machine: obj.ARM64})
	appErr, ok := errors.FromError(err)
	if err == nil {
		return // it writes them: the case is for nothing any more
	}
	if !ok || appErr.Tag != obj.TagNotInMachO || appErr.Metadata["machine"] == nil {
		t.Errorf("the assembler says %v for arm64", err)
	}
}

// TestSecondName: a program that removes itself runs once more under its second name.
func TestSecondName(t *testing.T) {
	program := filepath.Join(t.TempDir(), "program")
	if err := os.WriteFile(program, []byte("#!/bin/sh\nrm \"$0\"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	again := secondName(t, program)
	for _, name := range []string{program, again} {
		if out, err := exec.Command(name).CombinedOutput(); err != nil {
			t.Errorf("%v\n%s", err, out)
		}
		if _, err := os.Stat(name); err == nil {
			t.Errorf("%s did not remove itself: the test shows nothing", name)
		}
	}
}

// recorder is a test whose Fatalf keeps the message and ends its goroutine.
type recorder struct {
	testing.TB
	said string
}

func (r *recorder) Fatalf(format string, args ...any) {
	r.said = fmt.Sprintf(format, args...)
	runtime.Goexit()
}

// TestRunBuild: a build that fails says what the compiler said, and one that takes
// too long is ended with what it started and is said to be that.
func TestRunBuild(t *testing.T) {
	tests := []struct {
		name, compiler, seconds, want string
	}{
		{"builds", `echo "$1"`, "60", ""},
		{"fails", `echo "no such file"; exit 3`, "60", "varemara build x: exit status 3\nno such file\n"},
		{"hangs", `echo linking; sleep 60 & wait`, "1", "varemara build x: the build was ended after 1 s\nlinking\n"},
		{"no limit", `:`, "soon", `the time limit of a build is no number: strconv.Atoi: parsing "soon": invalid syntax`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			compiler := fakeCompiler(t, tt.compiler)
			r := &recorder{TB: t}
			start, done := time.Now(), make(chan struct{})
			go func() {
				defer close(done)
				runBuild(r, compiler, tt.seconds, []string{"build", "x"})
			}()
			<-done
			if r.said != tt.want {
				t.Errorf("the test says %q, want %q", r.said, tt.want)
			}
			if took := time.Since(start); took > 40*time.Second {
				t.Errorf("it took %v", took)
			}
		})
	}
}

// racy is a program whose two threads add to the same numbers without a lock.
// Each waits for the other behind a barrier before it adds, so that the two
// always add at the same time: a thread that has added to all 1000 numbers
// before the other has begun is no race, and the thread sanitizer says so.
const racy = `// Two threads and the same numbers, with no care taken. One goes through them
// from the front and one from the back, so that they are not at the same number
// at the same moment: the thread sanitizer does not see two uses at once.
package main

import (
	"sync/atomic"
	"thread"
)

var ready atomic.Int32

func count(n *[1000]int, back bool) cant NoNumber {
	if n == nil {
		fail NoNumber("no number to count in")
	}
	ready.Add(1)
	for ready.Load() < 2 {
	}
	for i := range n {
		if back {
			i = len(n) - 1 - i
		}
		n[i]++
	}
}

func main() {
	n := new([1000]int)
	defer free(n)
	var threads [2]*thread.Thread
	for i := 0; i < 2; i++ {
		t, err := thread.Start(func() cant {
			try count(n, i == 1)
		})
		if err != nil {
			println("no thread:", err)
			return
		}
		threads[i] = t
	}
	for i := 0; i < 2; i++ {
		if err := threads[i].Join(); err != nil {
			println(err)
		}
	}
	println("counted")
}
`

// TestNoSIMDVariants checks the variants with -no-simd: they are for the
// programs with a file "simd" only, one for each way through C and one for
// the native backend.
func TestNoSIMDVariants(t *testing.T) {
	dir := t.TempDir()
	count := func() (with, without int) {
		for _, v := range Variants(t) {
			switch {
			case v.Threads || !v.For(dir):
			case strings.HasSuffix(v.Name, "-avx2"):
				if !v.Vectors {
					t.Errorf("%s is for every program", v.Name)
				}
			case v.Vectors:
				with++
			case v.Name != "native-libc":
				without++
			}
		}
		return with, without
	}
	if with, _ := count(); with != 0 {
		t.Errorf("without the file simd: %d variants with -no-simd, want none", with)
	}
	if err := os.WriteFile(filepath.Join(dir, simdFile), []byte("This program has vectors.\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if with, without := count(); with != without {
		t.Errorf("with the file simd: %d variants with -no-simd for %d ways to build", with, without)
	}
}

// TestUncheckedFor: a program that asks for instructions of one processor or for
// another layer has no build in the checked mode, and one that the native
// backend cannot build has it through C alone. Each says why.
func TestUncheckedFor(t *testing.T) {
	native, c := Variant{Name: "native-checked", Native: true, Checked: true}, Variant{Name: "gcc-checked", Checked: true}
	for _, tt := range []struct {
		name, file, text string
		native, c        string
	}{
		{"plain", "", "", "", ""},
		{"other flags", flagsFile, "-no-fate\n", "", ""},
		{"a processor", flagsFile, "-cpu avx2\n", "-cpu", "-cpu"},
		{"a layer", flagsFile, "-layer libc\n", "-layer", "-layer"},
		{"not native", skipNativeFile, "Step 16.2\n", skipNativeFile, ""},
	} {
		dir := t.TempDir()
		if tt.file != "" {
			if err := os.WriteFile(filepath.Join(dir, tt.file), []byte(tt.text), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		for _, v := range []struct {
			variant Variant
			want    string
		}{{native, tt.native}, {c, tt.c}} {
			if got := uncheckedFor(v.variant, dir); (got == "") != (v.want == "") || !strings.Contains(got, v.want) {
				t.Errorf("%s: %s is left out for %q, want %q", tt.name, v.variant.Name, got, v.want)
			}
		}
	}
}

// TestNeedCPU checks the file "cpu": a test whose features no processor has
// together is skipped, and one without the file, or with features of this
// machine, is not.
func TestNeedCPU(t *testing.T) {
	have, err := cpu.Host()
	if err != nil {
		t.Logf("a test for what this processor has is not made: %v", err)
		have = 0
	}
	lacking := (^cpu.Features(0)).On(runtime.GOARCH) &^ have
	for _, tt := range []struct {
		name, list string
		skipped    bool
	}{
		{"none", "", false},
		{"not for this processor", "", true},
		{"not for this system", "", true},
		{"not for an emulator", "", false},
		{"what it lacks", strings.Join(lacking.Names(), ", ") + "\n", lacking != 0},
		{"this machine", strings.Join(have.Names(), ", ") + "\n", false},
		{"another kind of processor, whose features do nothing here", strings.Join((^cpu.Features(0)&^(^cpu.Features(0)).On(runtime.GOARCH)).Names(), ", ") + "\n", false},
	} {
		dir := t.TempDir()
		if tt.list != "" {
			if err := os.WriteFile(filepath.Join(dir, cpuFile), []byte(tt.list), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		if text := map[string]string{
			"not for this processor": "js: names it\n" + runtime.GOARCH + ": has another one\n",
			"not for this system":    runtime.GOOS + ": has no such file\n",
			"not for an emulator":    emulatorWord + ": has no such call\n",
		}[tt.name]; text != "" {
			if err := os.WriteFile(filepath.Join(dir, skipTargetsFile), []byte(text), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		skipped := false
		t.Run(tt.name, func(t *testing.T) {
			defer func() { skipped = t.Skipped() }()
			needCPU(t, dir)
		})
		if skipped != tt.skipped {
			t.Errorf("%s: skipped is %t, want %t", tt.name, skipped, tt.skipped)
		}
	}
}

// TestMissingCPU checks the reason that a program is not run for its processor,
// for the processors and the systems that this machine is not.
func TestMissingCPU(t *testing.T) {
	has := func(f cpu.Features) func() (cpu.Features, error) {
		return func() (cpu.Features, error) { return f, nil }
	}
	silent := func() (cpu.Features, error) { return 0, os.ErrNotExist }
	for _, tt := range []struct {
		name string
		need cpu.Features
		arch string
		host func() (cpu.Features, error)
		want string
	}{
		{"nothing", 0, "arm64", silent, ""},
		{"there", cpu.AVX2, "amd64", has(cpu.AVX2.All()), ""},
		{"an older processor", cpu.AVX2 | cpu.AES, "amd64", has(cpu.AES), "the processor of this machine has no avx2"},
		{"a feature of another architecture too", cpu.AVX2 | cpu.AES, "arm64", has(cpu.AES), ""},
		{"a feature of another architecture too, an older processor", cpu.AVX2 | cpu.AES, "arm64", has(cpu.PMULL), "the processor of this machine has no aes"},
		{"another architecture alone", cpu.AVX2, "arm64", silent, ""},
		{"a silent system", cpu.AES, "arm64", silent, "the system does not say what its processor has (file does not exist)"},
	} {
		if got := missingCPU(tt.need, tt.arch, tt.host); got != tt.want {
			t.Errorf("%s: %q, want %q", tt.name, got, tt.want)
		}
	}
}

// TestThreadVariant checks the variant of the thread sanitizer: it is
// for the programs with a file "tsan" only, and a program whose
// threads use the same memory without a lock does not pass it.
func TestThreadVariant(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "main.vare"), []byte(racy), 0o600); err != nil {
		t.Fatal(err)
	}
	plain := Variant{Name: "gcc", Flags: []string{"-cc", "gcc"}}
	threads := Variant{Name: "clang-threads", Flags: []string{"-cc", "clang", "-sanitize-threads"}, Threads: true}
	if !plain.For(dir) || threads.For(dir) {
		t.Errorf("without the file tsan: For is %t for the plain variant and %t for the one of the thread sanitizer, want true and false", plain.For(dir), threads.For(dir))
	}
	native := Variant{Name: "native", Flags: []string{"-backend", "native"}, Native: true}
	if !native.For(dir) {
		t.Errorf("without the file skip-native: For is false for the native backend")
	}
	if err := os.WriteFile(filepath.Join(dir, skipNativeFile), []byte("Step 16.2\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	libc := Variant{Name: nativeLibc, Flags: []string{"-backend", "native", "-layer", "libc"}}
	if libc.For(dir) {
		t.Errorf("with the file skip-native: For is true for the native backend with the C library")
	}
	if native.For(dir) || !plain.For(dir) {
		t.Errorf("with the file skip-native: For is %t for the native backend and %t for the other, want false and true", native.For(dir), plain.For(dir))
	}
	if err := os.WriteFile(filepath.Join(dir, tsanFile), []byte("This program starts threads.\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if !plain.For(dir) || !threads.For(dir) {
		t.Errorf("with the file tsan: For is %t for the plain variant and %t for the one of the thread sanitizer, want true and true", plain.For(dir), threads.For(dir))
	}

	variants := Variants(t)
	if len(variants) == 0 || !variants[len(variants)-1].Threads {
		t.Skip("no C compiler here builds a program that runs under the thread sanitizer")
	}
	NeedRuntime(t)
	compiler := BuildCompiler(t)
	// The plain build knows nothing of it.
	got := BuildAndRun(t, compiler, dir, variants[0])
	if diffs := Compare(Expectation{Output: []byte("counted\n")}, got); len(diffs) != 0 {
		t.Errorf("the plain build: %q", diffs)
	}
	// The thread sanitizer reports the two threads, and the program
	// ends with the code of a report. It does not see every race in every
	// run, so the program is run again, up to five times, until there is one:
	// a program that has none in five runs is not racy for it.
	want := Expectation{Output: []byte("counted\n"), Exit: 66, Stderr: []string{"WARNING: ThreadSanitizer: data race..."}}
	for attempt := 1; ; attempt++ {
		got = BuildAndRun(t, compiler, dir, variants[len(variants)-1])
		diffs := Compare(want, got)
		if len(diffs) == 0 {
			break
		}
		if attempt == 5 {
			t.Errorf("under the thread sanitizer, in %d runs: %q", attempt, diffs)
			break
		}
	}
	// So the comparison with a program that expects no report fails.
	if diffs := Compare(Expectation{Output: []byte("counted\n")}, got); len(diffs) != 2 {
		t.Errorf("a report of the thread sanitizer gives %d differences, want 2 (the exit code and the standard error output): %q", len(diffs), diffs)
	}
}

// TestCompilerBuildArgs: the compiler of the tests is built with Go's
// counters of statements only when coverage asks for them (step 27.7).
// covers: VR-1944
func TestCompilerBuildArgs(t *testing.T) {
	tests := []struct {
		name  string
		cover bool
		want  []string
	}{
		{"plain", false, []string{"build", "-o", "/tmp/v", "cmd"}},
		{"with counters", true, []string{"build", "-cover", "-covermode=set", "-o", "/tmp/v", "cmd"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := compilerBuildArgs(tt.cover, "/tmp/v", "cmd"); !slices.Equal(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

// TestCoverWrapper: the script that starts the compiler of the tests with the
// directory of the counters that scripts/coverage.sh gave, whatever GOCOVERDIR
// go test gave the test (step 27.7), runs the compiler with its arguments and
// that directory, also when the paths have spaces and quotes.
// covers: VR-1944
func TestCoverWrapper(t *testing.T) {
	tests := []struct {
		name, dir string
	}{
		{"plain", "counters"},
		{"spaces and quotes", "the counters' dir"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmp := t.TempDir()
			dir := filepath.Join(tmp, tt.dir)
			if err := os.Mkdir(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			binary := filepath.Join(tmp, "it's here", "varemara")
			if err := os.MkdirAll(filepath.Dir(binary), 0o755); err != nil {
				t.Fatal(err)
			}
			// A compiler that prints its arguments and the directory.
			if err := os.WriteFile(binary, []byte("#!/bin/sh\necho \"$GOCOVERDIR|$1|$2\"\n"), 0o755); err != nil {
				t.Fatal(err)
			}
			script := filepath.Join(tmp, "wrapper")
			if err := os.WriteFile(script, []byte(coverWrapper(dir, binary)), 0o755); err != nil {
				t.Fatal(err)
			}
			seen := map[string]bool{}
			for range 2 {
				cmd := exec.Command(script, "build", "a b")
				cmd.Env = append(os.Environ(), "GOCOVERDIR=/elsewhere")
				out, err := cmd.Output()
				if err != nil {
					t.Fatal(err)
				}
				counters, args, _ := strings.Cut(string(out), "|")
				if filepath.Dir(counters) != dir || args != "build|a b\n" {
					t.Errorf("got %q, want a counters directory under %q and arguments build and a b", out, dir)
				}
				if stat, err := os.Stat(counters); err != nil || !stat.IsDir() {
					t.Errorf("no counters directory %q: %v", counters, err)
				}
				if seen[counters] {
					t.Errorf("compiler invocations shared the counters directory %q", counters)
				}
				seen[counters] = true
			}
		})
	}
}

// TestCoverageCompilerValidator checks that the coverage wrapper and the
// validator are both available in the directory returned by BuildCompiler.
func TestCoverageCompilerValidator(t *testing.T) {
	counters := t.TempDir()
	t.Setenv(coverVariable, "1")
	t.Setenv(coverDirVariable, counters)
	t.Setenv("GOCOVERDIR", counters)
	compiler := BuildCompiler(t)
	for _, tool := range []struct {
		path, arg, want string
	}{
		{compiler, "version", "varemara "},
		{filepath.Join(filepath.Dir(compiler), "varecheck"), "-version", "varecheck "},
	} {
		t.Run(filepath.Base(tool.path), func(t *testing.T) {
			out, err := exec.Command(tool.path, tool.arg).CombinedOutput()
			if err != nil || !strings.HasPrefix(string(out), tool.want) {
				t.Errorf("%s %s: %v, output %q, want prefix %q", tool.path, tool.arg, err, out, tool.want)
			}
		})
	}
}

// TestSkippedOn: which test programs are not built for another processor, and why.
func TestSkippedOn(t *testing.T) {
	for _, tt := range []struct {
		name  string
		files map[string]string
		want  string // a part of the reason, "" for none
	}{
		{"a program for every processor", nil, ""},
		{"not for arm64", map[string]string{skipTargetsFile: "windows: names /tmp\narm64: starts itself\n"}, "starts itself"},
		{"not for Linux", map[string]string{skipTargetsFile: "linux: another system\n"}, "another system"},
		{"not for the emulator", map[string]string{skipTargetsFile: "emulator: has no such call\n"}, "has no such call"},
		{"not for others", map[string]string{skipTargetsFile: "windows: names /tmp\nriscv64: slow\n"}, ""},
		{"assembly for x86-64", map[string]string{"add_amd64.s": ""}, "assembly for amd64 alone"},
		{"one file more for x86-64", map[string]string{"add_amd64.s": "", "add_arm64.s": "", "signal_amd64.s": ""}, ""},
		{"assembly for both", map[string]string{"add_amd64.s": "", "add_arm64.s": ""}, ""},
		{"a feature of x86-64, which does nothing there", map[string]string{cpuFile: "aes, pclmul\n"}, ""},
		{"assembly for RISC-V", map[string]string{"add_riscv64.s": ""}, "assembly for riscv64 alone"},
		{"the safety profile", map[string]string{"vare.mod": "module m\nprofile safety\n"}, ""},
	} {
		dir := filesIn(t, tt.files)
		if got := SkippedOn(t, windowsTarget, dir); strings.Contains(got, "profile safety") != (tt.files["vare.mod"] != "") {
			t.Errorf("%s: left out for %q on Windows", tt.name, got)
		}
		if got := SkippedOn(t, arm64Target, dir); (got == "") != (tt.want == "") || !strings.Contains(got, tt.want) {
			t.Errorf("%s: left out for %q, want %q", tt.name, got, tt.want)
		}
	}
}

// filesIn returns a new directory with the files given.
func filesIn(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, text := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// TestSkippedOnIntel: which test programs are not built for an Intel Mac beside one with
// Apple's processor. What an emulator lacks is no reason: there is none.
func TestSkippedOnIntel(t *testing.T) {
	for _, tt := range []struct {
		name  string
		files map[string]string
		want  string // a part of the reason, "" for none
	}{
		{"a program for every processor", nil, ""},
		{"not for the emulator", map[string]string{skipTargetsFile: "emulator: has no such call\n"}, ""},
		{"not for macOS", map[string]string{skipTargetsFile: "darwin: reads /proc\n"}, "reads /proc"},
		{"not for x86-64", map[string]string{skipTargetsFile: "amd64: names pmull\n"}, "names pmull"},
		{"assembly for x86-64", map[string]string{"add_amd64.s": ""}, ""},
		{"assembly for arm64", map[string]string{"add_arm64.s": ""}, "assembly for arm64 alone"},
	} {
		if got := SkippedOn(t, intelMac, filesIn(t, tt.files)); (got == "") != (tt.want == "") || !strings.Contains(got, tt.want) {
			t.Errorf("%s: left out for %q, want %q", tt.name, got, tt.want)
		}
	}
}

// TestNotTranslated: a program that needs a feature of x86-64 that Apple's translator
// lacks is not run there, and one of arm64 does nothing for a program for x86-64.
func TestNotTranslated(t *testing.T) {
	const has = "FPU SSE4.1 SSE4.2 AES PCLMULQDQ SEGLIM64\n"
	for _, tt := range []struct {
		need cpu.Features
		has  string
		want string
	}{
		{0, has, ""},
		{cpu.AES | cpu.PCLMUL, has, ""},
		{cpu.AES | cpu.PMULL | cpu.SHA2, has, ""},
		{cpu.AES | cpu.SHA, has, "Apple's translator has no sha"},
		{cpu.AVX2, has, "Apple's translator has no avx2"},
		{cpu.AES, "FPU AESNI\n", "Apple's translator has no aes"},
	} {
		if got := notTranslated(tt.need, tt.has); got != tt.want {
			t.Errorf("%v of %q: %q, want %q", tt.need, tt.has, got, tt.want)
		}
	}
}

// TestIntelVariants: they are for a Mac with Apple's processor alone, and name the
// target.
func TestIntelVariants(t *testing.T) {
	list := IntelVariants(t)
	if len(list) > 0 && (runtime.GOOS != "darwin" || runtime.GOARCH != "arm64") {
		t.Fatalf("%s/%s has %v", runtime.GOOS, runtime.GOARCH, list)
	}
	for _, v := range list {
		if !slices.Contains(v.Flags, intelMac) || v.Target != intelMac || v.Native || v.Vectors != strings.HasSuffix(v.Name, "-nosimd") {
			t.Errorf("the variant is %+v", v)
		}
		if r := Runner(t, v.Target); r.Command != nil {
			t.Errorf("%s runs in %v, want no emulator", v.Name, r.Command)
		}
	}
}

// TestLeftOut: a program with the CPU profile is run for another processor over the
// system calls alone, since the emulator lacks what the profile asks the C library.
func TestLeftOut(t *testing.T) {
	const cpu, heap = "func main() { _ = pprof.StartCPUProfile(w) }\n", "func main() { _ = pprof.WriteHeapProfile(w) }\n"
	for _, tt := range []struct {
		v    Variant
		text string
		want string // a part of the reason, "" for none
	}{
		{Variant{Name: "native-riscv64", Native: true, Target: riscv64Target}, cpu, ""},
		{Variant{Name: "native-libc-riscv64", Target: riscv64Target}, cpu, "process_vm_readv"},
		{Variant{Name: "cc-riscv64", Target: riscv64Target}, cpu, "process_vm_readv"},
		{Variant{Name: "cc-riscv64", Target: riscv64Target}, heap, ""},
		{Variant{Name: "gcc"}, cpu, ""},
	} {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "main.vare"), []byte(tt.text), 0o600); err != nil {
			t.Fatal(err)
		}
		if parent := filepath.Dir(dir); LeftOut(t, tt.v, parent) != "" {
			t.Errorf("%s: the directory above is left out too", tt.v.Name)
		}
		if got := LeftOut(t, tt.v, dir); (got == "") != (tt.want == "") || !strings.Contains(got, tt.want) {
			t.Errorf("%s: left out for %q, want %q", tt.v.Name, got, tt.want)
		}
	}
}

// TestReadSkipTargets: what a file skip-targets has, and what is wrong with a line.
func TestReadSkipTargets(t *testing.T) {
	for _, tt := range []struct{ text, windows, riscv64, wrong string }{
		{"", "", "", ""},
		{"windows: names /tmp\n\nriscv64:its start is assembly: for x86-64\n", "names /tmp", "its start is assembly: for x86-64", ""},
		{"window: names /tmp\n", "", "", "\"window\" is no system and no processor"},
		{"linux/arm64: names /tmp\n", "", "", "\"linux/arm64\" is no system and no processor"},
		{"windows\n", "", "", "the line for windows has no reason"},
		{"windows: a\nwindows: b\n", "", "", "two lines for windows"},
	} {
		reasons, wrong := readSkipTargets([]byte(tt.text))
		if reasons["windows"] != tt.windows || reasons["riscv64"] != tt.riscv64 || (wrong == "") != (tt.wrong == "") || !strings.Contains(wrong, tt.wrong) {
			t.Errorf("%q gives %v and %q", tt.text, reasons, wrong)
		}
	}
}

// TestSkipTargetsFiles reads the file skip-targets of every test program and of
// every package with tests: a word that is no target would keep the program from
// nothing.
func TestSkipTargetsFiles(t *testing.T) {
	files, err := filepath.Glob("../../testdata/*/*/" + skipTargetsFile)
	if err != nil || len(files) < 3 {
		t.Fatalf("%d files (%v)", len(files), err)
	}
	for _, file := range files {
		text, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if reasons, wrong := readSkipTargets(text); wrong != "" || len(reasons) == 0 {
			t.Errorf("%s: %d lines, %s", file, len(reasons), wrong)
		}
	}
}

// TestCrossVariants: the test programs are built for arm64 and for RISC-V when a
// sysroot or a cross compiler for the processor is named, and the native backend has
// the C library under its programs too then.
func TestCrossVariants(t *testing.T) {
	for _, target := range []string{arm64Target, riscv64Target} {
		if targetWords("") == target {
			t.Skip("this machine is a target")
		}
		if _, err := (&build.Options{Target: target}).FindRunner("", exec.LookPath); err != nil {
			t.Skip(err)
		}
	}
	const arm64, riscv64, layer = "-backend native -target linux/arm64", "-backend native -target linux/riscv64", " -layer libc"
	both := func(name, flags string) string {
		return name + " " + flags + "; " + name + "-nosimd " + flags + " -no-simd"
	}
	nativeOf := func(cc, rv string) string { return both("native-arm64", arm64+cc) + "; native-riscv64 " + riscv64 + rv }
	variables := []string{build.SysrootVariable, crossCompilerVar, build.SysrootVariableRISCV64, crossCompilerVarRISCV64}
	for _, tt := range []struct {
		values       [4]string // of the variables
		want, native string
	}{
		{[4]string{}, "", nativeOf("", "")},
		{[4]string{"", "arm-cc"}, both("cc-arm64", "-backend c -target linux/arm64 -cc arm-cc"),
			both("native-arm64", arm64+" -cc arm-cc") + "; native-libc-arm64 " + arm64 + " -cc arm-cc" + layer + "; native-riscv64 " + riscv64},
		{[4]string{"/arm", "arm-cc"}, both("clang-arm64", "-backend c -target linux/arm64"),
			both("native-arm64", arm64) + "; native-libc-arm64 " + arm64 + layer + "; native-riscv64 " + riscv64},
		{[4]string{"", "", "", "rv-cc"}, both("cc-riscv64", "-backend c -target linux/riscv64 -cc rv-cc"),
			nativeOf("", " -cc rv-cc") + "; native-libc-riscv64 " + riscv64 + " -cc rv-cc" + layer},
		{[4]string{"", "", "/rv", "rv-cc"}, both("clang-riscv64", "-backend c -target linux/riscv64"),
			nativeOf("", "") + "; native-libc-riscv64 " + riscv64 + layer},
		{[4]string{"", "arm-cc", "", "rv-cc"}, both("cc-arm64", "-backend c -target linux/arm64 -cc arm-cc") + "; " + both("cc-riscv64", "-backend c -target linux/riscv64 -cc rv-cc"),
			both("native-arm64", arm64+" -cc arm-cc") + "; native-libc-arm64 " + arm64 + " -cc arm-cc" + layer + "; native-riscv64 " + riscv64 + " -cc rv-cc; native-libc-riscv64 " + riscv64 + " -cc rv-cc" + layer},
	} {
		for i, variable := range variables {
			t.Setenv(variable, tt.values[i])
		}
		if got := written(NativeCrossVariants(t)); got != tt.native {
			t.Errorf("with %q: natively %q, want %q", tt.values, got, tt.native)
		}
		if _, err := exec.LookPath("clang"); err != nil && tt.values[0]+tt.values[2] != "" {
			continue
		}
		if other := CrossVariants(t, "linux/other"); len(other) != 0 {
			t.Errorf("for another target there are %v", other)
		}
		if got := written(CrossVariants(t, arm64Target, riscv64Target)); got != tt.want {
			t.Errorf("with %q: %q, want %q", tt.values, got, tt.want)
		}
	}
}

// written returns the names and the flags of the variants in one line.
func written(list []Variant) string {
	var all []string
	for _, v := range list {
		all = append(all, v.Name+" "+strings.Join(v.Flags, " "))
	}
	return strings.Join(all, "; ")
}

// TestAndroidVariants: which ways there are to build a test program for Android, with
// an NDK and with a device that a program in the place of adb has.
// covers: VR-3465
func TestAndroidVariants(t *testing.T) {
	names := func() string {
		var list []string
		for _, v := range AndroidVariants(t) {
			name := v.Name
			if v.BuildOnly {
				name += " (build)"
			}
			list = append(list, name)
		}
		return strings.Join(list, ", ")
	}
	dir := t.TempDir()
	tool := func(name, text string) {
		if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte("#!/bin/sh\n"+text+"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", dir+"/tools:/bin:/usr/bin")
	t.Setenv("ANDROID_SERIAL", "")
	t.Setenv(build.SDKVariable, "")
	t.Setenv(build.NDKVariable, "")
	// Not the server that somebody uses: nothing listens there.
	t.Setenv("ANDROID_ADB_SERVER_PORT", "1")
	if got := names(); got != "" {
		t.Errorf("without an NDK: %s", got)
	}
	ndk := filepath.Join(dir, "ndk")
	tool(filepath.Join(ndk, "toolchains/llvm/prebuilt/x/bin/clang"), "exit 0")
	for _, triple := range []string{"aarch64-linux-android", "x86_64-linux-android"} {
		if err := os.MkdirAll(filepath.Join(ndk, "toolchains/llvm/prebuilt/x/sysroot/usr/lib", triple, "28"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv(build.NDKVariable, ndk)
	tool(filepath.Join(dir, "tools/qemu-aarch64-static"), "exit 0")
	adb := func(devices, answer string) {
		tool(filepath.Join(dir, "tools/adb"), "case $1 in\ndevices) echo 'List of devices attached'; printf '"+devices+"' ;;\nkill-server) touch "+dir+"/killed ;;\n*) printf '"+answer+"' ;;\nesac")
	}
	adb("", "")
	if got := names(); got != "android-static, android-arm64 (build)" {
		t.Errorf("without a device: %s", got)
	}
	if _, err := os.Stat(filepath.Join(dir, "killed")); err != nil {
		t.Errorf("the server of adb that the search started runs on: %v", err)
	}
	adb("phone\\tdevice\\n", "arm64-v8a\\n35\\n")
	if got := names(); got != "android-static, android-arm64, native-android-arm64" {
		t.Errorf("with a phone: %s", got)
	}
	adb("emulator\\tdevice\\n", "x86_64,arm64-v8a\\n37\\n")
	if got := names(); got != "android-static, android-arm64, android-amd64" {
		t.Errorf("with the emulator: %s", got)
	}

	// A program that asks for a feature that the processor of the device has not.
	list := AndroidVariants(t)
	const lacks = "this program needs a processor with avx2"
	for _, tt := range []struct {
		v      Variant
		exit   int
		stderr string
		want   string
	}{
		{list[2], 2, lacks + "\n", "on the device: " + lacks},
		{list[2], 0, lacks + "\n", ""},
		{list[2], 2, "panic: no\n", ""},
		{list[0], 2, lacks + "\n", ""},
		{Variant{}, 2, lacks + "\n", ""},
	} {
		if got := deviceLacks(tt.v, Outcome{Exit: tt.exit, Stderr: []byte(tt.stderr)}); got != tt.want {
			t.Errorf("%s, exit code %d, %q: %q, want %q", tt.v.Name, tt.exit, tt.stderr, got, tt.want)
		}
	}

	if list[0].Translated() || !list[1].Translated() || list[2].Translated() {
		t.Errorf("the emulator translates the programs of %s: %t, %s: %t, %s: %t", list[0].Name, list[0].Translated(), list[1].Name, list[1].Translated(), list[2].Name, list[2].Translated())
	}

	// Each program is for one of the two when there is no device.
	for _, tt := range []struct {
		source, file string
		static       bool
	}{
		{"package main\n\nimport \"fmt\"\n\nfunc main() { fmt.Println(\"os\") }\n", "", true},
		{"package main\n\nimport \"os\"\n\nfunc main() { os.Exit(0) }\n", "", false},
		{"package main\n\nimport (\n\t\"fmt\"\n\tclock \"time\"\n)\n\nfunc main() { fmt.Println(clock.Now()) }\n", "", false},
		{"package main\n\nfunc main() {}\n", tsanFile, false},
	} {
		program := t.TempDir()
		tool(filepath.Join(program, "main.vare"), "")
		if err := os.WriteFile(filepath.Join(program, "main.vare"), []byte(tt.source), 0o644); err != nil {
			t.Fatal(err)
		}
		if tt.file != "" {
			tool(filepath.Join(program, tt.file), "")
		}
		if static, other := (Variant{Static: true}).For(program), (Variant{NotStatic: true}).For(program); static != tt.static || other == tt.static {
			t.Errorf("%q: linked statically %v, on the device alone %v", tt.source, static, other)
		}
	}
}

// TestVariantTable checks host and cross builds even on machines without their tools.
// covers: VR-3472
func TestVariantTable(t *testing.T) {
	for _, cc := range []string{"gcc", "clang"} {
		host := hostParts{native: true, ccs: []string{cc}, avx2: true, threads: cc}
		inTable(t, host.variants())
	}
	inTable(t, NativeWindows(Variant{Target: windowsTarget, Flags: []string{"-backend", "c"}}))
	inTable(t, []Variant{
		androidVariant("android/arm64", nil),
		androidVariant("android/amd64", nil),
		{Name: "native-android-arm64", Native: true, Target: "android/arm64"},
		{Name: staticName, Target: "android/arm64", Static: true},
		{Name: "wasm", Target: build.TargetWasi},
		{Name: "clang-amd64", Target: intelMac},
		{Name: "native-libc-arm64", Target: arm64Target},
		{Name: "native-riscv64", Target: riscv64Target, Native: true},
	})
}
