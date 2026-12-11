package testutil

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestCompare checks what the harness reports for a run that is not the
// one a test program expects.
func TestCompare(t *testing.T) {
	tests := []struct {
		name string
		want Expectation
		got  Outcome
		diff []string // a part of each difference, in order
	}{
		{"as expected", Expectation{Output: []byte("a\n")}, Outcome{Output: []byte("a\n")}, nil},
		{"nothing expected, nothing done", Expectation{}, Outcome{}, nil},
		{
			"a panic as expected",
			Expectation{Output: []byte("a\n"), Exit: 2, Stderr: []string{"panic: boom"}},
			Outcome{Output: []byte("a\n"), Exit: 2, Stderr: []byte("panic: boom\n")}, nil,
		},
		{
			"lines of the standard error output among others",
			Expectation{Exit: 2, Stderr: []string{"panic: index out of range [5] with length 3", "route: main->at"}},
			Outcome{Exit: 2, Stderr: []byte("first\npanic: index out of range [5] with length 3\nroute: main->at\nlast\n")}, nil,
		},
		{
			"the start of a line, marked so",
			Expectation{Exit: 2, Stderr: []string{"panic: index out of range [..."}},
			Outcome{Exit: 2, Stderr: []byte("panic: index out of range [5] with length 3\n")}, nil,
		},
		{
			"the start of no line",
			Expectation{Exit: 2, Stderr: []string{"index out of range [..."}},
			Outcome{Exit: 2, Stderr: []byte("panic: index out of range [5] with length 3\n")},
			[]string{`standard error output: no line "index out of range [..."`},
		},
		{
			"a part of a line is not the line",
			Expectation{Exit: 2, Stderr: []string{"route: main->at"}},
			Outcome{Exit: 2, Stderr: []byte("panic: boom\nroute: main->at->deeper\n")},
			[]string{`standard error output: no line "route: main->at"`},
		},
		{"another output", Expectation{Output: []byte("a\n")}, Outcome{Output: []byte("b\n")}, []string{"standard output:\n--- got\nb\n--- want\na\n---"}},
		{"an output that nobody expects", Expectation{}, Outcome{Output: []byte("b\n")}, []string{"standard output:"}},
		{"another exit code", Expectation{Exit: 2}, Outcome{Exit: 1}, []string{"exit code: got 1, want 2"}},
		{"a program that should have ended with 0", Expectation{}, Outcome{Exit: 124}, []string{"exit code: got 124, want 0"}},
		{"a standard error output that nobody expects", Expectation{}, Outcome{Stderr: []byte("warning\n")}, []string{"standard error output: got\nwarning\n--- want nothing"}},
		{
			"a line that is missing",
			Expectation{Exit: 2, Stderr: []string{"panic: boom", "panic: other"}},
			Outcome{Exit: 2, Stderr: []byte("panic: boom\n")},
			[]string{`standard error output: no line "panic: other"`},
		},
		{
			"everything differs",
			Expectation{Output: []byte("a\n"), Exit: 2, Stderr: []string{"panic"}},
			Outcome{Output: []byte(""), Exit: 0, Stderr: []byte("")},
			[]string{"standard output:", "exit code: got 0, want 2", `no line "panic"`},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Compare(tt.want, tt.got)
			if len(got) != len(tt.diff) {
				t.Fatalf("%d differences, want %d: %q", len(got), len(tt.diff), got)
			}
			for i := range got {
				if !strings.Contains(got[i], tt.diff[i]) {
					t.Errorf("difference %d = %q, want it to contain %q", i, got[i], tt.diff[i])
				}
			}
		})
	}
}

