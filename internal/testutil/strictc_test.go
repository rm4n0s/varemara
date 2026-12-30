package testutil

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"
)

// strictDocs is the directory of RULES.tsv and EXCEPTIONS.md.
const strictDocs = "../../docs/qualification/strict-c"

// TestRulesFile: RULES.tsv of the repository is read, every rule has a row,
// and the rules count under the kinds of SPEC §22.11: 9 by a test, 3 by the C
// compilers (SC-1, SC-2 and SC-9).
// covers: VR-1923 VR-2086
func TestRulesFile(t *testing.T) {
	rules, err := ReadRules(filepath.Join(strictDocs, "RULES.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	var test, compilers []string
	for _, rule := range StrictRules() {
		switch rules.Kind(rule) {
		case CheckTest:
			test = append(test, rule)
		case CheckCompiler, CheckSanitizer:
			compilers = append(compilers, rule)
		}
	}
	if len(test) != 9 || !slices.Equal(compilers, []string{"SC-1", "SC-2", "SC-9"}) {
		t.Errorf("by a test %v, by the compilers %v", test, compilers)
	}
	if _, err := ReadExceptions(filepath.Join(strictDocs, "EXCEPTIONS.md")); err != nil {
		t.Fatal(err)
	}
}

// rulesText is a table of the rules with a row for each of the twelve, and
// the rows given after them.
func rulesText(rows ...string) string {
	var b strings.Builder
	b.WriteString(rulesHeader + "\n")
	for _, rule := range StrictRules() {
		b.WriteString(rule + "\ttest\tTestStrictC/" + rule + "\topen\t\n")
	}
	for _, row := range rows {
		b.WriteString(row + "\n")
	}
	return b.String()
}

// TestParseRules: a table that is read, the questions to it, and each way in
// which a table is wrong, with its route.
func TestParseRules(t *testing.T) {
	rules, err := ParseRules("RULES.tsv", []byte(rulesText("SC-3\tcompiler\t-Wall\tkept\t", "SC-3\ttidy\t-bugprone-macro-parentheses\tkept\tno macro makes code (SC-8)")))
	if err != nil {
		t.Fatal(err)
	}
	if rows := rules.Of("SC-3"); len(rows) != 3 || rows[2].Reason == "" || rows[1].Line != 14 {
		t.Errorf("the rows of SC-3: %+v", rows)
	}
	if !rules.Open("SC-3") || rules.Kind("SC-3") != CheckTest || rules.Kind("SC-13") != "" {
		t.Errorf("SC-3: open %v, kind %q", rules.Open("SC-3"), rules.Kind("SC-3"))
	}
	if got := rules.Tidy(); got != "-*,-bugprone-macro-parentheses" {
		t.Errorf("the checks of clang-tidy: %s", got)
	}
	tidy, err := ParseRules("RULES.tsv", []byte(rulesText("SC-1\ttidy\t-bugprone-b\tkept\tnot so", "SC-1\ttidy\tbugprone-*\tkept\t")))
	if err != nil || tidy.Tidy() != "-*,bugprone-*,-bugprone-b" {
		t.Errorf("the checks of clang-tidy, one taken out before all are there: %s, %v", tidy.Tidy(), err)
	}
	kept, err := ParseRules("RULES.tsv", []byte(strings.ReplaceAll(rulesText(), "\topen\t", "\tkept\t")))
	if err != nil || kept.Open("SC-1") {
		t.Errorf("a table of kept rules: %v", err)
	}

	tests := []struct {
		name  string
		text  string
		route string
	}{
		{"no header", "rule\tkind\n", "ParseRules.BadRulesHeader"},
		{"four columns", rulesText("SC-1\ttest\tTestStrictC/x\topen"), "ParseRules.BadRuleRow"},
		{"no check", rulesText("SC-1\ttest\t\topen\t"), "ParseRules.BadRuleRow"},
		{"a thirteenth rule", rulesText("SC-13\ttest\tTestStrictC/SC-13\topen\t"), "ParseRules.UnknownRule"},
		{"a kind that is not known", rulesText("SC-1\treview\tby eye\topen\t"), "ParseRules.UnknownCheckKind"},
		{"a state that is not known", rulesText("SC-1\tcompiler\t-Wall\tdone\t"), "ParseRules.UnknownCheckState"},
		{"a check taken out without a reason", rulesText("SC-8\ttidy\t-bugprone-macro-parentheses\tkept\t"), "ParseRules.MissingReason"},
		{"a check twice", rulesText("SC-1\ttest\tTestStrictC/SC-1\tkept\t"), "ParseRules.DuplicateCheck"},
		{"a rule without a row", rulesHeader + "\nSC-1\ttest\tTestStrictC/SC-1\topen\t\n", "ParseRules.RuleWithoutCheck"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseRules("RULES.tsv", []byte(tt.text))
			checkRoute(t, err, tt.route)
		})
	}
	_, err = ReadRules(filepath.Join(t.TempDir(), "none.tsv"))
	checkRoute(t, err, "ReadRules.RulesReadFailed")
	bad := filepath.Join(t.TempDir(), "RULES.tsv")
	if err := os.WriteFile(bad, []byte("rules\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err = ReadRules(bad)
	checkRoute(t, err, "ReadRules->ParseRules.BadRulesHeader")
}

// checkRoute fails the test when err is not an *errors.Error with the route.
func checkRoute(t *testing.T, err error, route string) {
	t.Helper()
	appErr, ok := errors.FromError(err)
	if !ok {
		t.Fatalf("expected *errors.Error, got %T (%v)", err, err)
	}
	if !appErr.HasRoute(route) {
		t.Errorf("unexpected failure path: %s, want %s", appErr.Route(), route)
	}
}

// TestParseExceptions: the list of the C library and two exceptions, and
// each way in which the file is wrong, with its route.
func TestParseExceptions(t *testing.T) {
	text := "# Exceptions\n\nIntro.\n\n## The functions of the C library\n\nThe list:\n\n- `malloc`\n- `write`\n\n## The exceptions\n\n" +
		"### E-1: SC-6, cgen.ifaceData\n\nThe word of an interface holds values of many types.\n\n" +
		"### E-2: SC-1, -fno-strict-aliasing\n\nThe runtime reads memory as bytes\nand as values.\n"
	list, err := ParseExceptions("EXCEPTIONS.md", []byte(text))
	if err != nil {
		t.Fatal(err)
	}
	want := []Exception{
		{1, "SC-6", "cgen.ifaceData", "The word of an interface holds values of many types."},
		{2, "SC-1", "-fno-strict-aliasing", "The runtime reads memory as bytes\nand as values."},
	}
	if !slices.Equal(list.Library, []string{"malloc", "write"}) || !slices.Equal(list.List, want) {
		t.Errorf("library %v, exceptions %+v", list.Library, list.List)
	}

	tests := []struct {
		name  string
		text  string
		route string
	}{
		{"a heading without a rule", "### E-1 SC-6\n\nreason\n", "ParseExceptions.BadException"},
		{"a heading without where", "### E-1: SC-6\n\nreason\n", "ParseExceptions.BadException"},
		{"no number", "### E-x: SC-6, f\n\nreason\n", "ParseExceptions.BadException"},
		{"no reason", "### E-1: SC-6, f\n\n### E-2: SC-6, g\n\nreason\n", "ParseExceptions.BadException"},
		{"no reason at the end", "### E-1: SC-6, f\n\n", "ParseExceptions.BadException"},
		{"a rule that is not known", "### E-1: SC-20, f\n\nreason\n", "ParseExceptions.UnknownRule"},
		{"a number out of order", "### E-1: SC-6, f\n\nreason\n\n### E-3: SC-6, g\n\nreason\n", "ParseExceptions.ExceptionNumber"},
		{"a line of the library of another form", "## The functions of the C library\n\n- malloc\n", "ParseExceptions.BadLibraryLine"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseExceptions("EXCEPTIONS.md", []byte(tt.text))
			checkRoute(t, err, tt.route)
		})
	}
	_, err = ReadExceptions(filepath.Join(t.TempDir(), "none.md"))
	checkRoute(t, err, "ReadExceptions.ExceptionsReadFailed")
}

// TestTokenizeC: small pieces of C, as the tests of the rules read them: a
// directive with its continuation, both comments, a string and a character
// with their prefixes and escapes, numbers, the longest punctuator, and the
// lines and columns.
func TestTokenizeC(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want []CToken
	}{
		{"a directive with a continuation", "#define A \\\n  1\nx", []CToken{
			{CDirective, "#define A \\\n  1", 1, 1}, {CIdent, "x", 3, 1}}},
		{"a comment behind a directive", "#include <a.h> /* E-1 */\n#line 3 \"b/*c\"\n", []CToken{
			{CDirective, "#include <a.h>", 1, 1}, {CComment, "/* E-1 */", 1, 16}, {CDirective, "#line 3 \"b/*c\"", 2, 1}}},
		{"a directive after blanks", "  # line 4 \"a.vare\"\n", []CToken{{CDirective, "# line 4 \"a.vare\"", 1, 3}}},
		{"a # that is no directive", "a # b", []CToken{{CIdent, "a", 1, 1}, {CPunct, "#", 1, 3}, {CIdent, "b", 1, 5}}},
		{"comments", "x = 1; /* E-3 */ // end\n/* two\nlines */ y", []CToken{
			{CIdent, "x", 1, 1}, {CPunct, "=", 1, 3}, {CNumber, "1", 1, 5}, {CPunct, ";", 1, 6},
			{CComment, "/* E-3 */", 1, 8}, {CComment, "// end", 1, 18}, {CComment, "/* two\nlines */", 2, 1}, {CIdent, "y", 3, 10}}},
		{"strings and characters", `s = u8"a\"b"; c = L'\''; d = "x";`, []CToken{
			{CIdent, "s", 1, 1}, {CPunct, "=", 1, 3}, {CString, `u8"a\"b"`, 1, 5}, {CPunct, ";", 1, 13},
			{CIdent, "c", 1, 15}, {CPunct, "=", 1, 17}, {CChar, `L'\''`, 1, 19}, {CPunct, ";", 1, 24},
			{CIdent, "d", 1, 26}, {CPunct, "=", 1, 28}, {CString, `"x"`, 1, 30}, {CPunct, ";", 1, 33}}},
		{"numbers", "0x1Fu 1.5e-3f .5 077 1e+10 0xE-1", []CToken{
			{CNumber, "0x1Fu", 1, 1}, {CNumber, "1.5e-3f", 1, 7}, {CNumber, ".5", 1, 15}, {CNumber, "077", 1, 18},
			{CNumber, "1e+10", 1, 22}, {CNumber, "0xE-1", 1, 28}}},
		{"punctuators", "a<<=b->c...d&&e", []CToken{
			{CIdent, "a", 1, 1}, {CPunct, "<<=", 1, 2}, {CIdent, "b", 1, 5}, {CPunct, "->", 1, 6}, {CIdent, "c", 1, 8},
			{CPunct, "...", 1, 9}, {CIdent, "d", 1, 12}, {CPunct, "&&", 1, 13}, {CIdent, "e", 1, 15}}},
		{"a prefix that is a name", "u + L", []CToken{{CIdent, "u", 1, 1}, {CPunct, "+", 1, 3}, {CIdent, "L", 1, 5}}},
		{"a name in UTF-8", "int64_t δ1 = 0;", []CToken{{CIdent, "int64_t", 1, 1}, {CIdent, "δ1", 1, 9}, {CPunct, "=", 1, 13}, {CNumber, "0", 1, 15}, {CPunct, ";", 1, 16}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := TokenizeC("a.c", []byte(tt.src))
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("got  %+v\nwant %+v", got, tt.want)
			}
		})
	}

	errs := []struct {
		name  string
		src   string
		route string
	}{
		{"a comment that does not end", "x /* y", "TokenizeC.UnterminatedC"},
		{"a string that its line ends in", "\"abc\nd\"", "TokenizeC.UnterminatedC"},
		{"a character that the file ends in", "'a", "TokenizeC.UnterminatedC"},
		{"a prefixed string that does not end", "u8\"abc", "TokenizeC.UnterminatedC"},
		{"a character of no token", "a @ b", "TokenizeC.UnknownCCharacter"},
	}
	for _, tt := range errs {
		t.Run(tt.name, func(t *testing.T) {
			_, err := TokenizeC("a.c", []byte(tt.src))
			checkRoute(t, err, tt.route)
		})
	}
}

