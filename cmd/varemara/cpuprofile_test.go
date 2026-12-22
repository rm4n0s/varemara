package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"
)

// The CPU profile (SPEC §25.6, step 43.4): "varemara test -cpuprofile file"
// writes the profile of the tests, and "varemara prof" and "go tool pprof"
// read it. The package testdata/vtest/43.4-cpuprofile has a function Hot that
// nearly all of the time of its test is spent in.

const (
	hotPackage = vtestData + "43.4-cpuprofile"
)

// profileBackends are the ways to build the program of the tests; a C compiler
// that the machine does not have is a skipped one.
//
// The optimizer of a release puts Hot into the function that calls it, so the
// time is in that function: Hot, the function that burns, or the test.
var profileBackends = []struct {
	name    string
	cc      string
	args    []string
	inlined bool
}{
	{"native", "", []string{"-backend", "native"}, false},
	{"gcc", "gcc", []string{"-backend", "c", "-cc", "gcc"}, false},
	{"clang release", "clang", []string{"-backend", "c", "-cc", "clang", "-release"}, true},
}

// runCommand runs the command with the arguments and returns the exit code and
// what it wrote.
func runCommand(args ...string) (int, string, string) {
	var stdout, stderr bytes.Buffer
	code := run(args, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

// TestCPUProfileFirstRow: the function that takes the time is the first row of
// the table, with nearly all of it, on every backend; "go tool pprof -top" reads the file and says the same.
// covers: VR-2416
func TestCPUProfileFirstRow(t *testing.T) {
	for _, b := range profileBackends {
		t.Run(b.name, func(t *testing.T) {
			if b.cc != "" {
				if _, err := exec.LookPath(b.cc); err != nil {
					t.Skipf("no %s on this machine", b.cc)
				}
			}
			file := filepath.Join(t.TempDir(), "cpu.prof")
			code, stdout, stderr := runCommand(append(append([]string{"test", "-cpuprofile", file}, b.args...), hotPackage)...)
			if code != exitOK || !strings.HasSuffix(stdout, "PASS\nok  \t43.4-cpuprofile\n") || stderr != "" {
				t.Fatalf("exit %d, stdout %q, stderr %q", code, stdout, stderr)
			}
			if data, err := os.ReadFile(file); err != nil || len(data) < 50 || data[0] != 0x1f || data[1] != 0x8b {
				t.Fatalf("the file is %d bytes, %v: it is no gzip", len(data), err)
			}
			table := profRows(t, file)
			names := []string{".Hot"}
			if b.inlined {
				names = append(names, ".burn", ".TestBurn")
			}
			if len(table) < 1 || !hasAnySuffix(table[0].name, names) || table[0].share < 90 {
				t.Errorf("the rows of the table: %+v", table)
			}
			for i := 1; i < len(table); i++ {
				if table[i].flat > table[i-1].flat {
					t.Errorf("the rows are not sorted: %+v", table)
				}
			}
			pprofTop(t, file, names)
		})
	}
}

// A row of the table of the tool.
type profRow struct {
	flat  float64 // seconds
	share float64 // flat%
	name  string
}

// profRows runs the tool of tools/prof on the file, which is a program that is
// built and run (the tool has no command of its own until the tools of M42 are
// here), and returns its rows.
func profRows(t *testing.T, file string) []profRow {
	t.Helper()
	code, stdout, stderr := runCommand("prof", file)
	if code != exitOK || stderr != "" {
		t.Fatalf("prof: exit %d, stderr %q", code, stderr)
	}
	lines := strings.Split(strings.TrimSuffix(stdout, "\n"), "\n")
	if lines[0] != "      flat  flat%   cum%  function" {
		t.Fatalf("the head of the table: %q", lines[0])
	}
	var rows []profRow
	for _, line := range lines[1:] {
		f := strings.Fields(line)
		if len(f) != 4 {
			t.Fatalf("a row: %q", line)
		}
		flat, err := strconv.ParseFloat(strings.TrimSuffix(f[0], "s"), 64)
		if err != nil {
			t.Fatalf("a row: %q: %v", line, err)
		}
		share, err := strconv.ParseFloat(strings.TrimSuffix(f[1], "%"), 64)
		if err != nil {
			t.Fatalf("a row: %q: %v", line, err)
		}
		rows = append(rows, profRow{flat, share, f[3]})
	}
	return rows
}

// hasAnySuffix reports whether s ends with one of the suffixes.
func hasAnySuffix(s string, suffixes []string) bool {
	for _, x := range suffixes {
		if strings.HasSuffix(s, x) {
			return true
		}
	}
	return false
}

// pprofTop has "go tool pprof -top" read the file, when the machine has go:
// its first row is the function that the table has first.
func pprofTop(t *testing.T, file string, names []string) {
	t.Helper()
	goTool, err := exec.LookPath("go")
	if err != nil {
		t.Logf("skipped: no go on this machine, so no \"go tool pprof\"")
		return
	}
	out, err := exec.Command(goTool, "tool", "pprof", "-top", "-nodecount=5", file).CombinedOutput()
	if err != nil {
		t.Fatalf("go tool pprof: %v\n%s", err, out)
	}
	lines := strings.Split(string(out), "\n")
	for i, line := range lines {
		if strings.Contains(line, "flat%") {
			if i+1 >= len(lines) || !hasAnySuffix(strings.TrimSpace(lines[i+1]), names) {
				t.Errorf("the first row of go tool pprof -top:\n%s", out)
			}
			return
		}
	}
	t.Errorf("no table in the output of go tool pprof:\n%s", out)
}

// TestCPUProfileErrors: a call that cannot be answered ends before anything is
// built, by its route, and a file that cannot be made fails the tests with the message of the program.
// covers: VR-2396
func TestCPUProfileErrors(t *testing.T) {
	t.Run("for every package", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code, err := dispatch([]string{"test", "-cpuprofile", filepath.Join(t.TempDir(), "x.prof"), testAllData + "..."}, &stdout, &stderr)
		appErr, ok := errors.FromError(err)
		if code != exitError || !ok || appErr.Tag != tagBuildUsage || !appErr.HasRoute("dispatch->cmdTest.BuildUsage") {
			t.Errorf("exit %d, %v", code, err)
		}
		if stdout.Len() != 0 || stderr.Len() != 0 {
			t.Errorf("something was run: stdout %q, stderr %q", stdout.String(), stderr.String())
		}
	})
	t.Run("no file", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code, err := dispatch([]string{"test", "-cpuprofile"}, &stdout, &stderr)
		appErr, ok := errors.FromError(err)
		if code != exitError || !ok || appErr.Tag != tagBuildUsage || !appErr.HasRoute("dispatch->cmdTest->buildFlags.BuildUsage") {
			t.Errorf("exit %d, %v", code, err)
		}
	})
	t.Run("a directory that is not there", func(t *testing.T) {
		file := filepath.Join(t.TempDir(), "no", "such", "dir", "cpu.prof")
		var stdout, stderr bytes.Buffer
		code, err := dispatch([]string{"test", "-backend", "native", "-cpuprofile", file, hotPackage}, &stdout, &stderr)
		appErr, ok := errors.FromError(err)
		if code != exitError || !ok || !appErr.HasRoute("dispatch->cmdTest->placeProfiles->newProfile->Output.Create.ProfileWriteFailed") || appErr.Metadata["file"] != file || stdout.Len() > 0 {
			t.Errorf("exit %d, %v, stdout %q", code, err, &stdout)
		}
		if _, err := os.Stat(file); err == nil {
			t.Errorf("the file was made")
		}
	})
}

