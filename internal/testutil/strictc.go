package testutil

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"
)

// What the tests of strict C read (SPEC §22.11, M28): the table of the rules,
// the list of the exceptions, and the C that -keep left.

// StrictVariants returns the three ways in which every test program is also
// built with -strict-c (SPEC §22.11): with gcc and with clang, and with gcc and
// the sanitizers. A C compiler that is not here is left out, with a note in the
// log of the test (CCs); gcc-strict-sanitize falls to clang when only clang is
// there, as on a Mac.
func StrictVariants(t testing.TB) []Variant {
	t.Helper()
	var list []Variant
	installed := CCs(t)
	for _, cc := range installed {
		list = append(list, Variant{Name: cc + "-strict", Flags: []string{"-backend", "c", "-cc", cc, "-strict-c"}, Strict: true})
	}
	if len(installed) > 0 {
		cc := installed[0]
		list = append(list, Variant{Name: cc + "-strict-sanitize", Flags: []string{"-backend", "c", "-cc", cc, "-strict-c", "-sanitize"}, Strict: true})
	}
	return list
}

// StrictRules returns the names of the rules of strict C, SC-1 to SC-12, in
// their order.
func StrictRules() []string {
	rules := make([]string, strictRuleCount)
	for i := range rules {
		rules[i] = "SC-" + strconv.Itoa(i+1)
	}
	return rules
}

// strictRuleCount is the number of the rules of SPEC §22.11.
const strictRuleCount = 12

// The kinds of a check in RULES.tsv: what does it.
const (
	CheckTest      = "test"      // a subtest of TestStrictC, which reads the C
	CheckCompiler  = "compiler"  // the flags of the C compilers
	CheckSanitizer = "sanitizer" // a sanitizer, over the test programs
	CheckTidy      = "tidy"      // a check of clang-tidy; "-name" is one taken out, with its reason
)

// The states of a check in RULES.tsv.
const (
	StateOpen = "open" // until the step that settles it
	StateKept = "kept"
)

// A RuleRow is one line of RULES.tsv: one check of a rule.
type RuleRow struct {
	Rule   string // "SC-3"
	Kind   string // CheckTest, CheckCompiler, CheckSanitizer or CheckTidy
	Check  string // the subtest, the flags, the sanitizer or the check of clang-tidy
	State  string // StateOpen or StateKept
	Reason string // where one is asked for: a check of clang-tidy taken out
	Line   int    // the line of the file
}

// Rules is RULES.tsv: every check of every rule, in the order of the file.
type Rules struct {
	Rows []RuleRow
}

// rulesHeader is the first line of RULES.tsv.
const rulesHeader = "rule\tkind\tcheck\tstate\treason"

// ReadRules reads RULES.tsv at path (ParseRules). It fails with
// RulesReadFailed when the file cannot be read, and with the tags of
// ParseRules.
func ReadRules(path string) (*Rules, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, errors.NewErr(TagRulesReadFailed, err).SetMetadata("file", path)
	}
	return ParseRules(path, data)
}

// ParseRules reads the table of the rules of strict C: a header, then a row
// for each check with five columns separated by tabs (the rule, the kind, the
// check, the state and a reason). Every rule of StrictRules has a row. It
// fails with BadRulesHeader, BadRuleRow (not five columns, or no check),
// UnknownRule, UnknownCheckKind, UnknownCheckState, MissingReason (a check of
// clang-tidy that is taken out, without its reason), DuplicateCheck and
// RuleWithoutCheck.
func ParseRules(name string, data []byte) (*Rules, error) {
	lines := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	if lines[0] != rulesHeader {
		return nil, errors.New(TagBadRulesHeader, "the first line names the five columns", "file", name, "line", 1, "want", rulesHeader)
	}
	known := StrictRules()
	rules := &Rules{}
	seen := map[[3]string]bool{}
	for i, line := range lines[1:] {
		n := i + 2
		cols := strings.Split(line, "\t")
		if len(cols) != 5 || cols[2] == "" {
			return nil, errors.New(TagBadRuleRow, "a row has five columns separated by tabs, and names its check", "file", name, "line", n, "columns", len(cols))
		}
		row := RuleRow{Rule: cols[0], Kind: cols[1], Check: cols[2], State: cols[3], Reason: cols[4], Line: n}
		switch {
		case !slices.Contains(known, row.Rule):
			return nil, errors.New(TagUnknownRule, "the rules are SC-1 to SC-12", "file", name, "line", n, "rule", row.Rule)
		case !slices.Contains([]string{CheckTest, CheckCompiler, CheckSanitizer, CheckTidy}, row.Kind):
			return nil, errors.New(TagUnknownCheckKind, "a check is a test, the compilers, a sanitizer or clang-tidy", "file", name, "line", n, "kind", row.Kind)
		case row.State != StateOpen && row.State != StateKept:
			return nil, errors.New(TagUnknownCheckState, "a check is open or kept", "file", name, "line", n, "state", row.State)
		case row.Kind == CheckTidy && strings.HasPrefix(row.Check, "-") && row.Reason == "":
			return nil, errors.New(TagMissingReason, "a check of clang-tidy that is taken out has its reason", "file", name, "line", n, "check", row.Check)
		}
		key := [3]string{row.Rule, row.Kind, row.Check}
		if seen[key] {
			return nil, errors.New(TagDuplicateCheck, "a check stands once for a rule", "file", name, "line", n, "rule", row.Rule, "check", row.Check)
		}
		seen[key] = true
		rules.Rows = append(rules.Rows, row)
	}
	for _, rule := range known {
		if len(rules.Of(rule)) == 0 {
			return nil, errors.New(TagRuleWithoutCheck, "every rule has a row", "file", name, "rule", rule)
		}
	}
	return rules, nil
}

