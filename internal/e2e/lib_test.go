package e2e

import (
	"bytes"
	"debug/elf"
	"debug/macho"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/hosttest"
	"github.com/rm4n0s/varemara/internal/testutil"
)

// libDir holds the libraries, one directory each: the package, the program of C
// main.c that calls it, the header want.h and what the program prints, want.txt.
const libDir = "../../testdata/lib"

// A library is built in each of these ways, and the program of C with it.
var libraryWays = []struct {
	name  string
	cc    string   // of the library through C, and of the program
	flags []string // of "varemara build"
	c     []string // of the C compiler for the program
}{
	{"native", "gcc", []string{"-backend", "native"}, nil},
	{"native-clang", "clang", []string{"-backend", "native", "-cc", "clang"}, nil},
	{"gcc", "gcc", []string{"-backend", "c", "-cc", "gcc"}, nil},
	{"clang", "clang", []string{"-backend", "c", "-cc", "clang"}, nil},
	{"gcc-release", "gcc", []string{"-cc", "gcc", "-release"}, nil},
	{"clang-release", "clang", []string{"-cc", "clang", "-release"}, nil},
	{"gcc-strict", "gcc", []string{"-cc", "gcc", "-strict-c"}, nil},
	{"clang-strict", "clang", []string{"-cc", "clang", "-strict-c"}, nil}, // a Mac has no gcc
	{"clang-sanitize", "clang", []string{"-cc", "clang", "-sanitize"}, []string{"-fsanitize=address,undefined"}},
	{"clang-threads", "clang", []string{"-cc", "clang", "-sanitize-threads"}, []string{"-fsanitize=thread"}},
}

// TestLibraries builds every library of testdata/lib, static and shared, in each
// way, compiles the program of C beside it with the header, links the two, and
// compares what the program prints: the start of a library runs once, before the
// function main of C.
// covers native: VR-3307 VR-3309 VR-3310 VR-3311 VR-3312 VR-3313 VR-3315 VR-2114
// covers c: VR-3307 VR-3309 VR-3310 VR-3311 VR-3312 VR-3313 VR-3315 VR-2114
// covers front: VR-3314
func TestLibraries(t *testing.T) {
	entries, err := os.ReadDir(libDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) < 2 {
		t.Fatalf("%d libraries in %s", len(entries), libDir)
	}
	compiler := testutil.BuildCompiler(t)
	t.Run("libraries", func(t *testing.T) {
		for _, e := range entries {
			_, name, _ := strings.Cut(e.Name(), "-") // 34.5-tally has the package tally
			for _, way := range libraryWays {
				for _, kind := range build.LibraryKinds() {
					t.Run(e.Name()+"/"+way.name+"-"+kind, func(t *testing.T) {
						t.Parallel()
						if way.flags[1] == "native" {
							testutil.NeedNative(t)
						}
						testutil.NeedCC(t, way.cc)
						tryLibrary(t, compiler, filepath.Join(libDir, e.Name()), name, kind, []string{way.cc}, way.flags, way.c, nil)
					})
				}
			}
		}
	})
}

// TestLibrariesARM64 is TestLibraries for the native backend and Linux on arm64: the
// libraries are of code that lies at any address, and the program of C calls them in
// the emulator. Where the C compiler has no shared C library, a loader in the program
// takes the place of the one of the system (testdata/e2e/arm64-library/load.c).
// covers native-arm64: VR-3346 VR-3307 VR-3309 VR-3310 VR-3311 VR-3312 VR-3313 VR-3315 VR-2114
func TestLibrariesARM64(t *testing.T) {
	native := testutil.NativeCrossVariants(t, "linux/arm64")
	testLibrariesFor(t, "linux/arm64", native[:min(1, len(native))])
}

// TestLibrariesRISCV64 is the same for Linux on RISC-V, where nothing else builds
// them through C.
// covers native-riscv64: VR-2114 VR-3307 VR-3309 VR-3310 VR-3311 VR-3312 VR-3313 VR-3315 VR-3416
func TestLibrariesRISCV64(t *testing.T) {
	native, c := testutil.NativeCrossVariants(t, "linux/riscv64"), testutil.CrossVariants(t, "linux/riscv64")
	testLibrariesFor(t, "linux/riscv64", slices.Concat(native[:min(1, len(native))], c[:min(1, len(c))]))
}

// testLibrariesFor builds the libraries for the target in the ways of the variants, and
// runs the program of C with each in the emulator.
func testLibrariesFor(t *testing.T, target string, ways []testutil.Variant) {
	t.Helper()
	cc, shared := testutil.CrossC(t, target)
	runner := testutil.Runner(t, target)
	compiler := testutil.BuildCompiler(t)
	for _, dir := range []string{"34.5-tally", "34.5-start"} {
		for _, kind := range build.LibraryKinds() {
			for _, way := range ways {
				t.Run(dir+"/"+way.Name+"/"+kind, func(t *testing.T) {
					t.Parallel()
					var link func(library string) []string
					if kind == build.LibShared && !shared {
						link = func(library string) []string { return []string{writeTables(t, library), crossLoader} }
					}
					tryLibrary(t, compiler, filepath.Join(libDir, dir), strings.TrimPrefix(dir, "34.5-"), kind, cc, way.Flags, nil, &other{target: target, runner: runner, link: link})
				})
			}
		}
	}
}

