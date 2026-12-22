package e2e

import (
	"bytes"
	"debug/elf"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/build"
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
	{"clang-sanitize", "clang", []string{"-cc", "clang", "-sanitize"}, []string{"-fsanitize=address,undefined"}},
	{"clang-threads", "clang", []string{"-cc", "clang", "-sanitize-threads"}, []string{"-fsanitize=thread"}},
}

// TestLibraries builds every library of testdata/lib, static and shared, in each
// way, compiles the program of C beside it with the header, links the two, and
// compares what the program prints: the start of a library runs once, before the
// function main of C.
// covers: VR-3307 VR-3309 VR-3310 VR-3311 VR-3312 VR-3313 VR-3315 VR-2114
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
						testutil.NeedCC(t, way.cc)
						if way.flags[1] == "native" && !testutil.Native() {
							t.Skip("the native backend does not write libraries for this machine")
						}
						tryLibrary(t, compiler, filepath.Join(libDir, e.Name()), name, kind, way.cc, way.flags, way.c)
					})
				}
			}
		}
	})
}

// tryLibrary builds the library name of the directory dir in one way and runs
// the program of C with it.
func tryLibrary(t *testing.T, compiler, dir, name, kind, cc string, flags, cflags []string) {
	t.Helper()
	out := t.TempDir()
	library := filepath.Join(out, build.LibraryOutput(kind, name))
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
	if header != want {
		t.Errorf("the header is\n%swant\n%s", header, want)
	}
	if kind == build.LibShared {
		checkSymbols(t, library, want)
	}

	program := filepath.Join(out, "program")
	args := append([]string{"-std=c11", "-Wall", "-Wextra", "-Werror", "-D_GNU_SOURCE", "-pthread", "-I", out, "-o", program, filepath.Join(dir, "main.c")}, cflags...)
	args = append(args, "-L"+out, "-l"+name)
	if kind == build.LibShared {
		args = append(args, "-Wl,-rpath,"+out)
	} else {
		args = append(args, "-lm")
	}
	if text, err := exec.Command(cc, args...).CombinedOutput(); err != nil {
		t.Fatalf("%s %s: %v\n%s", cc, strings.Join(args, " "), err, text)
	}
	run := exec.Command("timeout", "-k", "5", "60", program)
	// The first variable: the runtime finds the environment behind arguments that a library has not.
	run.Env = append([]string{"START_LIBRARY=set"}, os.Environ()...)
	got, err := run.CombinedOutput()
	if err != nil {
		t.Errorf("the program of C: %v", err)
	}
	if want := read(filepath.Join(dir, "want.txt")); string(got) != want {
		t.Errorf("the program prints\n%swant\n%s", got, want)
	}
}

// checkSymbols demands that a shared library shows the names of its header and
// no others.
func checkSymbols(t *testing.T, library, header string) {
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
	var got, want []string
	for _, s := range symbols {
		if s.Section != elf.SHN_UNDEF {
			got = append(got, s.Name)
		}
	}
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
	if !testutil.Native() {
		t.Skip("the native backend does not write libraries for this machine")
	}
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
