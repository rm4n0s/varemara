package main

import (
	"bytes"
	"context"
	"flag"
	"io"
	"os"
	"os/exec"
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
// The flags are those of a build, and those for the program: -run text
// runs only the tests that have the text in their name, -skip names leaves
// out the tests with the names of the list, -v reports every test, not only the ones that fail, -mem-history N keeps the last N
// releases of each test and explains a free of an address that is no block
// (memHistoryArgs, SPEC §27.1), -no-leak-check runs the tests without
// looking for memory that they leak, and -no-ledger does not ask whether
// every tag of the package has a test. When the directory
// of a package has a file cant.lock, the command compares it with the
// program once every test has passed (testPackage); not with -run or -skip, and
// -no-lock turns it off (SPEC §15). -bench regexp runs
// the benchmarks that match after the tests, each for the time or the
// number of times of -benchtime (testbench.go). -cpuprofile file writes the
// CPU profile of the tests and the benchmarks to the file, in the format of the
// tool pprof, which "varemara prof" reads (SPEC §25.6); it is for one package.
// -memprofile file writes the memory that the tests left behind, with the routes
// that allocated it, in the same format; it is for one package too. -cover
// (and -covermode, -coverpkg, -coverprofile file) builds the program with the
// counters of statements of the package under test, and prints the share of
// them that ran before the last line of the report; -coverprofile writes the
// profile to the file, and is for one package (SPEC §22.3, cover.go).
func cmdTest(ctx context.Context, args []string, stdout, stderr io.Writer) (int, error) {
	opts, fs, err := buildFlags("test", args)
	if err != nil {
		return exitError, err
	}
	opts.Context = ctx
	if fs.NArg() > 1 {
		return exitError, errors.New(tagBuildUsage, "usage: varemara test [flags] [-run text] [-skip names] [-v] [-mem-history N] [-no-leak-check] [-no-ledger] [-no-lock] [-bench regexp] [-benchtime 1s|100x] [-cpuprofile file] [-memprofile file] [-cover] [-covermode statement] [-coverpkg paths] [-coverprofile file] [dir | dir/...]", "command", "test")
	}
	if opts.NoFate {
		return exitError, errors.New(tagNoFateInTest, "varemara test does not take -no-fate: a tree of such a program never gets a leaf, and the tests of its routes would all fail (SPEC §10.4)", "command", "test")
	}
	opts.Test = true
	if err := sayBackend(fs, opts, stderr); err != nil {
		return exitError, err
	}

	if opts.Target == build.TargetPage {
		return exitError, errors.New(tagNoTestsInPage, "a page hands no arguments to a program, and the program of the tests needs some: test it with -target "+build.TargetWasi, "command", "test", "target", opts.Target)
	}
	if opts.Runner, err = opts.FindRunner(fs.Lookup("exec").Value.String(), exec.LookPath); err != nil {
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
	skip := fs.Lookup("skip").Value.String()
	if skip != "" {
		programArgs = append(programArgs, "-skip", skip)
	}
	bench, err := benchArgs(fs)
	if err != nil {
		return exitError, err
	}
	programArgs = append(programArgs, bench...)
	history, err := memHistoryArgs(fs)
	if err != nil {
		return exitError, err
	}
	programArgs = append(programArgs, history...)
	profile, err := profileArgs(fs)
	if err != nil {
		return exitError, err
	}
	profiles, err := placeProfiles(profile)
	defer func() {
		for _, p := range profiles {
			p.Discard()
		}
	}()
	if err != nil {
		return exitError, err
	}
	programArgs = append(programArgs, profile...)
	// The program that keeps a history carries the source position of each
	// memory operation (SPEC §27.2); the one of a test without it does not.
	opts.MemSites = memSites(history)
	evidence, err := evidenceArgs(fs, &opts)
	if err != nil {
		return exitError, err
	}
	if evidence != "" && skip != "" {
		return exitError, errors.New(tagBuildUsage, "-evidence says which tests -run chose, and has no place for those that -skip leaves out", "command", "test")
	}

	if err := checkAlone(fs, &opts); err != nil {
		return exitError, err
	}

	coverProfile := fs.Lookup("coverprofile").Value.String()

	// What is compared is the whole package, and a run of a part of its
	// tests has not shown that the rest passes.
	lock := fs.Lookup("no-lock").Value.String() != "true" && fs.Lookup("run").Value.String() == "" && skip == ""

	dir := fs.Arg(0)
	if dir == "" {
		// No argument is the package of the current directory, as in a build.
		dir = "."
	}
	if pattern := fs.Lookup("fuzz").Value.String(); pattern != "" {
		// One package: a fuzz function is found in the package of a directory.
		if strings.HasSuffix(filepath.ToSlash(dir), "...") {
			return exitError, errors.New(tagBuildUsage, "-fuzz is for one package: name a directory, not dir/...", "command", "test")
		}
		if opts.Runner.Command != nil {
			return exitError, errors.New(tagBuildUsage, "-fuzz starts the program many times and keeps it running: it is for the machine itself, without -exec", "command", "test")
		}
		if evidence != "" {
			return exitError, errors.New(tagBuildUsage, "-evidence is for the tests: a fuzz function is not one", "command", "test")
		}
		if coverProfile != "" {
			return exitError, errors.New(tagBuildUsage, "-coverprofile is for the tests: a fuzz function is not one", "command", "test")
		}
		opts.Dir = dir
		fz := fuzzArgs{pattern: pattern, span: fs.Lookup("fuzztime").Value.String(), seed: fs.Lookup("fuzzseed").Value.String()}
		code, err := testFuzz(opts, fz, programArgs, stdout, stderr)
		if err != nil {
			return code, err
		}
		return code, commitProfiles(profiles)
	}
	if root, ok := strings.CutSuffix(filepath.ToSlash(dir), "..."); ok && (root == "" || strings.HasSuffix(root, "/")) {
		if len(profile) > 0 {
			return exitError, errors.New(tagBuildUsage, profile[0]+" is for one package: the packages of a tree are tested at the same time, and each would write the file", "command", "test")
		}
		if coverProfile != "" {
			return exitError, errors.New(tagBuildUsage, "-coverprofile is for one package: the packages of a tree are tested at the same time, and each would write the file", "command", "test")
		}
		// Benchmarks are measured one package after the other, and what
		// they print is what the call is for.
		atOnce := runtime.NumCPU()
		if opts.Loader.Bench {
			atOnce = 1
		}
		verbose := fs.Lookup("v").Value.String() == "true" || opts.Loader.Bench
		return testPackages(filepath.Clean(filepath.FromSlash(root)), opts, programArgs, atOnce, verbose, lock, evidence, stdout, stderr)
	}
	opts.Dir = dir
	code, err := testPackage(opts, programArgs, lock, evidence, coverProfile, stdout, stderr)
	if err != nil {
		return code, err
	}
	return code, commitProfiles(profiles)
}

// testEnv returns the environment for the programs of tests: the one of the
// compiler with the variables VAREMARA and VAREMARA_STD (SPEC §25,
// build.ToolHost.Env). It is nil, the environment as it is, when the library
// cannot be written into the cache: a test that needs it then says so.
func testEnv() []string {
	host, err := toolHost()
	if err != nil {
		return nil
	}
	stdDir, err := host.Std()
	if err != nil {
		return nil
	}
	return host.Env(stdDir)
}

// testRunner returns the runner for the tests of the package in dir: a module of
// WebAssembly gets the directory of the module of the package, whose files a test may
// name with "..", that of the library, which the environment env names, and those of
// build.HostDirs.
func testRunner(r build.Runner, dir string, env []string) build.Runner {
	dirs := append(build.HostDirs(), moduleRoot(dir))
	for _, entry := range env {
		if dir, ok := strings.CutPrefix(entry, build.EnvStd+"="); ok {
			dirs = append(dirs, dir)
		}
	}
	return r.Opens(dirs...)
}

// moduleRoot returns the directory of the module that the package in dir is in, as an
// absolute path: the nearest one from dir up with a vare.mod, or else dir itself.
func moduleRoot(dir string) string {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return ""
	}
	for root := abs; ; root = filepath.Dir(root) {
		if _, err := os.Stat(filepath.Join(root, build.ModFile)); err == nil {
			return root
		}
		if filepath.Dir(root) == root {
			return abs
		}
	}
}

// testPackage builds the program that tests the package in opts.Dir and
// runs it with the arguments given and the environment of testEnv, in that
// directory, so that a test finds the files that stand beside it (SPEC §15). With lock, and when the
// directory has a cant.lock, the file is compared with the program when the
// program has passed every test: a difference is written as "varemara cant
// -check" writes it, and the line "ok" of the report, which was written for
// a package that passes, becomes "FAIL" and "FAIL" with the import path, with
// the exit code 1. The report of a package that has the file is written when
// the program ends. With evidence, the path of a file, the program writes the
// stream of the evidence of its tests into the file (SPEC §28.3,
// testevidence.go). With opts.Counters the program writes the profile of its
// counters into the file coverProfile, or into one of its own when that is
// "", and the line of its share of the statements stands before the last
// line of the report (SPEC §22.3, cover.go).
func testPackage(opts build.Options, programArgs []string, lock bool, evidence, coverProfile string, stdout, stderr io.Writer) (int, error) {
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
	opts.Output = filepath.Join(work, build.ProgramOutput("tests", opts.Target))
	if _, code, err := runBuild(opts, false, stderr); err != nil || code != exitOK {
		return code, err
	}
	// Every program of tests is told where the compiler and the library are
	// (SPEC §25), for the tests that read packages while they run.
	env := testEnv()
	opts.Runner = testRunner(opts.Runner, opts.Dir, env)
	if !opts.Counters {
		return testReport(opts, programArgs, env, lock, evidence, stdout, stderr)
	}
	if coverProfile == "" {
		coverProfile = filepath.Join(work, "cover.out")
	}
	profile, err := newCoverOutput(coverProfile)
	if err != nil {
		return exitError, err
	}
	defer profile.discard()
	env = coverEnv(env, profile.file())
	var report bytes.Buffer
	code, err := testReport(opts, programArgs, env, lock, evidence, &report, stderr)
	text := report.String()
	if err == nil {
		// A program that a signal ended wrote no profile.
		if files := profile.files(); len(files) > 0 {
			line, lerr := coverLine(files)
			if lerr != nil {
				return exitError, lerr
			}
			text = withCoverLine(text, line)
		}
		if err := profile.commit(); err != nil {
			return exitError, err
		}
	}
	if _, werr := io.WriteString(stdout, text); werr != nil {
		return exitError, errors.NewErr(tagOutputWriteFailed, werr)
	}
	return code, err
}

// testReport runs the program of the tests that testPackage built, and writes
// its report to stdout, with what the comparison with cant.lock changes.
func testReport(opts build.Options, programArgs, env []string, lock bool, evidence string, stdout, stderr io.Writer) (int, error) {
	run := func(out io.Writer) (int, error) {
		if opts.TestsAlone() {
			start := func(args []string, out io.Writer) (int, error) {
				return runTests(contextOf(opts), opts.Runner, opts.Output, opts.Dir, args, env, "", out, stderr)
			}
			return runAlone(start, programArgs, out)
		}
		return runTests(contextOf(opts), opts.Runner, opts.Output, opts.Dir, programArgs, env, evidence, out, stderr)
	}
	if !lock || !hasCantLock(opts.Dir) {
		return run(stdout)
	}
	var report bytes.Buffer
	code, err := run(&report)
	if err == nil && code == exitOK {
		var diff bytes.Buffer
		if code, err = cantCheck(opts.Dir, &diff, stderr); err == nil && code != exitOK {
			passed, path := splitPassed(report.String())
			if path == "" {
				path = opts.Dir
			}
			report.Reset()
			report.WriteString(passed)
			report.Write(diff.Bytes())
			report.WriteString("FAIL\nFAIL\t" + path + "\n")
		}
	}
	if _, werr := report.WriteTo(stdout); werr != nil {
		return exitError, errors.NewErr(tagOutputWriteFailed, werr)
	}
	if err != nil {
		return exitError, err
	}
	return code, nil
}

// hasCantLock reports whether the directory has a file cant.lock, or
// something that is called so and cannot be looked at (which cantCheck
// then fails to read).
func hasCantLock(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, cantLockFile))
	return !os.IsNotExist(err)
}

