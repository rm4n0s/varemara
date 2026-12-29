package main

import (
	"io"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"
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

// TestReportReadsTheTree makes the report of this repository out of no test that ran: it
// reads every comment covers: of every test, and stops at a word that is no rule in force.
// covers: VR-1936
func TestReportReadsTheTree(t *testing.T) {
	root := filepath.Join("..", "..")
	open := filepath.Join(root, "docs", "qualification", "open.tsv")
	code, err := reportCommand([]string{"-root", root, "-list", listFile, "-open", open, "-trace", "", "-json", "-"}, strings.NewReader(""), io.Discard)
	if err != nil {
		var route string
		if appErr, ok := errors.FromError(err); ok {
			route = appErr.Route()
		}
		t.Fatalf("%v (%s)", err, route)
	}
	if code != exitMissing {
		t.Errorf("exit code %d, want %d: no rule has a test that ran", code, exitMissing)
	}
}

// TestTraceDeclarations catches missing test declarations and stale open
// entries before the full run. Only the report counts actual passing tests.
func TestTraceDeclarations(t *testing.T) {
	root := filepath.Join("..", "..")
	text, err := os.ReadFile(listFile)
	if err != nil {
		t.Fatal(err)
	}
	rules, err := readList(string(text))
	if err != nil {
		t.Fatal(err)
	}
	byID, known, library := indexRules(rules)
	text, err = os.ReadFile(filepath.Join(root, "docs", "qualification", "open.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	open, err := readOpen(string(text), byID)
	if err != nil {
		t.Fatal(err)
	}
	units, err := findTests(root, known, library)
	if err != nil {
		t.Fatal(err)
	}
	type key struct{ id, backend string }
	declared := map[key]string{}
	for _, u := range units {
		for _, id := range u.rules {
			if u.backend != "" {
				declared[key{id, u.backend}] = u.name
			} else {
				declared[key{id, needC}] = u.name
				if u.native {
					for _, b := range needsOf(needNative) {
						declared[key{id, b}] = u.name
					}
					declared[key{id, needWindows}] = u.name
				}
			}
			if u.front {
				declared[key{id, needFront}] = u.name
			}
		}
	}
	for _, r := range rules {
		if !known[r.ID] {
			continue
		}
		for _, b := range needsOf(r.Need) {
			test := declared[key{r.ID, b}]
			reason := open[r.ID][b]
			if slices.Contains(onProcessors, b) {
				// Cross-compilers are optional, even when a test exists.
				if test != "" || open[r.ID][needNative] != "" {
					continue
				}
			}
			if test == "" && reason == "" {
				t.Errorf("%s %s has neither a test nor an open entry", r.ID, b)
			} else if test != "" && reason != "" {
				t.Errorf("%s %s is open but named by %s", r.ID, b, test)
			}
		}
	}
}
