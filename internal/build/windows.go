package build

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/lower"
)

// A build for Windows through C (SPEC §23.1): with the gcc of MinGW-w64, or with
// a clang that has its files.

// windowsTarget is the target of this file, and systemWindows its system.
const (
	windowsTarget = "windows/amd64"
	systemWindows = "windows"
)

// ExeExt is the ending of a program for Windows.
const ExeExt = ".exe"

// mingwCC is the C compiler of a build without -cc, and mingwTriple how clang
// names the target.
const (
	mingwCC     = "x86_64-w64-mingw32-gcc"
	mingwTriple = "x86_64-w64-mingw32"
)

// windowsCompiler returns the C compiler of a build for Windows from another
// machine: the gcc of MinGW, or the command of -cc. A clang gets the target. sysroot
// is the one that was asked for, or "". It
// fails with the tag CCNotFound, and with WrongCompiler for a compiler that
// writes programs for another system or processor.
func (o *Options) windowsCompiler(sysroot string) (Compiler, error) {
	name := o.CC
	if name == "" {
		name = mingwCC
	}
	path, err := exec.LookPath(name)
	if err != nil {
		return Compiler{}, errors.New(TagCCNotFound, "no C compiler for "+windowsTarget+" found: it is the gcc of MinGW-w64, or a clang with -cc (SPEC §23.1)", "tried", []string{name})
	}
	args := sysrootArgs(sysroot)
	if strings.HasPrefix(filepath.Base(name), "clang") {
		args = append([]string{"--target=" + mingwTriple}, args...)
	}
	cc := Compiler{Path: path, Args: args}
	return cc, cc.writesFor(targetOf(windowsTarget, ""), "defined(_WIN64) && defined(__x86_64__)")
}

// importLibraries has, for a library of Windows as //vare:import names it, what
// MinGW links for it.
var importLibraries = map[string]string{
	"advapi32.dll":                     "-ladvapi32",
	"api-ms-win-core-synch-l1-2-0.dll": "-lsynchronization",
	"bcryptprimitives.dll":             "-lbcryptprimitives",
	"crypt32.dll":                      "-lcrypt32",
	"dnsapi.dll":                       "-ldnsapi",
	"iphlpapi.dll":                     "-liphlpapi",
	"kernel32.dll":                     "-lkernel32",
	"mswsock.dll":                      "-lmswsock",
	"netapi32.dll":                     "-lnetapi32",
	"ntdll.dll":                        "-lntdll",
	"secur32.dll":                      "-lsecur32",
	"shell32.dll":                      "-lshell32",
	"user32.dll":                       "-luser32",
	"userenv.dll":                      "-luserenv",
	"ws2_32.dll":                       "-lws2_32",
}

// importFlags returns the flags for the linker that the functions of the
// program with //vare:import need, each once and in the order of the names. A
// library that the table does not have is asked for by its own name.
func importFlags(prog *lower.Program) []string {
	var flags []string
	for _, f := range prog.Funcs {
		if f.Module == "" {
			continue
		}
		flag := importLibraries[f.Module]
		if flag == "" {
			flag = "-l" + strings.TrimSuffix(f.Module, ".dll")
		}
		if !slices.Contains(flags, flag) {
			flags = append(flags, flag)
		}
	}
	slices.Sort(flags)
	return flags
}

// windowsStack is how much of the address space the main thread of a program for
// Windows gets for its stack, and each thread that is started without a size of
// its own: what Linux gives the main thread. MinGW's linker would give 2 MB. The
// system takes memory for it as it is used.
const windowsStack = 8 << 20

// windowsFlags returns the flags of a program for Windows out of those for the C
// of a program: without -pthread, which would add a library that no Windows has;
// and with what the assembler and the linker are told. The loads and stores of
// vectors of 32 bytes are written as the ones that need no alignment, since the
// gcc of MinGW does not align the stack for them (its bug 54412). And its
// <stddef.h> is told not to make errno a macro, which a program may have as a name
// of its own. clang leaves out the section .llvm_addrsig, which is for LLVM's linker
// alone: when that of MinGW joins the objects of a static library, it forgets that the
// section is not a part of a program, and Windows starts no program that has it.
func windowsFlags(cc Compiler, flags []string) []string {
	flags = slices.DeleteFunc(slices.Clone(flags), func(f string) bool { return f == "-pthread" })
	flags = append(flags, noErrnoMacro)
	if strings.HasPrefix(filepath.Base(cc.Path), "clang") {
		flags = append(flags, noAddressSection)
	} else if takesFlag(cc, unalignedVectors) {
		flags = append(flags, unalignedVectors)
	}
	return flags
}

const (
	noErrnoMacro     = "-D_CRT_ERRNO_DEFINED"
	noAddressSection = "-fno-addrsig"
)

// windowsNames are the names that MinGW's <stddef.h> defines besides those of C11: the
// variable t of a package time would be time_t.
var windowsNames = []string{
	"errcode", "errno_t", "localeinfo_struct", "pthreadlocinfo", "pthreadmbcinfo", "rsize_t", "ssize_t",
	"threadlocaleinfostruct", "threadlocinfo", "threadmbcinfostruct", "time_t", "va_list", "wctype_t", "wint_t",
}

const unalignedVectors = "-Wa,-muse-unaligned-vector-move"

// windowsLinkFlags are the flags with which a program for Windows is linked: the
// room of its stack, no time of the build in the file (SPEC §22.12), and the
// functions of the C compiler's own library in the program itself.
var windowsLinkFlags = []string{"-Wl,--stack," + strconv.Itoa(windowsStack), "-Wl,--no-insert-timestamp", "-static-libgcc"}

