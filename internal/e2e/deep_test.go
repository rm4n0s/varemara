package e2e

import (
	"path/filepath"
	"testing"

	"github.com/rm4n0s/varemara/internal/testutil"
)

// TestDeepJSON runs the test of encoding/json for the deepest values that JSON
// may have, 10000 levels, with the address sanitizer and the history of memory
// (-sanitize -mem-history) on a stack of 8 MB, the one that a main thread has by
// default. That build has the largest frames of all: the sanitizer puts room
// around each variable whose address is taken, and the history one more word
// into each function with a step (SPEC §27.2). The decoder, the encoder and Free
// call themselves for each level, and did not fit (step 64.2).
//
// Through Apple's clang 21 on arm64 it needs between 10 and 12 MB, with the history
// or without it (measured on 2026-12-24 with a stand-in for the layer of step 50.2):
// value and object of the decoder take 1.1 KB a level there, of which 224 and 448
// bytes are blocks of the sanitizer that -fstack-usage does not count. A sanitized
// program for macOS is linked with a stack of 16 MB for that (mainStackFlags in
// internal/build), whatever ulimit says, so what is tested there is that stack.
func TestDeepJSON(t *testing.T) {
	testutil.NeedRuntime(t)
	compiler := testutil.BuildCompiler(t)
	dir, err := filepath.Abs(filepath.Join(stdDir, "encoding", "json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, cc := range []string{"gcc", "clang"} {
		t.Run(cc, func(t *testing.T) {
			t.Parallel()
			testutil.NeedCC(t, cc)
			cmd := testutil.Timed(t, compileLimit, "bash", "-c", `ulimit -s 8192 && exec "$@"`, "bash",
				compiler, "test", "-sanitize", "-cc", cc, "-mem-history", "1024", "-run", "TestDeepValues", dir)
			cmd.Env = testutil.CompilerEnv(compiler)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Errorf("%v\n%.2000s", err, out)
			}
		})
	}
}
