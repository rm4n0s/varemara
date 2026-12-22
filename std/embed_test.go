package std_test

import (
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/std"
)

// TestEmbedList holds std/embed_gen.go to the tree: it is the list that
// cmd/stdembed would write now.
func TestEmbedList(t *testing.T) {
	// The command reads the tree, not this test: reading the directories
	// here makes a file that is added or removed a change of the test,
	// also for the cache of go test.
	err := fs.WalkDir(os.DirFS("."), ".", func(_ string, _ fs.DirEntry, err error) error {
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command("go", "run", "../cmd/stdembed", "-check").CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %s", err, out)
	}
}

// TestEmbeddedFiles checks what the compiler carries: source files, and no
// test file, testdata or document.
func TestEmbeddedFiles(t *testing.T) {
	files := 0
	err := fs.WalkDir(std.FS, ".", func(file string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		files++
		source := strings.HasSuffix(file, ".vare") || strings.HasSuffix(file, ".s") || strings.HasSuffix(file, ".c") || strings.HasSuffix(file, ".h")
		if !source || strings.HasSuffix(file, "_test.vare") || strings.Contains("/"+file, "/testdata/") {
			t.Errorf("the compiler carries %s", file)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if files == 0 {
		t.Error("the compiler carries no file")
	}
}

// TestHash: the hash of a library is over the paths, the lengths and the bytes of
// its files, in the order of the paths, and changes with each of them.
// covers: VR-3267
func TestHash(t *testing.T) {
	file := func(text string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(text)} }
	base := fstest.MapFS{"a/b.vare": file("one"), "a-c.vare": file("two"), "a/a.vare": file("")}
	want := fmt.Sprintf("%x", sha256.Sum256([]byte("a-c.vare\x003\x00twoa/a.vare\x000\x00a/b.vare\x003\x00one")))
	got, err := std.Hash(base)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Errorf("the hash is %s, want %s", got, want)
	}
	for name, other := range map[string]fstest.MapFS{
		"another byte":        {"a/b.vare": file("onf"), "a-c.vare": file("two"), "a/a.vare": file("")},
		"another name":        {"a/d.vare": file("one"), "a-c.vare": file("two"), "a/a.vare": file("")},
		"a file less":         {"a/b.vare": file("one"), "a-c.vare": file("two")},
		"bytes that moved on": {"a/b.vare": file("ne"), "a-c.vare": file("two"), "a/a.vare": file("o")},
	} {
		if sum, err := std.Hash(other); err != nil || sum == want {
			t.Errorf("%s: the hash is the same, or fails: %v", name, err)
		}
	}
}

// brokenFS has one file, which cannot be read, or no directory at all.
type brokenFS struct{ list bool }

func (b brokenFS) Open(name string) (fs.File, error) {
	if b.list && name == "." {
		return fstest.MapFS{"a.vare": {}}.Open(name)
	}
	return nil, fs.ErrPermission
}

// TestHashErrors: a library that cannot be read.
func TestHashErrors(t *testing.T) {
	for _, tt := range []struct {
		library brokenFS
		file    any
	}{{brokenFS{list: true}, "a.vare"}, {brokenFS{}, nil}} {
		_, err := std.Hash(tt.library)
		appErr, ok := errors.FromError(err)
		if !ok {
			t.Fatalf("expected *errors.Error, got %T: %v", err, err)
		}
		if !appErr.HasRoute("Hash.LibraryUnreadable") || appErr.Metadata["file"] != tt.file {
			t.Errorf("unexpected failure path: %s, %v", appErr.Route(), appErr.Metadata)
		}
	}
}
