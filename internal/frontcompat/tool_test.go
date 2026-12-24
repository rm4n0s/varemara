package frontcompat

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/hosttest"
	"github.com/rm4n0s/varemara/internal/testutil"
)

// TestDevToolDump: "varemara dev tool dump" of the compiler that
// testutil.BuildCompiler makes builds the program the first time and says
// "built", the second time it says "cached", and a name that is no tool is the
// error "unknown command" (step 42.1). Each compiler has a cache of its own, so the first call builds.
// covers: VR-2247
func TestDevToolDump(t *testing.T) {
	compiler := testutil.BuildCompiler(t)
	hosttest.SetOpenCC(t) // the program is built and not run
	env := testutil.CompilerEnv(compiler)

	var program string
	for _, want := range []string{"built", "cached"} {
		out, err := run(env, repoRoot, compiler, "dev", "tool", "dump")
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(strings.TrimSpace(string(out.stdout)), "\n")
		if out.exit != 0 || len(lines) != 2 || lines[1] != want {
			t.Fatalf("exit code %d, stdout %q, stderr:\n%s\nwant the path and %s", out.exit, out.stdout, out.stderr, want)
		}
		if program == "" {
			program = lines[0]
		} else if lines[0] != program {
			t.Errorf("the second call says %s, the first said %s", lines[0], program)
		}
	}
	// The program is in the cache that the compiler was given, under its hash.
	cache := filepath.Join(filepath.Dir(compiler), "cache", "varemara", "tools") + string(filepath.Separator)
	if !strings.HasPrefix(program, cache) {
		t.Errorf("the program %s is not under %s", program, cache)
	}

	for _, name := range []string{"nosuch", "cant", "dump/x"} {
		out, err := run(env, repoRoot, compiler, "dev", "tool", name)
		if err != nil {
			t.Fatal(err)
		}
		if out.exit != 2 || len(out.stdout) != 0 || !strings.HasPrefix(string(out.stderr), "varemara: unknown command\n") {
			t.Errorf("dev tool %s: exit code %d, stdout %q, stderr %q", name, out.exit, out.stdout, out.stderr)
		}
	}
	// A command that is not a tool, and not a command either.
	out, err := run(env, repoRoot, compiler, "nosuch")
	if err != nil {
		t.Fatal(err)
	}
	if out.exit != 2 || !strings.HasPrefix(string(out.stderr), "varemara: unknown command\n") {
		t.Errorf("nosuch: exit code %d, stderr %q", out.exit, out.stderr)
	}
}
