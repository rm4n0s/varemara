// Package editors holds what an editor needs for Varemara (SPEC §25.8, step 45.5): a grammar
// in the TextMate format, a syntax file for Vim, and the configuration of three editors. Its
// tests run the grammar over the files of testdata.
package editors

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/parser"
	"github.com/rm4n0s/varemara/internal/source"
)

// The grammar as its file has it: the subset of the TextMate format that it uses.
type rule struct {
	Match         string             `json:"match"`
	Begin         string             `json:"begin"`
	End           string             `json:"end"`
	Name          string             `json:"name"`
	ContentName   string             `json:"contentName"`
	Include       string             `json:"include"`
	Captures      map[string]capture `json:"captures"`
	BeginCaptures map[string]capture `json:"beginCaptures"`
	EndCaptures   map[string]capture `json:"endCaptures"`
	Patterns      []rule             `json:"patterns"`
}

type capture struct {
	Name string `json:"name"`
}

type grammar struct {
	Name       string          `json:"name"`
	ScopeName  string          `json:"scopeName"`
	FileTypes  []string        `json:"fileTypes"`
	Patterns   []rule          `json:"patterns"`
	Repository map[string]rule `json:"repository"`
}

// A compiled is a rule with its expressions compiled by Go's regexp and its includes resolved.
type compiled struct {
	match, begin, end *regexp.Regexp
	name, contentName string
	captures          map[int]string
	beginCaptures     map[int]string
	endCaptures       map[int]string
	patterns          []*compiled
}

// readGrammar reads and compiles the grammar. It fails the test for a file that is not JSON, an
// include that the repository does not have, and an expression that Go's regexp cannot compile:
// the grammar keeps to what both Oniguruma and RE2 run (no looking ahead or behind, no reference
// to a group).
func readGrammar(t *testing.T) (grammar, []*compiled) {
	t.Helper()
	data, err := os.ReadFile("varemara.tmLanguage.json")
	if err != nil {
		t.Fatal(err)
	}
	var g grammar
	if err := json.Unmarshal(data, &g); err != nil {
		t.Fatalf("the grammar is not JSON: %v", err)
	}
	var compile func(rules []rule, where string) []*compiled
	compile = func(rules []rule, where string) []*compiled {
		var out []*compiled
		for i, r := range rules {
			at := where + "/" + strconv.Itoa(i)
			if r.Include != "" {
				inc, ok := g.Repository[strings.TrimPrefix(r.Include, "#")]
				if !strings.HasPrefix(r.Include, "#") || !ok {
					t.Fatalf("%s: the include %q is not in the repository", at, r.Include)
				}
				if inc.Match == "" && inc.Begin == "" {
					out = append(out, compile(inc.Patterns, r.Include)...)
				} else {
					out = append(out, compile([]rule{inc}, r.Include)...)
				}
				continue
			}
			c := &compiled{name: r.Name, contentName: r.ContentName,
				captures: captures(t, r.Captures, at), beginCaptures: captures(t, r.BeginCaptures, at), endCaptures: captures(t, r.EndCaptures, at)}
			for _, e := range []struct {
				src string
				re  **regexp.Regexp
			}{{r.Match, &c.match}, {r.Begin, &c.begin}, {r.End, &c.end}} {
				if e.src == "" {
					continue
				}
				re, err := regexp.Compile(e.src)
				if err != nil {
					t.Fatalf("%s: the expression %q is not one that Go's regexp runs: %v", at, e.src, err)
				}
				*e.re = re
			}
			if (c.begin == nil) != (c.end == nil) || (c.match == nil) == (c.begin == nil) {
				t.Fatalf("%s: a rule has match, or begin and end", at)
			}
			c.patterns = compile(r.Patterns, at)
			out = append(out, c)
		}
		return out
	}
	return g, compile(g.Patterns, "patterns")
}

// captures returns the scope of each group of a rule by its number.
func captures(t *testing.T, m map[string]capture, at string) map[int]string {
	t.Helper()
	out := map[int]string{}
	for k, c := range m {
		n, err := strconv.Atoi(k)
		if err != nil {
			t.Fatalf("%s: the capture %q is no number", at, k)
		}
		out[n] = c.Name
	}
	return out
}

