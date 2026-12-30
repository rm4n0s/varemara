package scripts

import (
	"os/exec"
	"path"
	"slices"
	"strings"
	"testing"
)

// sameName returns the pairs of names, of files or of the directories above them,
// that are one name where the case of a letter does not count, as on the disk of a
// Mac: of two such files a clone there has one, and git calls it changed.
func sameName(files []string) []string {
	first := map[string]string{}
	var pairs []string
	for _, file := range files {
		for name := file; name != "."; name = path.Dir(name) {
			key := strings.ToLower(name)
			other, ok := first[key]
			if !ok {
				first[key] = name
				continue
			}
			if pair := other + " and " + name; other != name && !slices.Contains(pairs, pair) {
				pairs = append(pairs, pair)
			}
		}
	}
	return pairs
}

func TestSameName(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct{ files, want string }{
		{"a.go b.go x/a.go", ""},
		{"a.go A.go", "a.go and A.go"},
		{"x/a.go X/b.go X/c.go", "x and X"},
		{"x/A.go y/a.go", ""},
		{"x/a X", "x and X"},
	} {
		if got := strings.Join(sameName(strings.Fields(tt.files)), ", "); got != tt.want {
			t.Errorf("%s: got %q, want %q", tt.files, got, tt.want)
		}
	}
}

// TestNames: a clone of the repository on a Mac has every file of it.
func TestNames(t *testing.T) {
	t.Parallel()
	out, err := exec.Command("git", "-C", "..", "ls-files", "-z").Output()
	if err != nil {
		t.Skipf("the tree is no git repository: %v", err)
	}
	files := strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00")
	if len(files) < 1000 {
		t.Fatalf("git names %d files", len(files))
	}
	for _, pair := range sameName(files) {
		t.Errorf("%s are one name on a Mac: rename one of them", pair)
	}
}
