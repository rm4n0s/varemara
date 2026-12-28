package build

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/cgen"
	"github.com/rm4n0s/varemara/internal/cpu"
	"github.com/rm4n0s/varemara/internal/lower"
)

// maxCCOutput is how much of what the C compiler printed an error keeps.
const maxCCOutput = 4096

// FindCC returns the C compiler to run: the one asked for, else the one
// that the environment variable CC names, else gcc, else clang. It fails
// with the tag CCNotFound when that program is not on the machine.
func FindCC(asked string) (string, error) {
	candidates := []string{"gcc", "clang"}
	switch {
	case asked != "":
		candidates = []string{asked}
	case os.Getenv("CC") != "":
		candidates = []string{os.Getenv("CC")}
	}
	for _, name := range candidates {
		if path, err := exec.LookPath(name); err == nil {
			// It runs in another directory than the compiler (RunCC).
			if path, err = filepath.Abs(path); err == nil {
				return path, nil
			}
		}
	}
	return "", errors.New(TagCCNotFound, "no C compiler found: the C backend needs gcc or clang, and so does a program that uses C (SPEC §14.2, §16.3)", "tried", candidates)
}

// A Compiler is a C compiler as a build calls it.
type Compiler struct {
	Path string
	Args []string // what every call has first: the target and the sysroot of a build for another machine (Options.compiler)

	Module bool // it writes modules of WebAssembly, which have one thread
}

// command returns the command that calls the compiler with the arguments.
func (cc Compiler) command(args ...string) *exec.Cmd {
	return exec.Command(cc.Path, slices.Concat(cc.Args, args)...)
}

// tool is command for runTool.
func (cc Compiler) tool(ctx context.Context, args ...string) *exec.Cmd {
	return tool(ctx, cc.Path, slices.Concat(cc.Args, args)...)
}

// The ways to build the C of a program (SPEC §16.1).
const (
	ModePlain    = "plain"    // -O0 -g: built fast, for a debugger
	ModeRelease  = "release"  // -O2: the optimizer of the C compiler
	ModeSanitize = "sanitize" // the address and undefined-behaviour sanitizers
	ModeThreads  = "threads"  // the thread sanitizer: two threads that use the same memory without a lock
)

// CCFlags returns the flags for the C compiler cc in the mode given: the
// flags of cgen.Flags, -pthread for the programs that start threads (SPEC
// §12), then those of the mode. The thread sanitizer cannot be used with
// the one of addresses, so it is a mode of its own, and its finding is a
// report and the exit code 66. With the other sanitizers, a
// finding ends the program. Where the compiler cannot link the library of
// -fsanitize=undefined (gcc without libubsan), those checks are built as
// traps, which need no library: a finding is then an illegal instruction
// in place of a report.
//
// The sanitizers get -g1, the lines without the variables, whether or not the
// build is asked for debug information (SPEC §25.5): that is what a report
// shows, and with -g the C compiler works for minutes on where each variable
// of a long function is after the optimizer (the tests of fmt through clang
// with -sanitize: 84 seconds with -g1 and 347 with -g, on a busy machine;
// the review of M43, finding 7).
//
// Every build with the optimizer has -fno-trapping-math where the compiler
// knows the flag (noTrappingMath).
//
// A release is built without the pass of gcc that looks for loops which
// work out a CRC, where the compiler has it: gcc 16.2 makes a function that
// stops with an illegal instruction of the usual loop that fills the table
// of one (testdata/run/11.24-crc-loop).
func CCFlags(cc, mode string) []string {
	return ccFlags(Compiler{Path: cc}, mode, mode == ModePlain || mode == "", false)
}

// ccFlags returns the flags for the C that the options ask for.
func (o Options) ccFlags(cc Compiler, mode string, debug bool) []string {
	flags := ccFlags(cc, mode, debug, o.StrictC)
	if o.Checked {
		flags = append(flags, cgen.CheckedWarnings()...)
	}
	return flags
}

