package frontcompat

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/testutil"
)

// exitDiagnostics is the exit code of the commands for a program that has a diagnostic.
const exitDiagnostics = 1

// TestErrorPrograms is step 42.8's second test: for every file and every directory under
// testdata/errors, the diagnostics of "varemara dev check" and of "dump types" are the same lines
// and the same exit code. "dump types" does everything that "dev check" does: the rules of the
// loader (a cycle of imports, a package internal) and the check of routes (vare/routes).
func TestErrorPrograms(t *testing.T) {
	testutil.NeedRuntime(t)
	compiler := testutil.BuildCompiler(t)
	env := loadEnv(t, compiler)
	dump := buildDump(t, compiler, env)

	entries, err := os.ReadDir(filepath.Join(repoRoot, "testdata", "errors"))
	if err != nil {
		t.Fatal(err)
	}
	var paths []string
	for _, e := range entries {
		if e.IsDir() || strings.HasSuffix(e.Name(), ".vare") {
			paths = append(paths, "testdata/errors/"+e.Name())
		}
	}
	sort.Strings(paths)
	if len(paths) < 100 {
		t.Fatalf("%d files and directories under testdata/errors, want 100 or more", len(paths))
	}
	forEach(t, paths, func(path string) string {
		want, err := run(env, repoRoot, compiler, "dev", "check", path)
		if err != nil {
			return err.Error()
		}
		got, err := run(env, repoRoot, dump, "types", path)
		if err != nil {
			return err.Error()
		}
		if got.exit != want.exit {
			return fmt.Sprintf("exit code %d, and %d with the front end in Varemara; stderr %q and %q", want.exit, got.exit, want.stderr, got.stderr)
		}
		if want.exit == exitError {
			return "" // an error of the program that loads, whose words are its own (a directory without source files)
		}
		if !bytes.Equal(got.stderr, want.stderr) {
			return "the diagnostics differ: " + firstDifference(want.stderr, got.stderr)
		}
		if want.exit == 0 {
			// No diagnostic: the types are the compiler's too.
			types, err := run(env, repoRoot, compiler, "dev", "check", "-types", path)
			if err != nil {
				return err.Error()
			}
			if !bytes.Equal(got.stdout, types.stdout) {
				return "the types differ: " + firstDifference(types.stdout, got.stdout)
			}
		}
		return ""
	})
}
