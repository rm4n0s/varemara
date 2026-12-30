package build

import (
	"context"
	"io"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/cgen"
	"github.com/rm4n0s/varemara/internal/cpu"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/native"
	"github.com/rm4n0s/varemara/internal/obj"
	"github.com/rm4n0s/varemara/internal/profile"
	"github.com/rm4n0s/varemara/internal/rewrite"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/types"
)

// The backends (SPEC §16.3).
const (
	BackendC      = "c"      // through C, and gcc or clang
	BackendNative = "native" // machine code and the executable, written by the compiler
)

// HasBackend reports whether name is one of the backends, or "" for the
// backend of the target.
func HasBackend(name string) bool {
	return name == "" || name == BackendC || name == BackendNative
}

// ChooseBackend returns the backend that builds a program with the options:
// the one that they name, or else the C backend when a flag is for a C
// compiler, and the native one when it knows the target (SPEC §16.3).
func (o *Options) ChooseBackend() string {
	target := o.Target
	if target == "" {
		target = hostTarget()
	}
	switch {
	case o.Backend != "":
		return o.Backend
	case o.LTO || o.Release || o.Sanitize || o.Threads || o.StrictC || o.CC != "":
		return BackendC
	case target == TargetFreestanding || target == windowsTarget || target == macTarget:
		return BackendNative
	case target == nativeTarget && target == hostTarget():
		return BackendNative
	}
	return BackendC
}

// Options say what to build and how (SPEC §16.1).
type Options struct {
	project       *cTree
	units         *cDriver
	Dir           string        // the directory of the package main, or one source file; "." when empty
	Output        string        // where the program is written; required
	Jobs          int           // maximum simultaneous C compilations, zero for the available budget
	CC            string        // the C compiler; see FindCC
	Sysroot       string        // -sysroot: the directory with the headers and the libraries of the target, for a build for another machine
	NDK           string        // -ndk: the directory of Android's NDK; see findNDK
	AndroidAPI    int           // -android-api: the oldest version of Android that the program runs on, as an API level; 0 for DefaultAndroidAPI
	LTO           bool          // link-time optimization of eligible C release units
	Release       bool          // -release: the optimizer of the C compiler
	Sanitize      bool          // -sanitize: the address and undefined-behaviour sanitizers
	Threads       bool          // -sanitize-threads: the thread sanitizer, in place of the other two
	Keep          string        // -keep: a directory that gets the C that was written, or the sections and the symbols of a native program
	Backend       string        // -backend: BackendC, BackendNative, or "" for the one of ChooseBackend
	Target        string        // -target: "<os>/<cpu>", or "" for the machine of the compiler
	MinOS         string        // -min-os: minimum macOS or iOS version (SPEC §23.1)
	Entry         string        // -entry: the symbol that a freestanding program starts at; it is then an executable
	Base          uint64        // -base: its address in memory, with Entry; 0 is obj.DefaultBase
	NoBoundsCheck bool          // -no-bounds-check
	NoSIMD        bool          // -no-simd: every operation on a vector as a loop over its elements (SPEC §5.4)
	CPU           cpu.Features  // -cpu: what the program may assume of the processor besides what all of its target have (SPEC §5.4)
	NoFate        bool          // -no-fate: the program is built without its grow statements (SPEC §10.4)
	StrictC       bool          // -strict-c: the C backend writes the C of the rules SC-1 to SC-12 (SPEC §22.11)
	Checked       bool          // -checked: the checked mode (SPEC §22.4), which decides about NoSIMD, StrictC, Debug and Cache itself
	Validator     string        // with Checked: the validator, varecheck, which says whether the program is what its lowered form says (SPEC §22.5)
	Version       string        // with Checked: the version of the compiler, which is to be that of Validator
	Debug         bool          // -debug: the program has what a debugger reads (SPEC §25.5): the lines, the functions and the frames, natively; the C compiler's -g through C
	Lib           string        // -lib: LibStatic or LibShared, for a library with a header of C and no program (SPEC §23.3)
	Library       bool          // Dir is the import path of a program of the standard library inside the compiler
	Test          bool          // the program of "varemara test": the package of Dir with its tests (LoadTest)
	MemSites      bool          // with Test, and -mem-history N above 0: every memory operation of the program carries its source position (SPEC §27.2, lower.Options.Sites)
	Counters      bool          // -cover: the program has the counters of statements (SPEC §22.3, §25.4, lower.Options.CoverFiles): the package under test of a test, otherwise the packages that are not the library's, and those of CoverPkgs; -fuzz of "test" sets it too
	CoverPkgs     []string      // -coverpkg: the import paths of more packages that get counters with Counters, those of the library too
	CoverMode     string        // -covermode: what Counters counts, "statement" (or ""), "decision" or "mcdc"
	Cache         string        // the directory of the cache (UserCache, LocalCache), or "" to build without one
	Profile       string        // -profile: the set of rules that the program is checked for (SPEC §22.8); the one of the program's vare.mod when empty
	Stack         bool          // work out how much stack each entry can use, into Result.Stack, and write nothing (SPEC §22.9)
	StackLimit    int           // -stack-limit: a build in which an entry can need more bytes has a diagnostic; 0 for no limit
	Flow          string        // -flow: the file that gets the calls and the loops of the program (docs/qualification/FLOW.md), or ""
	CheckOnly     bool          // stop when every rule of the front end and of the profile was looked at: nothing is written, and Output is not needed
	Whole         string        // the import path of a package of the library that the program has every function of; see CheckLibrary
	Rules         rewrite.Table // the rewrite rules (SPEC §22.6), which the backends do not use with Checked; for the tests
	Timings       *Timings      // measures the stages (-timings), or nil
	Loader        Config        // where the packages come from
	Runner        Runner        // for run and test: what starts the program (FindRunner); Build does not use it
	Manifest      bool          // -manifest: the result has what Result.Manifest needs (SPEC §22.12); the build does not use the cache
	ManifestRoot  string        // a directory whose files the manifest names as if it were that of the module: the outputs of "manifest check"

	Context context.Context // the build stops when it ends (Stopped); nil for one that nothing stops

	made *made     // collects what the program is made of, with Manifest
	out  *Output   // the file of Output while it is written
	stop *testStop // makes the build wait at one phase, for the tests of the compiler
}