// ccFlags is CCFlags for a build with or without debug information (SPEC
// §25.5): the flag -g, with the lines of the Varemara source that the
// directives #line give. A sanitizer needs the lines for its reports, so a
// build with it has them whichever is asked, and never the whole -g, which
// costs the C compiler several times as long. With strict they are the flags
// for the C of -strict-c (SPEC §22.11).
func ccFlags(cc Compiler, mode string, debug, strict bool) []string {
	flags := cgen.Flags(strict)
	if !cc.Module {
		flags = append(flags, "-pthread")
	}
	if strict {
		if takesFlag(cc, noFiniteLoops) {
			flags = append(flags, noFiniteLoops)
		}
		optimized := mode != ModePlain && mode != ""
		flags = append(flags, cgen.StrictWarnings(optimized)...)
		if optimized && takesFlag(cc, noSingleCallers) {
			flags = append(flags, noSingleCallers)
		}
	}
	if mode == ModeRelease || mode == ModeThreads || mode == ModeSanitize {
		// Every build with the optimizer of the C compiler.
		if takesFlag(cc, noTrappingMath) {
			flags = append(flags, noTrappingMath)
		}
	}
	switch mode {
	case ModeRelease:
		flags = append(flags, "-O2")
		if takesFlag(cc, noCRCLoops) {
			flags = append(flags, noCRCLoops)
		}
		return append(flags, cDebug(debug)...)
	case ModeThreads:
		return append(flags, "-O1", "-g1", "-fsanitize=thread", "-fno-omit-frame-pointer")
	case ModeSanitize:
		flags = append(flags, "-O1", "-g1", "-fsanitize=address,undefined", "-fno-omit-frame-pointer", "-fno-sanitize-recover=all")
		if !linksUBSan(cc) {
			flags = append(flags, "-fsanitize-trap=undefined")
		}
		return flags
	}
	return append(append(flags, "-O0"), cDebug(debug)...)
}

// cDebug returns the flags of the C compiler for debug information.
func cDebug(debug bool) []string {
	if !debug {
		return nil
	}
	return []string{"-g"}
}

// cryptoFlags returns the flags for the file crypto.c, the functions of the
// packages under std/crypto in a release (SPEC §16.5): those of the rest of
// the program, with -O1 in place of -O2 and without the passes that write
// vectors. The code of those packages has no branch and no index that depends
// on a secret. No flag of a C compiler promises that the machine code has
// none either, but the passes of -O2 are the ones that look for conditions
// in a calculation and turn it into jumps.
func cryptoFlags(flags []string) []string {
	var out []string
	for _, f := range flags {
		if f == "-O2" {
			f = "-O1"
		}
		out = append(out, f)
	}
	return append(out, "-fno-tree-vectorize", "-fno-tree-slp-vectorize")
}

// compileCrypto compiles the file crypto.c of srcs, when it is there, into an
// object file in work with the flags of cryptoFlags, and returns srcs with
// that object in its place.
func compileCrypto(ctx context.Context, cc Compiler, work string, flags, srcs []string) ([]string, error) {
	i := slices.IndexFunc(srcs, func(s string) bool { return s == filepath.Join(work, cryptoFile) })
	if i < 0 {
		return srcs, nil
	}
	object := filepath.Join(work, "crypto.o")
	if err := RunCC(ctx, work, cc, append(cryptoFlags(flags), "-c"), srcs[i:i+1], object, work); err != nil {
		return nil, err
	}
	out := slices.Clone(srcs)
	out[i] = object
	return out, nil
}

// cpuFlags returns the flags with which a C compiler for the architecture
// given may use the instructions of f everywhere (SPEC §5.4, -cpu). For macOS on
// arm64 there are none: clang builds for the first processor of Apple there,
// which has every feature of f, and -march=armv8-a would take away what it has
// besides (the products of vectors, SHA-3).
func cpuFlags(f cpu.Features, arch string, mac bool) []string {
	f = f.On(arch)
	if f == 0 {
		return nil
	}
	if arch == "arm64" {
		if mac {
			return nil
		}
		flag := "-march=armv8-a"
		if f&(cpu.AES|cpu.PMULL) != 0 {
			flag += "+aes"
		}
		if f&cpu.SHA2 != 0 {
			flag += "+sha2"
		}
		return []string{flag}
	}
	var flags []string
	for _, name := range f.Names() {
		flags = append(flags, "-m"+name)
	}
	return flags
}

