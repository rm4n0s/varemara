package e2e

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/testutil"
	"github.com/rm4n0s/varemara/std"
)

// buildScript runs scripts/build.sh of the repository in dir with the variables
// of env, and returns the file that it wrote.
func buildScript(t *testing.T, dir string, env []string, args ...string) string {
	t.Helper()
	out := filepath.Join(t.TempDir(), "varemara")
	cmd := exec.Command("timeout", append([]string{"-k", "5", "900", filepath.Join(dir, "scripts", "build.sh"), "-o", out}, args...)...)
	cmd.Dir, cmd.Env = "/", append(os.Environ(), env...)
	if text, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build.sh: %v\n%s", err, text)
	}
	return out
}

// versionLines returns what "varemara version -v" of the compiler says, each line
// by the word before its colon.
func versionLines(t *testing.T, compiler string) map[string]string {
	t.Helper()
	text, err := exec.Command(compiler, "version", "-v").CombinedOutput()
	if err != nil {
		t.Fatalf("version -v: %v\n%s", err, text)
	}
	lines := map[string]string{}
	for _, line := range strings.Split(string(text), "\n") {
		if name, value, ok := strings.Cut(line, ": "); ok {
			lines[name] = value
		}
	}
	return lines
}

// TestBuildScript: scripts/build.sh gives the same bytes from the same commit in
// two directories, in a clone with all commits and a tag and in one with the last
// commit alone, whatever flags the environment has for Go; and the compiler says
// what built it, which file it is, and which library it has.
// covers: VR-2102 VR-1364 VR-3266 VR-3267
func TestBuildScript(t *testing.T) {
	repository := testutil.Repository(t, "../..")
	base := t.TempDir()
	first, second := filepath.Join(base, "first"), filepath.Join(base, "another place", "second")
	testutil.Git(t, repository, "tag", "v0.98.7")
	testutil.Git(t, base, "clone", "-q", repository, first)
	testutil.Git(t, base, "clone", "-q", "--no-tags", "--depth", "1", "file://"+repository, second)
	commit := testutil.Git(t, repository, "rev-parse", "HEAD")

	a := buildScript(t, first, nil)
	b := buildScript(t, second, []string{"GOFLAGS=-tags=other", "GOAMD64=v2", "CGO_ENABLED=1", "TZ=Pacific/Auckland"})
	one, err := os.ReadFile(a)
	if err != nil {
		t.Fatal(err)
	}
	two, err := os.ReadFile(b)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(one, two) {
		t.Errorf("the two builds of one commit differ:\n%v\n%v", versionLines(t, a), versionLines(t, b))
	}
	if bytes.Contains(one, []byte(base)) {
		t.Error("the compiler has the directory that it was built in")
	}

	library, err := std.Hash(std.FS)
	if err != nil {
		t.Fatal(err)
	}
	lines := versionLines(t, a)
	for name, want := range map[string]string{
		"commit":    commit + " (no changes)",
		"this file": fmt.Sprintf("sha256 %x", sha256.Sum256(one)),
		"library":   "sha256 " + library + " (std, inside the compiler)",
	} {
		if lines[name] != want {
			t.Errorf("%s: %q, want %q", name, lines[name], want)
		}
	}
	if want := regexp.MustCompile(`^go1\.\S+ \w+/\w+, -trimpath, CGO_ENABLED=0$`); !want.MatchString(lines["built with"]) {
		t.Errorf("built with: %q", lines["built with"])
	}

	// It is a compiler, and the other one uses the programs that it left in the
	// cache: they are one compiler.
	cache := t.TempDir()
	kept := func(compiler string) int {
		t.Helper()
		cmd := exec.Command("timeout", "-k", "5", "300", compiler, "build", "-backend", "native", "-o", filepath.Join(t.TempDir(), "program"), runDir+"/3.5-wrap")
		cmd.Env = append(os.Environ(), "XDG_CACHE_HOME="+cache)
		if text, err := cmd.CombinedOutput(); err != nil {
			t.Errorf("the compiler builds no program: %v\n%s", err, text)
		}
		programs, err := filepath.Glob(filepath.Join(cache, "varemara", "programs", "*.program"))
		if err != nil {
			t.Fatal(err)
		}
		return len(programs)
	}
	if testutil.Native() {
		for _, compiler := range []string{a, b} {
			if n := kept(compiler); n != 1 {
				t.Errorf("the cache has %d programs, want 1", n)
			}
		}
	}

	// Another file of the library is another library, and the tree has changes.
	file := filepath.Join(first, "std", "cmp", "cmp.vare")
	text, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, append(text, "\n// One line more.\n"...), 0o644); err != nil {
		t.Fatal(err)
	}
	c := buildScript(t, first, nil)
	changed := versionLines(t, c)
	if changed["commit"] != commit+" (with changes)" {
		t.Errorf("commit: %q of a tree with a changed file", changed["commit"])
	}
	if changed["library"] == lines["library"] || changed["this file"] == lines["this file"] {
		t.Errorf("a changed library has the hash %q in the compiler %q", changed["library"], changed["this file"])
	}

	if testutil.Native() {
		if n := kept(c); n != 2 {
			t.Errorf("the cache has %d programs after a build with another compiler, want 2", n)
		}
	}

	// It takes the Go command that GO names, and no other in its place.
	cmd := exec.Command(filepath.Join(first, "scripts", "build.sh"))
	cmd.Env = append(os.Environ(), "GO="+filepath.Join(base, "no-go"))
	if text, err := cmd.CombinedOutput(); err == nil || !bytes.Contains(text, []byte("build.sh: there is no Go command "+base)) {
		t.Errorf("a Go command that is not there: %v, %s", err, text)
	}

	// The script does one thing, and says so.
	for _, args := range [][]string{{"-x"}, {"-o"}, {"./cmd/varemara", "./cmd/varesmith"}} {
		text, err := exec.Command(filepath.Join(first, "scripts", "build.sh"), args...).CombinedOutput()
		if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 2 || !bytes.Contains(text, []byte("usage: scripts/build.sh")) {
			t.Errorf("build.sh %v: %v, %s", args, err, text)
		}
	}
}
