package main

import (
	"bytes"
	"debug/elf"
	"debug/macho"
	stdErrors "errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/cpu"
	"github.com/rm4n0s/varemara/internal/hosttest"
	"github.com/rm4n0s/varemara/internal/testutil"
)

const buildData = "../../testdata/build/"

// TestProfileFlag: -profile safety prints the diagnostics of the profile and writes no
// program, with every command that builds one but test, whose program is not checked.
// covers: VR-1401
func TestProfileFlag(t *testing.T) {
	const program = "package main\n\nfunc main() {\n\tcontext.allocator = nil\n\tprintln(down(1))\n}\n\nfunc down(n int) int {\n\tif n == 0 {\n\t\treturn 0\n\t}\n\treturn down(n - 1)\n}\n"
	file := writeTemp(t, "down.vare", []byte(program))
	out := filepath.Join(t.TempDir(), "down")
	for _, tt := range []struct {
		args []string
		code int
		says string
	}{
		{[]string{"build", "-o", out, "-profile", "safety", file}, exitDiagnostics, "down.vare:8:6: profile safety (SP-2): recursion: down->down\n"},
		{[]string{"run", "-profile", "safety", file}, exitDiagnostics, "down.vare:8:6: profile safety (SP-2): recursion: down->down\n"},
		{[]string{"build", "-o", out, file}, exitOK, ""},
	} {
		if _, err := os.Stat(out); err == nil {
			t.Fatalf("a program was written before %v", tt.args)
		}
		var stdout, stderr bytes.Buffer
		if code := run(tt.args, &stdout, &stderr); code != tt.code {
			t.Errorf("%v: exit code %d, want %d", tt.args, code, tt.code)
		}
		if got := stderr.String(); !strings.HasSuffix(got, tt.says) || tt.says == "" && got != "" {
			t.Errorf("%v printed %q, want %q", tt.args, got, tt.says)
		}
	}
}

// TestBuildCommand runs "varemara build": the program is written to the
// file of -o, or to a file with the name of the directory, and nothing is printed.
// covers: VR-1355
func TestBuildCommand(t *testing.T) {
	if !testutil.Native() {
		openCC(t)
	}
	// start runs a program that was built.
	start := func(what, program string) {
		t.Run("run "+what, func(t *testing.T) {
			hosttest.NeedRuntime(t)
			if err := testutil.Timed(t, 20, program).Run(); err != nil {
				t.Errorf("%s: %v", what, err)
			}
		})
	}
	work := t.TempDir()
	out := filepath.Join(work, "named")
	var stdout, stderr bytes.Buffer
	if code := run([]string{"build", "-o", out, "-no-fate", "-no-simd", buildData + "app"}, &stdout, &stderr); code != exitOK {
		t.Fatalf("exit code %d: %s", code, stderr.String())
	}
	if stdout.Len() != 0 || stderr.Len() != 0 {
		t.Errorf("build printed %q and %q", stdout.String(), stderr.String())
	}
	start("the program that was built", out)

	// Without -o: the name of the directory, in the current directory.
	abs, err := filepath.Abs(buildData + "app")
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(work)
	if code := run([]string{"build", abs}, &stdout, &stderr); code != exitOK {
		t.Fatalf("exit code %d: %s", code, stderr.String())
	}
	start("the program with the name of the directory", filepath.Join(work, "app"))

	// Without a directory: the current one. One file: its name without
	// the ending.
	prog := filepath.Join(work, "hello")
	if err := os.Mkdir(prog, 0o700); err != nil {
		t.Fatal(err)
	}
	file := writeTemp(t, "single.vare", []byte("package main\n\nfunc main() {}\n"))
	if err := os.WriteFile(filepath.Join(prog, "main.vare"), []byte("package main\n\nfunc main() {}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(prog)
	if code := run([]string{"build"}, &stdout, &stderr); code != exitOK {
		t.Fatalf("exit code %d: %s", code, stderr.String())
	}
	if code := run([]string{"build", file}, &stdout, &stderr); code != exitOK {
		t.Fatalf("exit code %d: %s", code, stderr.String())
	}
	for _, name := range []string{"hello", "single"} {
		start("the program "+name, filepath.Join(prog, name))
	}
}

// TestRunCommand runs "varemara run": the exit code of the program is the
// exit code of the command, and the diagnostics of a program with a mistake go to stderr with the exit code 1.
// covers: VR-1356
func TestRunCommand(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantCode   int
		wantStderr string
	}{
		{"a program that ends well", []string{"run", buildData + "app"}, 0, ""},
		{"with flags", []string{"run", "-sanitize", "-cc", "clang", "-no-fate", buildData + "app"}, 0, ""},
		{"through C with its optimizer", []string{"run", "-release", buildData + "app"}, 0, ""},
		{"with arguments for the program", []string{"run", buildData + "app", "--", "-release", "x"}, 0, ""},
		{"arguments and no directory", []string{"run", "-backend", "c", buildData + "app", "--"}, 0, ""},
		{"a program that a check ends", []string{"run", buildData + "fails"}, 2, "panic: integer divide by zero\nroute: main\n"},
		{"without the check of the index", []string{"run", "-no-bounds-check", buildData + "bounds"}, 0, ""},
		{"with the check of the index", []string{"run", buildData + "bounds"}, 2, "panic: index out of range [2] with length 2\nroute: main->at\n"},
		{
			"a program with a mistake", []string{"run", buildData + "nomain"}, exitDiagnostics,
			"../../testdata/build/nomain/main.vare:1:9: function main is undeclared in the main package\n",
		},
		{
			"mistakes are sorted", []string{"run", "../../testdata/errors/3.3-cycle"}, exitDiagnostics,
			"../../testdata/errors/3.3-cycle/b/b.vare:3:8: import cycle: cycle/a imports cycle/b, cycle/b imports cycle/a\n" +
				"../../testdata/errors/3.3-cycle/main.vare:7:2: import cycle: cycle imports cycle\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			needCC(t, tt.args)
			if tt.wantCode != exitDiagnostics {
				needRun(t, tt.args)
			}
			var stdout, stderr bytes.Buffer
			code := run(tt.args, &stdout, &stderr)
			if code != tt.wantCode {
				t.Errorf("exit code = %d, want %d", code, tt.wantCode)
			}
			if stdout.Len() != 0 {
				t.Errorf("stdout = %q", stdout.String())
			}
			if stderr.String() != tt.wantStderr {
				t.Errorf("stderr:\n%swant:\n%s", stderr.String(), tt.wantStderr)
			}
		})
	}
}