// Of returns the rows of a rule, in the order of the file.
func (r *Rules) Of(rule string) []RuleRow {
	var rows []RuleRow
	for _, row := range r.Rows {
		if row.Rule == rule {
			rows = append(rows, row)
		}
	}
	return rows
}

// Open reports whether a check of the rule is still open.
func (r *Rules) Open(rule string) bool {
	for _, row := range r.Of(rule) {
		if row.State == StateOpen {
			return true
		}
	}
	return false
}

// Kind is the kind of the first row of the rule, under which the rule counts
// in the lines of SPEC §22.11; "" for a rule without a row.
func (r *Rules) Kind(rule string) string {
	if rows := r.Of(rule); len(rows) > 0 {
		return rows[0].Kind
	}
	return ""
}

// Tidy returns the checks that clang-tidy runs, as its flag --checks takes them:
// none of its own choice, then those of the rows of kind CheckTidy, first the
// ones to run and behind them the ones that are taken out.
func (r *Rules) Tidy() string {
	checks, out := []string{"-*"}, []string(nil)
	for _, row := range r.Rows {
		switch {
		case row.Kind != CheckTidy:
		case strings.HasPrefix(row.Check, "-"):
			out = append(out, row.Check)
		default:
			checks = append(checks, row.Check)
		}
	}
	return strings.Join(append(checks, out...), ",")
}

// An Exception is a place where the C of -strict-c does not keep a rule: a
// heading "### E-<number>: <rule>, <where>" of EXCEPTIONS.md, with the reason
// below it.
type Exception struct {
	Number int    // 1 for E-1
	Rule   string // "SC-6"
	Where  string // the function of the backend that writes it, or the flag
	Reason string // the text below the heading
}

// Exceptions is EXCEPTIONS.md.
type Exceptions struct {
	// Library is the list of the functions of the C library that a hosted
	// program may call (SC-11), from the part "## The functions of the C
	// library": a line "- `name`" for each.
	Library []string

	// List is every exception, in the order of the file.
	List []Exception
}

// The headings of EXCEPTIONS.md that ParseExceptions reads.
const (
	libraryHeading   = "## The functions of the C library"
	exceptionHeading = "### E-"
)

// ReadExceptions reads EXCEPTIONS.md at path (ParseExceptions). It fails with
// ExceptionsReadFailed when the file cannot be read, and with the tags of
// ParseExceptions.
func ReadExceptions(path string) (*Exceptions, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, errors.NewErr(TagExceptionsReadFailed, err).SetMetadata("file", path)
	}
	return ParseExceptions(path, data)
}

