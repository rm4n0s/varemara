package e2e

import (
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/testutil"
)

// compiledMark is what a program that noLink made prints.
const compiledMark = "compiled and not linked"

// noSymbols is the part of noLink and of noCompile that answers for dsymutil,
// which a build with debug information for macOS asks the C compiler for and runs
// on the program (SPEC §23.1): the answer is the script itself, which makes an empty
// directory where the debug information goes, since a program that is not linked has
// none to put together. The real tool is run by the tests of internal/build. The
// flags for the processor of the target stand in front of the question.
const noSymbols = `case " $* " in
*' -print-prog-name=dsymutil '*) echo "$0"; exit ;;
*' -oso-prepend-path '*)
	while [ "$1" != -o ]; do shift; done
	mkdir "$2"
	exit ;;
esac
`

// noLink is a C compiler that reads the C that it is given, with the flags and
// the warnings of the build, and links nothing: the program that it writes is a
// script that prints compiledMark, so that who runs it sees that the C compiler
// took the C.
func noLink(cc string) string {
	return `#!/bin/sh
` + noSymbols + `out= last=
for a in "$@"; do
	case $last in -o) out=$a ;; esac
	last=$a
done
` + cc + ` -fsyntax-only -Wno-unused-command-line-argument "$@" || exit
[ -n "$out" ] || exit 0
printf '#!/bin/sh\necho "` + compiledMark + `"\n' > "$out" && chmod +x "$out"
`
}

// noLinkCC skips the test on a system where programs are linked and run, since
// instead builds the same with every variant there, and otherwise writes noLink
// and returns its path.
func noLinkCC(t *testing.T, instead string) string {
	t.Helper()
	if testutil.HasRuntime(t) {
		t.Skipf("programs are linked and run on this system: %s builds all of these", instead)
	}
	cc := filepath.Join(t.TempDir(), "cc")
	if err := os.WriteFile(cc, []byte(noLink(testutil.AnyCC(t))), 0o755); err != nil {
		t.Fatal(err)
	}
	return cc
}

// linuxC has the test programs whose own C is written for Linux: no C compiler of
// another system takes it.
var linuxC = map[string]string{
	"20.2-layout": "addr.c compares the addresses and the numbers of the sockets of Linux (TCP_KEEPIDLE, MSG_CMSG_CLOEXEC)",
}

// needLinuxC skips the test of the program in dir on a system that is not Linux
// when its own C is for Linux.
func needLinuxC(t *testing.T, dir string) {
	t.Helper()
	if why := linuxC[filepath.Base(dir)]; why != "" && runtime.GOOS != "linux" {
		t.Skipf("the C of this program is for Linux, and this system is %s: %s", runtime.GOOS, why)
	}
}

// linuxRun has the test programs that ask Linux for something while they run which
// no other system has. Their C is compiled everywhere.
var linuxRun = map[string]string{
	"15.1-many":   "it reads how much memory it uses from /proc/self/status",
	"36.9-stacks": "it reads the ranges of its memory from /proc/self/maps",
}

// linuxOnly reports which programs need Linux to build their own C or
// to read /proc. Processor restrictions belong to each variant's target.
func linuxOnly(dir string) string {
	name := filepath.Base(dir)
	if why := linuxC[name]; why != "" {
		return why
	}
	return linuxRun[name]
}

// TestLinuxRun: the test programs and the examples that name a file of /proc are
// those of linuxRun, so that a new one is not a failure on another system only;
// and what this package says of single programs is about programs that exist.
func TestLinuxRun(t *testing.T) {
	dirs := compiledPrograms(t)
	for name, dir := range dirs {
		sources, err := filepath.Glob(filepath.Join(dir, "*.vare"))
		if err != nil {
			t.Fatal(err)
		}
		asks := slices.ContainsFunc(sources, func(s string) bool { return strings.Contains(string(readFile(t, s)), "\"/proc/") })
		if _, listed := linuxRun[filepath.Base(dir)]; asks != listed {
			t.Errorf("%s names a file of /proc: %t, and it is in linuxRun: %t", name, asks, listed)
		}
	}
	// The host and the target need not be the same processor.
	dir := dirs["24.5-other-assumed"]
	for _, tt := range []struct {
		target string
		skip   bool
	}{
		{"darwin/arm64", true},
		{"darwin/amd64", false},
	} {
		if why := testutil.SkippedOn(t, tt.target, dir); (why != "") != tt.skip {
			t.Errorf("%s on %s: skip reason %q, want skip %t", dir, tt.target, why, tt.skip)
		}
	}
	for list, names := range map[string]map[string]string{"linuxC": linuxC, "linuxRun": linuxRun, "linuxHeaders": linuxHeaders} {
		for name := range names {
			if dirs[name] == "" {
				t.Errorf("%s has %s, which is no test program", list, name)
			}
		}
	}
}

