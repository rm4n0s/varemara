package std_test

import (
	"io/fs"
	"os"
	"os/exec"
	"strings"
	"testing"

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
