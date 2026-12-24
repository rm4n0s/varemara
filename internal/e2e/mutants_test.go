package e2e

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/testutil"
)

// scriptLimit is how many seconds a script of scripts may take in a test, against
// one that hangs, which would hold the whole run and stay behind when it ends. The
// tests of the assembler, which scripts/mutants.sh runs for one change, took more
// than five minutes on a Mac with other work.
const scriptLimit = 1800

// TestMutantsScript runs scripts/mutants.sh for the first change of the assembler,
// and checks what it prints; and that every program of cmd/mutants/programs.txt is
// there.
// covers: VR-2008 VR-2009
func TestMutantsScript(t *testing.T) {
	const script = "../../scripts/mutants.sh"
	programs, err := os.ReadFile("../../cmd/mutants/programs.txt")
	if err != nil {
		t.Fatal(err)
	}
	names := strings.Fields(string(programs))
	if len(names) != 30 {
		t.Errorf("programs.txt has %d programs, want 30", len(names))
	}
	for _, name := range names {
		if _, err := os.Stat(filepath.Join(runDir, name, "main.vare")); err != nil {
			t.Error(err)
		}
	}
	for _, args := range [][]string{{}, {"internal/lower"}, {"internal/asm", "-sample"}, {"internal/asm", "-sample", "x"}, {"internal/asm", "-only"}, {"internal/asm", "-x"}} {
		out, err := exec.Command(script, args...).CombinedOutput()
		if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 2 || !bytes.HasPrefix(out, []byte("scripts/mutants.sh <package>")) {
			t.Errorf("%q: %v\n%s", args, err, out)
		}
	}
	if err := exec.Command("git", "rev-parse", "--git-dir").Run(); err != nil {
		t.Skip("the tree is no git repository: the script keeps its verdicts in one")
	}
	var stdout, stderr bytes.Buffer
	// (The systems without systemd-run have no limit.)
	// The tests of a change run without a limit of their own (-timeout 0), so the
	// script gets one here: a run that hangs would stay behind when this test ends.
	cmd := testutil.Timed(t, scriptLimit, script, "internal/asm", "-sample", "100000", "-jobs", "1", "-again", "-memory", "0")
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err = cmd.Run()
	if err != nil && cmd.ProcessState == nil {
		t.Fatal(err)
	}
	if testutil.TimedOut(cmd.ProcessState) {
		t.Fatalf("the script did not end in %d seconds\n%s", scriptLimit, stderr.String())
	}
	if err != nil && cmd.ProcessState.ExitCode() != 1 {
		t.Fatalf("%v\n%s", err, stderr.String())
	}
	if !regexp.MustCompile(`^mutants: 1   killed: [01]   alive: [01]   the same program, by review: [01]\nkilled: [0-9.]+% of [01]( \(floor: \d+%\))?\n$`).MatchString(stdout.String()) {
		t.Errorf("the script prints:\n%s\n%s", stdout.String(), stderr.String())
	}
}