// ParseExceptions reads the list of the exceptions of strict C: the functions
// of the C library under libraryHeading, and a heading "### E-<number>:
// <rule>, <where>" for each exception, numbered from 1 in the order of the
// file, with its reason in the lines below it. It fails with BadException (a
// heading of another form, or an exception without a reason), UnknownRule,
// ExceptionNumber (a number out of its order) and BadLibraryLine (a line of
// the list that is no "- `name`").
func ParseExceptions(name string, data []byte) (*Exceptions, error) {
	known := StrictRules()
	list := &Exceptions{}
	var lines []int // the line of the heading of each exception
	inLibrary, inException := false, false
	for i, line := range strings.Split(string(data), "\n") {
		n := i + 1
		switch {
		case strings.HasPrefix(line, exceptionHeading):
			inLibrary, inException = false, true
			number, rest, ok := strings.Cut(strings.TrimPrefix(line, exceptionHeading), ": ")
			rule, where, ok2 := strings.Cut(rest, ", ")
			num, err := strconv.Atoi(number)
			if !ok || !ok2 || err != nil || where == "" {
				return nil, errors.New(TagBadException, "the heading of an exception is \"### E-<number>: <rule>, <where>\"", "file", name, "line", n)
			}
			if !slices.Contains(known, rule) {
				return nil, errors.New(TagUnknownRule, "the rules are SC-1 to SC-12", "file", name, "line", n, "rule", rule)
			}
			if num != len(list.List)+1 {
				return nil, errors.New(TagExceptionNumber, "the exceptions are numbered from 1 in the order of the file", "file", name, "line", n, "number", num, "want", len(list.List)+1)
			}
			list.List = append(list.List, Exception{Number: num, Rule: rule, Where: where})
			lines = append(lines, n)
		case strings.HasPrefix(line, "#"):
			inLibrary, inException = line == libraryHeading, false
		case inException:
			list.List[len(list.List)-1].Reason += line + "\n"
		case inLibrary && strings.HasPrefix(line, "- "):
			fn, ok := strings.CutPrefix(line, "- `")
			fn, ok2 := strings.CutSuffix(fn, "`")
			if !ok || !ok2 || fn == "" || strings.ContainsAny(fn, "` ") {
				return nil, errors.New(TagBadLibraryLine, "a function of the C library is a line \"- `name`\"", "file", name, "line", n)
			}
			list.Library = append(list.Library, fn)
		}
	}
	for i := range list.List {
		e := &list.List[i]
		e.Reason = strings.TrimSpace(e.Reason)
		if e.Reason == "" {
			return nil, errors.New(TagBadException, "an exception has its reason below its heading", "file", name, "line", lines[i], "exception", e.Number)
		}
	}
	return list, nil
}

// Excused returns the lines of a file of C with the comment "/* E-<number> */"
// of an exception from the rule, and the numbers of all exceptions that the
// file names, those of other rules included. A number that the list does not
// have is in neither.
func (e *Exceptions) Excused(tokens []CToken, rule string) (lines, numbers map[int]bool) {
	lines, numbers = map[int]bool{}, map[int]bool{}
	for _, t := range tokens {
		if t.Kind != CComment || !strings.HasPrefix(t.Text, "/* E-") {
			continue
		}
		n, err := strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(t.Text, "/* E-"), " */"))
		if err != nil || n < 1 || n > len(e.List) {
			continue
		}
		numbers[n] = true
		if e.List[n-1].Rule == rule {
			lines[t.Line] = true
		}
	}
	return lines, numbers
}

// The kinds of a token of C.
const (
	CIdent     = "ident"     // a name or a keyword
	CNumber    = "number"    // a preprocessing number
	CString    = "string"    // a string literal, with its prefix
	CChar      = "char"      // a character constant, with its prefix
	CPunct     = "punct"     // a punctuator
	CComment   = "comment"   // a comment, both kinds
	CDirective = "directive" // a line of the preprocessor, with its continuations, up to a comment behind it
)

// A CToken is a token of a C file as ReadC reads it.
type CToken struct {
	Kind string // CIdent, CNumber, ...
	Text string // as the file has it
	Line int    // the line of the file where it starts, from 1
	Col  int    // its column, in bytes from 1
}

// A CFile is a file of C with its tokens.
type CFile struct {
	project *strictIndex
	Name    string // the name of the file in its directory: "program.c"
	Tokens  []CToken
}

