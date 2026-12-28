package build

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/hosttest"
	"github.com/rm4n0s/varemara/internal/parser"
	"github.com/rm4n0s/varemara/internal/source"
)

// TestSplitTests checks how the files of a directory with its test files are
// split into those of the package and those of its outer test package
// (SPEC §15). A file is written as its name and the name of its package
// clause.
func TestSplitTests(t *testing.T) {
	tests := []struct {
		name      string
		files     []string
		wantName  string
		wantOwn   []string
		wantOuter []string
	}{
		{"no file", nil, "_", nil, nil},
		{"no test file", []string{"a.vare p"}, "p", []string{"a.vare"}, nil},
		{"test files of the package", []string{"a.vare p", "a_test.vare p"}, "p", []string{"a.vare", "a_test.vare"}, nil},
		{"both kinds", []string{"a.vare p", "a_test.vare p", "b_test.vare p_test"}, "p", []string{"a.vare", "a_test.vare"}, []string{"b_test.vare"}},
		{"the outer test file comes first", []string{"a_test.vare p_test", "b.vare p"}, "p", []string{"b.vare"}, []string{"a_test.vare"}},
		{"test files alone", []string{"a_test.vare p_test", "b_test.vare p"}, "p", []string{"b_test.vare"}, []string{"a_test.vare"}},
		{"outer test files alone", []string{"a_test.vare p_test"}, "p", nil, []string{"a_test.vare"}},
		{"a third name stays with the package", []string{"a.vare p", "a_test.vare q_test", "b_test.vare q"}, "p", []string{"a.vare", "a_test.vare", "b_test.vare"}, nil},
		{"a file that is no test file has no outer test package", []string{"a.vare p", "b.vare p_test"}, "p", []string{"a.vare", "b.vare"}, nil},
		{"a package whose own name ends in _test", []string{"a.vare p_test", "a_test.vare p_test", "b_test.vare p_test_test"}, "p_test", []string{"a.vare", "a_test.vare"}, []string{"b_test.vare"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			set := source.NewSet()
			var diags source.Diagnostics
			var files []*ast.File
			for _, file := range tt.files {
				name, clause, _ := strings.Cut(file, " ")
				src := &source.File{Name: name, Content: []byte("package " + clause + "\n")}
				files = append(files, parser.ParseFile(set.Add(src), &diags))
			}
			names := func(list []*ast.File) []string {
				var names []string
				for _, f := range list {
					names = append(names, set.Position(f.FileStart).File)
				}
				return names
			}
			name, own, outer := splitTests(files, set)
			if name != tt.wantName || !slices.Equal(names(own), tt.wantOwn) || !slices.Equal(names(outer), tt.wantOuter) {
				t.Errorf("name %s, own %v, outer %v; want %s, %v, %v", name, names(own), names(outer), tt.wantName, tt.wantOwn, tt.wantOuter)
			}
		})
	}
}

// runTestProgram builds the program of the tests of the package in dir with
// each backend that can be built here, runs it with -v, and compares what it
// prints.
func runTestProgram(t *testing.T, conf Config, dir, want string) {
	t.Helper()
	for _, backend := range hostBackends(t) {
		bin := filepath.Join(t.TempDir(), "tests")
		opts := Options{Dir: dir, Output: bin, Backend: backend, Test: true, Loader: conf}
		if backend == BackendNative {
			opts.CC = hosttest.LinkCC(t, "")
		}
		res, err := Build(opts)
		if err != nil {
			t.Fatal(err)
		}
		if res.Diags.Len() != 0 {
			t.Fatalf("%s: diagnostics:\n%s", backend, diagnostics(t, res.Set, res.Diags))
		}
		needRun(t, backend)
		cmd := hosttest.Timed(t, 60, bin, "-v")
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s: %v\n%s", backend, err, out)
		}
		if string(out) != want {
			t.Errorf("%s: the report:\n%swant:\n%s", backend, out, want)
		}
	}
}

// passed is the report of -v for tests that all pass, by their names.
func passed(path string, names ...string) string {
	var b strings.Builder
	for _, name := range names {
		b.WriteString("=== RUN   " + name + "\n--- PASS: " + name + " (0.00s)\n")
	}
	b.WriteString("PASS\nok  \t" + path + "\n")
	return b.String()
}

// writeTree writes the files of a tree into a new directory and returns it.
func writeTree(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for name, content := range files {
		if err := os.MkdirAll(filepath.Join(root, filepath.Dir(name)), 0o755); err != nil {
			t.Fatal(err)
		}
		write(t, root, name, content)
	}
	return root
}

