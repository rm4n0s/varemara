package e2e

import (
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/testutil"
)

// TestHeadlessCounter exercises the same renderer in the portable
// program, a linked native host and a JavaScript event handler.
func TestHeadlessCounter(t *testing.T) {
	testutil.NeedNative(t)
	compiler := pageCompiler(t)
	out, stderr, code := under(t, compiler, "../..", "examples/counter/proof.sh")
	if code != 0 || strings.Count(out, "16 pixels match after teardown") != 2 ||
		strings.Count(out, "zero blocks, mappings and descriptors") != 2 ||
		strings.Count(out, "zero blocks and handles") != 1 {
		t.Fatalf("counter exited %d\n%s\n%s", code, out, stderr)
	}
}
