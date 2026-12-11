package main

import (
	"io"
	"os"
	"path/filepath"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/build"
)

// cmdTest runs "varemara test [flags] [dir]" (SPEC §15): it builds the
// program that tests the package in dir, the current directory when
// left out, into a temporary file, runs it, and returns its exit code: 0
// when every test passed, 1 when one failed, 2 after a panic. The
// program is the package with its files that end in _test.vare and a
// function main that the compiler writes.
//
// The flags are those of a build, and four for the program: -run text
// runs only the tests that have the text in their name, -v reports
// every test, not only the ones that fail, -no-leak-check runs the
// tests without looking for memory that they leak, and -no-ledger does
// not ask whether every tag of the package has a test.
func cmdTest(args []string, stdout, stderr io.Writer) (int, error) {
	opts, fs, err := buildFlags("test", args)
	if err != nil {
		return exitError, err
	}
	if fs.NArg() > 1 {
		return exitError, errors.New(tagBuildUsage, "usage: varemara test [flags] [-run text] [-v] [-no-leak-check] [-no-ledger] [dir]", "command", "test")
	}
	if opts.NoFate {
		return exitError, errors.New(tagNoFateInTest, "varemara test does not take -no-fate: a tree of such a program never gets a leaf, and the tests of its routes would all fail (SPEC §10.4)", "command", "test")
	}
	opts.Dir = fs.Arg(0)
	opts.Test = true

	var programArgs []string
	for _, name := range []string{"v", "no-leak-check", "no-ledger"} {
		if fs.Lookup(name).Value.String() == "true" {
			programArgs = append(programArgs, "-"+name)
		}
	}
	if only := fs.Lookup("run").Value.String(); only != "" {
		programArgs = append(programArgs, "-run", only)
	}

	work, err := os.MkdirTemp("", "varemara-test-")
	if err != nil {
		return exitError, errors.NewErr(build.TagWorkDirFailed, err)
	}
	defer func() { _ = os.RemoveAll(work) }()
	opts.Output = filepath.Join(work, "tests")
	if code, err := runBuild(opts, stderr); err != nil || code != exitOK {
		return code, err
	}
	return runProgram(opts.Output, programArgs, stdout, stderr)
}
