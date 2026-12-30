package e2e

import (
	"bytes"
	"debug/elf"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/testutil"
)

const linuxBuild = "build-linux-amd64"

// compareLinuxBuild checks the explicit -target path against the default
// path on Linux. For a program with C files we compare the object files,
// since a Linux linker and headers need not be installed on a Mac.
func compareLinuxBuild(t *testing.T, compiler, linux, dir string) {
	t.Helper()
	got := readFile(t, testutil.BuildLinuxProgram(t, compiler, dir, "-target", "linux/amd64"))
	checkLinuxProgram(t, got)
	want := readFile(t, testutil.BuildLinuxProgram(t, linux, dir))
	if !bytes.Equal(got, want) {
		t.Error("-target linux/amd64 and the default target on Linux give different bytes")
	}
}

// TestLinuxPrograms: a machine that is not linux/amd64 writes the programs for
// it with the native backend (docs/IMPLEMENTATION.md, step 50.1): every test
// program and every example, twice, with the same bytes (SPEC §22.12). Each is a
// static executable of Linux, or the object file of a program that uses C. None
// is run: TestRun builds and runs them on linux/amd64, where this is skipped.
func TestLinuxPrograms(t *testing.T) {
	if testutil.Native() {
		t.Skip("this machine runs the programs that the native backend writes: TestRun builds all of these")
	}
	dirs := nativePrograms(t)
	compiler := testutil.BuildLinuxCompiler(t)
	for _, name := range slices.Sorted(maps.Keys(dirs)) {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			buildLinuxTwice(t, compiler, dirs[name])
		})
	}
}

// buildLinuxTwice builds the program in dir natively for linux/amd64 with the
// flags given, twice, with a compiler of testutil.BuildLinuxCompiler: the two are
// the same bytes, and a file for Linux.
func buildLinuxTwice(t *testing.T, compiler, dir string, flags ...string) {
	t.Helper()
	program := readFile(t, testutil.BuildLinuxProgram(t, compiler, dir, flags...))
	if again := readFile(t, testutil.BuildLinuxProgram(t, compiler, dir, flags...)); !bytes.Equal(program, again) {
		t.Error("two builds of the program give two files")
	}
	checkLinuxProgram(t, program)
}

// TestLinuxVariants is TestLinuxPrograms for the other native variants of
// linux/amd64: the programs with vectors with a loop in the place of each
// operation, and with the instructions of AVX2, which this machine need not have
// to write them.
func TestLinuxVariants(t *testing.T) {
	if testutil.Native() {
		t.Skip("this machine runs the programs that the native backend writes: TestRun builds all of these")
	}
	dirs := nativePrograms(t)
	compiler := testutil.BuildLinuxCompiler(t)
	found := false
	for _, name := range slices.Sorted(maps.Keys(dirs)) {
		if !hasFile(t, dirs[name], "simd") {
			continue
		}
		found = true
		for variant, flags := range map[string][]string{"native-nosimd": {"-no-simd"}, "native-avx2": {"-cpu", "avx2"}} {
			t.Run(name+"/"+variant, func(t *testing.T) {
				t.Parallel()
				buildLinuxTwice(t, compiler, dirs[name], flags...)
			})
		}
	}
	if !found {
		t.Error("no program with vectors was found")
	}
}

// TestLinuxOthers is TestLinuxPrograms for the programs of otherPrograms.
func TestLinuxOthers(t *testing.T) {
	if testutil.Native() {
		t.Skip("this machine runs the programs that the native backend writes: the test that each belongs to builds it")
	}
	programs, _, _ := otherPrograms(t)
	compiler := testutil.BuildLinuxCompiler(t)
	for _, name := range slices.Sorted(maps.Keys(programs)) {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			buildLinuxTwice(t, compiler, programs[name])
		})
	}
}

// TestLinuxTests is TestLinuxPrograms for the packages that TestVaremaraTests
// runs: "varemara test" writes the program of the tests of each natively, and
// this machine then cannot start it.
func TestLinuxTests(t *testing.T) {
	if testutil.Native() {
		t.Skip("this machine runs the programs that the native backend writes: TestVaremaraTests builds all of these")
	}
	dirs, passing := testedPackages(t)
	compiler := testutil.BuildLinuxCompiler(t)
	for _, dir := range dirs {
		name := passing[dir]
		if name == "" {
			name = filepath.Base(dir)
		}
		t.Run(name, func(t *testing.T) {
			if !testutil.NativeFor(dir) {
				t.Skip("the native backend does not build this package: it has a file skip-native")
			}
			t.Parallel()
			keep := filepath.Join(t.TempDir(), "keep")
			args := append(testutil.LinuxFlags(t), "-no-cache", "-no-lock", "-keep", keep)
			args = append(append(args, testutil.ReadFlags(t, dir)...), dir)
			cmd := testutil.CompilerCommand(t, compileLimit, compiler, append([]string{"test"}, args...)...)
			if out, err := cmd.CombinedOutput(); err != nil && !notStarted(out) {
				t.Fatalf("varemara test: %v\n%.3000s", err, out)
			}
			// What the program was made of: its code, or the object file of one
			// that uses C.
			code, err := os.ReadFile(filepath.Join(keep, "text.bin"))
			if err != nil {
				code, err = os.ReadFile(filepath.Join(keep, "program.o"))
			}
			if err != nil || len(code) == 0 {
				t.Errorf("the native backend kept no code of the program: %v", err)
			}
		})
	}
}

// notStarted reports whether out, what a command of the compiler said, is that
// the program that it wrote cannot be started on this machine.
func notStarted(out []byte) bool { return strings.Contains(string(out), ".ProgramStartFailed\n") }

// checkLinuxProgram checks that the bytes are a file for Linux on x86-64: an
// executable that needs no other file and starts in its code, or an object file.
func checkLinuxProgram(t *testing.T, program []byte) {
	t.Helper()
	f, err := elf.NewFile(bytes.NewReader(program))
	if err != nil {
		t.Fatal(err)
	}
	if f.Machine != elf.EM_X86_64 {
		t.Errorf("the program is for %v", f.Machine)
	}
	if f.Type == elf.ET_REL {
		if s := f.Section(".text"); s == nil || s.Size == 0 {
			t.Error("the object file has no code")
		}
		return
	}
	starts := false
	for _, p := range f.Progs {
		switch {
		case p.Type == elf.PT_INTERP || p.Type == elf.PT_DYNAMIC:
			t.Errorf("the program has a segment %v: it is not static", p.Type)
		case p.Type == elf.PT_LOAD && p.Flags&elf.PF_X != 0 && p.Flags&elf.PF_W != 0:
			t.Error("the program can write its code")
		case p.Type == elf.PT_LOAD && p.Flags&elf.PF_X != 0:
			starts = starts || p.Vaddr <= f.Entry && f.Entry < p.Vaddr+p.Filesz
		}
	}
	if f.Type != elf.ET_EXEC || !starts {
		t.Errorf("the program is a file %v that starts at %#x, want an executable that starts in its code", f.Type, f.Entry)
	}
}
