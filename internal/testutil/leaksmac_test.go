package testutil

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// What leaks writes behind the output of the program (macOS 27.2).
const (
	noLeak  = "out\nProcess 1 is not debuggable.\nProcess 1: 186 nodes malloced for 16 KB\nProcess 1: 0 leaks for 0 total leaked bytes.\n\n"
	oneLeak = "out\nProcess 1: 186 nodes malloced for 16 KB\nProcess 1: 1 leak for 1024 total leaked bytes.\n\nSTACK OF 1 INSTANCE OF 'ROOT LEAK: <malloc in lose>':\n1   leak  0x102cac4f4 lose + 20\n====\n"
)

// TestLeakReport: a leak is reported without the output of the program, and an
// answer that says nothing of leaks is a failure, whatever its exit code is.
func TestLeakReport(t *testing.T) {
	for _, tt := range []struct {
		name  string
		exit  int
		out   string
		start string // of the report, or "" for none
		has   string
	}{
		{"no leak", 0, noLeak, "", ""},
		{"a leak", 1, oneLeak, "Process 1: 1 leak for 1024 total leaked bytes.\n", "lose + 20"},
		{"the program writes such a line", 1, "Process 2: 7 leaks for 9 total leaked bytes.\n" + oneLeak, "Process 1: 1 leak for ", "lose + 20"},
		{"no answer, exit code 0", 0, "out\n", "leaks did not look at the program, exit code 0:\nout\n", ""},
		{"no answer, exit code 1", 1, "out\n", "leaks did not look at the program, exit code 1:\nout\n", ""},
		{"it could not look", 2, "leaks: no such process\n", "leaks did not look at the program, exit code 2:\n", "no such process"},
		{"ended for its time", timedOutExit, "out\n", "the program was ended after 180 s under leaks, exit code 124, and the run before ended by itself: it hangs in some of its runs, or the machine is very busy\nout\n", ""},
		{"ended for its time behind the report", timedOutExit, noLeak, "the program was ended after 180 s under leaks, exit code 124,", ""},
		{"killed for its time", 137, "out\n", "the program was ended after 180 s under leaks, exit code 137,", "\nout\n"},
		{"a long report", 1, oneLeak + strings.Repeat("x", 2*maxLeakReport), "Process 1: 1 leak for ", "[cut]"},
	} {
		got := leakReport(tt.exit, tt.out)
		if (got == "") != (tt.start == "") || !strings.HasPrefix(got, tt.start) || !strings.Contains(got, tt.has) || len(got) > maxLeakReport+10 {
			t.Errorf("%s: %q, want a report that starts with %q and has %q", tt.name, got, tt.start, tt.has)
		}
	}
}

// TestMissingLeaks: only a Mac without the command does not look for leaks.
func TestMissingLeaks(t *testing.T) {
	for _, tt := range []struct {
		goos            string
		installed, says bool
	}{
		{"linux", false, false},
		{"darwin", true, false},
		{"darwin", false, true},
	} {
		if got := missingLeaks(tt.goos, func(string) bool { return tt.installed }); (got != "") != tt.says {
			t.Errorf("%s, installed %t: %q", tt.goos, tt.installed, got)
		}
	}
}

// TestBuildAndRunLeaks: a program of the variant that looks for leaks is run under
// leaks when it ends with 0, and what it does is what it did without that command.
func TestBuildAndRunLeaks(t *testing.T) {
	const quote = "'"
	fake := t.TempDir()
	script := "#!/bin/sh\n[ \"$1 $2 $3\" = \"--quiet --atExit --\" ] || exit 9\n\"$4\"\necho \"Process 1: 1 leak for 8 total leaked bytes.\"\nexit 1\n"
	if err := os.WriteFile(filepath.Join(fake, leaksTool), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", fake+string(os.PathListSeparator)+os.Getenv("PATH"))
	const report = "Process 1: 1 leak for 8 total leaked bytes.\n"
	for _, tt := range []struct {
		name, program string
		leaks         bool
		exit          int
		want          string
	}{
		{"asked", "echo out", true, 0, report},
		{"not asked", "echo out", false, 0, ""},
		{"a panic frees nothing", "echo out; exit 2", true, 2, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			compiler := fakeCompiler(t, `printf "%s\n" "#!/bin/sh" `+quote+tt.program+quote+` > "$4" && chmod +x "$4"`)
			got := buildAndRun(t, compiler, t.TempDir(), Variant{Name: "fake", Leaks: tt.leaks})
			if got.Leaks != tt.want || got.Exit != tt.exit || string(got.Output) != "out\n" {
				t.Errorf("leaks %q, exit code %d, output %q; want %q, %d and %q", got.Leaks, got.Exit, got.Output, tt.want, tt.exit, "out\n")
			}
		})
	}
}

// TestMacLeaks: the command of this Mac finds a block that a program of C lost, and
// none in one that frees its memory or that still points at it.
func TestMacLeaks(t *testing.T) {
	if !onMac {
		t.Skip("the command leaks is part of macOS; on this system the address sanitizer reports leaks")
	}
	if why := missingLeaks("darwin", have); why != "" {
		t.Skip(why)
	}
	cc := AnyCC(t)
	for _, tt := range []struct{ name, body, want string }{
		{"lost", "keep = malloc(1000); keep[0] = 1; keep = 0;", "1 leak for "},
		{"freed", "keep = malloc(1000); keep[0] = 1; free(keep); keep = 0;", ""},
		{"kept", "keep = malloc(1000); keep[0] = 1;", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			source, program := filepath.Join(dir, "main.c"), filepath.Join(dir, "main")
			// The block is lost in a function of its own: its address may stay in
			// a register or on the stack of main, and is no leak then.
			text := "#include <stdlib.h>\nstatic char *volatile keep;\n__attribute__((noinline)) static void work(void) { " + tt.body + " }\nint main(void) { work(); return 0; }\n"
			if err := os.WriteFile(source, []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
			if out, err := exec.Command(cc, "-o", program, source).CombinedOutput(); err != nil {
				t.Fatalf("%s: %v\n%s", cc, err, out)
			}
			got := macLeaks(t, program, os.Environ())
			if (got == "") != (tt.want == "") || !strings.Contains(got, tt.want) {
				t.Errorf("the report is %q, want %q in it", got, tt.want)
			}
		})
	}
}
