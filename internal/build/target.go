package build

import (
	"context"
	"runtime"
	"strings"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/types"
)

// The layers to the system (SPEC §16.6).
const (
	LayerLibc         = "libc"         // a C library
	LayerSys          = "sys"          // the system calls of the kernel, without a library
	LayerFreestanding = "freestanding" // what the program supplies itself (§13)
)

// layerHosted is the ending of a file that belongs to every build for an
// operating system, whatever its layer.
const layerHosted = "hosted"

// systemFree is the word of a target that has no operating system.
const systemFree = "freestanding"

// A Target is what a program is built for (SPEC §23.1): the words of -target,
// and the layer to the system that the build has.
type Target struct {
	System    string // "linux", "android", "ios-simulator", or "freestanding" for none
	Processor string // "amd64", "arm64" or "riscv64"
	Layer     string // LayerLibc, LayerSys or LayerFreestanding

	Tags []string // the words of -tags, which are true in the lines //vare:build (SPEC §24.4)
	Test bool     // the program is the one of "varemara test"

	iosMinimum uint32 // deployment version for Mach-O objects
	word32     bool   // for a test: a word of 32 bits on a processor that has one of 64
}

// Sizes returns the sizes that the types have on the processor of the target
// (SPEC §21).
func (t Target) Sizes() types.Sizes {
	if t.isWasm() || t.word32 {
		return types.Sizes32
	}
	return types.Sizes64
}

// String returns the target as -target names it: "linux/arm64".
func (t Target) String() string { return t.System + "/" + t.Processor }

// systems returns the endings of file names that are for the system of the
// target (SPEC §23.2): its own and, as in Go, those of the system that it
// comes from.
func (t Target) systems() []string {
	switch t.System {
	case "android":
		return []string{"android", "linux"}
	case "ios", "ios-simulator":
		return []string{"ios", "darwin"}
	case systemFree:
		return nil
	}
	return []string{t.System}
}

// knownTargets lists the targets of SPEC §23.1 and what builds each.
var knownTargets = []struct {
	name   string
	native bool     // the native backend writes programs for it
	cc     []string // the C compilers of this machine that build for it, each with the flag that it needs behind it
	needs  string   // what is missing for a build when none of them is there
}{
	{nativeTarget, true, []string{"x86_64-linux-gnu-gcc with -cc", "clang with -sysroot"}, "clang, or a cross compiler (x86_64-linux-gnu-gcc) for a build through C"},
	{"linux/arm64", true, []string{"aarch64-linux-gnu-gcc with -cc", "clang with -sysroot"}, "clang, or a cross compiler (aarch64-linux-gnu-gcc) for a build through C"},
	{"android/arm64", true, nil, "the NDK (ANDROID_NDK_HOME) for C and libraries"},
	{"android/amd64", false, nil, "the NDK (ANDROID_NDK_HOME)"},
	{macTarget, true, nil, "a Mac with Apple's clang"},
	{"darwin/amd64", false, nil, "a Mac with Apple's clang"},
	{TargetIOS, false, nil, "a Mac with Xcode"},
	{TargetSimulator, false, nil, "a Mac with Xcode"},
	{windowsTarget, true, []string{mingwCC}, "the gcc of MinGW-w64 (" + mingwCC + ") for a build through C"},
	{TargetWasi, false, []string{"clang with wasm-ld"}, "clang and wasm-ld"},
	{TargetPage, false, []string{"clang with wasm-ld"}, "clang and wasm-ld"},
	{riscvTarget, true, []string{"riscv64-linux-gnu-gcc with -cc", "clang with -sysroot"}, "clang, or a cross compiler (riscv64-linux-gnu-gcc) for a build through C"},
	{TargetFreestanding, true, []string{"gcc", "clang"}, "a C compiler (gcc or clang) for a build through C"},
}

// riscvTarget is Linux on RISC-V.
const riscvTarget = "linux/riscv64"

// Targets returns the names of the targets that this version knows, in the
// order of SPEC §23.1.
func Targets() []string {
	names := make([]string, len(knownTargets))
	for i, t := range knownTargets {
		names[i] = t.name
	}
	return names
}

// NativeTargets returns the targets supported by the native backend in SPEC §23.1 order.
func NativeTargets() []string {
	var names []string
	for _, target := range knownTargets {
		if target.native {
			names = append(names, target.name)
		}
	}
	return names
}

// hostTarget is the machine of the compiler, as -target names it.
func hostTarget() string { return runtime.GOOS + "/" + runtime.GOARCH }

// ofHost reports whether the C compiler of this machine builds for the target by
// itself: for the machine, and on a Mac for both processors of a Mac.
func (t Target) ofHost() bool {
	return t.String() == hostTarget() || isMac(t) && runtime.GOOS == "darwin"
}

// ParseTarget returns the target that -target names, with the layer of a
// build through C; the machine of the compiler for "". It fails with the tag
// UnknownTarget for a name that is neither that machine nor in the list of
// Targets.
func ParseTarget(name string) (Target, error) {
	known := name == "" || name == hostTarget()
	for _, t := range knownTargets {
		known = known || t.name == name
	}
	if !known {
		return Target{}, errors.New(TagUnknownTarget, "there is no such target", "target", name, "targets", strings.Join(Targets(), ", "))
	}
	return targetOf(name, ""), nil
}

// targetOf returns the target with the name given, which is known, and the
// layer given: the C library's for "", and the program's own for a target
// without a system.
func targetOf(name, layer string) Target {
	if name == "" {
		name = hostTarget()
	}
	t := Target{Layer: layer}
	t.System, t.Processor, _ = strings.Cut(name, "/")
	switch {
	case t.System == systemFree || layer == LayerFreestanding:
		t.System, t.Layer = systemFree, LayerFreestanding
	case layer == "" && t.isWasm():
		t.Layer = LayerSys // the functions of the host: there is no C library
	case layer == "":
		t.Layer = LayerLibc
	}
	return t
}

// TargetLines returns a line for each target that says what builds it on this
// machine, or what is missing for it ("varemara version -targets"). look
// looks for a program, as exec.LookPath does; the NDK is looked for as a build
// does it.
func TargetLines(look func(string) (string, error)) []string {
	var lines []string
	for _, t := range knownTargets {
		if targetOf(t.name, "").ofHost() {
			t.cc = []string{"gcc", "clang"} // the machine's own compilers, without a flag
			if t.name == nativeTarget {
				t.needs = "a C compiler (gcc or clang) for a build through C"
			}
		}
		var ways, found []string
		if t.native {
			ways = append(ways, "native")
		}
		if strings.HasPrefix(t.name, systemAndroid+"/") && ndkTools((&Options{}).findNDK()) != "" {
			found = append(found, "clang of the NDK")
		}
		if target := targetOf(t.name, ""); target.ios() {
			if _, err := iosCompiler(context.Background(), target, look); err == nil {
				ways = append(ways, "native static libraries")
				found = append(found, "Xcode "+target.sdk())
			}
		}
		for _, cc := range t.cc {
			program, with, _ := strings.Cut(cc, " with ")
			_, err := look(program)
			if err == nil && with == wasmLinker {
				_, err = look(with)
			}
			if err == nil {
				found = append(found, cc)
			}
		}
		if len(found) > 0 {
			ways = append(ways, "through C ("+strings.Join(found, ", ")+")")
		} else {
			ways = append(ways, "needs "+t.needs)
		}
		lines = append(lines, t.name+": "+strings.Join(ways, ", "))
	}
	return lines
}

// TagUnknownTarget is the tag of the error of a -target that no version of
// the compiler has.
const TagUnknownTarget = "UnknownTarget"