// TestLibrariesIntelMac is TestLibraries through C for a Mac with an Intel processor.
// A Mac with another one runs the program through Apple's translator, and builds the
// library and the program alone where that is not installed.
func TestLibrariesIntelMac(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skipf("the libraries are linked by the linker of macOS, and this machine is %s", runtime.GOOS)
	}
	testutil.NeedCC(t, "clang")
	testutil.NeedRuntime(t)
	const target = "darwin/amd64"
	why := hosttest.NoIntel(t)
	entries, err := os.ReadDir(libDir)
	if err != nil {
		t.Fatal(err)
	}
	compiler := testutil.BuildCompiler(t)
	t.Run("libraries", func(t *testing.T) {
		for _, e := range entries {
			_, name, _ := strings.Cut(e.Name(), "-")
			for _, way := range libraryWays {
				if way.cc != "clang" || way.flags[1] == "native" {
					continue
				}
				for _, kind := range build.LibraryKinds() {
					t.Run(e.Name()+"/"+way.name+"-"+kind, func(t *testing.T) {
						t.Parallel()
						flags := append([]string{"-target", target}, way.flags...)
						tryLibrary(t, compiler, filepath.Join(libDir, e.Name()), name, kind, []string{"clang", "-arch", "x86_64"}, flags, way.c, &other{target: target, notRun: why})
					})
				}
			}
		}
	})
}

// crossLoader is the loader of a shared library in a program without one.
const crossLoader = "../../testdata/e2e/arm64-library/load.c"

// other is what a library for another machine needs besides.
type other struct {
	target string // as -target names it
	runner build.Runner
	// link returns the files that the program is linked with in the place of the
	// library, which they load; nil when the program is linked with the library.
	link func(library string) []string
	// notRun says why the program is built and not run; "" when it is run.
	notRun string
	// beside says that the program runs in a copy of the directory with the library,
	// and looks for it there.
	beside bool
}