// tokenize applies the grammar to the lines as an editor does, one line at a time with the rules
// that a begin opened carried to the next line, and returns the scopes of each byte of each line.
// At each place the match that starts first wins; of two that start at one place, the end of the
// open rule, then the rules in their order.
func tokenize(scope string, top []*compiled, lines []string) [][][]string {
	var stack []*compiled
	scopes := func(innerName bool) []string {
		s := []string{scope}
		for i, r := range stack {
			if r.name != "" {
				s = append(s, r.name)
			}
			if r.contentName != "" && (innerName || i < len(stack)-1) {
				s = append(s, r.contentName)
			}
		}
		return s
	}
	var out [][][]string
	for _, line := range lines {
		cols := make([][]string, len(line))
		fill := func(from, to int, s []string, extra ...string) {
			for i := from; i < to && i < len(line); i++ {
				cols[i] = append(slices.Clone(s), extra...)
			}
		}
		pos := 0
		for pos < len(line) {
			const (
				none = iota
				isEnd
				isMatch
				isBegin
			)
			kind, start := none, len(line)+1
			var loc []int
			var hit *compiled
			rules := top
			if len(stack) > 0 {
				open := stack[len(stack)-1]
				rules = open.patterns
				if m := open.end.FindStringSubmatchIndex(line[pos:]); m != nil {
					kind, start, loc, hit = isEnd, pos+m[0], m, open
				}
			}
			for _, r := range rules {
				re, k := r.match, isMatch
				if re == nil {
					re, k = r.begin, isBegin
				}
				if m := re.FindStringSubmatchIndex(line[pos:]); m != nil && pos+m[0] < start {
					kind, start, loc, hit = k, pos+m[0], m, r
				}
			}
			if kind == none {
				fill(pos, len(line), scopes(true))
				break
			}
			fill(pos, start, scopes(true))
			end := pos + loc[1]
			var groups map[int]string
			switch kind {
			case isEnd:
				fill(start, end, scopes(false))
				groups = hit.endCaptures
			case isMatch:
				fill(start, end, scopes(true), nonEmpty(hit.name)...)
				groups = hit.captures
			case isBegin:
				fill(start, end, scopes(true), nonEmpty(hit.name)...)
				groups = hit.beginCaptures
			}
			for n, name := range groups {
				if 2*n+1 < len(loc) && loc[2*n] >= 0 {
					for i := pos + loc[2*n]; i < pos+loc[2*n+1]; i++ {
						cols[i] = append(cols[i], name)
					}
				}
			}
			switch kind {
			case isEnd:
				stack = stack[:len(stack)-1]
			case isBegin:
				stack = append(stack, hit)
			}
			if end == pos {
				end++ // a match of no width: the next byte is the start of the next search
			}
			pos = end
		}
		out = append(out, cols)
	}
	return out
}

// nonEmpty returns the list of name, or none when name is empty.
func nonEmpty(name string) []string {
	if name == "" {
		return nil
	}
	return []string{name}
}

// A marker is a line of a test file that says what scope the columns of the source line above it
// have: "// ^^^^ keyword.control.varemara" for the columns of the carets, "// <- scope" for the
// column where its "//" starts; "-scope" says that the columns do not have the scope.
var marker = regexp.MustCompile(`^(\s*)//\s*(\^+|<-)\s+(\S+)\s*$`)

// TestGrammar applies the grammar to every file of testdata and checks each marker.
// covers: VR-2469
func TestGrammar(t *testing.T) {
	g, top := readGrammar(t)
	files, err := filepath.Glob("testdata/*.vare")
	if err != nil || len(files) == 0 {
		t.Fatalf("no test files: %v", err)
	}
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(string(data), "\n")
		scopes := tokenize(g.ScopeName, top, lines)
		source, checked := -1, 0
		for i, line := range lines {
			m := marker.FindStringSubmatchIndex(line)
			if m == nil {
				source = i
				continue
			}
			if source < 0 {
				t.Fatalf("%s:%d: a marker with no line above it", file, i+1)
			}
			want := line[m[6]:m[7]]
			var cols []int
			if line[m[4]:m[5]] == "<-" {
				cols = []int{m[3]} // the column of "//"
			} else {
				for c := m[4]; c < m[5]; c++ {
					cols = append(cols, c)
				}
			}
			for _, c := range cols {
				checked++
				if c >= len(scopes[source]) {
					t.Errorf("%s:%d: column %d is past the end of line %d", file, i+1, c+1, source+1)
					continue
				}
				got := scopes[source][c]
				if not, ok := strings.CutPrefix(want, "-"); ok {
					if slices.Contains(got, not) {
						t.Errorf("%s:%d:%d: %q has the scopes %v, want none of them %s", file, source+1, c+1, lines[source][c:c+1], got, not)
					}
				} else if !slices.Contains(got, want) {
					t.Errorf("%s:%d:%d: %q has the scopes %v, want %s", file, source+1, c+1, lines[source][c:c+1], got, want)
				}
			}
		}
		if checked == 0 {
			t.Errorf("%s has no marker", file)
		}
	}
}

