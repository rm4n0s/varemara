package docs

import (
	"go/scanner"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// The words of a claim, and the things that a claim would be about
// (docs/IMPLEMENTATION.md, the rules of M27 to M33, rule 1, and SPEC §22.1).
var (
	claimWord   = regexp.MustCompile(`(?i)\b(qualified|certified|compliant|compliance|conformant|safe)\b`)
	claimTarget = regexp.MustCompile(`(?i)\b(compiler|varemara|build|program|executable|backend)s?\b`)
	commentRe   = regexp.MustCompile(`<!--.*?-->`)
	sentenceEnd = regexp.MustCompile(`[.?!]\s+`)
	blockStart  = regexp.MustCompile("^\\s*([-*+] |[0-9]+\\. |\\||#|```|~~~)")
	singleLine  = regexp.MustCompile("^\\s*(\\||#|```|~~~)")
)

// claimsAllowed is the list of the sentences that have the words and are
// no claim, each with its reason.
const claimsAllowed = "qualification/claims-allowed.tsv"

// isClaim says whether a sentence has a word of a claim and a thing that
// it would be about.
func isClaim(sentence string) bool {
	return claimWord.MatchString(sentence) && claimTarget.MatchString(sentence)
}

// TestIsClaim: sentences that are hits and sentences that are not.
// covers: VR-1909
func TestIsClaim(t *testing.T) {
	tests := []struct {
		sentence string
		hit      bool
	}{
		{"The compiler is qualified for ISO 26262.", true},
		{"A build with -checked is a CERTIFIED build.", true},
		{"Varemara programs are safe.", true},
		{"The backend is conformant.", true},
		{"Compliance of the executable is shown.", true},
		{"The executables are compliant.", true},
		{"varemara is compliant", true},
		{"A map is safe for several threads.", false},
		{"The tool is qualified by the ones who use it.", false},
		{"unsafe code in a program", false},
		{"The compiler is fast.", false},
		{"A safety profile of the program.", false},
		{"qualifiedName of the builder", false},
	}
	for _, tt := range tests {
		if got := isClaim(tt.sentence); got != tt.hit {
			t.Errorf("isClaim(%q) = %v, want %v", tt.sentence, got, tt.hit)
		}
	}
}

// A hit is a sentence of a file that has the words of a claim.
type hit struct {
	file, sentence string
}

// TestClaims reads every Markdown file of the repository, every string of
// the Go files under cmd/ and of the .vare files under tools/, every
// script, and every other file of the examples, their comments joined, without reference/, third_party/ and testdata/, and fails for
// each sentence with the words of a claim that is not in
// claims-allowed.tsv, and for each line of that file that names no such
// sentence any more.
func TestClaims(t *testing.T) {
	hits, err := findClaims("..")
	if err != nil {
		t.Fatal(err)
	}
	text, err := os.ReadFile(claimsAllowed)
	if err != nil {
		t.Fatal(err)
	}
	allowed := map[hit]bool{}
	for i, line := range strings.Split(strings.TrimSuffix(string(text), "\n"), "\n") {
		if i == 0 {
			if line != "file\tsentence\treason" {
				t.Fatalf("%s: the first line is %q", claimsAllowed, line)
			}
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) != 3 || f[2] == "" {
			t.Errorf("%s:%d: not file, sentence and reason", claimsAllowed, i+1)
			continue
		}
		allowed[hit{f[0], f[1]}] = true
	}
	found := map[hit]bool{}
	for _, h := range hits {
		found[h] = true
		if !allowed[h] {
			t.Errorf("%s: a sentence says what SPEC §22.1 does not let it say (write what was checked and by what, or list it in %s with the reason):\n\t%s", h.file, claimsAllowed, h.sentence)
		}
	}
	for h := range allowed {
		if !found[h] {
			t.Errorf("%s: a line names a sentence that %s no longer has:\n\t%s", claimsAllowed, h.file, h.sentence)
		}
	}
}

// findClaims returns the hits of the files under root, sorted.
func findClaims(root string) ([]hit, error) {
	var hits []hit
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			switch d.Name() {
			case "reference", "third_party", "testdata", "node_modules":
				return filepath.SkipDir
			}
			if strings.HasPrefix(d.Name(), ".") && rel != "." {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		var units []string
		switch {
		case strings.HasSuffix(rel, ".md"):
			units, err = markdownSentences(path)
		case strings.HasPrefix(rel, "cmd/") && strings.HasSuffix(rel, ".go"),
			strings.HasPrefix(rel, "tools/") && strings.HasSuffix(rel, ".vare"):
			units, err = stringsOf(path)
		case strings.HasPrefix(rel, "scripts/"):
			units, err = lineSentences(path)
		case strings.HasPrefix(rel, "examples/"):
			units, err = commentSentences(path)
		default:
			return nil
		}
		if err != nil {
			return err
		}
		for _, u := range units {
			if isClaim(u) {
				hits = append(hits, hit{rel, u})
			}
		}
		return nil
	})
	slices.SortFunc(hits, func(a, b hit) int {
		if c := strings.Compare(a.file, b.file); c != 0 {
			return c
		}
		return strings.Compare(a.sentence, b.sentence)
	})
	return slices.Compact(hits), err
}

