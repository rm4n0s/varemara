package frontcompat

import (
	"bytes"
	"crypto/sha256"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/testutil"
)

var updateTypes = flag.Bool("update-types", false, "write the golden files of internal/frontcompat/testdata/types")

// loadEnv is the environment of the programs that load a program: the library that
// vare/load reads is the directory std of the repository (SPEC §25).
func loadEnv(t *testing.T, compiler string) []string {
	t.Helper()
	std, err := filepath.Abs(filepath.Join(repoRoot, "std"))
	if err != nil {
		t.Fatal(err)
	}
	return append(testutil.CompilerEnv(compiler), "VAREMARA_STD="+std)
}

// routePrograms are the programs of testdata/errors whose diagnostics come from the check of
// routes (SPEC §8), which vare/types does not have until step 42.9: "dump check -load" has
// none of them, and the compiler has.
var routePrograms = []string{
	"errors/10.2-route-names.vare",
	"errors/10.2-routes.vare",
	"errors/10.3-routes.vare",
	"errors/37.2-init-route.vare",
	"errors/7.7-routes.vare",
	"errors/9.1-routes.vare",
}

// loadPrograms lists the programs of testdata/errors and testdata/check that TestTypesLoad
// loads: the files of testdata/errors and testdata/check that stand alone, and each directory
// (a program of several files or of several packages), some of testdata/run and the examples, as the paths that the commands get from the root of the repository.
func loadPrograms(t *testing.T) []string {
	t.Helper()
	var programs []string
	for _, dir := range []string{"errors", "check"} {
		entries, err := os.ReadDir(filepath.Join(repoRoot, "testdata", dir))
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			name := dir + "/" + e.Name()
			if e.IsDir() || strings.HasSuffix(name, ".vare") {
				if !slices.Contains(routePrograms, name) {
					programs = append(programs, "testdata/"+name)
				}
			}
		}
	}
	if len(programs) < 90 {
		t.Fatalf("%d programs: the directories hold 99", len(programs))
	}
	// The programs of testdata/run have no diagnostic, so that every one of them has its
	// types compared; every seventh of them, in the order of their names (there are 582).
	entries, err := os.ReadDir(filepath.Join(repoRoot, "testdata", "run"))
	if err != nil {
		t.Fatal(err)
	}
	for i, e := range entries {
		if e.IsDir() && i%7 == 0 {
			programs = append(programs, "testdata/run/"+e.Name())
		}
	}
	// And the examples that have no assembly or C files (the kernel).
	for _, name := range []string{"closures", "generics", "interfaces", "outcomes", "recording", "service", "simd-sum", "threads"} {
		programs = append(programs, "examples/"+name)
	}
	return programs
}

// TestTypesLoad compares the loading of vare/load (step 42.7) with the compiler's, for the
// programs that loadPrograms lists: "dump check -load <path>" finds the module,
// the files and the imports, checks every package, and writes the diagnostics that
// "varemara dev check <path>" writes, with the same exit code. For a program with no
// diagnostic, "dump types <path>" writes what "varemara dev check -types <path>" writes: the
// type of every expression of the packages of the program's module, by position.
func TestTypesLoad(t *testing.T) {
	compiler := testutil.BuildCompiler(t)
	env := loadEnv(t, compiler)
	dump := buildDump(t, compiler, env)

	programs := loadPrograms(t)
	var typed atomic.Int32
	forEach(t, programs, func(path string) string {
		want, err := run(env, repoRoot, compiler, "dev", "check", path)
		if err != nil {
			return err.Error()
		}
		got, err := run(env, repoRoot, dump, "check", "-load", path)
		if err != nil {
			return err.Error()
		}
		if want.exit == exitError {
			// An error of the compiler (a directory without source files): the exit code is
			// the same, the words are each program's own.
			if got.exit != want.exit {
				return fmt.Sprintf("exit code %d, want %d", got.exit, want.exit)
			}
			return ""
		}
		if got.exit != want.exit || !bytes.Equal(got.stderr, want.stderr) {
			return fmt.Sprintf("the diagnostics differ (exit codes %d and %d): %s", want.exit, got.exit, firstDifference(want.stderr, got.stderr))
		}
		if want.exit != 0 {
			return ""
		}
		wantTypes, err := run(env, repoRoot, compiler, "dev", "check", "-types", path)
		if err != nil {
			return err.Error()
		}
		gotTypes, err := run(env, repoRoot, dump, "types", path)
		if err != nil {
			return err.Error()
		}
		if gotTypes.exit != wantTypes.exit || !bytes.Equal(gotTypes.stdout, wantTypes.stdout) {
			return fmt.Sprintf("the types differ (exit codes %d and %d): %s", wantTypes.exit, gotTypes.exit, firstDifference(wantTypes.stdout, gotTypes.stdout))
		}
		typed.Add(1)
		return ""
	})
	if n := typed.Load(); n < 60 {
		t.Errorf("%d programs have no diagnostic: the types of at least 60 are compared", n)
	}
}

// typesPrograms are the programs whose "dump types" is a golden file, with the name of the
// file: a program with generics, one with interfaces and methods, and one with closures and
// an import of the library.
var typesPrograms = []struct{ name, path string }{
	{"generics", "examples/generics"},
	{"interfaces", "examples/interfaces"},
	{"closures", "examples/closures"},
}