// TestLibraryNamesOfTheCommand: without -o a library and its header have the name of the directory (SPEC §23.3).
// covers: VR-3310 VR-3316
func TestLibraryNamesOfTheCommand(t *testing.T) {
	needCC(t, []string{"build", "-backend", "c"})
	dir := filepath.Join(t.TempDir(), "tally")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.vare"), []byte("package main\n\n//vare:export one\nfunc one() int { return 1 }\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(filepath.Dir(dir))
	shared := "libtally.so"
	if runtime.GOOS == "darwin" {
		shared = "libtally.dylib"
	}
	for kind, name := range map[string]string{"static": "libtally.a", "shared": shared} {
		var stdout, stderr bytes.Buffer
		if code := run([]string{"build", "-lib", kind, "./tally"}, &stdout, &stderr); code != exitOK || stdout.Len()+stderr.Len() > 0 {
			t.Fatalf("-lib %s: exit code %d\n%s%s", kind, code, stdout.String(), stderr.String())
		}
		if _, err := os.Stat(name); err != nil {
			t.Error(err)
		}
		header, err := os.ReadFile("tally.h")
		if want := "/* Written by the Varemara compiler from tally. Do not edit. */\n#include <stdint.h>\nint64_t one(void);\n"; string(header) != want {
			t.Errorf("-lib %s: the header is\n%s%v, want\n%s", kind, header, err, want)
		}
	}
}

// TestExecFlag: run and test start the program through the command of -exec, with its arguments behind it.
// covers: VR-3303 VR-3305
func TestExecFlag(t *testing.T) {
	dir := t.TempDir()
	runner, log := filepath.Join(dir, "runner"), filepath.Join(dir, "log")
	script := "#!/bin/sh\necho \"$1 $(basename \"$2\") $3\" >>" + log + "\nshift\nexec \"$@\"\n"
	if err := os.WriteFile(runner, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"run", "-exec", runner + " -flag", buildData + "app", "--", "-release", "x"},
		{"test", "-exec", runner + " -flag", "-no-ledger", vtestData + "8.1-pass"},
	} {
		var stdout, stderr bytes.Buffer
		if code := run(args, &stdout, &stderr); code != exitOK || stderr.Len() > 0 {
			t.Errorf("%s: exit code %d\n%s%s", args, code, stdout.String(), stderr.String())
		}
	}
	got, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	if want := "-flag program -release\n-flag tests -no-ledger\n"; string(got) != want {
		t.Errorf("the runner was started with\n%swant\n%s", got, want)
	}
	var stdout, stderr bytes.Buffer
	if code := run([]string{"test", "-exec", runner, "-fuzz", "Fuzz", vtestData + "8.1-pass"}, &stdout, &stderr); code != exitError || !strings.Contains(stderr.String(), "-fuzz") {
		t.Errorf("-fuzz with -exec: exit code %d\n%s", code, stderr.String())
	}
}

