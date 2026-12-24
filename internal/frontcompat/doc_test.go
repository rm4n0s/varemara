package frontcompat

import (
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/testutil"
)

// TestDocCommand: "varemara doc" as a user runs it, with the compiler that testutil builds: a
// function of the library with its comment and what it can't do, a name that does not exist,
// and a call that is wrong.
func TestDocCommand(t *testing.T) {
	testutil.NeedRuntime(t)
	compiler := testutil.BuildCompiler(t)
	env := testutil.CompilerEnv(compiler)
	docRun := func(args ...string) outcome {
		t.Helper()
		out, err := run(env, repoRoot, compiler, append([]string{"doc"}, args...)...)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	out := docRun("os.ReadFile")
	text := string(out.stdout)
	if out.exit != 0 || len(out.stderr) != 0 || !strings.HasPrefix(text, "package os // import \"os\"\n\nfunc ReadFile(name string, a mem.Allocator = context.allocator) []byte cant\n    ReadFile reads the named file") || !strings.Contains(text, "\n\ncan't: ") || !strings.Contains(text, "OpenFile.NotExist") {
		t.Errorf("os.ReadFile: exit code %d, stdout:\n%s\nstderr: %s", out.exit, text, out.stderr)
	}
	// The comments inside a group of constants are part of its text (finding 6 of the review of M42).
	out = docRun("os.O_RDONLY")
	text = string(out.stdout)
	if out.exit != 0 || !strings.Contains(text, "\t// Exactly one of O_RDONLY, O_WRONLY, or O_RDWR must be specified.\n\tO_RDONLY int = runtime.O_RDONLY // open the file read-only.\n") || !strings.HasSuffix(text, "    Flags to OpenFile wrapping those of the underlying system. Not all\n    flags may be implemented on a given system.\n") {
		t.Errorf("os.O_RDONLY: exit code %d, stdout:\n%s", out.exit, text)
	}
	if out := docRun("os.NoSuchName"); out.exit != 1 || len(out.stdout) != 0 || string(out.stderr) != "doc: no such name: os.NoSuchName\n" {
		t.Errorf("a name that does not exist: exit code %d, stdout %q, stderr %q", out.exit, out.stdout, out.stderr)
	}
	if out := docRun(); out.exit != 2 || !strings.HasPrefix(string(out.stderr), "usage: varemara doc") {
		t.Errorf("no name: exit code %d, stderr %q", out.exit, out.stderr)
	}
}
