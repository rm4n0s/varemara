package main

import (
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"
)

// TestProgramsNameTheirRules: every program of testdata/run and of
// testdata/errors has a line // covers: in its first comment (step 27.5), and every rule that it names is in the list.
// covers: VR-1936 VR-1937
func TestProgramsNameTheirRules(t *testing.T) {
	root := filepath.Join("..", "..")
	text, err := os.ReadFile(listFile)
	if err != nil {
		t.Fatal(err)
	}
	rules, err := readList(string(text))
	if err != nil {
		t.Fatal(err)
	}
	known := map[string]bool{}
	for _, r := range rules {
		known[r.ID] = !strings.HasPrefix(r.State, "withdrawn")
	}
	var files []string
	runs, err := subdirs(filepath.Join(root, "testdata", "run"))
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range runs {
		files = append(files, path.Join("testdata", "run", name, "main.vare"))
	}
	entries, err := readDir(filepath.Join(root, "testdata", "errors"))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		switch {
		case e.IsDir():
			first, err := firstVare(filepath.Join(root, "testdata", "errors", e.Name()))
			if err != nil {
				t.Fatal(err)
			}
			if first == "" {
				t.Errorf("testdata/errors/%s has no .vare file", e.Name())
				continue
			}
			files = append(files, path.Join("testdata", "errors", e.Name(), first))
		case strings.HasSuffix(e.Name(), ".vare"):
			files = append(files, path.Join("testdata", "errors", e.Name()))
		}
	}
	if len(files) < 600 {
		t.Fatalf("%d programs under testdata/run and testdata/errors, want at least 600", len(files))
	}
	for _, file := range files {
		t.Run(file, func(t *testing.T) {
			ids, line, err := firstComment(root, file)
			if err != nil {
				t.Fatal(err)
			}
			if len(ids) == 0 {
				t.Fatalf("%s has no line // covers: in its first comment", file)
			}
			for _, id := range ids {
				if !known[id] {
					t.Errorf("%s:%d names %s, which is not a rule in force", file, line, id)
				}
			}
		})
	}
}
