package e2e

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/rm4n0s/varemara/internal/testutil"
)

// TestVetChecksSanitized runs the tests of the memory checks of tools/vet/checks (the fixtures of
// the double free and of the use after free, and the bounds of the memory of the walk) with the
// C backend, gcc and its address and undefined-behaviour sanitizers (M57 review, finding 7).
// The walk keeps strings that it makes in arenas that go when a branch ends: a string that is not
// copied out of the arena of a branch is a use after free that the native backend does not show
// and the sanitizer does, and mutants that only the sanitizer kills have no other test. The
// leak check of the sanitizer is on. It builds the tests again with the sanitizers, which takes
// minutes and a few GB: run it under a memory cap, as the other heavy commands (the checks of the
// step ask for 6 GB).
func TestVetChecksSanitized(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the tests of the checks with the sanitizers")
	}
	cc := testutil.AnyCC(t)
	testutil.NeedRuntime(t)
	compiler := testutil.BuildCompiler(t)
	dir := filepath.Join("..", "..", "tools", "vet", "checks")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	cache := t.TempDir() // the three runs build the package once
	for _, name := range []string{"TestDoublefree", "TestUseafterfree", "TestBranchMemory"} {
		cmd := exec.CommandContext(ctx, compiler, "test", "-backend", "c", "-cc", cc, "-sanitize", "-run", name, "-v", dir)
		cmd.WaitDelay = 5 * time.Second // the program of the tests has the output too
		cmd.Env = append(os.Environ(), "XDG_CACHE_HOME="+cache, testutil.AsanLeaks())
		var out, errOut bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &errOut
		if err := cmd.Run(); err != nil {
			t.Fatalf("varemara test -sanitize -run %s tools/vet/checks: %v\nstdout:\n%s\nstderr:\n%s", name, err, out.String(), errOut.String())
		}
		if !strings.Contains(out.String(), "--- PASS: "+name) {
			t.Errorf("%s did not run and pass:\n%s", name, out.String())
		}
		if strings.Contains(errOut.String(), "ERROR: AddressSanitizer") || strings.Contains(errOut.String(), "runtime error:") {
			t.Errorf("%s: a sanitizer report:\n%s", name, errOut.String())
		}
	}
}