// sentences splits a paragraph into its sentences, with the comments of
// Markdown taken out and the spaces made one.
func sentences(paragraph string) []string {
	paragraph = commentRe.ReplaceAllString(paragraph, "")
	var out []string
	for _, s := range sentenceEnd.Split(paragraph+" ", -1) {
		if s = strings.Join(strings.Fields(s), " "); s != "" {
			out = append(out, s)
		}
	}
	return out
}

// markdownSentences returns the sentences of a Markdown file: the lines of
// a paragraph are joined, an item starts a paragraph of its own, and a
// row, a heading and a fence are each a paragraph alone.
func markdownSentences(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var out []string
	var para []string
	flush := func() {
		if len(para) > 0 {
			out = append(out, sentences(strings.Join(para, " "))...)
			para = nil
		}
	}
	for _, line := range strings.Split(string(data), "\n") {
		if strings.TrimSpace(line) == "" || blockStart.MatchString(line) {
			flush()
		}
		para = append(para, line)
		if singleLine.MatchString(line) {
			flush()
		}
	}
	flush()
	return out, nil
}

// lineSentences returns the sentences of each line of a script.
func lineSentences(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, line := range strings.Split(string(data), "\n") {
		out = append(out, sentences(line)...)
	}
	return out, nil
}

// commentLine is a line of a file of an example that is a comment alone: of Varemara, of
// assembly or of a script. A directive, and the first line of a script, are none.
var commentLine = regexp.MustCompile(`^\s*(?://|#)\s+(.*)$`)

// commentSentences returns the sentences of a file of an example: comments that follow
// each other are joined to a paragraph, which an empty comment ends, and every other line
// stands alone.
func commentSentences(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var out, para []string
	flush := func() {
		out = append(out, sentences(strings.Join(para, " "))...)
		para = nil
	}
	for _, line := range strings.Split(string(data), "\n") {
		if m := commentLine.FindStringSubmatch(line); m != nil {
			para = append(para, m[1])
			continue
		}
		flush()
		out = append(out, sentences(line)...)
	}
	flush()
	return out, nil
}

// TestFindClaims: a claim is found in each kind of file that is read, also over the end of
// a line, and not in the ones that are left out.
// covers: VR-1909
func TestFindClaims(t *testing.T) {
	root := t.TempDir()
	for name, text := range map[string]string{
		"docs/GUIDE.md":                  "Text.\n\nWith the profile the program\nis safe. More.\n",
		"examples/safety/README.md":      "| safe | program |\n",
		"examples/safety/safety.vare":    "package main\n\n// The controller is one of the\n// certified programs. More.\n//\n// Safe.\n// It is.\n",
		"examples/safety/run.sh":         "#!/bin/sh\n# The build is\n# compliant.\necho a safe build\n",
		"cmd/x/x.go":                     "package x\n\nconst a = \"the program is safe\"\n",
		"scripts/a.sh":                   "echo a qualified compiler\n",
		"examples/safety/testdata/a.txt": "a safe program\n",
		"internal/x.go":                  "// a safe program\n",
	} {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got, err := findClaims(root)
	if err != nil {
		t.Fatal(err)
	}
	want := []hit{
		{"cmd/x/x.go", "the program is safe"},
		{"docs/GUIDE.md", "With the profile the program is safe"},
		{"examples/safety/README.md", "| safe | program |"},
		{"examples/safety/run.sh", "The build is compliant"},
		{"examples/safety/run.sh", "echo a safe build"},
		{"examples/safety/safety.vare", "The controller is one of the certified programs"},
		{"scripts/a.sh", "echo a qualified compiler"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("found\n%q\nwant\n%q", got, want)
	}
}

// stringsOf returns the string literals of a file of Go or of Varemara,
// whose literals are Go's, each as one sentence.
func stringsOf(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	fset := token.NewFileSet()
	file := fset.AddFile(path, -1, len(data))
	var s scanner.Scanner
	s.Init(file, data, func(token.Position, string) {}, 0)
	var out []string
	for {
		_, tok, lit := s.Scan()
		if tok == token.EOF {
			break
		}
		if tok != token.STRING {
			continue
		}
		v, err := strconv.Unquote(lit)
		if err != nil {
			continue
		}
		if v = strings.Join(strings.Fields(v), " "); v != "" {
			out = append(out, v)
		}
	}
	return out, nil
}