// A Result is what Build made of a program.
type Result struct {
	Set   *source.Set         // the files that were read
	Diags *source.Diagnostics // the mistakes of the program; when there is one, no program was written

	// Cached says that the program is the one that an earlier build with
	// the same inputs wrote: nothing was read into Set.
	Cached bool

	// Stack is what each entry of the program can use of the stack, for a build with
	// Options.Stack or Options.StackLimit that has no diagnostic before.
	Stack *profile.StackReport

	made *made // what the program was made of, with Options.Manifest

	// Sites is the number of source positions that the lowered program has
	// in its table (lower.Program.Sites, SPEC §27.2): 0 for a program that
	// has none, which is every program but the one of a test with
	// MemSites, and for one that came from the cache.
	Sites int

	// Validation is what the validator said of the program, with Checked.
	// When it could not show everything (Shown), no program was written.
	Validation *Validation

	cc       string // the name of the C compiler that ran, or ""
	linkedBy string // the C compiler that links a native program with C
}

// Build makes a program of the package main at opts.Dir, or with
// opts.Test the program that runs the tests of the package there: it
// loads and checks the packages, lowers them into one program, and gives that
// to the backend. The native one writes opts.Output itself. The other writes
// C into a work directory, which is removed afterwards, and runs the C
// compiler, which writes opts.Output.
//
// The mistakes of the program are in the result; Build returns an error
// only for what the compiler itself could not do: the tags of Load and
// of LoadTest,
// UnknownTarget, MinOSRefused, and NotImplemented for a backend or a target that does not exist yet,
// WorkDirFailed, CWriteFailed, CCNotFound, NoSysroot, WrongCompiler, NoNDK, WrongNDK, UnknownAndroidAPI, CCFailed, ObjectOfOtherMachine, NotInMachO, SymbolsFailed, Stopped,
// and the tags of lower.Lower. The program gets its name when it is whole: after an error, and
// after a mistake, the file of an earlier build is as it was, but for what
// SPEC §22.4 says about -checked.
func Build(opts Options) (*Result, error) {
	res := &Result{Set: source.NewSet(), Diags: &source.Diagnostics{}}
	if !HasBackend(opts.Backend) {
		return res, errors.New(TagNotImplemented, "there is no such backend (native or c)", "backend", opts.Backend)
	}
	opts.Backend = opts.ChooseBackend()
	if opts.project != nil {
		opts.Backend = BackendC
		opts.Cache = ""
	}
	if opts.Manifest {
		// What made a program is known to the build that made it, and not to the
		// cache.
		opts.Cache = ""
		opts.Loader.inputs = &inputs{}
		opts.made = &made{inputs: opts.Loader.inputs, root: opts.ManifestRoot}
		res.made = opts.made
	}
	opts.checkedOptions()
	ctx := opts.context()
	opts.stop = newTestStop(ctx)
	opts.Loader.stop = opts.stop
	opts.out = NewOutput(opts.Output)
	defer opts.out.Discard()
	if err := goOn(ctx); err != nil {
		return res, err
	}
	isNative := opts.Backend == BackendNative
	target, err := ParseTarget(opts.Target)
	if err != nil {
		return res, err
	}
	if err := opts.checkLTO(target); err != nil {
		return res, err
	}
	if !isNative && opts.units == nil && opts.project == nil && !target.isWasm() && opts.Target != TargetFreestanding {
		opts.units = &cDriver{}
	}
	if target.ios() && opts.Lib == LibShared {
		return res, errors.New(TagNotImplemented, "-lib shared is not available for ios: an app links a static library", "target", opts.Target, "lib", opts.Lib)
	}
	if isNative && opts.arm64() {
		if err := opts.checkARM64(); err != nil {
			return res, err
		}
	}
	if isNative && opts.riscv64() {
		if err := opts.checkRISCV64(); err != nil {
			return res, err
		}
	}
	isWindows := target.System == systemWindows
	macNative := isNative && target.String() == macTarget
	if isNative && isWindows {
		if err := opts.checkNativeWindows(); err != nil {
			return res, err
		}
	}
	if opts.Checked && !opts.CheckOnly && !opts.Stack { // which write no program
		if err := opts.askValidator(); err != nil {
			return res, err
		}
	}
	opts.Loader.Target = opts.Target
	if isNative && opts.Target != TargetFreestanding {
		iosLibrary := target.ios() && opts.Lib == LibStatic
		if !hasNative(target.String()) && !iosLibrary {
			return res, errors.New(TagNotImplemented, "the native backend writes programs for "+strings.Join(NativeTargets(), ", ")+" alone", "target", target.String())
		}
		if opts.Loader.Layer == "" {
			opts.Loader.Layer = LayerSys
		}
		if opts.Lib != "" {
			opts.Loader.Layer = LayerLibc // the C compiler makes it, for a program that has a C library
		}
	}
	if target.isWasm() && opts.Lib == LibStatic {
		return res, errors.New(TagNotImplemented, "a library for WebAssembly is a module: -lib shared builds one", "target", opts.Target, "lib", opts.Lib)
	}
	// On Windows and Apple systems the runtime always uses the system library.
	// Only an explicit -layer libc or a library build forces external linking.
	overC := opts.Loader.Layer == LayerLibc
	if isWindows {
		opts.Loader.Layer = LayerLibc
	}
	freestanding := opts.Target == TargetFreestanding
	_, cross := crossBuilds[target.String()]
	if host := hostTarget(); !target.ofHost() && !freestanding && !target.isWasm() && !cross && !target.ios() && !isWindows && !macNative && target.System != systemAndroid {
		return res, errors.New(TagNotImplemented, "this version builds programs for the machine of the compiler, "+nativeTarget+", "+crossTarget+", "+riscvTarget+", android/arm64, android/amd64, "+macTarget+", "+windowsTarget+", "+TargetWasi+", "+TargetPage+" and "+TargetFreestanding+" alone", "target", opts.Target, "host", host)
	}
	if isWindows && (opts.Sanitize || opts.Threads) {
		return res, errors.New(TagNotImplemented, "a program for "+windowsTarget+" is built without the sanitizers: the gcc of MinGW-w64 has none", "target", opts.Target)
	}
	if isWindows && opts.Flow != "" {
		return res, errors.New(TagNotImplemented, "the addresses that the file of -flow has are read from a program of Linux: build for another target", "target", opts.Target)
	}
	system, err := systemFlags(target, opts.MinOS)
	if err != nil {
		return res, err
	}
	if target.ios() {
		target.iosMinimum = oldestIOS << 16
		if opts.MinOS != "" {
			target.iosMinimum = macVersion(opts.MinOS)
		}
	}
	if freestanding {
		opts.Loader.Layer = LayerFreestanding
	}
	dir := opts.Dir
	if dir == "" {
		dir = "."
	}

	defer opts.Timings.stop()
	opts.Loader.timings = opts.Timings
	opts.Loader.library = opts.Library
	cached := openEntry(opts, dir)
	if cached != nil {
		opts.Timings.start(StageCache)
		if cached.load(opts.out) {
			res.Cached = true
			return res, opts.finish(obj.TagExeWriteFailed)
		}
		opts.out.Discard()
		opts.Loader.inputs = &inputs{}
	}

	// A standalone Mac executable is cacheable. Select the libSystem
	// sources after openEntry has distinguished an explicit -layer libc.
	if hasFrameworks(target) {
		opts.Loader.Layer = LayerLibc
	}
	if opts.units != nil {
		opts.units.planFile = opts.cPlanFile(dir, target)
		if opts.units.planFile != "" {
			if done, err := opts.relink(target, system, res); done || err != nil {
				return res, err
			}
			opts.Loader.inputs = &inputs{}
		}
	}
	pkgs, err := loadFor(opts, dir, res)
	if err != nil {
		return res, err
	}
	// A native program that uses C stands on the C library (SPEC §14.2). Only
	// its packages say whether it does, so they are loaded again then.
	withC := !isNative || overC
	if freestanding {
		withC = !isNative
		if err := freestandingProgram(pkgs, res); err != nil {
			return res, err
		}
	}
	if !withC && !freestanding {
		if withC, err = usesC(pkgs); err != nil {
			return res, err
		}
		if withC && !isWindows && !hasFrameworks(target) {
			opts.Loader.Layer = LayerLibc
			res.Set, res.Diags = source.NewSet(), &source.Diagnostics{}
			if opts.made != nil {
				// The files of the other layer are no part of the program.
				*opts.made.inputs = inputs{}
			}
			if pkgs, err = loadFor(opts, dir, res); err != nil {
				return res, err
			}
		}
	}
	for _, p := range pkgs {
		checkAssembly(p, res)
	}
	if err := goOn(ctx); err != nil {
		return res, err
	}
	if res.Diags.Len() == 0 {
		checkVariadics(pkgs, res)
	}
	if res.Diags.Len() == 0 && !opts.Test {
		checkMain(pkgs[len(pkgs)-1], freestanding || opts.Lib != "", res.Diags)
		if opts.Lib != "" {
			checkLibrary(pkgs, res.Diags)
		}
	}
	if res.Diags.Len() > 0 {
		return res, nil
	}

	rules := opts.profileOf(pkgs)
	if opts.LTO && rules != "" {
		return res, errors.New(tagLTOStack, "-lto cannot supply stack evidence for the module safety profile", "profile", rules)
	}
	if rules != "" && opts.NoBoundsCheck {
		return res, errors.New(tagChecksRemoved, "the profile keeps the checks of the program (SP-5): -no-bounds-check is refused", "profile", rules, "package", pkgs[len(pkgs)-1].Source)
	}

	if isWindows && (rules != "" || opts.asksStack()) {
		return res, errors.New(TagNotImplemented, "how much stack the functions of Windows take is not known, and the safety profile (SP-3) and -stack need it: build for another target", "target", opts.Target)
	}

	opts.Timings.start(StageLower)
	lowered := make([]lower.Package, len(pkgs))
	for i, p := range pkgs {
		lowered[i] = lower.Package{Path: p.Path, Result: p.Result, Assembled: p.Assembled()}
	}
	lowerOpts := lower.Options{Rules: opts.Rules, NoBoundsCheck: opts.NoBoundsCheck, NoFate: opts.NoFate, Freestanding: freestanding, Library: opts.Lib != "", Files: fileNames(pkgs, res.Set)}
	lowerOpts.DarwinThreads = macNative && !withC
	lowerOpts.Sizes = opts.Loader.target(opts.Test).Sizes()
	// What the C compilers do with a sum of two vectors of signed numbers
	// depends on -fwrapv, which strict C is built without: there an operation
	// on a vector is a loop too (SPEC §22.11).
	lowerOpts.NoSIMD, lowerOpts.CPU, lowerOpts.Arch = opts.NoSIMD || opts.StrictC || isNative && opts.riscv64(), opts.CPU.All(), target.Processor
	lowerOpts.TypedSlices, lowerOpts.ShortNames = opts.StrictC, opts.StrictC
	if opts.project != nil || opts.units != nil {
		lowerOpts.GlobalPositions = map[*lower.Global]source.Pos{}
	}
	lowerOpts.Debug = opts.project != nil || opts.units != nil || opts.Debug && isNative // the names and types of the variables (SPEC §25.5)
	handled := !opts.Test && (freestanding || pkgs[len(pkgs)-1].Result.Pkg.PanicHandler() != nil)
	lowerOpts.Links, lowerOpts.Seal = rules != "" || handled || opts.asksStack() || opts.Flow != "", rules != "" && !opts.Test
	lowerOpts.NilChecks = rules != ""
	opts.whole(&lowerOpts)
	if opts.Test {
		lowerOpts.TestTags = TestTags(pkgs, res.Set)
		lowerOpts.Sites = opts.MemSites
		// With the address sanitizer, a report of a stale access is joined to
		// the history (SPEC §27.4).
		lowerOpts.Correlate = opts.MemSites && opts.Sanitize
		// The runtime keeps the runs of the tests (SPEC §28.3).
		lowerOpts.Evidence = opts.Loader.Evidence != nil
	}
	if opts.Counters {
		files, err := coverFiles(pkgs, res.Set, opts.Test, opts.CoverPkgs)
		if err != nil {
			return res, err
		}
		lowerOpts.CoverFiles = files
		lowerOpts.CoverDecisions = opts.CoverMode == CoverDecision || opts.CoverMode == CoverMCDC
		lowerOpts.CoverMCDC = opts.CoverMode == CoverMCDC
	}
	prog, err := lower.Lower(lowered, res.Set, res.Diags, lowerOpts)
	if err != nil {
		return res, err
	}
	if res.Diags.Len() > 0 {
		return res, nil
	}
	res.Sites = len(prog.Sites)
	opts.stop.at(stopLowered)
	if err := goOn(ctx); err != nil {
		return res, err
	}

	checkCalled(pkgs, prog, res)
	if freestanding && opts.Whole == "" {
		checkHooks(pkgs, prog, res)
	}
	if handled || rules != "" && !opts.Test {
		checked := opts.profiled(pkgs, prog, res.Set, freestanding)
		if handled {
			profile.CheckHandler(checked, res.Diags)
		}
		if rules != "" {
			profile.Check(checked, res.Diags)
		}
	}
	if res.Diags.Len() > 0 || opts.CheckOnly {
		return res, nil
	}
	if isNative {
		opts.Timings.start(StageGenerate)
	}
	added, err := assembleLibrary(opts, pkgs, prog, isNative, isNative && !withC && !freestanding, res)
	if err != nil || res.Diags.Len() > 0 {
		return res, err
	}
	if opts.project != nil {
		return res, opts.project.collect(opts, pkgs, prog, lowerOpts.GlobalPositions, added, res, target)
	}
	var ask *stackAsk
	if opts.asksStack() || opts.Flow != "" {
		ask = &stackAsk{program: opts.profiled(pkgs, prog, res.Set, freestanding), opts: opts, names: map[string]string{}, files: lowerOpts.Files}
	}
	// What a build leaves names the files by their place in the module, and not
	// as the diagnostics do, from where the compiler ran (SPEC §22.12).
	positions := writtenNames(pkgs, res.Set)
	var toCheck *handedOver
	if opts.Checked {
		if prog.Origin, err = opts.origin(pkgs, prog, positions, isNative, withC); err != nil {
			return res, err
		}
		if opts.units != nil {
			inputs, err := CProjectSources(pkgs, res.Set)
			if err != nil {
				return res, err
			}
			opts.units.checked = &checkedProject{}
			opts.units.checked.selectFiles(prog, positions, lowerOpts.GlobalPositions, inputs, pkgs, added, target, opts.Release)
		}
		if toCheck, prog, positions, err = throughFile(opts, prog, positions); err != nil {
			return res, err
		}
		defer toCheck.close()
		if opts.units != nil {
			opts.units.checked.hand, opts.units.checked.set = toCheck, positions
		}
	}
	// What the program is while it has no name yet.
	written := obj.TagExeWriteFailed
	if freestanding && (!isNative || opts.Entry == "") {
		written = obj.TagObjectWriteFailed
	}
	if isNative && (freestanding || !withC) {
		if freestanding {
			err = buildFreestanding(opts, pkgs, prog, added, ask, res)
		} else {
			err = buildNative(opts, pkgs, prog, added, ask, res)
		}
		if err != nil || res.Diags.Len() > 0 || opts.Stack {
			return res, err
		}
		if opts.Checked {
			if shown, err := toCheck.validate(opts, "-native", opts.out.Temp, res); err != nil || !shown {
				return res, err
			}
		}
		if err := ask.writeFlow(res); err != nil {
			return res, err
		}
		if err := opts.finish(written); err != nil {
			return res, err
		}
		if cached != nil {
			cached.store(opts.Output, opts.Loader.inputs)
		}
		return res, nil
	}
	cc, err := opts.compiler(target)
	if err != nil {
		return res, err
	}
	if err := opts.made.tool(cc.Path, "--version"); err != nil {
		return res, err
	}
	res.cc = filepath.Base(cc.Path)
	cc.Args = append(cc.Args, system...)
	if opts.Lib != "" && !target.isWasm() {
		// Every part of a library can be loaded at any address, also that of a
		// static one, which may become a part of a shared one.
		cc.Args = append(cc.Args, "-fPIC")
		if hasFrameworks(target) {
			// The clang of Apple makes a variable without a value a common one, which the
			// linker does not hide in the object of a static library (joinFlags).
			cc.Args = append(cc.Args, "-fno-common")
		}
	}
	work, err := os.MkdirTemp("", "varemara-build-")
	if err != nil {
		return res, errors.NewErr(TagWorkDirFailed, err)
	}
	defer func() { _ = os.RemoveAll(work) }()
	// TMPDIR may be a path from the current directory.
	if work, err = filepath.Abs(work); err != nil {
		return res, errors.NewErr(TagWorkDirFailed, err)
	}

	// Darwin records absolute object arguments literally. Pass the
	// physical spelling also used by -oso_prefix and dsymutil.
	if opts.units != nil && hasFrameworks(target) {
		if work, err = realDir(work); err != nil {
			return res, err
		}
	}
	if opts.LTO {
		if err := opts.probeLTO(cc, target, work); err != nil {
			return res, err
		}
	}
	var unit *obj.Unit // the program, natively
	if isNative {
		opts.Timings.start(StageGenerate)
		if unit, err = native.CompileUnitWith(prog, native.Options{ARM64: opts.arm64(), RISCV64: opts.riscv64(), Windows: isWindows, Darwin: hasFrameworks(target), CPU: opts.CPU, Checked: opts.Checked, Rules: opts.Rules, Facts: ask.native(), Debug: debugOf(opts, pkgs, res.Set)}); err != nil {
			return res, err
		}
		if ask.nativeDone(res) {
			return res, nil
		}
		opts.Timings.start(StageWrite)
	} else {
		opts.Timings.start(StageWriteC)
	}
	mode := opts.mode()
	var flags, srcs []string
	if opts.units != nil {
		driver := opts.units
		driver.cc, driver.work, driver.opts, driver.ask = cc, work, opts, ask
		driver.tree = cTree{lines: true}
		driver.adapters = map[string]cAdapter{}
		if err := driver.tree.collect(opts, pkgs, prog, lowerOpts.GlobalPositions, added, res, target); err != nil || res.Diags.Len() > 0 {
			return res, err
		}
		var done bool
		srcs, flags, done, err = driver.compile(res, rules != "")
		if err != nil || done {
			if opts.Checked && err != nil && ctx.Err() == nil && !opts.Stack {
				removeProgram(opts.Output)
			}
			return res, err
		}
		if opts.StrictC && opts.Keep != "" {
			if err := writeSymbols(opts.Keep, prog.Renamed); err != nil {
				return res, err
			}
			opts.made.keep(filepath.Join(opts.Keep, symbolsFile))
		}
	} else {
		crypto := mode == ModeRelease && hasCrypto(prog)
		apart := crypto && !opts.Checked // the validator reads one file
		texts := cgen.Options{Set: positions, CPU: opts.CPU.All(), StrictC: opts.StrictC, Checked: opts.Checked, Rules: opts.Rules, Sanitizer: sanitizerOf[mode], SymbolPrefix: symbolPrefix(target), Library: opts.Lib != "", Module: target.isWasm(), Names: ask.cNames()}
		if isWindows {
			texts.Taken, texts.Windows = windowsNames, true
			if opts.Lib == LibShared {
				for _, fn := range exportedFuncs(pkgs) {
					texts.Shown = append(texts.Shown, fn.Export())
				}
			}
		}
		srcs, err = writeParts(work, prog, unit, apart, texts, target)
		if err != nil {
			return res, err
		}
		if opts.Keep != "" {
			kept, err := writeParts(opts.Keep, prog, unit, apart, texts, target)
			if err != nil {
				return res, err
			}
			opts.made.keep(kept...)
			if opts.StrictC {
				if err := writeSymbols(opts.Keep, prog.Renamed); err != nil {
					return res, err
				}
				opts.made.keep(filepath.Join(opts.Keep, symbolsFile))
			}
		}

		if target.System == systemAndroid {
			files, err := opts.writeAndroidLog(work)
			if err != nil {
				return res, err
			}
			srcs = append(srcs, files...)
		}

		if opts.Checked && !opts.Stack {
			what := "-c"
			if isNative {
				what, res.linkedBy = "-native", cc.Path
			}
			if shown, err := toCheck.validate(opts, what, srcs[0], res); err != nil || !shown {
				return res, err
			}
		}

		opts.Timings.start(StageCompileC)
		if freestanding {
			assembled, err := writeAssembly(work, append(assembly(pkgs), added.calls...), target)
			if err != nil {
				return res, err
			}
			opts.Profile = rules // the one of vare.mod too
			if err := freestandingC(cc, mode, work, opts, srcs, assembled, crypto && !apart, ask, res); err != nil || res.Diags.Len() > 0 || opts.Stack {
				return res, err
			}
			if err := ask.writeFlow(res); err != nil {
				return res, err
			}
			return res, opts.finish(written)
		}
		cfiles, err := cFiles(pkgs)
		if err != nil {
			return res, err
		}
		linkFlags, err := linkFlags(pkgs, res.Set, hasFrameworks(target))
		if err != nil {
			return res, err
		}

		// What the packages use of C (SPEC §14): the headers first, since a
		// declaration that does not fit one is a mistake of the program.
		objects, err := buildGlue(ctx, cc, mode, work, opts.Keep, pkgs, res.Diags, opts.made)
		if err != nil || res.Diags.Len() > 0 {
			return res, err
		}
		compiled, err := opts.compileC(cc, mode, profiles(prog), work, cfiles, pkgs)
		if err != nil {
			return res, err
		}
		assembled, err := writeAssembly(work, append(assembly(pkgs), added.calls...), target)
		if err != nil {
			return res, err
		}
		compiled = append(compiled, assembled...)
		srcs = append(append(append(srcs, objects...), compiled...), linkFlags...)
		// What the native backend wrote has its own debug information; the C of
		// the program beside it is the glue that the compiler wrote, which has
		// none, and the files of the packages, which are compiled one by one.
		flags = append(opts.ccFlags(cc, mode, opts.Debug && !isNative), prefixMap(work, "."))
		if profiles(prog) {
			// The handler of the profile walks the frames, each of which holds
			// the address of the frame of its caller (SPEC §25.6).
			flags = append(flags, framePointerFlag)
		}
		if isWindows {
			flags = windowsFlags(cc, flags)
			srcs = append(srcs, importFlags(prog)...)
		}
		if opts.CPU != 0 && !target.isWasm() {
			object, err := compileCheck(ctx, cc, work, opts.Keep, flags, opts.CPU)
			if err != nil {
				return res, err
			}
			if opts.Keep != "" {
				opts.made.keep(filepath.Join(opts.Keep, checkFile))
			}
			srcs = append(srcs, object)
			flags = append(flags, cpuFlags(opts.CPU, target.Processor, hasFrameworks(target))...)
		}
		if rules != "" || opts.asksStack() {
			flags = append(flags, stackFlags(cc, bindFlag(target))...)
		}
		if crypto && !apart {
			flags = cryptoFlags(flags)
		}
		if !isNative {
			var done bool
			if srcs, done, err = ask.throughC(cc, work, flags, srcs, res); err != nil || done {
				return res, err
			}
		}
		if srcs, err = compileCrypto(ctx, cc, work, flags, srcs); err != nil {
			return res, err
		}
	}
	if opts.units != nil {
		// The driver resolves implicit libraries, SDK stubs and linker
		// scripts. Always link the actual ordered inputs, even on all hits.
		opts.Timings.start(StageLink)
	}
	var symbols macSymbols
	var beside []besideFile
	defer func() {
		for _, b := range beside {
			b.Discard()
		}
	}()
	if target.isWasm() {
		var script *Output
		script, err = linkModule(opts, cc, work, flags, srcs, pkgs)
		beside = []besideFile{{script, TagHostWriteFailed}}
	} else if opts.Lib != "" {
		if isWindows && opts.Lib == LibShared {
			imports := NewOutput(importLibraryOf(opts.Output))
			beside = append(beside, besideFile{imports, TagOutputWriteFailed})
			if info, err := os.Lstat(imports.Name); err == nil && info.IsDir() {
				return res, errors.New(TagOutputWriteFailed, "the import library has the name of a directory", "file", imports.Name)
			}
			flags = append(flags, "-Xlinker", "--out-implib", "-Xlinker", imports.Temp)
			opts.made.keep(imports.Name)
		}
		var header *Output
		header, symbols, err = linkLibrary(opts, cc, target, work, flags, srcs, pkgs)
		defer symbols.discard()
		beside = append(beside, besideFile{header, TagHeaderWriteFailed})
		if err == nil && isWindows && opts.Lib == LibShared {
			err = withoutTimes(beside[0].Temp)
		}
		if ask != nil && opts.Lib == LibStatic {
			ask.object = libraryObject(opts, work)
		}
	} else if isWindows {
		err = linkWindows(ctx, work, cc, flags, srcs, opts.out.Temp)
	} else {
		symbols, err = opts.linkHosted(cc, target, work, flags, srcs, len(prog.Counters) != 0)
		defer symbols.discard()
	}
	if err != nil {
		return res, err
	}
	if err := ask.writeFlow(res); err != nil {
		return res, err
	}
	if err := opts.finish(written); err != nil {
		return res, err
	}
	if err := symbols.commit(); err != nil {
		return res, err
	}
	for _, b := range beside {
		if err := b.Commit(b.tag); err != nil {
			return res, err
		}
	}
	return res, nil
}

