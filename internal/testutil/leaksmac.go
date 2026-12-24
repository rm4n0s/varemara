package testutil

import (
	"fmt"
	"regexp"
	"strings"
	"syscall"
	"testing"
)

// The address sanitizer of Apple's clang has no report of leaks, which on Linux
// every sanitized variant has. On a Mac the command leaks, which is part of the
// system, looks for them in the variant without a sanitizer (Variant.Leaks). It
// needs no developer mode, as the tools of NoAttach do.

// leaksTool is the command of macOS that looks for leaks in a program.
const leaksTool = "leaks"

// leaksTime is how many seconds a program may take under leaks, which looks at its
// memory at the end: 1 on a machine that is not busy, and 7 at a load of 40.
const leaksTime = 180

// maxLeakReport is how many bytes of what leaks says go to the failure message.
const maxLeakReport = 4 << 10

// missingLeaks says why a program is not looked at for memory that it never
// frees, on the system goos, or returns "": on Linux the address sanitizer does it.
func missingLeaks(goos string, installed func(string) bool) string {
	if goos != "darwin" || installed(leaksTool) {
		return ""
	}
	return "the address sanitizer of a Mac reports no leaks, and the command " + leaksTool + " is not installed"
}

// macLeaks runs the program once more, under leaks, with the environment given,
// and returns the report when a block of memory was never freed and nothing points
// at it any more, and "" when there is none. What the program itself does is not
// looked at: the run before said it.
func macLeaks(t testing.TB, program string, env []string) string {
	t.Helper()
	cmd := Timed(t, leaksTime, leaksTool, "--quiet", "--atExit", "--", program)
	cmd.Env = env
	out, err := cmd.CombinedOutput()
	if cmd.ProcessState == nil {
		t.Fatalf("%s cannot be started: %v", leaksTool, err)
	}
	return leakReport(ExitCode(cmd.ProcessState), string(out))
}

// leakVerdict finds the line of leaks with the number of the leaks, which stands
// behind what the program wrote.
var leakVerdict = regexp.MustCompile(`(?m)^Process \d+: \d+ leaks? for \d+ total leaked bytes\.$`)

// leakReport reads what leaks wrote, behind the output of the program, and its exit
// code: 0 without a leak, 1 with one, and another when it could not look. An answer
// without the number of the leaks is none, whatever the code is. A program that was
// ended for its time here ended by itself in the run before (buildAndRun): one that
// hangs in some of its runs is seen like that.
func leakReport(exit int, out string) string {
	found := leakVerdict.FindAllStringIndex(out, -1)
	report := out
	switch {
	case exit == timedOutExit || exit == 128+int(syscall.SIGKILL):
		report = fmt.Sprintf("the program was ended after %d s under %s, exit code %d, and the run before ended by itself: it hangs in some of its runs, or the machine is very busy\n%s", leaksTime, leaksTool, exit, out)
	case exit > 1 || len(found) == 0:
		report = fmt.Sprintf("%s did not look at the program, exit code %d:\n%s", leaksTool, exit, out)
	case exit == 0:
		return ""
	default:
		report = out[found[len(found)-1][0]:]
	}
	if len(report) > maxLeakReport {
		report = report[:maxLeakReport] + "\n[cut]"
	}
	return strings.TrimSpace(report) + "\n"
}