// TestGrammarFile: the grammar file names the language, its scope and the extension of its files.
func TestGrammarFile(t *testing.T) {
	g, _ := readGrammar(t)
	if g.Name != "Varemara" || g.ScopeName != "source.varemara" || !slices.Equal(g.FileTypes, []string{"vare"}) {
		t.Errorf("the grammar names %q, %q, %v", g.Name, g.ScopeName, g.FileTypes)
	}
}

// TestFilesParse: every file of testdata is Varemara that the parser takes without a mistake, so
// that the grammar is tested on what a program has: a marker of the grammar test is a comment,
// which can stand anywhere but between a directive and its declaration.
func TestFilesParse(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("testdata", "*.vare"))
	if err != nil || len(files) == 0 {
		t.Fatalf("the files of testdata: %v, %v", files, err)
	}
	for _, name := range files {
		src, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		set := source.NewSet()
		file := set.Add(&source.File{Name: name, Content: src})
		var diags source.Diagnostics
		parser.ParseFile(file, &diags)
		if diags.Len() > 0 {
			var out strings.Builder
			if err := diags.Print(&out, set); err != nil {
				t.Fatal(err)
			}
			t.Errorf("%s does not parse:\n%s", name, out.String())
		}
	}
}

// TestVimHasTheWords: every keyword and predeclared name of the grammar is in the syntax file of Vim, which has the same groups.
// covers: VR-2469
func TestVimHasTheWords(t *testing.T) {
	g, _ := readGrammar(t)
	data, err := os.ReadFile("vim/syntax/varemara.vim")
	if err != nil {
		t.Fatal(err)
	}
	words := map[string]bool{}
	for _, f := range strings.Fields(string(data)) {
		words[f] = true
	}
	list := regexp.MustCompile(`^\\b\(([a-zA-Z0-9|]+)\)`)
	for _, part := range []string{"keywords", "predeclared"} {
		for _, r := range g.Repository[part].Patterns {
			m := list.FindStringSubmatch(r.Match)
			if m == nil {
				t.Fatalf("%s: %q is no list of words", part, r.Match)
			}
			for _, w := range strings.Split(m[1], "|") {
				if !words[w] {
					t.Errorf("the syntax file of Vim has no %q (%s)", w, part)
				}
			}
		}
	}
	ft, err := os.ReadFile("vim/ftdetect/varemara.vim")
	if err != nil || !strings.Contains(string(ft), "*.vare") || !strings.Contains(string(ft), "filetype=varemara") {
		t.Errorf("vim/ftdetect/varemara.vim does not give *.vare the type varemara: %v", err)
	}
}

// TestReadme: the configuration of each editor in README.md starts the command varemara lsp: its block of code has "varemara" and then "lsp", each as a word of its own in quotes.
// covers: VR-2469
func TestReadme(t *testing.T) {
	data, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	command := regexp.MustCompile(`(?s)"varemara".*?"lsp"`)
	block := regexp.MustCompile("(?s)```[a-z]*\n(.*?)```")
	for _, editor := range []string{"Neovim", "Helix", "Emacs"} {
		_, section, found := strings.Cut(string(data), "\n## "+editor+"\n")
		if !found {
			t.Errorf("README.md has no section %s", editor)
			continue
		}
		section, _, _ = strings.Cut(section, "\n## ")
		code := block.FindStringSubmatch(section)
		if code == nil || !command.MatchString(code[1]) {
			t.Errorf("the block of %s does not start varemara lsp", editor)
		}
		if !strings.Contains(section, ".vare") {
			t.Errorf("the section %s does not say which files are of the language", editor)
		}
	}
}

// Markers between the directive and its declaration would make it invalid.
func TestEmbedHighlight(t *testing.T) {
	g, top := readGrammar(t)
	scopes := tokenize(g.ScopeName, top, []string{"//vare:embed icons/logo.png", "var icon string"})
	for i := 2; i < len("//vare:embed"); i++ {
		if !slices.Contains(scopes[0][i], "keyword.other.directive.varemara") {
			t.Errorf("directive column %d has scopes %v", i+1, scopes[0][i])
		}
	}
}
