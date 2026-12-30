package build

import (
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/hosttest"
	"github.com/rm4n0s/varemara/internal/routes"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/std"
)

// over is a standard library with the packages of a test over the real
// one.
type over struct {
	top, under fs.FS
}

// Open opens the file of the test's packages, or else the one of the
// library.
func (o over) Open(name string) (fs.File, error) {
	if f, err := o.top.Open(name); err == nil {
		return f, nil
	}
	return o.under.Open(name)
}

// relayLibrary returns the standard library with the package relay of
// testdata/build/nostep, a package with //vare:nostep.
func relayLibrary() Config {
	return Config{Std: over{os.DirFS(testdata + "nostep/lib"), std.FS}}
}

// wantNoStep is what the program of testdata/build/nostep prints: every
// route is the one of the program without the package relay in between
// (SPEC §12.3). The tag that a function of relay fails with ends the
// route of its caller, and the trace has the line of the fail statement.
const wantNoStep = `a call through the package: direct->work.Broken: the work broke
   true true
through two of its functions: twice->work.Broken: the work broke
its own tag: ask.Refused: the relay refuses
   true true
   no reason
ask.Refused
    ask at example.com/nostep/main.vare:23, fail at std/relay/relay.vare:24
a method: boxed->work.Broken: the work broke true
the tag of a method: boxed.Empty: the box is empty true
a place: main->keeper
under the place: keeper->work.Broken: the work broke
   true false
an outcome of the package: true true
   main->noted.Noted
`

// TestNoStep builds and runs a program over a package of the standard
// library that has //vare:nostep (SPEC §4.5, P30): no function of the
// package is a step of a route, and the routes that the program names
// are checked as if the package were not between (SPEC §8.6).
func TestNoStep(t *testing.T) {
	for _, tt := range []struct {
		name     string
		cc       string
		sanitize bool
	}{
		{"gcc", "gcc", false},
		{"clang with the sanitizers", "clang", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			needCC(t, tt.cc)
			t.Parallel()
			bin := filepath.Join(t.TempDir(), "nostep")
			res, err := Build(Options{Dir: testdata + "nostep", Output: bin, CC: hosttest.OpenCC(t, tt.cc), Sanitize: tt.sanitize, Loader: relayLibrary()})
			if err != nil {
				t.Fatal(err)
			}
			if res.Diags.Len() != 0 {
				t.Fatalf("diagnostics:\n%s", diagnostics(t, res.Set, res.Diags))
			}
			hosttest.NeedRuntime(t)
			cmd := hosttest.Timed(t, 60, bin)
			cmd.Env = append(os.Environ(), "VAREMARA_PRINT_FD=1")
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("%v\n%s", err, out)
			}
			if string(out) != wantNoStep {
				t.Errorf("the program prints:\n%s\nwant:\n%s", out, wantNoStep)
			}
		})
	}
}

// TestNoStepRoutes checks the routes that a program names through a
// package with //vare:nostep: a route cannot name a function of the
// package, and what stands on both sides of it must still be a call.
func TestNoStepRoutes(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "vare.mod", "module example.com/wrong\n")
	write(t, dir, "main.vare", `package main

import "relay"

func work() cant Broken {
	fail Broken("the work broke")
}

func other() cant Broken {
	fail Broken("the other broke")
}

func direct() cant {
	try relay.Call(work)
}

func ask() cant {
	try relay.Refuse("no reason")
}

func idle() {}

func noted() {
	relay.Note()
}

func main() {

	err := direct()
	println(err.HasRoute(direct->Call->work.Broken))
	println(err.HasRoute(idle->work))
	println(err.HasRoute(main->direct.Refused))
	println(err.HasRoute(main->ask.Empty))
	println(err.HasRoute(idle.Refused))
	println(err.HasRoute(ask.Refused), err.HasRoute(main->ask.Refused))
	println(err.HasRoute(main->noted.Noted), err.HasRoute(noted.Noted))
	println(err.HasRoute(main->idle.Noted))
	free(err)
	err = ask()
	free(err)
	err = other()
	free(err)
	idle()
	noted()
}
`)
	set := source.NewSet()
	var diags source.Diagnostics
	conf := relayLibrary()
	if _, err := conf.LoadProgram(dir, set, &diags); err != nil {
		t.Fatal(err)
	}
	got := strings.ReplaceAll(diagnostics(t, set, &diags), dir+"/", "")
	want := `main.vare:30:31: route: Call never stands in a route: a function of the package relay is no step (SPEC §12.3)
main.vare:31:29: route: idle never calls work
main.vare:32:36: route: direct has no tag Refused: it has no tags of its own
main.vare:33:33: route: ask has no tag Empty: it has no tags of its own
main.vare:34:28: route: idle has no tag Refused: it has no tags of its own
main.vare:37:34: route: idle has no tag Noted: it has no tags of its own
`
	if got != want {
		t.Errorf("diagnostics:\n%s\nwant:\n%s", got, want)
	}
}

