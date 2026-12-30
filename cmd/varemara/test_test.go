package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/hosttest"
)

const vtestData = "../../testdata/vtest/"

// TestTestCommand runs "varemara test" on packages with tests: the
// report goes to the standard output, and the exit code is that of the
// program of the tests.
//
// covers: VR-3382 VR-3383
func TestTestCommand(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantCode   int
		wantStdout string   // the whole report, or
		wantParts  []string // parts of it
		wantStderr []string
	}{
		{"tests that pass", []string{"test", vtestData + "8.1-pass"}, 0, "PASS\nok  \t8.1-pass\n", nil, nil},
		{"-run and -v", []string{"test", "-v", "-run", "Half", vtestData + "8.1-pass"}, 0,
			"=== RUN   TestHalf\n--- PASS: TestHalf (0.00s)\nPASS\nok  \t8.1-pass\n", nil, []string{"backend: "}},
		{"-run with a text that no test has", []string{"test", "-run", "Nothing", vtestData + "8.1-pass"}, 0,
			"testing: warning: no tests to run\nPASS\nok  \t8.1-pass\n", nil, nil},
		{"a test that fails", []string{"test", "-cc", "clang", vtestData + "8.1-fail"}, 1, "",
			[]string{"--- FAIL: TestPop (0.00s)\n    stack_test.vare:28: Pop() = 1, want 2\n", "\nFAIL\nFAIL\t8.1-fail\n"}, nil},
		{"a panic in a test", []string{"test", vtestData + "8.1-panic"}, 2, "--- FAIL: TestGivenUp (0.00s)\n    list_test.vare:7: given up, three calls deep\n", nil,
			[]string{"panic: index out of range [3] with length 3\n", "route: main->Main->T.guarded->T.within->T.run->TestAt->At\n"}},
		{"a test that leaks", []string{"test", vtestData + "8.2-leak"}, 1, "",
			[]string{"--- FAIL: TestLeakLoot (0.00s)\n    leak: 48 bytes in 2 blocks, TestLeakLoot->World.Step->Orc.die->drop\n", "    bad free: TestDoubleFree->twice\n",
				// An error is a block that carries its route: the size says how many steps the route of a test has (step 54.3).
				"--- FAIL: TestLeakError (0.00s)\n    leak: 240 bytes, TestLeakError->Check\n"}, nil},
		{"-no-leak-check", []string{"test", "-no-leak-check", vtestData + "8.2-no-leak-check"}, 0, "PASS\nok  \t8.2-no-leak-check\n", nil, nil},
		{"the same tests with the check", []string{"test", vtestData + "8.2-no-leak-check"}, 1, "",
			[]string{"--- FAIL: TestGetPut (0.00s)\n    leak: 64 bytes, TestGetPut->Get\n    leak: 32 bytes, TestGetPut->Put\n"}, nil},
		{"a tag without a test", []string{"test", vtestData + "8.3-untested"}, 1, "untested tags:\n    Account.Withdraw.Closed\nFAIL\nFAIL\t8.3-untested\n", nil, nil},
		{"-no-ledger", []string{"test", "-no-ledger", vtestData + "8.3-untested"}, 0, "PASS\nok  \t8.3-untested\n", nil, nil},
		{"-run asks for no ledger", []string{"test", "-run", "TestClosed", vtestData + "8.3-untested"}, 0, "PASS\nok  \t8.3-untested\n", nil, nil},
		{"-skip asks for no ledger", []string{"test", "-skip", "TestNone,TestClosed", vtestData + "8.3-untested"}, 0, "PASS\nok  \t8.3-untested\n", nil, nil},
		{"-skip and -v", []string{"test", "-v", "-skip", "TestHal,TestDouble", "-run", "Half", vtestData + "8.1-pass"}, 0,
			"=== RUN   TestHalf\n--- PASS: TestHalf (0.00s)\nPASS\nok  \t8.1-pass\n", nil, []string{"backend: "}},
		{"-skip of the only test", []string{"test", "-skip", "TestDouble,TestHalf", "-run", "Half", vtestData + "8.1-pass"}, 0,
			"testing: warning: no tests to run\nPASS\nok  \t8.1-pass\n", nil, nil},
		{"a package without tests", []string{"test", vtestData + "8.1-notests"}, 0, "testing: warning: no tests to run\nPASS\nok  \t8.1-notests\n", nil, nil},
		{"a mistake in the package", []string{"test", buildData + "tests-signature"}, exitDiagnostics, "", nil,
			[]string{"sign_test.vare:7:6: wrong signature for TestResult, must be: func TestResult(t *testing.T)\n"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			needCC(t, tt.args)
			if tt.name != "a mistake in the package" { // its exit code is that of a test that fails
				needRun(t, tt.args)
			}
			var stdout, stderr bytes.Buffer
			code := run(tt.args, &stdout, &stderr)
			if code != tt.wantCode {
				t.Errorf("exit code = %d, want %d", code, tt.wantCode)
			}
			if tt.wantParts == nil && stdout.String() != tt.wantStdout {
				t.Errorf("stdout:\n%swant:\n%s", stdout.String(), tt.wantStdout)
			}
			for _, part := range tt.wantParts {
				if !strings.Contains(stdout.String(), part) {
					t.Errorf("stdout:\n%swant it to contain:\n%s", stdout.String(), part)
				}
			}
			for _, part := range tt.wantStderr {
				if !strings.Contains(stderr.String(), part) {
					t.Errorf("stderr:\n%swant it to contain:\n%s", stderr.String(), part)
				}
			}
			if tt.wantStderr == nil && stderr.Len() != 0 {
				t.Errorf("stderr = %q, want it empty", stderr.String())
			}
		})
	}

	t.Run("the package of the current directory", func(t *testing.T) {
		hosttest.NeedRuntime(t)
		t.Chdir(vtestData + "8.1-run")
		var stdout, stderr bytes.Buffer
		code := run([]string{"test", "-run", "TestEven"}, &stdout, &stderr)
		if code != 0 || stdout.String() != "PASS\nok  \t8.1-run\n" || stderr.Len() != 0 {
			t.Errorf("exit code %d, stdout:\n%sstderr:\n%s", code, stdout.String(), stderr.String())
		}
	})
}