func (o *Options) linkHosted(cc Compiler, target Target, work string, flags, srcs []string, counters bool) (macSymbols, error) {
	if hasFrameworks(target) {
		size := darwinStackSize(o.mode() == ModeSanitize, o.StrictC || o.Checked || counters)
		return o.linkMac(cc, work, flags, mainStackFlags(size), srcs)
	}
	return macSymbols{}, RunCC(o.context(), work, cc, flags, srcs, o.out.Temp, work)
}

// A besideFile is a file that a build leaves beside its output (the header of a library, its
// import library, the script of a page; nil for none), with the tag of the error when it
// cannot get its name.
type besideFile struct {
	*Output
	tag string
}

// finish gives the program its name, which is the last thing that a build does.
// It fails with Stopped, with OutputIsDirectory, and with the tag when it cannot.
func (o *Options) finish(tag string) error {
	o.stop.at(stopWritten)
	if err := goOn(o.context()); err != nil {
		return err
	}
	if info, err := os.Lstat(o.Output); err == nil && info.IsDir() {
		return errors.New(TagOutputIsDirectory, "the output is a directory: a program is written as a file", "file", o.Output)
	}
	return o.out.Commit(tag)
}

// mode returns how the C of the program is built.
func (o *Options) mode() string {
	switch {
	case o.Threads:
		return ModeThreads
	case o.Sanitize:
		return ModeSanitize
	case o.Release:
		return ModeRelease
	}
	return ModePlain
}

