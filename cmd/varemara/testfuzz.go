package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/build"
)

// "varemara test -fuzz regexp" (SPEC §25.4, step 42.11): the compiler builds the
// program of the tests with the counters of statements, finds the one fuzz
// function that the expression names, runs the tests once as they are (the
// inputs of f.Add and the files under testdata/fuzz are inputs of them), and
// then starts tools/fuzz, which starts the program again as a worker of that
// function and sends it new inputs for -fuzztime. The tool has a row in the table
// that no user can call.

// fuzzArgs is what the flags of "test" say about fuzzing.
type fuzzArgs struct {
	pattern string // -fuzz
	span    string // -fuzztime: a time, or a number of runs and an x
	seed    string // -fuzzseed; the time when left out
}

// testFuzz builds the program of the tests of the package in opts.Dir with the
// counters, and fuzzes the function that the pattern names. programArgs are the
// arguments of the tests that run first. It returns the exit code of the tests
// when one of them fails, and the one of the tool otherwise.
func testFuzz(opts build.Options, f fuzzArgs, programArgs []string, stdout, stderr io.Writer) (int, error) {
	re, err := regexp.Compile(f.pattern)
	if err != nil {
		return exitError, errors.NewErr(tagBuildUsage, err).SetMetadata("command", "test", "fuzz", f.pattern)
	}
	if err := checkFuzzTime(f.span); err != nil {
		return exitError, err
	}
	seed := f.seed
	if seed == "" {
		seed = strconv.FormatInt(time.Now().UnixNano(), 10)
	} else if _, err := strconv.ParseUint(seed, 10, 64); err != nil {
		return exitError, errors.New(tagBuildUsage, "-fuzzseed is a number from 0", "command", "test", "fuzzseed", seed)
	}
	// Until the tool runs, which sees to the signals itself, a signal that
	// ends the compiler removes the directory too.
	watch := watchSignals()
	defer watch.stop()
	work, err := watch.tempDir("varemara-fuzz-")
	if err != nil {
		return exitError, errors.NewErr(build.TagWorkDirFailed, err)
	}
	defer func() { _ = os.RemoveAll(work) }()
	if work, err = filepath.Abs(work); err != nil {
		return exitError, errors.NewErr(build.TagWorkDirFailed, err)
	}
	dir, err := filepath.Abs(opts.Dir)
	if err != nil {
		return exitError, errors.NewErr(build.TagWorkDirFailed, err)
	}
	opts.Counters = true
	opts.Output = filepath.Join(work, "tests")
	opts.TempDir = work
	if _, code, err := runBuild(opts, false, stderr); err != nil || code != exitOK {
		return code, err
	}
	env := testEnv()

	// The names of the fuzz functions of the package.
	var list bytes.Buffer
	if code, err := runProgram(opts.Output, dir, []string{"-fuzz-list"}, env, &list, stderr); err != nil || code != exitOK {
		if err == nil {
			err = errors.New(tagBuildUsage, "the program of the tests did not list its fuzz functions", "command", "test", "code", code)
		}
		return exitError, err
	}
	pkg, names := parseFuzzList(list.String())
	var found []string
	for _, name := range names {
		if re.MatchString(name) {
			found = append(found, name)
		}
	}
	switch len(found) {
	case 0:
		return exitError, errors.New(tagNoFuzzFunction, "no fuzz function of the package matches -fuzz", "command", "test", "fuzz", f.pattern)
	case 1:
	default:
		return exitError, errors.New(tagManyFuzzFunctions, "-fuzz matches more than one fuzz function: "+strings.Join(found, ", "), "command", "test", "fuzz", f.pattern)
	}

	// The tests, as they are: a failure there is shown as it is, and nothing is fuzzed.
	var report bytes.Buffer
	code, err := runProgram(opts.Output, dir, programArgs, env, &report, stderr)
	if err != nil {
		return exitError, err
	}
	if code != exitOK {
		if _, werr := report.WriteTo(stdout); werr != nil {
			return exitError, errors.NewErr(tagOutputWriteFailed, werr)
		}
		return code, nil
	}

	host, err := toolHost()
	if err != nil {
		return exitError, err
	}
	row, _ := lookupTool(tools, "fuzz")
	args := []string{"-program", opts.Output, "-func", found[0], "-dir", dir, "-fuzztime", f.span, "-fuzzseed", seed, "-pkg", pkg}
	// The tool starts the workers: a signal that the compiler gets ends them all, and the
	// deferred removal of the work directory above runs.
	return cmdToolWith(host, row, args, stdout, stderr, func(path, dir string, args, env []string, stdout, stderr io.Writer) (int, error) {
		watch.stop()
		return runProgramGroup(path, dir, args, env, stdout, stderr)
	})
}

// parseFuzzList reads what the program of the tests writes for -fuzz-list: the
// line "package <import path>" and the name of each fuzz function.
func parseFuzzList(text string) (pkg string, names []string) {
	for _, line := range strings.Split(strings.TrimSpace(text), "\n") {
		if path, ok := strings.CutPrefix(line, "package "); ok && pkg == "" {
			pkg = path
		} else if line != "" {
			names = append(names, line)
		}
	}
	return pkg, names
}

// checkFuzzTime accepts a time above 0, 10s, or a number of runs above 0 and an
// x, 1000x.
func checkFuzzTime(span string) error {
	if n, ok := strings.CutSuffix(span, "x"); ok {
		if count, err := strconv.Atoi(n); err != nil || count < 1 {
			return errors.New(tagBuildUsage, "-fuzztime is a time, 10s, or a number of runs above 0, 1000x", "command", "test", "fuzztime", span)
		}
		return nil
	}
	if d, err := time.ParseDuration(span); err != nil || d <= 0 {
		return errors.New(tagBuildUsage, "-fuzztime is a time, 10s, or a number of runs above 0, 1000x", "command", "test", "fuzztime", span)
	}
	return nil
}

const (
	tagNoFuzzFunction    = "NoFuzzFunction"
	tagManyFuzzFunctions = "ManyFuzzFunctions"
)