// TestTypesGolden checks that "dump types" writes, for the three programs of typesPrograms,
// the text of the golden file under testdata/types, and that this is what the compiler's
// "varemara dev check -types" writes (run with -update-types to write the files).
func TestTypesGolden(t *testing.T) {
	compiler := testutil.BuildCompiler(t)
	env := loadEnv(t, compiler)
	dump := buildDump(t, compiler, env)
	for _, p := range typesPrograms {
		t.Run(p.name, func(t *testing.T) {
			want, err := run(env, repoRoot, compiler, "dev", "check", "-types", p.path)
			if err != nil {
				t.Fatal(err)
			}
			if want.exit != 0 || len(want.stdout) == 0 {
				t.Fatalf("dev check -types: exit code %d, %d bytes, stderr:\n%s", want.exit, len(want.stdout), want.stderr)
			}
			got, err := run(env, repoRoot, dump, "types", p.path)
			if err != nil {
				t.Fatal(err)
			}
			if got.exit != 0 || !bytes.Equal(got.stdout, want.stdout) {
				t.Errorf("dump types (exit code %d, stderr %q): %s", got.exit, got.stderr, firstDifference(want.stdout, got.stdout))
			}
			golden := filepath.Join("testdata", "types", p.name+".want")
			if *updateTypes {
				if err := os.MkdirAll(filepath.Dir(golden), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(golden, want.stdout, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			have, err := os.ReadFile(golden)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(have, want.stdout) {
				t.Errorf("%s is not what the compiler writes: %s (run with -update-types)", golden, firstDifference(want.stdout, have))
			}
		})
	}
}

// loadPackage is the directory of vare/load: the tests of Varemara run in it, and the compiler
// is run in it for the programs of testdata/programs.txt, so that both name the files alike.
const loadPackage = repoRoot + "/std/vare/load"

// compilerProgramText is what "varemara dev check -types" gives for the program at path (from
// dir): the diagnostics, a line "---", a line "exit N" and the types (std/vare/load's
// programText makes the same text from Load).
func compilerProgramText(compiler string, env []string, dir, path string) (string, error) {
	out, err := run(env, dir, compiler, "dev", "check", "-types", path)
	if err != nil {
		return "", err
	}
	if out.exit != 0 && out.exit != 1 {
		return "", fmt.Errorf("dev check -types %s: exit code %d: %s", path, out.exit, out.stderr)
	}
	text := fmt.Sprintf("%s---\nexit %d\n%s", out.stderr, out.exit, out.stdout)
	if out.exit != 0 {
		return text, nil
	}
	// What internal/types recorded in each package of the module, as the tests of vare/types
	// write it: the objects that a name declares and uses, the selections, the routes...
	abs, err := filepath.Abs(filepath.Join(dir, path))
	if err != nil {
		return "", err
	}
	set := source.NewSet()
	var diags source.Diagnostics
	pkgs, err := build.Load(abs, set, &diags)
	if err != nil || diags.Len() > 0 {
		return "", fmt.Errorf("build.Load %s: %v, %d diagnostics", path, err, diags.Len())
	}
	var rec strings.Builder
	for _, p := range pkgs {
		if !p.Std {
			fmt.Fprintf(&rec, "== %s\n", p.Path)
			writeRecorded(&rec, set, p.Result.Pkg, p.Result.Info)
		}
	}
	return text + rec.String(), nil
}

// TestTypesPrograms checks (and with -update-types writes) the file
// std/vare/load/testdata/programs.txt: the programs that TestPrograms of vare/load checks,
// each with the number of lines and the SHA-256 of what the compiler's "dev check -types"
// writes for it. The same text is made by "dump types"; and the programs are the ones
// that reach what a program of one file does not (several packages, the package unsafe, the
// package simd, methods and routes across packages).
func TestTypesPrograms(t *testing.T) {
	compiler := testutil.BuildCompiler(t)
	env := loadEnv(t, compiler)
	dump := buildDump(t, compiler, env)

	file := filepath.Join(loadPackage, "testdata", "programs.txt")
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	count := 0
	for _, line := range strings.Split(string(data), "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			if line != "" || out.Len() > 0 {
				out.WriteString(line + "\n")
			}
			continue
		}
		path := strings.Fields(line)[0]
		count++
		text, err := compilerProgramText(compiler, env, loadPackage, path)
		if err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256([]byte(text))
		want := fmt.Sprintf("%s %d %x", path, strings.Count(text, "\n"), sum)
		if want != line && !*updateTypes {
			t.Errorf("%s: the compiler writes %q, programs.txt has %q (run with -update-types)", path, want, line)
		}
		out.WriteString(want + "\n")
		// "dump types" and "dump check -load" give the same text.
		res, err := run(env, loadPackage, dump, "types", path)
		if err != nil {
			t.Fatal(err)
		}
		if res.exit == 0 && !strings.Contains(text, string(res.stdout)) || res.exit != 0 && !strings.HasPrefix(text, string(res.stderr)) {
			t.Errorf("%s: dump types writes something else than the compiler: %s", path, firstDifference([]byte(text), append(res.stderr, res.stdout...)))
		}
	}
	if count < 10 {
		t.Errorf("%d programs in programs.txt, want at least 10", count)
	}
	if *updateTypes {
		if err := os.WriteFile(file, []byte(out.String()), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
