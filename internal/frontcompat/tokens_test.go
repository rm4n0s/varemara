package frontcompat

import (
	"bytes"
	"context"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/rm4n0s/varemara/internal/testutil"
)

// roots are the directories, below the root of the repository, whose source
// files the tests of this package read.
var roots = []string{"std", "tools", "examples", "testdata"}

// repoRoot is the root of the repository, seen from this package.
const repoRoot = "../.."

// exitError is the exit code of a command that could not do its work (a file
// that cannot be read).
const exitError = 2

// runLimit is how long one command may take: "varemara fmt" on every file of the repository
// needs seconds, and minutes on a machine that has much else to do.
const runLimit = 20 * time.Minute

// repoLimit is how long a command may take on the whole repository
// (TestVetOfTheRepository, TestFmtOfTheRepository). It only guards against a
// command that hangs: on a machine that is busy with other work, one check
// of vet over the library alone took more than two minutes.
const repoLimit = 10 * time.Minute

// An outcome is what a command did: what it wrote and how it ended.
type outcome struct {
	stdout, stderr []byte
	exit           int
}

// sourceFiles returns the files that end in ".vare" under the roots, as paths
// from the root of the repository with / between the names, in order.
func sourceFiles(t *testing.T, root string) []string {
	t.Helper()
	var files []string
	for _, dir := range roots {
		err := filepath.WalkDir(filepath.Join(root, dir), func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !d.IsDir() && strings.HasSuffix(d.Name(), ".vare") {
				rel, err := filepath.Rel(root, path)
				if err != nil {
					return err
				}
				// The test depends on every file, so that "go test" does not
				// keep a result for a file that changed: the commands read
				// them, and the test itself must too.
				if _, err := os.ReadFile(path); err != nil {
					return err
				}
				files = append(files, filepath.ToSlash(rel))
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	slices.Sort(files)
	return files
}

// run starts the program with the arguments in the directory dir, in the
// environment env, and returns what it did. A program that cannot be started or
// that takes more than runLimit is an error.
func run(env []string, dir, program string, args ...string) (outcome, error) {
	return runWithin(runLimit, env, dir, program, args...)
}

// runWithin is run with the limit given.
func runWithin(limit time.Duration, env []string, dir, program string, args ...string) (outcome, error) {
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, program, args...)
	cmd.Dir, cmd.Env, cmd.Stdout, cmd.Stderr = dir, env, &stdout, &stderr
	err := cmd.Run()
	if _, exited := err.(*exec.ExitError); err != nil && !exited {
		return outcome{}, fmt.Errorf("%s %v: %w", program, args, err)
	}
	if ctx.Err() != nil {
		return outcome{}, fmt.Errorf("%s %v took more than %v", program, args, limit)
	}
	return outcome{stdout.Bytes(), stderr.Bytes(), cmd.ProcessState.ExitCode()}, nil
}

// differ says in one line how two outcomes differ, or returns "" for the same.
func differ(a, b outcome) string {
	switch {
	case a.exit != b.exit:
		return fmt.Sprintf("exit code %d, and %d with the front end in Varemara", a.exit, b.exit)
	case !bytes.Equal(a.stdout, b.stdout):
		return "standard output: " + firstDifference(a.stdout, b.stdout)
	case !bytes.Equal(a.stderr, b.stderr):
		return "standard error output: " + firstDifference(a.stderr, b.stderr)
	}
	return ""
}

// firstDifference names the first line at which two texts differ.
func firstDifference(a, b []byte) string {
	la, lb := bytes.Split(a, []byte("\n")), bytes.Split(b, []byte("\n"))
	for i := 0; i < len(la) || i < len(lb); i++ {
		var x, y []byte
		if i < len(la) {
			x = la[i]
		}
		if i < len(lb) {
			y = lb[i]
		}
		if !bytes.Equal(x, y) {
			return fmt.Sprintf("line %d is %q, and %q with the front end in Varemara (%d and %d lines)", i+1, x, y, len(la), len(lb))
		}
	}
	return "the same lines"
}

// buildDump builds the program tools/internal/dump with the compiler and
// returns its path: "varemara dev tool dump" writes it, and "built" or
// "cached". The test is skipped where no program of Varemara runs: the front
// end in Varemara cannot be asked there.
func buildDump(t *testing.T, compiler string, env []string) string {
	t.Helper()
	testutil.NeedRuntime(t)
	out, err := run(env, repoRoot, compiler, "dev", "tool", "dump")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(out.stdout)), "\n")
	if out.exit != 0 || len(lines) != 2 || lines[1] != "built" && lines[1] != "cached" {
		t.Fatalf("varemara dev tool dump: exit code %d, stdout %q, stderr:\n%s", out.exit, out.stdout, out.stderr)
	}
	return lines[0]
}

