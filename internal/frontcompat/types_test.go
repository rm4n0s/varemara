package frontcompat

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/rm4n0s/varemara/internal/testutil"
)

// programDirs returns the directories under dir (a path from the root of the repository), as
// paths from the root, in the order of their names.
func programDirs(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(repoRoot, dir))
	if err != nil {
		t.Fatal(err)
	}
	var dirs []string
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		if dir == "examples" {
			sources, err := filepath.Glob(filepath.Join(repoRoot, dir, e.Name(), "*.vare"))
			if err != nil {
				t.Fatal(err)
			}
			if len(sources) == 0 { // e.g. the Kotlin app
				continue
			}
		}
		dirs = append(dirs, dir+"/"+e.Name())
	}
	sort.Strings(dirs)
	return dirs
}

// TestTypesOfPrograms is step 42.8's first test: for every directory under testdata/run and
// examples, "varemara dev check -types" and "dump types" print the same bytes, with the same
// exit code (and, for a program that has a diagnostic, the same lines on the standard error
// output). The two front ends, the compiler's and the one in Varemara, agree on the type of
// every expression of every program of the repository that is a program.
func TestTypesOfPrograms(t *testing.T) {
	testutil.NeedRuntime(t)
	compiler := testutil.BuildCompiler(t)
	env := loadEnv(t, compiler)
	dump := buildDump(t, compiler, env)

	dirs := append(programDirs(t, "testdata/run"), programDirs(t, "examples")...)
	if len(dirs) < 500 {
		t.Fatalf("%d directories under testdata/run and examples, want more than 500", len(dirs))
	}
	forEach(t, dirs, func(dir string) string {
		want, err := run(env, repoRoot, compiler, "dev", "check", "-types", dir)
		if err != nil {
			return err.Error()
		}
		got, err := run(env, repoRoot, dump, "types", dir)
		if err != nil {
			return err.Error()
		}
		if got.exit != want.exit {
			return fmt.Sprintf("exit code %d, and %d with the front end in Varemara; stderr %q and %q", want.exit, got.exit, want.stderr, got.stderr)
		}
		if !bytes.Equal(got.stdout, want.stdout) {
			return "the types differ: " + firstDifference(want.stdout, got.stdout)
		}
		if want.exit == exitDiagnostics && !bytes.Equal(got.stderr, want.stderr) {
			return "the diagnostics differ: " + firstDifference(want.stderr, got.stderr)
		}
		return ""
	})
}
