package profile_test

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/profile"
	"github.com/rm4n0s/varemara/internal/source"
)

// handler is the panic handler of a program that asks for the profile (SP-9).
const handler = `package main

import "runtime"

//vare:panic
func onPanic(p *runtime.Panic) {
	for {
	}
}
`

// program writes the files of a program, by their names, into a directory of the
// test, and returns the directory. A program without a panic handler gets the one above.
func program(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	written := maps.Clone(files)
	for name, text := range files {
		if filepath.Base(name) == "main.vare" && !strings.Contains(text, "//vare:panic") {
			written[filepath.Join(filepath.Dir(name), "handler.vare")] = handler
		}
	}
	for name, text := range written {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// check returns the diagnostics of a build of the program in dir, without writing
// it, one a line with the file, the line and the column.
func check(t *testing.T, opts build.Options) string {
	t.Helper()
	opts.CheckOnly = true
	res, err := build.Build(opts)
	if err != nil {
		t.Fatal(err)
	}
	res.Diags.Sort(res.Set)
	var lines []string
	for _, d := range res.Diags.List() {
		at := res.Set.Position(d.Pos)
		at.File = filepath.Base(at.File)
		lines = append(lines, at.String()+": "+d.Msg)
	}
	return strings.Join(lines, "\n")
}

// graphOf returns the call graph of the program in dir, and the lowered program.
func graphOf(t *testing.T, dir string) (*profile.Graph, *lower.Program) {
	t.Helper()
	set := source.NewSet()
	var diags source.Diagnostics
	conf := build.Config{Target: "linux/amd64", Layer: build.LayerSys}
	pkgs, err := conf.LoadProgram(dir, set, &diags)
	if err != nil {
		t.Fatal(err)
	}
	if diags.Len() > 0 {
		t.Fatalf("%s: %s", dir, diags.List()[0].Msg)
	}
	var lowered []lower.Package
	var packages []profile.Package
	for _, p := range pkgs {
		lowered = append(lowered, lower.Package{Path: p.Path, Result: p.Result, Assembled: p.Assembled()})
		packages = append(packages, profile.Package{Path: p.Path, Std: p.Std, Files: p.Files, Info: p.Result.Info})
	}
	prog, err := lower.Lower(lowered, set, &diags, lower.Options{Links: true})
	if err != nil {
		t.Fatal(err)
	}
	return profile.NewGraph(profile.Program{Lowered: prog, Set: set, Packages: packages}), prog
}

const recursive = `package main

func main() {
	context.allocator = nil
	println(down(3))
}

func down(n int) int {
	if n == 0 {
		return 0
	}
	return down(n - 1)
}
`

// TestProfileAsked: the rules are checked for a program whose vare.mod asks for them
// and for a build with the option, and for no other program. A profile that does not
// exist is a mistake of the line that names it.
// covers: VR-1401 VR-2013 VR-3202
func TestProfileAsked(t *testing.T) {
	const diagnostic = "main.vare:8:6: profile safety (SP-2): recursion: down->down"
	tests := []struct {
		name, mod, option, want string
	}{
		{"no module", "", "", ""},
		{"no line", "module a\n", "", ""},
		{"line", "module a\nprofile safety\n", "", diagnostic},
		{"option", "module a\n", "safety", diagnostic},
		{"option without a module", "", "safety", diagnostic},
		{"both", "module a\nprofile safety\n", "safety", diagnostic},
		{"another name", "module a\n\nprofile speed\n", "", "vare.mod:3:1: unknown profile speed: there is safety"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			files := map[string]string{"main.vare": recursive}
			if tt.mod != "" {
				files[build.ModFile] = tt.mod
			}
			if got := check(t, build.Options{Dir: program(t, files), Profile: tt.option}); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

// TestProfileOfAModule: the line of a module that the program needs does not count,
// and the rules of the program hold for the packages of that module.
// covers: VR-3203
func TestProfileOfAModule(t *testing.T) {
	for _, tt := range []struct {
		name, app, lib, want string
	}{
		{"the program asks", "profile safety\n", "", "down.vare:3:6: profile safety (SP-2): recursion: down.Down->down.Down"},
		{"the module asks", "", "profile safety\n", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := program(t, map[string]string{
				"app/vare.mod":       "module app\nreplace example.org/lib => ../lib\nrequire example.org/lib v1.0.0\n" + tt.app,
				"app/main.vare":      "package main\n\nimport \"example.org/lib/down\"\n\nfunc main() {\n\tcontext.allocator = nil\n\tprintln(down.Down(2))\n}\n",
				"lib/vare.mod":       "module example.org/lib\n" + tt.lib,
				"lib/down/down.vare": "package down\n\nfunc Down(n int) int {\n\tif n == 0 {\n\t\treturn 0\n\t}\n\treturn Down(n - 1)\n}\n",
			})
			if got := check(t, build.Options{Dir: filepath.Join(dir, "app")}); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

// TestProfileOfATest: the program of the tests of a package is not checked: it has a
// main of its own, and what it does it does for the tests.
// covers: VR-3204
func TestProfileOfATest(t *testing.T) {
	dir := program(t, map[string]string{
		"vare.mod":       "module a\nprofile safety\n",
		"main.vare":      recursive,
		"main_test.vare": "package main\n\nimport \"testing\"\n\nfunc TestDown(t *testing.T) {\n\tif down(2) != 0 {\n\t\tt.Error(\"down\")\n\t}\n}\n",
	})
	if got := check(t, build.Options{Dir: dir, Test: true}); got != "" {
		t.Errorf("got %q, want no diagnostic", got)
	}
}

// TestEveryCallHasItsTargets: in a program with every kind of call, each call by an
// address has a key, and the functions behind the keys are the ones that the program
// has as values. A program without the option has none of it, and is the same.
func TestEveryCallHasItsTargets(t *testing.T) {
	for _, dir := range []string{"../../examples/interfaces", "../../examples/threads", "../../testdata/run/40.5-call-methods", "../../testdata/run/5.4-maps"} {
		if _, err := os.Stat(dir); err != nil {
			t.Fatal(err)
		}
		graph, prog := graphOf(t, dir)
		direct, through := 0, 0
		for _, n := range graph.Nodes {
			for _, c := range n.Calls {
				if c.Stmt == nil {
					continue
				}
				if _, ok := c.Stmt.Fn.(*lower.FuncAddr); ok {
					direct++
					if c.Stmt.Through != "" || len(c.To) != 1 {
						t.Errorf("%s: %s: a call by name has the key %q and %d targets", dir, n.Name, c.Stmt.Through, len(c.To))
					}
					continue
				}
				through++
				if c.Stmt.Through == "" {
					t.Errorf("%s: %s: a call by an address without a key", dir, n.Name)
				}
				if len(c.To) != len(prog.Values[c.Stmt.Through]) {
					t.Errorf("%s: %s: %d targets for %d values", dir, n.Name, len(c.To), len(prog.Values[c.Stmt.Through]))
				}
			}
		}
		if direct == 0 || through == 0 {
			t.Errorf("%s has %d calls by name and %d by an address: the test needs both", dir, direct, through)
		}
	}
}

// TestThreadIsNoCall: what a thread runs is not called by the function that starts
// the thread.
// covers: VR-3207
func TestThreadIsNoCall(t *testing.T) {
	graph, prog := graphOf(t, "../../testdata/run/9.3-threads")
	if prog.Thread == nil {
		t.Fatal("the program starts no thread")
	}
	for _, n := range graph.Nodes {
		for _, c := range n.Calls {
			if slices.Contains(c.To, graph.Node(prog.Thread)) {
				t.Errorf("%s calls %s", n.Name, prog.Thread.Name)
			}
		}
	}
}

// TestStartKept: programs that keep SP-1 and SP-4 have no diagnostic: one on a system
// whose main starts with every statement that the start can have, and one without a
// system whose entry function seals the start.
// covers: VR-3210 VR-3212 VR-3215
func TestStartKept(t *testing.T) {
	hosted := program(t, map[string]string{"main.vare": `package main

import (
	"mem"
	"thread"
)

var early = mem.Heap()

//vare:startup
func memory() *mem.Arena { return mem.NewArena(1024, mem.Heap()) }

//vare:startup
func two() (mem.Allocator, int) { return memory(), 1 }

//vare:startup
func setup(f func() cant) {
	t, err := thread.Start(f)
	if err == nil {
		t.Detach()
	}
	_ = clone(func() {})
}

//vare:startup
//vare:export board_setup
func board() { setup(work) }

func work() cant {}

func main() {
	arena := memory()
	var other *mem.Arena = memory()
	var a, n = two()
	arena = (memory())
	context.temp, context.allocator = arena, a
	setup(func() cant {})
	t, err := thread.Start(work)
	_ = n
	_ = other
	_ = early
	if err == nil {
		t.Detach()
	}
}
`})
	if got := check(t, build.Options{Dir: hosted, Profile: profile.Safety}); got != "" {
		t.Errorf("got %s", got)
	}
	free := program(t, map[string]string{"main.vare": `package main

import (
	"mem"
	"runtime"
)

var memory [4096]byte

var fixed mem.Fixed

//vare:panic
func onPanic(p *runtime.Panic) {
	for {
	}
}

//vare:startup
func setup() { fixed = mem.NewFixed(memory[:]) }

//vare:export kmain
//vare:startup
func kmain() {
	setup()
	runtime.SealStart()
	context.allocator = fixed.Allocator()
	for {
	}
}
`})
	if got := check(t, build.Options{Dir: free, Profile: profile.Safety, Target: build.TargetFreestanding}); got != "" {
		t.Errorf("got %s", got)
	}
}
