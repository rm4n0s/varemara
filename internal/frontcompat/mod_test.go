package frontcompat

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/mod"
	"github.com/rm4n0s/varemara/internal/testutil"
)

// TestModHash is step 44.2's test of the two hashes: for a list of directories, the hash that
// the compiler's internal/mod.HashDir works out, in Go, and the one of vare/mod.HashDir, in
// Varemara ("dump modhash"), are the same. The list has directories of the repository (packages
// of the library and of the tools, a tree of test programs) and a tree that the test makes with
// what the rules of the hash are about: directories .git at two depths, a file named .git, a
// path that sorts before the files of its directory, an empty file and a file of more than a
// block. A tree with a link is an error for both.
func TestModHash(t *testing.T) {
	testutil.NeedRuntime(t)
	compiler := testutil.BuildCompiler(t)
	env := loadEnv(t, compiler)
	dump := buildDump(t, compiler, env)

	made := t.TempDir()
	big := strings.Repeat("0123456789abcdef", 1<<12)
	for name, content := range map[string]string{
		"vare.mod":       "module example.org/m\n",
		"a.vare":         "package m\n",
		"a/b.vare":       "package a\n",
		"a-b/c":          "",
		".git/HEAD":      "ref: refs/heads/main\n",
		"z/.git/objects": "ignored",
		"z/y/.git":       "a file named .git counts",
		"big.bin":        big,
	} {
		path := filepath.Join(made, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	dirs := []string{made, t.TempDir()}
	for _, dir := range []string{"std/vare/mod", "std/strings", "std/net/http", "tools/mod", "tools/routes", "testdata/run/3.4-hello"} {
		abs, err := filepath.Abs(filepath.Join(repoRoot, dir))
		if err != nil {
			t.Fatal(err)
		}
		dirs = append(dirs, abs)
	}
	for _, dir := range dirs {
		want, err := mod.HashDir(dir)
		if err != nil {
			t.Fatalf("%s: %v", dir, err)
		}
		out, err := run(env, repoRoot, dump, "modhash", dir)
		if err != nil {
			t.Fatal(err)
		}
		if got := string(out.stdout); out.exit != 0 || got != want+"\n" {
			t.Errorf("%s: dump modhash wrote %q (exit code %d, %s), internal/mod has %s", dir, got, out.exit, out.stderr, want)
		}
	}

	// A link: an error for both, which names it.
	if err := os.Symlink("a.vare", filepath.Join(made, "link")); err != nil {
		t.Fatal(err)
	}
	if _, err := mod.HashDir(made); err == nil {
		t.Error("internal/mod hashed a tree with a link")
	}
	out, err := run(env, repoRoot, dump, "modhash", made)
	if err != nil {
		t.Fatal(err)
	}
	if out.exit != exitError || !strings.Contains(string(out.stderr), "not a regular file: a module has files and directories only: link") {
		t.Errorf("dump modhash of a tree with a link: exit code %d, %s", out.exit, out.stderr)
	}
}
