package c

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"
	"github.com/rm4n0s/varemara/check/lowered"
)

// A projectFixture allows semantic fault injection independently of the
// digest checks. The unmodified inputs must first pass the real reader.
type projectFixture struct {
	layout lowered.CLayout
	inv    inventory
	files  map[string]string
}

func readFixture(t *testing.T, lowFile string) *projectFixture {
	t.Helper()
	dir := filepath.Dir(lowFile)
	low, err := lowered.ReadFile(lowFile)
	if err != nil {
		t.Fatal(err)
	}
	report, err := ReadProject(low, lowFile, filepath.Join(dir, "project.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !report.Shown() {
		t.Fatalf("unmodified project not shown: %v", report.Problems)
	}
	read := func(name string) []byte {
		text, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		return text
	}
	h := &projectFixture{files: map[string]string{}}
	if err := json.Unmarshal(read(lowFile+".units"), &h.layout); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(read(filepath.Join(dir, "project.json")), &h.inv); err != nil {
		t.Fatal(err)
	}
	for _, item := range h.inv.Files {
		h.files[item.Path] = string(read(filepath.Join(dir, item.Path)))
	}
	return h
}

func (h *projectFixture) changed(t *testing.T, low *lowered.Program, old, now string) *placementIndex {
	t.Helper()
	x := placement(low, &h.layout, h.inv.Names)
	x.files = maps.Clone(h.files)
	if old == "" {
		return x
	}
	found := 0
	for file, s := range x.files {
		if strings.Contains(s, old) {
			found += strings.Count(s, old)
			x.files[file] = strings.Replace(s, old, now, 1)
		}
	}
	if found != 1 {
		t.Fatalf("expected one occurrence of %q, got %d", old, found)
	}
	return x
}

func (h *projectFixture) compare(t *testing.T, low *lowered.Program, old, now string) (*Report, error) {
	p, err := h.changed(t, low, old, now).parse(low)
	if err != nil {
		return nil, err
	}
	return p.check(), nil
}

// The single-unit grammar is used only for isolated document examples.
// ReadFile reads the C file with the name and compares it with the lowered form.
func ReadFile(low *lowered.Program, name string) (*Report, error) {
	text, err := os.ReadFile(name)
	if err != nil {
		return nil, errors.NewErr(TagFileUnreadable, err).SetMetadata("file", name)
	}
	return Check(low, string(text))
}

// Check compares the text of a C file with the lowered form. The error is that
// of a file that is not in the subset of SHAPES-c.md.
func Check(low *lowered.Program, text string) (*Report, error) {
	p, err := load(low, text)
	if err != nil {
		return nil, err
	}
	return p.check(), nil
}

// load parses the text of a C file.
func load(low *lowered.Program, text string) (*program, error) {
	head := head
	if low.Word == 4 {
		head += moduleHead
	}
	rest, ok := strings.CutPrefix(text, head)
	if !ok {
		line := 1
		for i := 0; i < len(text) && i < len(head) && text[i] == head[i]; i++ {
			if text[i] == '\n' {
				line++
			}
		}
		return nil, errors.New(TagNotInSubset, "the file does not start with the text of SHAPES-c.md", "line", line)
	}
	tokens, err := lex(rest, 1+strings.Count(head, "\n"))
	if err != nil {
		return nil, err
	}
	f, err := parse(tokens, low.Sanitizer, low.Word)
	if err != nil {
		return nil, err
	}
	return newProgram(low, f), nil
}
