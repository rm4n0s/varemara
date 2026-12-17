package frontcompat

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/parser"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/testutil"
	"github.com/rm4n0s/varemara/internal/types"
)

// typesPackage is the directory of vare/types: the commands of this file run in it, so
// that the diagnostics name the files as the tests of Varemara do.
const typesPackage = repoRoot + "/std/vare/types"

var updateDecls = flag.Bool("update-decls", false, "write the golden files of std/vare/types/testdata/decls")

// goCheckDump is what "dump check" writes to the standard output for the files, made
// with internal/types, and false when a file has a mistake of syntax (then it writes
// nothing).
func goCheckDump(dir string, names ...string) (string, bool) {
	set := source.NewSet()
	var diags source.Diagnostics
	var files []*ast.File
	for _, name := range names {
		file, err := source.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return "", false
		}
		set.Add(file)
		files = append(files, parser.ParseFile(file, &diags))
	}
	if diags.Len() > 0 {
		return "", false
	}
	res := types.Check(files, set, &diags)
	var out strings.Builder
	scope := res.Pkg.Scope()
	fmt.Fprintf(&out, "package %s %d names\n", res.Pkg.Name(), scope.Len())
	for _, name := range scope.Names() {
		obj := scope.Lookup(name)
		typ := ""
		if obj.Type() != nil {
			typ = types.TypeString(obj.Type(), nil)
			if _, isType := obj.(*types.TypeName); isType && obj.Type().Underlying() != obj.Type() {
				typ = fmt.Sprintf("%s = %s", typ, types.TypeString(obj.Type().Underlying(), nil))
			}
		}
		fmt.Fprintf(&out, "%s\t%s\t%s\n", name, obj.String(), typ)
	}
	info := res.Info
	fmt.Fprintf(&out, "recorded: %d defs, %d uses, %d types, %d scopes, %d initializers\n", len(info.Defs), len(info.Uses), len(info.Types), len(info.Scopes), len(info.InitOrder))
	return out.String(), true
}

// declsGolden is the text that the file name of std/vare/types has as its golden file: what
// "dump check" writes, a line "---", the diagnostics that "varemara dev check" writes
// and its exit code. The first part is made with internal/types, the second by the
// compiler.
func declsGolden(compiler string, env []string, name string) (string, error) {
	stdout, _ := goCheckDump(typesPackage, name)
	out, err := run(env, typesPackage, compiler, "dev", "check", name)
	if err != nil {
		return "", err
	}
	if len(out.stdout) != 0 {
		return "", fmt.Errorf("dev check %s wrote to the standard output: %q", name, out.stdout)
	}
	return fmt.Sprintf("%s---\n%sexit %d\n", stdout, out.stderr, out.exit), nil
}

// TestTypesDecls compares the checking of declarations of vare/types (step 42.5, part B; with
// the expressions that they have, step 42.6 part A)
// with the compiler's. Each program of std/vare/types/testdata/decls has a golden file, which
// is what the compiler makes of it (the diagnostics of "varemara dev check", and what
// internal/types found out); the test writes it with -update-decls and otherwise
// checks that it is what the compiler makes now. The tests of Varemara (TestDecls) read the
// same files, and so does this test: "dump check" has to write the golden file
// byte for byte, the diagnostics and the exit code included.
func TestTypesDecls(t *testing.T) {
	compiler := testutil.BuildCompiler(t)
	env := testutil.CompilerEnv(compiler)
	dump := buildDump(t, compiler, env)

	files, err := filepath.Glob(filepath.Join(typesPackage, "testdata", "decls", "*.vare"))
	if err != nil || len(files) < 30 {
		t.Fatalf("%d programs under testdata/decls (%v)", len(files), err)
	}
	for _, path := range files {
		name := "testdata/decls/" + filepath.Base(path)
		t.Run(filepath.Base(path), func(t *testing.T) {
			want, err := declsGolden(compiler, env, name)
			if err != nil {
				t.Fatal(err)
			}
			golden := strings.TrimSuffix(path, ".vare") + ".want"
			if *updateDecls {
				if err := os.WriteFile(golden, []byte(want), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			have, err := os.ReadFile(golden)
			if err != nil {
				t.Fatal(err)
			}
			if string(have) != want {
				t.Errorf("%s is not what the compiler makes now: %s (run with -update-decls)", golden, firstDifference([]byte(want), have))
			}
			out, err := run(env, typesPackage, dump, "check", name)
			if err != nil {
				t.Fatal(err)
			}
			got := fmt.Sprintf("%s---\n%sexit %d\n", out.stdout, out.stderr, out.exit)
			if got != want {
				t.Errorf("dump check: %s", firstDifference([]byte(want), []byte(got)))
			}
		})
	}
}

// TestTypesErrorFiles compares the diagnostics of the checker of Varemara with the
// compiler's for the programs of testdata/errors that std/vare/types/testdata/files.txt
// lists: those that the checker of this step can check (step 42.6 part A; the checker
// stops with "not ported yet" for a program that has an import, a method, a body with
// statements or a function literal, until part B of step 42.6 and step 42.7 port what they
// need). The list is never empty, never gets shorter, and step 42.8 checks every program
// without it.
func TestTypesErrorFiles(t *testing.T) {
	compiler := testutil.BuildCompiler(t)
	env := testutil.CompilerEnv(compiler)
	dump := buildDump(t, compiler, env)

	text, err := os.ReadFile(filepath.Join(typesPackage, "testdata", "files.txt"))
	if err != nil {
		t.Fatal(err)
	}
	var files []string
	for _, line := range strings.Split(string(text), "\n") {
		if line = strings.TrimSpace(line); line != "" && !strings.HasPrefix(line, "#") {
			files = append(files, line)
		}
	}
	if len(files) < 8 {
		t.Fatalf("the list has %d programs: it never gets shorter than the 8 of step 42.6 part A", len(files))
	}
	if !slices.IsSorted(files) || len(slices.Compact(slices.Clone(files))) != len(files) {
		t.Errorf("the list is not sorted and without repeats")
	}
	forEach(t, files, func(file string) string {
		path := "testdata/errors/" + file
		want, err := run(env, repoRoot, compiler, "dev", "check", path)
		if err != nil {
			return err.Error()
		}
		got, err := run(env, repoRoot, dump, "check", path)
		if err != nil {
			return err.Error()
		}
		if got.exit != want.exit || !bytes.Equal(got.stderr, want.stderr) {
			return fmt.Sprintf("the diagnostics differ (exit codes %d and %d): %s", want.exit, got.exit, firstDifference(want.stderr, got.stderr))
		}
		text, ok := goCheckDump(repoRoot, path)
		if !ok && len(got.stdout) != 0 {
			return fmt.Sprintf("dump check wrote %q for a file with a mistake of syntax", got.stdout)
		}
		if ok && string(got.stdout) != text {
			return "dump check: " + firstDifference([]byte(text), got.stdout)
		}
		return ""
	})
}
