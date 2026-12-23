package mod

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"
)

// write makes the files of a tree: a name with "/" is in a directory.
func write(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func sha(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

// The hash is the sha256 of the text of the lines, as the step says it: this
// computes it by hand for a small tree, with a directory .git that counts for
// nothing and a path that sorts before its directory's files ("a.go" before "a/").
func TestHashDir(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string]string{
		"vare.mod":       "module m\n",
		"a/b.vare":       "package a\n",
		"a.vare":         "package m\n",
		"z/y/x.vare":     "",
		".git/config":    "ignored",
		".git/objects/1": "ignored",
		"z/.git/HEAD":    "also ignored",
	})
	text := sha("package m\n") + "  a.vare\n" +
		sha("package a\n") + "  a/b.vare\n" +
		sha("module m\n") + "  vare.mod\n" +
		sha("") + "  z/y/x.vare\n"
	want := sha(text)
	got, err := HashDir(dir)
	if err != nil || got != want {
		t.Errorf("HashDir = %q, %v; want %q", got, err, want)
	}
	// The same tree somewhere else has the same hash; a file that changes, a file
	// that is added and a file that is renamed each change it.
	other := t.TempDir()
	write(t, other, map[string]string{"vare.mod": "module m\n", "a/b.vare": "package a\n", "a.vare": "package m\n", "z/y/x.vare": ""})
	if h, _ := HashDir(other); h != want {
		t.Errorf("the same files have the hash %s, want %s", h, want)
	}
	for name, change := range map[string]func(){
		"changed": func() { write(t, other, map[string]string{"a.vare": "package m \n"}) },
		"added":   func() { write(t, other, map[string]string{"new.vare": ""}) },
		"renamed": func() { _ = os.Rename(filepath.Join(other, "a.vare"), filepath.Join(other, "b.vare")) },
	} {
		change()
		if h, err := HashDir(other); err != nil || h == want {
			t.Errorf("%s: the hash is %s, %v", name, h, err)
		}
		_ = os.RemoveAll(other)
		write(t, other, map[string]string{"vare.mod": "module m\n", "a/b.vare": "package a\n", "a.vare": "package m\n", "z/y/x.vare": ""})
	}
}

// A tree with no file has the hash of the empty text.
func TestHashDirEmpty(t *testing.T) {
	got, err := HashDir(t.TempDir())
	if err != nil || got != sha("") {
		t.Errorf("HashDir of an empty directory = %q, %v", got, err)
	}
}

// What cannot be hashed is an error with its tag and route.
func TestHashDirErrors(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string]string{"a": "x"})
	if err := os.Symlink("a", filepath.Join(dir, "link")); err != nil {
		t.Skip("no links here")
	}
	_, err := HashDir(dir)
	if appErr, ok := errors.FromError(err); !ok || appErr.Tag != TagBadModuleFile || !appErr.HasRoute("HashDir->WalkDir->walkDir->walkDir->HashDir.func1.BadModuleFile") {
		t.Errorf("a link: %v (%s)", err, routeOf(err))
	}
	if appErr, _ := errors.FromError(err); appErr != nil && appErr.Metadata["path"] != "link" {
		t.Errorf("the path is %v", appErr.Metadata["path"])
	}
	_, err = HashDir(filepath.Join(dir, "no", "such"))
	if appErr, ok := errors.FromError(err); !ok || appErr.Tag != TagHashReadFailed || !appErr.HasRoute("HashDir.HashReadFailed") {
		t.Errorf("a directory that is not there: %v", err)
	}
	line := t.TempDir()
	if err := os.WriteFile(filepath.Join(line, "a\nb"), nil, 0o644); err != nil {
		t.Skip("no such name here")
	}
	_, err = HashDir(line)
	if appErr, ok := errors.FromError(err); !ok || appErr.Tag != TagBadModuleFile {
		t.Errorf("a line break in a name: %v", err)
	}
	// A file that cannot be read.
	if os.Getuid() != 0 {
		locked := t.TempDir()
		write(t, locked, map[string]string{"a": "x"})
		_ = os.Chmod(filepath.Join(locked, "a"), 0)
		_, err = HashDir(locked)
		if appErr, ok := errors.FromError(err); !ok || appErr.Tag != TagHashReadFailed {
			t.Errorf("a file that cannot be read: %v", err)
		}
	}
}

func TestSum(t *testing.T) {
	h1, h2, h3 := sha("1"), sha("2"), sha("3")
	src := "\nb.org/y v1.0.0 " + h2 + "\na.org/x v1.10.0 " + h3 + "\na.org/x v1.2.0 " + h1 + "\n"
	s, errs := ParseSum([]byte(src))
	if len(errs) != 0 || s.Len() != 3 {
		t.Fatalf("%d lines, %v", s.Len(), errs)
	}
	if h, ok := s.Lookup("a.org/x", "v1.2.0"); !ok || h != h1 {
		t.Errorf("Lookup = %q, %v", h, ok)
	}
	if _, ok := s.Lookup("a.org/x", "v1.3.0"); ok {
		t.Error("a version that has no line")
	}
	want := "a.org/x v1.2.0 " + h1 + "\na.org/x v1.10.0 " + h3 + "\nb.org/y v1.0.0 " + h2 + "\n"
	if got := string(s.Format()); got != want {
		t.Errorf("Format:\n%s\nwant:\n%s", got, want)
	}
	n := NewSum()
	n.Add("a.org/x", "v1.2.0", h1)
	if h, ok := n.Lookup("a.org/x", "v1.2.0"); !ok || h != h1 || n.Len() != 1 {
		t.Errorf("Add: %q %v", h, ok)
	}
}