// TestNoStepTree checks what "varemara cant" shows of a function that
// calls a package with //vare:nostep: the functions of the package are
// drawn, marked, and stand in no route.
func TestNoStepTree(t *testing.T) {
	set := source.NewSet()
	var diags source.Diagnostics
	conf := relayLibrary()
	pkgs, err := conf.LoadProgram(testdata+"nostep", set, &diags)
	if err != nil {
		t.Fatal(err)
	}
	if diags.Len() != 0 {
		t.Fatalf("diagnostics:\n%s", diagnostics(t, set, &diags))
	}
	g := CallGraph(pkgs)
	tests := []struct {
		name       string
		fn         string
		wantTree   string
		wantRoutes string
	}{
		{"a tag of the package", "ask", "ask\n└── Refuse (no step)\n    └── [Refused]", "ask.Refused"},
		// Behind a function value stands every function of its type
		// that is a value somewhere: the literal of relay.Twice too.
		{"a function behind a value", "direct", `direct
└── Call (no step)
    └── func() cant
        ├── Twice.func1 (no step)
        │   └── func() cant
        │       ├── Twice.func1 (recursive)
        │       └── work
        │           └── [Broken]
        └── work
            └── [Broken]`, "direct->work.Broken"},
		{"a method of the package", "boxed", `boxed
└── Box.Open (no step)
    ├── [Empty]
    └── func() cant
        ├── Twice.func1 (no step)
        │   └── func() cant
        │       ├── Twice.func1 (recursive)
        │       └── work
        │           └── [Broken]
        └── work
            └── [Broken]`, "boxed.Empty boxed->work.Broken"},
		{"a function of the package is not asked for", "Refuse", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nodes := g.Find(tt.fn)
			if tt.wantTree == "" {
				if len(nodes) != 0 {
					t.Errorf("Find(%s) has %d functions, want none: it is no step", tt.fn, len(nodes))
				}
				return
			}
			if len(nodes) != 1 {
				t.Fatalf("Find(%s) has %d functions", tt.fn, len(nodes))
			}
			if got := g.Tree(nodes[0]); got != tt.wantTree {
				t.Errorf("the tree:\n%s\nwant:\n%s", got, tt.wantTree)
			}
			routes, _ := g.Routes(nodes[0], 100)
			if got := strings.Join(routes, " "); got != tt.wantRoutes {
				t.Errorf("the routes: %s, want %s", got, tt.wantRoutes)
			}
		})
	}
}

// TestNoStepGrows checks what "varemara grows" shows of a function that
// calls a package with //vare:nostep: the outcomes of the package stand below the function that called.
// covers: VR-0624
func TestNoStepGrows(t *testing.T) {
	set := source.NewSet()
	var diags source.Diagnostics
	conf := relayLibrary()
	pkgs, err := conf.LoadProgram(testdata+"nostep", set, &diags)
	if err != nil {
		t.Fatal(err)
	}
	if diags.Len() != 0 {
		t.Fatalf("diagnostics:\n%s", diagnostics(t, set, &diags))
	}
	g := CallGraph(pkgs)
	nodes := g.Find("noted")
	if len(nodes) != 1 {
		t.Fatalf("Find(noted) has %d functions", len(nodes))
	}
	if got, want := g.GrowsTree(nodes[0]), "noted\n└── [Noted]"; got != want {
		t.Errorf("the tree:\n%s\nwant:\n%s", got, want)
	}
	list, end := g.GrowsRoutes(nodes[0], 100)
	if got := strings.Join(list, " "); got != "noted.Noted" || end != routes.Complete {
		t.Errorf("the routes: %s (end: %v), want noted.Noted", got, end)
	}
}