// compiledPrograms returns the directories of the test programs and of the
// examples that are programs for this machine, by their names in a test.
func compiledPrograms(t *testing.T) map[string]string {
	t.Helper()
	dirs := map[string]string{}
	for root, prefix := range map[string]string{runDir: "", examplesDir: "examples/"} {
		mains, err := filepath.Glob(filepath.Join(root, "*", "*.vare"))
		if err != nil {
			t.Fatal(err)
		}
		if len(mains) == 0 {
			t.Fatalf("no program in %s", root)
		}
		for _, main := range mains {
			dir := filepath.Dir(main)
			if _, err := os.Stat(filepath.Join(dir, "run.sh")); err != nil {
				dirs[prefix+filepath.Base(dir)] = dir
			}
		}
	}
	return dirs
}

// compileLimit is how many seconds the compiler may take for one program, with the
// C compiler that it runs: more than any takes on a loaded machine, and an end for
// one that hangs, which would hold the whole run (testutil has the same limit).
const compileLimit = 1800

// compileProgram builds the program in dir with the flags given and cc, a C
// compiler that noLink made.
func compileProgram(t *testing.T, compiler, cc, dir string, flags ...string) {
	t.Helper()
	program := filepath.Join(t.TempDir(), "program")
	args := append([]string{"build", "-no-cache", "-no-debug", "-o", program}, flags...)
	args = append(append(args, "-backend", "c", "-cc", cc), testutil.ReadFlags(t, dir)...)
	if out, err := testutil.CompilerCommand(t, compileLimit, compiler, append(args, dir)...).CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%.3000s", err, out)
	}
	if made, err := os.ReadFile(program); err != nil || !strings.Contains(string(made), compiledMark) {
		t.Errorf("the C compiler was not asked for the program: %v", err)
	}
}

// TestCompiles: where no program of Varemara can be linked yet, as on a Mac
// before step 50.2, the C compiler of the machine still takes the C of every
// test program and of every example, with the warnings of the build as errors.
// Where a program can be linked, TestRun builds and runs them all.
func TestCompiles(t *testing.T) {
	cc := noLinkCC(t, "TestRun")
	dirs := compiledPrograms(t)
	compiler := testutil.BuildCompiler(t)
	for _, name := range slices.Sorted(maps.Keys(dirs)) {
		t.Run(name, func(t *testing.T) {
			needLinuxC(t, dirs[name])
			t.Parallel()
			compileProgram(t, compiler, cc, dirs[name])
		})
	}
}

// TestCompilesVariants is TestCompiles for the C of the other variants of the
// machine, which is not all the same: the one for a sanitizer marks memory, the
// one of a release has two files when the program has functions of crypto, and
// the one without vectors has loops. It takes the programs that differ the most:
// the examples, and the test programs with vectors, with threads and with
// functions of crypto; and those of TestStrictRelease as strict C and in the
// checked mode for a release.
func TestCompilesVariants(t *testing.T) {
	cc := noLinkCC(t, "TestRun")
	variants := testutil.Variants(t)
	dirs := compiledPrograms(t)
	compiler := testutil.BuildCompiler(t)
	for _, name := range slices.Sorted(maps.Keys(dirs)) {
		dir := dirs[name]
		if !strings.HasPrefix(name, "examples/") && !hasFile(t, dir, "simd") && !hasFile(t, dir, "tsan") && !importsCrypto(t, dir) {
			continue
		}
		for _, v := range variants {
			// The first variant of each C compiler is the one of TestCompiles.
			if v.Name == "gcc" || v.Name == "clang" || v.Native || !v.For(dir) {
				continue
			}
			t.Run(name+"/"+v.Name, func(t *testing.T) {
				needLinuxC(t, dir)
				t.Parallel()
				compileProgram(t, compiler, cc, dir, v.Flags...)
			})
		}
	}
	// What TestStrictRelease and TestCheckedRelease run elsewhere.
	for _, name := range strictReleased {
		for way, flags := range map[string][]string{"strict-release": strictFlags, "checked-release": checkedFlags} {
			t.Run(name+"/"+way, func(t *testing.T) {
				t.Parallel()
				compileProgram(t, compiler, cc, dirs[name], append(slices.Clone(flags), "-release")...)
			})
		}
	}
}

