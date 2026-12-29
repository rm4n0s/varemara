//go:build unix

package main

import (
	"context"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/testutil"
)

// A pokedContext calls poke once, when somebody asks for its channel: exec.Cmd does
// that in Start, before there is a process.
type pokedContext struct {
	context.Context
	poke func()
}

func (c *pokedContext) Done() <-chan struct{} {
	if c.poke != nil {
		c.poke()
		c.poke = nil
	}
	return c.Context.Done()
}

// interruptSelf sends this process a SIGINT and waits until it is there.
func interruptSelf(t *testing.T) {
	t.Helper()
	got := make(chan os.Signal, 1)
	signal.Notify(got, os.Interrupt)
	defer signal.Stop(got)
	if err := syscall.Kill(os.Getpid(), syscall.SIGINT); err != nil {
		t.Fatal(err)
	}
	<-got
}

// TestInterruptWhileAProgramStarts: an interrupt that comes before the program of run
// or test is there does not leave the compiler waiting for a program that knows
// nothing of it. The program is in a group of its own here, as if the terminal had
// given the signal to the compiler alone.
// covers: VR-3281
func TestInterruptWhileAProgramStarts(t *testing.T) {
	if signal.Ignored(os.Interrupt) {
		t.Skip("whoever started the test ignores the signal")
	}
	for range 50 { // the session may take the signal before start or in it
		ctx, end := newSession()
		interruptSelf(t)
		cmd := exec.Command("sleep", "60")
		err := start(ctx, cmd)
		if err == nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
		appErr, ok := errors.FromError(err)
		if !ok || !appErr.HasRoute("start.Stopped") || stoppedCode(err) != 128+int(syscall.SIGINT) {
			t.Errorf("start gives %v", err)
		}
		if after := end(err); after != err {
			t.Errorf("the end of the session made %v of it", after)
		}
	}
	t.Run("in the start", func(t *testing.T) {
		ctx, end := newSession()
		poked := &pokedContext{Context: context.Background(), poke: func() { interruptSelf(t) }}
		cmd := exec.CommandContext(poked, "sleep", "60")
		cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
		if err := start(ctx, cmd); err != nil {
			t.Fatal(err)
		}
		wait(ctx, cmd)
		if status, ok := cmd.ProcessState.Sys().(syscall.WaitStatus); !ok || !status.Signaled() || status.Signal() != syscall.SIGINT {
			t.Errorf("the program ended with %v, want the interrupt", cmd.ProcessState)
		}
		if err := end(nil); err != nil {
			t.Errorf("the end of the session gives %v", err)
		}
	})
}

// TestSignalSeenByTheToolFirst: a C compiler that a signal has ended is no failure of
// the C compiler when the compiler gets the signal too, also when that is later. A
// signal for the C compiler alone is one. The C compiler is a script that ends itself.
// covers: VR-3280
func TestSignalSeenByTheToolFirst(t *testing.T) {
	driver := testutil.AnyCC(t)
	compiler := testutil.BuildCompiler(t)
	for _, tt := range []struct {
		name, script string
		want         int
	}{
		{"both", "(sleep 0.3; kill -TERM $PPID) >/dev/null 2>&1 &\n\tkill -TERM $$", 128 + int(syscall.SIGTERM)},
		{"the C compiler alone", "kill -TERM $$", exitError},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			tools, temporary := t.TempDir(), t.TempDir()
			cc := filepath.Join(tools, driver)
			script := "#!/bin/sh\ncase \" $* \" in\n*\" -o \"*)\n\t" + tt.script + "\n\t;;\nesac\nexec " + driver + " \"$@\"\n"
			if err := os.WriteFile(cc, []byte(script), 0o755); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(compiler, "run", "-backend", "c", "-no-cache", "-cc", cc, buildData+"app")
			cmd.Env = append(testutil.CompilerEnv(compiler), "TMPDIR="+temporary)
			cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
			out, _ := cmd.CombinedOutput() // it fails
			if code := cmd.ProcessState.ExitCode(); code != tt.want {
				t.Errorf("the compiler ended with %v, want the exit code %d\n%s", cmd.ProcessState, tt.want, out)
			}
			if left, err := os.ReadDir(temporary); err != nil || len(left) > 0 {
				t.Errorf("left in the directory of temporary files: %v %v", left, err)
			}
		})
	}
}

// TestEndOfASession: what a command says at its end when a signal has come, and when
// none has.
// covers: VR-3280
func TestEndOfASession(t *testing.T) {
	failed := errors.New("CCFailed", "the C compiler failed")
	for _, tt := range []struct {
		name    string
		signal  bool
		err     error
		want    int  // the exit code that the error gives
		changed bool // it is another error
	}{
		{"no signal, no error", false, nil, 0, false},
		{"no signal", false, failed, exitError, false},
		{"a signal, and the command has done its work", true, nil, 0, false},
		{"a signal, and an error that does not know of it", true, failed, 128 + int(syscall.SIGINT), true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if tt.signal && signal.Ignored(os.Interrupt) {
				t.Skip("whoever started the test ignores the signal")
			}
			_, end := newSession()
			if tt.signal {
				interruptSelf(t)
			}
			err := end(tt.err)
			if err == nil || tt.err == nil {
				if err != tt.err {
					t.Errorf("the error is %v, want %v", err, tt.err)
				}
				return
			}
			if (err != tt.err) != tt.changed || stoppedCode(err) != tt.want {
				t.Errorf("the error is %v with the exit code %d, want %d", err, stoppedCode(err), tt.want)
			}
			if appErr, ok := errors.FromError(err); tt.changed && (!ok || appErr.Tag != build.TagStopped || !appErr.HasRoute("session.end.Stopped")) {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

// TestCaught: a command that is still at work knows of a signal that has come, also
// when the session has not taken it yet, and of none when none has.
// covers: VR-3281
func TestCaught(t *testing.T) {
	if signal.Ignored(os.Interrupt) {
		t.Skip("whoever started the test ignores the signal")
	}
	for range 50 {
		ctx, end := newSession()
		if cause := caught(ctx); cause != nil {
			t.Errorf("before the signal: %v", cause)
		}
		interruptSelf(t)
		if cause, ok := caught(ctx).(signalCause); !ok || cause.signal != syscall.SIGINT {
			t.Errorf("after the signal: %v", caught(ctx))
		}
		if err := end(nil); err != nil {
			t.Errorf("the end of the session gives %v", err)
		}
	}
	if cause := caught(context.Background()); cause != nil {
		t.Errorf("without a session: %v", cause)
	}
}
