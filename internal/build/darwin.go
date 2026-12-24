package build

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/rm4n0s/errors"
)

// What a program for macOS needs of the C compiler besides the flags of ccFlags
// (SPEC §23.1).

// oldestMacOS is the first number of the oldest macOS that a program can run on
// (SPEC P52), and the one that it is built for without -min-os.
const oldestMacOS = 12

// minOSFlag is the flag of clang, and of a gcc for macOS, with the oldest macOS
// that a program runs on. Without it that is the macOS of the machine that builds
// the program, or what the variable MACOSX_DEPLOYMENT_TARGET says.
const minOSFlag = "-mmacosx-version-min="

// versionOfOS is a version of macOS as the C compiler reads it: 12, 12.3 or
// 12.3.1.
var versionOfOS = regexp.MustCompile(`^[0-9]{1,3}(\.[0-9]{1,2}){0,2}$`)

// machArch has the names that Apple's clang has for the processors, by those of Go.
var machArch = map[string]string{"amd64": "x86_64", "arm64": "arm64"}

// systemFlags returns the flags that every file of C and the linker get for the
// system of the target: for macOS the processor, and the oldest version that the
// program runs on, which is asked (-min-os), or oldestMacOS when that is "". A
// target that names no system is for host, "<os>/<cpu>", the machine that the
// compiler was built for. Without the processor clang builds for the one of the
// Mac, and a compiler for x86-64 that runs on arm64 would get another program than
// the one that it wrote the C for.
//
// It fails with the tag MinOSRefused for a version that is none or is too old,
// and for a target that is not macOS.
func systemFlags(target, host, asked string) ([]string, error) {
	if target == "" {
		target = host
	}
	system, processor, _ := strings.Cut(target, "/")
	if system != "darwin" {
		if asked != "" {
			return nil, errors.New(TagMinOSRefused, "-min-os is for a program for macOS", "min-os", asked, "system", system)
		}
		return nil, nil
	}
	arch := []string{"-arch", machArch[processor]}
	if asked == "" {
		return append(arch, minOSFlag+strconv.Itoa(oldestMacOS)+".0"), nil
	}
	if !versionOfOS.MatchString(asked) {
		return nil, errors.New(TagMinOSRefused, "-min-os needs a version of macOS, such as 12.0 or 14", "min-os", asked)
	}
	first, _, _ := strings.Cut(asked, ".")
	major, err := strconv.Atoi(first)
	if err != nil {
		return nil, errors.NewErr(TagMinOSRefused, err).SetMetadata("min-os", asked)
	}
	if major < oldestMacOS {
		return nil, errors.New(TagMinOSRefused, "the oldest macOS that a program can run on is "+strconv.Itoa(oldestMacOS), "min-os", asked)
	}
	return append(arch, minOSFlag+asked), nil
}

// sameBytesFlags returns the flags with which the linker of macOS writes the same
// program each time (SPEC §22.12). Without -reproducible the identifier of the
// program depends on the name of the file and on the object files, and the
// program has the times of those; -oso_prefix takes the directory work off their
// names, which a program with debug information has.
func sameBytesFlags(work string) []string {
	return []string{"-Wl,-reproducible", "-Xlinker", "-oso_prefix", "-Xlinker", work + string(filepath.Separator)}
}

// sanitizeStack is the stack of the main thread, and the least one of another
// thread, of a program for macOS with the address sanitizer, in bytes: twice the
// 8 MB of any other program, and a whole number of pages of both processors.
const sanitizeStack = 16 << 20

// mainStackFlags returns the flags with which the linker of macOS gives the main
// thread of a program its stack. The address sanitizer of Apple's clang puts so
// much room around the variables of a function that code which calls itself for
// each level of its data fills 8 MB where the same program on Linux does not:
// encoding/json does for a struct with 9999 levels. The size stands in the
// program, so "ulimit -s" has no say in it. The stack of the other threads is in
// threads.c (writeC).
func mainStackFlags(mode string) []string {
	if mode != ModeSanitize {
		return nil
	}
	return []string{fmt.Sprintf("-Wl,-stack_size,%#x", sanitizeStack)}
}

// hasLines reports whether the C compiler writes debug information with the
// flags: all of it (-g), or the lines for the reports of a sanitizer (-g1).
func hasLines(flags []string) bool {
	return slices.Contains(flags, "-g") || slices.Contains(flags, "-g1")
}

// namedObject returns the object file in work for the file of C src, and false
// when src is something else. A program for macOS with debug information has the
// names of its object files, and clang draws them by chance when it compiles and
// links in one command.
func namedObject(work, src string) (string, bool) {
	name, isC := strings.CutSuffix(filepath.Base(src), ".c")
	return filepath.Join(work, name+".o"), isC
}

// bundleSymbols writes the debug information of a program for macOS into the
// directory <program>.dSYM, where lldb and the sanitizers look for it: the linker
// leaves it in the object files, in work. clang runs dsymutil by itself only when
// it compiles and links in one command. It fails with the tag SymbolsFailed.
func bundleSymbols(cc, work, program string) error {
	tool, err := exec.Command(cc, "-print-prog-name=dsymutil").Output()
	if err != nil {
		return errors.NewErr(TagSymbolsFailed, err).SetMetadata("cc", cc)
	}
	name := strings.TrimSpace(string(tool))
	if output, err := exec.Command(name, "-oso-prepend-path", work, program).CombinedOutput(); err != nil {
		return errors.NewErr(TagSymbolsFailed, err).SetMetadata("dsymutil", name, "output", string(output))
	}
	return nil
}

// TagSymbolsFailed is the tag of the error of Build when the debug information of
// a program for macOS cannot be put together beside it.
const TagSymbolsFailed = "SymbolsFailed"

// TagMinOSRefused is the tag of the error of Build for a -min-os that is no
// version of macOS from 12 on, or that stands with another target.
const TagMinOSRefused = "MinOSRefused"
