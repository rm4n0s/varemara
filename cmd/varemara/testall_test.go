package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/testutil"
)

const testAllData = "testdata/testall/"

// TestTestAll runs "varemara test" with patterns: every package is
// reported, in the order of the directories, and what does not belong to
// the tree is left out.
func TestTestAll(t *testing.T) {
	const good = "ok  \tall\n"
	tests := []struct {
		name       string
		args       []string
		wantCode   int
		wantStdout string
		wantStderr []string
	}{
		{"a tree with everything", []string{"test", testAllData + "..."}, exitDiagnostics,
			good +
				"--- FAIL: TestBad (0.00s)\n    bad_test.vare:5: always\nFAIL\nFAIL\tall/bad\n" +
				"FAIL\tall/crash\n" +
				"ok  \tall/good/deep\n" +
				"FAIL\tall/mistake\n" +
				"?   \tall/none\t[no test files]\n",
			[]string{"panic: in the middle\n", "mistake_test.vare:5:42: undefined: nothing\n"}},
		{"a directory without a package of its own", []string{"test", testAllData + "good/..."}, 0, "ok  \tall/good/deep\n", nil},
		{"-v shows everything", []string{"test", "-v", testAllData + "good/..."}, 0,
			"=== RUN   TestDeep\n--- PASS: TestDeep (0.00s)\nPASS\nok  \tall/good/deep\n", []string{"backend: "}},
		{"-run goes to every package", []string{"test", "-run", "Deep", testAllData + "bad/..."}, 0, "ok  \tall/bad\n", nil},
		{"directories without a vare.mod", []string{"test", vtestData + "8.1-pass/..."}, 0, "ok  \t8.1-pass\n", nil},
		{"a package of the library", []string{"test", "../../std/internal/stringslite/..."}, 0, "ok  \tinternal/stringslite\n", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			needRun(t, tt.args)
			var stdout, stderr bytes.Buffer
			code := run(tt.args, &stdout, &stderr)
			if code != tt.wantCode {
				t.Errorf("exit code = %d, want %d", code, tt.wantCode)
			}
			if stdout.String() != tt.wantStdout {
				t.Errorf("stdout:\n%swant:\n%s", stdout.String(), tt.wantStdout)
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

	t.Run("the tree of the current directory", func(t *testing.T) {
		testutil.NeedRuntime(t)
		t.Chdir(testAllData + "good")
		var stdout, stderr bytes.Buffer
		if code := run([]string{"test", "..."}, &stdout, &stderr); code != 0 || stdout.String() != "ok  \tall/good/deep\n" {
			t.Errorf("exit code %d, stdout:\n%sstderr:\n%s", code, stdout.String(), stderr.String())
		}
	})
}

// TestTestAllOuter: a directory whose test files are all of the outer test package has tests (SPEC §15).
// covers: VR-1258
func TestTestAllOuter(t *testing.T) {
	dir := t.TempDir()
	for name, content := range map[string]string{
		"vare.mod":        "module example.com/all\n",
		"kit/kit.vare":    "package kit\n",
		"kit/a_test.vare": "package kit_test\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {}\n",
	} {
		if err := os.MkdirAll(filepath.Join(dir, filepath.Dir(name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	args := []string{"test", dir + "/..."}
	needRun(t, args)
	var stdout, stderr bytes.Buffer
	code := run(args, &stdout, &stderr)
	if code != 0 || stdout.String() != "ok  \texample.com/all/kit\n" || stderr.Len() != 0 {
		t.Errorf("exit code %d, stdout:\n%sstderr:\n%s", code, stdout.String(), stderr.String())
	}
}

// TestTestAllErrors checks the errors of the compiler by their routes: one
// of a package comes with the route of the command that started its test.
func TestTestAllErrors(t *testing.T) {
	tests := []struct {
		name      string
		args      []string
		wantRoute string
	}{
		{"no package", []string{"test", t.TempDir() + "/..."}, "dispatch->cmdTest->testPackages.NoPackages"},
		{"no such directory", []string{"test", filepath.Join(t.TempDir(), "none") + "/..."}, "dispatch->cmdTest->testPackages->ListPackages->FindModule.ModuleNotFound"},
		{"no such C compiler", []string{"test", "-cc", "no-such-c-compiler", testAllData + "..."},
			"dispatch->cmdTest->testPackages->testPackages.func1->testPackage->runBuild->Build->Options.compiler->FindCC.CCNotFound"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, err := dispatch(tt.args, &bytes.Buffer{}, &bytes.Buffer{})
			if code != exitError {
				t.Errorf("exit code = %d, want %d", code, exitError)
			}
			appErr, ok := errors.FromError(err)
			if !ok {
				t.Fatalf("expected *errors.Error, got %T: %v", err, err)
			}
			if !appErr.HasRoute(tt.wantRoute) {
				t.Errorf("unexpected failure path: %s", appErr.Route())
			}
		})
	}

	t.Run("a directory that cannot be read", func(t *testing.T) {
		if os.Getuid() == 0 {
			t.Skip("root reads every directory")
		}
		root := t.TempDir()
		if err := os.Mkdir(filepath.Join(root, "closed"), 0); err != nil {
			t.Fatal(err)
		}
		_, err := dispatch([]string{"test", root + "/..."}, &bytes.Buffer{}, &bytes.Buffer{})
		appErr, ok := errors.FromError(err)
		if !ok || !appErr.HasRoute("dispatch->cmdTest->testPackages->ListPackages."+build.TagPackageReadFailed) {
			t.Errorf("err %v", err)
		}
	})

	t.Run("a report that cannot be written", func(t *testing.T) {
		_, err := dispatch([]string{"test", testAllData + "none/..."}, &limitedWriter{}, &bytes.Buffer{})
		appErr, ok := errors.FromError(err)
		if !ok || !appErr.HasRoute("dispatch->cmdTest->testPackages.OutputWriteFailed") {
			t.Errorf("err %v", err)
		}
	})
}
