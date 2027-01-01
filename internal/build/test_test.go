package build

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/rm4n0s/varemara/internal/hosttest"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/std"
)

const vtestdata = "../../testdata/vtest/"

// testMainOf returns the file that LoadTest wrote for the package main.
func testMainOf(t *testing.T, set *source.Set) string {
	t.Helper()
	for _, f := range set.Files() {
		if filepath.Base(f.Name) == TestMainFile {
			return string(f.Content)
		}
	}
	t.Fatal("no " + TestMainFile + " in the set")
	return ""
}

// TestLoadTest checks the program that tests a package: the package
// main that is written for it, with the tests in the order of the
// source, and the packages in the order in which they start.
func TestLoadTest(t *testing.T) {
	const head = "// Written by the Varemara compiler for \"varemara test\". Do not edit.\npackage main\n\n"
	tests := []struct {
		name      string
		dir       string
		wantPath  string // the import path of the package under test
		wantMain  string // the package main, after its first lines
		wantDiags string
	}{
		{"the tests of two files, by file and then by place", vtestdata + "8.1-verbose", "8.1-verbose",
			"import (\n\ttested \"8.1-verbose\"\n\t\"testing\"\n\t\"fmt\"\n)\n\nfunc main() {\n\ttesting.SetFormat(fmt.Appendf, fmt.Appendln)\n\ttests := [...]testing.Test{\n" +
				"\t\t{Name: \"TestZeroCount\", F: tested.TestZeroCount},\n\t\t{Name: \"TestCount\", F: tested.TestCount},\n" +
				"\t\t{Name: \"TestSame\", F: tested.TestSame},\n\t\t{Name: \"TestAfterSame\", F: tested.TestAfterSame},\n" +
				"\t}\n\ttesting.Main(\"8.1-verbose\", tests[:])\n}\n", ""},
		{"a method and Testify are no tests", vtestdata + "8.1-pass", "8.1-pass",
			"import (\n\ttested \"8.1-pass\"\n\t\"testing\"\n\t\"fmt\"\n)\n\nfunc main() {\n\ttesting.SetFormat(fmt.Appendf, fmt.Appendln)\n\ttests := [...]testing.Test{\n" +
				"\t\t{Name: \"TestAdd\", F: tested.TestAdd},\n\t\t{Name: \"TestDiv\", F: tested.TestDiv},\n\t\t{Name: \"TestHalf\", F: tested.TestHalf},\n" +
				"\t}\n\ttesting.Main(\"8.1-pass\", tests[:])\n}\n", ""},
		{"a fuzz function, with its tests: the fuzz functions are handed over with the host", vtestdata + "42.11-seeds", "example.org/seeds",
			"import (\n\ttested \"example.org/seeds\"\n\t\"testing\"\n\t\"fmt\"\n\t\"testing/fuzzhost\"\n)\n\nfunc main() {\n\ttesting.SetFormat(fmt.Appendf, fmt.Appendln)\n\tfuzzers := [...]testing.Fuzzer{\n\t\t{Name: \"FuzzSplit\", F: tested.FuzzSplit},\n\t}\n\ttesting.SetFuzzers(fuzzers[:], fuzzhost.Host())\n\ttests := [...]testing.Test{\n" +
				"\t\t{Name: \"TestSplit\", F: tested.TestSplit},\n" +
				"\t}\n\ttesting.Main(\"example.org/seeds\", tests[:])\n}\n", ""},
		{"a function with the name of a fuzz function and another signature", testdata + "tests-fuzz-signature", "tests-fuzz-signature",
			"", testdata + "tests-fuzz-signature/sign_test.vare:5:6: wrong signature for FuzzOfATest, must be: func FuzzOfATest(f *testing.F)\n"},
		{"no tests", vtestdata + "8.1-notests", "8.1-notests",
			"import \"testing\"\n\nfunc main() {\n\ttesting.Main(\"8.1-notests\", nil)\n}\n", ""},
		{"a program with tests", vtestdata + "8.1-program", "example.com/shop",
			"import (\n\ttested \"example.com/shop\"\n\t\"testing\"\n\t\"fmt\"\n)\n\nfunc main() {\n\ttesting.SetFormat(fmt.Appendf, fmt.Appendln)\n\ttests := [...]testing.Test{\n" +
				"\t\t{Name: \"TestOrder\", F: tested.TestOrder},\n\t\t{Name: \"TestOrderTooMuch\", F: tested.TestOrderTooMuch},\n" +
				"\t}\n\ttesting.Main(\"example.com/shop\", tests[:])\n}\n", ""},
		{"functions with the name of a test and another signature", testdata + "tests-signature", "tests-signature",
			"import (\n\ttested \"tests-signature\"\n\t\"testing\"\n\t\"fmt\"\n)\n\nfunc main() {\n\ttesting.SetFormat(fmt.Appendf, fmt.Appendln)\n\ttests := [...]testing.Test{\n" +
				"\t\t{Name: \"TestGood\", F: tested.TestGood},\n\t\t{Name: \"Test\", F: tested.Test},\n\t\t{Name: \"Test1\", F: tested.Test1},\n" +
				"\t}\n\ttesting.Main(\"tests-signature\", tests[:])\n}\n",
			testdata + "tests-signature/sign_test.vare:7:6: wrong signature for TestResult, must be: func TestResult(t *testing.T)\n" +
				testdata + "tests-signature/sign_test.vare:9:6: wrong signature for TestNoParameter, must be: func TestNoParameter(t *testing.T)\n" +
				testdata + "tests-signature/sign_test.vare:11:6: wrong signature for TestValue, must be: func TestValue(t *testing.T)\n" +
				testdata + "tests-signature/sign_test.vare:13:6: wrong signature for TestOtherT, must be: func TestOtherT(t *testing.T)\n" +
				testdata + "tests-signature/sign_test.vare:15:6: wrong signature for TestTwo, must be: func TestTwo(t *testing.T)\n" +
				testdata + "tests-signature/sign_test.vare:17:6: wrong signature for TestCant, must be: func TestCant(t *testing.T)\n" +
				testdata + "tests-signature/sign_test.vare:19:6: wrong signature for TestMany, must be: func TestMany(t *testing.T)\n" +
				testdata + "tests-signature/sign_test.vare:21:6: wrong signature for TestGeneric, must be: func TestGeneric(t *testing.T)\n"},
		{"functions with the name of a benchmark and another signature", testdata + "tests-bench-signature", "tests-bench-signature",
			"import \"testing\"\n\nfunc main() {\n\ttesting.Main(\"tests-bench-signature\", nil)\n}\n",
			testdata + "tests-bench-signature/sign_test.vare:6:6: wrong signature for BenchmarkNoParameter, must be: func BenchmarkNoParameter(b *testing.B)\n" +
				testdata + "tests-bench-signature/sign_test.vare:8:6: wrong signature for BenchmarkOfATest, must be: func BenchmarkOfATest(b *testing.B)\n" +
				testdata + "tests-bench-signature/sign_test.vare:10:6: wrong signature for BenchmarkResult, must be: func BenchmarkResult(b *testing.B)\n" +
				testdata + "tests-bench-signature/sign_test.vare:12:6: wrong signature for TestOfABenchmark, must be: func TestOfABenchmark(t *testing.T)\n"},
		{"a package with the import path main", testdata + "tests-main/main", "main", "",
			testdata + "tests-main/main/x.vare:4:1: a package with the import path main cannot be tested: give its module a vare.mod with another path\n"},
		{"a package of the standard library, in its tree", "../../std/testing", "testing", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			set := source.NewSet()
			var diags source.Diagnostics
			pkgs, err := (&Config{}).LoadTest(tt.dir, set, &diags)
			if err != nil {
				t.Fatal(err)
			}
			if got := diagnostics(t, set, &diags); got != tt.wantDiags {
				t.Errorf("diagnostics:\n%swant:\n%s", got, tt.wantDiags)
			}
			if len(pkgs) < 3 {
				t.Fatalf("%d packages", len(pkgs))
			}
			root := pkgs[len(pkgs)-1]
			var tested *Package
			for _, p := range pkgs[:len(pkgs)-1] {
				if p.Path == tt.wantPath {
					tested = p
				}
			}
			if tested == nil {
				t.Fatalf("no package %s in the program", tt.wantPath)
			}
			if root.Path != "main" || root.Name != "main" {
				t.Errorf("the last package is %s (%s), want main", root.Path, root.Name)
			}
			if pkgs[0].Path != "runtime" && pkgs[0].Path != "unsafe" {
				t.Errorf("the first package is %s, want the runtime or what it imports", pkgs[0].Path)
			}
			if tt.wantMain != "" {
				if got := testMainOf(t, set); got != head+tt.wantMain {
					t.Errorf("the package main:\n%swant:\n%s", got, head+tt.wantMain)
				}
			}
		})
	}

	t.Run("the library of the tree is the one that is tested", func(t *testing.T) {
		set := source.NewSet()
		var diags source.Diagnostics
		pkgs, err := (&Config{}).LoadTest("../../std/testing", set, &diags)
		if err != nil || diags.Len() != 0 {
			t.Fatalf("err %v, diagnostics:\n%s", err, diagnostics(t, set, &diags))
		}
		tests := 0
		for _, p := range pkgs {
			if p.Path != TestingPath {
				continue
			}
			tests++
			// Its files are those of the tree, the test files too.
			if !p.Std || p.Source != "std/testing" || len(p.Files) < 3 || p.Dir != "../../std/testing" {
				t.Errorf("testing: Std %v, Source %s, Dir %s, %d files", p.Std, p.Source, p.Dir, len(p.Files))
			}
		}
		if tests != 1 {
			t.Errorf("the program has the package testing %d times, want once", tests)
		}
		main := testMainOf(t, set)
		if !strings.Contains(main, "import (\n\t\"testing\"\n\t\"fmt\"\n)\n") || !strings.Contains(main, "{Name: \"TestVerbs\", F: testing.TestVerbs},") || strings.Contains(main, "tested") {
			t.Errorf("the package main:\n%s", main)
		}
	})
}

