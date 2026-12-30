package frontcompat

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/hosttest"
	"github.com/rm4n0s/varemara/internal/testutil"
)

// TestVetOfTheRepository: "varemara vet std/... tools/..." finds nothing and ends with the
// exit code 0 (step 42.9, SPEC §25.2): the library and the tools pass every default check,
// where a finding that is meant has its comment //vare:vet-ignore with the reason.
func TestVetOfTheRepository(t *testing.T) {
	testutil.NeedRuntime(t)
	compiler := testutil.BuildCompiler(t)
	env := testutil.CompilerEnv(compiler)
	out, err := runWithin(repoLimit, env, repoRoot, compiler, "vet", "std/...", "tools/...")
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
	testutil.NeedRuntime(t)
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
	hosttest.SetOpenCC(t) // the programs are built and not run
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
	backends := []string{"native", "c"}
	if !testutil.Native() {
		t.Log("the native backend writes programs for linux/amd64: the fixtures are built through C alone")
		backends = []string{"c"}
	}
	out := t.TempDir()
	for _, dir := range dirs {
		rel, err := filepath.Rel(repoRoot, dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, backend := range backends {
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

// TestVetMemoryChecks: the memory checks of SPEC §27.3 as a user runs them (step 56.3): the
// findings in the order of the lines, the selection by -checks, the comment with a reason that
// silences one, and a mistake of the compiler (a direct "return &x"), which is the compiler's
// and is no finding.
func TestVetMemoryChecks(t *testing.T) {
	testutil.NeedRuntime(t)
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
	const body = "package m\n\nimport \"mem\"\n\ntype T struct{ n int }\n\nfunc f(a mem.Allocator) *int {\n\tvar x int\n\tfree(&x)\n\tp := new(T, a)\n\tfree(p, a)\n\tfree(p, a)\n\tprintln(p.n)\n\t_ = new(T)\n\ty := 1\n\tr := &y\n\treturn r%s\n}\n"
	write("vare.mod", "module example.org/vetmem\n")
	write("m/m.vare", strings.Replace(body, "%s", "", 1))
	write("n/n.vare", strings.Replace(strings.Replace(body, "package m", "package n", 1), "%s", " //vare:vet-ignore stackescape the address is for the test", 1))
	write("d/d.vare", "package d\n\nfunc f() *int {\n\tx := 1\n\treturn &x\n}\n")
	write("o/o.vare", "package o\n\n// vet:borrow src\nfunc CopyInto(dst []byte, src []byte) []byte {\n\tcopy(dst, src)\n\treturn dst\n}\n")
	const (
		view   = "m/m.vare:9:2: vet(viewfree): free of &x: the address of the local variable x\n"
		double = "m/m.vare:12:2: vet(doublefree): free of p: p was allocated at m/m.vare:10:7 and freed at m/m.vare:11:2\n"
		after  = "m/m.vare:13:10: vet(useafterfree): read of p.n: p was allocated at m/m.vare:10:7 and freed at m/m.vare:11:2\n"
		lost   = "m/m.vare:14:6: vet(lostmemory): the result of new is new memory and is dropped\n"
		escape = "m/m.vare:17:9: vet(stackescape): return of r: r is the address of the local variable y, set at m/m.vare:16:7, which is gone when the function returns; take the memory from an allocator\n"
	)
	vetRun := func(args ...string) outcome {
		t.Helper()
		out, err := run(env, dir, compiler, append([]string{"vet"}, args...)...)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	for _, tt := range []struct {
		name   string
		args   []string
		exit   int
		stdout string
	}{
		{"every check", []string{"m"}, 1, view + double + after + lost + escape},
		{"the checks of M56 by name", []string{"-checks", "doublefree,useafterfree,viewfree,stackescape,wrongallocator,lostmemory", "m"}, 1, view + double + after + lost + escape},
		{"one check", []string{"-checks", "doublefree", "m"}, 1, double},
		{"a finding with its comment", []string{"n"}, 1, strings.ReplaceAll(view+double+after+lost, "m/m.vare", "n/n.vare")},
		{"the audit of the contracts, by name", []string{"-checks", "missingownership", "o"}, 1, "o/o.vare:4:15: vet(missingownership): o.CopyInto parameter dst needs vet:borrow dst or vet:own dst\n" +
			"o/o.vare:4:39: vet(missingownership): o.CopyInto result 1 needs vet:result 1 own or vet:result 1 borrow <parameter>\n"},
		{"not by default", []string{"o"}, 0, ""},
	} {
		out := vetRun(tt.args...)
		if out.exit != tt.exit || string(out.stdout) != tt.stdout {
			t.Errorf("%s: exit code %d, stdout %q (stderr %q), want %d and %q", tt.name, out.exit, out.stdout, out.stderr, tt.exit, tt.stdout)
		}
	}
	if out := vetRun("-checks", "stackescape", "n"); out.exit != 0 || len(out.stdout) != 0 {
		t.Errorf("the comment with its reason: exit code %d, stdout %q", out.exit, out.stdout)
	}
	if out := vetRun("d"); out.exit != 2 || len(out.stdout) != 0 || !strings.Contains(string(out.stderr), "cannot return the address of x") {
		t.Errorf("a direct return of an address: exit code %d, stdout %q, stderr %q", out.exit, out.stdout, out.stderr)
	}
}

// TestVetControlFlowExamples runs the command over the example of SPEC §27.3 and over programs
// that need what step 57 follows (a join of two arms, the block of a loop that a break leaves, an
// arena that is reset): the lines are those that the spec shows, a finding of the checks never
// changes what a build says, and a mistake of the program is the compiler's diagnostic.
func TestVetControlFlowExamples(t *testing.T) {
	testutil.NeedRuntime(t)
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
	write("vare.mod", "module example.org/flow\n")
	// The example of §27.3: p := new(int), q := p, free(p), then free(q) on successive lines.
	write("a/main.vare", "package main\n\nfunc main() {\n\tp := new(int)\n\tq := p\n\tfree(p)\n\tfree(q)\n}\n")
	write("b/main.vare", "package b\n\nimport \"mem\"\n\ntype T struct{ n int }\n\nfunc join(a mem.Allocator, n int) {\n\tp := new(T, a)\n\tif n > 0 {\n\t\tfree(p, a)\n\t} else {\n\t\tfree(p, a)\n\t}\n\tfree(p, a)\n}\n\nfunc reset(a mem.Allocator) int {\n\tar := mem.NewArena(1024, a)\n\tp := new(T, ar.Allocator())\n\tar.Reset()\n\treturn p.n\n}\n\nfunc loop(a mem.Allocator, n int) {\n\tfor i := 0; i < n; i++ {\n\t\tq := new(T, a)\n\t\tdefer free(q, a)\n\t\tif i > 2 {\n\t\t\tfree(q, a)\n\t\t\tbreak\n\t\t}\n\t}\n}\n")
	write("c/main.vare", "package main\n\nfunc main() {\n\tvar x int = \"s\"\n}\n")
	run := func(args ...string) outcome {
		t.Helper()
		out, err := run(env, dir, compiler, args...)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	const (
		example = "a/main.vare:7:2: vet(doublefree): free of q: q aliases p allocated at a/main.vare:4:7 and freed at a/main.vare:6:2\n"
		join    = "b/main.vare:14:2: vet(doublefree): free of p: p was allocated at b/main.vare:8:7 and freed at b/main.vare:10:3\n"
		reset   = "b/main.vare:21:9: vet(useafterfree): read of p.n: p was allocated at b/main.vare:19:7 and released by ar.Reset() at b/main.vare:20:2\n"
		cleanup = "b/main.vare:27:9: vet(doublefree): deferred free of q runs at the end of its block: q was allocated at b/main.vare:26:8 and freed at b/main.vare:29:4\n"
	)
	if out := run("vet", "a"); out.exit != 1 || string(out.stdout) != example {
		t.Errorf("the example of §27.3: exit code %d, stdout %q, stderr %q, want 1 and %q", out.exit, out.stdout, out.stderr, example)
	}
	if out := run("vet", "-checks", "doublefree,useafterfree", "b"); out.exit != 1 || string(out.stdout) != join+reset+cleanup {
		t.Errorf("joins, arenas and cleanup: exit code %d, stdout %q, stderr %q, want 1 and %q", out.exit, out.stdout, out.stderr, join+reset+cleanup)
	}
	if out := run("vet", "-checks", "useafterfree", "b"); out.exit != 1 || string(out.stdout) != reset {
		t.Errorf("one check: exit code %d, stdout %q", out.exit, out.stdout)
	}
	// The findings are not errors of the program: it builds, and says nothing of them.
	if out := run("build", "-o", filepath.Join(dir, "a.out"), "a"); out.exit != 0 || len(out.stdout) != 0 || len(out.stderr) != 0 {
		t.Errorf("build of a program with a finding: exit code %d, stdout %q, stderr %q", out.exit, out.stdout, out.stderr)
	}
	// A mistake of the program is the compiler's diagnostic, for build and for vet.
	build, vet := run("build", "-o", filepath.Join(dir, "c.out"), "c"), run("vet", "c")
	if build.exit != 1 || vet.exit != 2 || len(vet.stdout) != 0 || !strings.Contains(string(build.stderr), "c/main.vare:4:14") || string(build.stderr) != string(vet.stderr) {
		t.Errorf("a mistake of the program: build exit code %d, stderr %q; vet exit code %d, stdout %q, stderr %q", build.exit, build.stderr, vet.exit, vet.stdout, vet.stderr)
	}
}
