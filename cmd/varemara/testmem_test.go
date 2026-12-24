package main

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/hosttest"
)

// TestMemHistoryArgs: what -mem-history gives the program of the tests (SPEC
// §27.1): the count as digits, nothing for 0 and for no flag, and a mistake
// of the command for anything that is not a count or a count that cannot be served.
// covers: VR-1320 VR-2501 VR-2502 VR-2539 VR-2540
func TestMemHistoryArgs(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		want    []string
		wantTag string
	}{
		{"no flag", []string{"test"}, nil, ""},
		{"16", []string{"test", "-mem-history", "16"}, []string{"-mem-history", "16"}, ""},
		{"1", []string{"test", "-mem-history=1"}, []string{"-mem-history", "1"}, ""},
		{"leading zeros", []string{"test", "-mem-history", "0016"}, []string{"-mem-history", "16"}, ""},
		{"the largest", []string{"test", "-mem-history", "2147483647"}, []string{"-mem-history", "2147483647"}, ""},
		{"0 turns it off", []string{"test", "-mem-history", "0"}, nil, ""},
		{"0 with -no-leak-check", []string{"test", "-no-leak-check", "-mem-history", "0"}, nil, ""},
		{"above the largest", []string{"test", "-mem-history", "2147483648"}, nil, tagBadMemHistory},
		{"more digits than an int64", []string{"test", "-mem-history", "99999999999999999999"}, nil, tagBadMemHistory},
		{"negative", []string{"test", "-mem-history", "-1"}, nil, tagBadMemHistory},
		{"-0", []string{"test", "-mem-history=-0"}, nil, tagBadMemHistory},
		{"a sign", []string{"test", "-mem-history", "+1"}, nil, tagBadMemHistory},
		{"a space", []string{"test", "-mem-history", "1 "}, nil, tagBadMemHistory},
		{"hexadecimal", []string{"test", "-mem-history", "0x10"}, nil, tagBadMemHistory},
		{"an underscore", []string{"test", "-mem-history", "1_0"}, nil, tagBadMemHistory},
		{"a fraction", []string{"test", "-mem-history", "1.5"}, nil, tagBadMemHistory},
		{"a word", []string{"test", "-mem-history", "many"}, nil, tagBadMemHistory},
		{"empty", []string{"test", "-mem-history="}, nil, tagBadMemHistory},
		{"with -no-leak-check", []string{"test", "-no-leak-check", "-mem-history", "4"}, nil, tagMemHistoryUnguarded},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, fs, err := buildFlags("test", tt.args[1:])
			if err != nil {
				t.Fatal(err)
			}
			got, err := memHistoryArgs(fs)
			if tt.wantTag == "" {
				if err != nil || strings.Join(got, " ") != strings.Join(tt.want, " ") {
					t.Errorf("memHistoryArgs = %q, %v, want %q", got, err, tt.want)
				}
				return
			}
			appErr, ok := errors.FromError(err)
			if !ok || appErr.Tag != tt.wantTag || !appErr.HasRoute("memHistoryArgs."+tt.wantTag) || got != nil {
				t.Errorf("memHistoryArgs = %q, %v, want the tag %s", got, err, tt.wantTag)
			}
		})
	}
}

// TestMemHistoryErrors: a count that is no count, and a count with
// -no-leak-check, end the command before anything is built, by their routes
// and with the exit code of a mistake of the command; the program of the tests is not started.
// covers: VR-2503
func TestMemHistoryErrors(t *testing.T) {
	tests := []struct {
		name      string
		args      []string
		wantTag   string
		wantRoute string
	}{
		{"not a count", []string{"test", "-mem-history", "many", vtestData + "8.2-leak"}, tagBadMemHistory, "dispatch->cmdTest->memHistoryArgs.BadMemHistory"},
		{"too large", []string{"test", "-mem-history", "2147483648", vtestData + "8.2-leak"}, tagBadMemHistory, "dispatch->cmdTest->memHistoryArgs.BadMemHistory"},
		{"with -no-leak-check", []string{"test", "-mem-history", "16", "-no-leak-check", vtestData + "8.2-leak"}, tagMemHistoryUnguarded, "dispatch->cmdTest->memHistoryArgs.MemHistoryUnguarded"},
		{"no count", []string{"test", "-mem-history"}, tagBuildUsage, "dispatch->cmdTest->buildFlags.BuildUsage"},
		{"for every package", []string{"test", "-mem-history", "x", testAllData + "..."}, tagBadMemHistory, "dispatch->cmdTest->memHistoryArgs.BadMemHistory"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code, err := dispatch(tt.args, &stdout, &stderr)
			if code != exitError {
				t.Errorf("exit code = %d, want %d", code, exitError)
			}
			appErr, ok := errors.FromError(err)
			if !ok {
				t.Fatalf("expected *errors.Error, got %T: %v", err, err)
			}
			if appErr.Tag != tt.wantTag || !appErr.HasRoute(tt.wantRoute) {
				t.Errorf("tag %q, route %s", appErr.Tag, appErr.Route())
			}
			if stdout.Len() != 0 || stderr.Len() != 0 {
				t.Errorf("something was run: stdout %q, stderr %q", stdout.String(), stderr.String())
			}
		})
	}
}

