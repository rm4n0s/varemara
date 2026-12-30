package build

import (
	"bufio"
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/profile"
)

// How much stack a program that is built through C takes (SPEC §22.9). The C compiler
// says it for each function (-fstack-usage), in a file beside the object file:
//
//	program.vare:12:6:main_step	80	static
//
// The number of gcc has the return address in it, and the one of clang has not. Neither
// has the red zone, the bytes below the stack pointer that a function which calls
// nothing may use. A function that has no line was put into its callers.

// stackUsageFlag asks a C compiler for the file.
const stackUsageFlag = "-fstack-usage"

// noSameCode keeps gcc from making one function of two that do the same: the one that is
// gone has no line in the file, as one that was put into its callers, and the call of the
// other one would be counted as nothing. clang does not know the flag, and makes no such
// function without being asked.
const noSameCode = "-fno-ipa-icf"

// bindNow has the dynamic linker find the functions of the C library when the program
// starts, and not when each one is called for the first time, which would take some
// 1700 bytes of the stack of whoever calls it.
const bindNow = "-Wl,-z,now"

// bindNowMac is bindNow for the linker of Apple, which does not know that one: with
// it a program has no function that is found later. For arm64 it is so without the
// flag, and for x86-64 only in a program for a newer macOS than 12.
const bindNowMac = "-Wl,-fixup_chains"

const (
	// redZone is what a function for Linux on x86-64 may use below the stack pointer.
	redZone = 128
	// memoryCall is what a call of memcpy, memset, memmove or memcmp takes, which a C
	// compiler may write anywhere: TestCLibraryStack measures them.
	memoryCall = 256
	// returnAddress is what a call puts on the stack.
	returnAddress = 8
)

// The functions of the C of a program that are no functions of the program.
const (
	cMain        = "main"       // calls the start of the runtime
	cPanic       = "vr_panic"   // calls the runtime for a check that failed
	cThreadStart = "vr_thread_" // the beginning of the names of those that start a thread
)

// stackFlags returns the flags that a build through C has for the stack: one with the
// safety profile has them too, so that what "varemara stack" says of the program holds
// for the one that build writes. The flag bind is the one for the linker (bindFlag), and ""
// for a program that is not linked.
func stackFlags(cc Compiler, bind string) []string {
	var flags []string
	if takesFlag(cc, noSameCode) {
		flags = append(flags, noSameCode)
	}
	if bind != "" {
		flags = append(flags, bind)
	}
	return flags
}

// bindFlag returns the one of bindNow and bindNowMac that the linker of the target knows.
func bindFlag(target Target) string {
	if target.isWasm() {
		return ""
	}
	if hasFrameworks(target) {
		return bindNowMac
	}
	return bindNow
}

// throughC compiles the C files of the program among srcs one by one, with what the C
// compiler says about the stack, and makes the report. It returns srcs with the object
// files in their places, and whether the build ends here. It fails with NoStackUsage for
// a compiler that does not say it, with StackUsageUnread, and with the tag of RunCC. For
// a nil a it does nothing.
func (a *stackAsk) throughC(cc Compiler, work string, flags, srcs []string, res *Result) ([]string, bool, error) {
	if a == nil || !a.opts.asksStack() {
		return srcs, false, nil
	}
	if !takesFlag(cc, stackUsageFlag) {
		return nil, false, errors.New(TagNoStackUsage, "how much stack the program uses is not known: the C compiler does not know the flag "+stackUsageFlag, "cc", cc.Path)
	}
	srcs = slices.Clone(srcs)
	used := map[string]stackUse{}
	for i, src := range srcs {
		if filepath.Dir(src) != work || filepath.Ext(src) != ".c" {
			continue
		}
		with := without(without(flags, bindNow), bindNowMac) // that one is for the linker
		if filepath.Base(src) == cryptoFile {
			with = cryptoFlags(flags)
		}
		object := strings.TrimSuffix(src, ".c") + ".o"
		if err := RunCC(a.opts.context(), work, cc, append(slices.Clone(with), stackUsageFlag, "-c"), []string{src}, object, work); err != nil {
			return nil, false, err
		}
		srcs[i] = object
		name := strings.TrimSuffix(src, ".c") + ".su"
		text, err := os.ReadFile(name)
		if err != nil {
			return nil, false, errors.NewErr(TagStackUsageUnread, err).SetMetadata("cc", cc.Path)
		}
		if err := readStackUsage(text, isClang(cc), used); err != nil {
			return nil, false, err
		}
	}
	return srcs, a.reportC(cc, used, flags, res), nil
}