// writeTables writes the assembly, in a file of C, that load.c needs for the library: the names that
// it needs, and a function for each that it has.
func writeTables(t *testing.T, library string) string {
	t.Helper()
	f, err := elf.Open(library)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	symbols, err := f.DynamicSymbols()
	if err != nil {
		t.Fatal(err)
	}
	jump := "\tadrp x16, to_%[1]s\n\tldr x16, [x16, :lo12:to_%[1]s]\n\tbr x16\n"
	if f.Machine == elf.EM_RISCV {
		jump = "\tlla t1, to_%[1]s\n\tld t1, 0(t1)\n\tjr t1\n"
	}
	var have, want, text strings.Builder
	for _, s := range symbols {
		if s.Section == elf.SHN_UNDEF {
			fmt.Fprintf(&have, "\t.quad 1f, %s\n\t.pushsection .rodata\n1:\t.asciz \"%[1]s\"\n\t.popsection\n", s.Name)
			continue
		}
		fmt.Fprintf(&want, "\t.quad %#x\nto_%s:\t.quad 0\n", s.Value, s.Name)
		fmt.Fprintf(&text, "\t.global %s\n%[1]s:\n"+jump, s.Name)
	}
	name := filepath.Join(filepath.Dir(library), "tables.c")
	all := "\t.text\n" + text.String() + "\t.data\n\t.balign 8\n\t.global vr_have, vr_want\nvr_have:\n" + have.String() + "\t.quad 0, 0\nvr_want:\n" + want.String() + "\t.quad 0, 0\n"
	if err := os.WriteFile(name, []byte("__asm__("+strconv.Quote(all)+");\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return name
}

// tryLibrary builds the library name of the directory dir in one way and runs
// the program of C with it.
func tryLibrary(t *testing.T, compiler, dir, name, kind string, cc, flags, cflags []string, away *other) {
	t.Helper()
	out := t.TempDir()
	target := "" // of this machine
	if away != nil {
		target = away.target
	}
	library := filepath.Join(out, build.LibraryOutput(kind, name, target))
	cmd := exec.Command(compiler, append(append([]string{"build", "-lib", kind, "-o", library}, flags...), "./"+name)...)
	cmd.Dir, cmd.Env = dir, testutil.CompilerEnv(compiler)
	if text, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s: %v\n%s", cmd, err, text)
	}
	read := func(name string) string {
		text, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		return string(text)
	}
	header, want := read(filepath.Join(out, name+".h")), read(filepath.Join(dir, "want.h"))
	var needs []string // what the header of a static library for Windows says that a program is linked with
	if before, after, ok := strings.Cut(header, "/* Link with: "); ok && target == windowsTarget && kind == build.LibStatic {
		flags, rest, _ := strings.Cut(after, " */\n")
		header, needs = before+rest, strings.Fields(flags)
	}
	if header != want {
		t.Errorf("the header is\n%swant\n%s", header, want)
	}
	if kind == build.LibShared {
		checkSymbols(t, shownNames(t, library), want)
	}

	program := filepath.Join(out, "program")
	args := append([]string{"-std=c11", "-Wall", "-Wextra", "-Werror", "-D_GNU_SOURCE", "-pthread", "-I", out, "-o", program, filepath.Join(dir, "main.c")}, cflags...)
	if target == windowsTarget {
		// Nothing of MinGW is asked for when the program runs: only the library is shared.
		if kind == build.LibShared {
			library = filepath.Join(out, "lib"+name+".dll.a")
		}
		args = append(append(args, library), append(needs, "-static")...)
	} else if away != nil && away.link != nil {
		args = append(args, away.link(library)...)
	} else {
		args = append(args, "-L"+out, "-l"+name)
	}
	if away != nil && away.beside {
		// The directory of a device has another name.
		args = append(args, "-Wl,-rpath,.")
		away.runner = away.runner.With(out, false)
	}
	if target == windowsTarget {
		program += build.ExeExt // which gcc has put there
	} else if kind == build.LibShared {
		args = append(args, "-Wl,-rpath,"+out)
	} else {
		args = append(args, "-lm")
	}
	if text, err := exec.Command(cc[0], append(slices.Clone(cc[1:]), args...)...).CombinedOutput(); err != nil {
		t.Fatalf("%s %s: %v\n%s", strings.Join(cc, " "), strings.Join(args, " "), err, text)
	}
	if away != nil && away.notRun != "" {
		t.Skip("the library and the program were built and not run: " + away.notRun)
	}
	run := exec.Command("timeout", "-k", "5", "60", program)
	if away != nil {
		run = exec.Command("timeout", append([]string{"-k", "5", "600"}, away.runner.Start(program).Args...)...)
	}
	// The first variable: the runtime finds the environment behind arguments that a library has not.
	run.Env = append([]string{"START_LIBRARY=set", "VR_LIBRARY=" + library}, os.Environ()...)
	if away != nil {
		run.Env = append(run.Env, away.runner.Env...)
	}
	got, err := run.CombinedOutput()
	if err != nil {
		t.Errorf("the program of C: %v", err)
	}
	if target == windowsTarget {
		got = bytes.ReplaceAll(got, []byte("\r\n"), []byte("\n")) // of printf
	}
	if want := read(filepath.Join(dir, "want.txt")); string(got) != want {
		t.Errorf("the program prints\n%swant\n%s", got, want)
	}
}

// shownNames returns the names that a shared library shows: those of its symbols for
// the dynamic linker, for macOS without the _ that C puts in front of each.
func shownNames(t *testing.T, library string) []string {
	t.Helper()
	var names []string
	if strings.HasSuffix(library, ".dylib") {
		f, err := macho.Open(library)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = f.Close() }()
		if f.Symtab == nil || f.Dysymtab == nil {
			t.Fatalf("%s has no symbols", library)
		}
		first := f.Dysymtab.Iextdefsym
		for _, s := range f.Symtab.Syms[first : first+f.Dysymtab.Nextdefsym] {
			names = append(names, strings.TrimPrefix(s.Name, "_"))
		}
		return names
	}
	if strings.HasSuffix(library, ".dll") {
		return namesOfDLL(t, library)
	}
	f, err := elf.Open(library)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	symbols, err := f.DynamicSymbols()
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range symbols {
		if s.Section != elf.SHN_UNDEF {
			names = append(names, s.Name)
		}
	}
	return names
}

// checkSymbols demands that the names that a shared library shows are those of its header.
func checkSymbols(t *testing.T, got []string, header string) {
	t.Helper()
	var want []string
	for line := range strings.Lines(header) {
		if head, _, ok := strings.Cut(line, "("); ok && !strings.HasPrefix(line, "/*") {
			want = append(want, strings.TrimLeft(head[strings.LastIndexByte(head, ' ')+1:], "*"))
		}
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("the library shows %q, want %q", got, want)
	}
}

// TestLibraryReaches: a library has nothing that its exported functions and its
// start do not reach (SPEC §23.3): the function that nothing calls is in no
// symbol of the native object. And the archive has one object: a linker leaves
// one behind that nothing asks for, which the start may be.
// covers native: VR-3309 VR-3311
func TestLibraryReaches(t *testing.T) {
	testutil.NeedNative(t)
	testutil.NeedCC(t, "gcc")
	compiler, out := testutil.BuildCompiler(t), t.TempDir()
	cmd := exec.Command(compiler, "build", "-backend", "native", "-lib", "static", "-o", filepath.Join(out, "libtally.a"), "./tally")
	cmd.Dir, cmd.Env = filepath.Join(libDir, "34.5-tally"), testutil.CompilerEnv(compiler)
	if text, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, text)
	}
	data, err := os.ReadFile(filepath.Join(out, "libtally.a"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(data, []byte("main_repeat")) || bytes.Contains(data, []byte("main_notUsed")) {
		t.Error("the library has main.notUsed, or not main.repeat")
	}
	if members, err := exec.Command("ar", "t", filepath.Join(out, "libtally.a")).Output(); err != nil || string(members) != "libtally.o\n" {
		t.Errorf("the archive has %q, %v", members, err)
	}
}
