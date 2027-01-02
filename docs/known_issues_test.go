package docs

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// The two documents of SPEC §22.14 (step 33.2).
const (
	knownIssues  = "qualification/KNOWN-ISSUES.md"
	safetyManual = "qualification/SAFETY-MANUAL.md"
)

var (
	issueLine   = regexp.MustCompile(`^### (KI-(\d+)): (.+)$`)
	issueState  = regexp.MustCompile(`^(open|fixed in \d+\.\d+\.\d+(-alpha\.[0-9]+)?)$`)
	issueField  = regexp.MustCompile("^(State|Test|Versions): (.+)$")
	namedTest   = regexp.MustCompile("`(Test\\w+)`")
	namedPath   = regexp.MustCompile("`((?:testdata|std|scripts|internal|cmd)/[^`* ]+)`")
	keepAway    = "*Keep away from it*"
	codeSpan    = regexp.MustCompile("`[^`\n]*`")
	markdownRef = regexp.MustCompile(`\]\(([^)#]+)(?:#[^)]*)?\)`)
)

// An issue is an entry of KNOWN-ISSUES.md.
type issue struct {
	name   string            // KI-1
	fields map[string]string // State, Test, Versions
	text   string            // the words below them
}

// issuesOf reads the entries of the text, and says what is wrong with them. The
// directories are those below root.
func issuesOf(text, root string) (list []issue, wrong []string) {
	say := func(name, format string, args ...any) { wrong = append(wrong, name+": "+fmt.Sprintf(format, args...)) }
	var at *issue
	for _, line := range strings.Split(text, "\n") {
		switch {
		case issueLine.MatchString(line):
			m := issueLine.FindStringSubmatch(line)
			list = append(list, issue{name: m[1], fields: map[string]string{}})
			at = &list[len(list)-1]
			if m[2] != fmt.Sprint(len(list)) {
				say(m[1], "the entries are not numbered from 1 in their order")
			}
		case strings.HasPrefix(line, "#"):
			if strings.Contains(line, "KI-") {
				say(line, "not a heading of an entry: ### KI-<number>: <title>")
			}
			at = nil
		case at != nil && at.text == "" && issueField.MatchString(line):
			m := issueField.FindStringSubmatch(line)
			if at.fields[m[1]] != "" {
				say(at.name, "two lines %s:", m[1])
			}
			at.fields[m[1]] = strings.Trim(m[2], "`")
		case at != nil && strings.TrimSpace(line) != "":
			at.text += line + "\n"
		}
	}
	for _, x := range list {
		state, test := x.fields["State"], x.fields["Test"]
		switch {
		case !issueState.MatchString(state):
			say(x.name, "the state is %q, and not \"open\" or \"fixed in <version>\"", state)
		case state == "open" && !strings.Contains(x.text, keepAway):
			say(x.name, "an open entry does not say how to keep away from it (%s)", keepAway)
		case state != "open" && test == "":
			say(x.name, "a fixed entry has no line Test:")
		}
		if x.fields["Versions"] == "" || x.text == "" {
			say(x.name, "the entry does not say which versions had it, or how it shows")
		}
		if test != "" {
			if _, err := os.Stat(filepath.Join(root, test)); err != nil {
				say(x.name, "the test is not there: %v", err)
			}
		}
		for _, m := range namedTest.FindAllStringSubmatch(x.text, -1) {
			if !hasTest(filepath.Join(root, test), m[1]) {
				say(x.name, "%s has no test %s", test, m[1])
			}
		}
		for _, m := range namedPath.FindAllStringSubmatch(x.text, -1) {
			if _, err := os.Stat(filepath.Join(root, m[1])); err != nil {
				say(x.name, "it names what is not there: %v", err)
			}
		}
	}
	return list, wrong
}

// hasTest says whether a file of tests of the directory has the function.
func hasTest(dir, name string) bool {
	files, err := filepath.Glob(filepath.Join(dir, "*_test.*"))
	if err != nil {
		return false
	}
	return slices.ContainsFunc(files, func(file string) bool {
		text, err := os.ReadFile(file)
		return err == nil && strings.Contains(string(text), "\nfunc "+name+"(")
	})
}