// TestThreadsFile checks the C of a program that starts threads: the
// function that a thread starts in, and a second file with what the
// runtime asks of pthreads (SPEC §16.6). A program without threads has
// neither.
func TestThreadsFile(t *testing.T) {
	needCC(t)
	tests := []struct {
		name    string
		dir     string
		threads bool
	}{
		{"a program that starts threads", "../../testdata/run/9.2-threads", true},
		{"a program that starts none", testdata + "app", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			work := t.TempDir()
			keep := filepath.Join(work, "kept")
			res, err := Build(Options{Dir: tt.dir, Output: filepath.Join(work, "prog"), Backend: BackendC, Keep: keep})
			if err != nil || res.Diags.Len() != 0 {
				t.Fatalf("err %v, %d diagnostics", err, res.Diags.Len())
			}
			code, err := os.ReadFile(filepath.Join(keep, "support/entry.c"))
			if err != nil {
				t.Fatal(err)
			}
			code = lineDirectives.ReplaceAll(code, nil)
			const entry = "void vr_thread_main(void *arg) {\n    vr_ctx ctx = {0};\n    runtime_threadMain(&ctx, arg);\n}\n"
			if got := strings.Contains(string(code), entry); got != tt.threads {
				t.Errorf("the C has the start of a thread: %v, want %v", got, tt.threads)
			}
			if strings.Contains(string(code), "pthread.h") {
				t.Error("the C of the program includes <pthread.h>")
			}
			helper, err := os.ReadFile(filepath.Join(keep, "support/threads.c"))
			if got := err == nil; got != tt.threads {
				t.Fatalf("the file threads.c was kept: %v, want %v (%v)", got, tt.threads, err)
			}
			if tt.threads && !strings.Contains(string(helper), "pthread_create(&thread, &attr, vr_thread_entry, arg)") {
				t.Error("threads.c does not start a thread")
			}
		})
	}

	// The second file cannot be written: a directory has its name.
	work := t.TempDir()
	keep := filepath.Join(work, "kept")
	if err := os.MkdirAll(filepath.Join(keep, "support/threads.c"), 0o755); err != nil {
		t.Fatal(err)
	}
	_, err := Build(Options{Dir: "../../testdata/run/9.2-threads", Output: filepath.Join(work, "prog"), Backend: BackendC, Keep: keep})
	wantError(t, err, TagCWriteFailed, "Build->cDriver.compile->cDriver.stage->writeText->WriteFile->Output.Commit.CWriteFailed")
}

// TestStrictSymbols: -keep with -strict-c leaves the list of the names that got
// a number, and the C has them; a build without the flag has no such file.
// covers c: VR-2085 VR-3138
func TestStrictSymbols(t *testing.T) {
	needCC(t)
	work := t.TempDir()
	keep := filepath.Join(work, "kept")
	const dir = "../../testdata/run/28.4-types"
	if _, err := Build(Options{Dir: dir, Output: filepath.Join(work, "prog"), StrictC: true, Keep: keep}); err != nil {
		t.Fatal(err)
	}
	list, err := os.ReadFile(filepath.Join(keep, "symbols.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	code, err := os.ReadFile(filepath.Join(keep, "program.c"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(string(list), "\n"), "\n")
	if lines[0] != "name\tsymbol" || len(lines) < 10 {
		t.Fatalf("symbols.tsv has %d lines and starts with %q", len(lines), lines[0])
	}
	for i, line := range lines[1:] {
		name, symbol, _ := strings.Cut(line, "\t")
		if want := "v" + strconv.Itoa(i+1) + "_" + symbol; name != want || len(symbol) < 32 {
			t.Errorf("line %d: %q, want the name %s", i+2, line, want)
		}
	}
	const one, two = "main_aVeryLongNameThatSaysWhatItDoesOne", "main_aVeryLongNameThatSaysWhatItDoesTwo"
	if !strings.Contains(string(list), "_"+one+"\t"+one+"\n") || !strings.Contains(string(list), "_"+two+"\t"+two+"\n") {
		t.Errorf("symbols.tsv lacks %s or %s", one, two)
	}
	if strings.Contains(string(code), " "+one+"(") || !strings.Contains(string(code), "_"+one+"(") {
		t.Errorf("the C does not have %s with its number", one)
	}

	// The list cannot be written: a directory has its name.
	other := filepath.Join(work, "other")
	if err := os.MkdirAll(filepath.Join(other, "symbols.tsv"), 0o755); err != nil {
		t.Fatal(err)
	}
	_, err = Build(Options{Dir: dir, Output: filepath.Join(work, "prog"), StrictC: true, Keep: other})
	wantError(t, err, TagSymbolsWriteFailed, "Build->writeSymbols->writeText->WriteFile->Output.Commit.SymbolsWriteFailed")
}
