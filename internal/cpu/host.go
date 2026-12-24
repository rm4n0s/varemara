//go:build !darwin

package cpu

import (
	"os"
	"runtime"
)

// cpuinfo is where Linux says what the processor has, less what the system
// does not allow: without the saving of the ymm registers it names no avx.
const cpuinfo = "/proc/cpuinfo"

// Host returns the features of the processor that the compiler runs on. It
// fails with the tag HostUnknown on a system that does not say it.
func Host() (Features, error) { return host(cpuinfo, runtime.GOARCH) }

// Name returns the name of the processor that the compiler runs on, as its maker
// writes it, or "" on a system that does not say it.
func Name() string {
	text, err := os.ReadFile(cpuinfo)
	if err != nil {
		return "" // another system
	}
	return infoName(string(text))
}
