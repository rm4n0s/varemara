package e2e

import (
	"crypto/sha256"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/cgen"
	"github.com/rm4n0s/varemara/internal/testutil"
)

// strictDocs is the directory of RULES.tsv and EXCEPTIONS.md (SPEC §22.11).
const strictDocs = "../../docs/qualification/strict-c"

// TestStrictC holds the C that -strict-c writes for every test program and
// every example to the rules SC-1 to SC-12 (SPEC §22.11): a subtest for each
// rule. No check of RULES.tsv is open.
// covers: VR-1923 VR-2086
// covers c: VR-1537 VR-2070 VR-2071 VR-2074 VR-2075 VR-2076 VR-2077 VR-2078 VR-2079 VR-2080 VR-2081 VR-2082 VR-2083 VR-2084 VR-2085
// covers c: VR-2091 VR-2092 VR-2093 VR-2094 VR-3139 VR-3147 VR-3148 VR-3149 VR-3150 VR-3151
func TestStrictC(t *testing.T) {
	exceptions, numbers := holdToRules(t, strictFlags)
	// An exception that no C needs is not one: its number stands in the C of
	// some program, or it leaves EXCEPTIONS.md.
	t.Run("exceptions", func(t *testing.T) {
		for _, e := range exceptions.List {
			if e.Number == checkedException || e.Number == shownException || e.Number == hostException && len(testutil.WasmVariants(t)) == 0 {
				continue
			}
			if !numbers[e.Number] {
				t.Errorf("the C of no program has E-%d (%s, %s)", e.Number, e.Rule, e.Where)
			}
		}
	})
}

// TestCheckedC holds the C of the checked mode (SPEC §22.4) to the same rules,
// and checks that each file starts with the text that SHAPES-c.md has at its end.
// covers c: VR-1967 VR-3154 VR-3155
func TestCheckedC(t *testing.T) {
	_, numbers := holdToRules(t, checkedFlags)
	if !numbers[checkedException] {
		t.Errorf("the C of no program has E-%d", checkedException)
	}
}

// checkedException is the number of the exception that the C of the checked mode
// alone has.
const checkedException = 20

// hostException is the number of the exception that the C of a module of WebAssembly
// alone has.
const hostException = 22

// shownException is the number of the exception that only a shared library for Windows has:
// TestShownFunctions of internal/cgen reads it.
const shownException = 23

// The flags that ask for the C that the tests read.
var (
	strictFlags  = []string{"-strict-c"}
	checkedFlags = []string{"-backend", "c", "-checked"}
)

