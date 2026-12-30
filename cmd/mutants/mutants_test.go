package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/rm4n0s/errors"
)

const small = "testdata/small"

// TestMutantsOf checks the changes of small pieces of code, in their order.
func TestMutantsOf(t *testing.T) {
	for _, tt := range []struct {
		name string
		body string   // of a function with the results (int, error)
		want []string // what each change makes of the body
	}{
		{"a comparison", "_ = a < b", []string{"", "_ = a >= b", "_ = a <= b"}},
		{"equal", "x := a == b", []string{"x := a != b"}},
		{"arithmetic", "x := a&^b + c<<d", []string{"x := a&b + c<<d", "x := a&^b - c<<d", "x := a&^b + c>>d"}},
		{"and, or", "x := a && b || c", []string{"x := a || b || c", "x := a && b && c"}},
		{"numbers", "x := 0 * 0x10", []string{"x := 1 * 0x10", "x := 0 / 0x10", "x := 0 * 17", "x := 0 * 15"}},
		{"no whole number", `x := 1.5 - '1'`, []string{`x := 1.5 + '1'`}},
		{"a condition", "if a { f() }", []string{"if true { f() }", "if false { f() }", "if a {  }"}},
		{"a constant condition", "for true { }", []string{"for false { }"}},
		{"statements", "a = b; defer f()", []string{"; defer f()", "a = b; "}},
		{"steps", "a++; b += c", []string{"; b += c", "a--; b += c", "a++; ", "a++; b -= c"}},
		{"a return", "return f()", []string{"return *new(int), *new(error)"}},
		{"a return of zeros", "return 0, nil", []string{"return 1, nil"}},
		{"a function inside", "g := func() string { return a }", []string{"g := func() string { return *new(string) }"}},
		{"a function without results", "g := func() { return }", nil},
		{"a jump", "for { break }", []string{"for {  }"}},
		{"a constant and a type", "const c = 1; type t [3]int", []string{"const c = 2; type t [3]int", "const c = 0; type t [3]int"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			const head, end = "package p\n\nfunc f() (int, error) {\n", "\n}\n"
			src := []byte(head + tt.body + end)
			list, err := mutantsOf("p/f.go", src)
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for i, m := range list {
				if m.number != i+1 || m.line != 4 || m.file != "p/f.go" {
					t.Errorf("the change %d is %s in the line %d", i+1, m.name(), m.line)
				}
				got = append(got, strings.TrimSuffix(strings.TrimPrefix(string(m.apply(src)), head), end))
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("the changes of %q:\n%q\nwant\n%q", tt.body, got, tt.want)
			}
		})
	}
}

// copySmall copies the small module and returns its directory.
func copySmall(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(small)); err != nil {
		t.Fatal(err)
	}
	return dir
}