// forEach calls check for every file, a few at a time, and reports each file
// that check names a difference of, in the order of the files.
func forEach(t *testing.T, files []string, check func(file string) string) {
	t.Helper()
	found := make([]string, len(files))
	var wg sync.WaitGroup
	slots := make(chan struct{}, max(2, min(runtime.NumCPU(), 8)))
	for i, file := range files {
		wg.Add(1)
		slots <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-slots }()
			found[i] = check(file)
		}()
	}
	wg.Wait()
	for i, why := range found {
		if why != "" {
			t.Errorf("%s: %s", files[i], why)
		}
	}
}

// TestTokens: for every file of the repository, "varemara dev tokens" and "dump
// tokens" of the front end in Varemara give the same bytes on the standard
// output and on the standard error output (the diagnostics), and the same exit
// code (step 42.1).
func TestTokens(t *testing.T) {
	testutil.NeedRuntime(t)
	compiler := testutil.BuildCompiler(t)
	env := testutil.CompilerEnv(compiler)
	dump := buildDump(t, compiler, env)
	files := sourceFiles(t, repoRoot)
	if len(files) < 1000 {
		t.Fatalf("%d source files under %v, want more than a thousand", len(files), roots)
	}
	t.Logf("%d source files under %v", len(files), roots)
	forEach(t, files, func(file string) string {
		want, err := run(env, repoRoot, compiler, "dev", "tokens", file)
		if err != nil {
			return err.Error()
		}
		got, err := run(env, repoRoot, dump, "tokens", file)
		if err != nil {
			return err.Error()
		}
		return differ(want, got)
	})
}

// TestTokensDiffer checks the comparison itself: two outcomes that differ in
// the exit code, the standard output or the standard error output are told
// apart, and two that are the same are not.
func TestTokensDiffer(t *testing.T) {
	base := outcome{[]byte("1:1\tIDENT\t\"a\"\n"), []byte("f:1:1: x\n"), 1}
	tests := []struct {
		name string
		with func(o outcome) outcome
		want string
	}{
		{"the same", func(o outcome) outcome { return o }, ""},
		{"another exit code", func(o outcome) outcome { o.exit = 2; return o }, "exit code 1, and 2"},
		{"another standard output", func(o outcome) outcome { o.stdout = []byte("1:1\tIDENT\t\"b\"\n"); return o }, "standard output: line 1"},
		{"another standard error output", func(o outcome) outcome { o.stderr = []byte("f:1:2: x\n"); return o }, "standard error output: line 1"},
		{"a line less", func(o outcome) outcome { o.stdout = nil; return o }, "standard output: line 1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := differ(base, tt.with(base)); !strings.HasPrefix(got, tt.want) || (tt.want == "") != (got == "") {
				t.Errorf("differ = %q, want one that starts with %q", got, tt.want)
			}
		})
	}
}

