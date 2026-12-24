package testutil

import (
	"bufio"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// TestEndBefore: the processes are ended before the panic of testing, and never in a
// run without a limit.
func TestEndBefore(t *testing.T) {
	for _, tt := range []struct {
		limit, after time.Duration
		ends         bool
	}{
		{0, 0, false},
		{10 * time.Minute, 10*time.Minute - endMargin, true},
		{10 * time.Second, 9 * time.Second, true},
		{time.Second, 900 * time.Millisecond, true},
	} {
		if after, ends := endBefore(tt.limit); after != tt.after || ends != tt.ends {
			t.Errorf("limit %v: %v, %t, want %v, %t", tt.limit, after, ends, tt.after, tt.ends)
		}
	}
}

// TestKillBelow: a process that was started by a child is ended with it, also in a
// group of its own, which the command timeout makes; the root itself is not.
func TestKillBelow(t *testing.T) {
	// The first shell waits for the second one, which says the number of its sleep.
	cmd := exec.Command("sh", "-c", `sh -c 'sleep 300 & echo $!; wait'; echo over; read line`)
	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	})
	lines := bufio.NewReader(out)
	first, err := lines.ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	sleeper, err := strconv.Atoi(strings.TrimSpace(first))
	if err != nil {
		t.Fatal(err)
	}
	if n := killBelow(cmd.Process.Pid); n != 2 {
		t.Errorf("%d processes were below the shell, want 2", n)
	}
	if line, err := lines.ReadString('\n'); err != nil || line != "over\n" {
		t.Errorf("the shell says %q (%v), want that its child is over", line, err)
	}
	if err := in.Close(); err != nil {
		t.Fatal(err)
	}
	waitGone(t, sleeper)
}

// waitGone waits until there is no process with the number, whose parent has ended:
// the system takes it away.
func waitGone(t *testing.T, pid int) {
	t.Helper()
	for range 100 {
		if syscall.Kill(pid, 0) == syscall.ESRCH {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	_ = syscall.Kill(pid, syscall.SIGKILL)
	t.Errorf("the process %d runs on", pid)
}
