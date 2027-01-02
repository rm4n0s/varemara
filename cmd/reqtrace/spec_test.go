package main

import (
	"bytes"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"
)

const (
	specFile   = "../../docs/SPEC.md"
	listFile   = "../../docs/qualification/requirements.tsv"
	readmeFile = "../../std/README.md"
	stdDir     = "../../std"
)

// TestReadSpec reads small documents: where a mark stands decides what
// its text is.
func TestReadSpec(t *testing.T) {
	tests := []struct {
		name string
		doc  string
		want []Rule // ID, Section, Need and Text
	}{
		{
			"a sentence of a paragraph",
			"## 4. Source\n\nAs in Go. A name is exported.<!--VR-0001--> Reasons follow.\n",
			[]Rule{{ID: "VR-0001", Section: "4", Need: "both", Text: "A name is exported."}},
		},
		{
			"the first sentence of a paragraph, and the section of a subheading",
			"## 4. Source\n### 4.2 Lexical elements\nA file is UTF-8.<!--VR-0002 front--> More.\n",
			[]Rule{{ID: "VR-0002", Section: "4.2", Need: "front", Text: "A file is UTF-8."}},
		},
		{
			"a colon starts the sentence",
			"### 5.1 Types\nThe types: `int` and `uint`.<!--VR-0003-->\n",
			[]Rule{{ID: "VR-0003", Section: "5.1", Need: "both", Text: "`int` and `uint`."}},
		},
		{
			"a stop between backquotes is no end of a sentence",
			"### 5.1 Types\nA version is `v1. 2` or so.<!--VR-0004-->\n",
			[]Rule{{ID: "VR-0004", Section: "5.1", Need: "both", Text: "A version is `v1. 2` or so."}},
		},
		{
			"the one mark at the end of a list item takes the item",
			"### 5.1 Types\n- A slice is a view. It is never freed.<!--VR-0005 c-->\n  - An item below.<!--VR-0006 native-->\n",
			[]Rule{
				{ID: "VR-0005", Section: "5.1", Need: "c", Text: "A slice is a view. It is never freed."},
				{ID: "VR-0006", Section: "5.1", Need: "native", Text: "An item below."},
			},
		},
		{
			"marks inside an item take their sentences, and a mark ends the text of the next",
			"### 6 Functions\n- Results are Go's.<!--VR-0007--> Several are allowed; one is fine.<!--VR-0008--> A method is a value.<!--VR-0009-->\n",
			[]Rule{
				{ID: "VR-0007", Section: "6", Need: "both", Text: "Results are Go's."},
				{ID: "VR-0008", Section: "6", Need: "both", Text: "Several are allowed; one is fine."},
				{ID: "VR-0009", Section: "6", Need: "both", Text: "A method is a value."},
			},
		},
		{
			"a semicolon split by a mark",
			"### 6 Functions\n- It is a panic;<!--VR-0010--> the message is `x`.<!--VR-0011 front-->\n",
			[]Rule{
				{ID: "VR-0010", Section: "6", Need: "both", Text: "It is a panic;"},
				{ID: "VR-0011", Section: "6", Need: "front", Text: "the message is `x`."},
			},
		},
		{
			"a table row takes the whole row",
			"### 4.5 Directives\n| Directive | Meaning |\n|---|---|\n| `//vare:packed` | no padding. None at all <!--VR-0012--> |\n",
			[]Rule{{ID: "VR-0012", Section: "4.5", Need: "both", Text: "`//vare:packed` | no padding. None at all"}},
		},
		{
			"marks between backquotes, in a block of code and in an indented block are text",
			"### 22.2 Rules\nA mark is `<!--VR-0412-->`.\n```\nx <!--VR-0013-->\n```\n- item\n  ```go\n  y <!--VR-0014-->\n  ```\nThe end.<!--VR-0015-->\n",
			[]Rule{{ID: "VR-0015", Section: "22.2", Need: "both", Text: "The end."}},
		},
		{
			"a line that goes on joins its paragraph, and no rule is no rule",
			"### 7 Statements\nA defer runs\nat the end.<!--VR-0016-->\n- A reason.<!--no rule-->\n",
			[]Rule{{ID: "VR-0016", Section: "7", Need: "both", Text: "A defer runs at the end."}},
		},
		{
			"a question mark ends a sentence",
			"### 7 Statements\nWhy? Because a block ends.<!--VR-0017-->\n",
			[]Rule{{ID: "VR-0017", Section: "7", Need: "both", Text: "Because a block ends."}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := readSpec(tt.doc)
			if err != nil {
				t.Fatalf("readSpec: %v", err)
			}
			if len(got) != len(tt.want) {
				t.Fatalf("got %d rules, want %d: %+v", len(got), len(tt.want), got)
			}
			for i, w := range tt.want {
				g := got[i]
				if g.ID != w.ID || g.Section != w.Section || g.Need != w.Need || g.Text != w.Text || g.State != stateInForce {
					t.Errorf("rule %d:\n got %+v\nwant %+v", i, g, w)
				}
			}
		})
	}
}

