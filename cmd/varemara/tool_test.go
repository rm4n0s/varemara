package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/build"
)

// native skips a test that builds a tool when the native backend is not
// there: a tool is built with the backend that is the default of the machine.
func native(t *testing.T) {
	t.Helper()
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("the native backend writes programs for linux/amd64")
	}
}

// ownCache gives the test a cache of its own, and returns it.
func ownCache(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", dir)
	return dir
}

// TestDevTool: "varemara dev tool dump" builds the tool, and the second time finds it; its program runs and writes what "varemara dev tokens" writes.
// covers: VR-2247
func TestDevTool(t *testing.T) {
	native(t)
	cache := ownCache(t)

	var first, second bytes.Buffer
	if code := run([]string{"dev", "tool", "dump"}, &first, &bytes.Buffer{}); code != exitOK {
		t.Fatalf("exit code %d", code)
	}
	if code := run([]string{"dev", "tool", "dump"}, &second, &bytes.Buffer{}); code != exitOK {
		t.Fatalf("exit code %d", code)
	}
	lines := strings.Split(strings.TrimSuffix(first.String(), "\n"), "\n")
	if len(lines) != 2 || lines[1] != "built" {
		t.Fatalf("the first call wrote %q, want the path and built", first.String())
	}
	if want := lines[0] + "\ncached\n"; second.String() != want {
		t.Errorf("the second call wrote %q, want %q", second.String(), want)
	}
	if !strings.HasPrefix(lines[0], filepath.Join(cache, "varemara", "tools")+string(filepath.Separator)) {
		t.Errorf("the program %s is not in the cache %s", lines[0], cache)
	}

	// The program is the tool: the tokens of a file are those of dev tokens.
	const file = "../../testdata/lexer/tour.vare"
	var want, got bytes.Buffer
	if code := run([]string{"dev", "tokens", file}, &want, &bytes.Buffer{}); code != exitOK {
		t.Fatalf("dev tokens: exit code %d", code)
	}
	cmd := exec.Command(lines[0], "tokens", file)
	cmd.Stdout = &got
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	if got.String() != want.String() {
		t.Errorf("the tool wrote other tokens than dev tokens")
	}
}

// TestDevToolErrors: a name that is no tool, no package under tools/internal
// and no row of the table is the error unknown command; a missing cache is an error of its own.
// covers: VR-2241
func TestDevToolErrors(t *testing.T) {
	ownCache(t)
	tests := []struct {
		name      string
		args      []string
		wantTag   string
		wantRoute string
		setup     func(t *testing.T)
	}{
		{"no such tool", []string{"dev", "tool", "nosuch"}, tagUnknownCommand, "dispatch->cmdDev->devTool.UnknownCommand", nil},
		{"a tool that is not written yet", []string{"dev", "tool", "coverage"}, tagUnknownCommand, "dispatch->cmdDev->devTool.UnknownCommand", nil},
		{"a path is no name", []string{"dev", "tool", "internal/dump"}, tagUnknownCommand, "dispatch->cmdDev->devTool.UnknownCommand", nil},
		{"no cache", []string{"dev", "tool", "dump"}, build.TagToolCacheNotFound, "dispatch->cmdDev->toolHost->NewToolHost.ToolCacheNotFound", func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", "")
			t.Setenv("HOME", "")
		}},
		{"no such command", []string{"nosuch"}, tagUnknownCommand, "dispatch.UnknownCommand", nil},
		{"a tool that the compiler has not got yet", []string{"coverage", "x.vare"}, tagUnknownCommand, "dispatch.UnknownCommand", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.setup != nil {
				tt.setup(t)
			}
			_, err := dispatch(tt.args, &bytes.Buffer{}, &bytes.Buffer{})
			appErr, ok := errors.FromError(err)
			if !ok {
				t.Fatalf("expected *errors.Error, got %T: %v", err, err)
			}
			if appErr.Tag != tt.wantTag || !appErr.HasRoute(tt.wantRoute) {
				t.Errorf("tag %s, route %s; want %s, %s", appErr.Tag, appErr.Route(), tt.wantTag, tt.wantRoute)
			}
		})
	}
}