// checkFile is the file of C that ends a program built with -cpu on a
// processor without the features.
const checkFile = "cpu.c"

// compileCheck writes the file checkFile into work, and into keep when that is
// a directory, and compiles it with the flags given, which are without those
// of cpuFlags: what it checks is not used in it. The file has no names of a
// program, and the headers of MinGW that it includes want errno.
func compileCheck(ctx context.Context, cc Compiler, work, keep string, flags []string, f cpu.Features) (string, error) {
	text := []byte(cgen.CPUCheck(f))
	src := filepath.Join(work, checkFile)
	for _, dir := range []string{keep, work} {
		if dir == "" {
			continue
		}
		if err := writeText(TagCheckWriteFailed, filepath.Join(dir, checkFile), text); err != nil {
			return "", err
		}
	}
	object := filepath.Join(work, "cpu.o")
	flags = slices.DeleteFunc(slices.Clone(flags), func(f string) bool { return f == noErrnoMacro })
	return object, RunCC(ctx, work, cc, append(flags, "-c"), []string{src}, object, work)
}

// TagCheckWriteFailed is the tag of the error of Build when it cannot write
// the C file that looks at the processor, for a program built with -cpu.
const TagCheckWriteFailed = "CheckWriteFailed"

// noFiniteLoops says that a loop may be one that never ends (exception E-14 of
// strict C). gcc knows it from 10 on and clang from 12 on.
const noFiniteLoops = "-fno-finite-loops"

// noCRCLoops turns off the pass -foptimize-crc of gcc, which is a part of
// -O2 from gcc 15 on. clang and an older gcc do not know the flag.
const noCRCLoops = "-fno-optimize-crc"

// noTrappingMath says that an operation on floats raises nothing that the
// program could see, which is so: the language has no such thing. It is what
// clang takes for granted. gcc does not, and gcc 16.2 with its optimizer then
// takes the answer of a comparison of floats from an earlier comparison of the
// same two as if no NaN were there: after "if a < b" it has "!(a >= b)" false
// for a NaN (testdata/run/30.10-nan-after-compare, QUESTIONS 1717). With the
// flag it knows the comparisons that are true for a NaN, and works with them.
const noTrappingMath = "-fno-trapping-math"

// noSingleCallers keeps gcc from putting a function with one caller into it.
// Every function of strict C is static, so gcc knows who calls it, and a
// function that calls itself through others would have the frames of all of them
// at every level: 3,552 bytes for vare/parser.parseStmt in place of 224, under
// the sanitizer. clang does not know the flag.
const noSingleCallers = "-fno-inline-functions-called-once"

// takesFlag reports whether cc knows the flag, and says nothing about it. A
// compiler that cannot be asked does not get it.
func takesFlag(cc Compiler, flag string) bool {
	return cc.command("-Werror", flag, "-E", "-x", "c", os.DevNull).Run() == nil
}

// linksUBSan reports whether cc can link a program with
// -fsanitize=undefined. A compiler that cannot be asked counts as one that
// can: its own error is clearer than a guess.
func linksUBSan(cc Compiler) bool {
	dir, err := os.MkdirTemp("", "varemara-probe-")
	if err != nil {
		return true
	}
	defer func() { _ = os.RemoveAll(dir) }()
	src := filepath.Join(dir, "probe.c")
	if err := os.WriteFile(src, []byte("int main(void) { return 0; }\n"), 0o600); err != nil {
		return true
	}
	return cc.command("-fsanitize=undefined", "-o", filepath.Join(dir, "probe"), src).Run() == nil
}

// framePointerFlag is the flag with which the C compiler keeps the frame
// pointer of every function: a program that profiles itself (CPU profile, SPEC
// §25.6) finds the callers of the function that a sample is in by it.
const framePointerFlag = "-fno-omit-frame-pointer"

// profilesSymbol is the symbol of runtime.ProfileStart, the function that a
// program that profiles itself reaches.
const profilesSymbol = lower.RuntimePath + "_ProfileStart"

