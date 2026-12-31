package build

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/cgen"
)

type sourceIndex struct {
	LTO        bool     `json:"lto,omitempty"`
	Target     string   `json:"target"`
	Library    string   `json:"library,omitempty"`
	Release    bool     `json:"release"`
	Lines      bool     `json:"line"`
	CPU        []string `json:"cpu,omitempty"`
	NoSIMD     bool     `json:"noSimd"`
	AndroidAPI int      `json:"androidAPI,omitempty"`
	MinOS      string   `json:"minOS,omitempty"`
	Headers    []string `json:"requiredHeaders,omitempty"`
	Link       []string `json:"link"`
	Units      []cUnit  `json:"units"`
	Files      []string `json:"files"`
}

// policy selects flags from the unit identity. Optional flags are probed
// on the build host so the export does not depend on the exporting host.
func (t *cTree) policy(o Options, u cUnit) (flags, optional []string) {
	switch u.Kind {
	case "assembly":
		return nil, nil
	case "adapter":
		flags = []string{"-std=gnu11", "-O2", "-Wall", "-Wextra", "-Wconversion", "-Werror"}
	case "foreign":
		flags = []string{"-std=c11", "-O2"}
	default:
		flags = cgen.Flags(o.StrictC)
		optimized := o.mode() != ModePlain
		if o.StrictC || optimized {
			optional = append(optional, noFiniteLoops)
		}
		if o.StrictC {
			flags = append(flags, cgen.StrictWarnings(optimized)...)
			if o.Checked {
				flags = append(flags, cgen.CheckedWarnings()...)
			}
			if optimized {
				optional = append(optional, noSingleCallers)
			}
		}
		if o.Release {
			flags = append(flags, "-O2")
			optional = append(optional, noTrappingMath, noCRCLoops, noAggressiveLoops)
			if u.Restricted || strings.HasPrefix(u.Source, "std/crypto/") {
				flags = append(cryptoFlags(flags), "-fno-lto")
			} else if o.LTO && u.Kind == "generated" {
				flags = append(flags, ltoFlag(t.target))
			}
		} else {
			flags = append(flags, "-O0")
		}
		if u.Kind == "baseline" {
			flags = append(flags, "-fno-lto")
		} else {
			flags = append(flags, cpuFlags(o.CPU, t.target.Processor, hasFrameworks(t.target))...)
			if t.target.System == systemWindows {
				flags = append(flags, noErrnoMacro)
			}
		}
	}
	if t.target.System == systemFree {
		if u.Kind == "generated" {
			flags = append(flags, "-ffreestanding", "-fno-stack-protector", "-mno-red-zone", "-fno-pic")
			optional = append(optional, noLoopCalls)
		}
	} else if t.target.System == systemWindows {
		optional = append(optional, noAddressSection, unalignedVectors)
	} else if !t.target.isWasm() {
		flags = append(flags, "-pthread")
	}
	if o.Lib != "" && !t.target.isWasm() {
		flags = append(flags, "-fPIC", "-fno-common")
	}
	if t.profile {
		flags = append(flags, framePointerFlag)
	}
	if o.Debug {
		flags = append(flags, "-g")
	}
	return flags, optional
}

func (t *cTree) prepareUnits(o Options) error {
	if o.CPU != 0 && t.target.System != systemFree && !t.target.isWasm() {
		const file = "support/cpu.c"
		if err := t.add(file, cgen.CPUCheck(o.CPU)); err != nil {
			return err
		}
		t.units = append(t.units, cUnit{Path: file, Kind: "baseline", Purpose: "check required processor features before startup"})
	}
	slices.SortFunc(t.units, func(a, b cUnit) int { return strings.Compare(a.Path, b.Path) })
	for i, u := range t.units {
		t.units[i].Flags, t.units[i].Optional = t.policy(o, u)
	}
	return nil
}

func (t *cTree) recipe(o Options) error {
	if err := t.prepareUnits(o); err != nil {
		return err
	}
	if o.Lib != "" && !t.target.isWasm() {
		if err := t.add("include/program.h", strings.Replace(t.libraryHeader, " Do not edit.", "", 1)); err != nil {
			return err
		}
		if err := t.add("support/exports.txt", t.exports); err != nil {
			return err
		}
	}
	if !slices.Contains(t.link, "-lm") && t.target.System != systemWindows {
		t.link = append(t.link, "-lm")
	}
	index := sourceIndex{Target: t.target.String(), Library: o.Lib, Release: o.Release, LTO: o.LTO, Lines: t.lines, CPU: o.CPU.Names(), NoSIMD: o.NoSIMD, MinOS: o.MinOS, Headers: slices.Sorted(maps.Keys(t.headers)), Link: t.link, Units: t.units}
	if t.target.System == "android" {
		index.AndroidAPI = o.androidAPI()
	}
	if err := t.add("CMakeLists.txt", t.cmake(index)); err != nil {
		return err
	}
	if err := t.add("README.md", index.readme()); err != nil {
		return err
	}
	index.Files = append(slices.Sorted(maps.Keys(t.files)), "sources.json")
	slices.Sort(index.Files)
	return t.index(index)
}

func (t *cTree) index(data any) error {
	b, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return errors.NewErr(tagProjectIndex, err)
	}
	return t.add("sources.json", string(b)+"\n")
}

const tagProjectIndex = "ProjectIndexFailed"

func (i sourceIndex) readme() string {
	var b strings.Builder
	fmt.Fprintf(&b, "# C project for %s\n\n", i.Target)
	b.WriteString("Use CMake 3.20 or later, a C11 compiler (Clang or GCC), an assembler, the target SDK and its system libraries. Configure on the target or pass a matching CMake toolchain file. All project sources are local.\n\n")
	if i.LTO {
		b.WriteString("This release requires link-time optimization. Configure with a matching C compiler, linker and LTO plugin. The configure step checks support.\n\n")
	}
	if len(i.Headers) > 0 {
		fmt.Fprintf(&b, "Required headers include %s.\n\n", strings.Join(i.Headers, ", "))
	}
	if len(i.Link) > 0 {
		fmt.Fprintf(&b, "Link requirements are `%s`. Set `CMAKE_PREFIX_PATH` for additional installed libraries.\n\n", strings.Join(i.Link, " "))
	}
	if len(i.CPU) > 0 {
		fmt.Fprintf(&b, "Required CPU features are %s.\n\n", strings.Join(i.CPU, ", "))
	}
	b.WriteString("```sh\ncmake -S . -B build\ncmake --build build --parallel\n```\n\n")
	if i.Library == "" {
		b.WriteString("Run `./build/program` on the target.\n\n")
	} else {
		fmt.Fprintf(&b, "Link your C caller with the %s library named `program` and include `include/program.h`.\n\n", i.Library)
	}
	b.WriteString("Edit the C files in place and rerun the build command. See `sources.json` for the original source paths, spans, compile flags and support files. The notices are in `notices/`.\n")
	if strings.HasPrefix(i.Target, "darwin/") {
		b.WriteString("\nApple's GNU Make 3.81 compares timestamps in whole seconds. For automated edits in the same second as a build, use Ninja or a newer Make, or rebuild with `--clean-first`.\n")
	}
	return b.String()
}