// TestReadSpecErrors: each mistake of the marks with its route.
func TestReadSpecErrors(t *testing.T) {
	tests := []struct {
		name  string
		doc   string
		route string
	}{
		{"a mark twice", "## 4. Source\nA.<!--VR-0001--> B.<!--VR-0001-->\n", "readSpec." + tagMarkTwice},
		{"a mark without text", "## 4. Source\n<!--VR-0001--> B.\n", "readSpec." + tagMarkWithoutText},
		{"a mark behind a mark", "## 4. Source\nA.<!--VR-0001--><!--VR-0002-->\n", "readSpec." + tagMarkWithoutText},
		{"a need that is no need", "## 4. Source\nA.<!--VR-0001 all-->\n", "readSpec->marksOf." + tagBadMark},
		{"a number of three digits", "## 4. Source\nA.<!--VR-001-->\n", "readSpec->marksOf." + tagBadMark},
		{"two marks in a row", "## 4. Source\n| a.<!--VR-0001--> | b <!--VR-0002--> |\n", "readSpec." + tagTwoMarksInRow},
		{"a mark in the first row of a table", "## 4. Source\n| a | b <!--VR-0001--> |\n|---|---|\n| c | d |\n", "readSpec." + tagMarkInHeader},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := readSpec(tt.doc)
			assertRoute(t, err, tt.route)
		})
	}
}

// TestMerge: the withdrawn rows stay, a rule that is gone is an error,
// and so is a withdrawn identifier that is used again.
func TestMerge(t *testing.T) {
	spec := []Rule{
		{ID: "VR-0003", Section: "4", Need: "both", State: stateInForce, Text: "C."},
		{ID: "VR-0001", Section: "4", Need: "front", State: stateInForce, Text: "A, new text."},
	}
	old := []Rule{
		{ID: "VR-0001", Section: "4", Need: "front", State: stateInForce, Text: "A."},
		{ID: "VR-0002", Section: "5", Need: "both", State: "withdrawn 0.11.0", Text: "B."},
	}
	got, err := merge(old, spec)
	if err != nil {
		t.Fatal(err)
	}
	want := "identifier\tsection\tneed\tstate\ttext\n" +
		"VR-0001\t4\tfront\tin force\tA, new text.\n" +
		"VR-0002\t5\tboth\twithdrawn 0.11.0\tB.\n" +
		"VR-0003\t4\tboth\tin force\tC.\n"
	if s := formatList(got); s != want {
		t.Errorf("got\n%s\nwant\n%s", s, want)
	}
	if n := nextID(old, spec); n != "VR-0004" {
		t.Errorf("nextID = %s", n)
	}
	back, err := readList(want)
	if err != nil {
		t.Fatal(err)
	}
	if formatList(back) != want {
		t.Errorf("the list does not read back:\n%s", formatList(back))
	}

	_, err = merge(old, spec[:1])
	assertRoute(t, err, "merge."+tagRuleGone)
	_, err = merge(old, append(spec, Rule{ID: "VR-0002", State: stateInForce, Text: "B."}))
	assertRoute(t, err, "merge."+tagWithdrawnMarkBack)
	for _, bad := range []string{"VR-0001\t4\tnative-riscv64\tin force\tA.\n", "VR-0001\t4\tboth\tin force\n", "VR-0001\t4\tall\tin force\tA.\n", "VR-0001\t4\tboth\tgone\tA.\n", "X-1\t4\tboth\tin force\tA.\n"} {
		_, err = readList(bad)
		assertRoute(t, err, "readList."+tagBadListLine)
	}
}

