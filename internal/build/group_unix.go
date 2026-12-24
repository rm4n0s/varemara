//go:build unix

package build

import (
	"os/exec"
	"syscall"
	"time"
)

// ownGroup makes the tool the leader of a process group of its own, which has
// what the tool starts (the compiler proper, the assembler and the linker of gcc),
// and asks all of it to end when the context of the command ends.
func ownGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	endWithParent(cmd.SysProcAttr)
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM) }
}

// endGroup waits for what is left of the group of a tool that was stopped, and ends
// it after toolGrace: the linker, say, takes its own temporary files away.
func endGroup(cmd *exec.Cmd) {
	for end := time.Now().Add(toolGrace); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		if syscall.Kill(-cmd.Process.Pid, 0) != nil {
			return // nobody is left
		}
	}
	_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
}

// stopSignal reports whether one of the signals that stop a build has ended the tool.
func stopSignal(cmd *exec.Cmd) bool {
	if cmd.ProcessState == nil {
		return false // it was not started
	}
	status, ok := cmd.ProcessState.Sys().(syscall.WaitStatus)
	if !ok || !status.Signaled() {
		return false
	}
	switch status.Signal() {
	case syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP:
		return true
	}
	return false
}
