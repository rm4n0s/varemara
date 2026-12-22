package main

import (
	"context"
	"os"
	"os/exec"
	"os/signal"
	"sync"
	"syscall"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/build"
)

// A session is one command, from its start to its end, and what a signal does in
// it (SPEC §22.14). The signals that end a program do not end the compiler at once:
// they end the context of the command, so a build stops and every temporary file is
// taken away; and a program that runs meanwhile is told.
type session struct {
	signals chan os.Signal
	stop    context.CancelCauseFunc

	mu       sync.Mutex
	programs map[*exec.Cmd]bool // the programs that run
}

type sessionKey struct{}

// newSession starts to watch the signals and returns the context of the command,
// which has the session, and the function that ends it. A signal that whoever
// started the compiler has set to be ignored (nohup) stays so.
func newSession() (context.Context, func()) {
	s := &session{signals: make(chan os.Signal, 8), programs: map[*exec.Cmd]bool{}}
	ctx, stop := context.WithCancelCause(context.WithValue(context.Background(), sessionKey{}, s))
	s.stop = stop
	for _, sig := range []os.Signal{os.Interrupt, syscall.SIGTERM, syscall.SIGHUP} {
		if !signal.Ignored(sig) {
			signal.Notify(s.signals, sig)
		}
	}
	done := make(chan struct{})
	go func() {
		for {
			select {
			case sig := <-s.signals:
				s.pass(sig)
			case <-done:
				return
			}
		}
	}()
	return ctx, func() {
		signal.Stop(s.signals)
		close(done)
		stop(nil)
	}
}

// pass ends the context, and sends the signal to every program that runs. An
// interrupt is not sent: the terminal gives it to the program too, which may have a
// use for it, and the compiler waits for what it does, as "go run" does.
func (s *session) pass(sig os.Signal) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if number, ok := sig.(syscall.Signal); ok {
		s.stop(signalCause{number})
	}
	if sig == os.Interrupt {
		return
	}
	for cmd := range s.programs {
		_ = cmd.Process.Signal(sig) // one that has ended needs none
	}
}

// contextOf returns the context of the options, which a test may leave out.
func contextOf(opts build.Options) context.Context {
	if opts.Context == nil {
		return context.Background()
	}
	return opts.Context
}

// start starts the program, unless a signal came before. It fails with
// ProgramStartFailed and with build.TagStopped.
func start(ctx context.Context, cmd *exec.Cmd) error {
	s, _ := ctx.Value(sessionKey{}).(*session)
	if s != nil {
		s.mu.Lock()
		defer s.mu.Unlock()
	}
	if ctx.Err() != nil {
		return errors.NewErrf(build.TagStopped, "the program was not started: %w", context.Cause(ctx))
	}
	if err := cmd.Start(); err != nil {
		return errors.NewErr(tagProgramStartFailed, err).SetMetadata("program", cmd.Path)
	}
	if s != nil {
		s.programs[cmd] = true
	}
	return nil
}

// wait waits for a program of start.
func wait(ctx context.Context, cmd *exec.Cmd) {
	// Wait fails for every program that does not end with 0: what the
	// program did is in its state.
	_ = cmd.Wait()
	if s, ok := ctx.Value(sessionKey{}).(*session); ok {
		s.mu.Lock()
		defer s.mu.Unlock()
		delete(s.programs, cmd)
	}
}

// A signalCause is why the context of a session has ended.
type signalCause struct{ signal syscall.Signal }

func (c signalCause) Error() string { return "the compiler got the signal " + c.signal.String() }

// stoppedCode is the exit code of a command that ended with the error: 128 plus the
// number of the signal that stopped it, and exitError for any other error.
func stoppedCode(err error) int {
	var cause signalCause
	if errors.As(err, &cause) {
		return 128 + int(cause.signal)
	}
	return exitError
}