// TestTheList: requirements.tsv is what the command writes from the specification, no identifier stands twice, and the numbers have no gap.
// covers: VR-1918 VR-1933
func TestTheList(t *testing.T) {
	doc, err := os.ReadFile(specFile)
	if err != nil {
		t.Fatal(err)
	}
	text, err := os.ReadFile(listFile)
	if err != nil {
		t.Fatal(err)
	}
	spec, err := readSpec(string(doc))
	if err != nil {
		t.Fatal(err)
	}
	table, err := os.ReadFile(readmeFile)
	if err != nil {
		t.Fatal(err)
	}
	library, err := readLibrary(string(table))
	if err != nil {
		t.Fatal(err)
	}
	old, err := readList(string(text))
	if err != nil {
		t.Fatal(err)
	}
	rules, err := merge(old, append(spec, library...))
	if err != nil {
		t.Fatal(err)
	}
	if got := formatList(rules); got != string(text) {
		t.Errorf("%s is not what the command writes from %s: run go run ./cmd/reqtrace list", listFile, specFile)
	}
	seen := map[string]bool{}
	count := map[string]int{}
	for _, r := range old {
		if seen[r.ID] {
			t.Errorf("%s stands twice in the list", r.ID)
		}
		seen[r.ID] = true
		prefix := r.ID[:3]
		count[prefix]++
		if idNumber(r.ID) != count[prefix] {
			t.Errorf("%s is the rule number %d of its kind: the numbers have a gap", r.ID, count[prefix])
		}
	}
}

// TestNoMarkOutsideTheRules: §1 to §3 and §18 to §20 have no rule (SPEC §22.2), and no block of code has a mark.
// covers: VR-1930
func TestNoMarkOutsideTheRules(t *testing.T) {
	doc, err := os.ReadFile(specFile)
	if err != nil {
		t.Fatal(err)
	}
	spec, err := readSpec(string(doc))
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range spec {
		switch strings.SplitN(r.Section, ".", 2)[0] {
		case "", "1", "2", "3", "18", "19", "20":
			t.Errorf("%s at line %d is in §%s, which has no rules", r.ID, r.Line, r.Section)
		}
	}
	inCode := false
	for i, line := range strings.Split(string(doc), "\n") {
		if fenceRe.MatchString(line) {
			inCode = !inCode
			continue
		}
		if inCode && strings.Contains(line, "<!--") {
			t.Errorf("line %d: a block of code has a mark: %s", i+1, line)
		}
	}
}

// markedChapters are the chapters of the specification whose rules are
// marked: each of their list items and table rows has a mark or says
// that it has no rule.
// §23 is marked by the steps that build its targets (step 34.6 on).
var markedChapters = map[string]bool{
	"4": true, "5": true, "6": true, "7": true, "8": true, "9": true, "10": true, "11": true, "12": true,
	"13": true, "14": true, "15": true, "16": true, "17": true, "21": true, "22": true,
	"24": true, "25": true, "26": true, "27": true, "28": true,
}

// TestEveryItemHasAMark: every list item and table row of the marked
// chapters is a rule or says that it is none (<!--no rule-->), so that no rule is forgotten.
// covers: VR-1927
func TestEveryItemHasAMark(t *testing.T) {
	doc, err := os.ReadFile(specFile)
	if err != nil {
		t.Fatal(err)
	}
	blocks, err := unmarked(string(doc), markedChapters)
	if err != nil {
		t.Fatal(err)
	}
	for _, b := range blocks {
		t.Errorf("SPEC.md:%d (§%s): an item or a row with neither a mark nor <!--no rule-->: %.80s", b.line, b.section, b.text)
	}
}

// TestUnmarked reads a small document: the first row of a table, a
// paragraph and a block of code need no mark, and a chapter that is not
// marked yet is not looked at.
func TestUnmarked(t *testing.T) {
	doc := "## 4. Source\nA paragraph.\n| Head | Meaning |\n|---|---|\n| a | b <!--VR-0001--> |\n| c | d |\n- An item.<!--no rule-->\n- Another.\n  - Below.<!--VR-0002-->\n```\n- code\n```\n## 13. Later\n- Not yet.\n"
	blocks, err := unmarked(doc, map[string]bool{"4": true})
	if err != nil {
		t.Fatal(err)
	}
	var got []int
	for _, b := range blocks {
		got = append(got, b.line)
	}
	if len(got) != 2 || got[0] != 6 || got[1] != 8 {
		t.Errorf("unmarked lines %v, want [6 8]", got)
	}
}