// TestCmdTool: "varemara <tool>" with a row of the table builds the tool, runs it
// with the arguments of the row in front of the user's, gives it the
// environment, and ends with its exit code (0 for a file without a mistake, 1 for one with, 2 for one that is not there).
// covers: VR-2240
func TestCmdTool(t *testing.T) {
	native(t)
	ownCache(t)
	host, err := toolHost()
	if err != nil {
		t.Fatal(err)
	}
	table := []tool{{name: "tok", dir: "internal/dump", args: []string{"tokens"}}}
	row, ok := lookupTool(table, "tok")
	if !ok || row.dir != "internal/dump" {
		t.Fatalf("lookupTool: %v, %v", row, ok)
	}
	if _, ok := lookupTool(table, "dump"); ok {
		t.Errorf("lookupTool found a name that is not in the table")
	}

	good := writeTemp(t, "good.vare", []byte("package main\n\nfunc main() {}\n"))
	bad := writeTemp(t, "bad.vare", []byte("package main\n\nvar x = @\n"))
	tests := []struct {
		name     string
		file     string
		wantExit int
	}{
		{"a file without a mistake", good, exitOK},
		{"a file with a mistake", bad, exitDiagnostics},
		{"a file that is not there", filepath.Join(t.TempDir(), "none.vare"), exitError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var want, wantErr, got, gotErr bytes.Buffer
			wantExit, err := cmdDev([]string{"tokens", tt.file}, &want, &wantErr)
			if tt.wantExit != exitError && err != nil {
				t.Fatal(err)
			}
			gotExit, err := cmdTool(host, row, []string{tt.file}, &got, &gotErr)
			if err != nil {
				t.Fatal(err)
			}
			if gotExit != tt.wantExit || (tt.wantExit != exitError && wantExit != gotExit) {
				t.Errorf("exit code %d, want %d (dev tokens: %d)", gotExit, tt.wantExit, wantExit)
			}
			if tt.wantExit != exitError && (got.String() != want.String() || gotErr.String() != wantErr.String()) {
				t.Errorf("the tool wrote:\n%s%s\ndev tokens wrote:\n%s%s", got.String(), gotErr.String(), want.String(), wantErr.String())
			}
		})
	}

	// A name of the table is a command, by the way a command line takes: the
	// code of the tool, and no row, no command.
	var viaTable, viaTableErr bytes.Buffer
	code, found, err := runTool(t.Context(), table, "tok", []string{good}, &viaTable, &viaTableErr)
	if err != nil || !found || code != exitOK || !strings.Contains(viaTable.String(), "1:1\tkeyword package") {
		t.Errorf("runTool of a row: code %d, found %v, %v, wrote %q", code, found, err, viaTable.String())
	}
	if code, found, err := runTool(t.Context(), table, "nosuch", nil, &viaTable, &viaTableErr); code != 0 || found || err != nil {
		t.Errorf("runTool of a name that is no row: %d, %v, %v", code, found, err)
	}

	// The tool is told the compiler and the library.
	env := host.Env("/library")
	if !containsAll(env, "VAREMARA="+host.Compiler, "VAREMARA_STD=/library") {
		t.Errorf("the environment of a tool: %v", env)
	}
}

// containsAll reports whether every line is in the list.
func containsAll(list []string, lines ...string) bool {
	for _, line := range lines {
		found := false
		for _, have := range list {
			found = found || have == line
		}
		if !found {
			return false
		}
	}
	return true
}

// TestTestEnv: a program of tests is told where the compiler and the library
// are: VAREMARA is a file, VAREMARA_STD a directory with the packages of the library, written once for each compiler.
// covers: VR-2245 VR-2246
func TestTestEnv(t *testing.T) {
	ownCache(t)
	env := testEnv()
	var compiler, library string
	for _, v := range env {
		if value, ok := strings.CutPrefix(v, build.EnvCompiler+"="); ok {
			compiler = value
		}
		if value, ok := strings.CutPrefix(v, build.EnvStd+"="); ok {
			library = value
		}
	}
	if exe, err := os.Executable(); err != nil || compiler != exe {
		t.Errorf("%s = %q, want %q (%v)", build.EnvCompiler, compiler, exe, err)
	}
	for _, name := range []string{"fmt/print.vare", "vare/token/token.vare", "runtime"} {
		if _, err := os.Stat(filepath.Join(library, filepath.FromSlash(name))); err != nil {
			t.Errorf("%s has no %s: %v", build.EnvStd, name, err)
		}
	}
	if again := testEnv(); len(again) != len(env) || !containsAll(again, build.EnvStd+"="+library) {
		t.Errorf("the second call has another library: %v", again)
	}

	// No cache, no library: the programs of tests start all the same.
	t.Setenv("XDG_CACHE_HOME", "")
	t.Setenv("HOME", "")
	if env := testEnv(); env != nil {
		t.Errorf("without a cache the environment is %v, want the one of the process", env)
	}
}

// TestToolRunner: the tool play, which runs the programs of its page, runs as
// the leader of a process group, so that a signal to the compiler ends it with its programs; the other tools run as plain programs.
// covers: VR-3132
func TestToolRunner(t *testing.T) {
	group := reflect.ValueOf(runProgramGroup).Pointer()
	plain := reflect.ValueOf(runProgram).Pointer()
	tests := []struct {
		name  string
		group bool
	}{
		{"fmt", false},
		{"vet", false},
		{"lsp", false},
		{"play", true},
	}
	for _, tt := range tests {
		row, ok := lookupTool(tools, tt.name)
		if !ok {
			t.Fatalf("the table has no row %s", tt.name)
		}
		want := plain
		if tt.group {
			want = group
		}
		if got := reflect.ValueOf(row.runner()).Pointer(); got != want || row.group != tt.group {
			t.Errorf("%s: group %v, runner of a group %v; want %v", tt.name, row.group, got == group, tt.group)
		}
	}
}

// TestProfCommand: "varemara prof" is a command that reads a profile, and it is
// recorded when VAREMARA_RECORD names a file, as every tool that a user starts.
// covers: VR-1371 VR-2235
func TestProfCommand(t *testing.T) {
	native(t)
	ownCache(t)
	record := filepath.Join(t.TempDir(), "prof.rec")
	t.Setenv("VAREMARA_RECORD", record)
	want, err := os.ReadFile("../../tools/prof/testdata/want.txt")
	if err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr := runCommand("prof", "../../tools/prof/testdata/golden.prof")
	if code != exitOK || stdout != string(want) || stderr != "" {
		t.Errorf("exit %d, stdout:\n%s\nstderr: %q", code, stdout, stderr)
	}
	if info, err := os.Stat(record); err != nil || info.Size() == 0 {
		t.Errorf("no recording was written: %v", err)
	}
}