// TestOuterPackages runs programs of tests with an outer test package.
func TestOuterPackages(t *testing.T) {
	needCC(t)
	const head = "// Written by the Varemara compiler for \"varemara test\". Do not edit.\npackage main\n\n"
	const module = "module example.com/m\n"
	test := func(clause, imports, name, body string) string {
		return "package " + clause + "\n\nimport (\n" + imports + "\t\"testing\"\n)\n\nfunc " + name + "(t *testing.T) {\n" + body + "}\n"
	}
	tests := []struct {
		name      string
		files     map[string]string
		dir       string // below the root of the tree
		wantMain  string // the package main behind its first lines, or ""
		wantNames []string
	}{
		{
			"outer test files alone, which do not import the package",
			map[string]string{"vare.mod": module, "a_test.vare": test("p_test", "", "TestA", "")},
			".",
			"import (\n\touter \"example.com/m_test\"\n\t\"testing\"\n\t\"fmt\"\n)\n\nfunc main() {\n\ttesting.SetFormat(fmt.Appendf, fmt.Appendln)\n" +
				"\ttests := [...]testing.Test{\n\t\t{Name: \"TestA\", F: outer.TestA},\n\t}\n\ttesting.Main(\"example.com/m\", tests[:])\n}\n",
			[]string{"TestA"},
		},
		{
			"test files alone, of both kinds",
			map[string]string{"vare.mod": module,
				"a_test.vare": test("p_test", "\t\"example.com/m\"\n", "TestA", "\tif p.Two() != 2 {\n\t\tt.Error(p.Two())\n\t}\n"),
				"b_test.vare": test("p", "", "TestB", "") + "\nfunc Two() int { return 2 }\n",
			},
			".",
			"import (\n\ttested \"example.com/m\"\n\touter \"example.com/m_test\"\n\t\"testing\"\n\t\"fmt\"\n)\n\nfunc main() {\n\ttesting.SetFormat(fmt.Appendf, fmt.Appendln)\n" +
				"\ttests := [...]testing.Test{\n\t\t{Name: \"TestB\", F: tested.TestB},\n\t\t{Name: \"TestA\", F: outer.TestA},\n\t}\n\ttesting.Main(\"example.com/m\", tests[:])\n}\n",
			[]string{"TestB", "TestA"},
		},
		{
			"the outer test package of a program imports it",
			map[string]string{"vare.mod": module,
				"main.vare":      "package main\n\nfunc Two() int { return 2 }\n\nfunc main() {}\n",
				"main_test.vare": test("main_test", "\t\"example.com/m\"\n", "TestTwo", "\tif main.Two() != 2 {\n\t\tt.Error(main.Two())\n\t}\n"),
			},
			".", "", []string{"TestTwo"},
		},
		{
			"a package that only the outer test package may import, and an internal one",
			map[string]string{"vare.mod": module,
				"kit/kit.vare":            "package kit\n\ntype T struct{ N int }\n",
				"kit/internal/in/in.vare": "package in\n\nfunc One() int { return 1 }\n",
				"kit/over/over.vare":      "package over\n\nimport \"example.com/m/kit\"\n\nfunc Of(t kit.T) int { return t.N }\n",
				"kit/kit_test.vare": test("kit_test", "\t\"example.com/m/kit\"\n\t\"example.com/m/kit/internal/in\"\n\t\"example.com/m/kit/over\"\n", "TestOver",
					"\tif got := over.Of(kit.T{N: in.One()}); got != 1 {\n\t\tt.Error(got)\n\t}\n"),
			},
			"kit", "", []string{"TestOver"},
		},
		{
			// Without outer test files, the path is free.
			"a package beside with the path of an outer test package",
			map[string]string{"vare.mod": module,
				"kit/kit.vare":      "package kit\n",
				"kit_test/a.vare":   "package kit_test\n\nfunc One() int { return 1 }\n",
				"kit/kit_test.vare": test("kit", "\t\"example.com/m/kit_test\"\n", "TestOne", "\tif kit_test.One() != 1 {\n\t\tt.Error(1)\n\t}\n"),
			},
			"kit", "", []string{"TestOne"},
		},
		{
			// The files of C are compiled once: the two packages
			// are in one directory.
			"a package with a file of C",
			map[string]string{"vare.mod": module,
				"c/two.c":       "int two(void) { return 2; }\n",
				"c/c.vare":      "package c\n\n//vare:extern\nfunc two() int32\n\nfunc Two() int32 { return two() }\n",
				"c/c_test.vare": test("c_test", "\t\"example.com/m/c\"\n", "TestTwo", "\tif c.Two() != 2 {\n\t\tt.Error(c.Two())\n\t}\n"),
			},
			"c", "", []string{"TestTwo"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := writeTree(t, tt.files)
			dir := filepath.Join(root, tt.dir)
			set := source.NewSet()
			var diags source.Diagnostics
			if _, err := (&Config{}).LoadTest(dir, set, &diags); err != nil {
				t.Fatal(err)
			}
			if diags.Len() != 0 {
				t.Fatalf("diagnostics:\n%s", diagnostics(t, set, &diags))
			}
			if tt.wantMain != "" {
				if got := testMainOf(t, set); got != head+tt.wantMain {
					t.Errorf("the package main:\n%swant:\n%s", got, head+tt.wantMain)
				}
			}
			path := "example.com/m"
			if tt.dir != "." {
				path += "/" + tt.dir
			}
			runTestProgram(t, Config{}, dir, passed(path, tt.wantNames...))
		})
	}
}