// sanitizerOf has the sanitizer that each way of building the C has.
var sanitizerOf = map[string]cgen.Sanitizer{ModeSanitize: cgen.Address, ModeThreads: cgen.Thread}

// symbolPrefix returns what the object files of the target have in front of the
// names of C (cgen.Options.SymbolPrefix).
func symbolPrefix(target Target) string {
	if hasFrameworks(target) {
		return "_"
	}
	return ""
}

// isMac reports whether the target is macOS.
func isMac(target Target) bool { return target.System == "darwin" }

// hasCrypto reports whether the program has a function of a package under
// std/crypto.
func hasCrypto(prog *lower.Program) bool {
	return slices.ContainsFunc(prog.Funcs, cgen.IsCrypto)
}

// loadFor loads the packages of the program, or of the tests of a package.
func loadFor(opts Options, dir string, res *Result) ([]*Package, error) {
	if opts.Test {
		return opts.Loader.LoadTest(dir, res.Set, res.Diags)
	}
	return opts.Loader.LoadProgram(dir, res.Set, res.Diags)
}

// checkMain reports a package that cannot be a program (SPEC §4.1): the
// package main has the function main, without parameters and results.
func checkMain(p *Package, noMain bool, diags *source.Diagnostics) {
	if len(p.Files) == 0 || p.Result == nil {
		return
	}
	if p.Name != "main" {
		diags.Add(p.Files[0].Name.Pos(), "package %s is not a program: a program is the package main", p.Name)
		return
	}
	if noMain {
		return // it has no function main (freestandingProgram, checkLibrary)
	}
	fn, _ := p.Result.Pkg.Scope().Lookup("main").(*types.Func)
	if fn == nil {
		diags.Add(p.Files[0].Name.Pos(), "function main is undeclared in the main package")
		return
	}
	if sig := fn.Signature(); sig.Params().Len() != 0 || sig.Results().Len() != 0 || sig.Cant() {
		diags.Add(fn.Pos(), "func main must have no arguments and no return values")
	}
}

