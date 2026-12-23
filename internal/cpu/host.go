//go:build !darwin

package cpu

import "runtime"

// Host returns the features of the processor that the compiler runs on. It
// fails with the tag HostUnknown on a system that does not say it.
func Host() (Features, error) { return host(cpuinfo, runtime.GOARCH) }