// TestLoadTestErrors checks the errors of the compiler that LoadTest can end with, by their routes.
// covers: VR-3070
func TestLoadTestErrors(t *testing.T) {
	work := t.TempDir()
	empty := filepath.Join(work, "empty")
	if err := os.Mkdir(empty, 0o755); err != nil {
		t.Fatal(err)
	}
	// A standard library with a runtime and without the package
	// testing, and one without a runtime.
	runtimeOnly := fstest.MapFS{}
	entries, err := std.FS.ReadDir("runtime")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue // runtime/pprof is a package of its own
		}
		data, err := std.FS.ReadFile("runtime/" + entry.Name())
		if err != nil {
			t.Fatal(err)
		}
		runtimeOnly["runtime/"+entry.Name()] = &fstest.MapFile{Data: data}
	}
	tests := []struct {
		name      string
		conf      Config
		dir       string
		wantTag   string
		wantRoute string
	}{
		{"a file", Config{}, vtestdata + "8.1-pass/calc.vare", TagNotADirectory, "Config.LoadTest.NotADirectory"},
		{"no such directory", Config{}, filepath.Join(work, "none"), TagModuleNotFound, "Config.LoadTest->Config.findModule->FindModule.ModuleNotFound"},
		{"a directory without source files", Config{}, empty, TagNoSourceFiles, "Config.LoadTest->loader.parse->loader.sources.NoSourceFiles"},
		{"a library without the package testing", Config{Std: runtimeOnly}, vtestdata + "8.1-notests", TagTestingNotFound, "Config.LoadTest.TestingNotFound"},
		{"a library without a runtime", Config{Std: fstest.MapFS{}}, vtestdata + "8.1-notests", TagRuntimeNotFound, "Config.LoadTest.RuntimeNotFound"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			set := source.NewSet()
			var diags source.Diagnostics
			_, err := tt.conf.LoadTest(tt.dir, set, &diags)
			wantError(t, err, tt.wantTag, tt.wantRoute)
		})
	}
}

