package frontcompat

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/testutil"
)

// TestVetOfTheRepository: "varemara vet std/... tools/..." finds nothing and ends with the
// exit code 0 (step 42.9, SPEC §25.2): the library and the tools pass every default check,
// where a finding that is meant has its comment //vare:vet-ignore with the reason.
func TestVetOfTheRepository(t *testing.T) {
	compiler := testutil.BuildCompiler(t)
	env := testutil.CompilerEnv(compiler)
	out, err := run(env, repoRoot, compiler, "vet", "std/...", "tools/...")
	if err != nil {
		t.Fatal(err)
	}
	if out.exit != 0 || len(out.stdout) != 0 || len(out.stderr) != 0 {
		t.Errorf("exit code %d, stdout:\n%s\nstderr:\n%s", out.exit, out.stdout, out.stderr)
	}
}

// TestVetCommand: the command as a user runs it, with the compiler that testutil builds: the
// line of a finding, the exit codes, -checks, the comment that ignores a finding and the one
// that is wrong.
func TestVetCommand(t *testing.T) {
	compiler := testutil.BuildCompiler(t)
	env := testutil.CompilerEnv(compiler)
	dir := t.TempDir()
	write := func(name, text string) {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("vare.mod", "module example.org/vetcmd\n")
	write("p/p.vare", "package p\n\nfunc f(n int) {\n\tfor i := 0; i < n; i++ {\n\t\tdefer println(i)\n\t}\n\tn = n\n}\n")
	write("q/q.vare", "package q\n\nfunc f(n int) {\n\tfor i := 0; i < n; i++ {\n\t\tdefer println(i) //vare:vet-ignore deferblock the call is for this pass\n\t}\n}\n")
	write("r/r.vare", "package r\n\nfunc f(n int) {\n\tfor i := 0; i < n; i++ {\n\t\tdefer println(i) //vare:vet-ignore deferblock\n\t}\n}\n")
	vetRun := func(args ...string) outcome {
		t.Helper()
		out, err := run(env, dir, compiler, append([]string{"vet"}, args...)...)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	const loop = "p/p.vare:5:3: vet(deferblock): the deferred call runs at the end of this loop's body, not of the function\n"
	const self = "p/p.vare:7:2: vet(selfassign): self-assignment of n to n\n"
	for _, tt := range []struct {
		name   string
		args   []string
		exit   int
		stdout string
	}{
		{"the findings of a package", []string{"p"}, 1, loop + self},
		{"-checks takes the others away", []string{"-checks", "selfassign", "p"}, 1, self},
		{"the pattern of a tree", []string{"..."}, 1, loop + self + "r/r.vare:5:3: vet(deferblock): the deferred call runs at the end of this loop's body, not of the function\nr/r.vare:5:20: vet(ignore): //vare:vet-ignore deferblock needs a reason\n"},
		{"a finding with its comment", []string{"q"}, 0, ""},
		{"a check that does not exist", []string{"-checks", "nothing", "p"}, 2, ""},
	} {
		out := vetRun(tt.args...)
		if out.exit != tt.exit || string(out.stdout) != tt.stdout {
			t.Errorf("%s: exit code %d, stdout %q (stderr %q), want %d and %q", tt.name, out.exit, out.stdout, out.stderr, tt.exit, tt.stdout)
		}
	}
	if out := vetRun("-checks", "nothing", "p"); !strings.HasPrefix(string(out.stderr), "vet: no check is called nothing") {
		t.Errorf("standard error output %q", out.stderr)
	}
}

// TestVetFixturesBuild: the fixtures of the memory checks (M56, M57, M59) are programs that are
// wrong on purpose, so they are built with both backends and never run (the rules of step 42.9
// for them): a fixture is a directory of tools/vet/checks/testdata whose files say package main.
// The ones of the other checks are packages of a library and are not built.
func TestVetFixturesBuild(t *testing.T) {
	compiler := testutil.BuildCompiler(t)
	env := testutil.CompilerEnv(compiler)
	root := filepath.Join(repoRoot, "tools", "vet", "checks", "testdata")
	var dirs []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return err
		}
		files, err := filepath.Glob(filepath.Join(path, "*.vare"))
		if err != nil || len(files) == 0 {
			return err
		}
		for _, f := range files {
			text, err := os.ReadFile(f)
			if err != nil {
				return err
			}
			if !strings.HasPrefix(string(text), "package main\n") {
				return nil
			}
		}
		dirs = append(dirs, path)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(dirs)
	if len(dirs) == 0 {
		t.Fatal("no fixture is a program")
	}
	out := t.TempDir()
	for _, dir := range dirs {
		rel, err := filepath.Rel(repoRoot, dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, backend := range []string{"native", "c"} {
			exe := filepath.Join(out, strings.ReplaceAll(rel, string(filepath.Separator), "_")+"-"+backend)
			res, err := run(env, repoRoot, compiler, "build", "-backend", backend, "-o", exe, rel)
			if err != nil {
				t.Fatal(err)
			}
			if res.exit != 0 {
				t.Errorf("%s with the backend %s: exit code %d\n%s%s", rel, backend, res.exit, res.stdout, res.stderr)
			}
		}
	}
}
