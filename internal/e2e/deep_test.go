package e2e

import (
	"context"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/rm4n0s/varemara/internal/testutil"
)

// TestDeepJSON runs the test of encoding/json for the deepest values that JSON
// may have, 10000 levels, with the address sanitizer and the history of memory
// (-sanitize -mem-history) on a stack of 8 MB, the one that a main thread has by
// default. That build has the largest frames of all: the sanitizer puts room
// around each variable whose address is taken, and the history one more word
// into each function with a step (SPEC §27.2). The decoder, the encoder and Free
// call themselves for each level, and did not fit (step 64.2).
func TestDeepJSON(t *testing.T) {
	compiler := testutil.BuildCompiler(t)
	dir, err := filepath.Abs(filepath.Join(stdDir, "encoding", "json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, cc := range []string{"gcc", "clang"} {
		t.Run(cc, func(t *testing.T) {
			t.Parallel()
			if _, err := exec.LookPath(cc); err != nil {
				t.Skip("no " + cc)
			}
			// The limit is only against a program that hangs. Nearly all of the time is that
			// of the C compiler, which took more than 280 seconds on a machine that had eight
			// times more to do than it has processors.
			ctx, cancel := context.WithTimeout(context.Background(), 900*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, "bash", "-c", `ulimit -s 8192 && exec timeout -k 5 880 "$@"`, "bash",
				compiler, "test", "-sanitize", "-cc", cc, "-mem-history", "1024", "-run", "TestDeepValues", dir)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Errorf("%v\n%.2000s", err, out)
			}
		})
	}
}
