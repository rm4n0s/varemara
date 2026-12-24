package testutil

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestGitStartsNothing: a commit leaves no program behind that packs the repository
// while a test makes a clone of it, also when the repository asks for one.
func TestGitStartsNothing(t *testing.T) {
	dir := t.TempDir()
	Git(t, dir, "init", "-q")
	Git(t, dir, "config", "gc.auto", "1")
	Git(t, dir, "config", "maintenance.auto", "true")
	if err := os.WriteFile(filepath.Join(dir, "a"), []byte("a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	Git(t, dir, "add", "-A")
	t.Setenv("GIT_TRACE", "1") // git writes what it starts to its standard error
	said := Git(t, dir, "commit", "-q", "-m", "one")
	if !strings.Contains(said, "commit") {
		t.Fatalf("git does not say what it does:\n%s", said)
	}
	for _, name := range []string{"maintenance run", "gc --auto"} {
		if strings.Contains(said, name) {
			t.Errorf("the commit started git %s:\n%s", name, said)
		}
	}
}