// holdToRules checks the C that the flags ask for, of every program, with a
// subtest for each rule. It returns the exceptions of EXCEPTIONS.md, and the
// numbers of the ones that the C names.
func holdToRules(t *testing.T, flags []string) (*testutil.Exceptions, map[int]bool) {
	t.Helper()
	rules, err := testutil.ReadRules(filepath.Join(strictDocs, "RULES.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	exceptions, err := testutil.ReadExceptions(filepath.Join(strictDocs, "EXCEPTIONS.md"))
	if err != nil {
		t.Fatal(err)
	}
	checks := strictChecks()
	found, numbers, programs := strictFindings(t, flags, checks, exceptions)
	for _, rule := range testutil.StrictRules() {
		t.Run(rule, func(t *testing.T) {
			if rules.Open(rule) {
				t.Errorf("%s is open in RULES.tsv", rule)
			}
			if checks[rule] == nil {
				t.Fatalf("no check of %s is written", rule)
			}
			for i, f := range found[rule] {
				if i == 20 {
					t.Errorf("and %d more", len(found[rule])-i)
					break
				}
				t.Error(f)
			}
			t.Logf("the C of %d programs", programs)
		})
	}
	return exceptions, numbers
}

// strictChecks returns the check of each rule that a test reads in the C.
func strictChecks() map[string]strictCheck {
	alone := func(check func([]testutil.CToken) []testutil.Finding) strictCheck {
		return func(p *strictProgram, i int) []testutil.Finding { return check(p.files[i].Tokens) }
	}
	whole := func(check func([]testutil.CFile, int) []testutil.Finding) strictCheck {
		return func(p *strictProgram, i int) []testutil.Finding { return check(p.files, i) }
	}
	return map[string]strictCheck{
		"SC-1":  alone(testutil.CheckPlain),
		"SC-2":  alone(testutil.CheckArithmetic),
		"SC-3":  alone(testutil.CheckReturns),
		"SC-4":  alone(testutil.CheckJumps),
		"SC-5":  alone(testutil.CheckBraces),
		"SC-6":  alone(testutil.CheckPointers),
		"SC-7":  alone(testutil.CheckConversions),
		"SC-8":  alone(testutil.CheckPreprocessor),
		"SC-9":  whole(testutil.CheckDeclarations),
		"SC-10": alone(testutil.CheckResults),
		"SC-11": func(p *strictProgram, i int) []testutil.Finding {
			return testutil.CheckLibrary(p.files, i, p.library)
		},
		"SC-12": whole(testutil.CheckNames),
	}
}

// A strictProgram is the C of a program, and what it may call.
type strictProgram struct {
	files   []testutil.CFile
	library testutil.Library
}

// A strictCheck looks at the file with the index i of the C of a program.
type strictCheck func(p *strictProgram, i int) []testutil.Finding

// A strictBuild is a program and the flags that it is built with besides
// -strict-c or -checked.
type strictBuild struct {
	dir   string
	flags []string
}

// name returns the name of the program, and the flags.
func (b strictBuild) name() string {
	return strings.Join(append([]string{filepath.Base(b.dir)}, b.flags...), " ")
}

// strictBuilds are the builds that writeStrict adds to the plain one of every
// program: the C of a build with a sanitizer, and of a release with functions of
// crypto, which is two files, is not all the same; and the kernel is a program
// without a C library, whose counters have more names than one. Where clang builds
// modules of WebAssembly, the C of a program and, but for the checked mode, which has
// no library, of a library for a page is read too.
func strictBuilds(t *testing.T, flags []string) []strictBuild {
	t.Helper()
	list := []strictBuild{
		{filepath.Join(examplesDir, "kernel"), []string{"-target", "freestanding/amd64", "-backend", "c"}},
		{filepath.Join(examplesDir, "kernel"), []string{"-target", "freestanding/amd64", "-backend", "c", "-cover"}},
		{filepath.Join(examplesDir, "threads"), []string{"-sanitize"}},
		{filepath.Join(examplesDir, "threads"), []string{"-sanitize-threads"}},
		{filepath.Join(runDir, "21.10-rsa"), []string{"-release"}},
	}
	if len(testutil.WasmVariants(t)) > 0 {
		list = append(list, strictBuild{filepath.Join(runDir, "46.1-word"), []string{"-target", build.TargetWasi}})
		if !slices.Contains(flags, "-checked") {
			list = append(list, strictBuild{webDir, []string{"-target", build.TargetPage, "-lib", "shared"}})
		}
	}
	return list
}

// module reports whether the build makes a module of WebAssembly.
func (b strictBuild) module() bool {
	return slices.Contains(b.flags, build.TargetWasi) || slices.Contains(b.flags, build.TargetPage)
}

// ownExterns returns the functions of C and of assembly that the program in dir
// asks for itself (//vare:extern, SPEC §14.1).
func ownExterns(dir string) (map[string]bool, error) {
	own := map[string]bool{}
	err := filepath.WalkDir(dir, func(path string, _ os.DirEntry, err error) error {
		if err != nil || filepath.Ext(path) != ".vare" {
			return err
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for name := range externsOf(string(src)) {
			own[name] = true
		}
		return nil
	})
	return own, err
}

// externsOf returns the names in C of the functions with //vare:extern of a
// source file.
func externsOf(src string) map[string]bool {
	names := map[string]bool{}
	for _, m := range externLine.FindAllStringSubmatch(src, -1) {
		if m[1] == "" {
			m[1] = m[2]
		}
		names[m[1]] = true
	}
	return names
}

// addHost adds what the C of a module of WebAssembly calls and does not define: the
// functions that the runtime asks the host for (//vare:import, SPEC §14.6), under
// their names in C, and the instructions of clang.
func addHost(own map[string]bool) error {
	files, err := filepath.Glob("../../std/runtime/*.vare")
	if err != nil {
		return err
	}
	for _, file := range files {
		src, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		for _, m := range importLine.FindAllStringSubmatch(string(src), -1) {
			own["runtime_"+m[1]] = true
		}
	}
	for _, name := range testutil.WasmInstructions() {
		own[name] = true
	}
	return nil
}

var importLine = regexp.MustCompile(`(?m)^//vare:import +\S+ +\S+\n(?://.*\n)*func (\w+)`)

var externLine = regexp.MustCompile(`(?m)^//vare:extern *([\w$]*)\n(?://.*\n)*func (\w+)`)

// writtenC has the files of C that the backend writes. What else -keep leaves
// belongs to the program or to the C that it uses (SPEC §14.2).
var writtenC = map[string]bool{"program.c": true, "threads.c": true, "crypto.c": true}

// noCompile is a C compiler that links nothing: the C of a test program is read
// here, and TestRun compiles it. Where TestRun runs no program, check is set, and
// cc looks at the C on the way, with the flags and the warnings of the build. What
// the build asks of the headers that a program uses goes to the C compiler cc.
func noCompile(cc string, check bool) string {
	look := ""
	if check {
		look = cc + ` -fsyntax-only -Wno-unused-command-line-argument "$@" || exit
`
	}
	return `#!/bin/sh
` + noSymbols + `out= last= ours=
for a in "$@"; do
	case $last in -o) out=$a ;; esac
	case $a in */objects/*.c.o|*program.c|*threads.c|*crypto.c|*program.o|*threads.o|*crypto.o) ours=1 ;; esac
	last=$a
done
[ -n "$ours" ] || exec ` + cc + ` "$@"
` + look + `[ -z "$out" ] || echo > "$out"
`
}

// readerCC writes noCompile and returns its path.
func readerCC(t *testing.T) string {
	t.Helper()
	cc := filepath.Join(t.TempDir(), "cc")
	if err := os.WriteFile(cc, []byte(noCompile(testutil.AnyCC(t), !testutil.HasRuntime(t))), 0o755); err != nil {
		t.Fatal(err)
	}
	return cc
}

// strictCC returns the C compiler for a test that builds a program and reads the
// C of it: a real one, but on a system where the program cannot be linked the
// one of readerCC.
func strictCC(t *testing.T) string {
	t.Helper()
	if testutil.HasRuntime(t) {
		return testutil.AnyCC(t)
	}
	t.Log("the C is read and checked by the C compiler, and nothing is linked: this system has no runtime of Varemara yet")
	return readerCC(t)
}

// tidyOnPurpose has the test programs that do on purpose what a check of
// clang-tidy looks for: the check, and what the program does.
var tidyOnPurpose = map[string]struct{ check, why string }{
	"3.4-extern":     {"bugprone-unchecked-string-to-number-conversion", "it calls atof"},
	"5.1-c-warnings": {"clang-analyzer-core.StackAddressEscape", "it returns the address of a variable through unsafe.Pointer"},
	"17.2-registers": {"clang-analyzer-core.CallAndMessage", "it reads one byte of a packed struct, which the analyzer does not follow"},
}

// TestStrictTidy runs clang-tidy over the C of the same programs, with the
// checks of the rows of kind "tidy" in RULES.tsv, and fails for whatever it
// finds. The analyzer goes less deep than it would by itself: the 600 programs
// have the library in common, and one of them would take minutes.
// covers c: VR-2087 VR-2088 VR-2089
func TestStrictTidy(t *testing.T) {
	tidy, err := exec.LookPath("clang-tidy")
	if err != nil {
		t.Skip("clang-tidy is not installed: nothing but the tests and the C compilers reads the C of -strict-c")
	}
	rules, err := testutil.ReadRules(filepath.Join(strictDocs, "RULES.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	version, err := exec.Command(tidy, "--version").Output()
	if err != nil {
		t.Fatal(err)
	}
	args := []string{"--quiet", "--config={}", "--checks=" + rules.Tidy()}
	for _, arg := range []string{"-Xclang", "-analyzer-config", "-Xclang", "mode=shallow", "-Xclang", "-analyzer-config", "-Xclang", "max-nodes=4000"} {
		args = append(args, "--extra-arg="+arg)
	}
	var found []string
	purpose := map[string]bool{}
	var mu sync.Mutex
	programs := writeStrict(t, strictFlags, func(t *testing.T, b strictBuild, keep string) {
		meant, isMeant := tidyOnPurpose[b.name()]
		files, err := testutil.ReadC(keep)
		if err != nil {
			t.Fatal(err)
		}
		for _, unit := range files {
			file := unit.Name
			if !strings.HasSuffix(file, ".c") || !writtenC[file] && !strings.Contains(file, "/") {
				continue
			}
			path := filepath.Join(keep, file)
			if _, err := os.Stat(path); err != nil {
				continue // the program has no such file
			}
			as := append(slices.Clone(args), path, "--", "-I", keep, "-std=c11", "-fno-builtin", "-w")
			if b.module() {
				as = append(as, "--target=wasm32")
			}
			out, err := testutil.Timed(t, 900, tidy, as...).Output()
			if err != nil {
				t.Errorf("clang-tidy: %v\n%.2000s", err, out)
			}
			for _, m := range tidyFinding.FindAllStringSubmatch(string(out), -1) {
				mu.Lock()
				if isMeant && strings.HasSuffix(m[1], "["+meant.check+"]") {
					purpose[b.name()] = true
				} else {
					found = append(found, b.name()+": "+file+m[1])
				}
				mu.Unlock()
			}
		}
	})
	for name, meant := range tidyOnPurpose {
		if !purpose[name] {
			t.Errorf("%s has no finding of %s any more (%s)", name, meant.check, meant.why)
		}
	}
	slices.Sort(found)
	for i, f := range found {
		if i == 20 {
			t.Errorf("and %d more", len(found)-i)
			break
		}
		t.Error(f)
	}
	t.Logf("clang-tidy %s: the C of %d programs, %d findings", regexp.MustCompile(`[0-9]+(\.[0-9]+)+`).Find(version), programs, len(found))
}

// tidyFinding is a line of clang-tidy with a finding, from the number of the
// line of the C on. The lines below it show the code, and what led there.
var tidyFinding = regexp.MustCompile(`(?m)^[^\n]*\.c(:\d+:\d+: (?:warning|error): [^\n]*)$`)

// strictFindings runs the checks over the C of every program (writeStrict), and
// returns what each found, sorted, the numbers of the exceptions that the C
// names, and how many programs there are. A line that names an exception from
// the rule is passed over.
func strictFindings(t *testing.T, flags []string, checks map[string]strictCheck, exceptions *testutil.Exceptions) (found map[string][]string, numbers map[int]bool, programs int) {
	t.Helper()
	hosted := map[string]bool{}
	for _, name := range exceptions.Library {
		hosted[name] = true
	}
	found, numbers = map[string][]string{}, map[int]bool{}
	var mu sync.Mutex
	programs = writeStrict(t, flags, func(t *testing.T, b strictBuild, keep string) {
		files, err := testutil.ReadC(keep)
		if err != nil {
			t.Fatal(err)
		}
		if slices.Contains(flags, "-checked") {
			startsWithHead(t, keep, b.module())
		}
		p := &strictProgram{files: slices.DeleteFunc(files, func(f testutil.CFile) bool { return !writtenC[f.Name] && !strings.Contains(f.Name, "/") })}
		if p.library.Own, err = ownExterns(b.dir); err != nil {
			t.Fatal(err)
		}
		switch {
		case b.module():
			if err := addHost(p.library.Own); err != nil {
				t.Fatal(err)
			}
		case !slices.Contains(b.flags, "-target"):
			p.library.Hosted = hosted
		}
		for i, f := range p.files {
			for rule, check := range checks {
				excused, named := exceptions.Excused(f.Tokens, rule)
				var list []string
				for _, x := range check(p, i) {
					if !excused[x.Line] {
						list = append(list, fmt.Sprintf("%s: %s:%d: %s", b.name(), f.Name, x.Line, x.Text))
					}
				}
				mu.Lock()
				found[rule] = append(found[rule], list...)
				maps.Copy(numbers, named)
				mu.Unlock()
			}
		}
	})
	for _, list := range found {
		slices.Sort(list)
	}
	return found, numbers, programs
}

// startsWithHead checks that the files that the checked mode wrote for a program
// start with the text of cgen.CheckedHead. Behind it stand the types, or in a module
// what check/c asks for there.
func startsWithHead(t *testing.T, keep string, module bool) {
	t.Helper()
	head := cgen.CheckedHead()
	if text, err := os.ReadFile(filepath.Join(keep, "support/base.h")); err == nil {
		_, body, ok := strings.Cut(string(text), "\n")
		_, body, defined := strings.Cut(body, "\n")
		if !ok || !defined || !strings.HasPrefix(body, head) || !module && body != head+"\n#endif\n" {
			t.Error("wrong guarded checked head")
		}
		return
	} else if !os.IsNotExist(err) {
		t.Fatal(err)
	}
	if !module {
		head += "\n/* Types. */\n"
	}
	for _, name := range []string{"program.c", "crypto.c"} {
		code, err := os.ReadFile(filepath.Join(keep, name))
		if os.IsNotExist(err) && name == "crypto.c" {
			continue // the program has one file
		}
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(string(code), head) {
			t.Errorf("%s does not start with the text that SHAPES-c.md has", name)
		}
	}
}

// writeStrict writes the C of every program of testdata/run and of every
// example with the flags given (-strict-c or -checked), and of the builds of strictBuilds, and calls read
// with the directory that has it, in a subtest for each build. They run side by
// side; writeStrict returns when all are done, with the number of programs.
func writeStrict(t *testing.T, flags []string, read func(t *testing.T, b strictBuild, keep string)) int {
	t.Helper()
	cc := readerCC(t)
	moduleCC := filepath.Join(t.TempDir(), "clang")
	if err := os.WriteFile(moduleCC, []byte(noCompile("clang", false)), 0o755); err != nil {
		t.Fatal(err)
	}
	compiler := testutil.BuildCompiler(t)
	builds := strictBuilds(t, flags)
	var dirs []string
	for _, root := range []string{runDir, examplesDir} {
		mains, err := filepath.Glob(filepath.Join(root, "*", "*.vare"))
		if err != nil {
			t.Fatal(err)
		}
		for _, main := range mains {
			dir := filepath.Dir(main)
			if _, err := os.Stat(filepath.Join(dir, "run.sh")); err != nil && !slices.Contains(dirs, dir) && testutil.IsProgram(t, dir) {
				dirs = append(dirs, dir)
				builds = append(builds, strictBuild{dir: dir})
			}
		}
	}
	t.Run("programs", func(t *testing.T) {
		for _, b := range builds {
			t.Run(b.name(), func(t *testing.T) {
				needLinuxC(t, b.dir)
				t.Parallel()
				keep := t.TempDir()
				// Strict rules and clang-tidy read the same generated C. Only
				// share a completed -keep directory within this invocation.
				var saved string
				if root := os.Getenv("VAREMARA_TEST_STRICT"); root != "" && slices.Equal(flags, strictFlags) {
					saved = filepath.Join(root, fmt.Sprintf("%x", sha256.Sum256([]byte(b.dir+"\x00"+strings.Join(b.flags, "\x00")))))
					if _, err := os.Stat(saved); err == nil {
						read(t, b, saved)
						return
					} else if !os.IsNotExist(err) {
						t.Fatal(err)
					}
				}
				reader := cc
				if b.module() {
					reader = moduleCC
				}
				args := slices.Concat([]string{"build"}, flags, []string{"-no-cache", "-cc", reader, "-keep", keep, "-o", filepath.Join(t.TempDir(), "program")}, b.flags)
				out, err := testutil.CompilerCommand(t, compileLimit, compiler, append(args, b.dir)...).CombinedOutput()
				if err != nil {
					t.Fatalf("build: %v\n%s", err, out)
				}
				if saved != "" {
					if err := os.CopyFS(saved, os.DirFS(keep)); err != nil {
						t.Fatal(err)
					}
				}
				read(t, b, keep)
			})
		}
	})
	return len(dirs) + 1 // and the kernel
}

// TestStrictLibrary: the list of the functions of the C library in EXCEPTIONS.md
// has the ones that the library of Varemara declares for a program that stands on
// it, and the ones of threads.c, each once and in the order of their names.
func TestStrictLibrary(t *testing.T) {
	exceptions, err := testutil.ReadExceptions(filepath.Join(strictDocs, "EXCEPTIONS.md"))
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	files := []string{
		"../../std/c/c.vare", "../../std/c/errno_nonwindows.vare", "../../std/net/lookup_darwin.vare", "../../std/net/unixsock_darwin.vare",
		"../../std/crypto/x509/root_darwin.vare",
	}
	for _, layer := range []string{"*_libc.vare", "*_libc_linux.vare", "*_libc_darwin*.vare"} {
		found, err := filepath.Glob("../../std/runtime/" + layer)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, found...)
	}
	for _, file := range files {
		src, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		maps.Copy(names, externsOf(string(src)))
	}
	for _, name := range regexp.MustCompile(`pthread_\w+\(`).FindAllString(cgen.Threads, -1) {
		names[strings.TrimSuffix(name, "(")] = true
	}
	maps.DeleteFunc(names, func(name string, _ bool) bool { return strings.HasPrefix(name, "vr_") })
	want := slices.Sorted(maps.Keys(names))
	if !slices.Equal(exceptions.Library, want) {
		t.Errorf("EXCEPTIONS.md lists\n%q\nwant\n%q", exceptions.Library, want)
	}
}

// TestReadStrictC: the C that -strict-c and -keep leave of a program with
// vectors and of one with threads is read by testutil.ReadC, every
// token of it, and has the function main of the program.
func TestReadStrictC(t *testing.T) {
	cc := strictCC(t)
	compiler := testutil.BuildCompiler(t)
	for _, dir := range []string{filepath.Join(examplesDir, "simd-sum"), filepath.Join(examplesDir, "threads")} {
		t.Run(filepath.Base(dir), func(t *testing.T) {
			t.Parallel()
			keep := t.TempDir()
			out, err := testutil.CompilerCommand(t, compileLimit, compiler, "build", "-strict-c", "-cc", cc, "-keep", keep, "-o", filepath.Join(t.TempDir(), "program"), dir).CombinedOutput()
			if err != nil {
				t.Fatalf("build: %v\n%s", err, out)
			}
			files, err := testutil.ReadC(keep)
			if appErr, ok := errors.FromError(err); ok {
				t.Fatalf("%s: %v", appErr.Message, appErr.Metadata)
			} else if err != nil {
				t.Fatal(err)
			}
			found := false
			for _, f := range files {
				for i, tok := range f.Tokens[:max(0, len(f.Tokens)-1)] {
					found = found || tok.Kind == testutil.CIdent && tok.Text == "main_main" && f.Tokens[i+1].Text == "("
				}
			}
			if !found {
				t.Errorf("the C has no function main_main")
			}
		})
	}
}

// TestStrictGuide: the function in C that docs/GUIDE.md shows is the one that
// -strict-c writes for the program above it.
func TestStrictGuide(t *testing.T) {
	cc := strictCC(t)
	guide, err := os.ReadFile("../../docs/GUIDE.md")
	if err != nil {
		t.Fatal(err)
	}
	blocks := regexp.MustCompile("(?s)\n### Strict C\n.*?\n```vare\n(.*?\n)```.*?\n```c\n(.*?\n)```\n").FindSubmatch(guide)
	if blocks == nil {
		t.Fatal("the guide has no section Strict C with a program and its C")
	}
	dir, keep := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "main.vare"), blocks[1], 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := testutil.CompilerCommand(t, compileLimit, testutil.BuildCompiler(t), "build", "-strict-c", "-cc", cc, "-keep", keep, "-o", filepath.Join(t.TempDir(), "program"), dir).CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	code, err := os.ReadFile(filepath.Join(keep, "main/main.c"))
	if err != nil {
		t.Fatal(err)
	}
	code = regexp.MustCompile(`(?m)^ *#line .*\n`).ReplaceAll(code, nil)
	if !strings.Contains(string(code), "\n"+string(blocks[2])) {
		t.Errorf("the C of the program does not have the function of the guide:\n%s", blocks[2])
	}
}

// strictReleased are the test programs that TestStrictRelease builds.
var strictReleased = []string{"21.10-rsa", "28.3-limits"}

// TestStrictRelease: strict C is also built with the optimizer, by gcc and by
// clang, in a program with a file crypto.c, which has helper functions of its
// own, and in one that takes the arithmetic to its limits; it prints what it
// prints otherwise. (TestRun builds every program as strict C without the
// optimizer.)
func TestStrictRelease(t *testing.T) { releases(t, strictFlags) }

// TestCheckedRelease is the same for the C of the checked mode (SPEC §22.4).
func TestCheckedRelease(t *testing.T) { releases(t, checkedFlags) }

// releases builds the two programs with -release and the flags given, and runs
// them.
func releases(t *testing.T, flags []string) {
	testutil.NeedRuntime(t)
	compiler := testutil.BuildCompiler(t)
	for _, name := range strictReleased {
		for _, cc := range []string{"gcc", "clang"} {
			t.Run(name+"/"+cc, func(t *testing.T) {
				testutil.NeedCC(t, cc)
				t.Parallel()
				dir := filepath.Join(runDir, name)
				program := filepath.Join(t.TempDir(), "program")
				if out, err := testutil.CompilerCommand(t, compileLimit, compiler, slices.Concat([]string{"build"}, flags, []string{"-release", "-no-cache", "-cc", cc, "-o", program, dir})...).CombinedOutput(); err != nil {
					t.Fatalf("build: %v\n%s", err, out)
				}
				got, err := testutil.Timed(t, 60, program).Output()
				if err != nil {
					t.Fatal(err)
				}
				want, err := os.ReadFile(filepath.Join(dir, "want.txt"))
				if err != nil {
					t.Fatal(err)
				}
				if string(got) != string(want) {
					t.Errorf("the program prints something else than want.txt:\n%.2000s", got)
				}
			})
		}
	}
}

// TestEndlessLoop: a loop that never ends does not end (SPEC §7.1), also where C11
// lets a C compiler take the end of it for granted (6.8.5, paragraph 6). clang -O2
// left this one out of strict C.
// covers native: VR-3153
// covers native-arm64: VR-3153
// covers c: VR-3153
func TestEndlessLoop(t *testing.T) {
	testutil.NeedRuntime(t)
	compiler := testutil.BuildCompiler(t)
	dir := t.TempDir()
	const text = "package main\n\n// The number stays odd.\nfunc spin(p *int) int {\n\tn := *p\n\tfor n != 0 {\n\t\tn = n*3 | 1\n\t}\n\treturn n\n}\n\nfunc main() {\n\tx := 5\n\tprintln(spin(&x))\n}\n"
	if err := os.WriteFile(filepath.Join(dir, "main.vare"), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	ways := [][]string{{"-backend", "native"}, {"-backend", "native", "-checked"}}
	for _, cc := range []string{"gcc", "clang"} {
		ways = append(ways, []string{"-backend", "c", "-cc", cc, "-release"}, []string{"-cc", cc, "-strict-c"}, []string{"-cc", cc, "-strict-c", "-release"},
			[]string{"-backend", "c", "-cc", cc, "-checked"}, []string{"-backend", "c", "-cc", cc, "-checked", "-release"})
	}
	t.Run("native-arm64", func(t *testing.T) {
		t.Parallel()
		runner := testutil.Runner(t, "linux/arm64")
		endless(t, compiler, dir, []string{"-backend", "native", "-target", "linux/arm64"}, 5, runner.Command)
	})
	for _, flags := range ways {
		t.Run(strings.Join(flags, " "), func(t *testing.T) {
			t.Parallel()
			if flags[1] == "native" {
				testutil.NeedNative(t)
			}
			if i := slices.Index(flags, "-cc"); i >= 0 {
				testutil.NeedCC(t, flags[i+1])
			}
			endless(t, compiler, dir, flags, 2, nil)
		})
	}
}

// endless builds the program in dir and fails the test when it ends within the seconds. An
// emulator stands in front of a program for another machine.
func endless(t *testing.T, compiler, dir string, flags []string, seconds int, emulator []string) {
	t.Helper()
	program := filepath.Join(t.TempDir(), "program")
	args := append([]string{"build", "-no-cache", "-o", program}, flags...)
	if out, err := testutil.CompilerCommand(t, compileLimit, compiler, append(args, dir)...).CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	words := append(slices.Clone(emulator), program)
	cmd := testutil.Timed(t, seconds, words[0], words[1:]...)
	out, _ := cmd.CombinedOutput()
	if !testutil.TimedOut(cmd.ProcessState) || len(out) > 0 {
		t.Errorf("the loop ends: %v, %q", cmd.ProcessState, out)
	}
}
