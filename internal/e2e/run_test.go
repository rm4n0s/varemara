package e2e

import (
	"flag"
	"os"
	"path/filepath"
	"testing"

	"github.com/rm4n0s/varemara/internal/testutil"
)

var update = flag.Bool("update", false, "rewrite want.txt and want.exit of the test programs from what they do")

// runDir holds the test programs that run, one directory each.
const runDir = "../../testdata/run"

// TestRun builds and runs every program of testdata/run with gcc and
// with clang, plain, under the sanitizers and with the optimizer.
func TestRun(t *testing.T) {
	entries, err := os.ReadDir(runDir)
	if err != nil {
		t.Fatal(err)
	}
	variants := testutil.Variants(t)
	if len(variants) == 0 {
		t.Skip("no C compiler is installed: gcc or clang is needed to build the test programs")
	}
	compiler := testutil.BuildCompiler(t)
	programs := 0
	// The programs run side by side; the group ends when all have.
	t.Run("programs", func(t *testing.T) {
		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}
			programs++
			t.Run(entry.Name(), func(t *testing.T) {
				t.Parallel()
				testutil.RunProgram(t, compiler, filepath.Join(runDir, entry.Name()), variants, *update)
			})
		}
	})
	if programs == 0 {
		t.Fatalf("no test program in %s", runDir)
	}
}
