package lexer

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/token"
)

var update = flag.Bool("update", false, "rewrite the golden files")

const testdata = "../../testdata/lexer"

// tok is one token as the tests see it.
type tok struct {
	pos  source.Position
	kind token.Kind
	lit  string
}

// scan returns every token of src up to and including EOF, and the
// diagnostics as the lines that Print writes.
func scan(t testing.TB, name string, src []byte) ([]tok, []string) {
	t.Helper()
	set := source.NewSet()
	file := set.Add(&source.File{Name: name, Content: src})
	var diags source.Diagnostics
	l := New(file, &diags)
	var toks []tok
	last := source.NoPos
	for {
		pos, kind, lit := l.Next()
		if pos < last {
			t.Fatalf("position went backwards: %d after %d (%v %q)", pos, last, kind, lit)
		}
		last = pos
		toks = append(toks, tok{set.Position(pos), kind, lit})
		if kind == token.EOF {
			break
		}
		if len(toks) > 2*len(src)+10 {
			t.Fatalf("the lexer makes no progress after %d tokens", len(toks))
		}
	}
	var out strings.Builder
	if err := diags.Print(&out, set); err != nil {
		t.Fatal(err)
	}
	var lines []string
	if out.Len() > 0 {
		lines = strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
	}
	return toks, lines
}

// dump writes tokens and diagnostics in the format of the golden files:
// "line:col<tab>KIND<tab>text", the text quoted when there is one.
func dump(toks []tok, diags []string) string {
	var b strings.Builder
	for _, tk := range toks {
		fmt.Fprintf(&b, "%d:%d\t%s", tk.pos.Line, tk.pos.Col, kindName(tk.kind))
		if tk.lit != "" {
			fmt.Fprintf(&b, "\t%q", tk.lit)
		}
		b.WriteByte('\n')
	}
	for _, d := range diags {
		fmt.Fprintf(&b, "DIAGNOSTIC\t%s\n", d)
	}
	return b.String()
}

// kindName tells a keyword from an identifier with the same letters, and an
// operator from its text in a literal.
func kindName(k token.Kind) string {
	switch {
	case k.IsKeyword():
		return "keyword " + k.String()
	case k.IsOperator():
		return "op " + k.String()
	}
	return k.String()
}

