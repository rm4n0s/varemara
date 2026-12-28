package main

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/hosttest"
)

// lockProgram writes the program of the tests of cant.lock into a new
// directory and returns it: Save passes on what Open can't do. Variant 2
// gives Open one more tag, and variant 3 has no Open.
func lockProgram(t *testing.T, variant int) string {
	t.Helper()
	dir := t.TempDir()
	writeLockProgram(t, dir, variant)
	return dir
}

func writeLockProgram(t *testing.T, dir string, variant int) {
	t.Helper()
	open := "func Open(n int) cant NoFile {\n\tif n == 0 {\n\t\tfail NoFile(\"no file\")\n\t}\n}\n\n"
	call := "\ttry Open(n)\n"
	switch variant {
	case 2:
		open = "func Open(n int) cant NoFile, Locked {\n\tif n == 0 {\n\t\tfail NoFile(\"no file\")\n\t}\n\tif n == 1 {\n\t\tfail Locked(\"locked\")\n\t}\n}\n\n"
	case 3:
		open, call = "", ""
	}
	text := "package main\n\n" + open +
		"func Save(n int) cant Full {\n" + call + "\tif n > 9 {\n\t\tfail Full(\"full\")\n\t}\n}\n\nfunc main() {}\n"
	if err := os.WriteFile(filepath.Join(dir, "main.vare"), []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

const (
	lockComment = "# varemara cant -lock wrote this file. varemara cant -check and varemara test compare it.\n\n"
	openV1      = "Open\n└── [NoFile]"
	openV2      = "Open\n├── [NoFile]\n└── [Locked]"
	saveV1      = "Save\n├── [Full]\n└── Open\n    └── [NoFile]"
	saveV2      = "Save\n├── [Full]\n└── Open\n    ├── [NoFile]\n    └── [Locked]"
	saveV3      = "Save\n└── [Full]"
)

// part is the text of a part of cant.lock.
func part(name, tree string) string { return "== " + name + "\n" + tree + "\n\n" }

// prefixed puts a mark in front of every line of text.
func prefixed(mark, text string) string {
	return mark + strings.ReplaceAll(text, "\n", "\n"+mark) + "\n"
}

// TestCantLockFormat reads cant.lock files and writes them back: what the
// file has, it gives back byte for byte, whatever else it has to say about
// the parts.
func TestCantLockFormat(t *testing.T) {
	tests := []struct {
		name      string
		text      string
		wantNames []string
	}{
		{"a file with two parts", lockComment + part("Open", openV1) + part("Save", saveV1), []string{"Open", "Save"}},
		{"no comment", part("Open", openV1), []string{"Open"}},
		{"only a comment", lockComment, nil},
		{"an empty file", "", nil},
		{"two comments and an empty line", "# one\n\n# two\n" + part("Open", openV1), []string{"Open"}},
		{"parts that are not in order", part("Save", saveV1) + part("Open", openV1), []string{"Save", "Open"}},
		{"more than one empty line between the parts", part("Open", openV1) + "\n\n" + part("Save", saveV1), []string{"Open", "Save"}},
		{"the last part has no empty line", part("Open", openV1) + "== Save\n" + saveV1 + "\n", []string{"Open", "Save"}},
		{"the last part has no newline", "== Save\n" + saveV1, []string{"Save"}},
		{"a name with a package and a method", part("ledger.Open", openV1) + part("UserService.CreateUser", saveV1), []string{"ledger.Open", "UserService.CreateUser"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, cantLockFile), []byte(tt.text), 0o600); err != nil {
				t.Fatal(err)
			}
			lock, err := readCantLock(dir)
			if err != nil {
				t.Fatal(err)
			}
			if lock == nil {
				t.Fatal("the file is there, and readCantLock found none")
			}
			if got := lock.String(); got != tt.text {
				t.Errorf("written back:\n%q\nwant:\n%q", got, tt.text)
			}
			var names []string
			for _, p := range lock.parts {
				names = append(names, p.name)
			}
			if strings.Join(names, ",") != strings.Join(tt.wantNames, ",") {
				t.Errorf("names = %q, want %q", names, tt.wantNames)
			}
		})
	}

	t.Run("no file", func(t *testing.T) {
		lock, err := readCantLock(t.TempDir())
		if lock != nil || err != nil {
			t.Errorf("readCantLock of a directory without the file = %v, %v; want nil, nil", lock, err)
		}
	})
}

