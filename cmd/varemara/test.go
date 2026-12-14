package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/build"
)

// cmdTest runs "varemara test [flags] [dir]" (SPEC §15): it builds the
// program that tests the package in dir, the current directory when
// left out, into a temporary file, runs it, and returns its exit code: 0
// when every test passed, 1 when one failed, 2 after a panic. The
// program is the package with its files that end in _test.vare, its outer
// test package when it has one, and a function main that the compiler
// writes. A dir that ends in "..." stands
// for every package below the directory before it (testPackages).
//
// The flags are those of a build, and four for the program: -run text
// runs only the tests that have the text in their name, -v reports
// every test, not only the ones that fail, -no-leak-check runs the
// tests without looking for memory that they leak, and -no-ledger does
// not ask whether every tag of the package has a test. -bench regexp runs
// the benchmarks that match after the tests, each for the time or the
// number of times of -benchtime (testbench.go).
func cmdTest(args []string, stdout, stderr io.Writer) (int, error) {
	opts, fs, err := buildFlags("test", args)
	if err != nil {
		return exitError, err
	}
	if fs.NArg() > 1 {
		return exitError, errors.New(tagBuildUsage, "usage: varemara test [flags] [-run text] [-v] [-no-leak-check] [-no-ledger] [-bench regexp] [-benchtime 1s|100x] [dir | dir/...]", "command", "test")
	}
	if opts.NoFate {
		return exitError, errors.New(tagNoFateInTest, "varemara test does not take -no-fate: a tree of such a program never gets a leaf, and the tests of its routes would all fail (SPEC §10.4)", "command", "test")
	}
	opts.Test = true
	if err := sayBackend(fs, opts, stderr); err != nil {
		return exitError, err
	}

	var programArgs []string
	for _, name := range []string{"v", "no-leak-check", "no-ledger"} {
		if fs.Lookup(name).Value.String() == "true" {
			programArgs = append(programArgs, "-"+name)
		}
	}
	if only := fs.Lookup("run").Value.String(); only != "" {
		programArgs = append(programArgs, "-run", only)
	}
	bench, err := benchArgs(fs)
	if err != nil {
		return exitError, err
	}
	programArgs = append(programArgs, bench...)

	dir := fs.Arg(0)
	if root, ok := strings.CutSuffix(filepath.ToSlash(dir), "..."); ok && (root == "" || strings.HasSuffix(root, "/")) {
		// Benchmarks are measured one package after the other, and what
		// they print is what the call is for.
		atOnce := runtime.NumCPU()
		if opts.Loader.Bench {
			atOnce = 1
		}
		verbose := fs.Lookup("v").Value.String() == "true" || opts.Loader.Bench
		return testPackages(filepath.Clean(filepath.FromSlash(root)), opts, programArgs, atOnce, verbose, stdout, stderr)
	}
	opts.Dir = dir
	return testPackage(opts, programArgs, stdout, stderr)
}

// testPackage builds the program that tests the package in opts.Dir and
// runs it with the arguments given, in that directory, so that a test finds
// the files that stand beside it (SPEC §15).
func testPackage(opts build.Options, programArgs []string, stdout, stderr io.Writer) (int, error) {
	if opts.Timings != nil {
		// Several packages are built at the same time, each with times of
		// its own.
		opts.Timings = build.NewTimings()
	}
	work, err := os.MkdirTemp("", "varemara-test-")
	if err != nil {
		return exitError, errors.NewErr(build.TagWorkDirFailed, err)
	}
	defer func() { _ = os.RemoveAll(work) }()
	// The program is started from another directory, and TMPDIR may be a
	// relative path.
	if work, err = filepath.Abs(work); err != nil {
		return exitError, errors.NewErr(build.TagWorkDirFailed, err)
	}
	opts.Output = filepath.Join(work, "tests")
	if code, err := runBuild(opts, stderr); err != nil || code != exitOK {
		return code, err
	}
	return runProgram(opts.Output, opts.Dir, programArgs, stdout, stderr)
}

// A packageRun is the test of one package of several.
type packageRun struct {
	stdout, stderr bytes.Buffer
	code           int
	err            error
	done           chan struct{} // closed when the rest is ready
}

// testPackages tests every package in root and below it, atOnce at a time,
// and reports them in the order of their directories, as the go command
// does: a package that passes is its line "ok", and with verbose everything
// that it printed; one that fails is everything that it printed, and a
// package that cannot be built is a line "FAIL" after its diagnostics; one
// without tests is not built, and has a line "?". The exit code is 0 when
// every package passed and 1 otherwise.
//
// It fails with the tag NoPackages when there is no package, and with the
// error of the first package that the compiler itself could not build.
func testPackages(root string, opts build.Options, programArgs []string, atOnce int, verbose bool, stdout, stderr io.Writer) (int, error) {
	list, err := build.ListPackages(root)
	if err != nil {
		return exitError, err
	}
	if len(list) == 0 {
		return exitError, errors.New(tagNoPackages, "no packages in the directory or below it", "dir", root)
	}

	runs := make([]packageRun, len(list))
	slots := make(chan struct{}, atOnce)
	var stopped atomic.Bool
	var wg sync.WaitGroup
	for i := range list {
		r := &runs[i]
		r.done = make(chan struct{})
		if !list[i].HasTests {
			close(r.done)
			continue
		}
		o := opts
		o.Dir = list[i].Dir
		work := errors.Async(func() error {
			code, err := testPackage(o, programArgs, &r.stdout, &r.stderr)
			r.code = code
			return err
		})
		wg.Go(func() {
			defer close(r.done)
			slots <- struct{}{}
			defer func() { <-slots }()
			if !stopped.Load() {
				r.err = work()
			}
		})
	}
	// Nothing of a test stays behind, also when the report ends early.
	defer wg.Wait()
	defer stopped.Store(true)

	code := exitOK
	for i := range runs {
		r := &runs[i]
		<-r.done
		if r.err != nil {
			return exitError, r.err
		}
		out := r.stdout.String()
		switch {
		case !list[i].HasTests:
			out = "?   \t" + list[i].Path + "\t[no test files]\n"
		case r.code == exitOK && !verbose:
			// The last line, "ok" and the path.
			out = out[strings.LastIndexByte(strings.TrimSuffix(out, "\n"), '\n')+1:]
			r.stderr.Reset()
		case r.code != exitOK:
			code = exitDiagnostics
			if !strings.HasSuffix(out, "FAIL\t"+list[i].Path+"\n") {
				// It was not built, or it ended in the middle of a test.
				out += "FAIL\t" + list[i].Path + "\n"
			}
		}
		if _, err := r.stderr.WriteTo(stderr); err != nil {
			return exitError, errors.NewErr(tagOutputWriteFailed, err)
		}
		if _, err := io.WriteString(stdout, out); err != nil {
			return exitError, errors.NewErr(tagOutputWriteFailed, err)
		}
	}
	return code, nil
}

const tagNoPackages = "NoPackages"