// covers: VR-2422 VR-2433
func TestSumErrors(t *testing.T) {
	good := sha("x")
	for _, tt := range []struct{ name, src, want string }{
		{"words", "a v1.0.0\n", "1: the line has a module, a version and a hash"},
		{"four words", "a v1.0.0 " + good + " more\n", "1: the line has"},
		{"path", "a//b v1.0.0 " + good + "\n", "1: invalid module path a//b"},
		{"path dots", "a/../b v1.0.0 " + good + "\n", "1: invalid module path a/../b"},
		{"version", "a v1 " + good + "\n", "1: invalid version v1"},
		{"hash short", "a v1.0.0 abc\n", "1: invalid hash abc"},
		{"hash upper", "a v1.0.0 " + strings.ToUpper(good) + "\n", "1: invalid hash"},
		{"twice", "a v1.0.0 " + good + "\na v1.0.0 " + good + "\n", "2: the module a@v1.0.0 has a line already"},
	} {
		_, errs := ParseSum([]byte(tt.src))
		if len(errs) != 1 || !strings.HasPrefix(errs[0].Error(), tt.want) {
			t.Errorf("%s: %v, want %q", tt.name, errs, tt.want)
		}
	}
}

// covers: VR-1464 VR-2429
// TestUserCacheDir checks that a Mac has the places of Linux.
func TestUserCacheDir(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("the cache directory is another one on " + runtime.GOOS)
	}
	for _, tt := range []struct{ xdg, home, want string }{
		{"/xdg", "/home/u", "/xdg"},
		{"/xdg", "", "/xdg"},
		{"", "/home/u", "/home/u/.cache"},
		{"some-dir", "/home/u", ""},
		{"", "", ""},
	} {
		t.Setenv("XDG_CACHE_HOME", tt.xdg)
		t.Setenv("HOME", tt.home)
		for _, system := range []string{runtime.GOOS, "darwin"} {
			if got := userCacheDir(system); got != tt.want {
				t.Errorf("%s: with XDG_CACHE_HOME=%q and HOME=%q the directory is %q, want %q", system, tt.xdg, tt.home, got, tt.want)
			}
		}
	}
}

func TestCacheDir(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", "/xdg")
	dir, err := CacheDir()
	if err != nil || dir != filepath.FromSlash("/xdg/varemara/mod") {
		t.Errorf("CacheDir = %q, %v", dir, err)
	}
	t.Setenv("XDG_CACHE_HOME", "")
	t.Setenv("HOME", "/home/u")
	if dir, err := CacheDir(); err != nil || dir != filepath.FromSlash("/home/u/.cache/varemara/mod") {
		t.Errorf("CacheDir from HOME = %q, %v", dir, err)
	}
	t.Setenv("HOME", "")
	_, err = CacheDir()
	if appErr, ok := errors.FromError(err); !ok || appErr.Tag != TagNoModuleDir || !appErr.HasRoute("CacheDir.NoModuleDir") {
		t.Errorf("no cache directory: %v", err)
	}
}

// The part of a path that is its major version, the path of the repository, and the path that a version needs (SPEC §25.7).
// covers: VR-2419 VR-2460
func TestMajorPaths(t *testing.T) {
	for _, tt := range []struct{ path, suffix, repo, v1, v2, v10 string }{
		{"github.com/rm4n0s/units", "", "github.com/rm4n0s/units", "github.com/rm4n0s/units", "github.com/rm4n0s/units/v2", "github.com/rm4n0s/units/v10"},
		{"github.com/rm4n0s/units/v2", "/v2", "github.com/rm4n0s/units", "github.com/rm4n0s/units", "github.com/rm4n0s/units/v2", "github.com/rm4n0s/units/v10"},
		{"a.org/x/v10", "/v10", "a.org/x", "a.org/x", "a.org/x/v2", "a.org/x/v10"},
		{"a.org/x/v1", "", "a.org/x/v1", "a.org/x/v1", "a.org/x/v1/v2", "a.org/x/v1/v10"},
		{"a.org/x/v02", "", "a.org/x/v02", "a.org/x/v02", "a.org/x/v02/v2", "a.org/x/v02/v10"},
		{"v2", "", "v2", "v2", "v2/v2", "v2/v10"},
	} {
		if got := MajorSuffix(tt.path); got != tt.suffix {
			t.Errorf("MajorSuffix(%q) = %q, want %q", tt.path, got, tt.suffix)
		}
		if got := RepoPath(tt.path); got != tt.repo {
			t.Errorf("RepoPath(%q) = %q, want %q", tt.path, got, tt.repo)
		}
		for v, want := range map[string]string{"v1.2.3": tt.v1, "v0.1.0": tt.v1, "v2.0.0-rc.1": tt.v2, "v10.0.0": tt.v10, "bad": tt.path} {
			if got := PathForVersion(tt.path, v); got != want {
				t.Errorf("PathForVersion(%q, %q) = %q, want %q", tt.path, v, got, want)
			}
		}
	}
}

func TestModuleDir(t *testing.T) {
	if got := ModuleDir("/m", "github.com/rm4n0s/units", "v1.2.0"); got != filepath.FromSlash("/m/github.com/rm4n0s/units@v1.2.0") {
		t.Errorf("ModuleDir = %q", got)
	}
}

// routeOf returns the route of an error of this module, for a message.
func routeOf(err error) string {
	if appErr, ok := errors.FromError(err); ok {
		return appErr.Route()
	}
	return "no route"
}
