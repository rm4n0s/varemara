package testutil

import (
	"fmt"
	"os"
	"sync"
	"syscall"
	"time"
)

// The package testing ends a run that reaches -test.timeout with a panic, in which no
// test cleans up: the compilers and the programs that the tests have started run on
// without a parent, each up to its own limit, and take the processor from what runs
// next.

// endMargin is how long before the limit of a run EndChildren ends the processes. The
// list of them takes a second on a busy machine.
const endMargin = 5 * time.Second

// endBefore is when the processes of a run with the limit given are ended: endMargin
// before it, and for a short one at nine tenths. A run without a limit, 0, has no such
// time.
func endBefore(limit time.Duration) (after time.Duration, ends bool) {
	if limit <= 0 {
		return 0, false
	}
	return max(limit-endMargin, limit*9/10), true
}

// EndChildren ends every process that this one has started, and those that they have
// started, shortly before the limit of the run, which is the value of -test.timeout,
// and goes on with it until the panic of testing: what a test starts in between is
// ended too. A TestMain calls it, and calls the function that it returns when the
// tests have ended.
func EndChildren(limit time.Duration) (stop func()) {
	after, ends := endBefore(limit)
	if !ends {
		return func() {}
	}
	stopped := make(chan struct{})
	go func() {
		select {
		case <-stopped:
			return
		case <-time.After(after):
		}
		fmt.Fprintf(os.Stderr, "the tests reach their limit of %v (-test.timeout): what they have started is ended, and the failures below this line can come from that\n", limit)
		for {
			killBelow(os.Getpid())
			select {
			case <-stopped:
				return
			case <-time.After(endMargin / 10):
			}
		}
	}()
	return sync.OnceFunc(func() { close(stopped) })
}

// killBelow ends the processes that have root as an ancestor, root excluded, and
// returns how many there were.
func killBelow(root int) int {
	list := below(root)
	for _, p := range list {
		_ = syscall.Kill(p.pid, syscall.SIGKILL) // it may have ended by itself
	}
	return len(list)
}