// TestTestCommandErrors checks the errors of the compiler that test can
// end with, by their routes.
//
// covers: VR-3382 VR-3394
func TestTestCommandErrors(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name      string
		args      []string
		wantTag   string
		wantRoute string
	}{
		{"a flag that does not exist", []string{"test", "-fast"}, tagBuildUsage, "dispatch->cmdTest->buildFlags.BuildUsage"},
		{"-o is a flag of build", []string{"test", "-o", "x"}, tagBuildUsage, "dispatch->cmdTest->buildFlags.BuildUsage"},
		{"-run without its text", []string{"test", "-run"}, tagBuildUsage, "dispatch->cmdTest->buildFlags.BuildUsage"},
		{"two directories", []string{"test", "a", "b"}, tagBuildUsage, "dispatch->cmdTest.BuildUsage"},
		{"-skip with -evidence", []string{"test", "-skip", "TestX", "-evidence", "x"}, tagBuildUsage, "dispatch->cmdTest.BuildUsage"},
		{"-benchtime without -bench", []string{"test", "-benchtime", "1s"}, tagBuildUsage, "dispatch->cmdTest->benchArgs.BuildUsage"},
		{"-benchtime that is no time", []string{"test", "-bench", ".", "-benchtime", "soon"}, tagBuildUsage, "dispatch->cmdTest->benchArgs.BuildUsage"},
		{"-benchtime 0x", []string{"test", "-bench", ".", "-benchtime", "0x"}, tagBuildUsage, "dispatch->cmdTest->benchArgs.BuildUsage"},
		{"-no-fate", []string{"test", "-no-fate", vtestData + "8.1-pass"}, tagNoFateInTest, "dispatch->cmdTest.NoFateInTest"},
		{"-fuzz of several packages", []string{"test", "-fuzz", "FuzzX", vtestData + "..."}, tagBuildUsage, "dispatch->cmdTest.BuildUsage"},
		{"-fuzz with an expression that is none", []string{"test", "-fuzz", "(", vtestData + "42.11-seeds"}, tagBuildUsage, "dispatch->cmdTest->testFuzz.BuildUsage"},
		{"-fuzztime that is no time", []string{"test", "-fuzz", "FuzzSplit", "-fuzztime", "soon", vtestData + "42.11-seeds"}, tagBuildUsage, "dispatch->cmdTest->testFuzz->checkFuzzTime.BuildUsage"},
		{"-fuzztime 0x", []string{"test", "-fuzz", "FuzzSplit", "-fuzztime", "0x", vtestData + "42.11-seeds"}, tagBuildUsage, "dispatch->cmdTest->testFuzz->checkFuzzTime.BuildUsage"},
		{"-fuzzseed that is no number", []string{"test", "-fuzz", "FuzzSplit", "-fuzzseed", "x", vtestData + "42.11-seeds"}, tagBuildUsage, "dispatch->cmdTest->testFuzz.BuildUsage"},
		{"-fuzz that names no fuzz function", []string{"test", "-fuzz", "Nothing", vtestData + "42.11-seeds"}, tagNoFuzzFunction, "dispatch->cmdTest->testFuzz.NoFuzzFunction"},
		{"-fuzz that names two", []string{"test", "-fuzz", "Fuzz", "../../testdata/fuzzrun/42.11-clean"}, tagManyFuzzFunctions, "dispatch->cmdTest->testFuzz.ManyFuzzFunctions"},
		{"no such directory", []string{"test", filepath.Join(t.TempDir(), "none")}, build.TagModuleNotFound, "dispatch->cmdTest->testPackage->runBuild->Build->loadFor->Config.LoadTest->Config.findModule->FindModule.ModuleNotFound"},
		{"a file", []string{"test", vtestData + "8.1-pass/calc.vare"}, build.TagNotADirectory, "dispatch->cmdTest->testPackage->runBuild->Build->loadFor->Config.LoadTest.NotADirectory"},
		{"no such C compiler", []string{"test", "-cc", "no-such-c-compiler", vtestData + "8.1-pass"}, build.TagCCNotFound, "dispatch->cmdTest->testPackage->runBuild->Build->Options.compiler->FindCC.CCNotFound"},
		{"no such backend", []string{"test", "-backend", "llvm", vtestData + "8.1-pass"}, build.TagNotImplemented, "dispatch->cmdTest->testPackage->runBuild->Build.NotImplemented"},
		{"a flag of the C compiler", []string{"test", "-backend", "native", "-sanitize", vtestData + "8.1-pass"}, tagBackendClash, "dispatch->cmdTest->buildFlags.BackendClash"},
		{"for a web page", []string{"test", "-target", "js/wasm32", vtestData + "8.1-pass"}, tagNoTestsInPage, "dispatch->cmdTest.NoTestsInPage"},
		{"strict C natively", []string{"test", "-backend", "native", "-strict-c", vtestData + "8.1-pass"}, tagBackendClash, "dispatch->cmdTest->buildFlags.BackendClash"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.wantTag == tagNoFuzzFunction || tt.wantTag == tagManyFuzzFunctions {
				needRun(t, tt.args) // the program of the tests lists its fuzz functions
			}
			var stdout, stderr bytes.Buffer
			code, err := dispatch(tt.args, &stdout, &stderr)
			if code != exitError {
				t.Errorf("exit code = %d, want %d", code, exitError)
			}
			appErr, ok := errors.FromError(err)
			if !ok {
				t.Fatalf("expected *errors.Error, got %T: %v", err, err)
			}
			if appErr.Tag != tt.wantTag {
				t.Errorf("tag = %q, want %q", appErr.Tag, tt.wantTag)
			}
			if !appErr.HasRoute(tt.wantRoute) {
				t.Errorf("unexpected failure path: %s", appErr.Route())
			}
		})
	}

	t.Run("no work directory", func(t *testing.T) {
		t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "no-such-tmp"))
		_, err := dispatch([]string{"test", vtestData + "8.1-pass"}, &bytes.Buffer{}, &bytes.Buffer{})
		appErr, ok := errors.FromError(err)
		if !ok || !appErr.HasRoute("dispatch->cmdTest->testPackage.WorkDirFailed") {
			t.Errorf("err %v", err)
		}
	})
}