// TestBuildTests builds the program of the tests of a package, keeps
// its C, and runs it: the tests fail with the exit code 1, and the C
// declares the function that a test jumps back to as one that returns
// twice (SPEC §15).
func TestBuildTests(t *testing.T) {
	needCC(t)
	work := t.TempDir()
	keep := filepath.Join(work, "kept")
	bin := filepath.Join(work, "tests")
	res, err := Build(Options{Dir: vtestdata + "8.1-fatal", Output: bin, Backend: BackendC, Keep: keep, Test: true})
	if err != nil || res.Diags.Len() != 0 {
		t.Fatalf("err %v, diagnostics:\n%s", err, diagnostics(t, res.Set, res.Diags))
	}
	code := keptC(t, keep)
	code = lineDirectives.ReplaceAll(code, nil)
	prefix, save := symbolPrefix(targetOf("", "")), "_setjmp"
	if targetOf("", "").System == "darwin" {
		save = "setjmp" // std/runtime/os_libc_darwin.vare says why
	}
	for _, want := range []string{
		"\nint32_t runtime_JumpSave(runtime_JumpBuf *buf) __asm__(\"" + prefix + save + "\") __attribute__((returns_twice));\n",
		"\nvoid runtime_Jump(runtime_JumpBuf *buf, int32_t value) __asm__(\"" + prefix + "longjmp\");\n",
		"\nstatic void _8_1_fatal_TestFatal(vr_ctx *ctx, testing_T *t) {\n",
	} {
		if !strings.Contains(string(code), want) {
			t.Errorf("the C has no %q", want)
		}
	}
	hosttest.NeedRuntime(t)
	out, err := hosttest.Timed(t, 60, bin, "-run", "TestFatalNoFormat").Output()
	exit, isExit := err.(*exec.ExitError)
	if !isExit || exit.ExitCode() != 1 {
		t.Errorf("the tests end with %v, want the exit code 1", err)
	}
	want := "--- FAIL: TestFatalNoFormat (0.00s)\n    parse_test.vare:48: Fatal ends the test too: 3 true\nFAIL\nFAIL\t8.1-fatal\n"
	if string(out) != want {
		t.Errorf("output:\n%swant:\n%s", out, want)
	}
}

