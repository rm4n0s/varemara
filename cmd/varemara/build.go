package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/cpu"
	"github.com/rm4n0s/varemara/internal/obj"
)

// buildFlags parses the flags that build, run and test share (SPEC
// §16.1), and those that only the command given has, and returns the
// options and the arguments that are no flags.
func buildFlags(command string, args []string) (build.Options, *flag.FlagSet, error) {
	var opts build.Options
	fs := flag.NewFlagSet(command, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.StringVar(&opts.Target, "target", "", "")
	fs.StringVar(&opts.Backend, "backend", "", "")
	fs.StringVar(&opts.MinOS, "min-os", "", "")
	fs.BoolVar(&opts.Release, "release", false, "")
	fs.StringVar(&opts.CC, "cc", "", "")
	fs.BoolVar(&opts.Sanitize, "sanitize", false, "")
	fs.BoolVar(&opts.Threads, "sanitize-threads", false, "")
	fs.StringVar(&opts.Keep, "keep", "", "")
	fs.BoolVar(&opts.NoBoundsCheck, "no-bounds-check", false, "")
	fs.BoolVar(&opts.NoFate, "no-fate", false, "")
	fs.BoolVar(&opts.NoSIMD, "no-simd", false, "")
	fs.BoolVar(&opts.StrictC, "strict-c", false, "")
	fs.BoolVar(&opts.Checked, "checked", false, "")
	debug := fs.Bool("debug", false, "")
	noDebug := fs.Bool("no-debug", false, "")
	features := fs.String("cpu", "", "")
	noCache := fs.Bool("no-cache", false, "")
	cache := fs.String("cache", "", "")
	timings := fs.Bool("timings", false, "")
	// For the tests of the compiler: a native program over the C library
	// although it uses no C.
	layer := fs.String("layer", "", "")
	// The counters of statements (SPEC §22.3, cover.go).
	cover := fs.Bool("cover", false, "")
	coverMode := fs.String("covermode", "", "")
	coverPkg := fs.String("coverpkg", "", "")
	if command != "build" {
		fs.String("coverprofile", "", "")
	}
	base := ""
	switch command {
	case "build":
		fs.StringVar(&opts.Output, "o", "", "")
		fs.StringVar(&opts.Entry, "entry", "", "")
		fs.StringVar(&base, "base", "", "")
		fs.Bool("v", false, "")
	case "run":
		fs.Bool("v", false, "")
	case "test":
		// What the program of the tests is told (test.go).
		fs.String("run", "", "")
		fs.Bool("v", false, "")
		fs.Bool("no-leak-check", false, "")
		fs.String("mem-history", "", "")
		fs.Bool("no-ledger", false, "")
		fs.Bool("no-lock", false, "")
		fs.String("bench", "", "")
		fs.String("benchtime", "", "")
		fs.String("fuzz", "", "")
		fs.String("fuzztime", "10s", "")
		fs.String("fuzzseed", "", "")
		fs.String("cpuprofile", "", "")
		fs.String("memprofile", "", "")
		fs.String("evidence", "", "")
		fs.String("evidence-limit", "", "")
	}
	err := fs.Parse(args)
	if err != nil {
		return opts, nil, errors.NewErr(tagBuildUsage, err).SetMetadata("command", command)
	}
	if *features != "" {
		if opts.CPU, err = cpuFeatures(*features, build.Arch(opts.Target)); err != nil {
			return opts, nil, err
		}
	}
	if *coverMode != "" && !isCoverMode(*coverMode) {
		return opts, nil, errors.New(tagCoverMode, "-covermode takes "+strings.Join(coverModes, ", "), "command", command, "covermode", *coverMode)
	}
	// Each flag of the counters asks for them, as in Go.
	profile := fs.Lookup("coverprofile")
	opts.Counters = *cover || *coverMode != "" || *coverPkg != "" || profile != nil && profile.Value.String() != ""
	opts.CoverPkgs = coverPackages(*coverPkg)
	if *coverMode != "statement" {
		opts.CoverMode = *coverMode
	}
	if *debug && *noDebug {
		return opts, nil, errors.New(tagBuildUsage, "-debug and -no-debug cannot be used together", "command", command)
	}
	// What a debugger reads is written by build and not by run and test, which
	// are to stay fast (SPEC §25.5).
	opts.Debug = *debug || command == "build" && !*noDebug
	if opts.Checked && *debug {
		return opts, nil, errors.New(tagCheckedClash, "-checked writes no debug information: leave -debug out", "command", command)
	}
	if opts.Checked && *features != "" {
		return opts, nil, errors.New(tagCheckedClash, "-checked writes no instruction that only some processors have: leave -cpu out", "command", command)
	}
	if opts.Sanitize && opts.Threads {
		return opts, nil, errors.New(tagSanitizersClash, "-sanitize and -sanitize-threads cannot be used together: a C compiler builds a program with the one or with the other", "command", command)
	}
	if command == "test" && fs.Lookup("bench").Value.String() != "" {
		opts.Loader.Bench = true
		// What is measured is the program that a release has, unless
		// the call says otherwise (SPEC §15).
		if opts.Backend == "" && !opts.Sanitize && !opts.Threads {
			opts.Release = true
		}
	}
	if command == "test" && fs.Lookup("cpuprofile").Value.String() != "" {
		// The program of the tests writes the CPU profile (SPEC §25.6).
		opts.Loader.Profile = true
	}
	if command == "test" && fs.Lookup("memprofile").Value.String() != "" {
		// The program of the tests writes the memory that they left (SPEC §25.6).
		opts.Loader.MemProfile = true
	}
	if opts.Backend == build.BackendNative {
		// A C compiler is named for the C that a program uses.
		for _, f := range []struct {
			name string
			set  bool
		}{{"-release", opts.Release}, {"-sanitize", opts.Sanitize}, {"-sanitize-threads", opts.Threads}, {"-strict-c", opts.StrictC}} {
			if f.set {
				return opts, nil, errors.New(tagBackendClash, "this flag is for the C compiler, which the native backend does not use", "flag", f.name)
			}
		}
	}
	if opts.StrictC && *features != "" {
		return opts, nil, errors.New(tagStrictCPUClash, "strict C is plain C11, which has no instructions of one processor: leave out -strict-c or -cpu", "command", command)
	}
	if build.HasBackend(opts.Backend) {
		opts.Backend = opts.ChooseBackend()
	}
	if err := freestandingFlags(command, base, &opts); err != nil {
		return opts, nil, err
	}
	if *layer != "" {
		if *layer != build.LayerLibc || opts.Backend != build.BackendNative {
			return opts, nil, errors.New(tagBuildUsage, "-layer has one value, libc, and is for the native backend", "command", command, "layer", *layer)
		}
		opts.Loader.Layer = build.LayerLibc
	}
	if *timings {
		opts.Timings = build.NewTimings()
	}
	switch {
	case *cache != "" && *cache != "local":
		return opts, nil, errors.New(tagBuildUsage, "-cache has one value, local: the cache is then beside vare.mod", "command", command, "cache", *cache)
	case *noCache:
	case *cache == "local":
		// "varemara test dir/..." names every package below dir.
		opts.Cache, err = build.LocalCache(strings.TrimSuffix(fs.Arg(0), "..."))
		if err != nil {
			return opts, nil, err
		}
	default:
		opts.Cache = build.UserCache()
	}
	return opts, fs, nil
}

// cpuFeatures reads the flag -cpu (SPEC §5.4): a list of features of the
// processors that the program is for, or native for what this one has. A
// feature of another kind of processor than the target's is accepted and does
// nothing, as in //vare:cpu: it is left out of the result. The processor of the
// target is arch.
func cpuFeatures(list, arch string) (cpu.Features, error) {
	if list == "native" {
		f, err := cpu.Host()
		return f.On(arch), err
	}
	f, unknown := cpu.Parse(list)
	if len(unknown) > 0 {
		return 0, errors.New(tagUnknownFeature, "-cpu has a list of features with commas between them, or native", "unknown", unknown[0], "known", cpu.Known())
	}
	return f.On(arch), nil
}

// freestandingFlags checks the flags of a program without an operating system
// (SPEC §13.1) against the others, and reads the address of -base.
func freestandingFlags(command, base string, opts *build.Options) error {
	freestanding := opts.Target == build.TargetFreestanding
	switch {
	case freestanding && command != "build":
		return errors.New(tagBuildUsage, "a freestanding program is built, and run by a machine or an emulator of one", "command", command)
	case freestanding && (opts.Sanitize || opts.Threads):
		return errors.New(tagBuildUsage, "the sanitizers need an operating system", "command", command)
	case !freestanding && (opts.Entry != "" || base != ""):
		return errors.New(tagBuildUsage, "-entry and -base are for -target "+build.TargetFreestanding, "command", command)
	case opts.Entry != "" && opts.Backend != build.BackendNative:
		return errors.New(tagBuildUsage, "-entry is for the native backend: through C the build gives an object file", "command", command)
	case base == "":
		return nil
	case opts.Entry == "":
		return errors.New(tagBuildUsage, "-base needs -entry: an object file has no address", "command", command)
	}
	at, err := strconv.ParseUint(base, 0, 64)
	if err != nil {
		return errors.NewErr(tagBuildUsage, err).SetMetadata("command", command)
	}
	if at == 0 || at%obj.PageSize != 0 {
		return errors.New(tagBuildUsage, "the address of -base is a multiple of 4096 above 0", "command", command, "base", base)
	}
	opts.Base = at
	return nil
}

// cmdBuild runs "varemara build [-o file] [flags] [dir]": it builds the
// program of the package main in dir, the current directory when left
// out, and writes it to the file of -o, or to a file with the name of the
// directory.
func cmdBuild(args []string, stderr io.Writer) (int, error) {
	opts, fs, err := buildFlags("build", args)
	if err != nil {
		return exitError, err
	}
	if fs.NArg() > 1 {
		return exitError, errors.New(tagBuildUsage, "usage: varemara build [-o file] [flags] [dir]", "command", "build")
	}
	opts.Dir = fs.Arg(0)
	if opts.Output == "" {
		opts.Output, err = defaultOutput(opts.Dir)
		if err != nil {
			return exitError, err
		}
	}
	if err := sayBackend(fs, opts, stderr); err != nil {
		return exitError, err
	}
	return runBuild(opts, stderr)
}

// defaultOutput returns the name of the program for the directory or the
// file dir: the name of the directory, or of the file without its ending.
func defaultOutput(dir string) (string, error) {
	if dir == "" {
		dir = "."
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", errors.NewErr(build.TagModuleNotFound, err).SetMetadata("dir", dir)
	}
	return strings.TrimSuffix(filepath.Base(abs), build.SourceExt), nil
}

// sayBackend says with -v which backend builds the program.
func sayBackend(fs *flag.FlagSet, opts build.Options, stderr io.Writer) error {
	if fs.Lookup("v").Value.String() != "true" {
		return nil
	}
	if _, err := fmt.Fprintf(stderr, "backend: %s\n", opts.Backend); err != nil {
		return errors.NewErr(tagOutputWriteFailed, err)
	}
	return nil
}

// notChecked is what a build with -checked says until the validator is there
// (step 30.8).
const notChecked = "not checked: the validator comes with step 30.8"

// runBuild builds with the options and prints the diagnostics of the
// program, sorted, to stderr; or, when it has none, the times of -timings.
func runBuild(opts build.Options, stderr io.Writer) (int, error) {
	res, err := build.Build(opts)
	if err != nil {
		return exitError, err
	}
	if res.Diags.Len() == 0 {
		if opts.Checked {
			if _, err := fmt.Fprintln(stderr, notChecked); err != nil {
				return exitError, errors.NewErr(tagOutputWriteFailed, err)
			}
		}
		if opts.Timings != nil {
			if err := opts.Timings.Print(stderr); err != nil {
				return exitError, err
			}
		}
		return exitOK, nil
	}
	res.Diags.Sort(res.Set)
	if err := res.Diags.Print(stderr, res.Set); err != nil {
		return exitError, err
	}
	return exitDiagnostics, nil
}

// cmdRun runs "varemara run [flags] [dir] [-- args]": it builds the
// program into a temporary file, runs it with the arguments after "--",
// and returns its exit code. A program that a signal ended gives 128 plus
// the number of the signal, as a shell does.
func cmdRun(args []string, stdout, stderr io.Writer) (int, error) {
	var programArgs []string
	for i, a := range args {
		if a == "--" {
			args, programArgs = args[:i], args[i+1:]
			break
		}
	}
	opts, fs, err := buildFlags("run", args)
	if err != nil {
		return exitError, err
	}
	if fs.NArg() > 1 {
		return exitError, errors.New(tagBuildUsage, "usage: varemara run [flags] [dir] [-- args]", "command", "run")
	}
	opts.Dir = fs.Arg(0)
	if err := sayBackend(fs, opts, stderr); err != nil {
		return exitError, err
	}

	work, err := os.MkdirTemp("", "varemara-run-")
	if err != nil {
		return exitError, errors.NewErr(build.TagWorkDirFailed, err)
	}
	defer func() { _ = os.RemoveAll(work) }()
	opts.Output = filepath.Join(work, "program")
	if code, err := runBuild(opts, stderr); err != nil || code != exitOK {
		return code, err
	}

	var env []string
	if file := fs.Lookup("coverprofile").Value.String(); file != "" {
		if env, err = coverEnv(nil, file); err != nil {
			return exitError, err
		}
	}
	return runProgram(opts.Output, "", programArgs, env, stdout, stderr)
}

// coverPackages returns the import paths of the list of -coverpkg, separated
// by commas, sorted and each once: the key of the cache does not depend on
// how the list was written.
func coverPackages(list string) []string {
	var paths []string
	for _, p := range strings.Split(list, ",") {
		if p = strings.TrimSpace(p); p != "" && !slices.Contains(paths, p) {
			paths = append(paths, p)
		}
	}
	slices.Sort(paths)
	return paths
}

// coverEnv returns the environment env (the compiler's when nil) with the
// variable that tells a program with counters where to write its profile, the
// file path made absolute, since a test runs in the directory of its package.
// It fails with ProfilePath when the directory of the process cannot be read.
func coverEnv(env []string, file string) ([]string, error) {
	abs, err := filepath.Abs(file)
	if err != nil {
		return nil, errors.NewErr(tagProfilePath, err).SetMetadata("flag", "-coverprofile", "file", file)
	}
	if env == nil {
		env = os.Environ()
	}
	return append(slices.Clip(env), coverFileVariable+"="+abs), nil
}

// runProgram runs the program at path in the directory dir, or in the
// current one when dir is "", with the arguments, the environment env (the one
// of the compiler when nil), the standard input of the compiler and the
// outputs given, and returns its exit code: for a program that a signal ended,
// 128 plus the number of the signal. It fails with the tag ProgramStartFailed
// when the program cannot be started.
func runProgram(path, dir string, args, env []string, stdout, stderr io.Writer) (int, error) {
	cmd := programCommand(path, dir, args, env, stdout, stderr)
	if err := cmd.Start(); err != nil {
		return exitError, errors.NewErr(tagProgramStartFailed, err).SetMetadata("program", path)
	}
	// Wait fails for every program that does not end with 0: what the
	// program did is in its state.
	_ = cmd.Wait()
	return programExit(cmd, 0), nil
}

// runProgramWith is runProgram for a program that is given open files
// besides the standard three: the first of extra is its file descriptor 3,
// and so on.
func runProgramWith(path, dir string, args, env []string, extra []*os.File, stdout, stderr io.Writer) (int, error) {
	cmd := programCommand(path, dir, args, env, stdout, stderr)
	cmd.ExtraFiles = extra
	if err := cmd.Start(); err != nil {
		return exitError, errors.NewErr(tagProgramStartFailed, err).SetMetadata("program", path)
	}
	// Wait fails for every program that does not end with 0: what the
	// program did is in its state.
	_ = cmd.Wait()
	return programExit(cmd, 0), nil
}

// programCommand is the command that runProgram and runProgramGroup start.
func programCommand(path, dir string, args, env []string, stdout, stderr io.Writer) *exec.Cmd {
	cmd := exec.Command(path, args...)
	cmd.Dir = dir
	cmd.Env = env
	cmd.Stdin = os.Stdin
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	return cmd
}

// programExit is the exit code of a program that has ended: 128 plus the number of
// the signal that ended it, or its own code; got is the signal that the compiler
// passed on to its group (0 for none), which makes a program that ended with 0
// anyway end with 128 plus that signal.
func programExit(cmd *exec.Cmd, got syscall.Signal) int {
	if status, ok := cmd.ProcessState.Sys().(syscall.WaitStatus); ok && status.Signaled() {
		return 128 + int(status.Signal())
	}
	if code := cmd.ProcessState.ExitCode(); code != 0 || got == 0 {
		return code
	}
	return 128 + int(got)
}

// groupGrace is how long the processes of a group have to end after the SIGTERM
// that runProgramGroup sends them, before they get the SIGKILL.
const groupGrace = 2 * time.Second

// runProgramGroup is runProgram for a program that starts others (the tool fuzz
// and its workers, SPEC §25.4): the program is the leader of a process group of
// its own, and when the compiler gets a SIGINT, SIGTERM or SIGHUP while it runs,
// it sends SIGTERM to the whole group, and SIGKILL to what is left after
// groupGrace, so that nothing runs on after the compiler. The call then returns
// (128 plus the number of the signal at least), and the deferred calls of the
// callers, which remove the work directory, run. The program does not read the
// terminal: a process group that is not the one of the terminal is stopped by
// the system when it does.
func runProgramGroup(path, dir string, args, env []string, stdout, stderr io.Writer) (int, error) {
	cmd := programCommand(path, dir, args, env, stdout, stderr)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	// Before the start, so that a signal that comes at once is not lost.
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
	defer signal.Stop(signals)
	if err := cmd.Start(); err != nil {
		return exitError, errors.NewErr(tagProgramStartFailed, err).SetMetadata("program", path)
	}
	got := waitGroup(cmd, signals)
	return programExit(cmd, got), nil
}

// waitGroup waits for the program of cmd, the leader of a group of its own. When
// the compiler gets a signal of signals first, it ends the group (SIGTERM, and
// SIGKILL after groupGrace) and returns that signal; it returns 0 otherwise.
func waitGroup(cmd *exec.Cmd, signals <-chan os.Signal) syscall.Signal {
	group := -cmd.Process.Pid // the group has the number of its leader
	done := make(chan struct{})
	ended := make(chan syscall.Signal)
	go func() {
		select {
		case sig := <-signals:
			_ = syscall.Kill(group, syscall.SIGTERM)
			select {
			case <-done:
			case <-time.After(groupGrace):
				_ = syscall.Kill(group, syscall.SIGKILL)
			}
			s, _ := sig.(syscall.Signal)
			ended <- s
		case <-done:
			ended <- 0
		}
	}()
	_ = cmd.Wait()
	close(done)
	got := <-ended
	if got != 0 {
		// What is left of the group (a worker whose tool ended first) goes too.
		_ = syscall.Kill(group, syscall.SIGKILL)
	}
	return got
}

const (
	tagBuildUsage         = "BuildUsage"
	tagProgramStartFailed = "ProgramStartFailed"
	tagSanitizersClash    = "SanitizersClash"
	tagNoFateInTest       = "NoFateInTest"
	tagBackendClash       = "BackendClash"
	tagStrictCPUClash     = "StrictCPUClash"
	tagCheckedClash       = "CheckedClash"
	tagUnknownFeature     = "UnknownFeature"
)