func TestGolden(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(testdata, "*.vare"))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("no files in " + testdata)
	}
	for _, path := range files {
		name := filepath.Base(path)
		t.Run(name, func(t *testing.T) {
			src, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			got := dump(scan(t, name, src))
			golden := strings.TrimSuffix(path, ".vare") + ".tokens"
			if *update {
				if err := os.WriteFile(golden, []byte(got), 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			want, err := os.ReadFile(golden)
			if err != nil {
				t.Fatalf("%v (run the test with -update to write it)", err)
			}
			if got != string(want) {
				t.Errorf("tokens of %s differ from %s:\n%s", name, golden, got)
			}
		})
	}
}

// TestKinds checks, token by token, what the golden files only record.
func TestKinds(t *testing.T) {
	type want struct {
		kind token.Kind
		lit  string
	}
	semi := want{token.Semicolon, "\n"}
	eof := want{token.EOF, ""}
	tests := []struct {
		name string
		src  string
		want []want
	}{
		{"empty", "", []want{eof}},
		{"only white space", " \t\r\n\n", []want{eof}},
		{"identifier", "abc", []want{{token.Ident, "abc"}, semi, eof}},
		{"keywords are their text", "func cant", []want{{token.Func, "func"}, {token.Cant, "cant"}, semi, eof}},
		{"no arrow", "a<-b", []want{{token.Ident, "a"}, {token.Lss, ""}, {token.Sub, ""}, {token.Ident, "b"}, semi, eof}},
		{"route", "a->b", []want{{token.Ident, "a"}, {token.Route, ""}, {token.Ident, "b"}, semi, eof}},
		{"decrement before greater", "a-- > b", []want{{token.Ident, "a"}, {token.Dec, ""}, {token.Gtr, ""}, {token.Ident, "b"}, semi, eof}},
		{"decrement wins over route", "a-->b", []want{{token.Ident, "a"}, {token.Dec, ""}, {token.Gtr, ""}, {token.Ident, "b"}, semi, eof}},
		{"imaginary integer", "1i", []want{{token.Imag, "1i"}, semi, eof}},
		{"imaginary float", "2.5i", []want{{token.Imag, "2.5i"}, semi, eof}},
		{"imaginary hexadecimal float", "0x1p-2i", []want{{token.Imag, "0x1p-2i"}, semi, eof}},
		{"imaginary decimal exponent", "1e3i", []want{{token.Imag, "1e3i"}, semi, eof}},
		{"imaginary binary", "0b101i", []want{{token.Imag, "0b101i"}, semi, eof}},
		{"imaginary octal", "0o17i", []want{{token.Imag, "0o17i"}, semi, eof}},
		{"imaginary hexadecimal integer", "0x1Fi", []want{{token.Imag, "0x1Fi"}, semi, eof}},
		{"imaginary with a leading zero is decimal", "0123i", []want{{token.Imag, "0123i"}, semi, eof}},
		{"imaginary with a leading zero and an 8 is decimal", "089i", []want{{token.Imag, "089i"}, semi, eof}},
		{"imaginary zero", "0i", []want{{token.Imag, "0i"}, semi, eof}},
		{"imaginary from a period", ".5i", []want{{token.Imag, ".5i"}, semi, eof}},
		{"imaginary with separators", "1_000i", []want{{token.Imag, "1_000i"}, semi, eof}},
		{"imaginary ends a line", "2i\n.x", []want{{token.Imag, "2i"}, semi, {token.Period, ""}, {token.Ident, "x"}, semi, eof}},
		{"a second i is an identifier", "1ii", []want{{token.Imag, "1i"}, {token.Ident, "i"}, semi, eof}},
		{"digits after the i are a number", "1i2", []want{{token.Imag, "1i"}, {token.Int, "2"}, semi, eof}},
		{"an i that does not follow a number is an identifier", "i 1 i", []want{{token.Ident, "i"}, {token.Int, "1"}, {token.Ident, "i"}, semi, eof}},
		{"an imaginary literal in an expression", "z*2i+1.5", []want{{token.Ident, "z"}, {token.Mul, ""}, {token.Imag, "2i"}, {token.Add, ""}, {token.Float, "1.5"}, semi, eof}},
		{"ellipsis", "...", []want{{token.Ellipsis, ""}, eof}},
		{"two periods", "..", []want{{token.Period, ""}, {token.Period, ""}, eof}},
		{"float from a period", ".5", []want{{token.Float, ".5"}, semi, eof}},
		{"written semicolon", "a;", []want{{token.Ident, "a"}, {token.Semicolon, ";"}, eof}},
		{"and not", "a &^= b &^ c", []want{{token.Ident, "a"}, {token.AndNotAssign, ""}, {token.Ident, "b"}, {token.AndNot, ""}, {token.Ident, "c"}, semi, eof}},
		{"tilde", "~int", []want{{token.Tilde, ""}, {token.Ident, "int"}, semi, eof}},
		{"directive", "//vare:export f\nfunc", []want{{token.Directive, "//vare:export f"}, {token.Func, "func"}, eof}},
		{"directive after a token is a comment", "x //vare:export f\n", []want{{token.Ident, "x"}, semi, {token.Comment, "//vare:export f"}, eof}},
		{"indented directive", "\t //vare:packed\n", []want{{token.Directive, "//vare:packed"}, eof}},
		{"block comment is no directive", "/*vare:packed*/", []want{{token.Comment, "/*vare:packed*/"}, eof}},
		{"comment keeps the pending semicolon", "x /* c */\n", []want{{token.Ident, "x"}, semi, {token.Comment, "/* c */"}, eof}},
		{"comment between tokens", "x /* c */ y", []want{{token.Ident, "x"}, {token.Comment, "/* c */"}, {token.Ident, "y"}, semi, eof}},
		{"comment with a newline ends the line", "x /* a\nb */ y", []want{{token.Ident, "x"}, semi, {token.Comment, "/* a\nb */"}, {token.Ident, "y"}, semi, eof}},
		{"raw string loses carriage returns", "`a\r\nb`", []want{{token.String, "`a\nb`"}, semi, eof}},
		{"line comment loses its carriage return", "// c\r\n", []want{{token.Comment, "// c"}, eof}},
		{"context ends a line", "context\n.x", []want{{token.Context, "context"}, semi, {token.Period, ""}, {token.Ident, "x"}, semi, eof}},
		{"cant ends a line", "cant\nA", []want{{token.Cant, "cant"}, semi, {token.Ident, "A"}, semi, eof}},
		{"grows does not end a line", "grows\nA", []want{{token.Grows, "grows"}, {token.Ident, "A"}, semi, eof}},
		{"byte order mark at the start", "\uFEFFx", []want{{token.Ident, "x"}, semi, eof}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			toks, diags := scan(t, "t.vare", []byte(tt.src))
			if len(diags) != 0 {
				t.Errorf("diagnostics: %q", diags)
			}
			if len(toks) != len(tt.want) {
				t.Fatalf("got %d tokens, want %d:\n%s", len(toks), len(tt.want), dump(toks, nil))
			}
			for i, w := range tt.want {
				if toks[i].kind != w.kind || toks[i].lit != w.lit {
					t.Errorf("token %d = %v %q, want %v %q", i, toks[i].kind, toks[i].lit, w.kind, w.lit)
				}
			}
		})
	}
}