// TestCPUProfileFlagArgs: the program is given the absolute path of the file, since it runs in the
// directory of the package; without the flag it is given nothing.
func TestCPUProfileFlagArgs(t *testing.T) {
	for _, tt := range []struct {
		args []string
		want []string
	}{
		{[]string{"-cpuprofile", "cpu.prof"}, []string{"-cpuprofile", "ABS/cpu.prof"}},
		{[]string{"-cpuprofile", "/tmp/cpu.prof"}, []string{"-cpuprofile", "/tmp/cpu.prof"}},
		{[]string{"-memprofile", "/tmp/mem.prof"}, []string{"-memprofile", "/tmp/mem.prof"}},
		{[]string{"-memprofile", "/tmp/mem.prof", "-cpuprofile", "/tmp/cpu.prof"}, []string{"-cpuprofile", "/tmp/cpu.prof", "-memprofile", "/tmp/mem.prof"}},
		{nil, nil},
	} {
		_, fs, err := buildFlags("test", tt.args)
		if err != nil {
			t.Fatal(err)
		}
		got, err := profileArgs(fs)
		if err != nil {
			t.Fatal(err)
		}
		if wd, werr := os.Getwd(); werr == nil && len(tt.want) == 2 && strings.Contains(tt.want[1], "ABS") {
			tt.want[1] = strings.Replace(tt.want[1], "ABS", wd, 1)
		}
		if strings.Join(got, "\x00") != strings.Join(tt.want, "\x00") {
			t.Errorf("%v: %q, want %q", tt.args, got, tt.want)
		}
	}
}