// TestOuterBenchmarks checks that the benchmarks of both packages are in the
// program, those of the package under test first.
func TestOuterBenchmarks(t *testing.T) {
	root := writeTree(t, map[string]string{
		"vare.mod":    "module example.com/m\n",
		"a_test.vare": "package p_test\n\nimport \"testing\"\n\nfunc BenchmarkA(b *testing.B) {}\n",
		"b_test.vare": "package p\n\nimport \"testing\"\n\nfunc BenchmarkB(b *testing.B) {}\n",
	})
	set := source.NewSet()
	var diags source.Diagnostics
	if _, err := (&Config{Bench: true}).LoadTest(root, set, &diags); err != nil {
		t.Fatal(err)
	}
	if diags.Len() != 0 {
		t.Fatalf("diagnostics:\n%s", diagnostics(t, set, &diags))
	}
	want := "\tbenchmarks := [...]testing.Benchmark{\n\t\t{Name: \"BenchmarkB\", F: tested.BenchmarkB},\n\t\t{Name: \"BenchmarkA\", F: outer.BenchmarkA},\n\t}\n"
	if got := testMainOf(t, set); !strings.Contains(got, want) {
		t.Errorf("the package main:\n%swant in it:\n%s", got, want)
	}
}

// TestOuterCycle: the package under test and its own test files cannot import a package that imports the package, also when the outer test package may.
// covers: VR-1306
func TestOuterCycle(t *testing.T) {
	root := writeTree(t, map[string]string{
		"vare.mod":       "module example.com/m\n",
		"a.vare":         "package p\n",
		"a_test.vare":    "package p\n\nimport _ \"example.com/m/over\"\n",
		"b_test.vare":    "package p_test\n\nimport _ \"example.com/m/over\"\n",
		"over/over.vare": "package over\n\nimport _ \"example.com/m\"\n",
	})
	set := source.NewSet()
	var diags source.Diagnostics
	if _, err := (&Config{}).LoadTest(root, set, &diags); err != nil {
		t.Fatal(err)
	}
	got := strings.ReplaceAll(diagnostics(t, set, &diags), root+"/", "")
	want := "over/over.vare:3:10: import cycle: example.com/m imports example.com/m/over, example.com/m/over imports example.com/m\n"
	if got != want {
		t.Errorf("diagnostics:\n%swant:\n%s", got, want)
	}
}

// libraryTree writes a tree of the standard library, the module std, with the
// packages of the real one and the files given: a package that has one of
// them is a directory with the files of the real package, if there is one,
// and the files given beside them.
func libraryTree(t *testing.T, files map[string]string) string {
	t.Helper()
	std, err := filepath.Abs("../../std")
	if err != nil {
		t.Fatal(err)
	}
	root := writeTree(t, files)
	write(t, root, ModFile, "module "+StdModule+"\n")
	// link puts a link into dir for what stands in from and not in dir.
	var link func(from, dir string)
	link = func(from, dir string) {
		entries, err := os.ReadDir(from)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			to := filepath.Join(dir, e.Name())
			switch info, err := os.Lstat(to); {
			case err != nil:
				if err := os.Symlink(filepath.Join(from, e.Name()), to); err != nil {
					t.Fatal(err)
				}
			case info.IsDir():
				link(filepath.Join(from, e.Name()), to)
			}
		}
	}
	link(std, root)
	return root
}