func read(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func write(t *testing.T, name, text string) string {
	t.Helper()
	if err := os.WriteFile(name, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return name
}

// runTool runs the command, which must do its work.
func runTool(t *testing.T, code int, args ...string) string {
	t.Helper()
	var stdout, stderr bytes.Buffer
	got, err := run(t.Context(), args, &stdout, &stderr)
	if err != nil {
		t.Fatalf("%v\n%s", err, stderr.String())
	}
	if got != code {
		t.Errorf("exit code %d, want %d\n%s", got, code, stdout.String())
	}
	return stdout.String()
}

// TestRun runs the mutants of a small package whose tests miss two places: the tool
// finds those and no other. A change that does not compile (255 to 256 of a uint8)
// is not counted. The module stays as it is.
// covers: VR-2008 VR-3167
func TestRun(t *testing.T) {
	dir := copySmall(t)
	work := t.TempDir()
	alive := filepath.Join(work, "alive.txt")
	source := read(t, filepath.Join(dir, "calc", "calc.go"))
	got := runTool(t, exitOK, "-root", dir, "-work", work, "-test", "go test ./calc", "-alive", alive, "calc")
	if want := "mutants: 13   killed: 10   alive: 3   the same program, by review: 0\nkilled: 76.9% of 13\n"; got != want {
		t.Errorf("the report:\n%s\nwant\n%s", got, want)
	}
	const want = "calc/calc.go#4:6: > to >=: if x > limit { // \">=\" does the same: no test can see it\n" +
		"calc/calc.go#7:16: without the statement: calls++ // no test looks at it\n" +
		"calc/calc.go#8:16: ++ to --: calls++ // no test looks at it\n"
	if text := read(t, alive); text != want {
		t.Errorf("alive:\n%s\nwant\n%s", text, want)
	}
	if read(t, filepath.Join(dir, "calc", "calc.go")) != source {
		t.Error("the file of the module was changed")
	}
	if entries, err := os.ReadDir(work); err != nil || len(entries) != 1 {
		t.Errorf("the copies are not gone: %v %v", entries, err)
	}
	// Every fifth change: 1, 6 and 11 of 14.
	if got := runTool(t, exitOK, "-root", dir, "-work", work, "-test", "go test ./calc", "-sample", "5", "calc"); !strings.HasPrefix(got, "mutants: 3   killed: 3   alive: 0 ") {
		t.Errorf("every fifth:\n%s", got)
	}
	// The files of a name alone, with their numbers, and the sample is one of those.
	list := func(args ...string) string {
		return runTool(t, exitOK, append([]string{"-list", "-root", dir}, args...)...)
	}
	var deep strings.Builder
	for line := range strings.Lines(list("calc/...")) {
		if strings.HasPrefix(line, "calc/deep/deep.go#") {
			deep.WriteString(line)
		}
	}
	if got := list("-only", "d*.go", "calc/..."); got == "" || got != deep.String() {
		t.Errorf("the changes of d*.go:\n%s\nwant\n%s", got, deep.String())
	}
	if first, _, _ := strings.Cut(deep.String(), "\n"); list("-only", "d*.go", "-sample", "100", "calc/...") != first+"\n" {
		t.Errorf("the first change of d*.go is not %s", first)
	}
	// The command knows the file of the change. It runs twice without one.
	files := filepath.Join(t.TempDir(), "files")
	runTool(t, exitOK, "-root", dir, "-work", work, "-test", `echo "<$MUTANT_FILE>" >>'`+files+"'", "-jobs", "1", "-sample", "5", "calc")
	if got, want := read(t, files), "<>\n<>\n"+strings.Repeat("<calc/calc.go>\n", 3); got != want {
		t.Errorf("the command got\n%swant\n%s", got, want)
	}
}

// TestSlow: a change that makes a loop endless is killed by the time, with a note,
// and the packages below one are changed with it. The limit is long, since the tests
// of the other changes have to end within it on a busy machine too.
// covers: VR-3167
func TestSlow(t *testing.T) {
	got := runTool(t, exitOK, "-root", copySmall(t), "-work", t.TempDir(), "-test", "go test ./calc/deep", "-timeout", "45s", "-jobs", "4", "calc/deep/...")
	if want := "of the killed, 3 whose tests did not end in time\n"; !strings.HasSuffix(got, want) {
		t.Errorf("the report:\n%s\nwant at its end\n%s", got, want)
	}
	if list := runTool(t, exitOK, "-list", "-root", small, "calc/..."); !strings.Contains(list, "calc/calc.go#1:") || !strings.Contains(list, "calc/deep/deep.go#1:") || strings.Contains(list, "list_gen.go") {
		t.Errorf("the changes of calc/...:\n%s", list)
	}
}

const document = "# Mutants\n\n## Results\n\n| Package | Floor | Commit | Date | Mutants | Killed | Alive | The same program |\n|---|---|---|---|---|---|---|---|\n" +
	"| `calc` | 80% | abc | 2026-01-01 | 9 | 9 | 0 | 0 |\n| `other` | 90% | abc | 2026-01-01 | 9 | 9 | 0 | 0 |\n\n" +
	"## Taken out of the count\n\n| Mutant | Change | Reason |\n|---|---|---|\n| `calc/calc.go#4` | `> to >=` | the two are the same number |\n| `gone/x.go#1` | `a \\| b` | another package |\n"

// TestTable checks the floor, the reviewed mutants, and what -record writes.
// covers: VR-2010 VR-2011 VR-3168
func TestTable(t *testing.T) {
	dir := copySmall(t)
	file := write(t, filepath.Join(dir, "MUTATION.md"), document)
	log := filepath.Join(dir, "log.tsv")
	args := []string{"-root", dir, "-work", t.TempDir(), "-test", "go test ./calc", "-table", file, "-log", log}
	got := runTool(t, exitOK, append(args, "calc")...)
	if want := "mutants: 13   killed: 10   alive: 2   the same program, by review: 1\nkilled: 83.3% of 12 (floor: 80%)\n"; got != want {
		t.Errorf("the report:\n%s\nwant\n%s", got, want)
	}

	// The verdicts are in the log: the tests are not asked again, and -record
	// changes the row alone. The floor goes up to the share.
	args[slices.Index(args, "go test ./calc")] = "false"
	runTool(t, exitOK, append(args, "-record", "-commit", "def", "calc")...)
	row := "| `calc` | 83% | def | " + time.Now().Format(time.DateOnly) + " | 13 | 10 | 2 | 1 |"
	if want := strings.Replace(document, "| `calc` | 80% | abc | 2026-01-01 | 9 | 9 | 0 | 0 |", row, 1); read(t, file) != want {
		t.Errorf("the document:\n%s\nwant\n%s", read(t, file), want)
	}

	// A share below the floor.
	write(t, file, strings.Replace(document, "80%", "84%", 1))
	if got := runTool(t, exitBelow, append(args, "calc")...); !strings.Contains(got, "(floor: 84%)") {
		t.Errorf("the report:\n%s", got)
	}
	runTool(t, exitBelow, append(args, "-record", "calc")...)
	if text := read(t, file); !strings.Contains(text, "| `calc` | 84% | ") {
		t.Errorf("a floor went down:\n%s", text)
	}

	// With -again the ones that are alive are asked again: the tests see one now.
	test := filepath.Join(dir, "calc", "more_test.go")
	write(t, test, "package calc\n\nimport \"testing\"\n\nfunc TestCalls(t *testing.T) {\n\tcalls = 0\n\tDouble(1)\n\tif calls != 1 {\n\t\tt.Error(calls)\n\t}\n}\n")
	args[slices.Index(args, "false")] = "go test ./calc"
	got = runTool(t, exitOK, append(args, "-again", "calc")...)
	if want := "mutants: 13   killed: 12   alive: 0   the same program, by review: 1\nkilled: 100.0% of 12 (floor: 84%)\n"; got != want {
		t.Errorf("with one test more:\n%s\nwant\n%s", got, want)
	}

	// A reviewed mutant that a test kills is said to be needless.
	write(t, file, strings.Replace(document, "`calc/calc.go#4` | `> to >=`", "`calc/calc.go#3` | `> to <=`", 1))
	if got := runTool(t, exitOK, append(args, "calc")...); !strings.Contains(got, "calc/calc.go#3 is in the list of the reviewed ones, and a test kills it") {
		t.Errorf("the report:\n%s", got)
	}

	// One whose tests did not end in time was not noticed by them: it stays
	// reviewed, and -again asks once more.
	kept := read(t, log)
	slowLog := regexp.MustCompile(`(calc/calc\.go#3\t\w+\t)killed\n`).ReplaceAllString(kept, "${1}slow\n")
	if slowLog == kept {
		t.Fatalf("no verdict of calc/calc.go#3 to change:\n%s", kept)
	}
	write(t, log, slowLog)
	const unsure = "calc/calc.go#3 is in the list of the reviewed ones, and its tests did not end in time"
	if got := runTool(t, exitOK, append(args, "calc")...); !strings.Contains(got, unsure) || !strings.Contains(got, "by review: 1\n") || strings.Contains(got, "a test kills it") {
		t.Errorf("the report:\n%s", got)
	}
	if got := runTool(t, exitOK, append(args, "-again", "calc")...); strings.Contains(got, unsure) || !strings.Contains(got, "calc/calc.go#3 is in the list of the reviewed ones, and a test kills it") {
		t.Errorf("the report with -again:\n%s", got)
	}

	// A package without a row gets one.
	write(t, file, document)
	write(t, log, "")
	runTool(t, exitOK, append(args[:len(args)-2:len(args)-2], "-record", "-commit", "def", "-timeout", "4s", "-test", "go test ./calc/deep", "calc/deep")...)
	if text := read(t, file); !strings.Contains(text, "| 0 | 0 |\n| `calc/deep` | 90% | def | ") {
		t.Errorf("the document:\n%s", text)
	}
}

// closedPipe makes a pipe with a name, which opens and reads as empty, and whose
// reader is gone after it was opened for writing, so that no write to it works. It
// returns its name and the command that waits until the reader is gone.
func closedPipe(t *testing.T) (name, wait string) {
	t.Helper()
	dir := t.TempDir()
	name, gone := filepath.Join(dir, "pipe"), filepath.Join(dir, "gone")
	if err := syscall.Mkfifo(name, 0o600); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		// Each open waits for the other end: the one that reads the log, then the one
		// that writes it.
		for _, flag := range []int{os.O_WRONLY, os.O_RDONLY} {
			f, err := os.OpenFile(name, flag, 0)
			if err == nil {
				err = f.Close()
			}
			if err != nil {
				done <- err
				return
			}
		}
		done <- os.WriteFile(gone, nil, 0o600)
	}()
	t.Cleanup(func() {
		select {
		case err := <-done:
			if err != nil {
				t.Error(err)
			}
		case <-time.After(10 * time.Second):
			t.Error("nobody read the pipe and then wrote to it")
		}
	})
	return name, "n=0; until [ -e '" + gone + "' ] || [ $n = 300 ]; do sleep 0.1; n=$((n+1)); done"
}

// TestErrors checks what the command cannot do, with the route of each.
func TestErrors(t *testing.T) {
	dir := copySmall(t)
	work := t.TempDir()
	table := func(name, text string) string { return write(t, filepath.Join(work, name), text) }
	broken := t.TempDir()
	write(t, filepath.Join(broken, "x.go"), "package x\n\nfunc {\n")
	undefined := t.TempDir()
	write(t, filepath.Join(undefined, "go.mod"), "module x\n\ngo 1.27\n")
	write(t, filepath.Join(undefined, "x.go"), "package x\n\nvar x = y + 1\n")
	base := []string{"-root", dir, "-work", work, "-test", "go test ./calc", "-sample", "100"}
	none := filepath.Join(work, "none", "file")
	for _, tt := range []struct {
		name  string
		args  []string
		route string
	}{
		{"no package", []string{"-test", "true"}, "run->parseFlags." + tagUsage},
		{"no command", []string{"calc"}, "run->parseFlags." + tagUsage},
		{"an unknown flag", []string{"-x"}, "run->parseFlags." + tagUsage},
		{"a pattern that is none", []string{"-test", "true", "-only", "[", "calc"}, "run->parseFlags." + tagUsage},
		{"a record of a file", []string{"-test", "true", "-only", "calc.go", "-record", "-table", "x", "calc"}, "run->parseFlags." + tagUsage},
		{"a name that no file has", append(base, "-only", "x*.go", "calc"), "run." + tagNoMutants},
		{"a sample of none", []string{"-test", "true", "-sample", "0", "calc"}, "run->parseFlags." + tagUsage},
		{"a record of a sample", []string{"-test", "true", "-sample", "2", "-record", "-table", "x", "calc"}, "run->parseFlags." + tagUsage},
		{"a package that is not there", append(base, "none"), "run->collect." + tagWalkFailed},
		{"a package without Go", []string{"-root", work, "-test", "true", "."}, "run->collect." + tagNoMutants},
		{"a file that is no Go", []string{"-root", broken, "-test", "true", "."}, "run->collect->mutantsOf." + tagParseFailed},
		{"tests that fail without a change", []string{"-root", dir, "-work", work, "-test", "false", "calc"}, "run->runAll->runner.run->runner.first." + tagTestsFail},
		{"a package that does not build", []string{"-root", undefined, "-work", work, "-test", "true", "."}, "run->runAll->runner.run->runner.first." + tagNoBuild},
		{"no place for the copies", []string{"-root", dir, "-work", none, "-test", "true", "calc"}, "run->runAll->runner.run." + tagCopyFailed},
		{"no table", append(base, "-table", none, "calc"), "run->readTable." + tagTableReadFailed},
		{"a floor that is no number", append(base, "-table", table("a", strings.Replace(document, "80%", "x", 1)), "calc"), "run->readTable." + tagBadTable},
		{"a row that is too short", append(base, "-table", table("b", strings.Replace(document, "| 9 | 9 | 0 | 0 |", "| 9 |", 1)), "calc"), "run->readTable." + tagBadTable},
		{"a review without a reason", append(base, "-table", table("c", strings.Replace(document, "the two are the same number", "", 1)), "calc"), "run->readTable." + tagBadTable},
		{"a review of another change", append(base, "-table", table("d", strings.Replace(document, "> to >=", "< to >=", 1)), "calc"), "run->table.reviewedOf." + tagOldReview},
		{"a review of a number that is gone", append(base, "-table", table("e", strings.Replace(document, "calc.go#4", "calc.go#99", 1)), "calc"), "run->table.reviewedOf." + tagOldReview},
		{"a file for the alive ones that cannot be written", append(base, "-alive", none, "calc"), "run." + tagAliveWriteFailed},
		{"a log that cannot be made", append(base, "-log", none, "calc"), "run->runAll." + tagLogOpenFailed},
		{"a log that cannot be read", append(base, "-log", work, "calc"), "run->runAll->readLog." + tagLogReadFailed},
		{"a document without a table", []string{"-root", dir, "-work", work, "-test", "go test ./calc/deep", "-timeout", "2s", "-record", "-table", table("f", "# Mutants\n"), "calc/deep"}, "run->table.record." + tagBadTable},
	} {
		t.Run(tt.name, func(t *testing.T) {
			code, err := run(t.Context(), tt.args, &bytes.Buffer{}, &bytes.Buffer{})
			e, ok := errors.FromError(err)
			if !ok {
				t.Fatalf("expected *errors.Error, got %T", err)
			}
			if !e.HasRoute(tt.route) {
				t.Errorf("unexpected failure path: %s", e.Route())
			}
			if code != exitError {
				t.Errorf("exit code %d", code)
			}
		})
	}
	t.Run("stopped", func(t *testing.T) {
		ctx, stop := context.WithTimeout(t.Context(), 3*time.Second)
		defer stop()
		_, err := run(ctx, []string{"-root", dir, "-work", work, "-test", "sleep 60", "calc"}, &bytes.Buffer{}, &bytes.Buffer{})
		if e, ok := errors.FromError(err); !ok || !e.HasRoute("run->runAll->runner.run->runner.first."+tagStopped) {
			t.Errorf("unexpected error: %v", err)
		}
	})
	t.Run("nobody reads", func(t *testing.T) {
		_, err := run(t.Context(), []string{"-list", "-root", dir, "calc"}, failingWriter{}, &bytes.Buffer{})
		if e, ok := errors.FromError(err); !ok || !e.HasRoute("run."+tagPrintFailed) {
			t.Errorf("unexpected error: %v", err)
		}
		err = (&counts{}).print(failingWriter{}, 0, false)
		if e, ok := errors.FromError(err); !ok || !e.HasRoute("counts.print."+tagPrintFailed) {
			t.Errorf("unexpected error: %v", err)
		}
	})
	shut := func(t *testing.T, name string, mode os.FileMode) {
		t.Helper()
		if os.Getuid() == 0 {
			t.Skip("root may read and write everything")
		}
		if err := os.Chmod(name, mode); err != nil {
			t.Fatal(err)
		}
	}
	t.Run("a table that cannot be written", func(t *testing.T) {
		file := table("shut", document)
		shut(t, file, 0o444)
		_, err := run(t.Context(), []string{"-root", dir, "-work", work, "-test", "go test ./calc", "-record", "-table", file, "calc"}, &bytes.Buffer{}, &bytes.Buffer{})
		if e, ok := errors.FromError(err); !ok || !e.HasRoute("run->table.record."+tagTableWriteFailed) {
			t.Errorf("unexpected error: %v", err)
		}
	})
	t.Run("a file that cannot be read", func(t *testing.T) {
		dir := copySmall(t)
		shut(t, filepath.Join(dir, "calc", "calc.go"), 0)
		_, err := run(t.Context(), []string{"-list", "-root", dir, "calc"}, &bytes.Buffer{}, &bytes.Buffer{})
		if e, ok := errors.FromError(err); !ok || !e.HasRoute("run->collect."+tagSourceReadFailed) {
			t.Errorf("unexpected error: %v", err)
		}
	})
	t.Run("a copy that cannot be written", func(t *testing.T) {
		dir := copySmall(t)
		shut(t, filepath.Join(dir, "calc", "calc.go"), 0o444)
		_, err := (&runner{}).one(t.Context(), dir, &mutant{file: "calc/calc.go"})
		if e, ok := errors.FromError(err); !ok || !e.HasRoute("runner.one."+tagMutantWriteFailed) {
			t.Errorf("unexpected error: %v", err)
		}
	})
	t.Run("a log that takes nothing more", func(t *testing.T) {
		pipe, wait := closedPipe(t)
		_, err := run(t.Context(), []string{"-root", dir, "-work", work, "-test", wait, "-timeout", "30s", "-log", pipe, "calc"}, &bytes.Buffer{}, &bytes.Buffer{})
		if e, ok := errors.FromError(err); !ok || e.Tag != tagLogWriteFailed || !strings.Contains(e.Route(), "runner.run") {
			t.Errorf("unexpected error: %v", err)
		}
	})
	t.Run("a directory that is gone", func(t *testing.T) {
		gone := filepath.Join(t.TempDir(), "gone")
		if err := os.Mkdir(gone, 0o755); err != nil {
			t.Fatal(err)
		}
		t.Chdir(gone)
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
			t.Chdir(locked)
			shut(t, locked, 0)
			if _, err := os.Getwd(); err == nil {
				t.Skip("the system gives the directory of a process that was removed, and one that nobody may read")
			}
		}
		_, err := run(t.Context(), []string{"-root", dir, "-work", "here", "-test", "true", "calc"}, &bytes.Buffer{}, &bytes.Buffer{})
		if e, ok := errors.FromError(err); !ok || !e.HasRoute("run->runAll."+tagRootFailed) {
			t.Errorf("unexpected error: %v", err)
		}
	})
	t.Run("a copy without the file", func(t *testing.T) {
		m := &mutant{file: "none.go"}
		_, err := (&runner{}).one(t.Context(), dir, m)
		if e, ok := errors.FromError(err); !ok || !e.HasRoute("runner.one."+tagMutantReadFailed) {
			t.Errorf("unexpected error: %v", err)
		}
	})
}

// A failingWriter is one that nobody reads.
type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, os.ErrClosed }