// fileNames returns how the program names each of its files (SPEC
// §9.3), by the name the file has in the set: the import path of its
// package in the module, or "std/" and its path in the standard library,
// then the name of the file. Unlike the name in the set, which
// diagnostics show, it does not depend on where the compiler ran.
func fileNames(pkgs []*Package, set *source.Set) map[string]string {
	names := map[string]string{}
	for _, p := range pkgs {
		for _, f := range p.Files {
			name := set.Position(f.FileStart).File
			if name == "" {
				continue
			}
			names[name] = path.Join(p.Source, filepath.Base(name))
		}
	}
	return names
}

// coverFiles returns the files whose statements get counters (lower.Options.
// CoverFiles): in the program of a test the files of the package under test
// that are no test files, in any other the files of the packages that are not
// the library's, test files being none of them; and in both the files of the
// packages that more names (-coverpkg), but for the files of the package
// runtime that keep the counters (runtimeCoverFiles). A path of more that
// names no package of the program fails with CoverPackageNotInProgram.
func coverFiles(pkgs []*Package, set *source.Set, test bool, more []string) (map[string]bool, error) {
	named := map[string]bool{}
	for _, path := range more {
		named[path] = false
	}
	files := map[string]bool{}
	for _, p := range pkgs {
		if _, ok := named[p.Path]; ok {
			named[p.Path] = true
		} else if test && !p.Tested || !test && (p.Std || p.Path == lower.RuntimePath) {
			continue
		}
		for _, f := range p.Files {
			name := set.Position(f.FileStart).File
			if name == "" || strings.HasSuffix(name, TestSuffix) || strings.HasSuffix(name, TestMainFile) {
				continue
			}
			if p.Path == lower.RuntimePath && runtimeCoverFiles[filepath.Base(name)] {
				continue
			}
			files[name] = true
		}
	}
	for _, path := range more {
		if !named[path] {
			return nil, errors.New(TagCoverPackageNotInProgram, "-coverpkg names a package that the program does not have", "package", path)
		}
	}
	return files, nil
}