// TestSymbolPrefix: only a program for macOS has something in front of its names
// of C; one for no system is an ELF file, whatever machine built it.
func TestSymbolPrefix(t *testing.T) {
	for _, tt := range []struct{ target, host, want string }{
		{"", "linux", ""},
		{"linux/amd64", "linux", ""},
		{TargetFreestanding, "linux", ""},
		{"", "darwin", "_"},
		{"darwin/arm64", "darwin", "_"},
		{TargetFreestanding, "darwin", ""},
	} {
		target := tt.target
		if target == "" {
			target = tt.host + "/arm64"
		}
		if got := symbolPrefix(targetOf(target, "")); got != tt.want {
			t.Errorf("symbolPrefix(%q, %q) = %q, want %q", tt.target, tt.host, got, tt.want)
		}
	}
}

// TestTestTags checks the list of the tags that the ledger of a test
// program asks about (SPEC §15): the tags of the cant lists and of the
// grows lists of the package under test, without those of its test
// files, of an interface and of other packages.
func TestTestTags(t *testing.T) {
	tests := []struct {
		name string
		dir  string
		want string // the tags, each as its function and its name
	}{
		{"three tags of two methods", vtestdata + "8.3-untested", "Account.Withdraw.Closed Account.Withdraw.NotEnough Account.Deposit.Negative"},
		{"a method behind an interface, a literal and a generic function", vtestdata + "8.3-tested",
			"Account.Withdraw.Closed Account.Withdraw.NotEnough Account.Deposit.Negative Limit.Allow.Refused Limit.Allow.NoLimit .Zero First.None"},
		{"the outcomes of the grows lists, in the order of the source", vtestdata + "10.9-ledger",
			"Shop.open.Opened Shop.open.Restocked Shop.sell.Sold Shop.sell.SoldOut Shop.sell.Haggled Shop.count.Counted Shop.count.Rich Shop.close.Closed Shop.close.Robbed Shop.close.Swept"},
		{"a package without a tag", vtestdata + "8.1-verbose", ""},
		{"the tags of another package are not asked for", vtestdata + "8.1-program", ""},
		{"nor those of the test files", "../../std/testing", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			set := source.NewSet()
			var diags source.Diagnostics
			pkgs, err := (&Config{}).LoadTest(tt.dir, set, &diags)
			if err != nil || diags.Len() != 0 {
				t.Fatalf("err %v, diagnostics:\n%s", err, diagnostics(t, set, &diags))
			}
			var got []string
			for _, tag := range TestTags(pkgs, set) {
				got = append(got, tag.Owner()+"."+tag.Name())
			}
			if strings.Join(got, " ") != tt.want {
				t.Errorf("tags: %s\nwant: %s", strings.Join(got, " "), tt.want)
			}
		})
	}

	t.Run("a program that is no test has none", func(t *testing.T) {
		set := source.NewSet()
		var diags source.Diagnostics
		pkgs, err := (&Config{}).LoadProgram("../../testdata/run/7.10-service", set, &diags)
		if err != nil || diags.Len() != 0 {
			t.Fatalf("err %v, %d diagnostics", err, diags.Len())
		}
		if tags := TestTags(pkgs, set); tags != nil {
			t.Errorf("%d tags", len(tags))
		}
	})
}