// ReadC returns the files of C (".c" and ".h") that -keep left in dir, in the
// order of their names, as tokens. It fails with CReadFailed when the
// directory or a file cannot be read, with NoCFile when there is no file of C
// in it, and with the tags of TokenizeC.
func ReadC(dir string) ([]CFile, error) {
	if list, err := os.ReadFile(filepath.Join(dir, "support/strict.list")); err == nil {
		return readStrictUnits(dir, string(list), nil)
	} else if !os.IsNotExist(err) {
		return nil, errors.NewErr(TagCReadFailed, err).SetMetadata("dir", dir)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, errors.NewErr(TagCReadFailed, err).SetMetadata("dir", dir)
	}
	var files []CFile
	for _, e := range entries {
		ext := filepath.Ext(e.Name())
		if e.IsDir() || ext != ".c" && ext != ".h" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, errors.NewErr(TagCReadFailed, err).SetMetadata("dir", dir, "file", e.Name())
		}
		tokens, err := TokenizeC(e.Name(), data)
		if err != nil {
			return nil, err
		}
		files = append(files, CFile{Name: e.Name(), Tokens: tokens})
	}
	if len(files) == 0 {
		return nil, errors.New(TagNoCFile, "the directory has no file of C: was it given to -keep?", "dir", dir)
	}
	return files, nil
}

// cPunctuators are the punctuators of C11 (6.4.6), the longer before the
// shorter that they start with.
var cPunctuators = []string{
	"%:%:", "...", "<<=", ">>=",
	"->", "++", "--", "<<", ">>", "<=", ">=", "==", "!=", "&&", "||", "*=", "/=", "%=", "+=", "-=", "&=", "^=", "|=", "##", "<:", ":>", "<%", "%>", "%:",
	"[", "]", "(", ")", "{", "}", ".", "&", "*", "+", "-", "~", "!", "/", "%", "<", ">", "^", "|", "?", ":", ";", "=", ",", "#",
}

// TokenizeC splits C source into its tokens (C11, 6.4): names, numbers,
// strings and characters with their prefixes, punctuators, comments, and the
// lines of the preprocessor whole. It fails with UnterminatedC (a comment, a
// string or a character that the file ends in, or a string that a line ends
// in) and with UnknownCCharacter.
func TokenizeC(name string, src []byte) ([]CToken, error) {
	var tokens []CToken
	text := string(src) // the tokens are parts of it: a program has some millions
	line, lineStart := 1, 0
	atLineStart := true // only blanks since the start of the line
	i := 0
	newlines := func(from, to int) {
		for j := from; j < to; j++ {
			if src[j] == '\n' {
				line++
				lineStart = j + 1
			}
		}
	}
	for i < len(src) {
		c := src[i]
		switch c {
		case '\n':
			line++
			i++
			lineStart = i
			atLineStart = true
			continue
		case ' ', '\t', '\r', '\f', '\v':
			i++
			continue
		}
		start, startLine, col := i, line, i-lineStart+1
		kind := ""
		switch {
		case c == '#' && atLineStart:
			kind = CDirective
			quoted := false // the name of a file may have the start of a comment in it
			for i < len(src) && src[i] != '\n' && (quoted || !bytes.HasPrefix(src[i:], []byte("/*"))) {
				if src[i] == '"' {
					quoted = !quoted
				}
				if src[i] == '\\' && i+1 < len(src) && src[i+1] == '\n' {
					i += 2
					continue
				}
				i++
			}
		case bytes.HasPrefix(src[i:], []byte("//")):
			kind = CComment
			for i < len(src) && src[i] != '\n' {
				i++
			}
		case bytes.HasPrefix(src[i:], []byte("/*")):
			kind = CComment
			end := bytes.Index(src[i+2:], []byte("*/"))
			if end < 0 {
				return nil, errors.New(TagUnterminatedC, "a comment that the file ends in", "file", name, "line", line, "col", col)
			}
			i += 2 + end + 2
		case isCIdentStart(c):
			for i < len(src) && isCIdent(src[i]) {
				i++
			}
			kind = CIdent
			prefix := string(src[start:i])
			if i < len(src) && (src[i] == '"' || src[i] == '\'') && (prefix == "L" || prefix == "u" || prefix == "U" || prefix == "u8") {
				end, ok := cQuoted(src, i)
				if !ok {
					return nil, errors.New(TagUnterminatedC, "a string or a character that its line ends in", "file", name, "line", line, "col", col)
				}
				kind = CString
				if src[i] == '\'' {
					kind = CChar
				}
				i = end
			}
		case c >= '0' && c <= '9' || c == '.' && i+1 < len(src) && src[i+1] >= '0' && src[i+1] <= '9':
			kind = CNumber
			i++
			for i < len(src) {
				d := src[i]
				if (d == '+' || d == '-') && strings.ContainsRune("eEpP", rune(src[i-1])) || isCIdent(d) || d == '.' {
					i++
					continue
				}
				break
			}
		case c == '"' || c == '\'':
			end, ok := cQuoted(src, i)
			if !ok {
				return nil, errors.New(TagUnterminatedC, "a string or a character that its line ends in", "file", name, "line", line, "col", col)
			}
			kind = CString
			if c == '\'' {
				kind = CChar
			}
			i = end
		default:
			for _, p := range cPunctuators {
				if bytes.HasPrefix(src[i:], []byte(p)) {
					kind = CPunct
					i += len(p)
					break
				}
			}
			if kind == "" {
				return nil, errors.New(TagUnknownCCharacter, "a character that is no part of a token of C", "file", name, "line", line, "col", col, "char", string(rune(c)))
			}
		}
		whole := text[start:i]
		if kind == CDirective {
			whole = strings.TrimRight(whole, " \t")
		}
		tokens = append(tokens, CToken{Kind: kind, Text: whole, Line: startLine, Col: col})
		newlines(start, i)
		atLineStart = false
	}
	return tokens, nil
}

