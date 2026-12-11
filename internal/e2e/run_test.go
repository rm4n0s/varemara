package e2e

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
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

// noMemoryDir holds the program of TestNoMemory.
const noMemoryDir = "../../testdata/e2e/no-memory"

// TestNoMemory asks the heap for a block that no system has, and that
// the program does not use: the answer is nil in every variant (SPEC
// §11.4). An optimizer that knows the functions of the C library leaves
// such a call out and takes it as done, which is why the C is built
// without that knowledge (cgen.Flags); and the address sanitizer ends a
// program that asks for too much, unless it is told to return nil. It
// still says so in a line of its own, so the standard error output of the
// sanitized variants is not compared, and the program is not one of
// testdata/run. The thread sanitizer has an allocator of its own with the
// same habit, so the program is built with it too, though it starts no
// thread.
func TestNoMemory(t *testing.T) {
	variants := testutil.Variants(t)
	if len(variants) == 0 {
		t.Skip("no C compiler is installed: gcc or clang is needed to build the test program")
	}
	// The compiler reads the program, not the test: reading it here makes
	// a change of it a change of the test.
	if _, err := os.ReadFile(filepath.Join(noMemoryDir, "main.vare")); err != nil {
		t.Fatal(err)
	}
	compiler := testutil.BuildCompiler(t)
	want := testutil.ReadExpectation(t, noMemoryDir)
	for _, v := range variants {
		t.Run(v.Name, func(t *testing.T) {
			t.Parallel()
			got := testutil.BuildAndRun(t, compiler, noMemoryDir, v)
			if strings.HasSuffix(v.Name, "-sanitize") || v.Threads {
				got.Stderr = nil
			}
			for _, diff := range testutil.Compare(want, got) {
				t.Error(diff)
			}
		})
	}
}
