package build

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"runtime"
	"sync"
	"time"

	"github.com/rm4n0s/errors"
)

// A build that is asked to stop, by a signal that the command caught, ends at the
// next place that looks (goOn), and ends the tool that it waits for (runTool). It
// ends as it does after any other error, so what it takes away behind itself is
// taken away then too (SPEC §22.14).

// context returns the context of the build.
func (o *Options) context() context.Context {
	if o.Context == nil {
		return context.Background()
	}
	return o.Context
}

// goOn fails with Stopped when the context has ended.
func goOn(ctx context.Context) error {
	if ctx.Err() == nil {
		return nil
	}
	return errors.NewErrf(TagStopped, "the build was stopped: %w", context.Cause(ctx))
}

// toolGrace is how long a tool that is stopped has to end by itself.
const toolGrace = 2 * time.Second

// tool returns the command of a program that the build starts, for runTool.
func tool(ctx context.Context, path string, args ...string) *exec.Cmd {
	if ctx.Done() == nil {
		// Nothing stops the build but what stops the tool too: the signals of
		// the terminal, which go to the group of the compiler.
		return exec.Command(path, args...)
	}
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.WaitDelay = toolGrace
	ownGroup(cmd)
	return cmd
}

// signalGrace is how long a build waits for a signal that has ended its tool.
const signalGrace = 5 * time.Second

// runTool runs a command of tool, with the same context. When that ends first, the
// tool and what it has started are asked to end, and are ended after toolGrace. When
// a signal that stops a build has ended the tool, runTool waits for the context to end
// too: a signal for the whole group of the compiler also ends a tool that is just being
// started, perhaps before the compiler has seen it. If that does not happen, the signal
// was for the tool alone.
func runTool(ctx context.Context, cmd *exec.Cmd) error {
	runtime.LockOSThread() // endWithParent
	defer runtime.UnlockOSThread()
	err := cmd.Run()
	if ctx.Done() != nil && stopSignal(cmd) {
		select {
		case <-ctx.Done():
		case <-time.After(signalGrace):
		}
	}
	if ctx.Err() != nil && cmd.Process != nil {
		endGroup(cmd)
	}
	return err
}

// toolOutput is runTool that returns what the tool wrote to its standard output.
func toolOutput(ctx context.Context, cmd *exec.Cmd) ([]byte, error) {
	var out bytes.Buffer
	cmd.Stdout = &out
	err := runTool(ctx, cmd)
	return out.Bytes(), err
}

// toolSaid is runTool that returns everything that the tool wrote.
func toolSaid(ctx context.Context, cmd *exec.Cmd) (string, error) {
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	err := runTool(ctx, cmd)
	return out.String(), err
}

// The phases at which a build or run can be made to wait, for the tests of the compiler
// (SPEC §16.1, VAREMARA_TEST_STOP).
const (
	stopListed  = "listed"  // the files of the package are known, and none is read
	stopLowered = "lowered" // the program is in its lowered form
	stopWritten = "written" // the program is whole and has its temporary name
	stopRunning = "running" // the compiler has started the program
)

// waitingSuffix is the end of the name of the file that says that a build waits.
const waitingSuffix = ".waiting"

// A testStop makes a command wait at one phase, once, until the file go is there. A
// file with waitingSuffix behind that name says that the build has come so far. A
// nil one does nothing.
type testStop struct {
	ctx    context.Context
	phase  string
	goFile string
	once   sync.Once
}

// newTestStop returns the stop that the environment asks for, or nil.
func newTestStop(ctx context.Context) *testStop {
	phase, goFile := os.Getenv("VAREMARA_TEST_STOP"), os.Getenv("VAREMARA_TEST_GO")
	if phase == "" || goFile == "" {
		return nil
	}
	return &testStop{ctx: ctx, phase: phase, goFile: goFile}
}

// TestProgramStarted marks the running phase for tests of signals to the compiler.
func TestProgramStarted(ctx context.Context) {
	newTestStop(ctx).at(stopRunning)
}

// at waits when the build is to stop at the phase, or until its context ends.
func (s *testStop) at(phase string) {
	if s == nil || s.phase != phase {
		return
	}
	s.once.Do(func() {
		_ = os.WriteFile(s.goFile+waitingSuffix, nil, 0o644) // a test that does not find it fails
		for {
			if _, err := os.Stat(s.goFile); err == nil {
				return
			}
			select {
			case <-s.ctx.Done():
				return
			case <-time.After(5 * time.Millisecond):
			}
		}
	})
}

// TagStopped is the tag of the error of Build when its context ended before the
// program had its name.
const TagStopped = "Stopped"