// TestMemHistoryCommand runs "varemara test -mem-history" on packages with
// tests (SPEC §15, §27.1): the default report is as it was, a count of 0 is
// the default, and with a count a second release is told from a free of an address that is no block, with the exit code of the tests.
// covers: VR-2500 VR-2506 VR-2533
func TestMemHistoryCommand(t *testing.T) {
	// The lines of a history with positions (SPEC §27.2, step 55.3), for
	// TestDoubleFree of testdata/vtest/8.2-leak and of 54.3-history.
	const doubleFreeLeak = "    double free\n" +
		"        allocated    TestDoubleFree           8.2-leak/world_test.vare:64:8\n" +
		"        first freed  TestDoubleFree->twice    8.2-leak/world_test.vare:58:2\n" +
		"        freed again  TestDoubleFree->twice    8.2-leak/world_test.vare:59:2\n" +
		"    bad free\n" +
		"        freed  TestDoubleFree    8.2-leak/world_test.vare:66:2\n"
	const doubleFreeHistory = "    double free\n" +
		"        allocated    TestDoubleFree           54.3-history/history_test.vare:21:8\n" +
		"        first freed  TestDoubleFree->twice    54.3-history/history_test.vare:13:2\n" +
		"        freed again  TestDoubleFree->twice    54.3-history/history_test.vare:14:2\n" +
		"    bad free\n" +
		"        freed  TestDoubleFree    54.3-history/history_test.vare:23:2\n"
	tests := []struct {
		name       string
		args       []string
		wantCode   int
		wantStdout string   // the whole report, or
		wantParts  []string // parts of it
		notParts   []string // what it does not have
	}{
		{"without the flag", []string{"test", vtestData + "8.2-leak"}, 1, "",
			[]string{"--- FAIL: TestDoubleFree (0.00s)\n    bad free: TestDoubleFree->twice\n    bad free: TestDoubleFree\n--- FAIL: TestGivenUp"},
			[]string{"double free", "bytes, allocated at", "allocated    ", " at 8.2-leak/", "unavailable"}},
		{"a history of 16", []string{"test", "-mem-history", "16", vtestData + "8.2-leak"}, 1, "",
			[]string{"--- FAIL: TestDoubleFree (0.00s)\n" + doubleFreeLeak + "--- FAIL: TestGivenUp",
				"--- FAIL: TestLeakLoot (0.00s)\n    leak: 48 bytes in 2 blocks, TestLeakLoot->World.Step->Orc.die->drop at 8.2-leak/world.vare:21:7\n",
				// An error is allocated by no operation of the source that has a position (QUESTIONS 517).
				"--- FAIL: TestLeakError (0.00s)\n    leak: 240 bytes, TestLeakError->Check at unavailable\n",
				"--- FAIL: TestFailedAndLeaks (0.00s)\n    world_test.vare:82: the world has 1 orcs\n    leak: 16 bytes, TestFailedAndLeaks->World.Spawn at 8.2-leak/world.vare:31:7\n",
				"    world_test.vare:74: given up with a block and an error in hand: the orc is dead\n"},
			[]string{"bad free: TestDoubleFree->twice"}},
		{"a history of 1", []string{"test", "-mem-history=1", vtestData + "8.2-leak"}, 1, "",
			[]string{"--- FAIL: TestDoubleFree (0.00s)\n    double free\n" +
				"        allocated    TestDoubleFree           8.2-leak/world_test.vare:64:8\n" +
				"        first freed  TestDoubleFree->twice    8.2-leak/world_test.vare:58:2\n" +
				"        freed again  TestDoubleFree->twice    8.2-leak/world_test.vare:59:2\n" +
				"    more invalid operations without details: 1\n--- FAIL: TestGivenUp"}, []string{"bad free\n"}},
		{"a clean package", []string{"test", "-mem-history", "16", vtestData + "8.2-clean"}, 0, "PASS\nok  \t8.2-clean\n", nil, nil},
		{"a clean test with -v", []string{"test", "-v", "-run", "TestClean", "-mem-history", "16", vtestData + "54.3-history"}, 0,
			"=== RUN   TestClean\n--- PASS: TestClean (0.00s)\nPASS\nok  \t54.3-history\n", nil, nil},
		{"two reasons", []string{"test", "-mem-history", "16", vtestData + "54.3-history"}, 1, "",
			[]string{"--- FAIL: TestDoubleFree (0.00s)\n" + doubleFreeHistory,
				"--- FAIL: TestFreeAfterFreeAll (0.00s)\n    free after freeAll\n" +
					"        allocated            TestFreeAfterFreeAll    54.3-history/history_test.vare:29:7\n" +
					"        released by freeAll  TestFreeAfterFreeAll    54.3-history/history_test.vare:31:2\n" +
					"        freed again          TestFreeAfterFreeAll    54.3-history/history_test.vare:32:2\n",
				"--- FAIL: TestGivenUp (0.00s)\n    history_test.vare:85: given up after a double free\nFAIL\nFAIL\t54.3-history\n"},
			nil},
		{"a truncated report", []string{"test", "-mem-history", "2", "-run", "TestTruncated", vtestData + "54.3-history-small"}, 1,
			"--- FAIL: TestTruncated (0.00s)\n    bad free\n        freed  TestTruncated    54.3-history-small/history_test.vare:25:2\n" +
				"    bad free\n        freed  TestTruncated    54.3-history-small/history_test.vare:26:2\n" +
				"    more invalid operations without details: 2\nFAIL\nFAIL\t54.3-history-small\n", nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			needCC(t, tt.args)
			needRun(t, tt.args)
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
			for _, part := range tt.notParts {
				if strings.Contains(stdout.String(), part) {
					t.Errorf("stdout:\n%swant it not to contain:\n%s", stdout.String(), part)
				}
			}
			wantStderr := ""
			if slices.Contains(tt.args, "-v") {
				wantStderr = "backend: " + (&build.Options{}).ChooseBackend() + "\n"
			}
			if stderr.String() != wantStderr {
				t.Errorf("stderr = %q, want %q", stderr.String(), wantStderr)
			}
		})
	}

	t.Run("0 is the default report", func(t *testing.T) {
		hosttest.NeedRuntime(t)
		var plain, zero, errOut bytes.Buffer
		codePlain := run([]string{"test", vtestData + "8.2-leak"}, &plain, &errOut)
		codeZero := run([]string{"test", "-mem-history", "0", vtestData + "8.2-leak"}, &zero, &errOut)
		if codePlain != 1 || codeZero != 1 || plain.String() != zero.String() || plain.Len() == 0 || errOut.Len() != 0 {
			t.Errorf("exit codes %d and %d, stderr %q; the reports are\n%s--- and\n%s", codePlain, codeZero, errOut.String(), plain.String(), zero.String())
		}
	})
}

