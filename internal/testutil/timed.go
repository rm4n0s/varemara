package testutil

import (
	"context"
	"os"
	"os/exec"
	"strconv"
	"syscall"
	"testing"
	"time"
)

// timeoutTool is the command that ends a program after a time. It is part of
// Linux, and of macOS from version 27 on.
const timeoutTool = "timeout"

// outputDelay is how long the output of a program is still read when the program
// has ended and a process that it left behind holds the output open. Without it
// the limit of Timed is none for such a process: it may be one that no signal
// ends, as every new program for x86-64 on a Mac whose Rosetta hangs.
const outputDelay = 10 * time.Second

// Timed returns the command that runs the program with the arguments and ends
// it, with all that it started, after so many seconds: under the command timeout,
// or by a signal of the test on a machine without it, such as a Mac before macOS
// 27. TimedOut says whether that happened. The environment, the directory and the
// output are for the caller to set.
func Timed(t testing.TB, seconds int, program string, args ...string) *exec.Cmd {
	t.Helper()
	return timed(t, timeoutTool, seconds, program, args)
}

// timed is Timed with the name of the command timeout.
func timed(t testing.TB, tool string, seconds int, program string, args []string) *exec.Cmd {
	t.Helper()
	if path, err := exec.LookPath(tool); err == nil {
		cmd := exec.Command(path, append([]string{"-k", "5", strconv.Itoa(seconds), program}, args...)...)
		cmd.WaitDelay = outputDelay
		return cmd
	}
	ctx, stop := context.WithTimeout(t.Context(), time.Duration(seconds)*time.Second)
	t.Cleanup(stop)
	cmd := exec.CommandContext(ctx, program, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = outputDelay
	return cmd
}

// ExitCode returns the exit code of a command that has ended, and 128 plus its
// number for a signal, as a shell does. The timeout of Linux gives that code for a
// program that a signal ended; the one of a Mac ends by the signal itself, for
// which Go has the code -1, and so does a program that runs without the command.
func ExitCode(state *os.ProcessState) int {
	if status, ok := state.Sys().(syscall.WaitStatus); ok && status.Signaled() {
		return 128 + int(status.Signal())
	}
	return state.ExitCode()
}

// TimedOut reports whether a command of Timed that has ended was ended for its
// time: timeout gives the exit code 124, or 137 when the program did not end at its
// first signal, and without that command the program has ended by SIGKILL.
func TimedOut(state *os.ProcessState) bool {
	code := ExitCode(state)
	return code == timedOutExit || code == 128+int(syscall.SIGKILL)
}
