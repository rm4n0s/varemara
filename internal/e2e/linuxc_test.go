package e2e

import (
	"debug/elf"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/testutil"
)

// linuxCC is a C compiler that has clang compile the C of a program for Linux on
// x86-64, with the flags and the warnings of the build, and links nothing: the
// program that it writes is the entry object of the project. It needs no file of
// Linux, and so it passes over threads.c and cpu.c, the two files of the compiler
// that include the headers of a C library, and tells the header of the
// instructions of x86-64 to leave out its functions over malloc, which nothing
// that the compiler writes calls. It does not optimize: nobody runs what it
// writes, and a release of a program with TLS takes minutes.
const linuxCC = `#!/bin/sh
out= last= sources= compile= entry=
n=$#
while [ $n -gt 0 ]; do
	a=$1 n=$((n - 1))
	shift
	case $last,$a in
	-o,*) out=$a ;;
	*,*/objects/support/entry.c.o) entry=$a ;;
	*,-o | *,*.o) ;;
	*,-c) compile=1 ;;
	*,*.c | *,*.s) sources="$sources $a" ;;
	*) set -- "$@" "$a" ;;
	esac
	last=$a
done
target="--target=x86_64-unknown-linux-gnu -D__MM_MALLOC_H -Wno-unused-command-line-argument"
# The build asks whether the compiler knows a flag without a file of C.
[ -z "$entry" ] || exec cp "$entry" "$out"
[ -n "$sources" ] || exec clang $target "$@"
: > "$out"
for source in $sources; do
	object=$out
	case $source in
	./support/threads.c | ./support/cpu.c | */varemara-build-*/threads.c | */varemara-build-*/cpu.c)
		# An individual compile still needs an object. The link simulation
		# discards it and keeps only the generated program object.
		if [ -n "$compile" ]; then
			printf '%s\n' 'extern void unused_probe(void);' | clang $target "$@" -O0 -x c -c -o "$object" - || exit
		fi
		continue
		;;
	*/program.c) ;;
	*) [ -n "$compile" ] || object=$out.more ;;
	esac
	clang $target "$@" -O0 -c -o "$object" "$source" || exit
done
`

