package build

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// keptProject reads the complete retained tree with project-relative keys.
// Include every header in reproducibility comparisons.
func keptProject(t *testing.T, root string) map[string][]byte {
	t.Helper()
	got := make(map[string][]byte)
	if err := fs.WalkDir(os.DirFS(root), ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(filepath.Join(root, path))
		if err != nil {
			return err
		}
		got[path] = b
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if len(got) == 0 {
		t.Fatal("empty retained tree")
	}
	return got
}

// keptC provides one search space for assertions about all definitions
// and prototypes. A test never passes this text to a C compiler.
func keptC(t *testing.T, root string) []byte {
	t.Helper()
	var text bytes.Buffer
	files := keptProject(t, root)
	var paths []string
	for path := range files {
		if strings.HasSuffix(path, ".c") || strings.HasSuffix(path, ".h") {
			paths = append(paths, path)
		}
	}
	slices.Sort(paths)
	for _, path := range paths {
		text.Write(files[path])
		text.WriteByte('\n')
	}
	if text.Len() == 0 {
		t.Fatal("no retained C inputs")
	}
	return text.Bytes()
}
