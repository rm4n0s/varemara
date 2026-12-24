package build

import (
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

// systemFlags returns the flags that every file of C and the linker get for the
// system of the target: for macOS the oldest version that the program runs on,
// which is asked (-min-os), or oldestMacOS when that is "". The system of a
// target that names none is host, the one of the compiler.
//
// It fails with the tag MinOSRefused for a version that is none or is too old,
// and for a target that is not macOS.
func systemFlags(target, host, asked string) ([]string, error) {
	if target != "" {
		host, _, _ = strings.Cut(target, "/")
	}
	if host != "darwin" {
		if asked != "" {
			return nil, errors.New(TagMinOSRefused, "-min-os is for a program for macOS", "min-os", asked, "system", host)
		}
		return nil, nil
	}
	if asked == "" {
		return []string{minOSFlag + strconv.Itoa(oldestMacOS) + ".0"}, nil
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
	return []string{minOSFlag + asked}, nil
}

// sameBytesFlag makes the linker of macOS write the same program each time (SPEC
// §22.12): without it the identifier of the program depends on the name of the
// file and on the object files, whose names clang draws by chance, and the
// program has the times of those.
const sameBytesFlag = "-Wl,-reproducible"

// hasLines reports whether the C compiler writes debug information with the
// flags: all of it (-g), or the lines for the reports of a sanitizer (-g1).
func hasLines(flags []string) bool {
	return slices.Contains(flags, "-g") || slices.Contains(flags, "-g1")
}

// linkWithSymbols builds a program for macOS with debug information. The linker
// leaves that in the object files and writes their names into the program, and
// dsymutil puts it together in the directory <out>.dSYM, where lldb and the
// sanitizers look for it. clang does all of this in one command, but with
// object files whose names are others each time: here they have the name of
// their file of C, and the directory work is taken off, so that the program is
// the same bytes (SPEC §22.12).
//
// It fails with the tag CCFailed, or with SymbolsFailed when dsymutil does.
func linkWithSymbols(cc, work string, flags, srcs []string, out string) error {
	compile := append(without(flags, sameBytesFlag), "-c")
	srcs = slices.Clone(srcs)
	for i, src := range srcs {
		name, isC := strings.CutSuffix(filepath.Base(src), ".c")
		if !isC {
			continue
		}
		object := filepath.Join(work, name+".o")
		if err := RunCC(cc, compile, []string{src}, object); err != nil {
			return err
		}
		srcs[i] = object
	}
	link := append(slices.Clone(flags), "-Xlinker", "-oso_prefix", "-Xlinker", work+string(filepath.Separator))
	if err := RunCC(cc, link, srcs, out); err != nil {
		return err
	}
	tool, err := exec.Command(cc, "-print-prog-name=dsymutil").Output()
	if err != nil {
		return errors.NewErr(TagSymbolsFailed, err).SetMetadata("cc", cc)
	}
	name := strings.TrimSpace(string(tool))
	if output, err := exec.Command(name, "-oso-prepend-path", work, out).CombinedOutput(); err != nil {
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