// writeLinuxCC writes linuxCC and returns its path. The test is skipped when
// there is no clang, or one that writes nothing for x86-64.
func writeLinuxCC(t *testing.T) string {
	t.Helper()
	testutil.NeedCC(t, "clang")
	dir := t.TempDir()
	cc, source := filepath.Join(dir, "cc"), filepath.Join(dir, "program.c")
	for path, text := range map[string]string{cc: linuxCC, source: "int one(void) { return 1; }\n"} {
		if err := os.WriteFile(path, []byte(text), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if out, err := exec.Command(cc, "-o", filepath.Join(dir, "program"), source).CombinedOutput(); err != nil {
		t.Skipf("the clang of this machine compiles nothing for Linux on x86-64: %v\n%s", err, out)
	}
	return cc
}

// linuxHeaders has the test programs that include a header of the C library of
// Linux, which linuxCC does not have: in C of their own, or with //vare:include.
var linuxHeaders = map[string]string{
	"12.1-clib":     "string.h",
	"12.1-include":  "stdlib.h",
	"17.2-callback": "stdlib.h",
	"20.2-layout":   "arpa/inet.h",
}

// buildLinuxC has compiler, one of testutil.BuildLinuxCompiler, write the program
// in dir as C for linux/amd64 with the flags given, and cc, the one of
// writeLinuxCC, compile it.
func buildLinuxC(t *testing.T, compiler, cc, dir string, flags ...string) {
	t.Helper()
	if header := linuxHeaders[filepath.Base(dir)]; header != "" {
		t.Skipf("this program includes %s, and the headers of the C library of Linux are not on this machine", header)
	}
	program := filepath.Join(t.TempDir(), "program")
	args := append([]string{"build", "-no-cache", "-no-debug", "-o", program}, flags...)
	args = append(append(args, "-backend", "c", "-cc", cc), testutil.ReadFlags(t, dir)...)
	if out, err := testutil.CompilerCommand(t, compileLimit, compiler, append(args, dir)...).CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%.3000s", err, out)
	}
	checkLinuxProgram(t, readFile(t, program))
}

// TestLinuxC is TestLinuxPrograms for the C backend: a machine that is not
// linux/amd64 writes the C of every test program and of every example for it, and
// clang, which is a cross compiler, makes the machine code of that C, with the
// warnings of the build as errors. TestCompiles reads the C for the machine
// itself, which has other calls of the system, other instructions for vectors and
// another type for uint64_t. The programs with vectors and the examples are also
// built in the other ways that write other C, and those with functions of crypto
// as a release, which has a second file for them. None is linked or run: TestRun does that
// on linux/amd64, where this is skipped.
func TestLinuxC(t *testing.T) {
	if testutil.Native() {
		t.Skip("this machine is linux/amd64: TestRun builds and runs all of these")
	}
	cc := writeLinuxCC(t)
	dirs := compiledPrograms(t)
	compiler := testutil.BuildLinuxCompiler(t)
	for _, name := range slices.Sorted(maps.Keys(dirs)) {
		dir := dirs[name]
		ways := map[string][]string{"plain": nil}
		vectors := hasFile(t, dir, "simd")
		if vectors || strings.HasPrefix(name, "examples/") {
			ways["release"] = []string{"-release"}
			ways["strict"] = []string{"-strict-c"}
		}
		if importsCrypto(t, dir) {
			ways["release"] = []string{"-release"}
		}
		if vectors {
			ways["sanitize"] = []string{"-sanitize"} // what it adds to an example is in the runtime that all have
			ways["nosimd"] = []string{"-no-simd"}
			ways["avx2"] = []string{"-cpu", "avx2"}
		}
		for _, way := range slices.Sorted(maps.Keys(ways)) {
			if way == "strict" && !(testutil.Variant{Strict: true}).For(dir) {
				continue // strict C has no instructions of one processor
			}
			t.Run(name+"/"+way, func(t *testing.T) {
				t.Parallel()
				buildLinuxC(t, compiler, cc, dir, ways[way]...)
			})
		}
	}
}

// ofProcessor finds what a source has that asks which processor it runs on: a
// function with instructions that only some have, or a branch on the features or
// the architecture.
var ofProcessor = regexp.MustCompile(`(?m)^//vare:cpu |\bcpu\.Has\(|\bGOARCH\b`)

// testedBy has the packages of the library with something of ofProcessor and no
// tests of their own, and the packages whose tests call them.
var testedBy = map[string]string{
	"std/crypto/internal/sha256": "std/crypto/sha256",
	"std/simd":                   "std/internal/bytealg",
}

// processorPackages returns the packages of the library with tests of code that
// is for one kind of processor, as ofProcessor finds it outside the tests: their
// directories, by their names.
func processorPackages(t *testing.T) map[string]string {
	t.Helper()
	list := map[string]string{}
	_, passing := testedPackages(t)
	err := filepath.WalkDir(stdDir, func(path string, d os.DirEntry, err error) error {
		switch {
		case err != nil:
			return err
		case d.IsDir() && d.Name() == "testdata":
			return filepath.SkipDir
		case d.IsDir() || filepath.Ext(path) != ".vare" || strings.HasSuffix(path, build.TestSuffix) || !ofProcessor.Match(readFile(t, path)):
			return nil
		}
		dir := filepath.Dir(path)
		rel, err := filepath.Rel(stdDir, dir)
		if err != nil {
			return err
		}
		name := "std/" + filepath.ToSlash(rel)
		if by := testedBy[name]; by != "" {
			name, dir = by, filepath.Join(stdDir, filepath.FromSlash(strings.TrimPrefix(by, "std/")))
		}
		if passing[dir] == "" {
			t.Errorf("%s has code for one kind of processor and no tests: name the package whose tests call it in testedBy", name)
			return nil
		}
		list[name] = dir
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return list
}

// TestLinuxCTests is TestLinuxC for the packages of the library that have code
// for one kind of processor: "varemara test" writes the C of the tests of each
// for linux/amd64, also with the instructions of AVX2, and clang compiles it. A
// program has only the functions that it calls, and those that are for x86-64
// alone are called on no Mac. This machine then cannot start what clang wrote.
func TestLinuxCTests(t *testing.T) {
	if testutil.Native() {
		t.Skip("this machine is linux/amd64: TestVaremaraTests builds and runs all of these")
	}
	packages := processorPackages(t)
	if packages["std/internal/bytealg"] == "" || packages["std/crypto/sha256"] == "" {
		t.Errorf("the packages with code for one kind of processor are %v", slices.Sorted(maps.Keys(packages)))
	}
	cc := writeLinuxCC(t)
	compiler := testutil.BuildLinuxCompiler(t)
	for _, name := range slices.Sorted(maps.Keys(packages)) {
		for way, flags := range map[string][]string{"plain": nil, "avx2": {"-cpu", "avx2"}} {
			t.Run(name+"/"+way, func(t *testing.T) {
				t.Parallel()
				args := append([]string{"test", "-no-cache", "-no-lock", "-backend", "c", "-cc", cc}, flags...)
				cmd := testutil.CompilerCommand(t, compileLimit, compiler, append(append(args, testutil.ReadFlags(t, packages[name])...), packages[name])...)
				// The program is built when what fails is its start.
				if out, err := cmd.CombinedOutput(); err == nil || !notStarted(out) {
					t.Errorf("varemara test: %v\n%.3000s", err, out)
				}
			})
		}
	}
}

// TestLinuxCC: linuxCC takes C that is right for Linux on x86-64 alone, fails for
// a warning of the build and for an instruction that x86-64 does not have, and
// passes over no file but the two that need the headers of Linux.
func TestLinuxCC(t *testing.T) {
	cc := writeLinuxCC(t)
	for flag, fails := range map[string]bool{"-fwrapv": false, "-fno-such-flag": true} {
		if out, err := exec.Command(cc, "-Werror", flag, "-E", "-x", "c", os.DevNull).CombinedOutput(); (err != nil) != fails {
			t.Errorf("asked for the flag %s the C compiler ends with %v, want a failure: %t\n%s", flag, err, fails, out)
		}
	}
	const good = "#ifndef __linux__\n#error not Linux\n#endif\n#include <stdint.h>\n#include <immintrin.h>\nextern unsigned long n;\nextern uint64_t n;\nlong call(long number);\nlong call(long number) { __asm__ volatile(\"syscall\" : \"+a\"(number) : : \"rcx\", \"r11\", \"memory\"); return number; }\n"
	const bad = "int f(void);\nint f(void) { int unused; return 0; }\n"
	for _, tt := range []struct {
		name  string
		files map[string]string // the files that are compiled together
		fails bool
	}{
		{"good", map[string]string{"program.c": good}, false},
		{"a warning", map[string]string{"program.c": bad}, true},
		{"an instruction of arm64", map[string]string{"program.c": "void f(void);\nvoid f(void) { __asm__ volatile(\"svc #0\"); }\n"}, true},
		{"a second file", map[string]string{"program.c": good, "crypto.c": good}, false},
		{"a warning in the second file", map[string]string{"program.c": good, "crypto.c": bad}, true},
		{"the files with headers", map[string]string{"program.c": good, "threads.c": bad, "cpu.c": bad}, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "varemara-build-1")
			if err := os.Mkdir(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			program := filepath.Join(dir, "program")
			args := []string{"-std=c11", "-Wall", "-Wextra", "-Werror", "-o", program}
			for name, text := range tt.files {
				path := filepath.Join(dir, name)
				if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
					t.Fatal(err)
				}
				args = append(args, path)
			}
			out, err := exec.Command(cc, args...).CombinedOutput()
			if (err != nil) != tt.fails {
				t.Fatalf("the C compiler ends with %v, want a failure: %t\n%s", err, tt.fails, out)
			}
			if tt.fails {
				return
			}
			f, err := elf.Open(program)
			if err != nil {
				t.Fatal(err)
			}
			if f.Type != elf.ET_REL || f.Machine != elf.EM_X86_64 {
				t.Errorf("the program is a file %v for %v, want an object file for x86-64", f.Type, f.Machine)
			}
			if err := f.Close(); err != nil {
				t.Error(err)
			}
		})
	}
}
