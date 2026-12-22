package tools_test

import (
	"io/fs"
	"os/exec"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/tools"
)

// TestEmbedList holds tools/embed_gen.go to the tree: it is the list that
// cmd/stdembed would write now.
func TestEmbedList(t *testing.T) {
	out, err := exec.Command("go", "run", "../cmd/stdembed", "-check", ".").CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %s", err, out)
	}
}

// TestEmbeddedFiles checks what the compiler carries of the tools: the file of the module and source files, and no test file, testdata or document.
// covers: VR-1662 VR-2237
func TestEmbeddedFiles(t *testing.T) {
	files, mod := 0, false
	err := fs.WalkDir(tools.FS, ".", func(file string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		files++
		mod = mod || file == "vare.mod"
		source := file == "vare.mod" || strings.HasSuffix(file, ".vare") || strings.HasSuffix(file, ".s") || strings.HasSuffix(file, ".c") || strings.HasSuffix(file, ".h")
		if !source || strings.HasSuffix(file, "_test.vare") || strings.Contains("/"+file, "/testdata/") {
			t.Errorf("the compiler carries %s", file)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if !mod || files < 2 {
		t.Errorf("the compiler carries %d files of the tools, and vare.mod is there: %v", files, mod)
	}
}