// cQuoted returns the end of the string or the character that starts with the
// quote at i, after its closing quote, and false when its line or the file
// ends first.
func cQuoted(src []byte, i int) (int, bool) {
	quote := src[i]
	for j := i + 1; j < len(src); j++ {
		switch src[j] {
		case '\\':
			j++
		case '\n':
			return 0, false
		case quote:
			return j + 1, true
		}
	}
	return 0, false
}

// isCIdentStart reports whether c starts a name of C. A byte from 0x80 on is
// part of a character of UTF-8, which a name of C11 may have (6.4.2.1: the
// characters that the implementation allows; gcc and clang take UTF-8) and
// which the C of a Varemara name such as δ has.
func isCIdentStart(c byte) bool {
	return c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= 0x80
}

// isCIdent reports whether c is part of a name of C.
func isCIdent(c byte) bool {
	return isCIdentStart(c) || c >= '0' && c <= '9'
}

// The tags of the readers of strict C.
const (
	// TagRulesReadFailed is the error of ReadRules for a file that cannot be read.
	TagRulesReadFailed = "RulesReadFailed"
	// TagBadRulesHeader is the error of ParseRules for a first line that does not name the columns.
	TagBadRulesHeader = "BadRulesHeader"
	// TagBadRuleRow is the error of ParseRules for a row without five columns or without a check.
	TagBadRuleRow = "BadRuleRow"
	// TagUnknownRule is the error of ParseRules and ParseExceptions for a rule that is not SC-1 to SC-12.
	TagUnknownRule = "UnknownRule"
	// TagUnknownCheckKind is the error of ParseRules for a kind of check that is not known.
	TagUnknownCheckKind = "UnknownCheckKind"
	// TagUnknownCheckState is the error of ParseRules for a state that is neither open nor kept.
	TagUnknownCheckState = "UnknownCheckState"
	// TagMissingReason is the error of ParseRules for a check of clang-tidy taken out without its reason.
	TagMissingReason = "MissingReason"
	// TagDuplicateCheck is the error of ParseRules for a check that stands twice for a rule.
	TagDuplicateCheck = "DuplicateCheck"
	// TagRuleWithoutCheck is the error of ParseRules for a rule without a row.
	TagRuleWithoutCheck = "RuleWithoutCheck"
	// TagExceptionsReadFailed is the error of ReadExceptions for a file that cannot be read.
	TagExceptionsReadFailed = "ExceptionsReadFailed"
	// TagBadException is the error of ParseExceptions for a heading of another form or an exception without a reason.
	TagBadException = "BadException"
	// TagExceptionNumber is the error of ParseExceptions for a number out of its order.
	TagExceptionNumber = "ExceptionNumber"
	// TagBadLibraryLine is the error of ParseExceptions for a line of the list of the C library of another form.
	TagBadLibraryLine = "BadLibraryLine"
	// TagCReadFailed is the error of ReadC for a directory or a file that cannot be read.
	TagCReadFailed = "CReadFailed"
	// TagNoCFile is the error of ReadC for a directory without a file of C.
	TagNoCFile = "NoCFile"
	// TagUnterminatedC is the error of TokenizeC for a comment, a string or a character that does not end.
	TagUnterminatedC = "UnterminatedC"
	// TagUnknownCCharacter is the error of TokenizeC for a character that no token of C has.
	TagUnknownCCharacter = "UnknownCCharacter"
)
