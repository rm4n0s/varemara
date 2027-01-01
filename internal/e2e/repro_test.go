package e2e

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	modpkg "github.com/rm4n0s/varemara/internal/mod"
	"github.com/rm4n0s/varemara/internal/testutil"
)

// The same inputs give the same bytes (SPEC §22.12): every program is built in
// two places in which everything is different that is no input of a build.

// A place is where, and in what surroundings, the programs are built.
type place struct {
	name string
	root string // the programs, one directory each
	cwd  string // the current directory of the compiler; "" for that of the program, which it then calls "."
	env  []string
}

// reproPlaces returns the two places. The first has an environment with the
// variables of SPEC §16.1 that a build cannot do without and nothing else, one
// processor, an empty cache, and the compiler is started in the directory of the
// program. The second is deeper on the disk, with a blank in its name, the whole
// environment of the test, another user, language and time zone, every
// processor, and the compiler is started at the root of the disk.
func reproPlaces(t *testing.T) []place {
	t.Helper()
	base := t.TempDir()
	places := []place{
		{name: "first", root: filepath.Join(base, "a")},
		{name: "second", root: filepath.Join(base, "another place", "deeper", "b"), cwd: "/"},
	}
	for i := range places {
		p := &places[i]
		home := filepath.Join(p.root, "home of "+p.name)
		for _, dir := range []string{home, filepath.Join(p.root, "tmp-"+p.name)} {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				t.Fatal(err)
			}
		}
		p.env = []string{"HOME=" + home, "XDG_CACHE_HOME=" + reproCache(*p), "TMPDIR=" + filepath.Join(p.root, "tmp-"+p.name)}
	}
	places[0].env = append(places[0].env, "PATH="+os.Getenv("PATH"), "GOMAXPROCS=1")
	places[1].env = slices.Concat(os.Environ(), places[1].env, []string{
		"TZ=Pacific/Auckland", "LANG=el_GR.UTF-8", "LC_ALL=el_GR.UTF-8", "USER=repro-user", "LOGNAME=repro-user", "HOSTNAME=repro-host",
	})
	return places
}

// reproCache is the cache directory of the user in the place.
func reproCache(p place) string { return filepath.Join(p.root, "home of "+p.name, "cache") }

