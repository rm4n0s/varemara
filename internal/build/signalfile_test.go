package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/hosttest"
)

// TestRuntimeObjectOfSignals: the file of the function that a handler returns
// to is a part of a program that has signals, and the file of the threads that
// blocks the signals before the stack goes is the one of a program that has
// threads and signals; any other program has the files that it had (step 41.6).
func TestRuntimeObjectOfSignals(t *testing.T) {
	tests := []struct {
		name              string
		threads, signals  bool
		thread, tsig, sig bool
	}{
		{"neither", false, false, false, false, false},
		{"threads", true, false, true, false, false},
		{"signals", false, true, false, false, true},
		{"both", true, true, false, true, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := hasRuntimeObject(threadFile, tt.threads, tt.signals); got != tt.thread {
				t.Errorf("%s: %v, want %v", threadFile, got, tt.thread)
			}
			if got := hasRuntimeObject(threadSignalFile, tt.threads, tt.signals); got != tt.tsig {
				t.Errorf("%s: %v, want %v", threadSignalFile, got, tt.tsig)
			}
			if got := hasRuntimeObject(signalFile, tt.threads, tt.signals); got != tt.sig {
				t.Errorf("%s: %v, want %v", signalFile, got, tt.sig)
			}
			if !hasRuntimeObject("sys_sys_linux_amd64.s", tt.threads, tt.signals) {
				t.Error("the file of the system calls is not there")
			}
		})
	}
}

// TestSignalsInTheExecutable builds a program that asks for a signal natively and
// one that does not, and asks the symbols (-keep) for the function that the
// handler returns to: only the first has it.
func TestSignalsInTheExecutable(t *testing.T) {
	nativeOnly(t)
	const sigreturn = "vr_sigreturn"
	programs := map[string]struct {
		source string
		has    bool
	}{
		"without": {"package main\n\nfunc main() {\n\tprintln(42)\n}\n", false},
		"with": {`package main

import (
	"os"
	"os/signal"
	"sync"
)

func main() {
	c := sync.NewChan[os.Signal](1)
	signal.Notify(c, os.SIGUSR1)
	signal.Stop(c)
	c.Free()
}
`, true},
	}
	for name, p := range programs {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "main.vare"), []byte(p.source), 0o644); err != nil {
				t.Fatal(err)
			}
			keep := filepath.Join(t.TempDir(), "keep")
			bin := filepath.Join(t.TempDir(), "program")
			if _, err := Build(Options{Dir: dir, Output: bin, Backend: BackendNative, Keep: keep}); err != nil {
				t.Fatal(err)
			}
			symbols, err := os.ReadFile(filepath.Join(keep, "symbols.txt"))
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.Contains(string(symbols), sigreturn); got != p.has {
				t.Errorf("%s is there: %v, want %v", sigreturn, got, p.has)
			}
			if p.has {
				hosttest.LinuxAMD64(t, "the program, which was built and not run,")
				out, err := hosttest.Timed(t, 20, bin).CombinedOutput()
				if err != nil {
					t.Errorf("the program failed: %v\n%s", err, out)
				}
			}
		})
	}
}
