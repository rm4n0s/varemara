package main

import (
	"io"
	"os"
	"os/exec"
	"reflect"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/rm4n0s/errors"
)

// TestParseFuzzList: what the program of the tests writes for -fuzz-list.
// covers: VR-2314 VR-2316
func TestParseFuzzList(t *testing.T) {
	for _, tt := range []struct {
		name, text string
		pkg        string
		names      []string
	}{
		{"two functions", "package example.org/x\nFuzzA\nFuzzB\n", "example.org/x", []string{"FuzzA", "FuzzB"}},
		{"none", "package p\n", "p", nil},
		{"nothing", "", "", nil},
		{"blank lines", "\npackage p\n\nFuzzA\n\n", "p", []string{"FuzzA"}},
	} {
		pkg, names := parseFuzzList(tt.text)
		if pkg != tt.pkg || !reflect.DeepEqual(names, tt.names) {
			t.Errorf("%s: %q, %v; want %q, %v", tt.name, pkg, names, tt.pkg, tt.names)
		}
	}
}

// TestCheckFuzzTime: a time above 0, or a number of runs above 0 and an x.
func TestCheckFuzzTime(t *testing.T) {
	for span, ok := range map[string]bool{"10s": true, "1m30s": true, "250ms": true, "1x": true, "1000x": true,
		"": false, "0s": false, "-1s": false, "soon": false, "0x": false, "-3x": false, "x": false, "1.5x": false, "10": false} {
		if err := checkFuzzTime(span); (err == nil) != ok {
			t.Errorf("checkFuzzTime(%q) = %v, want ok %v", span, err, ok)
		}
	}
}

// TestFuzzToolIsInternal: the row of the tool is in the table, and no user can call it (the
// tools of the users, lsp among them, can be called):
// "varemara fuzz" is an unknown command, and "varemara dev tool fuzz" still builds it.
func TestFuzzToolIsInternal(t *testing.T) {
	row, ok := lookupTool(tools, "fuzz")
	if !ok || !row.internal || row.dir != "fuzz" {
		t.Fatalf("lookupTool(fuzz) = %v, %v", row, ok)
	}
	for _, name := range []string{"fmt", "vet", "doc", "lsp", "play"} {
		if row, ok := lookupTool(tools, name); !ok || row.internal {
			t.Errorf("%s: %v, %v", name, row, ok)
		}
	}
	if _, found, err := runTool(t.Context(), tools, "fuzz", nil, nil, nil); found || err != nil {
		t.Errorf("runTool(fuzz) found a command for a user: %v, %v", found, err)
	}
}

// TestRunProgramGroup: a SIGTERM that the compiler gets while a program runs in a group of its
// own ends the whole group, also the part that ignores SIGTERM (it gets the SIGKILL after
// groupGrace), and the call returns 143 with nothing left of the group; a program that ends by itself returns its own exit code.
// covers: VR-2333
func TestRunProgramGroup(t *testing.T) {
	for _, tt := range []struct {
		name, script string
		slow         bool // ignores SIGTERM: ends with the SIGKILL
	}{
		{"a program and its child", "sleep MARK & wait", false},
		{"a child that ignores SIGTERM", "trap '' TERM; sleep MARK & wait", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			mark := strconv.Itoa(1000 + time.Now().Nanosecond()%100000)
			script := strings.ReplaceAll(tt.script, "MARK", mark+".5")
			go func() {
				// Once the program runs.
				deadline := time.Now().Add(10 * time.Second)
				for time.Now().Before(deadline) {
					if out, _ := exec.Command("pgrep", "-f", "sleep "+mark).Output(); len(out) > 0 {
						break
					}
					time.Sleep(20 * time.Millisecond)
				}
				_ = syscall.Kill(os.Getpid(), syscall.SIGTERM)
			}()
			start := time.Now()
			code, err := runProgramGroup(t.Context(), "sh", "", []string{"-c", script}, nil, io.Discard, io.Discard)
			if err != nil || code != 128+int(syscall.SIGTERM) && code != 128+int(syscall.SIGKILL) {
				t.Errorf("runProgramGroup = %d, %v; want 143 (or 137)", code, err)
			}
			if took := time.Since(start); took > groupGrace+5*time.Second {
				t.Errorf("it took %v", took)
			}
			if out, _ := exec.Command("pgrep", "-f", "sleep "+mark).Output(); len(out) > 0 {
				t.Errorf("a process of the group is left: %s", out)
			}
		})
	}
	code, err := runProgramGroup(t.Context(), "sh", "", []string{"-c", "exit 7"}, nil, io.Discard, io.Discard)
	if err != nil || code != 7 {
		t.Errorf("a program that ends by itself: %d, %v; want 7", code, err)
	}
	_, err = runProgramGroup(t.Context(), "/nonexistent/none", "", nil, nil, io.Discard, io.Discard)
	if appErr, ok := errors.FromError(err); !ok || appErr.Tag != tagProgramStartFailed || !appErr.HasRoute("runProgramGroup.ProgramStartFailed") {
		t.Errorf("a program that is not there: %v", err)
	}
}