// TestMemHistoryEveryPackage: the count goes to the program of every package
// of "dir/...", and a package that passes says only "ok".
func TestMemHistoryEveryPackage(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "vare.mod"), []byte("module example.com/hist\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"one", "two"} {
		if err := os.CopyFS(filepath.Join(root, name), os.DirFS(vtestData+"54.3-history-small")); err != nil {
			t.Fatal(err)
		}
	}
	args := []string{"test", "-mem-history", "2", "-run", "TestEvicted", root + "/..."}
	needCC(t, args)
	needRun(t, args)
	var stdout, stderr bytes.Buffer
	code := run(args, &stdout, &stderr)
	// The file of a position is named with the import path of its package.
	want := "--- FAIL: TestEvicted (0.00s)\n    bad free\n        freed  TestEvicted    example.com/hist/one/history_test.vare:18:2\n" +
		"    double free\n" +
		"        allocated    TestEvicted    example.com/hist/one/history_test.vare:14:7\n" +
		"        first freed  TestEvicted    example.com/hist/one/history_test.vare:17:2\n" +
		"        freed again  TestEvicted    example.com/hist/one/history_test.vare:19:2\n" +
		"FAIL\nFAIL\texample.com/hist/one\n"
	wantTwo := strings.ReplaceAll(want, "/one", "/two")
	if code != exitDiagnostics || stdout.String() != want+wantTwo || stderr.Len() != 0 {
		t.Errorf("exit code %d, stdout:\n%sstderr:\n%s", code, stdout.String(), stderr.String())
	}
}