// reproPrograms copies the programs into the places and returns the flags of
// each, by its name: every example but the library for a page, the thirty programs
// that the mutants are tested with, and "modules" (writeReproModules). The files of the second place
// are years older than those of the first.
func reproPrograms(t *testing.T, arch string, places []place) map[string][]string {
	t.Helper()
	list, err := os.ReadFile("../../cmd/mutants/programs.txt")
	if err != nil {
		t.Fatal(err)
	}
	dirs := map[string]string{}
	for _, name := range strings.Fields(string(list)) {
		dirs[name] = filepath.Join(runDir, name)
	}
	if len(dirs) != 30 {
		t.Fatalf("programs.txt has %d programs, want 30", len(dirs))
	}
	kernelExamples := map[string]bool{}
	examples, err := os.ReadDir(examplesDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range examples {
		dir := filepath.Join(examplesDir, e.Name())
		if !e.IsDir() || testutil.IsPage(dir) {
			continue
		}
		isProgram, isFreestanding := exampleKind(t, dir)
		if isProgram || isFreestanding {
			name := "example-" + e.Name()
			dirs[name] = dir
			kernelExamples[name] = isFreestanding
		}
	}
	freestanding := []string{"-target", "freestanding/amd64"}
	if runtime.GOOS != "linux" { // where a C compiler writes other object files than ELF by itself
		cc := filepath.Join(t.TempDir(), "cc")
		if err := os.WriteFile(cc, []byte(kernelCC), 0o755); err != nil {
			t.Fatal(err)
		}
		freestanding = append(freestanding, "-cc", cc)
	}
	flags := map[string][]string{"modules": nil}
	for name, dir := range dirs {
		flags[name] = testutil.ReadFlags(t, dir)
		if kernelExamples[name] {
			flags[name] = append(flags[name], freestanding...)
		}
	}
	for i, p := range places {
		for name, dir := range dirs {
			if err := os.CopyFS(filepath.Join(p.root, name), os.DirFS(dir)); err != nil {
				t.Fatal(err)
			}
		}
		writeReproModules(t, arch, p)
		if i == 0 {
			continue
		}
		old := time.Date(2001, 2, 3, 4, 5, 6, 0, time.UTC)
		err := filepath.WalkDir(p.root, func(path string, _ fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			return os.Chtimes(path, old, old)
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	return flags
}

// writeReproModules writes the program "modules" into the place: a module of
// three packages, one of them with a file of C, a header and assembly (for another
// processor arch than that of the assembly a second function of C is in its place), that
// needs a module in the directory of modules of the user, which has a file with
// the name of one of the program's, and one that a line replace takes from a
// directory beside it.
func writeReproModules(t *testing.T, arch string, p place) {
	t.Helper()
	write := func(name, text string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	units := modpkg.ModuleDir(filepath.Join(reproCache(p), "varemara", "mod"), "example.org/units", "v1.2.0")
	write(filepath.Join(units, "vare.mod"), "module example.org/units\n")
	write(filepath.Join(units, "text", "log.vare"), "package text\n\nimport \"fmt\"\n\nfunc Log(n int) {\n\tfmt.Println(\"units\", n)\n}\n")
	local := filepath.Join(p.root, "local")
	write(filepath.Join(local, "vare.mod"), "module example.org/local\n")
	write(filepath.Join(local, "local.vare"), "package local\n\nfunc Third(xs []int) int { return xs[2] }\n")

	hash, err := modpkg.HashDir(units)
	if err != nil {
		t.Fatal(err)
	}
	sum := modpkg.NewSum()
	sum.Add("example.org/units", "v1.2.0", hash)
	app := filepath.Join(p.root, "modules")
	write(filepath.Join(app, modpkg.SumFileName), string(sum.Format()))
	write(filepath.Join(app, "vare.mod"), "module example.org/app\n\nrequire (\n\texample.org/units v1.2.0\n\texample.org/local v0.0.0\n)\n\nreplace example.org/local => ../local\n")
	write(filepath.Join(app, "main.vare"), `package main

import (
	"example.org/app/native"
	"example.org/app/text"
	"example.org/local"
	units "example.org/units/text"
)

func main() {
	text.Log(native.Twice(4) + native.One())
	units.Log(local.Third([]int{1, 2, 3}))
}
`)
	write(filepath.Join(app, "text", "log.vare"), "package text\n\nimport \"fmt\"\n\nfunc Log(n int) {\n\tfmt.Println(\"app\", n)\n}\n")
	write(filepath.Join(app, "native", "native.vare"), `//vare:include "native.h"
package native

//vare:extern twice
func twice(n int32) int32

//vare:extern one
func one() int64

// Twice asks the file of C.
func Twice(n int) int { return int(twice(int32(n))) }

// One asks the file of assembly.
func One() int { return int(one()) }
`)
	header := "#include <stdint.h>\nstatic inline int32_t same(int32_t n) { return n; }\nint32_t twice(int32_t n);\n"
	code := "#include \"native.h\"\nconst char *native_file = __FILE__;\nint32_t twice(int32_t n) { return 2 * same(n) + (native_file == 0); }\n"
	if arch == "amd64" {
		write(filepath.Join(app, "native", "one_amd64.s"), "\t.global one\none:\n\tmov eax, 1\n\tret\n")
	} else {
		header += "int64_t one(void);\n"
		code += "int64_t one(void) { return 1; }\n"
	}
	write(filepath.Join(app, "native", "native.h"), header)
	write(filepath.Join(app, "native", "native.c"), code)
}

// build builds the program name in the place with the flags, and returns the
// files that the build left, each by its name with its hash: the program as
// "program", and with keep what -keep leaves. The files themselves are removed.
func (p place) build(t *testing.T, compiler, name string, keep bool, flags ...string) map[string]string {
	t.Helper()
	out, err := os.MkdirTemp(p.root, "out-")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := os.RemoveAll(out); err != nil {
			t.Error(err)
		}
	}()
	args := append([]string{"-k", "5", "600", compiler, "build", "-o", filepath.Join(out, "program")}, flags...)
	if keep {
		args = append(args, "-keep", filepath.Join(out, "kept"))
	}
	dir := filepath.Join(p.root, name)
	cmd := exec.Command("timeout")
	cmd.Dir, cmd.Env = p.cwd, p.env
	if p.cwd == "" {
		cmd.Dir, dir = dir, "."
	}
	cmd.Args = append(append(cmd.Args, args...), dir)
	if text, err := cmd.CombinedOutput(); err != nil {
		testutil.NeedMachO(t, string(text))
		t.Fatalf("%s: varemara %s: %v\n%s", p.name, strings.Join(cmd.Args, " "), err, text)
	}
	files := map[string]string{}
	err = filepath.WalkDir(out, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || namedByDsymutil(path) {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, p := range []string{p.root, "repro-user", "repro-host"} {
			if bytes.Contains(data, []byte(p)) {
				t.Errorf("%s: %s has the text %q", name, filepath.Base(path), p)
			}
		}
		rel, err := filepath.Rel(out, path)
		sum := sha256.Sum256(data)
		files[rel] = hex.EncodeToString(sum[:])
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

// namedByDsymutil reports whether the file at path is one of the two of the directory
// with the debug information of a program for macOS that are other ones in every
// build: dsymutil writes the path that it is given for the program, in the work
// directory of the build, into the files of Relocations, and the name of the
// directory, which has a random number until the build is done, into Info.plist. The
// lines and the names of the program are in the directory DWARF, which is compared.
// It is a mistake of bundleSymbols of internal/build against SPEC §22.12: with it
// mended this function goes (docs/IMPLEMENTATION.md, step 50.4).
func namedByDsymutil(path string) bool {
	_, inside, found := strings.Cut(filepath.ToSlash(path), ".dSYM/Contents/")
	return found && (inside == "Info.plist" || strings.HasPrefix(inside, "Resources/Relocations/"))
}

// A reproWay is one way to build the programs of a test.
type reproWay struct {
	name  string
	keep  bool
	flags []string
	only  []string // the programs that are built this way; all when nil
}

// repro builds every program in every way in the first place, and then all of
// them in the second, and calls same for each with what the two builds left.
// The programs of the second place are so built minutes after those of the first.
// arch is the processor that the module of writeReproModules is built for.
// hostC uses the host C compiler and skips fixtures that need Linux headers.
func repro(t *testing.T, compiler, arch string, ways []reproWay, hostC bool, same func(t *testing.T, program string, way reproWay, places []place, compiler string, flags []string, got [2]map[string]string)) {
	places := reproPlaces(t)
	programs := reproPrograms(t, arch, places)
	first := make([]map[string]string, len(programs)*len(ways))
	names := slices.Sorted(maps.Keys(programs))
	for i, p := range places {
		t.Run(p.name, func(t *testing.T) {
			for n, name := range names {
				for w, way := range ways {
					if way.only != nil && !slices.Contains(way.only, name) {
						continue
					}
					t.Run(name+"/"+way.name, func(t *testing.T) {
						t.Parallel()
						if hostC {
							needLinuxC(t, name)
						}
						flags := append(slices.Clone(way.flags), programs[name]...)
						files := p.build(t, compiler, name, way.keep, flags...)
						if i == 0 {
							first[n*len(ways)+w] = files
						} else if before := first[n*len(ways)+w]; before != nil {
							same(t, name, way, places, compiler, flags, [2]map[string]string{before, files})
						}
					})
				}
			}
		})
	}
}

// differing returns the names of the files that one of the two builds does not
// have, or has with other bytes.
func differing(got [2]map[string]string) []string {
	var names []string
	for name, sum := range got[0] {
		if got[1][name] != sum {
			names = append(names, name)
		}
	}
	for name := range got[1] {
		if _, ok := got[0][name]; !ok {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return names
}

// TestReproNative: the native backend writes the same executable, byte for byte,
// with debug information and without, and the same lowered form in the checked
// mode; and the cache gives the bytes that a build gives. No program is run, so a
// machine that is not linux/amd64 writes them too (testutil.BuildLinuxCompiler).
// covers native: VR-2097 VR-2098 VR-2099 VR-3261 VR-3263
// covers native-arm64: VR-2097 VR-2098 VR-2099 VR-3261 VR-3263
// covers native-riscv64: VR-2097 VR-2098 VR-2099 VR-3261 VR-3263
func TestReproNative(t *testing.T) {
	native := testutil.LinuxFlags(t)
	with := func(flags ...string) []string { return append(slices.Clone(native), flags...) }
	ways := []reproWay{
		{name: "debug", flags: native},
		{name: "no-debug", flags: with("-no-debug")},
		{name: "checked", keep: true, flags: with("-checked")},
		{name: "cover", flags: with("-covermode", "mcdc"), only: []string{"modules", "example-service"}},
		{name: "arm64", flags: []string{"-backend", "native", "-target", "linux/arm64"}, only: []string{"3.5-wrap", "4.3-type-switch", "5.4-maps", "7.4-metadata", "16.3-asm"}},
		{name: "riscv64", flags: []string{"-backend", "native", "-target", "linux/riscv64"}, only: []string{"3.5-wrap", "4.3-type-switch", "5.4-maps", "7.4-metadata", "16.3-asm"}},
	}
	repro(t, testutil.BuildLinuxCompiler(t), "amd64", ways, false, func(t *testing.T, program string, way reproWay, places []place, compiler string, flags []string, got [2]map[string]string) {
		if names := differing(got); len(names) > 0 {
			t.Errorf("the two builds differ: %s", strings.Join(names, ", "))
		}
		if way.keep {
			return
		}
		// The build before left its program in the cache of the second place.
		if again := places[1].build(t, compiler, program, false, flags...); again["program"] != got[1]["program"] {
			t.Errorf("the program from the cache is another one")
		}
	})
}

// TestReproC: the C backend writes the same C, byte for byte, and gcc and clang
// make the same executable of it, and clang the same module of WebAssembly. When the executables differ, the C compiler is
// asked once more in the first place: one that writes something else there too
// does not repeat itself, which is told and is no mistake.
// covers c: VR-2097 VR-2098 VR-2100 VR-2101 VR-3261 VR-3263 VR-3264
func TestReproC(t *testing.T) {
	testutil.NeedCC(t)
	short := []string{"modules", "17.2-callback", "24.5-crypto", "9.4-counter"}
	var ways []reproWay
	for _, cc := range testutil.CCs(t) {
		c := []string{"-backend", "c", "-cc", cc}
		ways = append(ways,
			reproWay{name: cc, keep: true, flags: c},
			reproWay{name: cc + "-release", keep: true, flags: append(slices.Clone(c), "-release"), only: short},
			reproWay{name: cc + "-sanitize", keep: true, flags: append(slices.Clone(c), "-sanitize"), only: short},
			reproWay{name: cc + "-strict", keep: true, flags: append(slices.Clone(c), "-strict-c"), only: short},
			reproWay{name: cc + "-checked", keep: true, flags: append(slices.Clone(c), "-checked"), only: []string{"17.2-callback", "9.4-counter"}},
		)
	}
	if len(testutil.WasmVariants(t)) > 0 {
		wasm := []string{"-backend", "c", "-cc", "clang", "-target", "wasip1/wasm32"}
		ways = append(ways, reproWay{name: "wasm", keep: true, flags: wasm, only: []string{"24.5-crypto", "4.3-type-switch", "5.4-maps", "5.7-packed"}})
	}
	repro(t, testutil.BuildCompiler(t), runtime.GOARCH, ways, true, func(t *testing.T, program string, way reproWay, places []place, compiler string, flags []string, got [2]map[string]string) {
		names := differing(got)
		if len(names) == 0 {
			return
		}
		if !slices.Equal(names, []string{"program"}) {
			t.Fatalf("the two builds differ: %s", strings.Join(names, ", "))
		}
		again := places[0].build(t, compiler, program, way.keep, flags...)
		if again["program"] == got[0]["program"] {
			t.Errorf("the C is the same and the executables differ, and the C compiler repeats itself in one place")
			return
		}
		t.Logf("the C is the same, and the C compiler does not repeat itself")
	})
}