// runtimeCoverFiles are the files of the package runtime whose functions keep
// and write the counters of statements: they get none (SPEC §22.3).
var runtimeCoverFiles = map[string]bool{"cover.vare": true, "cover_hosted.vare": true}

// debugOf returns what the native backend is asked for when the build has
// debug information, or nil. The names of the files are those of a trace
// (SPEC §9.3), which are the same wherever the compiler ran (SPEC §22.12).
func debugOf(opts Options, pkgs []*Package, set *source.Set) *native.Debug {
	if !opts.Debug {
		return nil
	}
	names := debugNames(pkgs, set)
	d := &native.Debug{Producer: producer, Position: func(p source.Pos) (string, int) {
		at := set.Position(p)
		file, ok := names[at.File]
		if !ok {
			return "", 0
		}
		return file, at.Line
	}}
	if root := pkgs[len(pkgs)-1]; len(root.Files) > 0 {
		d.Name = names[set.Position(root.Files[0].FileStart).File]
	}
	return d
}

// producer is what the debug information says wrote the program.
const producer = "varemara"

// debugNames returns the name that the debug information gives each file of
// the program, by its name in the set: for a file of the module of the program
// its place in the module, `cmd/brake/filter.vare`, so that a debugger that is
// started in the directory of the module finds it; for one of another module
// its place behind the path of that module, since two modules may have a file
// `log.vare`; for one of the standard library `std/` and its path. The name does
// not depend on where the compiler ran or on the name of the module (SPEC
// §22.12).
func debugNames(pkgs []*Package, set *source.Set) map[string]string {
	names := map[string]string{}
	own := ownModule(pkgs)
	for _, p := range pkgs {
		dir := placeOf(p, own)
		for _, f := range p.Files {
			if name := set.Position(f.FileStart).File; name != "" {
				names[name] = path.Join(dir, filepath.Base(name))
			}
		}
	}
	return names
}

