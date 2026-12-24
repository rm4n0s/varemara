//go:build unix && !linux

package build

import "syscall"

// endWithParent does nothing on a system that has no such signal.
func endWithParent(*syscall.SysProcAttr) {}
