package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"
)

// The memory profile (SPEC §25.6, step 43.5): "varemara test -memprofile file"
// writes what the tests left behind, by the route that allocated it. The package
// testdata/vtest/43.5-memprofile has a test that leaves a block of 4096 bytes,
// one that leaves three of 100 and one that leaves nothing.

const (
	leakyPackage = vtestData + "43.5-memprofile"
	cleanPackage = vtestData + "43.4-cpuprofile"
)

// memRows is what the tool of tools/prof says of the file: the rows of the table,
// each as the line is written.
func memRows(t *testing.T, file string) []string {
	t.Helper()
	code, stdout, stderr := runCommand("run", "-backend", "native", profTool, "--", file)
	if code != exitOK || stderr != "" {
		t.Fatalf("prof: exit %d, stderr %q", code, stderr)
	}
	lines := strings.Split(strings.TrimSuffix(stdout, "\n"), "\n")
	if lines[0] != "      flat  flat%   cum%  function" {
		t.Fatalf("the head of the table: %q", lines[0])
	}
	return lines[1:]
}

// TestMemProfileLeaks: the file shows what the tests leaked and nothing else,
// each route with its bytes, on every backend; the tool prints bytes in place of seconds, and "go tool pprof" reads the same numbers.
// covers: VR-2378 VR-2403 VR-2555
func TestMemProfileLeaks(t *testing.T) {
	for _, b := range profileBackends {
		t.Run(b.name, func(t *testing.T) {
			needCC(t, b.args)
			needRun(t, append(append([]string{"test"}, b.args...), leakyPackage))
			file := filepath.Join(t.TempDir(), "mem.prof")
			code, stdout, stderr := runCommand(append(append([]string{"test", "-memprofile", file}, b.args...), leakyPackage)...)
			// The tests leak, so they fail as they do without the flag.
			if code != 1 || !strings.Contains(stdout, "leak: 4096 bytes, TestHeader->NewHeader\n") || !strings.Contains(stdout, "leak: 300 bytes in 3 blocks, TestRows->Rows\n") || !strings.HasSuffix(stdout, "FAIL\nFAIL\t43.5-memprofile\n") || stderr != "" {
				t.Fatalf("exit %d, stdout %q, stderr %q", code, stdout, stderr)
			}
			if data, err := os.ReadFile(file); err != nil || len(data) < 50 || data[0] != 0x1f || data[1] != 0x8b {
				t.Fatalf("the file is %d bytes, %v: it is no gzip", len(data), err)
			}
			rows := memRows(t, file)
			want := []string{"       4kB  93.2%  93.2%  NewHeader", "      300B   6.8%  100.0%  Rows"}
			if strings.Join(rows, "\n") != strings.Join(want, "\n") {
				t.Errorf("the table is\n%s\nwant\n%s", strings.Join(rows, "\n"), strings.Join(want, "\n"))
			}
			pprofBytes(t, file)
		})
	}
}

