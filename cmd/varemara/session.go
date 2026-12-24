package main

import (
	"context"
	"os"
	"os/exec"
	"os/signal"
	"slices"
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
	watched []os.Signal    // the signals that the session takes
	signals chan os.Signal // where they come in
	stop    context.CancelCauseFunc
	settle  chan chan struct{} // asks for the signals that have arrived to be passed; the answer is the close
	done    chan struct{}      // closed when the command has done its work
	left    chan struct{}      // closed when nobody takes signals any more

	mu       sync.Mutex
	programs map[*exec.Cmd]bool // the programs that run
}

type sessionKey struct{}

// newSession starts to watch the signals and returns the context of the command,
// which has the session, and the function that ends it (session.end). A signal that
// whoever started the compiler has set to be ignored (nohup) stays so.
func newSession() (context.Context, func(err error) error) {
	s := &session{signals: make(chan os.Signal, 8), programs: map[*exec.Cmd]bool{}, settle: make(chan chan struct{}), done: make(chan struct{}), left: make(chan struct{})}
	ctx, stop := context.WithCancelCause(context.WithValue(context.Background(), sessionKey{}, s))
	s.stop = stop
	for _, sig := range []os.Signal{os.Interrupt, syscall.SIGTERM, syscall.SIGHUP} {
		if !signal.Ignored(sig) {
			s.watched = append(s.watched, sig)
			signal.Notify(s.signals, sig)
		}
	}
	go func() {
		defer close(s.left)
		for {
			select {
			case sig := <-s.signals:
				s.pass(sig)
			case answer := <-s.settle:
				s.drain()
				close(answer)
			case <-s.done:
				return
			}
		}
	}()
	return ctx, func(err error) error { return s.end(ctx, err) }
}

// end ends the session of a command that has done its work, or failed with err. It
// returns the error of the command. That is Stopped when a signal had come and the
// command failed without knowing of it.
func (s *session) end(ctx context.Context, err error) error {
	signal.Stop(s.signals) // what has arrived is in the channel now
	close(s.done)
	<-s.left
	s.drain()
	s.stop(nil)
	var cause signalCause
	if err != nil && !errors.As(err, &cause) && errors.As(context.Cause(ctx), &cause) {
		return errors.NewErrf(build.TagStopped, "the command was stopped: %w", cause)
	}
	return err
}

// drain passes the signals that have come in. Only one goroutine may take them at a
// time.
func (s *session) drain() {
	for len(s.signals) > 0 {
		s.pass(<-s.signals)
	}
}

// caught returns the signalCause of a signal that the process has got, also when the
// session has not seen it yet, and nil when there was none. It is for a command that
// is still at work: the session has not ended.
func caught(ctx context.Context) error {
	s, _ := ctx.Value(sessionKey{}).(*session)
	if s == nil || len(s.watched) == 0 {
		return context.Cause(ctx)
	}
	// Stop returns when what has arrived is in every channel, s.signals too.
	arrived := make(chan os.Signal, 1)
	signal.Notify(arrived, s.watched...)
	signal.Stop(arrived)
	s.settled()
	return context.Cause(ctx)
}

// settled returns when every signal that was in s.signals at the call has ended the
// context and has been sent to the programs. The caller does not have the lock.
func (s *session) settled() {
	answer := make(chan struct{})
	s.settle <- answer
	<-answer
}

// pass ends the context, and sends the signal to every program that runs. An
// interrupt is not sent: the terminal gives it to the program too, which may have a
// use for it, and the compiler waits for what it does, as "go run" does.
func (s *session) pass(sig os.Signal) {
	if number, ok := sig.(syscall.Signal); ok {
		s.stop(signalCause{number}) // before the lock, which start holds
	}
	if sig == os.Interrupt {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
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

// start starts the program, unless a signal came before. An interrupt that comes while
// the program is being started is sent to it: the terminal may have given it to the
// compiler alone. It fails with ProgramStartFailed and with build.TagStopped.
func start(ctx context.Context, cmd *exec.Cmd) error {
	s, _ := ctx.Value(sessionKey{}).(*session)
	if s != nil {
		if slices.Contains(s.watched, os.Interrupt) {
			early := make(chan os.Signal, 1)
			signal.Notify(early, os.Interrupt)
			defer func() {
				signal.Stop(early) // what has arrived is in the channel now
				if len(early) > 0 && cmd.Process != nil {
					_ = cmd.Process.Signal(os.Interrupt) // one that has ended needs none
				}
			}()
		}
		s.settled()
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