// splitPassed takes the end that a report of tests that passed has, the
// lines "PASS" and "ok" with the import path, off the report, and returns
// what stands before them and the path. A report that does not end so is
// returned as it is, with no path.
func splitPassed(report string) (before, path string) {
	at := strings.LastIndex(report, "PASS\nok  \t")
	if at < 0 || strings.Count(report[at:], "\n") != 2 || !strings.HasSuffix(report, "\n") {
		return report, ""
	}
	return report[:at], strings.TrimSuffix(report[at+len("PASS\nok  \t"):], "\n")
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
// It fails with the tag NoPackages when there is no package, with the
// error of the first package that the compiler itself could not build, and with
// build.TagStopped when a package did not pass and a signal has come: the
// programs that ran have ended by it.
//
// With evidence, a directory, the stream of each package goes into a file
// of its own there (evidenceFile).
func testPackages(root string, opts build.Options, programArgs []string, atOnce int, verbose, lock bool, evidence string, stdout, stderr io.Writer) (int, error) {
	list, err := build.ListPackages(root)
	if err != nil {
		return exitError, err
	}
	if len(list) == 0 {
		return exitError, errors.New(tagNoPackages, "no packages in the directory or below it", "dir", root)
	}

	if evidence != "" {
		if err := os.MkdirAll(evidence, 0o755); err != nil {
			return exitError, errors.NewErr(tagEvidenceDir, err).SetMetadata("dir", evidence)
		}
	}
	if opts.ChooseBackend() == build.BackendC {
		budget := opts.CWorkers()
		atOnce = min(atOnce, budget, len(list))
		opts.Jobs = budget / atOnce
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
		file := ""
		if evidence != "" {
			file = evidenceFile(evidence, list[i].Path)
		}
		work := errors.Async(func() error {
			code, err := testPackage(o, programArgs, lock, file, "", &r.stdout, &r.stderr)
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
			// The last line, "ok" and the path, and the share of the
			// statements before it with -cover.
			from := strings.LastIndexByte(strings.TrimSuffix(out, "\n"), '\n') + 1
			if opts.Counters {
				if at := strings.LastIndexByte(strings.TrimSuffix(out[:from], "\n"), '\n') + 1; strings.HasPrefix(out[at:], "coverage: ") {
					from = at
				}
			}
			out = out[from:]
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
	if code != exitOK {
		if cause := caught(contextOf(opts)); cause != nil {
			return exitError, errors.NewErrf(build.TagStopped, "the tests were stopped: %w", cause)
		}
	}
	return code, nil
}

const tagNoPackages = "NoPackages"

// tagMemProfileUnguarded is the tag of the call of -memprofile with -no-leak-check.
const tagMemProfileUnguarded = "MemProfileUnguarded"

// tagProfilePath is the failure to make the path of a profile absolute: the
// directory of the process, which a relative path starts from, cannot be read.
const tagProfilePath = "ProfilePath"

// profileArgs returns the arguments that make the program of the tests write its
// profiles: "-cpuprofile" and "-memprofile", each with the path of its file,
// which is made absolute here since the program runs in the directory of the
// package.
func profileArgs(fs *flag.FlagSet) ([]string, error) {
	var args []string
	for _, name := range []string{"cpuprofile", "memprofile"} {
		path := fs.Lookup(name).Value.String()
		if path == "" {
			continue
		}
		if name == "memprofile" && fs.Lookup("no-leak-check").Value.String() == "true" {
			return nil, errors.New(tagMemProfileUnguarded, "-memprofile writes what the tests left, which the leak check of each test finds, and -no-leak-check runs the tests without it", "command", "test", "memprofile", path)
		}
		abs, err := filepath.Abs(path)
		if err != nil {
			return nil, errors.NewErr(tagProfilePath, err).SetMetadata("command", "test", "flag", "-"+name, "file", path)
		}
		args = append(args, "-"+name, abs)
	}
	return args, nil
}