// TestKnownIssues reads the entries of KNOWN-ISSUES.md: each has its state, the
// versions that had it, and a fixed one a test that is there.
// covers: VR-1926
func TestKnownIssues(t *testing.T) {
	text, err := os.ReadFile(knownIssues)
	if err != nil {
		t.Fatal(err)
	}
	list, wrong := issuesOf(string(text), "..")
	for _, w := range wrong {
		t.Error(w)
	}
	if len(list) == 0 {
		t.Error("the document has no entry")
	}
}

// TestIssuesOf: what is wrong with an entry is told.
func TestIssuesOf(t *testing.T) {
	const good = "### KI-1: One\nState: open\nVersions: 0.1.0\n\nWords. *Keep away from it* so.\n\n" +
		"### KI-2: Two\nState: fixed in 0.2.0\nTest: `docs`\nVersions: 0.1.0\n\nWords. (`TestIssuesOf`, `scripts/README.md`)\n\n## Another part\n\nState: none\n"
	for _, tt := range []struct{ name, old, now, want string }{
		{"right", "", "", ""},
		{"numbered alpha", "fixed in 0.2.0", "fixed in 0.2.0-alpha.11", ""},
		{"timestamped alpha", "fixed in 0.2.0", "fixed in 0.2.0-alpha.20270101000000", ""},
		{"incomplete alpha", "fixed in 0.2.0", "fixed in 0.2.0-alpha.", "KI-2: the state is"},
		{"no state", "State: open\n", "", `KI-1: the state is ""`},
		{"another state", "State: open", "State: repaired", `KI-1: the state is "repaired"`},
		{"a state without a version", "fixed in 0.2.0", "fixed", `KI-2: the state is "fixed"`},
		{"two states", "State: open\n", "State: open\nState: open\n", "KI-1: two lines State:"},
		{"no way around", "*Keep away from it* so.", "", "KI-1: an open entry does not say"},
		{"no test", "Test: `docs`\n", "", "KI-2: a fixed entry has no line Test:"},
		{"a test that is not there", "Test: `docs`", "Test: testdata/run/none", "KI-2: the test is not there"},
		{"a function that is not there", "`TestIssuesOf`", "`TestNone`", "KI-2: docs has no test TestNone"},
		{"a path that is not there", "`scripts/README.md`", "`scripts/none.sh`", "KI-2: it names what is not there"},
		{"no versions", "Versions: 0.1.0\n\nWords. *", "\nWords. *", "KI-1: the entry does not say which versions"},
		{"no words", "Words. (`TestIssuesOf`, `scripts/README.md`)", "", "KI-2: the entry does not say which versions had it, or how it shows"},
		{"a number twice", "KI-2", "KI-1", "KI-1: the entries are not numbered"},
		{"another heading", "### KI-2", "## KI-2", "## KI-2: Two: not a heading of an entry"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			text := good
			if tt.old != "" {
				if text = strings.Replace(good, tt.old, tt.now, 1); text == good {
					t.Fatalf("the text has no %q", tt.old)
				}
			}
			_, wrong := issuesOf(text, "..")
			if got := strings.Join(wrong, "\n"); tt.want == "" && got != "" || !strings.Contains(got, tt.want) {
				t.Errorf("said %q, want %q", got, tt.want)
			}
		})
	}
}

// TestSafetyManual: the manual has its parts, names the flags that the evidence is
// for and the known issues, and what it points at is there.
// covers: VR-2109
func TestSafetyManual(t *testing.T) {
	data, err := os.ReadFile(safetyManual)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for _, part := range []string{"\n## 1. What the compiler is for\n", "It is not for:", "\n## 2. The flags that the evidence is for\n", "\n| `-checked` |", "\n| `-profile safety`",
		"\n| `-strict-c` |", "\n| `-target` |", "| Not shown |", "](KNOWN-ISSUES.md)", "\n## 5. What you do\n", "\nscripts/evidence.sh\n", "\n## 7. Reporting a mistake\n"} {
		if !strings.Contains(text, part) {
			t.Errorf("the manual has no %q", part)
		}
	}
	for _, file := range []string{knownIssues, safetyManual, "qualification/README.md"} {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range markdownRef.FindAllStringSubmatch(codeSpan.ReplaceAllString(string(data), ""), -1) {
			if strings.Contains(m[1], "://") {
				continue
			}
			if _, err := os.Stat(filepath.Join(filepath.Dir(file), m[1])); err != nil {
				t.Errorf("%s: a link goes nowhere: %v", file, err)
			}
		}
	}
}