// TestReadLibrary reads a small table of packages.
func TestReadLibrary(t *testing.T) {
	head := "# The library\n\n| Package | Tier | From | Rule |\n|---|---|---|---|\n"
	doc := head + "| `runtime` | 0 | Varemara's own (SPEC §16.6) | `VL-0001`: does what SPEC §16.6 says |\n" +
		"| `strings` | 1 | Go 1.27.3 | `VL-0002`: does what Go's package does, but for what its `PORT.md` lists |\n" +
		"\n| Not ported | Why |\n|---|---|\n| `plugin` | no |\n"
	rules, err := readLibrary(doc)
	if err != nil {
		t.Fatal(err)
	}
	want := []Rule{
		{ID: "VL-0001", Section: "16.6", Need: needBoth, State: stateInForce, Text: "`runtime`: does what SPEC §16.6 says", Line: 5},
		{ID: "VL-0002", Section: "17.1", Need: needBoth, State: stateInForce, Text: "`strings`: does what Go's package does, but for what its `PORT.md` lists", Line: 6},
	}
	if len(rules) != len(want) {
		t.Fatalf("got %+v", rules)
	}
	for i := range want {
		if rules[i] != want[i] {
			t.Errorf("rule %d:\n got %+v\nwant %+v", i, rules[i], want[i])
		}
	}
	_, err = readLibrary(head + "| `strings` | 1 | Go 1.27.3 | no rule here |\n")
	assertRoute(t, err, "readLibrary."+tagLibraryRowWithoutRule)
	_, err = readLibrary(head + "| `a` | 1 | Go | `VL-0001`: x |\n| `b` | 1 | Go | `VL-0001`: y |\n")
	assertRoute(t, err, "readLibrary."+tagMarkTwice)
}

