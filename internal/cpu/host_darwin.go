package cpu

import (
	"runtime"
	"syscall"
)

// Host returns the features of the processor that the compiler runs on. It
// never fails on macOS: a feature that the system does not name is not there.
func Host() (Features, error) {
	number := func(name string) uint32 {
		n, err := syscall.SysctlUint32(name)
		if err != nil {
			return 0 // an older system does not have the name
		}
		return n
	}
	text := func(name string) string {
		s, err := syscall.Sysctl(name)
		if err != nil {
			return ""
		}
		return s
	}
	return darwinFeatures(runtime.GOARCH, number, text), nil
}

// Name returns the name of the processor that the compiler runs on, as its maker
// writes it, or "" when the system does not say it.
func Name() string {
	name, err := syscall.Sysctl("machdep.cpu.brand_string")
	if err != nil {
		return ""
	}
	return name
}