// malformed are sources that the files of the repository do not have, since
// they all compile: every mistake that the lexer reports, and the characters
// that it takes care of. The table is that of TestMalformed of internal/lexer
// and of std/vare/scanner, with what stands behind the mistakes.
var malformed = []string{
	"a @ b", "a $\n", "a\x00b", "a \xff b", "\xfc\x8c", "\xff\x00", "a \uFEFF b", "“x”",
	"\"abc\nx", "\"abc", "`abc\nx", "'a\n", "''", "'ab'", "x /* abc", `"\q"`, `"\`, `"\x1"`, `'\400'`,
	`'\uD800'`, `'\U00110000'`, `"\'"`, `'\"'`, "0x", "0b", "0o", "0b12", "0o18", "089", "089.5", "0b1.0",
	"0o1.0", "1e", "1e+", "1p3", "0x1.8", "0b1e2", "1_", "1__0", "1_.5", "0x_1", "0b102i", "0o89i", "0189i",
	"0xi", "1_i", "0b1.0i", "0x1.8i", "\"\\x\xff\"", "0x.p", "0b\"", "1e'", "@ \"a\n 0x '",
	"a\r\nb /* c\r\n */ d // e\r\n", "`a\r\nb\r\n`", "x /* a */ /* b\n", "//vare:export f\nfunc", "\uFEFFx", "\uFEFF\uFEFFx",
	"a-->b", "a<-b", "1ii", "0x1p-2i", "...", "..", ".5", "a &^= b &^ c", "\xef\xbb", "\xe2\x82", "x\xe2\x82\xac y",
}

// mutations are what is put into a copy of a file to make it malformed.
var mutations = []string{
	"\"", "'", "`", "\\", "/", "*", "/*", "//", "\x00", "\xff", "\xef\xbb\xbf", "“", "”", "0x", "1e", "_", ".", "\n",
	"\r", "\r\n", "@", "#", "$", "\xc3", "é", "\u2028", "-", ">", "<",
}

// TestTokensMalformed: the two front ends also agree on what the files of the
// repository do not show: the sources of malformed, and copies of the files of
// testdata/lexer and of std/vare/scanner with something put into them at a
// place that a generator of fixed seed picks.
func TestTokensMalformed(t *testing.T) {
	testutil.NeedRuntime(t)
	compiler := testutil.BuildCompiler(t)
	env := testutil.CompilerEnv(compiler)
	dump := buildDump(t, compiler, env)

	var sources []string
	sources = append(sources, malformed...)
	var seeds []string
	for _, dir := range []string{"testdata/lexer", "std/vare/scanner"} {
		list, err := filepath.Glob(filepath.Join(repoRoot, dir, "*.vare"))
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range list {
			if strings.HasSuffix(name, "_test.vare") {
				continue
			}
			data, err := os.ReadFile(name)
			if err != nil {
				t.Fatal(err)
			}
			seeds = append(seeds, string(data))
		}
	}
	if len(seeds) < 8 {
		t.Fatalf("%d files to mutate, want at least 8", len(seeds))
	}
	// A linear congruential generator: the same sources on every run.
	state := uint64(42)
	next := func(n int) int {
		state = state*6364136223846793005 + 1442695040888963407
		return int(state>>33) % n
	}
	for _, seed := range seeds {
		for range 40 {
			at, mutation := next(len(seed)+1), mutations[next(len(mutations))]
			text := seed[:at] + mutation + seed[at:]
			if next(4) == 0 {
				// A second mistake, and some text cut off at the end.
				at = next(len(text) + 1)
				text = text[:at] + mutations[next(len(mutations))] + text[at:]
				text = text[:len(text)-next(1+len(text)/8)]
			}
			sources = append(sources, text)
		}
	}

	dir := t.TempDir()
	files := make([]string, len(sources))
	for i, text := range sources {
		files[i] = filepath.Join(dir, fmt.Sprintf("m%04d.vare", i))
		if err := os.WriteFile(files[i], []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	invalid := 0
	for _, text := range sources {
		if !utf8.ValidString(text) {
			invalid++
		}
	}
	t.Logf("%d malformed sources, %d of them not UTF-8", len(files), invalid)
	forEach(t, files, func(file string) string {
		want, err := run(env, dir, compiler, "dev", "tokens", file)
		if err != nil {
			return err.Error()
		}
		got, err := run(env, dir, dump, "tokens", file)
		if err != nil {
			return err.Error()
		}
		if want.exit == exitError {
			// A file that is not UTF-8 is never read: each program says so in
			// its own words (the compiler with the route of its error), and
			// ends with the same exit code.
			if got.exit != exitError || len(want.stdout) != 0 || len(got.stdout) != 0 {
				return fmt.Sprintf("a file that cannot be read: exit code %d, and %d with the front end in Varemara; output %q and %q", want.exit, got.exit, want.stdout, got.stdout)
			}
			return ""
		}
		return differ(want, got)
	})
}
