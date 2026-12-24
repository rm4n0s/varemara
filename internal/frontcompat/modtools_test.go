package frontcompat

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/mod"
	"github.com/rm4n0s/varemara/internal/testutil"
)

// TestModulesDocAndVet is step 44.4's test: "varemara doc" and "varemara vet" over a program of
// two modules in the directory of modules (the one of the cache that testutil.CompilerEnv names):
// the program requires lib, and lib requires base. vet checks the program, whose imports are
// packages of the modules, and vet of the directory of lib finds what is wrong in it; doc shows a
// package of lib and a function of base, which the program has only through lib.
func TestModulesDocAndVet(t *testing.T) {
	testutil.NeedRuntime(t)
	compiler := testutil.BuildCompiler(t)
	env := testutil.CompilerEnv(compiler)
	mods := filepath.Join(filepath.Dir(compiler), "cache", "varemara", "mod")
	lib := mod.ModuleDir(mods, "example.org/m44lib", "v1.0.0")
	base := mod.ModuleDir(mods, "example.org/m44base", "v1.2.0")
	t.Cleanup(func() {
		for _, dir := range []string{lib, base} {
			if err := os.RemoveAll(dir); err != nil {
				t.Error(err)
			}
		}
	})
	app := t.TempDir()
	for dir, files := range map[string]map[string]string{
		lib: {
			"vare.mod": "module example.org/m44lib\n\nrequire example.org/m44base v1.2.0\n",
			"lib.vare": "// Package lib greets.\npackage lib\n\nimport \"example.org/m44base\"\n\n// Greeting returns the word of the base.\nfunc Greeting() string { return base.Word() }\n\n// Each calls f for each of n times, and closes late.\nfunc Each(n int, f func()) {\n\tfor range n {\n\t\tdefer f()\n\t}\n}\n",
		},
		base: {
			"vare.mod":  "module example.org/m44base\n",
			"base.vare": "// Package base has the word.\npackage base\n\n// Word returns the word.\nfunc Word() string { return \"hello\" }\n",
		},
		app: {
			"vare.mod":  "module example.org/app\n\nrequire example.org/m44lib v1.0.0\n",
			"main.vare": "package main\n\nimport \"example.org/m44lib\"\n\nfunc main() {\n\tprintln(lib.Greeting())\n}\n",
		},
	} {
		for name, content := range files {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}

	// vet of the program: its import is a package of a module, which is found and checked.
	out, err := run(env, app, compiler, "vet", "./...")
	if err != nil {
		t.Fatal(err)
	}
	if out.exit != 0 || len(out.stdout) != 0 || len(out.stderr) != 0 {
		t.Errorf("vet of the program: exit code %d, stdout %q, stderr %q", out.exit, out.stdout, out.stderr)
	}
	// vet of the directory of lib, a module that requires base: the defer in a loop.
	out, err = run(env, app, compiler, "vet", lib)
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(lib, "lib.vare") + ":12:3: vet(deferblock): the deferred call runs at the end of this loop's body, not of the function\n"; out.exit != 1 || string(out.stdout)+string(out.stderr) != want {
		t.Errorf("vet of lib: exit code %d, stdout %q, stderr %q, want %q", out.exit, out.stdout, out.stderr, want)
	}

	// doc of a package of lib, and of a function of base, which the program has through lib.
	out, err = run(env, app, compiler, "doc", "example.org/m44lib")
	if err != nil {
		t.Fatal(err)
	}
	if text := string(out.stdout); out.exit != 0 || !strings.HasPrefix(text, "package lib // import \"example.org/m44lib\"\n\nPackage lib greets.\n") || !strings.Contains(text, "func Greeting() string") {
		t.Errorf("doc of lib: exit code %d, stdout:\n%s\nstderr: %s", out.exit, text, out.stderr)
	}
	out, err = run(env, app, compiler, "doc", "example.org/m44base.Word")
	if err != nil {
		t.Fatal(err)
	}
	if text := string(out.stdout); out.exit != 0 || !strings.Contains(text, "func Word() string\n    Word returns the word.\n") {
		t.Errorf("doc of base.Word: exit code %d, stdout:\n%s\nstderr: %s", out.exit, text, out.stderr)
	}
	// A module that is not on the machine is the compiler's diagnostic, for vet.
	if err := os.RemoveAll(base); err != nil {
		t.Fatal(err)
	}
	out, err = run(env, app, compiler, "vet", "./...")
	if err != nil {
		t.Fatal(err)
	}
	if out.exit == 0 || !strings.Contains(string(out.stderr), "module example.org/m44base v1.2.0 is not on this machine: run varemara mod download") {
		t.Errorf("vet without base: exit code %d, stdout %q, stderr %q", out.exit, out.stdout, out.stderr)
	}
	// ... and for doc a name that does not exist.
	out, err = run(env, app, compiler, "doc", "example.org/m44base.Word")
	if err != nil {
		t.Fatal(err)
	}
	if out.exit != 1 || string(out.stderr) != "doc: no such name: example.org/m44base.Word\n" {
		t.Errorf("doc without base: exit code %d, stdout %q, stderr %q", out.exit, out.stdout, out.stderr)
	}
}
