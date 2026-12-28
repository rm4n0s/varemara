package e2e

import (
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/testutil"
)

// TestDarwinProfileWithoutSamples keeps the heap, encoding and lifecycle
// tests under Apple's thread sanitizer. The complete package needs registers
// from SIGPROF that this sanitizer does not preserve (question 1297).
func TestDarwinProfileWithoutSamples(t *testing.T) {
	const dir = "../../std/runtime/pprof"
	for _, v := range testutil.Variants(t) {
		if v.Name != "clang-threads" {
			continue
		}
		sampling := []string{
			"TestWalkReachesTheStart", "TestCallersInOrder", "TestStartStopWrites",
			"TestThreads", "TestWideFrames", "TestProfileContent", "TestLostSamples",
		}
		t.Logf("without SIGPROF samples: omitting %s", strings.Join(sampling, ", "))
		got := testutil.TestPackageWith(t, testutil.BuildCompiler(t), dir, v, "-skip", strings.Join(sampling, ","), "-v")
		out := string(got.Output)
		if got.Exit != 0 || len(got.Stderr) != 0 {
			t.Fatalf("exit %d\n%s%s", got.Exit, out, got.Stderr)
		}
		for _, name := range []string{"TestHeapTwoPlaces", "TestEncode", "TestStopStopsTheTimer"} {
			if !strings.Contains(out, "--- PASS: "+name+" ") {
				t.Errorf("missing %s in %s", name, out)
			}
		}
		return
	}
	t.Skip("clang with a working thread sanitizer is required")
}