// ledgerDecl is how the list of the tags of a test program starts.
// lineDirectives matches the #line directives of C, which a test that looks for
// lines of the C written for one line of the source takes out: there is one
// before each line after the first (SPEC §27.4).
var lineDirectives = regexp.MustCompile(`(?m)^#line .*\n`)

var ledgerDecl = regexp.MustCompile(`\nconst array_[a-f0-9]{16} runtime_test_tags = \{\{`)

// TestLedgerInC builds the program of the tests of a package with tags
// and keeps its C: the program hands the list of the tags to the runtime before main runs. A program that is no test has no list.
// covers: VR-1591
func TestLedgerInC(t *testing.T) {
	needCC(t)
	work := t.TempDir()
	tests := []struct {
		name string
		opts Options
		want []string
		none []string
	}{
		{"a test program", Options{Dir: vtestdata + "8.3-untested", Test: true},
			[]string{
				" runtime_test_tags = {{(runtime_Tag *)&_8_3_untested_Account_Withdraw_Closed_tag, (runtime_Tag *)&_8_3_untested_Account_Withdraw_NotEnough_tag, (runtime_Tag *)&_8_3_untested_Account_Deposit_Negative_tag}};",
				// The variables of the packages get their values first: those
				// of fmt and of what it imports, which write the report. (The
				// C is compared without its #line directives.)
				"    runtime_setTestTags(ctx, (void *)(&runtime_test_tags), 3);\n    main_main(ctx);\n    return;\n}\n",
				"    runtime_ledgerLen = ",
			}, nil},
		{"a test program of a package without a tag", Options{Dir: vtestdata + "8.1-verbose", Test: true}, nil, []string{"runtime_test_tags", "runtime_setTestTags"}},
		{"a program", Options{Dir: "../../testdata/run/7.10-service"}, nil, []string{"runtime_test_tags", "runtime_setTestTags"}},
	}
	for i, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			keep := filepath.Join(work, "kept", string(rune('a'+i)))
			tt.opts.Output = filepath.Join(work, "program")
			tt.opts.Backend, tt.opts.Keep = BackendC, keep
			res, err := Build(tt.opts)
			if err != nil || res.Diags.Len() != 0 {
				t.Fatalf("err %v, diagnostics:\n%s", err, diagnostics(t, res.Set, res.Diags))
			}
			code := keptC(t, keep)
			code = lineDirectives.ReplaceAll(code, nil)
			for _, want := range tt.want {
				if !strings.Contains(string(code), want) {
					t.Errorf("the C has no %q", want)
				}
			}
			// The array suffix depends on its type, including the length.
			if len(tt.want) > 0 && !ledgerDecl.Match(code) {
				t.Errorf("the C has no declaration %s", ledgerDecl)
			}
			for _, none := range tt.none {
				if strings.Contains(string(code), none) {
					t.Errorf("the C has %q", none)
				}
			}
		})
	}
}

// TestLoadBench loads the program for "varemara test -bench": its main has the
// benchmarks too, and hands regexp to the package testing. A package that regexp imports, and regexp itself, are tested in the same way.
// covers: VR-1343 VR-1396
func TestLoadBench(t *testing.T) {
	tests := []struct {
		name, dir, want string
	}{
		{"a package with benchmarks", vtestdata + "25.1-bench",
			"import (\n\ttested \"25.1-bench\"\n\t\"testing\"\n\t\"fmt\"\n\t\"regexp\"\n)\n\nfunc main() {\n\ttesting.SetFormat(fmt.Appendf, fmt.Appendln)\n" +
				"\tbenchmarks := [...]testing.Benchmark{\n\t\t{Name: \"BenchmarkIndexByte\", F: tested.BenchmarkIndexByte},\n\t\t{Name: \"BenchmarkAllocs\", F: tested.BenchmarkAllocs},\n" +
				"\t\t{Name: \"BenchmarkSpin\", F: tested.BenchmarkSpin},\n\t\t{Name: \"BenchmarkFails\", F: tested.BenchmarkFails},\n\t}\n\ttesting.SetBenchmarks(benchmarks[:], regexp.MatchString)\n" +
				"\ttests := [...]testing.Test{\n\t\t{Name: \"TestIndexByte\", F: tested.TestIndexByte},\n\t}\n\ttesting.Main(\"25.1-bench\", tests[:])\n}\n"},
		{"a package without any", vtestdata + "8.1-pass", "testing.Main(\"8.1-pass\", tests[:])\n}\n"},
		{"regexp itself", "../../std/regexp", "testing.Main(\"regexp\", tests[:])\n}\n"},
		{"a package that regexp imports", "../../std/strconv", "testing.Main(\"strconv\", tests[:])\n}\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			set := source.NewSet()
			var diags source.Diagnostics
			pkgs, err := (&Config{Bench: true}).LoadTest(tt.dir, set, &diags)
			if err != nil || diags.Len() != 0 {
				t.Fatalf("err %v, diagnostics:\n%s", err, diagnostics(t, set, &diags))
			}
			if len(pkgs) == 0 {
				t.Fatal("no packages")
			}
			if got := testMainOf(t, set); !strings.HasSuffix(got, tt.want) {
				t.Errorf("the package main:\n%s", got)
			}
		})
	}
}