// profiles reports whether the program reaches runtime.ProfileStart, and so
// has to be built with the frame pointer.
func profiles(prog *lower.Program) bool {
	return slices.ContainsFunc(prog.Funcs, func(f *lower.Func) bool { return f.Symbol == profilesSymbol })
}

// sanitizers returns the flags of CCFlags that a file of C which a
// package brings is compiled with too: the sanitizers of the mode.
func sanitizers(cc Compiler, mode string) []string {
	switch mode {
	case ModeThreads:
		return []string{"-g1", "-fsanitize=thread", "-fno-omit-frame-pointer"}
	case ModeSanitize:
		flags := []string{"-g1", "-fsanitize=address,undefined", "-fno-omit-frame-pointer", "-fno-sanitize-recover=all"}
		if !linksUBSan(cc) {
			flags = append(flags, "-fsanitize-trap=undefined")
		}
		return flags
	}
	return nil
}

// RunCC runs the C compiler cc with the flags on the files srcs, which
// may have flags for the linker behind them, and writes the program out. The
// compiler runs in the directory dir, the one of the sources, whose name it may
// write into the program (prefixMap); a file there is named without it, since a
// sanitizer writes the name of a source as it was given, and any other file from
// the root of the disk.
//
// What the C compiler writes among the temporary files goes into the directory work.
//
// It fails with the tag CCFailed when the compiler does, with what it printed in
// the metadata "output", cut to 4 KB, and with WorkDirFailed when the directory of
// the process is not known.
func RunCC(ctx context.Context, dir string, cc Compiler, flags []string, srcs []string, out, work string) error {
	args := append([]string{}, flags...)
	named := append([]string{"-o", out}, srcs...)
	for i, file := range named {
		lib, isLib := strings.CutPrefix(file, "-L")
		// The word behind -framework is a name, and no file.
		if !isLib && (strings.HasPrefix(file, "-") || i > 0 && named[i-1] == "-framework") {
			args = append(args, file)
			continue
		}
		abs, err := filepath.Abs(lib)
		if err != nil {
			return errors.NewErr(TagWorkDirFailed, err).SetMetadata("file", file)
		}
		switch {
		case isLib:
			abs = "-L" + abs
		case filepath.Dir(abs) == dir:
			abs = "./" + filepath.Base(abs)
		}
		args = append(args, abs)
	}
	cmd := cc.tool(ctx, args...)
	cmd.Dir = dir
	cmd.Env = ccEnv(cmd, work)
	text, err := toolSaid(ctx, cmd)
	if stopped := goOn(ctx); stopped != nil {
		return stopped
	}
	if err != nil {
		if len(text) > maxCCOutput {
			text = text[:maxCCOutput] + "\n[cut]"
		}
		return errors.NewErr(TagCCFailed, err).SetMetadata("cc", cc.Path, "output", text)
	}
	if info, err := os.Stat(out); err != nil || info.Mode().IsRegular() && info.Size() == 0 {
		return errors.New(TagCCFailed, "the C compiler says that all is well and has written nothing", "cc", cc.Path)
	}
	return nil
}

// ccEnv is the environment of a C compiler that writes its temporary files into
// the directory work, where they go with everything else that a build leaves
// when a signal ends it (SPEC §16.1): a C compiler that a signal ends has no
// time to remove its own, or does so when this process has ended.
// cmd is the command that gets it, with its directory.
func ccEnv(cmd *exec.Cmd, work string) []string {
	return append(cmd.Environ(), "TMPDIR="+work)
}

const (
	// TagCCNotFound is the tag of the error of FindCC.
	TagCCNotFound = "CCNotFound"
	// TagCCFailed is the tag of the error of RunCC.
	TagCCFailed = "CCFailed"
	// TagObjectOfOtherMachine is the tag of the error for a C compiler that
	// writes the object file of a freestanding program for another machine.
	TagObjectOfOtherMachine = "ObjectOfOtherMachine"
)

// prefixMap returns the flag with which the C compiler writes the name to in the
// place of the directory dir, in the debug information and in __FILE__ (SPEC
// §22.12). The work directory of a build is "." there.
func prefixMap(dir, to string) string { return "-ffile-prefix-map=" + dir + "=" + to }