func TestEOFRepeats(t *testing.T) {
	set := source.NewSet()
	file := set.Add(&source.File{Name: "t.vare", Content: []byte("x")})
	var diags source.Diagnostics
	l := New(file, &diags)
	l.Next() // x
	l.Next() // the inserted semicolon
	for range 3 {
		pos, kind, lit := l.Next()
		if kind != token.EOF || lit != "" || set.Position(pos) != (source.Position{File: "t.vare", Line: 1, Col: 2}) {
			t.Errorf("after the end: %v %q at %v", kind, lit, set.Position(pos))
		}
	}
}

func TestMalformed(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want []string // the diagnostics, in the order they are found
	}{
		{"illegal character", "a @ b", []string{"t.vare:1:3: illegal character U+0040 '@'"}},
		{"illegal character keeps the semicolon", "a $\n", []string{"t.vare:1:3: illegal character U+0024 '$'"}},
		{"NUL", "a\x00b", []string{"t.vare:1:2: illegal character NUL"}},
		{"broken UTF-8", "a \xff b", []string{"t.vare:1:3: illegal UTF-8 encoding"}},
		{"two broken bytes in a row", "\xfc\x8c", []string{
			"t.vare:1:1: illegal UTF-8 encoding",
			"t.vare:1:2: illegal UTF-8 encoding",
		}},
		{"NUL after a broken byte", "\xff\x00", []string{
			"t.vare:1:1: illegal UTF-8 encoding",
			"t.vare:1:2: illegal character NUL",
		}},
		{"byte order mark in the middle", "a \uFEFF b", []string{"t.vare:1:3: illegal byte order mark"}},
		{"curly quotes", "“x”", []string{
			"t.vare:1:1: curly quotation mark '“' (use neutral '\"')",
			"t.vare:1:5: curly quotation mark '”' (use neutral '\"')",
		}},
		{"string not terminated at the end of the line", "\"abc\nx", []string{"t.vare:1:1: string literal not terminated"}},
		{"string not terminated at the end of the file", "\"abc", []string{"t.vare:1:1: string literal not terminated"}},
		{"raw string not terminated", "`abc\nx", []string{"t.vare:1:1: raw string literal not terminated"}},
		{"rune not terminated", "'a\n", []string{"t.vare:1:1: rune literal not terminated"}},
		{"empty rune", "''", []string{"t.vare:1:1: illegal rune literal"}},
		{"rune of two characters", "'ab'", []string{"t.vare:1:1: illegal rune literal"}},
		{"comment not terminated", "x /* abc", []string{"t.vare:1:3: comment not terminated"}},
		{"unknown escape", `"\q"`, []string{"t.vare:1:3: unknown escape sequence"}},
		{"escape at the end of the file", `"\`, []string{
			"t.vare:1:3: escape sequence not terminated",
			"t.vare:1:1: string literal not terminated",
		}},
		{"hexadecimal escape too short", `"\x1"`, []string{"t.vare:1:5: illegal character U+0022 '\"' in escape sequence"}},
		{"octal escape too large", `'\400'`, []string{"t.vare:1:3: escape sequence is invalid Unicode code point"}},
		{"surrogate escape", `'\uD800'`, []string{"t.vare:1:3: escape sequence is invalid Unicode code point"}},
		{"escape beyond Unicode", `'\U00110000'`, []string{"t.vare:1:3: escape sequence is invalid Unicode code point"}},
		{"wrong quote escaped in a string", `"\'"`, []string{"t.vare:1:3: unknown escape sequence"}},
		{"wrong quote escaped in a rune", `'\"'`, []string{"t.vare:1:3: unknown escape sequence"}},
		{"hexadecimal literal without digits", "0x", []string{"t.vare:1:2: hexadecimal literal has no digits"}},
		{"binary literal without digits", "0b", []string{"t.vare:1:2: binary literal has no digits"}},
		{"octal literal without digits", "0o", []string{"t.vare:1:2: octal literal has no digits"}},
		{"invalid binary digit", "0b12", []string{"t.vare:1:4: invalid digit '2' in binary literal"}},
		{"invalid octal digit", "0o18", []string{"t.vare:1:4: invalid digit '8' in octal literal"}},
		{"invalid digit after a leading zero", "089", []string{"t.vare:1:2: invalid digit '8' in octal literal"}},
		{"a leading zero is fine in a float", "089.5", nil},
		{"radix point in a binary literal", "0b1.0", []string{"t.vare:1:4: invalid radix point in binary literal"}},
		{"radix point in an octal literal", "0o1.0", []string{"t.vare:1:4: invalid radix point in octal literal"}},
		{"exponent without digits", "1e", []string{"t.vare:1:2: exponent has no digits"}},
		{"exponent with only a sign", "1e+", []string{"t.vare:1:3: exponent has no digits"}},
		{"p exponent on a decimal mantissa", "1p3", []string{"t.vare:1:2: 'p' exponent requires hexadecimal mantissa"}},
		{"hexadecimal float without an exponent", "0x1.8", []string{"t.vare:1:5: hexadecimal mantissa requires a 'p' exponent"}},
		{"e exponent on a binary mantissa", "0b1e2", []string{"t.vare:1:4: 'e' exponent requires decimal mantissa"}},
		{"separator at the end", "1_", []string{"t.vare:1:2: '_' must separate successive digits"}},
		{"two separators", "1__0", []string{"t.vare:1:3: '_' must separate successive digits"}},
		{"separator before the point", "1_.5", []string{"t.vare:1:2: '_' must separate successive digits"}},
		{"separator after the prefix is fine", "0x_1", nil},
		{"invalid binary digit in an imaginary literal", "0b102i", []string{"t.vare:1:5: invalid digit '2' in binary literal"}},
		{"invalid octal digit in an imaginary literal", "0o89i", []string{"t.vare:1:3: invalid digit '8' in octal literal"}},
		{"a leading zero is decimal in an imaginary literal", "0189i", nil},
		{"imaginary literal without digits", "0xi", []string{"t.vare:1:2: hexadecimal literal has no digits"}},
		{"separator before the i", "1_i", []string{"t.vare:1:2: '_' must separate successive digits"}},
		{"radix point in an imaginary binary literal", "0b1.0i", []string{"t.vare:1:4: invalid radix point in binary literal"}},
		{"imaginary hexadecimal float without an exponent", "0x1.8i", []string{"t.vare:1:5: hexadecimal mantissa requires a 'p' exponent"}},
		{"broken byte in an escape", "\"\\x\xff\"", []string{"t.vare:1:4: illegal UTF-8 encoding"}},
		{"one diagnostic for a literal with several mistakes", "0x.p", []string{"t.vare:1:3: hexadecimal literal has no digits"}},
		{"a literal without digits just before a string that does not end", "0b\"", []string{
			"t.vare:1:2: binary literal has no digits",
			"t.vare:1:3: string literal not terminated",
		}},
		{"an exponent without digits just before a rune that does not end", "1e'", []string{
			"t.vare:1:2: exponent has no digits",
			"t.vare:1:3: rune literal not terminated",
		}},
		{"several mistakes, all reported", "@ \"a\n 0x '", []string{
			"t.vare:1:1: illegal character U+0040 '@'",
			"t.vare:1:3: string literal not terminated",
			"t.vare:2:3: hexadecimal literal has no digits",
			"t.vare:2:5: rune literal not terminated",
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			toks, diags := scan(t, "t.vare", []byte(tt.src))
			if toks[len(toks)-1].kind != token.EOF {
				t.Errorf("the tokens do not end in EOF")
			}
			if strings.Join(diags, "\n") != strings.Join(tt.want, "\n") {
				t.Errorf("diagnostics:\n%s\nwant:\n%s", strings.Join(diags, "\n"), strings.Join(tt.want, "\n"))
			}
		})
	}
}

func FuzzLexer(f *testing.F) {
	files, err := filepath.Glob(filepath.Join(testdata, "*.vare"))
	if err != nil {
		f.Fatal(err)
	}
	for _, path := range files {
		src, err := os.ReadFile(path)
		if err != nil {
			f.Fatal(err)
		}
		f.Add(src)
	}
	for _, s := range []string{"", "\"", "'", "`", "/*", "//vare:", "0x", "1e+", "a\x00\xff\uFEFF“", "x /* a */ /* b\n", "\\", "'\\U0011"} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, src []byte) {
		// scan fails the test when a position goes backwards, when the
		// lexer makes no progress, and (by returning) only after EOF.
		toks, _ := scan(t, "fuzz.vare", src)
		if toks[len(toks)-1].kind != token.EOF {
			t.Fatal("the tokens do not end in EOF")
		}
	})
}