// TestTestProgramsOfTheLibraryCheck checks, with the front end alone (nothing
// is built, nothing runs), the program of the tests of every package of the
// standard library and of every example that has a test file. A package that
// a test file imports may import the package under test again, and then the
// program is an import cycle that only "varemara test" of that one package
// shows: step 41.11 made the package thread import cancel, and the in-package
// tests of time and cancel, which import thread, stopped compiling, with
// nothing but the full run of the end-to-end tests to say so. The fix for such
// a cycle is a test file of the outer test package (SPEC §15, step 37.3).
func TestTestProgramsOfTheLibraryCheck(t *testing.T) {
	var dirs []string
	for _, root := range []string{"../../std", "../../examples"} {
		err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, TestSuffix) {
				return err
			}
			if dir := filepath.Dir(path); len(dirs) == 0 || dirs[len(dirs)-1] != dir {
				dirs = append(dirs, dir)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if len(dirs) < 100 {
		t.Fatalf("%d directories with tests in the library and the examples, want many more", len(dirs))
	}
	// One after the other they take minutes under the race detector, and each has
	// its share of the memory, so a few are checked at the same time.
	slots := make(chan struct{}, 3)
	for _, dir := range dirs {
		t.Run(filepath.ToSlash(strings.TrimPrefix(dir, "../../")), func(t *testing.T) {
			t.Parallel()
			slots <- struct{}{}
			defer func() { <-slots }()
			set := source.NewSet()
			var diags source.Diagnostics
			if _, err := (&Config{}).LoadTest(dir, set, &diags); err != nil {
				t.Fatal(err)
			}
			if diags.Len() != 0 {
				t.Fatalf("the program of the tests does not check:\n%s", diagnostics(t, set, &diags))
			}
		})
	}
}

// TestSystemPackagesOfTargets checks the platform files used by os, net and vare/load
// without requiring a linker or a runner for the other system.
func TestSystemPackagesOfTargets(t *testing.T) {
	for _, target := range []string{nativeTarget, crossTarget, riscvTarget, "darwin/arm64", "darwin/amd64", windowsTarget, TargetWasi, TargetPage} {
		for _, pkg := range []string{"os", "net", "vare/load"} {
			t.Run(target+"/"+pkg, func(t *testing.T) {
				set := source.NewSet()
				var diags source.Diagnostics
				cfg := Config{Target: target}
				if _, err := cfg.LoadTest("../../std/"+pkg, set, &diags); err != nil {
					t.Fatal(err)
				}
				if diags.Len() != 0 {
					t.Fatal(diagnostics(t, set, &diags))
				}
			})
		}
	}
}

// TestAppleReadiness loads the complete socket and wait set tests for each
// Apple target, including when there is no local Xcode to execute them.
func TestAppleReadiness(t *testing.T) {
	for _, target := range []string{"darwin/arm64", "darwin/amd64", TargetIOS, TargetSimulator} {
		for _, pkg := range []string{"internal/reactor", "io/async"} {
			t.Run(target+"/"+pkg, func(t *testing.T) {
				set := source.NewSet()
				var diags source.Diagnostics
				cfg := Config{Target: target}
				if _, err := cfg.LoadTest("../../std/"+pkg, set, &diags); err != nil {
					t.Fatal(err)
				}
				if diags.Len() != 0 {
					t.Fatal(diagnostics(t, set, &diags))
				}
				for _, f := range set.Files() {
					if filepath.Base(f.Name) == "set_darwin.vare" {
						return
					}
				}
				t.Fatal("the target did not select kqueue")
			})
		}
	}
}