func (a *stackAsk) reportC(cc Compiler, used map[string]stackUse, flags []string, res *Result) bool {
	frames := a.cFrames(used)
	frames.From = "as the C compiler reports them: " + ccVersion(cc) + ", with " + strings.Join(withoutPaths(flags), " ")
	return a.done(profile.Stack(a.program, frames), res)
}

// A stackUse is what the file of a C compiler says of one function.
type stackUse struct {
	bytes   int // with the return address
	parts   int // the same for the parts that the C compiler made functions of their own, which the function calls
	dynamic bool
}

// readStackUsage adds what the file of a C compiler says to used, by the name of the
// function in C. A function of which the compiler made several, for the arguments that
// they are called with (foo.constprop.0), has the number of the largest. It fails with
// StackUsageUnread for a line that it does not understand.
func readStackUsage(text []byte, clang bool, used map[string]stackUse) error {
	lines := bufio.NewScanner(bytes.NewReader(text))
	lines.Buffer(nil, 1<<20)
	for lines.Scan() {
		fields := strings.Split(lines.Text(), "\t")
		if len(fields) != 3 {
			return errors.New(TagStackUsageUnread, "a line about the stack has not three parts", "line", lines.Text())
		}
		n, err := strconv.Atoi(fields[1])
		if err != nil {
			return errors.NewErr(TagStackUsageUnread, err).SetMetadata("line", lines.Text())
		}
		if clang {
			n += returnAddress
		}
		where := fields[0]
		name, clone, _ := strings.Cut(where[strings.LastIndexByte(where, ':')+1:], ".")
		u := used[name]
		if strings.Contains("."+clone, ".part.") {
			u.parts += n
		} else {
			u.bytes = max(u.bytes, n)
		}
		// "dynamic,bounded" is a number that holds for every call.
		u.dynamic = u.dynamic || fields[2] == "dynamic"
		used[name] = u
	}
	if err := lines.Err(); err != nil {
		return errors.NewErr(TagStackUsageUnread, err)
	}
	return nil
}

// cFrames returns the frames of the functions of the program. The functions that the
// backend writes around them (vr_shr_u64) are not in the call graph: every function may
// call any of them, and they call each other at most, so all of them together are
// counted below each function.
func (a *stackAsk) cFrames(used map[string]stackUse) profile.Frames {
	frames := profile.Frames{Of: map[string]profile.Frame{}}
	below := returnAddress + memoryCall
	if targetOf(a.opts.Target, "").Processor == "amd64" && a.opts.Target != TargetFreestanding {
		below += redZone
	}
	for name, u := range used {
		symbol, ours := a.names[name]
		bytes := u.bytes + u.parts
		switch {
		case ours:
			f := profile.Frame{Size: bytes}
			if u.dynamic {
				f.NoLimit = "the C compiler calls the frame of " + name + " dynamic"
			}
			frames.Of[symbol] = f
		case name == cMain:
			frames.Start = bytes
		case name == cPanic:
			frames.Check = bytes
		case strings.HasPrefix(name, cThreadStart):
			frames.Thread += bytes
		default:
			below += bytes
		}
	}
	for symbol, f := range frames.Of {
		f.Pushed = below
		frames.Of[symbol] = f
	}
	frames.Rest = &profile.Frame{Pushed: below}
	return frames
}

// withoutPaths returns the flags without those that name a directory of this machine.
func withoutPaths(flags []string) []string {
	return slices.DeleteFunc(slices.Clone(flags), func(f string) bool { return strings.HasPrefix(f, "-ffile-prefix-map=") })
}

// ccVersion returns the first line of what the C compiler says of itself, or its name
// when it says nothing.
func ccVersion(cc Compiler) string {
	out, err := cc.command("--version").Output()
	line, _, _ := strings.Cut(string(out), "\n")
	if err != nil || line == "" {
		return filepath.Base(cc.Path)
	}
	return line
}

// isClang reports whether cc is clang, under whatever name.
func isClang(cc Compiler) bool {
	out, err := cc.command("-dM", "-E", "-x", "c", os.DevNull).Output()
	return err == nil && bytes.Contains(out, []byte("#define __clang__ "))
}

const (
	// TagNoStackUsage is the tag of the error of Build when it has to say how much
	// stack a program takes, and the C compiler does not tell.
	TagNoStackUsage = "NoStackUsage"
	// TagStackUsageUnread is the tag of the error of Build when what the C compiler
	// says about the stack cannot be read.
	TagStackUsageUnread = "StackUsageUnread"
)