// ownModule returns the path of the module of the program, or of the package
// under test of a test program; "" for one of the standard library.
func ownModule(pkgs []*Package) string {
	for _, p := range pkgs {
		if p.Tested {
			return p.Module
		}
	}
	if len(pkgs) == 0 {
		return ""
	}
	return pkgs[len(pkgs)-1].Module
}

// placeOf returns the directory of the package as debugNames has it, with own
// the module of the program: "" for the package at the root of that module.
func placeOf(p *Package, own string) string {
	if rest, ok := strings.CutPrefix(p.Source, own); ok && own != "" && !p.Std && (rest == "" || rest[0] == '/') {
		return strings.TrimPrefix(rest, "/")
	}
	return p.Source
}

// writtenNames returns the set with the names that a build writes for its files:
// those of debugNames, for the assembly files of a package too, and for a file
// that belongs to no package (vare.mod, vare.sum) its name without a directory.
func writtenNames(pkgs []*Package, set *source.Set) *source.Set {
	names := debugNames(pkgs, set)
	places := map[string]string{} // the place of a package, by the directory of its files in the set
	for name, written := range names {
		places[filepath.Dir(name)] = path.Dir(written)
	}
	return set.Renamed(func(name string) string {
		if written, ok := names[name]; ok {
			return written
		}
		if place, ok := places[filepath.Dir(name)]; ok && filepath.Ext(name) == asmExt {
			return path.Join(place, filepath.Base(name))
		}
		if strings.HasPrefix(name, StdModule+"/") {
			return name
		}
		return filepath.Base(name)
	})
}