// TestSysrootFlag: the directory of -sysroot goes to the C compiler for another machine, in
// every call that reads a header or links, with its path from the root of the disk. The compiler
// is a script that writes its arguments down.
// covers: VR-3302
func TestSysrootFlag(t *testing.T) {
	const target = "linux/arm64"
	if runtime.GOOS+"/"+runtime.GOARCH == target {
		t.Skip("this machine is the target")
	}
	app, err := filepath.Abs(buildData + "app")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	cc, log := filepath.Join(dir, "arm-gcc"), filepath.Join(dir, "log")
	script := "#!/bin/sh\necho \" $* \" >>" + log + "\nwhile [ $# -gt 0 ]; do\n\t[ \"$1\" != -o ] || echo program >\"$2\"\n\tshift\ndone\n"
	if err := os.WriteFile(cc, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	for _, tt := range []struct {
		flags []string
		want  string // the argument of the C compiler, or "" for none
	}{
		{[]string{"-sysroot", "root"}, " --sysroot=" + filepath.Join(dir, "root") + " "},
		{nil, ""},
	} {
		if err := os.WriteFile(log, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		var stdout, stderr bytes.Buffer
		args := slices.Concat([]string{"build", "-backend", "c", "-target", target, "-cc", cc, "-no-cache", "-o", "program"}, tt.flags, []string{app})
		if code := run(args, &stdout, &stderr); code != exitOK {
			t.Fatalf("%q: exit code %d\n%s%s", tt.flags, code, stdout.String(), stderr.String())
		}
		text, err := os.ReadFile(log)
		if err != nil {
			t.Fatal(err)
		}
		written := 0
		for line := range strings.Lines(string(text)) {
			if !strings.Contains(line, " -o ") {
				continue
			}
			written++
			if tt.want != "" && !strings.Contains(line, tt.want) || tt.want == "" && strings.Contains(line, "sysroot") {
				t.Errorf("%q: a call of the C compiler is%swant it with %q", tt.flags, line, tt.want)
			}
		}
		if written == 0 {
			t.Errorf("%q: the C compiler wrote nothing:\n%s", tt.flags, text)
		}
	}
}

// TestTagsFlag: -tags chooses files by their lines //vare:build in build, run and test, and the word test is true in the
// program of the tests alone.
// covers: VR-1407 VR-2132 VR-2133
func TestTagsFlag(t *testing.T) {
	dir := t.TempDir()
	for name, content := range map[string]string{
		"vare.mod":    "module tagged\n",
		"main.vare":   "package main\n\nimport \"os\"\n\nfunc main() { os.Exit(code) }\n",
		"plain.vare":  "//vare:build !five && !test\n\npackage main\n\nconst code = 4\n",
		"five.vare":   "//vare:build five && !test\n\npackage main\n\nconst code = 5\n",
		"test.vare":   "//vare:build test\n\npackage main\n\nconst code = 6\n",
		"a_test.vare": "package main\n\nimport \"testing\"\n\nfunc TestCode(t *testing.T) {\n\tif code != 6 {\n\t\tt.Errorf(\"%d\", code)\n\t}\n}\n",
		"b_test.vare": "//vare:build five\n\npackage main\n\nimport \"testing\"\n\nfunc TestFive(t *testing.T) { t.Errorf(\"five\") }\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	bin := filepath.Join(t.TempDir(), "program")
	for _, tt := range []struct {
		args       []string
		want       int
		wantStdout string // a part of it
	}{
		{[]string{"run", dir}, 4, ""},
		{[]string{"run", "-tags", "five", dir}, 5, ""},
		{[]string{"run", "-tags=other,five", "-backend", "c", dir}, 5, ""},
		{[]string{"build", "-tags", "five", "-o", bin, dir}, 0, ""},
		{[]string{"test", dir}, 0, "PASS\n"},
		{[]string{"test", "-tags", "five", dir}, 1, "--- FAIL: TestFive"},
	} {
		needCC(t, tt.args)
		var stdout, stderr bytes.Buffer
		if code := run(tt.args, &stdout, &stderr); code != tt.want || !strings.Contains(stdout.String(), tt.wantStdout) || stderr.Len() > 0 {
			t.Errorf("%s: exit code %d, want %d\n%s%s", tt.args, code, tt.want, stdout.String(), stderr.String())
		}
	}
	var end *exec.ExitError
	if err := exec.Command(bin).Run(); !stdErrors.As(err, &end) || end.ExitCode() != 5 {
		t.Errorf("the program ends with %v, want the exit code 5", err)
	}
}

// TestCPUFlag builds and runs a program with -cpu native: what this machine
// has, it has.
func TestCPUFlag(t *testing.T) {
	if _, err := cpu.Host(); err != nil {
		t.Skip(err)
	}
	testutil.NeedCC(t)
	args := []string{"run", "-cpu", "native", buildData + "app"}
	needRun(t, args)
	var stdout, stderr bytes.Buffer
	if code := run(args, &stdout, &stderr); code != exitOK || stderr.Len() != 0 {
		t.Errorf("exit code %d: %s", code, stderr.String())
	}
}

// TestCPUFeaturesOfTheFlag checks that -cpu takes every feature of SPEC §5.4, and that one of another kind of processor than the target's does nothing.
// The processor of a freestanding program is its own on every machine.
// covers: VR-0393 VR-0403
func TestCPUFeaturesOfTheFlag(t *testing.T) {
	x86 := cpu.SSSE3 | cpu.SSE41 | cpu.SSE42 | cpu.AVX | cpu.AVX2 | cpu.BMI2 | cpu.AES | cpu.PCLMUL | cpu.SHA
	arm := cpu.AES | cpu.PMULL | cpu.SHA2
	for _, tt := range []struct {
		list, arch string
		want       cpu.Features
	}{
		{cpu.Known(), "amd64", x86},
		{"pmull,sha2", "amd64", 0},
		{"avx2,pmull", "amd64", cpu.AVX2},
		{"aes", "amd64", cpu.AES},
		{cpu.Known(), "arm64", arm},
		{"avx2,pmull", "arm64", cpu.PMULL},
	} {
		got, err := cpuFeatures(tt.list, "linux/"+tt.arch)
		if err != nil || got != tt.want {
			t.Errorf("-cpu %s for %s: %v, %v, want %v", tt.list, tt.arch, got, err, tt.want)
		}
	}
	opts, _, err := buildFlags("build", []string{"-target", build.TargetFreestanding, "-cpu", "avx2,sha2"})
	if err != nil || opts.CPU != cpu.AVX2 {
		t.Errorf("-cpu avx2,sha2 for %s: %v, %v, want avx2", build.TargetFreestanding, opts.CPU, err)
	}
}

// otherProcessor is one that this machine does not have.
func otherProcessor() string {
	if runtime.GOARCH == "arm64" {
		return "amd64"
	}
	return "arm64"
}

// TestDebugFlags checks who writes debug information (SPEC §25.5): build does unless it is told not to, run and test do not unless they are told to.
// covers: VR-2345
func TestDebugFlags(t *testing.T) {
	tests := []struct {
		args []string
		want bool
	}{
		{[]string{"build"}, true},
		{[]string{"build", "-debug"}, true},
		{[]string{"build", "-no-debug"}, false},
		{[]string{"run"}, false},
		{[]string{"run", "-debug"}, true},
		{[]string{"run", "-no-debug"}, false},
		{[]string{"test"}, false},
		{[]string{"test", "-debug"}, true},
		{[]string{"test", "-no-debug"}, false},
	}
	for _, tt := range tests {
		opts, _, err := buildFlags(tt.args[0], tt.args[1:])
		if err != nil {
			t.Fatal(err)
		}
		if opts.Debug != tt.want {
			t.Errorf("%v: Debug = %v, want %v", tt.args, opts.Debug, tt.want)
		}
	}
}

// freeProgram is a freestanding program, which the native backend builds on
// every machine.
const freeProgram = "package main\n\nimport \"runtime\"\n\n//vare:panic\nfunc onPanic(p *runtime.Panic) {\n\tfor {\n\t}\n}\n\n//vare:export\nfunc kmain() {}\n"

// TestBuildDebugSections builds with the command: the program has the sections of a debugger by default, and none with -no-debug.
// The freestanding program is built on every machine.
// covers: VR-1410
func TestBuildDebugSections(t *testing.T) {
	free := t.TempDir()
	putFiles(t, free, map[string]string{"main.vare": freeProgram})
	programs := []struct {
		name string
		args []string
	}{
		{"hosted", []string{buildData + "app"}},
		{"freestanding", []string{"-target", "freestanding/amd64", "-entry", "kmain", free}},
	}
	for _, p := range programs {
		t.Run(p.name, func(t *testing.T) {
			if p.name == "hosted" {
				builtNative(t)
			}
			for _, tt := range []struct {
				flag string
				want bool
			}{{"-debug", true}, {"-no-debug", false}, {"", true}} {
				out := filepath.Join(t.TempDir(), "program")
				args := append([]string{"build", "-no-cache", "-o", out}, p.args...)
				if tt.flag != "" {
					args = slices.Insert(args, 1, tt.flag)
				}
				var stdout, stderr bytes.Buffer
				if code := run(args, &stdout, &stderr); code != exitOK {
					t.Fatalf("%v: exit code %d: %s", args, code, stderr.String())
				}
				if p.name == "hosted" && runtime.GOOS == "darwin" {
					f, err := macho.Open(out)
					if err != nil {
						t.Fatal(err)
					}
					if got := f.Section("__debug_line") != nil; got != tt.want {
						t.Errorf("%q: has __debug_line: %v, want %v", tt.flag, got, tt.want)
					}
					if err := f.Close(); err != nil {
						t.Fatal(err)
					}
					continue
				}
				f, err := elf.Open(out)
				if err != nil {
					t.Fatal(err)
				}
				if got := f.Section(".debug_line") != nil; got != tt.want {
					t.Errorf("%q: has .debug_line: %v, want %v", tt.flag, got, tt.want)
				}
				if err := f.Close(); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}

// TestBuildCommandErrors checks the errors of the compiler that build and
// run can end with, by their routes.
// covers: VR-1400 VR-2073 VR-3146
// covers: VR-1965 VR-1971 VR-3202 VR-3314
func TestBuildCommandErrors(t *testing.T) {
	tests := []struct {
		name      string
		args      []string
		wantTag   string
		wantRoute string
	}{
		{"build: a flag that does not exist", []string{"build", "-fast"}, tagBuildUsage, "dispatch->cmdBuild->buildFlags.BuildUsage"},
		{"build: two directories", []string{"build", "a", "b"}, tagBuildUsage, "dispatch->cmdBuild.BuildUsage"},
		{"build: a flag without its value", []string{"build", "-o"}, tagBuildUsage, "dispatch->cmdBuild->buildFlags.BuildUsage"},
		{"run: -o is a flag of build", []string{"run", "-o", "x"}, tagBuildUsage, "dispatch->cmdRun->buildFlags.BuildUsage"},
		{"run: two directories", []string{"run", "a", "b", "--", "c"}, tagBuildUsage, "dispatch->cmdRun.BuildUsage"},
		{"build: both sanitizers", []string{"build", "-sanitize", "-sanitize-threads", buildData + "app"}, tagSanitizersClash, "dispatch->cmdBuild->buildFlags.SanitizersClash"},
		{"test: both sanitizers", []string{"test", "-sanitize-threads", "-sanitize"}, tagSanitizersClash, "dispatch->cmdTest->buildFlags.SanitizersClash"},
		{"build: no such backend", []string{"build", "-backend", "llvm", buildData + "app"}, build.TagNotImplemented, "dispatch->cmdBuild->runBuild->Build.NotImplemented"},
		{"build: both -debug and -no-debug", []string{"build", "-debug", "-no-debug", buildData + "app"}, tagBuildUsage, "dispatch->cmdBuild->buildFlags.BuildUsage"},
		{"run: both -debug and -no-debug", []string{"run", "-no-debug", "-debug", buildData + "app"}, tagBuildUsage, "dispatch->cmdRun->buildFlags.BuildUsage"},
		{"build: a tag that is a word of the compiler", []string{"build", "-tags", "a,linux", buildData + "app"}, build.TagBadTags, "dispatch->cmdBuild->buildFlags->ParseTags.BadTags"},
		{"test: a tag that is no word", []string{"test", "-tags", "a b", buildData + "app"}, build.TagBadTags, "dispatch->cmdTest->buildFlags->ParseTags.BadTags"},
		{"build: no such cache", []string{"build", "-cache", "global", buildData + "app"}, tagBuildUsage, "dispatch->cmdBuild->buildFlags.BuildUsage"},
		{"build: the cache of a module that is not there", []string{"build", "-cache", "local", buildData + "none"}, build.TagModuleNotFound, "dispatch->cmdBuild->buildFlags->LocalCache->FindModule.ModuleNotFound"},
		{"build: no such layer", []string{"build", "-backend", "native", "-layer", "linux", buildData + "app"}, tagBuildUsage, "dispatch->cmdBuild->buildFlags.BuildUsage"},
		{"build: a layer for the C backend", []string{"build", "-backend", "c", "-layer", "libc", buildData + "app"}, tagBuildUsage, "dispatch->cmdBuild->buildFlags.BuildUsage"},
		{"build: a flag of the C compiler", []string{"build", "-backend", "native", "-release", buildData + "app"}, tagBackendClash, "dispatch->cmdBuild->buildFlags.BackendClash"},
		{"build: strict C natively", []string{"build", "-backend", "native", "-strict-c", buildData + "app"}, tagBackendClash, "dispatch->cmdBuild->buildFlags.BackendClash"},
		{"build: strict C for a processor", []string{"build", "-strict-c", "-cpu", "aes", buildData + "app"}, tagStrictCPUClash, "dispatch->cmdBuild->buildFlags.StrictCPUClash"},
		{"run: strict C natively", []string{"run", "-strict-c", "-backend", "native", buildData + "app"}, tagBackendClash, "dispatch->cmdRun->buildFlags.BackendClash"},
		{"build: the checked mode for a processor", []string{"build", "-checked", "-cpu", "avx2", buildData + "app"}, tagCheckedClash, "dispatch->cmdBuild->buildFlags.CheckedClash"},
		// On x86-64 there is nothing of these: the flag is refused all the same.
		{"build: the checked mode for another processor", []string{"build", "-checked", "-cpu", "pmull,sha2", buildData + "app"}, tagCheckedClash, "dispatch->cmdBuild->buildFlags.CheckedClash"},
		{"build: strict C for another processor", []string{"build", "-strict-c", "-cpu", "pmull,sha2", buildData + "app"}, tagStrictCPUClash, "dispatch->cmdBuild->buildFlags.StrictCPUClash"},
		{"build: the checked mode for a debugger", []string{"build", "-checked", "-debug", buildData + "app"}, tagCheckedClash, "dispatch->cmdBuild->buildFlags.CheckedClash"},
		{"build: a validator without the checked mode", []string{"build", "-validator", "varecheck", buildData + "app"}, tagCheckedClash, "dispatch->cmdBuild->buildFlags.CheckedClash"},
		{"build: the checked mode on Apple silicon", []string{"build", "-target", "darwin/arm64", "-checked", buildData + "app"}, build.TagNotImplemented, "dispatch->cmdBuild->runBuild->Build->Options.checkARM64.NotImplemented"},
		{"build: the checked mode without a validator", []string{"build", "-backend", "c", "-checked", "-validator", buildData + "none", buildData + "app"}, build.TagValidatorMissing, "dispatch->cmdBuild->runBuild->Build->Options.askValidator.ValidatorMissing"},
		{"build: a profile that does not exist", []string{"build", "-profile", "speed", buildData + "app"}, tagUnknownProfile, "dispatch->cmdBuild->buildFlags.UnknownProfile"},
		{"run: a feature that does not exist", []string{"run", "-cpu", "avx2,mmx3", buildData + "app"}, tagUnknownFeature, "dispatch->cmdRun->buildFlags->cpuFeatures.UnknownFeature"},
		{"run: another target", []string{"run", "-target", "plan9/mips", buildData + "app"}, build.TagUnknownTarget, "dispatch->cmdRun->Options.FindRunner->ParseTarget.UnknownTarget"},
		{"build: another target", []string{"build", "-target", "plan9/mips", buildData + "app"}, build.TagUnknownTarget, "dispatch->cmdBuild->runBuild->Build->ParseTarget.UnknownTarget"},
		{"run: no runner for the target", []string{"run", "-target", "ios/arm64", buildData + "app"}, build.TagNoRunner, "dispatch->cmdRun->Options.FindRunner.NoRunner"},
		{"test: no runner for the target", []string{"test", "-target", "ios/arm64", buildData + "app"}, build.TagNoRunner, "dispatch->cmdTest->Options.FindRunner.NoRunner"},
		{"run: a command that is not there", []string{"run", "-exec", "no-such-runner -x", buildData + "app"}, tagProgramStartFailed, "dispatch->cmdRun->runProgramWith->start.ProgramStartFailed"},
		{"build: the features of this machine for another", []string{"build", "-target", "android/" + otherProcessor(), "-cpu", "native", buildData + "app"}, tagNativeCPU, "dispatch->cmdBuild->buildFlags->cpuFeatures.NativeCPU"},
		{"build: the NDK for another system", []string{"build", "-target", "linux/arm64", "-ndk", "ndk", buildData + "app"}, tagAndroidFlags, "dispatch->cmdBuild->buildFlags->androidFlags.AndroidFlags"},
		{"run: a level of Android without a target", []string{"run", "-android-api", "30", buildData + "app"}, tagAndroidFlags, "dispatch->cmdRun->buildFlags->androidFlags.AndroidFlags"},
		{"build: a level of Android that is a name", []string{"build", "-target", "android/arm64", "-android-api", "pie", buildData + "app"}, tagAndroidLevel, "dispatch->cmdBuild->buildFlags->androidFlags.AndroidLevel"},
		{"build: a level of Android below the first", []string{"build", "-target", "android/arm64", "-android-api", "0", buildData + "app"}, tagAndroidLevel, "dispatch->cmdBuild->buildFlags->androidFlags.AndroidLevel"},
		{"build: features for a target that is none", []string{"build", "-target", "plan9/mips", "-cpu", "aes", buildData + "app"}, build.TagUnknownTarget, "dispatch->cmdBuild->buildFlags->cpuFeatures->ParseTarget.UnknownTarget"},
		{"build: no version of macOS", []string{"build", "-backend", "c", "-min-os", "monterey", buildData + "app"}, build.TagMinOSRefused, "dispatch->cmdBuild->runBuild->Build->systemFlags.MinOSRefused"},
		{"run: freestanding", []string{"run", "-target", "freestanding/amd64", buildData + "app"}, tagBuildUsage, "dispatch->cmdRun->buildFlags->freestandingFlags.BuildUsage"},
		{"build: freestanding with a sanitizer", []string{"build", "-target", "freestanding/amd64", "-sanitize", buildData + "app"}, tagBuildUsage, "dispatch->cmdBuild->buildFlags->freestandingFlags.BuildUsage"},
		{"build: an entry on an operating system", []string{"build", "-entry", "kmain", buildData + "app"}, tagBuildUsage, "dispatch->cmdBuild->buildFlags->freestandingFlags.BuildUsage"},
		{"build: an entry through C", []string{"build", "-target", "freestanding/amd64", "-backend", "c", "-entry", "kmain", buildData + "app"}, tagBuildUsage, "dispatch->cmdBuild->buildFlags->freestandingFlags.BuildUsage"},
		{"build: a base address without an entry", []string{"build", "-target", "freestanding/amd64", "-backend", "native", "-base", "0x100000", buildData + "app"}, tagBuildUsage, "dispatch->cmdBuild->buildFlags->freestandingFlags.BuildUsage"},
		{"build: a base address that is no number", []string{"build", "-target", "freestanding/amd64", "-backend", "native", "-entry", "kmain", "-base", "low", buildData + "app"}, tagBuildUsage, "dispatch->cmdBuild->buildFlags->freestandingFlags.BuildUsage"},
		{"build: a base address inside a page", []string{"build", "-target", "freestanding/amd64", "-backend", "native", "-entry", "kmain", "-base", "0x100010", buildData + "app"}, tagBuildUsage, "dispatch->cmdBuild->buildFlags->freestandingFlags.BuildUsage"},
		{"build: a library of another kind", []string{"build", "-lib", "dynamic", buildData + "app"}, tagLibrary, "dispatch->cmdBuild->buildFlags->libraryFlags.Library"},
		{"build: a checked library", []string{"build", "-lib", "static", "-checked", buildData + "app"}, tagLibrary, "dispatch->cmdBuild->buildFlags->libraryFlags.Library"},
		{"build: a library with counters", []string{"build", "-lib", "static", "-cover", buildData + "app"}, tagLibrary, "dispatch->cmdBuild->buildFlags->libraryFlags.Library"},
		{"build: a freestanding library", []string{"build", "-lib", "static", "-target", "freestanding/amd64", buildData + "app"}, tagLibrary, "dispatch->cmdBuild->buildFlags->libraryFlags.Library"},
		{"run: a library", []string{"run", "-lib", "shared", buildData + "app"}, tagBuildUsage, "dispatch->cmdRun->buildFlags.BuildUsage"},
		{"build: no such C compiler", []string{"build", "-cc", "no-such-c-compiler", "-o", filepath.Join(t.TempDir(), "x"), buildData + "app"}, build.TagCCNotFound, "dispatch->cmdBuild->runBuild->Build->Options.compiler->FindCC.CCNotFound"},
		{"run: no such directory", []string{"run", filepath.Join(t.TempDir(), "none")}, build.TagModuleNotFound, "dispatch->cmdRun->runBuild->Build->loadFor->Config.LoadProgram->Config.load->Config.findModule->FindModule.ModuleNotFound"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code, err := dispatch(tt.args, &stdout, &stderr)
			if code != exitError {
				t.Errorf("exit code = %d, want %d", code, exitError)
			}
			appErr, ok := errors.FromError(err)
			if !ok {
				t.Fatalf("expected *errors.Error, got %T: %v", err, err)
			}
			if appErr.Tag != tt.wantTag {
				t.Errorf("tag = %q, want %q", appErr.Tag, tt.wantTag)
			}
			if !appErr.HasRoute(tt.wantRoute) {
				t.Errorf("unexpected failure path: %s", appErr.Route())
			}
		})
	}

	t.Run("the diagnostics cannot be written", func(t *testing.T) {
		code, err := dispatch([]string{"build", buildData + "nomain"}, ok.writer(), fails.writer())
		appErr, isApp := errors.FromError(err)
		if code != exitError || !isApp || !appErr.HasRoute("dispatch->cmdBuild->runBuild->Diagnostics.Print.DiagnosticsWriteFailed") {
			t.Errorf("code %d, err %v", code, err)
		}
	})
}

// TestRunProgram checks how the end of a program becomes an exit code.
func TestRunProgram(t *testing.T) {
	dir := t.TempDir()
	script := func(name, body string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body+"\n"), 0o700); err != nil {
			t.Fatal(err)
		}
		return path
	}
	tests := []struct {
		name       string
		path       string
		args       []string
		wantCode   int
		wantStdout string
		wantStderr string
	}{
		{"ends with 0", script("zero", "exit 0"), nil, 0, "", ""},
		{"ends with a code", script("seven", "exit 7"), nil, 7, "", ""},
		{"prints and gets its arguments", script("echo", "echo \"$1-$2\"; echo problem >&2; exit 3"), []string{"a", "b c"}, 3, "a-b c\n", "problem\n"},
		{"killed by a signal", script("killed", "kill -9 $$"), nil, 128 + 9, "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code, err := runProgram(t.Context(), tt.path, "", tt.args, nil, &stdout, &stderr)
			if err != nil {
				t.Fatal(err)
			}
			if code != tt.wantCode || stdout.String() != tt.wantStdout || stderr.String() != tt.wantStderr {
				t.Errorf("code %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
			}
		})
	}

	_, err := runProgram(t.Context(), filepath.Join(dir, "none"), "", nil, nil, &bytes.Buffer{}, &bytes.Buffer{})
	appErr, ok := errors.FromError(err)
	if !ok || appErr.Tag != tagProgramStartFailed || !appErr.HasRoute("runProgram->runProgramWith->start.ProgramStartFailed") {
		t.Errorf("err = %v", err)
	}
	if ok && !strings.HasSuffix(appErr.Metadata["program"].(string), "none") {
		t.Errorf("metadata = %v", appErr.Metadata)
	}
}

// TestErrorOutput checks what the command prints for an error of the
// compiler: the message, the route, and the metadata in the order of its
// keys, with a value of several lines under its key.
func TestErrorOutput(t *testing.T) {
	fake := filepath.Join(t.TempDir(), "fakecc")
	script := "#!/bin/sh\necho 'program.c:1:1: error: the first line'\necho 'the second line'\nexit 1\n"
	if err := os.WriteFile(fake, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := run([]string{"build", "-cc", fake, "-o", filepath.Join(t.TempDir(), "x"), buildData + "app"}, &stdout, &stderr)
	link := "" // for macOS the function that links stands between
	if runtime.GOOS == "darwin" {
		link = "->Options.linkMac"
	}
	want := "varemara: exit status 1\n" +
		"  route: dispatch->cmdBuild->runBuild->Build" + link + "->RunCC.CCFailed\n" +
		"  cc: " + fake + "\n" +
		"  output: program.c:1:1: error: the first line\n" +
		"    the second line\n"
	if code != exitError || stderr.String() != want {
		t.Errorf("exit code %d, stderr:\n%swant:\n%s", code, stderr.String(), want)
	}

	// A writer that fails stops the output where it fails.
	for n := 0; n < 3; n++ {
		w := &limitedWriter{lines: n}
		if code := run([]string{"build", "-cc", fake, "-o", filepath.Join(t.TempDir(), "x"), buildData + "app"}, &stdout, w); code != exitError {
			t.Errorf("exit code %d with a writer that fails after %d lines", code, n)
		}
	}
}

// limitedWriter takes a number of writes and fails after them.
type limitedWriter struct{ lines int }

func (w *limitedWriter) Write(p []byte) (int, error) {
	if w.lines == 0 {
		return 0, os.ErrClosed
	}
	w.lines--
	return len(p), nil
}
