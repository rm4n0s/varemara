package testutil

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestParseProcesses(t *testing.T) {
	got := parseProcesses("    1     0 Ss   /sbin/launchd\n46632   356 S+   /private/tmp/a dir/varemara-test-1/tests\n\n  PID  PPID STAT COMM\n   77     1 Z    \n")
	want := []process{
		{pid: 1, ppid: 0, state: "Ss", exe: "/sbin/launchd"},
		{pid: 46632, ppid: 356, state: "S+", exe: "/private/tmp/a dir/varemara-test-1/tests"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
	if isTestProgram(got[0]) || !isTestProgram(got[1]) {
		t.Errorf("the test program is not found: %+v", got)
	}
}

func TestMacTimes(t *testing.T) {
	for _, tt := range []struct{ text, want string }{
		{"  0:01.50   0:02.00 01:05\n", "1.5 s of user time and 0.5 s of system time in 65.0 s"},
		{"61:00.00 62:00.00 02:00:01", "3660.0 s of user time and 60.0 s of system time in 7201.0 s"},
		{"0:00.00 0:00.00 1-00:00:02", "0.0 s of user time and 0.0 s of system time in 86402.0 s"},
		{"", "no times"},
		{"0:00.00 0:00.00 soon", "no times"},
		{"0:00.00 0:00.00 x-1:00", "no times"},
		{"0:00.00 0:00.00 1:2:3:4", "no times"},
	} {
		if got := macTimes(tt.text); got != tt.want {
			t.Errorf("macTimes(%q) = %q, want %q", tt.text, got, tt.want)
		}
	}
}

func TestMacThreadStates(t *testing.T) {
	const ps = `USER              PID   TT   %CPU STAT PRI     STIME     UTIME COMMAND
somebody        46632   ??    0.4 S    20T   0:00.01   0:00.00 /tmp/varemara-test-1/tests 1.5 Z x
                46632         0.0 S    31T   0:00.00   0:00.00
                46632        99.9 R    31T   0:00.00   0:09.00
`
	got := macThreadStates(ps)
	for _, w := range []string{"    3 threads\n", "        2  state and wait: S ", "        1  state and wait: R "} {
		if !strings.Contains(got, w) {
			t.Errorf("no %q in\n%s", w, got)
		}
	}
	if got := macThreadStates(""); got != "" {
		t.Errorf("a process that is gone has the threads %q", got)
	}
}

func TestSampleBlocks(t *testing.T) {
	const report = `Analysis of sampling tests (pid 7) every 10 milliseconds
----

Call graph:
    80 Thread_1   DispatchQueue_1: com.apple.main-thread  (serial)
    + 80 start  (in dyld) + 6652  [0x18ea5a054]
    +   80 main_TestX  (in tests) + 16  [0x102298b9c]
    80 Thread_2
    + 80 thread_start  (in libsystem_pthread.dylib) + 8  [0x18ee1]
    +   80 ???  (in tests)  load address 0x102268000 + 0x13d28  [0x10227bd28]
    79 Thread_3: worker
      79 thread_start  (in libsystem_pthread.dylib) + 8  [0x18ee1]
        79 ???  (in tests)  load address 0x102268000 + 0x13d30  [0x10227bd30]

Total number in stack (recursive counted multiple, when >=5):
        5       thread_start  (in libsystem_pthread.dylib) + 0  [0x18ee1]
`
	got := groupBlocks(sampleBlocks(report))
	for _, w := range []string{"2 thread(s) with this stack", "1 thread(s) with this stack", "main_TestX  (in tests)\n"} {
		if !strings.Contains(got, w) {
			t.Errorf("no %q in\n%s", w, got)
		}
	}
	for _, w := range []string{"0x", "Total number", "Thread_"} {
		if strings.Contains(got, w) {
			t.Errorf("%q is in\n%s", w, got)
		}
	}
	if got := sampleBlocks("nothing"); got != nil {
		t.Errorf("a report without a call graph has the stacks %q", got)
	}
}

// TestMacStacks: what the report of a hung program says for each way that sample
// ends, with a script in the place of sample, so that every system runs it.
func TestMacStacks(t *testing.T) {
	const graph = `for a; do file="$a"; done; printf 'Call graph:\n    8 Thread_1\n    + 8 main_Hang  (in tests) + 16  [0x1]\n\nTotal\n' > "$file"`
	for _, tt := range []struct {
		name, script string
		limit        time.Duration
		want         string
	}{
		{"answers", graph, time.Minute, "1 thread(s) with this stack:\n    main_Hang  (in tests)\n"},
		{"refuses", "echo no such process; exit 1", time.Minute, "could not be read: exit status 1)\nno such process\n"},
		// The sleep stays behind the script and holds its output open.
		{"hangs", "sleep 20; exit 0", 500 * time.Millisecond, "sample did not answer in time"},
		{"writes no file", "exit 0", time.Minute, "could not be read: open "},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "sample"), []byte("#!/bin/sh\n"+tt.script+"\n"), 0o755); err != nil {
				t.Fatal(err)
			}
			t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
			ctx, stop := context.WithTimeout(t.Context(), tt.limit)
			defer stop()
			start := time.Now()
			got := macStacks(ctx, 7)
			if !strings.Contains(got, tt.want) {
				t.Errorf("no %q in\n%s", tt.want, got)
			}
			if took := time.Since(start); took > 15*time.Second {
				t.Errorf("took %v", took)
			}
		})
	}
}
