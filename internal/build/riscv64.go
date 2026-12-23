package build

import (
	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/asm"
)

// What the native backend does not do for RISC-V: a build says so in place of making
// a program without it.

// riscv64 reports whether the build is for RISC-V.
func (o *Options) riscv64() bool { return o.processor() == asm.RISCV64 }

// NoDebugInfo reports whether the build cannot write what a debugger reads: a
// program gets none then when the call does not ask for it.
func (o *Options) NoDebugInfo() bool { return o.ChooseBackend() == BackendNative && o.riscv64() }

// checkRISCV64 looks at the flags of a native build for RISC-V.
func (o *Options) checkRISCV64() error {
	switch {
	case o.Checked:
		return errors.New(TagNotImplemented, "the checked mode of the native backend knows amd64 only")
	case o.asksStack():
		return errors.New(TagNotImplemented, "how much stack a program takes is not known from the native backend for riscv64 yet: ask of a build through C (-backend c)")
	case o.Flow != "":
		return errors.New(TagNotImplemented, "the native backend does not say where the calls and loops of a program for riscv64 are yet: leave out -flow, or build through C (-backend c)")
	case o.Lib != "":
		return errors.New(TagNotImplemented, "the native backend makes no library for riscv64")
	case o.Debug:
		return errors.New(TagNotImplemented, "the native backend writes no debug information for riscv64: leave out -debug")
	}
	return nil
}