// TestMemHistoryProgramChecks: the program of the tests checks its own
// -mem-history, for a caller that does not come through the command (the
// command refuses the same before it builds anything, TestMemHistoryErrors):
// a count that is no count and a count with -no-leak-check end it at once,
// with a line that says why, the usual "FAIL" lines and the exit code 1, and
// no test runs. The arguments are given to the program as the command gives
// them, without its own check.
func TestMemHistoryProgramChecks(t *testing.T) {
	hosttest.NeedRuntime(t)
	const bad = "testing: -mem-history takes a decimal integer from 0 to 2147483647\n"
	const unguarded = "testing: -mem-history needs the leak check: it cannot be used with -no-leak-check\n"
	const end = "FAIL\nFAIL\t54.3-history-small\n"
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"a word", []string{"-mem-history", "many"}, bad + end},
		{"above the largest", []string{"-mem-history", "2147483648"}, bad + end},
		{"a sign", []string{"-mem-history", "-1"}, bad + end},
		{"empty", []string{"-mem-history", ""}, bad + end},
		{"with -no-leak-check", []string{"-mem-history", "4", "-no-leak-check"}, unguarded + end},
		{"-no-leak-check first", []string{"-no-leak-check", "-mem-history", "4"}, unguarded + end},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts, _, err := buildFlags("test", nil)
			if err != nil {
				t.Fatal(err)
			}
			opts.Test = true
			opts.Dir = vtestData + "54.3-history-small"
			var stdout, stderr bytes.Buffer
			code, err := testPackage(opts, tt.args, false, "", "", &stdout, &stderr)
			if err != nil {
				t.Fatal(err)
			}
			if code != 1 || stdout.String() != tt.want || stderr.Len() != 0 {
				t.Errorf("exit code %d, stdout:\n%sstderr:\n%swant exit code 1 and stdout:\n%s", code, stdout.String(), stderr.String(), tt.want)
			}
		})
	}
	t.Run("a count and the leak check run the tests", func(t *testing.T) {
		opts, _, err := buildFlags("test", nil)
		if err != nil {
			t.Fatal(err)
		}
		opts.Test = true
		opts.Dir = vtestData + "54.3-history-small"
		var stdout, stderr bytes.Buffer
		code, err := testPackage(opts, []string{"-mem-history", "2", "-run", "TestTruncated"}, false, "", "", &stdout, &stderr)
		if err != nil || code != 1 || !strings.HasPrefix(stdout.String(), "--- FAIL: TestTruncated") {
			t.Errorf("exit code %d, %v, stdout:\n%s", code, err, stdout.String())
		}
	})
}

// TestMemHistoryWithoutSites: a program that has the history but not the
// positions (a caller that builds the program of the tests without
// Options.MemSites, as the command does when it is not asked for a history)
// writes the lines of step 54.3, with the routes only: the report asks the
// program whether it carries the positions (runtime.HasSites) and does not
// take the flag for a promise. With positions that are all "unavailable"
// (the mistake that the test is for) the report would be the block of SPEC
// §27.2 with a position behind every route.
func TestMemHistoryWithoutSites(t *testing.T) {
	hosttest.NeedRuntime(t)
	opts, _, err := buildFlags("test", nil)
	if err != nil {
		t.Fatal(err)
	}
	opts.Test = true
	opts.Dir = vtestData + "54.3-history-small"
	var stdout, stderr bytes.Buffer
	code, err := testPackage(opts, []string{"-mem-history", "4", "-run", "TestTruncated"}, false, "", "", &stdout, &stderr)
	if err != nil {
		t.Fatal(err)
	}
	want := "--- FAIL: TestTruncated (0.00s)\n" +
		"    bad free: TestTruncated\n" +
		"    bad free: TestTruncated\n" +
		"    bad free: TestTruncated\n" +
		"    bad free: TestTruncated\n" +
		"FAIL\nFAIL\t54.3-history-small\n"
	if code != 1 || stdout.String() != want || stderr.Len() != 0 {
		t.Errorf("exit code %d, stdout:\n%sstderr:\n%swant exit code 1 and stdout:\n%s", code, stdout.String(), stderr.String(), want)
	}
}

// TestMemSites: only a test that keeps a history is built with the source
// positions of its memory operations (SPEC §27.2): a count above 0 asks for them, and no flag, 0, and a mistake of the count do not.
// covers: VR-1392 VR-1466
func TestMemSites(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want bool
	}{
		{"no flag", []string{"test", "-run", "x"}, false},
		{"0 turns it off", []string{"test", "-mem-history", "0"}, false},
		{"1", []string{"test", "-mem-history", "1"}, true},
		{"16 with other flags", []string{"test", "-v", "-mem-history=16", "-run", "TestX", "dir"}, true},
		{"2147483647", []string{"test", "-mem-history", "2147483647"}, true},
		{"not a count", []string{"test", "-mem-history", "x"}, false},
		{"with -no-leak-check", []string{"test", "-mem-history", "4", "-no-leak-check"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, fs, err := buildFlags("test", tt.args[1:])
			if err != nil {
				t.Fatal(err)
			}
			// What cmdTest does: the arguments of the program, and from them
			// whether the build has the positions. A count that is no count
			// is a mistake of the command before any build.
			history, err := memHistoryArgs(fs)
			if got := err == nil && memSites(history); got != tt.want {
				t.Errorf("memSites = %v (error %v), want %v", got, err, tt.want)
			}
		})
	}
}