// TestLibraryRules: every package of std that a program can import has its
// VL- rule, and every VL- rule names a package of std.
func TestLibraryRules(t *testing.T) {
	table, err := os.ReadFile(readmeFile)
	if err != nil {
		t.Fatal(err)
	}
	rules, err := readLibrary(string(table))
	if err != nil {
		t.Fatal(err)
	}
	ruled := map[string]bool{}
	for _, r := range rules {
		pkg := strings.Trim(strings.SplitN(r.Text, ":", 2)[0], "`")
		ruled[pkg] = true
		if !hasSource(t, filepath.Join(stdDir, filepath.FromSlash(pkg))) {
			t.Errorf("%s names %s, which is no package of std", r.ID, pkg)
		}
	}
	err = filepath.WalkDir(stdDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(stdDir, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if d.Name() == "testdata" || strings.HasPrefix(d.Name(), ".") && rel != "." {
			return filepath.SkipDir
		}
		importable := rel != "." && !slices.Contains(strings.Split(rel, "/"), "internal")
		if importable && hasSource(t, path) && !ruled[rel] {
			t.Errorf("the package %s has no VL- rule in the table of std/README.md", rel)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(rules) < 100 {
		t.Errorf("only %d rules of packages", len(rules))
	}
}

// hasSource says whether a directory has a .vare file that is no test file.
func hasSource(t *testing.T, dir string) bool {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".vare") && !strings.HasSuffix(e.Name(), "_test.vare") {
			return true
		}
	}
	return false
}

// TestCommand runs the command on files of a temporary directory.
func TestCommand(t *testing.T) {
	dir := t.TempDir()
	spec := filepath.Join(dir, "SPEC.md")
	list := filepath.Join(dir, "q", "requirements.tsv")
	write(t, spec, "## 4. Source\nA.<!--VR-0001--> B.<!--VR-0002 front-->\n")
	var out bytes.Buffer
	if code := run([]string{"list", "-spec", spec, "-list", list}, &out, &out); code != exitOK {
		t.Fatalf("list: exit %d: %s", code, out.String())
	}
	got, err := os.ReadFile(list)
	if err != nil {
		t.Fatal(err)
	}
	want := listHeader + "\nVR-0001\t4\tboth\tin force\tA.\nVR-0002\t4\tfront\tin force\tB.\n"
	if string(got) != want {
		t.Errorf("list wrote\n%s", got)
	}
	out.Reset()
	if code := run([]string{"mark", "-next", "-spec", spec, "-list", list}, &out, io.Discard); code != exitOK || out.String() != "VR-0003\n" {
		t.Errorf("mark -next: exit %d, %q", code, out.String())
	}

	// The rules of the packages come from the README of the library.
	readme := write(t, filepath.Join(dir, "README.md"), "| Package | From | Rule |\n|---|---|---|\n| `strings` | Go 1.27.3 | `VL-0001`: does what Go's package does, but for what its `PORT.md` lists |\n")
	if code := run([]string{"list", "-spec", spec, "-readme", readme, "-list", list}, &out, &out); code != exitOK {
		t.Fatalf("list: exit %d: %s", code, out.String())
	}
	if got, _ := os.ReadFile(list); string(got) != listHeader+"\nVL-0001\t17.1\tboth\tin force\t`strings`: does what Go's package does, but for what its `PORT.md` lists\n"+want[len(listHeader)+1:] {
		t.Errorf("list with a README wrote\n%s", got)
	}

	// A rule taken away by hand: its line says withdrawn, and the next
	// number is still after it.
	write(t, spec, "## 4. Source\nA.<!--VR-0001-->\n")
	write(t, list, listHeader+"\nVR-0001\t4\tboth\tin force\tA.\nVR-0002\t4\tfront\twithdrawn 0.11.0\tB.\n")
	if code := run([]string{"list", "-spec", spec, "-list", list}, &out, &out); code != exitOK {
		t.Fatalf("list: exit %d", code)
	}
	if got, _ := os.ReadFile(list); string(got) != listHeader+"\nVR-0001\t4\tboth\tin force\tA.\nVR-0002\t4\tfront\twithdrawn 0.11.0\tB.\n" {
		t.Errorf("list wrote\n%s", got)
	}
	out.Reset()
	if code := run([]string{"mark", "-next", "-spec", spec, "-list", list}, &out, io.Discard); code != exitOK || out.String() != "VR-0003\n" {
		t.Errorf("mark -next: exit %d, %q", code, out.String())
	}

	// A rule gone without being withdrawn: exit code 2 and the route.
	write(t, list, listHeader+"\nVR-0001\t4\tboth\tin force\tA.\nVR-0002\t4\tfront\tin force\tB.\n")
	var stderr bytes.Buffer
	if code := run([]string{"list", "-spec", spec, "-list", list}, io.Discard, &stderr); code != exitError {
		t.Errorf("exit %d, want %d", code, exitError)
	}
	if !strings.Contains(stderr.String(), "route: command->list->merge."+tagRuleGone) || !strings.Contains(stderr.String(), "id: VR-0002") {
		t.Errorf("stderr:\n%s", stderr.String())
	}
}

// TestCommandErrors: the errors of the command with their routes.
func TestCommandErrors(t *testing.T) {
	dir := t.TempDir()
	spec := filepath.Join(dir, "SPEC.md")
	write(t, spec, "## 4. Source\nA.<!--VR-0001-->\n")
	readOnly := filepath.Join(dir, "ro")
	if err := os.Mkdir(readOnly, 0o555); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name  string
		args  []string
		route string
	}{
		{"no subcommand", nil, "command." + tagUsage},
		{"an unknown subcommand", []string{"show"}, "command." + tagUsage},
		{"mark without -next", []string{"mark"}, "command." + tagUsage},
		{"an unknown flag", []string{"list", "-x"}, "command." + tagUsage},
		{"an argument", []string{"list", "extra"}, "command." + tagUsage},
		{"no specification", []string{"list", "-spec", filepath.Join(dir, "none.md")}, "command->list->load." + tagSpecReadFailed},
		{"a list that is a directory", []string{"list", "-spec", spec, "-list", dir}, "command->list->load." + tagListReadFailed},
		{"a list that cannot be written", []string{"list", "-spec", spec, "-list", filepath.Join(readOnly, "r.tsv")}, "command->list." + tagListWriteFailed},
		{"a mark that is wrong", []string{"mark", "-next", "-spec", write(t, filepath.Join(dir, "bad.md"), "## 4\nA.<!--VR-1-->\n")}, "command->markNext->load->readSpec->marksOf." + tagBadMark},
		{"a README that is a directory", []string{"list", "-spec", spec, "-readme", dir}, "command->list->load." + tagReadmeReadFailed},
		{"a table of packages with a row without a rule", []string{"list", "-spec", spec, "-readme", write(t, filepath.Join(dir, "README.md"), "| Package | From | Rule |\n|---|---|---|\n| `x` | Go | none |\n")}, "command->list->load->readLibrary." + tagLibraryRowWithoutRule},
		{"a line of the list that is wrong", []string{"mark", "-next", "-spec", spec, "-list", write(t, filepath.Join(dir, "bad.tsv"), "x\n")}, "command->markNext->load->readList." + tagBadListLine},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertRoute(t, command(tt.args, io.Discard), tt.route)
		})
	}
	err := command([]string{"mark", "-next", "-spec", spec, "-list", filepath.Join(dir, "none.tsv")}, failingWriter{})
	assertRoute(t, err, "command->markNext."+tagOutputWriteFailed)
}

// A failingWriter fails every write.
type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, os.ErrClosed }

func write(t *testing.T, file, text string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return file
}

func assertRoute(t *testing.T, err error, route string) {
	t.Helper()
	appErr, ok := errors.FromError(err)
	if !ok {
		t.Fatalf("expected *errors.Error, got %T: %v", err, err)
	}
	if !appErr.HasRoute(route) {
		t.Errorf("unexpected failure path: %s, want %s", appErr.Route(), route)
	}
}