// writeParts writes the files of the program for the C compiler into dir: the
// object file unit, or the program as C when there is none.
func writeParts(dir string, prog *lower.Program, unit *obj.Unit, apart bool, opts cgen.Options, target Target) ([]string, error) {
	if unit != nil {
		return writeObject(dir, unit, prog, opts, target)
	}
	return writeC(dir, prog, apart, opts)
}

// cryptoFile is the file of C with the functions of the packages under
// std/crypto, in a release.
const cryptoFile = "crypto.c"

// writeC writes the program as C into the directory dir, which it makes
// when it is not there: the file program.c; with apart the functions of
// std/crypto in a second file, crypto.c, for the flags of cryptoFlags; and for
// a program that starts threads the file threads.c, the part of the layer to
// the system that is written in C (SPEC §16.6). opts are those of every file; it
// chooses the parts. It returns the files, for the C compiler.
func writeC(dir string, prog *lower.Program, apart bool, opts cgen.Options) ([]string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, errors.NewErr(TagCWriteFailed, err).SetMetadata("file", filepath.Join(dir, "program.c"))
	}
	type part struct {
		name string
		opts cgen.Options
	}
	main := opts
	main.Main = prog.Start != nil
	parts := []part{{"program.c", main}}
	if apart {
		main.Part, opts.Part = cgen.Main, cgen.Crypto
		parts = []part{{"program.c", main}, {cryptoFile, opts}}
	}
	var srcs []string
	for _, p := range parts {
		name := filepath.Join(dir, p.name)
		if err := generate(name, prog, p.opts); err != nil {
			return nil, err
		}
		srcs = append(srcs, name)
	}
	if prog.Thread != nil {
		threads := filepath.Join(dir, "threads.c")
		text := cgen.Threads
		if opts.StrictC {
			text = cgen.StrictThreads(prog)
		}
		if size := darwinStackSize(opts.Sanitizer == cgen.Address, opts.StrictC || opts.Checked || len(prog.Counters) != 0); opts.SymbolPrefix != "" && size != 0 {
			text = cgen.WithThreadStack(text, size)
		}
		if err := writeText(TagThreadsWriteFailed, threads, []byte(text)); err != nil {
			return nil, err
		}
		srcs = append(srcs, threads)
	}
	return srcs, nil
}

// symbolsFile is the file beside the C of -strict-c that has the symbols with a
// number in front (SPEC §22.11, SC-12).
const symbolsFile = "symbols.tsv"

// writeSymbols writes symbolsFile into dir: a line for each symbol, the name in
// the C and the one without its number.
func writeSymbols(dir string, renamed []lower.Renamed) error {
	text := "name\tsymbol\n"
	for _, r := range renamed {
		text += r.Symbol + "\t" + r.Was + "\n"
	}
	return writeText(TagSymbolsWriteFailed, filepath.Join(dir, symbolsFile), []byte(text))
}

// generate writes one file of C of the program.
func generate(name string, prog *lower.Program, opts cgen.Options) error {
	return WriteFile(TagCWriteFailed, name, 0o644, func(w io.Writer) error { return cgen.Generate(w, prog, opts) })
}

const (
	// TagNotImplemented is the tag of the error of Build for a backend or
	// a target that a later milestone brings.
	TagNotImplemented = "NotImplemented"
	// TagWorkDirFailed is the tag of the error of Build when it cannot
	// make its work directory.
	TagWorkDirFailed = "WorkDirFailed"
	// TagCWriteFailed is the tag of the error of Build when it cannot
	// write the C of the program.
	TagCWriteFailed = "CWriteFailed"
	// TagThreadsWriteFailed is the tag of the error of Build when it
	// cannot write the C file that a program with threads is built with.
	TagThreadsWriteFailed = "ThreadsWriteFailed"
	// CoverDecision is the value of Options.CoverMode of a program that
	// counts its decisions too (SPEC §22.3).
	CoverDecision = "decision"
	// CoverMCDC is the value of Options.CoverMode of a program that records
	// the ways through its decisions too (SPEC §22.3).
	CoverMCDC = "mcdc"
	// TagCoverPackageNotInProgram is the tag of the error of Build when
	// -coverpkg names a package that the program does not have.
	TagCoverPackageNotInProgram = "CoverPackageNotInProgram"
	// TagSymbolsWriteFailed is the tag of the error of Build when it
	// cannot write the file symbols.tsv beside the C of -strict-c.
	TagSymbolsWriteFailed = "SymbolsWriteFailed"
)
