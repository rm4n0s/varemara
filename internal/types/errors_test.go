package types

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/parser"
	"github.com/rm4n0s/varemara/internal/source"
)

// wantedErrors returns, for every marked line of src, the texts its
// diagnostics must contain. The text between the quotes is taken as it is,
// so that a message with quotes in it can be written without escapes: it
// ends at the last quote of the line.
func wantedErrors(src []byte) map[int][]string {
	want := map[int][]string{}
	for n, line := range strings.Split(string(src), "\n") {
		i := strings.Index(line, "// ERROR \"")
		if i < 0 {
			continue
		}
		text := line[i+len("// ERROR \""):]
		j := strings.LastIndex(text, "\"")
		if j < 0 {
			continue
		}
		want[n+1] = append(want[n+1], text[:j])
	}
	return want
}

// errorCheck parses and checks the file path, a package of one file, and
// compares its diagnostics with the // ERROR marks of its lines: a marked
// line must have a diagnostic that contains the text, and no other line may
// have one. All differences are reported.
func errorCheck(t *testing.T, path string) {
	t.Helper()
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	set := source.NewSet()
	file := set.Add(&source.File{Name: filepath.Base(path), Content: src})
	var diags source.Diagnostics
	tree := parser.ParseFile(file, &diags)
	if diags.Len() == 0 {
		Check([]*ast.File{tree}, set, &diags)
	}
	diags.Sort(set)

	got := map[int][]string{}
	for _, d := range diags.List() {
		line := set.Position(d.Pos).Line
		got[line] = append(got[line], d.Msg)
	}
	want := wantedErrors(src)

	for line := 1; line <= strings.Count(string(src), "\n")+1; line++ {
		msgs, texts := got[line], want[line]
		for _, text := range texts {
			found := false
			for _, msg := range msgs {
				if strings.Contains(msg, text) {
					found = true
				}
			}
			if !found {
				t.Errorf("%s:%d: no diagnostic with %s; the line has: %s", path, line, strconv.Quote(text), strings.Join(msgs, " | "))
			}
		}
		for _, msg := range msgs {
			marked := false
			for _, text := range texts {
				if strings.Contains(msg, text) {
					marked = true
				}
			}
			if !marked {
				t.Errorf("%s:%d: unexpected diagnostic: %s", path, line, msg)
			}
		}
	}
}

// TestErrorFiles runs every file of testdata/errors, the programs that
// must not compile, and of testdata/check, programs that the checker must
// accept: those have no marks.
func TestErrorFiles(t *testing.T) {
	for _, dir := range []string{"errors", "check"} {
		files, err := filepath.Glob("../../testdata/" + dir + "/*.vare")
		if err != nil {
			t.Fatal(err)
		}
		if len(files) == 0 {
			t.Fatalf("no file in testdata/%s", dir)
		}
		for _, path := range files {
			t.Run(dir+"/"+filepath.Base(path), func(t *testing.T) {
				errorCheck(t, path)
				src, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				marks := len(wantedErrors(src))
				if dir == "check" && marks != 0 {
					t.Errorf("%s has %d // ERROR marks: a file of testdata/check has none", path, marks)
				}
				if dir == "errors" && marks == 0 {
					t.Errorf("%s has no // ERROR mark", path)
				}
			})
		}
	}
}