// hasFile reports whether the directory has the file with the name.
func hasFile(t *testing.T, dir, name string) bool {
	t.Helper()
	_, err := os.Stat(filepath.Join(dir, name))
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return err == nil
}

// importsCrypto reports whether a source of the program in dir imports a package
// of crypto.
func importsCrypto(t *testing.T, dir string) bool {
	t.Helper()
	sources, err := filepath.Glob(filepath.Join(dir, "*.vare"))
	if err != nil {
		t.Fatal(err)
	}
	return slices.ContainsFunc(sources, func(source string) bool {
		return strings.Contains(string(readFile(t, source)), "\"crypto/")
	})
}

// TestCompilesTests is TestCompiles for the packages that TestVaremaraTests
// runs: the library, the tools, the examples and testdata/vtest. "varemara test"
// builds the program of the tests of each, and runs what noLink made of it, also
// in the checked mode.
func TestCompilesTests(t *testing.T) {
	cc := noLinkCC(t, "TestVaremaraTests")
	dirs, passing := testedPackages(t)
	compiler := testutil.BuildCompiler(t)
	for _, dir := range dirs {
		name := passing[dir]
		if name == "" {
			name = filepath.Base(dir)
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			compileTests(t, compiler, cc, dir)
			// The checked mode has no instructions of one processor (SPEC §22.4).
			if !slices.ContainsFunc(testutil.ReadFlags(t, dir), func(f string) bool { return strings.HasPrefix(f, "-cpu") }) {
				compileTests(t, compiler, cc, dir, checkedFlags...)
			}
		})
	}
}

// compileTests has "varemara test" build the program of the tests of the
// package in dir with the flags given and cc, a C compiler that noLink made, and
// run what that made of it.
func compileTests(t *testing.T, compiler, cc, dir string, flags ...string) {
	t.Helper()
	args := append([]string{"test", "-no-cache", "-no-lock"}, flags...)
	args = append(append(args, "-backend", "c", "-cc", cc), testutil.ReadFlags(t, dir)...)
	out, err := testutil.CompilerCommand(t, compileLimit, compiler, append(args, dir)...).CombinedOutput()
	if err != nil || !strings.Contains(string(out), compiledMark+"\n") {
		t.Errorf("varemara test: %v\n%.3000s", err, out)
	}
}

// otherPrograms returns the directories of the programs, and of the packages with
// tests, that other tests of this package and the scripts build, by their names
// in a test: those of the address sanitizer, of the debuggers, of the heap that
// says no, of the evidence, of the fuzzer, of the benchmarks and of the recording
// of TLS. Programs that use the Windows API belong to TestWindowsOthers.
func otherPrograms(t *testing.T) (programs, packages, windows map[string]string) {
	t.Helper()
	programs, packages, windows = map[string]string{}, map[string]string{}, map[string]string{}
	for _, root := range []string{"../../testdata/asan", "../../testdata/debug", "../../testdata/e2e", "../../testdata/coverage", "../../testdata/fuzzrun", "../../testdata/bench", "testdata"} {
		before := len(programs) + len(packages) + len(windows)
		err := filepath.WalkDir(root, func(dir string, d os.DirEntry, err error) error {
			if err != nil || !d.IsDir() {
				return err
			}
			sources, err := filepath.Glob(filepath.Join(dir, "*.vare"))
			if err != nil || len(sources) == 0 {
				return err
			}
			name := strings.TrimPrefix(filepath.ToSlash(dir), "../../testdata/")
			switch {
			case slices.ContainsFunc(sources, func(s string) bool { return strings.HasSuffix(s, "_test.vare") }):
				packages[name] = dir
			case slices.ContainsFunc(sources, func(s string) bool { return strings.Contains(string(readFile(t, s)), "\nfunc main()") }):
				if strings.HasPrefix(filepath.ToSlash(dir), windowsDir) {
					windows[name] = dir
				} else {
					programs[name] = dir
				}
			}
			return nil // what is neither is a package that others import
		})
		if err != nil {
			t.Fatal(err)
		}
		if len(programs)+len(packages)+len(windows) == before {
			t.Errorf("%s has no program and no package with tests", root)
		}
	}
	return programs, packages, windows
}

