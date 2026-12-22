//go:build unix

package main

import (
	"context"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"time"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/build"
)

// groupGrace is how long the processes of a group have to end after the SIGTERM
// that runProgramGroup sends them, before they get the SIGKILL.
const groupGrace = 2 * time.Second

// runProgramGroup is runProgram for a program that starts others (the tool fuzz
// and its workers, SPEC §25.4): the program is the leader of a process group of
// its own, and when the compiler gets a SIGINT, SIGTERM or SIGHUP while it runs,
// it sends SIGTERM to the whole group, and SIGKILL to what is left after
// groupGrace, so that nothing runs on after the compiler. The call then returns
// (128 plus the number of the signal at least), and the deferred calls of the
// callers, which remove the work directory, run. The program does not read the
// terminal: a process group that is not the one of the terminal is stopped by
// the system when it does.
func runProgramGroup(ctx context.Context, path, dir string, args, env []string, stdout, stderr io.Writer) (int, error) {
	cmd := programCommand(build.Runner{}, path, dir, args, env, stdout, stderr)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	// Before the start, so that a signal that comes at once is not lost.
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
	defer signal.Stop(signals)
	if ctx.Err() != nil {
		return exitError, errors.NewErrf(build.TagStopped, "the program was not started: %w", context.Cause(ctx))
	}
	if err := cmd.Start(); err != nil {
		return exitError, errors.NewErr(tagProgramStartFailed, err).SetMetadata("program", path)
	}
	got := waitGroup(cmd, signals)
	return programExit(cmd, got), nil
}

// waitGroup waits for the program of cmd, the leader of a group of its own. When
// the compiler gets a signal of signals first, it ends the group (SIGTERM, and
// SIGKILL after groupGrace) and returns that signal; it returns 0 otherwise.
func waitGroup(cmd *exec.Cmd, signals <-chan os.Signal) syscall.Signal {
	group := -cmd.Process.Pid // the group has the number of its leader
	done := make(chan struct{})
	ended := make(chan syscall.Signal)
	go func() {
		select {
		case sig := <-signals:
			_ = syscall.Kill(group, syscall.SIGTERM)
			select {
			case <-done:
			case <-time.After(groupGrace):
				_ = syscall.Kill(group, syscall.SIGKILL)
			}
			s, _ := sig.(syscall.Signal)
			ended <- s
		case <-done:
			ended <- 0
		}
	}()
	_ = cmd.Wait()
	close(done)
	got := <-ended
	if got != 0 {
		// What is left of the group (a worker whose tool ended first) goes too.
		_ = syscall.Kill(group, syscall.SIGKILL)
	}
	return got
}
