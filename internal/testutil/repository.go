package testutil

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Git runs git in the directory dir with the arguments and returns what it
// printed, without the line feed at the end. It reads no configuration of the
// user and of the machine, and whatever it commits is by "tests".
func Git(t testing.TB, dir string, args ...string) string {
	t.Helper()
	// After a commit of many files git packs them behind the back of the caller, and
	// takes away the files that a clone is copying.
	settings := []string{"-c", "maintenance.auto=false", "-c", "gc.auto=0", "-c", "user.name=tests", "-c", "user.email=tests@varemara.invalid", "-c", "init.defaultBranch=main", "-c", "advice.detachedHead=false"}
	cmd := exec.Command("git", append(settings, args...)...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_SYSTEM="+os.DevNull, "GIT_TERMINAL_PROMPT=0")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return strings.TrimSuffix(string(out), "\n")
}

// Repository makes a git repository in a temporary directory of the test, with
// one commit of what the commands of this repository are built from as it is now
// in the working tree: the Go files, the embedded notices, the library, the
// tools, misc and the scripts, without the tests and their data. It returns the
// directory. root is the directory of this repository.
func Repository(t testing.TB, root string) string {
	t.Helper()
	list := exec.Command("git", "ls-files", "-co", "--exclude-standard", "-z", "--",
		"go.mod", "go.sum", ".gitignore", ":(glob)*.go", "LICENSE", "NOTICE", ":(glob)third_party/*/LICENSE",
		"cmd", "internal", "check", "std", "tools", "misc", "scripts", "docs/release")
	list.Dir = root
	names, err := list.Output()
	if err != nil {
		t.Fatalf("git ls-files: %v", err)
	}
	dir := filepath.Join(t.TempDir(), "repository")
	for _, name := range strings.Split(string(bytes.TrimSuffix(names, []byte{0})), "\x00") {
		if strings.Contains(name, "/testdata/") || strings.HasSuffix(name, "_test.go") || strings.HasSuffix(name, "_test.vare") {
			continue
		}
		from, to := filepath.Join(root, name), filepath.Join(dir, name)
		info, err := os.Stat(from)
		if os.IsNotExist(err) {
			continue // removed, and not yet in a commit
		}
		if err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(from)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(to, data, info.Mode().Perm()); err != nil {
			t.Fatal(err)
		}
	}
	Git(t, dir, "init", "-q")
	Git(t, dir, "add", "-A")
	Git(t, dir, "commit", "-q", "-m", "All of it")
	return dir
}