// TestOuterOfTheLibrary runs the tests of the outer test package of a package of the library which a test file of the package itself cannot
// have: the runtime and one that it imports, and one with //vare:nostep, whose
// outer test package has functions that are steps of a route (SPEC §12.3).
// covers: VR-1307
func TestOuterOfTheLibrary(t *testing.T) {
	needCC(t)
	relay, err := os.ReadFile(testdata + "nostep/lib/relay/relay.vare")
	if err != nil {
		t.Fatal(err)
	}
	root := libraryTree(t, map[string]string{
		"mem/outer_test.vare": `package mem_test

import (
	"mem"
	"testing"
)

func TestArena(t *testing.T) {
	var a mem.Arena
	_ = a
}
`,
		// The same for the tests of the real mem (steps 54.1 and 54.2), whose report
		// is not the one that this test is about either.
		"mem/tracking_test.vare":  "package mem_test\n",
		"mem/history_test.vare":   "package mem_test\n",
		"mem/reuse_test.vare":     "package mem_test\n", // step 54.2
		"mem/sites_test.vare":     "package mem_test\n", // step 55.2
		"runtime/outer_test.vare": "package runtime_test\n\nimport \"testing\"\n\nfunc TestRuntime(t *testing.T) {}\n",
		// The tree has the files of the real library for what it does not
		// have: this one takes the place of the real tests of the runtime
		// (std/runtime/reflect_test.vare), whose report is not the one
		// that this test is about.
		"runtime/reflect_test.vare":                     "package runtime_test\n",
		"runtime/profile_hosted_amd64_test.vare":        "package runtime_test\n", // step 43.4: the walk of the frames of a CPU profile
		"runtime/profile_hosted_arm64_test.vare":        "package runtime_test\n", // step 36.9: the same on arm64
		"runtime/clock_darwin_test.vare":                "package runtime_test\n", // step 50.2: sub-microsecond clock ticks
		"runtime/profile_hosted_darwin_amd64_test.vare": "package runtime_test\n",
		"runtime/profile_hosted_darwin_arm64_test.vare": "package runtime_test\n",
		"runtime/time_test.vare":                        "package runtime_test\n", // the clock of a thread
		"runtime/error_test.vare":                       "package runtime_test\n", // the largest block of an error
		"runtime/giveback_test.vare":                    "package runtime_test\n", // the memory that goes back to an arena
		"runtime/panic_test.vare":                       "package runtime_test\n", // step 31.4
		"runtime/edges_test.vare":                       "package runtime_test\n", // step 31.9
		"runtime/system_test.vare":                      "package runtime_test\n", // step 31.9
		"runtime/signals_test.vare":                     "package runtime_test\n", // step 48.5: what is for Unix of the tests of the system
		// ... and what a signal does in a process that starts.
		"runtime/process_sys_linux_amd64_test.vare": "package runtime_test\n",
		"runtime/page_sys_linux_arm64_test.vare":    "package runtime_test\n",
		"relay/relay.vare":                          string(relay),
		"relay/relay_test.vare": `package relay_test

import (
	"destiny"
	"relay"
	"testing"
)

func work() cant Broken {
	fail Broken("the work broke")
}

func through() cant {
	try relay.Call(work)
}

// The functions of this package are steps, and the one of relay between
// them is none.
func TestSteps(t *testing.T) {
	err := through()
	if !err.HasRoute(through->work.Broken) {
		t.Errorf("unexpected path: %s", err.Route())
	}
	t.Log(err.Route())
}

// The tags of the package under test, asked for by their routes: the
// function of relay that fails is no step, so its tag ends the route of
// the function that called it.
func refuse() cant {
	try relay.Refuse("no")
}

func open() cant {
	var b relay.Box
	try b.Open()
}

// The outcome of relay that grows, asked for by its route: the function of
// relay is no step, so the route ends with the function that called it.
func noted() {
	relay.Note()
}

func TestNote(t *testing.T) {
	tree := destiny.NewTree()
	defer tree.Free()
	context.fate = tree
	noted()
	context.fate = nil
	if !tree.HasRoute(noted.Noted) {
		t.Error("the outcome did not grow")
	}
}

func TestRefuse(t *testing.T) {
	err := refuse()
	if !err.HasRoute(refuse.Refused) {
		t.Errorf("unexpected path: %s", err.Route())
	}
	err = open()
	if !err.HasRoute(open.Empty) {
		t.Errorf("unexpected path: %s", err.Route())
	}
}
`,
	})
	t.Run("a package that the runtime imports", func(t *testing.T) {
		runTestProgram(t, Config{}, filepath.Join(root, "mem"), passed("mem", "TestArena"))
	})
	t.Run("the runtime itself", func(t *testing.T) {
		runTestProgram(t, Config{}, filepath.Join(root, "runtime"), passed("runtime", "TestRuntime"))
	})
	t.Run("a package with //vare:nostep", func(t *testing.T) {
		want := "=== RUN   TestSteps\n--- PASS: TestSteps (0.00s)\n    relay_test.vare:24: through->work.Broken\n" +
			"=== RUN   TestNote\n--- PASS: TestNote (0.00s)\n=== RUN   TestRefuse\n--- PASS: TestRefuse (0.00s)\nPASS\nok  \trelay\n"
		runTestProgram(t, Config{}, filepath.Join(root, "relay"), want)
	})
}