// TestReadC: the files of C of a directory in the order of their names, the
// other files left out, and the errors with their routes.
func TestReadC(t *testing.T) {
	dir := t.TempDir()
	for name, text := range map[string]string{"program.c": "int x;\n", "threads.c": "void f(void);\n", "symbols.tsv": "a\tb\n", "a.h": "#pragma once\n"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	files, err := ReadC(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, f := range files {
		names = append(names, f.Name)
	}
	if !slices.Equal(names, []string{"a.h", "program.c", "threads.c"}) || len(files[1].Tokens) != 3 {
		t.Errorf("files %v, tokens of program.c %+v", names, files[1].Tokens)
	}

	_, err = ReadC(filepath.Join(dir, "none"))
	checkRoute(t, err, "ReadC.CReadFailed")
	_, err = ReadC(t.TempDir())
	checkRoute(t, err, "ReadC.NoCFile")
	bad := t.TempDir()
	if err := os.WriteFile(filepath.Join(bad, "program.c"), []byte("int $x;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err = ReadC(bad)
	checkRoute(t, err, "ReadC->TokenizeC.UnknownCCharacter")
}

// TestStrictVariants: the three variants, named and with their flags.
func TestStrictVariants(t *testing.T) {
	NeedCC(t, "gcc", "clang") // the other machines are TestCCs'
	var names []string
	for _, v := range StrictVariants(t) {
		names = append(names, v.Name)
		if !v.Strict || !slices.Contains(v.Flags, "-strict-c") || !v.For(t.TempDir()) {
			t.Errorf("%s: %+v", v.Name, v)
		}
	}
	if !slices.Equal(names, []string{"gcc-strict", "clang-strict", "gcc-strict-sanitize"}) {
		t.Errorf("the variants: %v", names)
	}
}

// TestWasmVariants: a module is built plain, with -strict-c and in the checked mode.
func TestWasmVariants(t *testing.T) {
	list := slices.Concat(WasmVariants(t), WasmStrictVariants(t), WasmCheckedVariants(t))
	if len(list) == 0 {
		t.Skip("clang, wasm-ld or something that runs a module is not installed")
	}
	var got []string
	for _, v := range list {
		if v.Target != "wasip1/wasm32" || v.Strict != slices.Contains(v.Flags, "-strict-c") || v.Checked != slices.Contains(v.Flags, "-checked") {
			t.Errorf("%s: %+v", v.Name, v)
		}
		got = append(got, v.Name)
	}
	if !slices.Equal(got, []string{"wasm", "wasm-strict", "wasm-checked"}) {
		t.Errorf("the variants: %v", got)
	}
}