// TestCompilesOthers is TestCompilesVariants for otherPrograms, whose tests are
// skipped where no program can be linked. The programs are written as strict C
// too, and the packages with evidence.
func TestCompilesOthers(t *testing.T) {
	cc := noLinkCC(t, "the test that each belongs to")
	variants := append(testutil.Variants(t), testutil.StrictVariants(t)...)
	programs, packages, _ := otherPrograms(t)
	compiler := testutil.BuildCompiler(t)
	for _, name := range slices.Sorted(maps.Keys(packages)) {
		for way, flags := range map[string][]string{
			"evidence": {"-evidence", filepath.Join(t.TempDir(), "tests.evidence")},
			"sanitize": {"-sanitize"},
		} {
			t.Run(name+"/"+way, func(t *testing.T) {
				t.Parallel()
				compileTests(t, compiler, cc, packages[name], flags...)
			})
		}
	}
	for _, name := range slices.Sorted(maps.Keys(programs)) {
		for _, v := range variants {
			if v.Native || !v.Threads && !v.For(programs[name]) {
				continue
			}
			t.Run(name+"/"+v.Name, func(t *testing.T) {
				t.Parallel()
				compileProgram(t, compiler, cc, programs[name], v.Flags...)
			})
		}
	}
}

// TestNoLink: the C compilers that link nothing, noLink and noCompile, fail for C
// that the C compiler does not take, with the flags of the build, and write a
// program for C that it takes. noCompile looks at the C only when it is told to.
// The dsymutil that they name takes the program that they wrote.
func TestNoLink(t *testing.T) {
	cc := testutil.AnyCC(t)
	const good, warned = "int main(void) { return 0; }\n", "int main(void) { int unused; return 0; }\n"
	for _, tt := range []struct {
		name, script, c string
		fails           bool
		program         string // what the program is that the script writes
	}{
		{"noLink", noLink(cc), good, false, "#!/bin/sh\necho \"" + compiledMark + "\"\n"},
		{"noLink and a warning", noLink(cc), warned, true, ""},
		{"noCompile that looks", noCompile(cc, true), good, false, "\n"},
		{"noCompile that looks and a warning", noCompile(cc, true), warned, true, ""},
		{"noCompile that does not look", noCompile(cc, false), warned, false, "\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			script, source, program := filepath.Join(dir, "cc"), filepath.Join(dir, "program.c"), filepath.Join(dir, "program")
			for path, text := range map[string]string{script: tt.script, source: tt.c} {
				if err := os.WriteFile(path, []byte(text), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			object := filepath.Join(dir, "objects", "main", "program.c.o")
			if err := os.MkdirAll(filepath.Dir(object), 0o755); err != nil {
				t.Fatal(err)
			}
			out, err := exec.Command(script, "-Wall", "-Werror", "-c", "-o", object, source).CombinedOutput()
			if (err != nil) != tt.fails {
				t.Fatalf("the C compiler ends with %v, want a failure: %t\n%s", err, tt.fails, out)
			}
			if err == nil {
				if out, err := exec.Command(script, "-o", program, object).CombinedOutput(); err != nil {
					t.Fatalf("link: %v\n%s", err, out)
				}
			}
			made, err := os.ReadFile(program)
			if (err != nil) != tt.fails || string(made) != tt.program {
				t.Errorf("the program is %q (%v), want %q", made, err, tt.program)
			}
			// What a build for macOS does next, as bundleSymbols of internal/build.
			for i, target := range [][]string{nil, {"-arch", "arm64"}} {
				tool, err := exec.Command(script, append(target, "-print-prog-name=dsymutil")...).Output()
				if err != nil {
					t.Fatal(err)
				}
				symbols := filepath.Join(dir, fmt.Sprintf("%d.dSYM", i))
				if out, err := exec.Command(strings.TrimSpace(string(tool)), "-oso-prepend-path", dir, "-o", symbols, program).CombinedOutput(); err != nil {
					t.Errorf("%s, which the script names behind %q, for the debug information of a program that is not linked: %v\n%s", tool, target, err, out)
				}
				if info, err := os.Stat(symbols); err != nil || !info.IsDir() {
					t.Errorf("no directory for the debug information behind %q: %v", target, err)
				}
			}
		})
	}
}
