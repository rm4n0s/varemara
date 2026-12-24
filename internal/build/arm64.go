package build

import (
	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/asm"
)

// What the native backend does not do for arm64: a build says so in place of making a
// program without it.

// processor returns the name of the processor that the build is for.
func (o *Options) processor() string { return targetOf(o.Target, "").Processor }

// arm64 reports whether the build is for arm64.
func (o *Options) arm64() bool { return o.processor() == asm.ARM64 }

// checkARM64 looks at the flags of a native build for arm64.
func (o *Options) checkARM64() error {
	if o.Checked {
		return errors.New(TagNotImplemented, "the checked mode of the native backend knows amd64 only; build through C (-backend c), which is checked on every target")
	}
	return nil
}