// TestCantLockTrees: the tree of a part is what stands under its name, without the empty lines behind it.
// covers: VR-2489
func TestCantLockTrees(t *testing.T) {
	dir := t.TempDir()
	text := lockComment + "== Open\n" + openV1 + "\n\n\n== Save\n" + saveV1 + "\n"
	if err := os.WriteFile(filepath.Join(dir, cantLockFile), []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	lock, err := readCantLock(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(lock.parts) != 2 || lock.parts[0].tree != openV1 || lock.parts[1].tree != saveV1 {
		t.Errorf("the parts are %+v", lock.parts)
	}
}

// TestCantLockSet puts a tree into a file: a new part stands where its
// name belongs, a part that is there is written again, and the other parts stay as they were.
// covers: VR-2485
func TestCantLockSet(t *testing.T) {
	odd := "== Open\n" + openV1 + "\n\n\n" // two empty lines: the file's own, and kept
	tests := []struct {
		name string
		text string
		set  string
		tree string
		want string
	}{
		{"into a file that is not there", "", "Save", saveV1, lockComment + part("Save", saveV1)},
		{"in front of the others", lockComment + part("Pay", "Pay") + part("Save", saveV1), "Open", openV1,
			lockComment + part("Open", openV1) + part("Pay", "Pay") + part("Save", saveV1)},
		{"between two others", lockComment + odd + part("Save", saveV1), "Pay", "Pay\n└── [Late]",
			lockComment + odd + part("Pay", "Pay\n└── [Late]") + part("Save", saveV1)},
		{"behind the others", lockComment + odd, "Save", saveV1, lockComment + odd + part("Save", saveV1)},
		{"behind a part that has no empty line", "== Open\n" + openV1 + "\n", "Save", saveV1, part("Open", openV1) + part("Save", saveV1)},
		{"a part that is there", lockComment + odd + part("Save", saveV1) + part("Zed", "Zed"), "Save", saveV2,
			lockComment + odd + part("Save", saveV2) + part("Zed", "Zed")},
		{"the order is that of the bytes", part("Open", openV1) + part("a", "a"), "Zed", "Zed", part("Open", openV1) + part("Zed", "Zed") + part("a", "a")},
		{"a file with no comment keeps none", part("Zed", "Zed"), "Open", openV1, part("Open", openV1) + part("Zed", "Zed")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			if tt.text != "" {
				if err := os.WriteFile(filepath.Join(dir, cantLockFile), []byte(tt.text), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			lock, err := readCantLock(dir)
			if err != nil {
				t.Fatal(err)
			}
			if lock == nil {
				lock = newCantLock()
			}
			lock.set(tt.set, tt.tree)
			if got := lock.String(); got != tt.want {
				t.Errorf("file:\n%q\nwant:\n%q", got, tt.want)
			}
		})
	}
}

// TestCantLockCommands runs "varemara cant -lock" and "-check" on a program, with the file that each case starts with.
// covers: VR-1360 VR-2487
func TestCantLockCommands(t *testing.T) {
	both := lockComment + part("Open", openV1) + part("Save", saveV1)
	tests := []struct {
		name       string
		program    int
		lock       string // the file at the start, or none
		args       []string
		wantCode   int
		wantStdout string
		wantLock   string // the file after the command, or none
	}{
		{"-check without a file", 1, "", []string{"-check", "DIR"}, 0, "", ""},
		{"-check with nothing changed", 1, both, []string{"-check", "DIR"}, 0, "", both},
		{"-check in the current directory", 1, both, []string{"-check"}, 0, "", both},
		{"-check with a new tag below a function", 2, both, []string{"-check", "DIR"}, 1,
			"cant.lock: the tree of Open changed\n" + prefixed("- ", openV1) + prefixed("+ ", openV2) +
				"cant.lock: the tree of Save changed\n" + prefixed("- ", saveV1) + prefixed("+ ", saveV2), both},
		{"-check with a function that is gone", 3, both, []string{"-check", "DIR"}, 1,
			"cant.lock: no function Open\n" + "cant.lock: the tree of Save changed\n" + prefixed("- ", saveV1) + prefixed("+ ", saveV3), both},
		{"-lock without a file", 1, "", []string{"-lock", "DIR", "Save"}, 0, "", lockComment + part("Save", saveV1)},
		{"-lock in the current directory", 1, "", []string{"-lock", "Save"}, 0, "", lockComment + part("Save", saveV1)},
		{"-lock adds a part between two others", 1, lockComment + part("Open", openV1) + part("Zed", "Zed\n└── [Z]"), []string{"-lock", "DIR", "Save"}, 0, "",
			lockComment + part("Open", openV1) + part("Save", saveV1) + part("Zed", "Zed\n└── [Z]")},
		{"-lock replaces a part, and the others stay as they are", 2, lockComment + "== Open\n" + openV1 + "\n\n\n" + part("Save", saveV1), []string{"-lock", "DIR", "Save"}, 0, "",
			lockComment + "== Open\n" + openV1 + "\n\n\n" + part("Save", saveV2)},
		{"-lock into a header that has no newline", 1, "# my locks", []string{"-lock", "DIR", "Save"}, 0, "", "# my locks\n" + part("Save", saveV1)},
		{"-check of a file with CRLF line ends", 1, strings.ReplaceAll(both, "\n", "\r\n"), []string{"-check", "DIR"}, 0, "", strings.ReplaceAll(both, "\n", "\r\n")},
		{"-check of a file with CRLF line ends that changed", 2, strings.ReplaceAll(both, "\n", "\r\n"), []string{"-check", "DIR"}, 1,
			"cant.lock: the tree of Open changed\n" + prefixed("- ", openV1) + prefixed("+ ", openV2) +
				"cant.lock: the tree of Save changed\n" + prefixed("- ", saveV1) + prefixed("+ ", saveV2), strings.ReplaceAll(both, "\n", "\r\n")},
		{"-lock into a file with CRLF line ends writes LF", 2, strings.ReplaceAll(both, "\n", "\r\n"), []string{"-lock", "DIR", "Save"}, 0, "", lockComment + part("Open", openV1) + part("Save", saveV2)},
		{"-lock and then -check", 2, both, []string{"-lock", "DIR", "Save"}, 0, "", lockComment + part("Open", openV1) + part("Save", saveV2)},
		{"-lock -all writes every part again", 2, both, []string{"-lock", "-all", "DIR"}, 0, "", lockComment + part("Open", openV2) + part("Save", saveV2)},
		{"-lock -all in the current directory", 2, both, []string{"-lock", "-all"}, 0, "", lockComment + part("Open", openV2) + part("Save", saveV2)},
		{"-lock -all puts the parts in order", 1, part("Save", saveV2) + part("Open", openV2), []string{"-lock", "-all", "DIR"}, 0, "", part("Open", openV1) + part("Save", saveV1)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := lockProgram(t, tt.program)
			if tt.lock != "" {
				if err := os.WriteFile(filepath.Join(dir, cantLockFile), []byte(tt.lock), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			args := []string{"cant"}
			for _, a := range tt.args {
				if a == "DIR" {
					a = dir
				}
				args = append(args, a)
			}
			if !contains(tt.args, "DIR") {
				t.Chdir(dir)
			}
			var stdout, stderr bytes.Buffer
			code := run(args, &stdout, &stderr)
			if code != tt.wantCode || stderr.Len() != 0 {
				t.Fatalf("exit code %d, want %d; stderr:\n%s", code, tt.wantCode, stderr.String())
			}
			if stdout.String() != tt.wantStdout {
				t.Errorf("stdout:\n%s\nwant:\n%s", stdout.String(), tt.wantStdout)
			}
			got, err := os.ReadFile(filepath.Join(dir, cantLockFile))
			switch {
			case tt.wantLock == "" && err == nil:
				t.Errorf("a file cant.lock was written:\n%s", got)
			case tt.wantLock != "" && err != nil:
				t.Fatal(err)
			case string(got) != tt.wantLock:
				t.Errorf("cant.lock:\n%q\nwant:\n%q", got, tt.wantLock)
			}
		})
	}
}

// TestCantLockHeaderWithoutNewline: a lock made into a file whose comment
// has no newline at its end reads back, and the check passes.
func TestCantLockHeaderWithoutNewline(t *testing.T) {
	dir := lockProgram(t, 1)
	if err := os.WriteFile(filepath.Join(dir, cantLockFile), []byte("# my locks"), 0o600); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if code := run([]string{"cant", "-lock", dir, "Save"}, &stdout, &stderr); code != 0 {
		t.Fatalf("-lock: exit code %d, stderr:\n%s", code, stderr.String())
	}
	lock, err := readCantLock(dir)
	if err != nil || lock == nil || len(lock.parts) != 1 || lock.parts[0].name != "Save" {
		t.Fatalf("read back: %+v, %v", lock, err)
	}
	if code := run([]string{"cant", "-check", dir}, &stdout, &stderr); code != 0 || stdout.Len() != 0 {
		t.Errorf("-check: exit code %d, stdout:\n%sstderr:\n%s", code, stdout.String(), stderr.String())
	}
}

func contains(list []string, s string) bool {
	for _, e := range list {
		if e == s {
			return true
		}
	}
	return false
}

// TestCantLockRoundTrip: a file that -lock wrote is one that -check
// accepts, and one change of the program is what -check finds.
func TestCantLockRoundTrip(t *testing.T) {
	dir := lockProgram(t, 1)
	for _, name := range []string{"Save", "Open"} {
		var stdout, stderr bytes.Buffer
		if code := run([]string{"cant", "-lock", dir, name}, &stdout, &stderr); code != 0 || stdout.Len() != 0 || stderr.Len() != 0 {
			t.Fatalf("-lock %s: exit code %d, stdout %q, stderr %q", name, code, stdout.String(), stderr.String())
		}
	}
	want := lockComment + part("Open", openV1) + part("Save", saveV1)
	if got, err := os.ReadFile(filepath.Join(dir, cantLockFile)); err != nil || string(got) != want {
		t.Fatalf("cant.lock = %q, %v; want %q", got, err, want)
	}
	var stdout, stderr bytes.Buffer
	if code := run([]string{"cant", "-check", dir}, &stdout, &stderr); code != 0 || stdout.Len() != 0 {
		t.Fatalf("-check: exit code %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
	}
	writeLockProgram(t, dir, 2)
	if code := run([]string{"cant", "-check", dir}, &stdout, &stderr); code != 1 || !strings.HasPrefix(stdout.String(), "cant.lock: the tree of Open changed\n") {
		t.Fatalf("-check after a change: exit code %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
	}
}

// TestCantLockDense: the tree of a call graph with 131070 routes is as long as the graph, so the lock of its function is small and quick, and
// -check of it is too: neither has a limit to run into, as "-routes" has.
// covers: VR-2494
func TestCantLockDense(t *testing.T) {
	dir := t.TempDir()
	data, err := os.ReadFile(filepath.Join(denseCantData, "main.vare"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.vare"), data, 0o600); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	var stdout, stderr bytes.Buffer
	if code := run([]string{"cant", "-lock", dir, "Run"}, &stdout, &stderr); code != 0 || stdout.Len() != 0 || stderr.Len() != 0 {
		t.Fatalf("-lock: exit code %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
	}
	if code := run([]string{"cant", "-check", dir}, &stdout, &stderr); code != 0 || stdout.Len() != 0 || stderr.Len() != 0 {
		t.Fatalf("-check: exit code %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
	}
	got, err := os.ReadFile(filepath.Join(dir, cantLockFile))
	if err != nil {
		t.Fatal(err)
	}
	if lines := strings.Count(string(got), "\n"); lines > 300 {
		t.Errorf("cant.lock has %d lines, want as many as the call graph has (about 100)", lines)
	}
	if !strings.Contains(string(got), "(drawn above)") {
		t.Errorf("cant.lock draws a function twice:\n%s", got)
	}
	if took := time.Since(start); took > time.Minute {
		t.Errorf("-lock and -check took %v", took)
	}
	// What the same flag does with -routes is a usage error (below), and
	// the limit of a number of routes is no flag of the lock.
	if code, err := dispatch([]string{"cant", "-lock", "-limit", "0", dir, "Run"}, &stdout, &stderr); code != exitError || err == nil {
		t.Errorf("-lock with a limit of none: exit code %d, error %v", code, err)
	}
}

// TestCantLockErrors checks the errors of the lock by their routes.
// covers: VR-2499
func TestCantLockErrors(t *testing.T) {
	program := lockProgram(t, 1)
	withLock := func(text string) string {
		dir := lockProgram(t, 1)
		if err := os.WriteFile(filepath.Join(dir, cantLockFile), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		return dir
	}
	unreadable := lockProgram(t, 1)
	if err := os.Mkdir(filepath.Join(unreadable, cantLockFile), 0o700); err != nil {
		t.Fatal(err)
	}
	readOnly := withLock(lockComment + part("Open", openV1))
	if err := os.Chmod(filepath.Join(readOnly, cantLockFile), 0o400); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name      string
		args      []string
		stdout    failable
		skip      func() bool
		wantTag   string
		wantRoute string
		wantMeta  map[string]any
	}{
		{"the file cannot be read", []string{"cant", "-check", unreadable}, ok, nil, tagCantLockRead, "dispatch->cmdCant->cantCheck->readCantLock.CantLockRead", map[string]any{"file": filepath.Join(unreadable, cantLockFile)}},
		{"the file cannot be read for -lock", []string{"cant", "-lock", unreadable, "Save"}, ok, nil, tagCantLockRead, "dispatch->cmdCant->lockCant->readCantLock.CantLockRead", nil},
		{"text before the first part", []string{"cant", "-check", withLock("# a comment\nPay\n== Open\nOpen\n")}, ok, nil, tagCantLockMalformed, "dispatch->cmdCant->cantCheck->readCantLock.CantLockMalformed", map[string]any{"line": 2}},
		{"a part without a name", []string{"cant", "-check", withLock(part("Open", openV1) + "== \nSave\n")}, ok, nil, tagCantLockMalformed, "dispatch->cmdCant->cantCheck->readCantLock.CantLockMalformed", map[string]any{"line": 5}},
		{"a part with == and no name at all", []string{"cant", "-lock", withLock("==\nOpen\n"), "Save"}, ok, nil, tagCantLockMalformed, "dispatch->cmdCant->lockCant->readCantLock.CantLockMalformed", map[string]any{"line": 1}},
		{"a name twice", []string{"cant", "-check", withLock(part("Open", openV1) + part("Open", openV2))}, ok, nil, tagCantLockMalformed, "dispatch->cmdCant->cantCheck->readCantLock.CantLockMalformed", map[string]any{"line": 5, "name": "Open"}},
		{"-lock -all of a malformed file", []string{"cant", "-lock", "-all", withLock("loose text\n")}, ok, nil, tagCantLockMalformed, "dispatch->cmdCant->lockCant->readCantLock.CantLockMalformed", map[string]any{"line": 1}},
		{"the file cannot be written", []string{"cant", "-lock", readOnly, "Save"}, ok, func() bool { return os.Geteuid() == 0 }, tagCantLockWrite, "dispatch->cmdCant->lockCant->writeCantLock->WriteFile.CantLockWrite", map[string]any{"file": filepath.Join(readOnly, cantLockFile)}},
		{"-check of a directory that does not exist", []string{"cant", "-check", filepath.Join(program, "nosuchdir")}, ok, nil, tagCantLockNoDir, "dispatch->cmdCant->cantCheck->readCantLock.CantLockNoDir", map[string]any{"dir": filepath.Join(program, "nosuchdir")}},
		{"-lock -all of a directory that does not exist", []string{"cant", "-lock", "-all", filepath.Join(program, "nosuchdir")}, ok, nil, tagCantLockNoDir, "dispatch->cmdCant->lockCant->readCantLock.CantLockNoDir", nil},
		{"-lock and -check", []string{"cant", "-lock", "-check", program}, ok, nil, tagCantUsage, "dispatch->cmdCant.CantUsage", map[string]any{"command": "cant"}},
		{"-lock with -routes", []string{"cant", "-lock", "-routes", program, "Save"}, ok, nil, tagCantUsage, "dispatch->cmdCant.CantUsage", map[string]any{"command": "cant"}},
		{"-check with -routes", []string{"cant", "-check", "-routes", program}, ok, nil, tagCantUsage, "dispatch->cmdCant.CantUsage", map[string]any{"command": "cant"}},
		{"-all without -lock", []string{"cant", "-all", program}, ok, nil, tagCantUsage, "dispatch->cmdCant.CantUsage", map[string]any{"command": "cant"}},
		{"-all with -check", []string{"cant", "-check", "-all", program}, ok, nil, tagCantUsage, "dispatch->cmdCant.CantUsage", map[string]any{"command": "cant"}},
		{"-lock without a function", []string{"cant", "-lock"}, ok, nil, tagCantUsage, "dispatch->cmdCant.CantUsage", map[string]any{"command": "cant"}},
		{"-lock -all with a function", []string{"cant", "-lock", "-all", program, "Save"}, ok, nil, tagCantUsage, "dispatch->cmdCant.CantUsage", map[string]any{"command": "cant"}},
		{"-check with a function", []string{"cant", "-check", program, "Save"}, ok, nil, tagCantUsage, "dispatch->cmdCant.CantUsage", map[string]any{"command": "cant"}},
		{"-lock of a function that is not there", []string{"cant", "-lock", program, "Paste"}, ok, nil, tagCantNoFunction, "dispatch->cmdCant->lockCant->findCant.CantNoFunction", map[string]any{"function": "Paste"}},
		{"-lock -all of a function that is gone", []string{"cant", "-lock", "-all", withLock(lockComment + part("Gone", "Gone"))}, ok, nil, tagCantNoFunction, "dispatch->cmdCant->lockCant->findCant.CantNoFunction", map[string]any{"function": "Gone"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.skip != nil && tt.skip() {
				t.Skip("the test needs a user that is not root")
			}
			code, err := dispatch(tt.args, tt.stdout.writer(), &bytes.Buffer{})
			if code != exitError {
				t.Errorf("exit code = %d, want %d", code, exitError)
			}
			appErr, isApp := errors.FromError(err)
			if !isApp {
				t.Fatalf("expected *errors.Error, got %T: %v", err, err)
			}
			if appErr.Tag != tt.wantTag {
				t.Errorf("tag = %q, want %q", appErr.Tag, tt.wantTag)
			}
			if !appErr.HasRoute(tt.wantRoute) {
				t.Errorf("unexpected failure path: %s", appErr.Route())
			}
			for k, v := range tt.wantMeta {
				if appErr.Metadata[k] != v {
					t.Errorf("metadata[%q] = %v, want %v", k, appErr.Metadata[k], v)
				}
			}
		})
	}
}

// TestCantLockBackend: the flag of a build is accepted, as for the command without them.
// covers: VR-2478 VR-2490
func TestCantLockBackend(t *testing.T) {
	dir := lockProgram(t, 1)
	for _, args := range [][]string{
		{"cant", "-lock", "-backend", "c", dir, "Save"},
		{"cant", "-check", "-backend", "native", dir},
	} {
		var stdout, stderr bytes.Buffer
		if code := run(args, &stdout, &stderr); code != 0 || stdout.Len() != 0 || stderr.Len() != 0 {
			t.Errorf("%q: exit code %d, stdout %q, stderr %q", args, code, stdout.String(), stderr.String())
		}
	}
}

// TestCantLockDiagnostics: a program with a mistake is not locked or checked, and its mistakes are printed as for a build.
// covers: VR-2478 VR-2479
func TestCantLockDiagnostics(t *testing.T) {
	dir := lockProgram(t, 1)
	if err := os.WriteFile(filepath.Join(dir, "main.vare"), []byte("package main\n\nfunc Save() { nothing() }\n\nfunc main() {}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"cant", "-lock", dir, "Save"}, {"cant", "-check", dir}} {
		if err := os.WriteFile(filepath.Join(dir, cantLockFile), []byte(part("Save", saveV1)), 0o600); err != nil {
			t.Fatal(err)
		}
		var stdout, stderr bytes.Buffer
		code := run(args, &stdout, &stderr)
		if code != exitDiagnostics || stdout.Len() != 0 || !strings.Contains(stderr.String(), "undefined: nothing") {
			t.Errorf("%q: exit code %d, stdout %q, stderr %q", args, code, stdout.String(), stderr.String())
		}
		if got, err := os.ReadFile(filepath.Join(dir, cantLockFile)); err != nil || string(got) != part("Save", saveV1) {
			t.Errorf("%q changed the file: %q, %v", args, got, err)
		}
	}
}

// copyDir copies the files of a directory and of the ones below it.
func copyDir(t *testing.T, from, to string) {
	t.Helper()
	err := filepath.WalkDir(from, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(from, path)
		if err != nil {
			return err
		}
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(to, rel), 0o700)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(to, rel), data, 0o600)
	})
	if err != nil {
		t.Fatal(err)
	}
}

// TestTestLock runs "varemara test" on packages that have a cant.lock:
// it is compared when every test has passed, and not with -run or -skip, not with -no-lock and not after a test that failed.
// covers: VR-1395 VR-3382
func TestTestLock(t *testing.T) {
	changed := "cant.lock: the tree of Pay changed\n" +
		"- Pay\n- ├── Wallet.Spend\n- │   ├── [Broke]\n- │   ├── [Frozen]\n- │   └── [Negative]\n- └── Wallet.Earn\n-     └── [Negative]\n" +
		"+ Pay\n+ ├── Wallet.Spend\n+ │   ├── [Broke]\n+ │   └── [Negative]\n+ └── Wallet.Earn\n+     └── [Negative]\n" +
		"cant.lock: the tree of Wallet.Spend changed\n" +
		"- Wallet.Spend\n- ├── [Broke]\n- ├── [Frozen]\n- └── [Negative]\n" +
		"+ Wallet.Spend\n+ ├── [Broke]\n+ └── [Negative]\n"

	// A package whose test fails, with a lock that is wrong.
	failing := t.TempDir()
	copyDir(t, vtestData+"8.1-fail", failing)
	if err := os.WriteFile(filepath.Join(failing, cantLockFile), []byte(part("Nothing", "Nothing")), 0o600); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name       string
		args       []string
		wantCode   int
		wantStdout string
		wantParts  []string
		notParts   []string
	}{
		{"a lock that fits", []string{"test", vtestData + "37.5-lock"}, 0, "PASS\nok  \t37.5-lock\n", nil, nil},
		{"a lock that changed", []string{"test", vtestData + "37.5-lock-changed"}, 1, changed + "FAIL\nFAIL\t37.5-lock-changed\n", nil, nil},
		{"a lock that changed, and -v", []string{"test", "-v", "-run", "TestEarn", vtestData + "37.5-lock-changed"}, 0, "", []string{"=== RUN   TestEarn\n", "PASS\nok  \t37.5-lock-changed\n"}, []string{"cant.lock"}},
		{"-no-lock", []string{"test", "-no-lock", vtestData + "37.5-lock-changed"}, 0, "PASS\nok  \t37.5-lock-changed\n", nil, nil},
		{"-run", []string{"test", "-run", "TestPay", vtestData + "37.5-lock-changed"}, 0, "PASS\nok  \t37.5-lock-changed\n", nil, nil},
		{"-skip", []string{"test", "-skip", "TestEarn", vtestData + "37.5-lock-changed"}, 0, "PASS\nok  \t37.5-lock-changed\n", nil, nil},
		{"-v and a lock that changed", []string{"test", "-v", vtestData + "37.5-lock-changed"}, 1, "", []string{"--- PASS: TestSpend", changed + "FAIL\nFAIL\t37.5-lock-changed\n"}, []string{"PASS\nok"}},
		{"a test that fails", []string{"test", failing}, 1, "", []string{"--- FAIL: TestPop", "FAIL\n"}, []string{"cant.lock", "no function"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			needCC(t, tt.args)
			needRun(t, tt.args)
			var stdout, stderr bytes.Buffer
			code := run(tt.args, &stdout, &stderr)
			if code != tt.wantCode {
				t.Errorf("exit code = %d, want %d; stderr:\n%s", code, tt.wantCode, stderr.String())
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
		})
	}

	t.Run("a tree of packages", func(t *testing.T) {
		hosttest.NeedRuntime(t) // the same packages were built above
		root := t.TempDir()
		copyDir(t, vtestData+"37.5-lock", filepath.Join(root, "fits"))
		copyDir(t, vtestData+"37.5-lock-changed", filepath.Join(root, "changed"))
		var stdout, stderr bytes.Buffer
		code := run([]string{"test", root + "/..."}, &stdout, &stderr)
		out := stdout.String()
		if code != 1 || !strings.Contains(out, "ok  \t") || !strings.Contains(out, "cant.lock: the tree of Pay changed\n") || !strings.Contains(out, "FAIL\nFAIL\tchanged\nok  \tfits\n") {
			t.Errorf("exit code %d, stdout:\n%sstderr:\n%s", code, out, stderr.String())
		}
	})

	// No directory is the package of the current directory, as "." is.
	for _, tt := range []struct {
		name, from string
		wantCode   int
		wantParts  []string
	}{
		{"no directory, a lock that fits", "37.5-lock", 0, []string{"PASS\nok  \t"}},
		{"no directory, a lock that changed", "37.5-lock-changed", 1, []string{"cant.lock: the tree of Pay changed\n", "FAIL\nFAIL\t"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			hosttest.NeedRuntime(t) // the same packages were built above
			dir := t.TempDir()
			copyDir(t, vtestData+tt.from, dir)
			t.Chdir(dir)
			var stdout, stderr bytes.Buffer
			code := run([]string{"test"}, &stdout, &stderr)
			if code != tt.wantCode {
				t.Errorf("exit code = %d, want %d; stdout:\n%sstderr:\n%s", code, tt.wantCode, stdout.String(), stderr.String())
			}
			for _, part := range tt.wantParts {
				if !strings.Contains(stdout.String(), part) {
					t.Errorf("stdout:\n%swant it to contain:\n%s", stdout.String(), part)
				}
			}
			if tt.wantCode == 1 {
				if _, path, ok := strings.Cut(stdout.String(), "FAIL\nFAIL\t"); !ok || strings.TrimSpace(path) == "" {
					t.Errorf("the line FAIL has no path: %q", stdout.String())
				}
			}
		})
	}

	t.Run("a lock that cannot be read", func(t *testing.T) {
		hosttest.NeedRuntime(t) // the same packages were built above
		dir := t.TempDir()
		copyDir(t, vtestData+"37.5-lock", dir)
		if err := os.Remove(filepath.Join(dir, cantLockFile)); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, cantLockFile), []byte("loose text\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		code, err := dispatch([]string{"test", dir}, &bytes.Buffer{}, &bytes.Buffer{})
		appErr, isApp := errors.FromError(err)
		if code != exitError || !isApp || appErr.Tag != tagCantLockMalformed || !appErr.HasRoute("dispatch->cmdTest->testPackage->testReport->cantCheck->readCantLock.CantLockMalformed") {
			t.Errorf("exit code %d, err %v", code, err)
		}
		if code, err := dispatch([]string{"test", "-no-lock", dir}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 || err != nil {
			t.Errorf("-no-lock: exit code %d, err %v", code, err)
		}
	})
}

// TestExampleServiceLock: the example has the lock of the function that
// its README shows, and the program fits it.
func TestExampleServiceLock(t *testing.T) {
	dir := exampleData + "service"
	data, err := os.ReadFile(filepath.Join(dir, cantLockFile))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "== UserService.CreateUser\n") {
		t.Errorf("cant.lock:\n%s", data)
	}
	var stdout, stderr bytes.Buffer
	if code := run([]string{"cant", "-check", dir}, &stdout, &stderr); code != 0 || stdout.Len() != 0 || stderr.Len() != 0 {
		t.Errorf("exit code %d, stdout:\n%sstderr:\n%s", code, stdout.String(), stderr.String())
	}
	// A tag that the lock does not have is found.
	copied := t.TempDir()
	copyDir(t, dir, copied)
	changed := strings.Replace(string(data), "[NoEmail]", "[NoMail]", 1)
	if changed == string(data) {
		t.Fatalf("cant.lock has no [NoEmail]:\n%s", data)
	}
	if err := os.WriteFile(filepath.Join(copied, cantLockFile), []byte(changed), 0o600); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	if code := run([]string{"cant", "-check", copied}, &stdout, &stderr); code != 1 || !strings.Contains(stdout.String(), "cant.lock: the tree of UserService.CreateUser changed\n") {
		t.Errorf("exit code %d, stdout:\n%sstderr:\n%s", code, stdout.String(), stderr.String())
	}
}