// startFileWindows is the file of the runtime with the entry of a program that the compiler
// writes itself, and windowsEntry its symbol.
const (
	startFileWindows = "start_windows_amd64.s"
	windowsEntry     = "vr_windows_start"
)

// linkWindows calls the C compiler in work, the directory of the build, for the program output. The gcc of
// MinGW writes a program without an ending under another name, with .exe, so the
// program is written with that and gets its name afterwards. It fails with
// CCFailed, and with OutputWriteFailed.
func linkWindows(ctx context.Context, work string, cc Compiler, flags, srcs []string, output string) error {
	made := output
	if filepath.Ext(output) != ExeExt {
		made += ExeExt
	}
	if err := RunCC(ctx, work, cc, append(slices.Clone(flags), windowsLinkFlags...), srcs, made, work); err != nil {
		if made != output {
			_ = os.Remove(made)
		}
		return err
	}
	if made != output {
		if err := os.Rename(made, output); err != nil {
			return errors.NewErr(TagOutputWriteFailed, err).SetMetadata("file", output)
		}
	}
	return nil
}

// dllExt is the ending of a shared library for Windows.
const dllExt = ".dll"

// importLibraryOf returns the name of the import library of the shared library at the path
// output, which a program is linked with: beside it, with the name that MinGW gives it and
// that -l finds, libtally.dll.a for tally.dll.
func importLibraryOf(output string) string {
	base := strings.TrimPrefix(strings.TrimSuffix(filepath.Base(output), dllExt), "lib")
	return filepath.Join(filepath.Dir(output), "lib"+base+dllExt+".a")
}

// definitionFile tells the linker the name of a shared library for Windows, and the names that it shows.
const definitionFile = "library.def"

// linkDLL makes the shared library of the C files, the objects and the flags for the
// linker in srcs, with the flags for the C compiler, which name the import library. It is
// written under another name than its own, so the linker is told the one that a program
// will ask for, and the address that it would otherwise make out of the name of the file.
// shown are the functions that the library shows when no C says it of them: those of the
// native backend. It fails with CCFailed, CWriteFailed and OutputWriteFailed.
func linkDLL(opts Options, cc Compiler, work string, flags, srcs, shown []string) error {
	definition := filepath.Join(work, definitionFile)
	text := "LIBRARY \"" + filepath.Base(opts.Output) + "\"\n"
	if len(shown) > 0 {
		text += "EXPORTS\n    " + strings.Join(shown, "\n    ") + "\n"
	}
	if err := writeText(TagCWriteFailed, definition, []byte(text)); err != nil {
		return err
	}
	return linkWindows(opts.context(), work, cc, append(slices.Clone(flags), "-shared", libraryAddress), append(slices.Clone(srcs), definition), opts.out.Temp)
}

// libraryAddress tells the linker where a shared library would like to be, which is where
// Microsoft's linker puts one too. Windows chooses another place when it loads it.
const libraryAddress = "-Wl,--image-base,0x180000000"

// archiveMagic begins an archive. Each of its files has a head of 60 bytes behind it: the
// name, and from the 16th byte on the time, the user and the group, and from the 48th on
// the size, all as text.
const (
	archiveMagic = "!<arch>\n"
	archiveHead  = 60
)

// withoutTimes writes the import library at the path name again without the time and the
// user in it, which the linker of MinGW takes from the machine (SPEC §22.12). A file that
// is no archive stays as it is. It fails with OutputWriteFailed and ImportLibraryBroken.
func withoutTimes(name string) error {
	data, err := os.ReadFile(name)
	if err != nil {
		return errors.NewErr(TagOutputWriteFailed, err).SetMetadata("file", name)
	}
	if !strings.HasPrefix(string(data), archiveMagic) {
		return nil
	}
	for at := len(archiveMagic); at+archiveHead <= len(data); {
		head := data[at : at+archiveHead]
		copy(head[16:40], "0           0     0     ")
		size, err := strconv.Atoi(strings.TrimSpace(string(head[48:58])))
		if err != nil || size < 0 {
			return errors.New(TagImportLibraryBroken, "the import library that the linker wrote is a broken archive", "file", name)
		}
		at += archiveHead + size + size%2
	}
	if err := os.WriteFile(name, data, 0o644); err != nil {
		return errors.NewErr(TagOutputWriteFailed, err).SetMetadata("file", name)
	}
	return nil
}

// checkNativeWindows looks at the flags of a native build for Windows.
func (o *Options) checkNativeWindows() error {
	if o.Checked {
		return errors.New(TagNotImplemented, checkedNativeTargetMessage)
	}
	return nil
}

// dllStart is the C that starts a shared library of the native backend for Windows: the
// function DllMain, which the C backend writes too (internal/cgen/windows.go).
func dllStart(prog *lower.Program, context string) string {
	return "int DllMain(void *library, uint32_t reason, void *reserved);\nint DllMain(void *library, uint32_t reason, void *reserved) {\n" +
		"    (void)library;\n    (void)reserved;\n    if (reason == 1) { /* DLL_PROCESS_ATTACH */\n    " + context +
		"        " + prog.Start.Symbol + "(ctx, -1, 0);\n    }\n    return 1;\n}\n"
}

// TagOutputWriteFailed is the tag of the error of Build when the program that
// the C compiler wrote for Windows, or the import library of a shared library, cannot get
// its name.
const TagOutputWriteFailed = "OutputWriteFailed"

// TagImportLibraryBroken is the tag of the error of Build when the linker wrote an import
// library that cannot be read.
const TagImportLibraryBroken = "ImportLibraryBroken"