// TestReadExpectation checks the files beside a test program: each is
// optional, and what is written from a run is read back as it was.
func TestReadExpectation(t *testing.T) {
	dir := t.TempDir()
	if got := ReadExpectation(t, dir); got.Output != nil || got.Exit != 0 || got.Stderr != nil {
		t.Errorf("a program without files expects %+v", got)
	}
	if got := programFlags(t, dir); got != nil {
		t.Errorf("a program without the file flags has the flags %q", got)
	}

	files := map[string]string{
		wantOutputFile: "one\ntwo\n",
		wantExitFile:   "2\n",
		wantStderrFile: "panic: boom\n\n  second line\n",
		flagsFile:      "-no-bounds-check\n\n  -release  \n",
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	got := ReadExpectation(t, dir)
	if string(got.Output) != "one\ntwo\n" || got.Exit != 2 {
		t.Errorf("the expectation is %q with the exit code %d", got.Output, got.Exit)
	}
	if len(got.Stderr) != 2 || got.Stderr[0] != "panic: boom" || got.Stderr[1] != "  second line" {
		t.Errorf("the lines of the standard error output are %q", got.Stderr)
	}
	if flags := programFlags(t, dir); len(flags) != 2 || flags[0] != "-no-bounds-check" || flags[1] != "-release" {
		t.Errorf("the flags are %q", flags)
	}

	// A run that ends with a code writes it; a run that ends with 0
	// takes the file away.
	writeExpectation(t, dir, Outcome{Output: []byte("x\n"), Exit: 3})
	if got := ReadExpectation(t, dir); string(got.Output) != "x\n" || got.Exit != 3 {
		t.Errorf("after an update the expectation is %q with the exit code %d", got.Output, got.Exit)
	}
	writeExpectation(t, dir, Outcome{Output: []byte("y\n")})
	if got := ReadExpectation(t, dir); string(got.Output) != "y\n" || got.Exit != 0 {
		t.Errorf("after an update the expectation is %q with the exit code %d", got.Output, got.Exit)
	}
	if _, err := os.Stat(filepath.Join(dir, wantExitFile)); !os.IsNotExist(err) {
		t.Errorf("want.exit is still there after a run that ended with 0 (err %v)", err)
	}
	writeExpectation(t, dir, Outcome{}) // no file to take away
}

// TestRunProgram runs the harness on a program of its own, from the
// source to the comparison, and with an update of the files.
func TestRunProgram(t *testing.T) {
	variants := Variants(t)
	if len(variants) == 0 {
		t.Skip("no C compiler is installed: gcc or clang is needed to build a test program")
	}
	if len(variants)%3 != 0 || !strings.HasSuffix(variants[1].Name, "-sanitize") || !strings.HasSuffix(variants[2].Name, "-release") {
		t.Fatalf("the variants are %+v", variants)
	}
	compiler := BuildCompiler(t)
	dir := t.TempDir()
	src := "// A program of the test of the harness.\npackage main\n\nfunc main() {\n\ta := [2]int{1, 2}\n\ti := 2\n\tprintln(\"before\")\n\tprintln(a[i])\n}\n"
	if err := os.WriteFile(filepath.Join(dir, "main.vare"), []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, wantStderrFile), []byte("panic: index out of range [2] with length 2\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	// The first run writes what the program does.
	RunProgram(t, compiler, dir, variants[:1], true)
	want := ReadExpectation(t, dir)
	if string(want.Output) != "before\n" || want.Exit != 2 {
		t.Fatalf("the update wrote %q and the exit code %d", want.Output, want.Exit)
	}
	// Every variant does the same.
	RunProgram(t, compiler, dir, variants, false)

	// The flags of the program reach the compiler: without the check of
	// the index, this program reads the next field of its struct and
	// ends well. (What it reads is not defined, so a test program of
	// testdata/run never does this, and only the plain build runs.)
	unchecked := t.TempDir()
	src = "package main\n\ntype pair struct {\n\tfirst  [2]int\n\tsecond [2]int\n}\n\nfunc at(p *pair, i int) int { return p.first[i] }\n\nfunc main() {\n\tp := pair{second: [2]int{7, 8}}\n\t_ = at(&p, 2)\n\tprintln(\"quiet\")\n}\n"
	if err := os.WriteFile(filepath.Join(unchecked, "main.vare"), []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(unchecked, flagsFile), []byte("-no-bounds-check\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	got := BuildAndRun(t, compiler, unchecked, variants[0])
	if diffs := Compare(Expectation{Output: []byte("quiet\n")}, got); len(diffs) != 0 {
		t.Errorf("with -no-bounds-check in the file flags: %q", diffs)
	}
	if err := os.Remove(filepath.Join(unchecked, flagsFile)); err != nil {
		t.Fatal(err)
	}
	got = BuildAndRun(t, compiler, unchecked, variants[0])
	if diffs := Compare(Expectation{Exit: 2, Stderr: []string{"panic: index out of range [2] with length 2"}}, got); len(diffs) != 0 {
		t.Errorf("without the file flags: %q", diffs)
	}
}