// pprofBytes has "go tool pprof" read the file, when the machine has go: the
// bytes that it counts are those of the leaks, and the stacks start at the test.
func pprofBytes(t *testing.T, file string) {
	t.Helper()
	goTool, err := exec.LookPath("go")
	if err != nil {
		t.Logf("skipped: no go on this machine, so no \"go tool pprof\"")
		return
	}
	out, err := exec.Command(goTool, "tool", "pprof", "-traces", "-unit=B", file).CombinedOutput()
	if err != nil {
		t.Fatalf("go tool pprof: %v\n%s", err, out)
	}
	text := string(out)
	for _, want := range []string{"Type: inuse_space", "4096B   NewHeader\n             TestHeader\n-----", "300B   Rows\n             TestRows\n-----"} {
		if !strings.Contains(text, want) {
			t.Errorf("go tool pprof -traces has no %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "TestSum") {
		t.Errorf("the test that left nothing is in the profile:\n%s", text)
	}
}

// TestMemProfileClean: tests that leave nothing give a file that has no sample: the tests pass, and the table has its head and no row.
// covers: VR-2405
func TestMemProfileClean(t *testing.T) {
	onlyNative(t, "test", "-backend", "native", cleanPackage)
	file := filepath.Join(t.TempDir(), "mem.prof")
	code, stdout, stderr := runCommand("test", "-backend", "native", "-memprofile", file, cleanPackage)
	if code != exitOK || !strings.HasSuffix(stdout, "PASS\nok  \t43.4-cpuprofile\n") || stderr != "" {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	if rows := memRows(t, file); len(rows) != 0 {
		t.Errorf("rows %q", rows)
	}
}

// TestMemProfileWithCPUProfile: both flags in one run write both files.
// covers: VR-1409
func TestMemProfileWithCPUProfile(t *testing.T) {
	onlyNative(t, "test", "-backend", "native", hotPackage)
	dir := t.TempDir()
	cpu, memory := filepath.Join(dir, "cpu.prof"), filepath.Join(dir, "mem.prof")
	code, stdout, _ := runCommand("test", "-backend", "native", "-cpuprofile", cpu, "-memprofile", memory, hotPackage)
	if code != exitOK || !strings.HasSuffix(stdout, "PASS\nok  \t43.4-cpuprofile\n") {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	for _, f := range []string{cpu, memory} {
		if data, err := os.ReadFile(f); err != nil || len(data) < 20 || data[0] != 0x1f || data[1] != 0x8b {
			t.Errorf("%s is %d bytes, %v", f, len(data), err)
		}
	}
	if table := profRows(t, cpu); len(table) < 1 || !strings.HasSuffix(table[0].name, ".Hot") {
		t.Errorf("the CPU profile: %+v", table)
	}
}

// TestMemProfileErrors: a call that cannot be answered ends before anything is
// built, by its route, and a file that cannot be made fails the tests with the message of the program.
// covers: VR-2407 VR-2409
func TestMemProfileErrors(t *testing.T) {
	for _, tt := range []struct {
		name  string
		args  []string
		tag   string
		route string
	}{
		{"for every package", []string{"test", "-memprofile", filepath.Join(t.TempDir(), "x.prof"), testAllData + "..."}, tagBuildUsage, "dispatch->cmdTest.BuildUsage"},
		{"with -no-leak-check", []string{"test", "-memprofile", filepath.Join(t.TempDir(), "x.prof"), "-no-leak-check", leakyPackage}, tagMemProfileUnguarded, "dispatch->cmdTest->profileArgs.MemProfileUnguarded"},
		{"no file", []string{"test", "-memprofile"}, tagBuildUsage, "dispatch->cmdTest->buildFlags.BuildUsage"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code, err := dispatch(tt.args, &stdout, &stderr)
			appErr, ok := errors.FromError(err)
			if code != exitError || !ok || appErr.Tag != tt.tag || !appErr.HasRoute(tt.route) {
				t.Errorf("exit %d, %v", code, err)
			}
			if stdout.Len() != 0 || stderr.Len() != 0 {
				t.Errorf("something was run: stdout %q, stderr %q", stdout.String(), stderr.String())
			}
		})
	}
	t.Run("a directory that is not there", func(t *testing.T) {
		onlyNative(t, "test", "-backend", "native", cleanPackage)
		file := filepath.Join(t.TempDir(), "no", "such", "dir", "mem.prof")
		code, stdout, _ := runCommand("test", "-backend", "native", "-memprofile", file, cleanPackage)
		if code != 1 || !strings.Contains(stdout, "testing: cannot write the memory profile: ") || !strings.HasSuffix(stdout, "FAIL\nFAIL\t43.4-cpuprofile\n") {
			t.Errorf("exit %d, stdout %q", code, stdout)
		}
		if _, err := os.Stat(file); err == nil {
			t.Errorf("the file was made")
		}
	})
}

// TestMemProfileOfTesting: the tests of the package testing, which make tests of
// their own that leak, pass with the flag on as they do without it, and the file
// has what those inner tests left. (The first version of TestMemProfileKept of
// that package took the flag's list for its own and failed under it.)
func TestMemProfileOfTesting(t *testing.T) {
	onlyNative(t, "test", "-backend", "native", "../../std/testing")
	file := filepath.Join(t.TempDir(), "mem.prof")
	code, stdout, stderr := runCommand("test", "-backend", "native", "-memprofile", file, "../../std/testing")
	if code != exitOK || !strings.HasSuffix(stdout, "PASS\nok  \ttesting\n") || stderr != "" {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	rows := memRows(t, file)
	if len(rows) == 0 || !strings.HasSuffix(rows[0], "  grab") {
		t.Errorf("the rows of the table: %q", rows)
	}
}

// TestProfilePathFailure: a relative path of a profile is made absolute from the
// directory of the process, and a process whose directory was removed has none
// (on macOS one whose directory cannot be read):
// "test" says so with a tag of its own, for each of the two flags, and runs
// nothing.
func TestProfilePathFailure(t *testing.T) {
	old, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	gone := filepath.Join(t.TempDir(), "gone")
	if err := os.Mkdir(gone, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(gone); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := os.Chdir(old); err != nil {
			t.Fatal(err)
		}
	}()
	t.Setenv("PWD", gone)
	if err := os.Remove(gone); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Getwd(); err == nil {
		// macOS still gives a directory that was removed, but not one that
		// the user may not read.
		locked := filepath.Join(t.TempDir(), "locked")
		if err := os.Mkdir(locked, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Chdir(locked); err != nil {
			t.Fatal(err)
		}
		t.Setenv("PWD", locked)
		if err := os.Chmod(locked, 0); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Getwd(); err == nil {
			t.Skip("the system gives the directory of a process that was removed, and this user may read every directory")
		}
	}
	for _, flag := range []string{"-cpuprofile", "-memprofile"} {
		t.Run(flag, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code, err := dispatch([]string{"test", flag, "x.prof", "."}, &stdout, &stderr)
			appErr, ok := errors.FromError(err)
			if code != exitError || !ok || appErr.Tag != tagProfilePath || !appErr.HasRoute("dispatch->cmdTest->profileArgs.ProfilePath") {
				t.Fatalf("exit %d, %v", code, err)
			}
			if appErr.Metadata["flag"] != flag {
				t.Errorf("the metadata is %v, want the flag %s", appErr.Metadata, flag)
			}
			if stdout.Len() != 0 || stderr.Len() != 0 {
				t.Errorf("something was run: stdout %q, stderr %q", stdout.String(), stderr.String())
			}
		})
	}
}
