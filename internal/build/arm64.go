package build

import (
	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/asm"
)

// What the native backend does not do for arm64 yet: each is a step of M36, and
// until then a build says so in place of making a program without it.

// processor returns the name of the processor that the build is for.
func (o *Options) processor() string { return targetOf(o.Target, "").Processor }

// arm64 reports whether the build is for arm64.
func (o *Options) arm64() bool { return o.processor() == asm.ARM64 }

// NoDebugInfo reports whether the build cannot write what a debugger reads: a
// program gets none then when the call does not ask for it.
func (o *Options) NoDebugInfo() bool { return o.ChooseBackend() == BackendNative && o.arm64() }

// checkARM64 looks at the flags of a native build for arm64.
func (o *Options) checkARM64() error {
	switch {
	case o.Checked:
		return errors.New(TagNotImplemented, "the checked mode of the native backend knows amd64 only; build through C (-backend c), which is checked on every target")
	case o.Lib != "":
		return errors.New(TagNotImplemented, "the native backend makes no library for arm64 yet: build it through C (-backend c)")
	case o.asksStack():
		return errors.New(TagNotImplemented, "how much stack a program takes is not known from the native backend for arm64 yet: ask of a build through C (-backend c)")
	case o.Flow != "":
		return errors.New(TagNotImplemented, "the native backend does not say where the calls and loops of a program for arm64 are yet: leave out -flow, or build through C (-backend c)")
	case o.CPU != 0:
		return errors.New(TagNotImplemented, "the native backend knows no features of the processors for arm64 yet: leave out -cpu, or build through C (-backend c)")
	case o.Debug:
		return errors.New(TagNotImplemented, "the native backend writes no debug information for arm64 yet: leave out -debug, or build through C (-backend c)")
	}
	return nil
}
