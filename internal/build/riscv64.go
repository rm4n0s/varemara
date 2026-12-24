package build

import (
	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/asm"
)

// What the native backend does not do for RISC-V: a build says so in place of making
// a program without it.

// riscv64 reports whether the build is for RISC-V.
func (o *Options) riscv64() bool { return o.processor() == asm.RISCV64 }

// checkRISCV64 looks at the flags of a native build for RISC-V.
func (o *Options) checkRISCV64() error {
	if o.Checked {
		return errors.New(TagNotImplemented, "the checked mode of the native backend knows amd64 only; build through C (-backend c), which is checked on every target")
	}
	return nil
}
