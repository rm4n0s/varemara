package build

import (
	"context"
	"fmt"
	"os"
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
// program runs on, which is asked (-min-os), or oldestMacOS when that is "".
// Without the processor clang builds for the one of the
// Mac, and a compiler for x86-64 that runs on arm64 would get another program than
// the one that it wrote the C for.
//
// It fails with the tag MinOSRefused for a version that is none or is too old,
// and for a target other than macOS or iOS.
func systemFlags(target Target, asked string) ([]string, error) {
	if !hasFrameworks(target) {
		if asked != "" {
			return nil, errors.New(TagMinOSRefused, "-min-os is for macOS or iOS", "min-os", asked, "system", target.System)
		}
		return nil, nil
	}
	name, oldest := "macOS", oldestMacOS
	if target.ios() {
		name, oldest = "iOS", oldestIOS
	}
	if asked == "" {
		asked = strconv.Itoa(oldest) + ".0"
	}
	if !versionOfOS.MatchString(asked) {
		return nil, errors.New(TagMinOSRefused, "-min-os needs a version of "+name+", such as "+strconv.Itoa(oldest)+".0", "min-os", asked)
	}
	first, _, _ := strings.Cut(asked, ".")
	major, err := strconv.Atoi(first)
	if err != nil {
		return nil, errors.NewErr(TagMinOSRefused, err).SetMetadata("min-os", asked)
	}
	if major < oldest {
		return nil, errors.New(TagMinOSRefused, "the oldest "+name+" that a program can run on is "+strconv.Itoa(oldest), "min-os", asked)
	}
	if target.ios() {
		triple := "arm64-apple-ios" + asked
		if target.String() == TargetSimulator {
			triple += "-simulator"
		}
		return []string{"-target", triple}, nil
	}
	return []string{"-arch", machArch[target.Processor], minOSFlag + asked}, nil
}

// sameBytesFlags returns the flags with which the linker of macOS writes the same
// program each time (SPEC §22.12): those of sameObjectFlags, and -final_output,
// which signs the program with the name that it gets, not with that of the
// unfinished file.
func sameBytesFlags(work, program string) []string {
	return append(sameObjectFlags(work), forLinker("-final_output", filepath.Base(program))...)
}

// sameObjectFlags returns the flags with which the linker of macOS writes the same
// file each time, also an object file. Without -reproducible the identifier of a
// program depends on the name of the file and on the object files, and the
// program has the times of those; -oso_prefix takes the directory work, without
// symbolic links (realDir), off their names, which a file with debug information
// has.
func sameObjectFlags(work string) []string {
	return forLinker("-reproducible", "-oso_prefix", work+string(filepath.Separator))
}

// realDir returns the work directory without symbolic links, as the linker of macOS
// writes the names of the object files: the directory of temporary files of macOS has
// one. It fails with the tag WorkDirFailed.
func realDir(work string) (string, error) {
	real, err := filepath.EvalSymlinks(work)
	if err != nil {
		return "", errors.NewErr(TagWorkDirFailed, err).SetMetadata("dir", work)
	}
	return real, nil
}

// Darwin C builds reserve more stack when the generated frames are larger.
// Strict C keeps more temporaries. Coverage counters also push the depth
// tests in io/fs, encoding/json and vare/parser over the default 8 MiB.
// The address sanitizer adds red zones.
// In combination, the red zones around the extra temporaries take
// more than 32 MiB for fmt and encoding/json at 10,000 levels.
// All sizes are whole pages on each processor.
const (
	sanitizeStack = 16 << 20
	strictStack   = 32 << 20
)

func darwinStackSize(addressSanitizer, largeFrames bool) int {
	if largeFrames && addressSanitizer {
		return 64 << 20
	}
	if largeFrames {
		return strictStack
	}
	if addressSanitizer {
		return sanitizeStack
	}
	return 0
}

// mainStackFlags records the main thread’s stack size in the Mach-O executable.
// Threads started by the runtime get the same minimum from threads.c.
func mainStackFlags(size int) []string {
	if size == 0 {
		return nil
	}
	return []string{fmt.Sprintf("-Wl,-stack_size,%#x", size)}
}

// hasLines reports whether the C compiler writes debug information with the
// flags: all of it (-g), or the lines for the reports of a sanitizer (-g1).
func hasLines(flags []string) bool {
	return slices.Contains(flags, "-g") || slices.Contains(flags, "-g1")
}

// namedObject returns the object file in work for the file of C src, and false
// when src is something else. A program for macOS with debug information has the
// names of its object files, and so has every shared library, and clang draws them by chance when it compiles and
// links in one command.
func namedObject(work, src string) (string, bool) {
	name, isC := strings.CutSuffix(filepath.Base(src), ".c")
	return filepath.Join(work, name+".o"), isC
}

// linkMac makes the program for macOS, or the shared library, of the C files, the
// objects and the flags for the linker in srcs, at the place where it is written,
// with the flags link of the command that links alone, and its debug information, which it returns and which gets its name after the program. It fails
// with CCFailed, WorkDirFailed and SymbolsFailed.
func (o *Options) linkMac(cc Compiler, work string, flags, link, srcs []string) (macSymbols, error) {
	symbols := hasLines(flags) || o.Backend == BackendNative && o.Debug
	if symbols || o.Lib != "" {
		// The error of a file of C has the route that it has elsewhere.
		srcs = slices.Clone(srcs)
		for i, src := range srcs {
			if object, isC := namedObject(work, src); isC {
				if err := RunCC(o.context(), work, cc, append(without(flags, bindNowMac), "-c"), []string{src}, object, work); err != nil {
					return macSymbols{}, err
				}
				srcs[i] = object
			}
		}
	}
	real, err := realDir(work)
	if err != nil {
		return macSymbols{}, err
	}
	flags = slices.Concat(flags, sameBytesFlags(real, o.out.Name), link)
	if err := RunCC(o.context(), work, cc, flags, srcs, o.out.Temp, work); err != nil || !symbols || o.out.Temp == o.out.Name {
		return macSymbols{}, err
	}
	return bundleSymbols(o.context(), cc, real, o.out)
}

// macSymbols is the debug information of a program for macOS while it is written: a
// directory, which gets the name <program>.dSYM. The zero value is that of a
// program without any.
type macSymbols struct {
	name  string // the name that it gets
	temp  string // where it is until then
	stage string // a private directory on the output volume
}

// commit gives the directory its name, in the place of the one of an earlier
// build. It fails with the tag SymbolsFailed.
func (s macSymbols) commit() error {
	if s.temp == "" {
		return nil
	}
	if err := os.RemoveAll(s.name); err != nil {
		return errors.NewErr(TagSymbolsFailed, err).SetMetadata("directory", s.name)
	}
	if err := os.Rename(s.temp, s.name); err != nil {
		return errors.NewErr(TagSymbolsFailed, err).SetMetadata("directory", s.name)
	}
	return nil
}

// discard takes away what did not get its name.
func (s macSymbols) discard() {
	if s.stage != "" {
		_ = os.RemoveAll(s.stage)
	}
}

// bundleSymbols writes the debug information of the program at out.Temp into a
// directory beside it, for <program>.dSYM, where lldb and the sanitizers look for
// it: the linker leaves it in the object files, in work. clang runs dsymutil by
// itself only when it compiles and links in one command. dsymutil names the file in
// the directory after the program that it is given, and lldb looks for it by the
// name that the program has in the end, so it is given a link with that name. It
// fails with the tag SymbolsFailed.
func bundleSymbols(ctx context.Context, cc Compiler, work string, out *Output) (macSymbols, error) {
	s := macSymbols{name: out.Name + ".dSYM"}
	asked, err := cc.command("-print-prog-name=dsymutil").Output()
	if err != nil {
		return s, errors.NewErr(TagSymbolsFailed, err).SetMetadata("cc", cc.Path)
	}
	program, err := filepath.Abs(out.Temp)
	if err != nil {
		return s, errors.NewErr(TagSymbolsFailed, err).SetMetadata("file", out.Name)
	}
	links := filepath.Join(work, "named")
	link := filepath.Join(links, filepath.Base(out.Name))
	if err := os.Mkdir(links, 0o755); err != nil {
		return s, errors.NewErr(TagSymbolsFailed, err).SetMetadata("directory", links)
	}
	if err := os.Symlink(program, link); err != nil {
		return s, errors.NewErr(TagSymbolsFailed, err).SetMetadata("file", link)
	}
	name := strings.TrimSpace(string(asked))
	// dsymutil derives the bundle identifier from the output basename
	// and records the input path verbatim. Give both stable names while
	// keeping the final rename on the output volume.
	s.stage, err = os.MkdirTemp(filepath.Dir(program), unfinishedPrefix+"*")
	if err != nil {
		return s, errors.NewErr(TagSymbolsFailed, err).SetMetadata("directory", filepath.Dir(program))
	}
	s.temp = filepath.Join(s.stage, filepath.Base(s.name))
	cmd := tool(ctx, name, "-oso-prepend-path", work, "-o", s.temp, "./"+filepath.Base(link))
	cmd.Dir = links
	if output, err := toolSaid(ctx, cmd); err != nil {
		if stopped := goOn(ctx); stopped != nil {
			return s, stopped
		}
		return s, errors.NewErr(TagSymbolsFailed, err).SetMetadata("dsymutil", name, "output", output)
	}
	return s, nil
}

// TagSymbolsFailed is the tag of the error of Build when the debug information of
// a program for macOS cannot be put together beside it.
const TagSymbolsFailed = "SymbolsFailed"

// TagMinOSRefused is the tag of the error of Build for a -min-os that is no
// supported version of macOS or iOS, or that stands with another target.
const TagMinOSRefused = "MinOSRefused"

// macVersion packs the components already validated by systemFlags into
// the major, minor and patch fields of LC_BUILD_VERSION.
func macVersion(version string) uint32 {
	if version == "" {
		return oldestMacOS << 16
	}
	var value uint32
	for i, part := range strings.Split(version, ".") {
		var n uint32
		for _, digit := range part {
			n = n*10 + uint32(digit-'0')
		}
		value |= n << (16 - 8*i)
	}
	return value
}
