package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/cpu"
	"github.com/rm4n0s/varemara/internal/mod"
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
	fs.StringVar(&opts.Validator, "validator", "", "")
	fs.StringVar(&opts.Profile, "profile", "", "")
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
	limit := new(string)
	if command == "build" || command == "run" {
		limit = fs.String("stack-limit", "", "")
	}
	base := ""
	switch command {
	case "build":
		fs.StringVar(&opts.Output, "o", "", "")
		fs.StringVar(&opts.Entry, "entry", "", "")
		fs.StringVar(&opts.Flow, "flow", "", "")
		fs.StringVar(&base, "base", "", "")
		fs.String("manifest", "", "")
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
	if *limit != "" {
		if opts.StackLimit, err = stackLimit(*limit); err != nil {
			return opts, nil, err
		}
	}
	if (command == "stack" || *limit != "") && (opts.Sanitize || opts.Threads) {
		return opts, nil, errors.New(tagStackSanitized, "how much stack a program with a sanitizer uses is not known: the functions of the sanitizer are no part of the program", "command", command)
	}
	if *features != "" {
		if opts.CPU, err = cpuFeatures(*features); err != nil {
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
	if opts.Profile != "" && !slices.Contains(mod.Profiles, opts.Profile) {
		return opts, nil, errors.New(tagUnknownProfile, "-profile takes "+strings.Join(mod.Profiles, ", "), "command", command, "profile", opts.Profile)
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
	if opts.Validator != "" && !opts.Checked {
		return opts, nil, errors.New(tagCheckedClash, "-validator names the validator of a build with -checked: give both or none", "command", command)
	}
	if opts.Checked {
		opts.Version = version
		if opts.Validator == "" {
			opts.Validator = validatorBeside()
		}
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
// nothing, as in //vare:cpu: it is left out of the result.
func cpuFeatures(list string) (cpu.Features, error) {
	if list == "native" {
		return cpu.Host()
	}
	f, unknown := cpu.Parse(list)
	if len(unknown) > 0 {
		return 0, errors.New(tagUnknownFeature, "-cpu has a list of features with commas between them, or native", "unknown", unknown[0], "known", cpu.Known())
	}
	return f.On(runtime.GOARCH), nil
}

// freestandingFlags checks the flags of a program without an operating system
// (SPEC §13.1) against the others, and reads the address of -base.
func freestandingFlags(command, base string, opts *build.Options) error {
	freestanding := opts.Target == build.TargetFreestanding
	switch {
	case freestanding && command != "build" && command != "stack":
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
// directory. With "-manifest <file>" it also writes what the program was made of
// (SPEC §22.12).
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
	if opts.ChooseBackend() != build.BackendNative || opts.Checked {
		// Such a build has directories among the temporary files, which a
		// signal that ends the compiler would leave there. The native
		// backend makes none.
		watch := watchSignals()
		defer watch.stop()
		work, err := watch.tempDir("varemara-work-")
		if err != nil {
			return exitError, errors.NewErr(build.TagWorkDirFailed, err)
		}
		defer func() { _ = os.RemoveAll(work) }()
		opts.TempDir = work
	}
	name := fs.Lookup("manifest").Value.String()
	opts.Manifest = name != ""
	res, code, err := runBuild(opts, verbose(fs), stderr)
	if err != nil || code != exitOK || name == "" {
		return code, err
	}
	m, err := buildManifest(fs, opts, res)
	if err != nil {
		return exitError, err
	}
	if err := build.WriteManifest(name, m); err != nil {
		return exitError, err
	}
	return exitOK, nil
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

// verbose reports whether -v was given.
func verbose(fs *flag.FlagSet) bool { return fs.Lookup("v").Value.String() == "true" }

// sayBackend says with -v which backend builds the program.
func sayBackend(fs *flag.FlagSet, opts build.Options, stderr io.Writer) error {
	if !verbose(fs) {
		return nil
	}
	if _, err := fmt.Fprintf(stderr, "backend: %s\n", opts.Backend); err != nil {
		return errors.NewErr(tagOutputWriteFailed, err)
	}
	return nil
}

// validatorName is the name of the validator (cmd/varecheck, SPEC §22.5).
const validatorName = "varecheck"

// validatorBeside is the validator that a build with -checked starts when
// -validator names no other: the program that lies beside the compiler.
func validatorBeside() string {
	self, err := os.Executable()
	if err != nil {
		return validatorName // it is looked for in the path
	}
	name := validatorName
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	return filepath.Join(filepath.Dir(self), name)
}

// notChecked is the last line of a build with -checked whose program is not
// shown equal to its lowered form.
const notChecked = "varemara: the build is not checked; no file was written"

// validated is what -v says of a program that the validator has shown.
func validated(v *build.Validation) string {
	text := fmt.Sprintf("checked: %s, %s, %s: shown equal to the lowered form (%s %s)\n",
		count(v.Functions, "function", "functions"), count(v.Tables, "table of data", "tables of data"), count(v.Entries, "entry", "entries"), validatorName, v.Version)
	if len(v.Taken) > 0 {
		text += "taken as written: " + strings.Join(filesTaken(v.Taken), ", ") + "\n"
	}
	if v.Linker != "" {
		text += "linked by " + v.Linker + ": not checked\n"
	}
	return text
}

// filesTaken counts the files that are taken as written by what they are and
// where they stand, in the order in which they come.
func filesTaken(files []string) []string {
	var kinds []string
	counts := map[string]int{}
	for _, name := range files {
		dir := path.Dir(name)
		if strings.HasPrefix(name, "compiler:") {
			dir = "the compiler"
		}
		kind := "C|" + dir
		if strings.HasSuffix(name, ".s") {
			kind = "assembly|" + dir
		}
		if counts[kind]++; counts[kind] == 1 {
			kinds = append(kinds, kind)
		}
	}
	for i, kind := range kinds {
		language, dir, _ := strings.Cut(kind, "|")
		if dir == "." {
			dir = "the root of the module"
		}
		kinds[i] = count(counts[kind], language+" file", language+" files") + " of " + dir
	}
	return kinds
}

// count is a number with the word for one or for many.
func count(n int, one, many string) string {
	if n == 1 {
		many = one
	}
	return strconv.Itoa(n) + " " + many
}

// runBuild builds with the options and prints the diagnostics of the
// program, sorted, to stderr; or, when it has none, the times of -timings. It
// returns the result of the build and the exit code.
//
// A program that the validator does not show equal to its lowered form is
// answered with what it says, and with the exit code of a program with mistakes.
// With verbose it says what the validator showed (SPEC §22.4).
func runBuild(opts build.Options, verbose bool, stderr io.Writer) (*build.Result, int, error) {
	res, err := build.Build(opts)
	if err != nil {
		return res, exitError, err
	}
	if v := res.Validation; v != nil && !v.Shown() {
		if _, err := fmt.Fprintln(stderr, strings.Join(append(v.Messages[:len(v.Messages):len(v.Messages)], notChecked), "\n")); err != nil {
			return res, exitError, errors.NewErr(tagOutputWriteFailed, err)
		}
		return res, exitDiagnostics, nil
	}
	if res.Diags.Len() == 0 {
		if verbose && res.Validation != nil {
			if _, err := io.WriteString(stderr, validated(res.Validation)); err != nil {
				return res, exitError, errors.NewErr(tagOutputWriteFailed, err)
			}
		}
		if opts.Timings != nil {
			if err := opts.Timings.Print(stderr); err != nil {
				return res, exitError, err
			}
		}
		return res, exitOK, nil
	}
	res.Diags.Sort(res.Set)
	if err := res.Diags.Print(stderr, res.Set); err != nil {
		return res, exitError, err
	}
	return res, exitDiagnostics, nil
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

	// A program that runs until somebody stops it is stopped with a signal
	// that the compiler gets too, and that ended the compiler at once.
	watch := watchSignals()
	defer watch.stop()
	work, err := watch.tempDir("varemara-run-")
	if err != nil {
		return exitError, errors.NewErr(build.TagWorkDirFailed, err)
	}
	defer func() { _ = os.RemoveAll(work) }()
	opts.Output = filepath.Join(work, "program")
	opts.TempDir = work
	if _, code, err := runBuild(opts, verbose(fs), stderr); err != nil || code != exitOK {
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

// A signalWatch removes the directories that a command made among the
// temporary files when the compiler gets a SIGINT, a SIGTERM or a SIGHUP, and
// then lets the signal end the compiler as it would have without this: by the
// same signal, so that a shell sees what it saw before. A program that the
// command started is not touched: the terminal sends it the signal itself, and
// the system keeps the file of a program that runs. A signal that the compiler
// was started to ignore (nohup) stays ignored.
type signalWatch struct {
	mu      sync.Mutex // held while a directory is made, and for good by the signal
	dirs    []string
	signals chan os.Signal
	done    chan struct{} // closed by stop
	left    chan struct{} // closed when the watch has ended without a signal
	once    sync.Once
}

// watchSignals starts a watch. It starts before the first directory is made,
// so that no directory is there without it.
func watchSignals() *signalWatch {
	w := &signalWatch{signals: make(chan os.Signal, 1), done: make(chan struct{}), left: make(chan struct{})}
	var watched []os.Signal
	for _, sig := range []os.Signal{syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP} {
		if !signal.Ignored(sig) {
			watched = append(watched, sig)
		}
	}
	if len(watched) > 0 {
		signal.Notify(w.signals, watched...)
	}
	go func() {
		select {
		case sig := <-w.signals:
			w.end(sig)
		case <-w.done:
			close(w.left)
		}
	}()
	return w
}

// tempDir makes a directory among the temporary files, as os.MkdirTemp does,
// which the watch removes at a signal. The caller removes it when it is done.
func (w *signalWatch) tempDir(pattern string) (string, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	dir, err := os.MkdirTemp("", pattern)
	if err != nil {
		return "", err
	}
	w.dirs = append(w.dirs, dir)
	return dir, nil
}

// end removes the directories and ends the compiler by the signal.
func (w *signalWatch) end(sig os.Signal) {
	w.mu.Lock() // a directory that is being made is one of them
	for _, dir := range w.dirs {
		// A C compiler that got the signal too may still write a file: the
		// directory is not empty then when it is removed, so once more.
		for try := 0; os.RemoveAll(dir) != nil && try < 20; try++ {
			time.Sleep(10 * time.Millisecond)
		}
	}
	signal.Reset(sig)
	number, _ := sig.(syscall.Signal)
	_ = syscall.Kill(os.Getpid(), number)
	// The signal ends the process; if it does not, this does.
	time.Sleep(time.Second)
	os.Exit(128 + int(number))
}

// stop ends the watch; a second call does nothing. A signal that has reached
// the compiler by then still ends it, also when the work of the command ended
// first: the call does not return then.
func (w *signalWatch) stop() {
	w.once.Do(func() {
		signal.Stop(w.signals) // what has arrived is in the channel now
		select {
		case sig := <-w.signals:
			w.end(sig)
		default:
		}
		close(w.done)
		<-w.left // for ever, when the other side has the signal
	})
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
	tagUnknownProfile     = "UnknownProfile"
)
