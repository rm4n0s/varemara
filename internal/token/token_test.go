package token

import "testing"

func TestKeywords(t *testing.T) {
	// The 28 keywords of SPEC §4.3.
	want := []string{
		"break", "case", "const", "continue", "default", "defer", "else", "fallthrough",
		"for", "func", "if", "import", "interface", "map", "package", "range",
		"return", "struct", "switch", "type", "var",
		"cant", "fail", "try", "grows", "grow", "resume", "context",
	}
	if len(want) != 28 {
		t.Fatalf("the test lists %d keywords, the spec has 28", len(want))
	}
	got := Keywords()
	if len(got) != len(want) {
		t.Fatalf("%d kinds are keywords, want %d", len(got), len(want))
	}
	for i, text := range want {
		k := Lookup(text)
		if k == Ident {
			t.Errorf("Lookup(%q) = Ident, want a keyword", text)
			continue
		}
		if k != got[i] {
			t.Errorf("keyword %d is %v, want %q", i, got[i], text)
		}
		if k.String() != text {
			t.Errorf("%q: String() = %q", text, k.String())
		}
		if !k.IsKeyword() || k.IsOperator() || k.IsLiteral() {
			t.Errorf("%q: IsKeyword=%v IsOperator=%v IsLiteral=%v", text, k.IsKeyword(), k.IsOperator(), k.IsLiteral())
		}
	}
}

// covers: VR-0032
func TestLookupIdentifiers(t *testing.T) {
	// Go's keywords that Varemara does not have, and names that only look
	// like keywords.
	for _, text := range []string{"go", "chan", "select", "goto", "dynamic", "branch", "here", "new", "Cant", "from", "x", ""} {
		if k := Lookup(text); k != Ident {
			t.Errorf("Lookup(%q) = %v, want Ident", text, k)
		}
	}
}

func TestOperators(t *testing.T) {
	tests := []struct {
		kind Kind
		text string
		prec int
	}{
		{Add, "+", 4}, {Sub, "-", 4}, {Mul, "*", 5}, {Quo, "/", 5}, {Rem, "%", 5},
		{And, "&", 5}, {Or, "|", 4}, {Xor, "^", 4}, {Shl, "<<", 5}, {Shr, ">>", 5}, {AndNot, "&^", 5},
		{AddAssign, "+=", 0}, {SubAssign, "-=", 0}, {MulAssign, "*=", 0}, {QuoAssign, "/=", 0}, {RemAssign, "%=", 0},
		{AndAssign, "&=", 0}, {OrAssign, "|=", 0}, {XorAssign, "^=", 0}, {ShlAssign, "<<=", 0}, {ShrAssign, ">>=", 0}, {AndNotAssign, "&^=", 0},
		{LAnd, "&&", 2}, {LOr, "||", 1}, {Inc, "++", 0}, {Dec, "--", 0}, {Route, "->", 0},
		{Eql, "==", 3}, {Lss, "<", 3}, {Gtr, ">", 3}, {Assign, "=", 0}, {Not, "!", 0},
		{Neq, "!=", 3}, {Leq, "<=", 3}, {Geq, ">=", 3}, {Define, ":=", 0}, {Ellipsis, "...", 0},
		{LParen, "(", 0}, {LBrack, "[", 0}, {LBrace, "{", 0}, {Comma, ",", 0}, {Period, ".", 0},
		{RParen, ")", 0}, {RBrack, "]", 0}, {RBrace, "}", 0}, {Semicolon, ";", 0}, {Colon, ":", 0}, {Tilde, "~", 0},
	}
	if got := Operators(); len(got) != len(tests) {
		t.Errorf("%d kinds are operators, the test covers %d", len(got), len(tests))
	}
	seen := map[string]bool{}
	for _, tt := range tests {
		if tt.kind.String() != tt.text {
			t.Errorf("%d: String() = %q, want %q", tt.kind, tt.kind.String(), tt.text)
		}
		if seen[tt.text] {
			t.Errorf("%q appears twice", tt.text)
		}
		seen[tt.text] = true
		if !tt.kind.IsOperator() || tt.kind.IsKeyword() || tt.kind.IsLiteral() {
			t.Errorf("%q: IsOperator=%v IsKeyword=%v IsLiteral=%v", tt.text, tt.kind.IsOperator(), tt.kind.IsKeyword(), tt.kind.IsLiteral())
		}
		if got := tt.kind.Precedence(); got != tt.prec {
			t.Errorf("%q: Precedence() = %d, want %d", tt.text, got, tt.prec)
		}
	}
	if seen["<-"] {
		t.Error("there is no <- token")
	}
}

func TestOtherKinds(t *testing.T) {
	tests := []struct {
		kind    Kind
		text    string
		literal bool
	}{
		{Illegal, "ILLEGAL", false},
		{EOF, "EOF", false},
		{Comment, "COMMENT", false},
		{Directive, "DIRECTIVE", false},
		{Ident, "IDENT", true},
		{Int, "INT", true},
		{Float, "FLOAT", true},
		{Imag, "IMAG", true},
		{Rune, "RUNE", true},
		{String, "STRING", true},
		{Kind(-1), "token(-1)", false},
		{Kind(10_000), "token(10000)", false},
	}
	for _, tt := range tests {
		if tt.kind.String() != tt.text {
			t.Errorf("%d: String() = %q, want %q", tt.kind, tt.kind.String(), tt.text)
		}
		if tt.kind.IsLiteral() != tt.literal || tt.kind.IsOperator() || tt.kind.IsKeyword() {
			t.Errorf("%s: IsLiteral=%v IsOperator=%v IsKeyword=%v", tt.text, tt.kind.IsLiteral(), tt.kind.IsOperator(), tt.kind.IsKeyword())
		}
		if tt.kind.Precedence() != LowestPrec {
			t.Errorf("%s: Precedence() = %d", tt.text, tt.kind.Precedence())
		}
	}
}
