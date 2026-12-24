//go:build unix

package build

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/rm4n0s/errors"
)

// waitFor waits until the condition holds, for a minute.
func waitFor(t *testing.T, what string, holds func() bool) {
	t.Helper()
	for end := time.Now().Add(time.Minute); !holds(); time.Sleep(5 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("after a minute: %s", what)
		}
	}
}

// TestRunToolStops: when the context ends, a tool ends with everything that it has
// started, also when it does not want to. One that hears has the time to take its
// temporary files away.
func TestRunToolStops(t *testing.T) {
	for _, tt := range []struct {
		name, script string
		clean        bool
	}{
		{"a tool that waits", `sleep 600 & echo $! > "$0"; wait`, false},
		{"one that does not hear", `trap "" TERM; sh -c 'trap "" TERM; echo $$ > "$0"; while :; do sleep 0.05; done' "$0"`, false},
		{"one that cleans up, and what it has started", `trap ": > $0.first; exit 1" TERM; sh -c 'trap ": > $0.second; exit 1" TERM; echo $$ > "$0"; while :; do sleep 0.05; done' "$0" & while :; do sleep 0.05; done`, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			file := filepath.Join(t.TempDir(), "pid")
			ctx, stop := context.WithCancel(t.Context())
			defer stop()
			ended := make(chan error)
			go func() { ended <- runTool(ctx, tool(ctx, "sh", "-c", tt.script, file)) }()
			var pid int
			waitFor(t, "the tool has not started", func() bool {
				text, err := os.ReadFile(file)
				pid, _ = strconv.Atoi(strings.TrimSpace(string(text)))
				return err == nil && pid > 0
			})
			stop()
			if err := <-ended; err == nil {
				t.Error("the tool ended well")
			}
			if tt.clean {
				for _, name := range []string{".first", ".second"} {
					if _, err := os.Stat(file + name); err != nil {
						t.Errorf("a program was ended before it could clean up: %v", err)
					}
				}
			}
			waitFor(t, "what the tool started runs on", func() bool { return syscall.Kill(pid, 0) != nil || zombie(pid) })
		})
	}
}

// TestRunToolWaitsForTheSignal: when a signal has ended the tool, runTool gives the
// context the time to end by the same signal. For a tool that ended in another way it
// does not wait.
// covers: VR-3280
func TestRunToolWaitsForTheSignal(t *testing.T) {
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	file := filepath.Join(t.TempDir(), "pid")
	ended := make(chan error, 1)
	go func() {
		ended <- runTool(ctx, tool(ctx, "sh", "-c", `echo $$ > "$0.new"; mv "$0.new" "$0"; kill -TERM $$`, file))
	}()
	waitFor(t, "the tool has not ended", func() bool {
		text, err := os.ReadFile(file)
		pid, _ := strconv.Atoi(strings.TrimSpace(string(text)))
		return err == nil && syscall.Kill(pid, 0) != nil
	})
	select {
	case err := <-ended:
		t.Errorf("runTool did not wait: %v", err)
	case <-time.After(100 * time.Millisecond):
		stop()
		if err := <-ended; err == nil {
			t.Error("the tool ended well")
		}
	}

	for _, script := range []string{"exit 1", "kill -KILL $$"} {
		began := time.Now()
		if err := runTool(t.Context(), tool(t.Context(), "sh", "-c", script)); err == nil {
			t.Errorf("%s: the tool ended well", script)
		}
		if took := time.Since(began); took >= signalGrace {
			t.Errorf("%s: runTool waited for %v", script, took)
		}
	}
}

// zombie reports whether the process has ended and nobody has asked for its code.
func zombie(pid int) bool {
	text, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	return err == nil && strings.Contains(string(text), ") Z ")
}

// TestStopped: a build whose context has ended writes nothing and says why, by the
// route of the place that looked.
// covers: VR-2110
func TestStopped(t *testing.T) {
	stopped, stop := context.WithCancelCause(t.Context())
	stop(errors.New("Why", "somebody wants to go home"))
	out := filepath.Join(t.TempDir(), "app")
	_, err := Build(Options{Dir: testdata + "app", Output: out, Context: stopped})
	appErr, ok := errors.FromError(err)
	if !ok {
		t.Fatalf("expected *errors.Error, got %T: %v", err, err)
	}
	if !appErr.HasRoute("Build->goOn.Stopped") || !strings.Contains(err.Error(), "somebody wants to go home") {
		t.Errorf("%v, by the path %s", err, appErr.Route())
	}
	if got := names(t, filepath.Dir(out)); got != "" {
		t.Errorf("the directory has %q", got)
	}
}
