//go:build !unix

package build

import "os/exec"

// ownGroup leaves the tool as it is on a system without the process groups of
// Unix: when the context of the command ends, the tool is ended, and not what it
// has started.
func ownGroup(*exec.Cmd) {}

// endGroup does nothing there.
func endGroup(*exec.Cmd) {}

// stopSignal says there that no signal has ended the tool.
func stopSignal(*exec.Cmd) bool { return false }
