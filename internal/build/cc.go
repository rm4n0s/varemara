package build

import (
	"os"
	"os/exec"
	"path/filepath"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/cgen"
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
			return path, nil
		}
	}
	return "", errors.New(TagCCNotFound, "no C compiler found: the C backend needs gcc or clang, and so does a program that uses C (SPEC §14.2, §16.3)", "tried", candidates)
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
// The sanitizers get -g1, the lines without the variables: that is what a
// report shows, and with -g clang works for minutes on where each variable
// of a long function is after the optimizer (105 seconds for the tests of
// fmt, 17 with -g1).
//
// A release is built without the pass of gcc that looks for loops which
// work out a CRC, where the compiler has it: gcc 16.2 makes a function that
// stops with an illegal instruction of the usual loop that fills the table
// of one (testdata/run/11.24-crc-loop).
func CCFlags(cc, mode string) []string {
	flags := append(cgen.Flags(), "-pthread")
	switch mode {
	case ModeRelease:
		flags = append(flags, "-O2")
		if takesFlag(cc, noCRCLoops) {
			flags = append(flags, noCRCLoops)
		}
		return flags
	case ModeThreads:
		return append(flags, "-O1", "-g1", "-fsanitize=thread", "-fno-omit-frame-pointer")
	case ModeSanitize:
		flags = append(flags, "-O1", "-g1", "-fsanitize=address,undefined", "-fno-omit-frame-pointer", "-fno-sanitize-recover=all")
		if !linksUBSan(cc) {
			flags = append(flags, "-fsanitize-trap=undefined")
		}
		return flags
	}
	return append(flags, "-O0", "-g")
}

// noCRCLoops turns off the pass -foptimize-crc of gcc, which is a part of
// -O2 from gcc 15 on. clang and an older gcc do not know the flag.
const noCRCLoops = "-fno-optimize-crc"

// takesFlag reports whether cc knows the flag. A compiler that cannot be
// asked does not get it.
func takesFlag(cc, flag string) bool {
	return exec.Command(cc, flag, "-E", "-x", "c", os.DevNull).Run() == nil
}

// linksUBSan reports whether cc can link a program with
// -fsanitize=undefined. A compiler that cannot be asked counts as one that
// can: its own error is clearer than a guess.
func linksUBSan(cc string) bool {
	dir, err := os.MkdirTemp("", "varemara-probe-")
	if err != nil {
		return true
	}
	defer func() { _ = os.RemoveAll(dir) }()
	src := filepath.Join(dir, "probe.c")
	if err := os.WriteFile(src, []byte("int main(void) { return 0; }\n"), 0o600); err != nil {
		return true
	}
	return exec.Command(cc, "-fsanitize=undefined", "-o", filepath.Join(dir, "probe"), src).Run() == nil
}

// sanitizers returns the flags of CCFlags that a file of C which a
// package brings is compiled with too: the sanitizers of the mode.
func sanitizers(cc, mode string) []string {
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
// may have flags for the linker behind them, and
// writes the program out. It fails with the tag CCFailed when the
// compiler does, with what it printed in the metadata "output", cut to
// 4 KB.
func RunCC(cc string, flags []string, srcs []string, out string) error {
	args := append(append(append([]string{}, flags...), "-o", out), srcs...)
	output, err := exec.Command(cc, args...).CombinedOutput()
	if err != nil {
		text := string(output)
		if len(text) > maxCCOutput {
			text = text[:maxCCOutput] + "\n[cut]"
		}
		return errors.NewErr(TagCCFailed, err).SetMetadata("cc", cc, "output", text)
	}
	return nil
}

const (
	// TagCCNotFound is the tag of the error of FindCC.
	TagCCNotFound = "CCNotFound"
	// TagCCFailed is the tag of the error of RunCC.
	TagCCFailed = "CCFailed"
)
