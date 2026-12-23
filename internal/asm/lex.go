package asm

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/rm4n0s/varemara/internal/source"
)

// tokKind says what a token is.
type tokKind uint8

const (
	tokEOL    tokKind = iota // the end of a line or of the file
	tokName                  // a mnemonic, a register, a label or a directive
	tokInt                   // a number
	tokString                // a string
	tokPunct                 // one of : , [ ] + - *, and for arm64 # and !
	tokFloat                 // a number with a point, for arm64
)

// token is one token of a .s file. text is as the source has it, but for a
// string, whose text is what it stands for.
type token struct {
	kind tokKind
	off  int // the offset in the file
	text string
	num  uint64  // of a tokInt
	real float64 // of a tokFloat
}

// String returns the token as a diagnostic names it after "unexpected".
func (t token) String() string {
	switch t.kind {
	case tokEOL:
		return "end of the line"
	case tokString:
		return "string"
	}
	return t.text
}

// lexer turns a .s file into tokens. There is at most one diagnostic a line:
// what follows a mistake on its line is skipped.
type lexer struct {
	file  *source.File
	src   []byte
	diags *source.Diagnostics
	off   int
	arm64 bool // the file is for arm64
}

// isNameStart reports whether c can start a name.
func isNameStart(c byte) bool {
	return c == '_' || c == '.' || 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z'
}

// isDigit reports whether c is a decimal digit.
func isDigit(c byte) bool { return '0' <= c && c <= '9' }

// line returns the tokens of the next line with its tokEOL. It reports
// whether the line has no mistake, and returns no tokens after the last
// line.
func (l *lexer) line() (toks []token, ok bool) {
	if l.off > len(l.src) {
		return nil, true
	}
	ok = true
	for {
		var c byte = '\n'
		if l.off < len(l.src) {
			c = l.src[l.off]
		}
		start := l.off
		switch {
		case c == '\n':
			l.off++
			return append(toks, token{kind: tokEOL, off: start}), ok
		case c == ' ' || c == '\t' || c == '\r':
			l.off++
			continue
		case c == '/' && l.off+1 < len(l.src) && l.src[l.off+1] == '/' || !ok:
			l.skipLine()
			continue
		}
		t, msg := l.token(c)
		if msg != "" {
			l.diags.Add(l.file.Pos(start), "%s", msg)
			ok = false
			continue
		}
		toks = append(toks, t)
	}
}

// skipLine goes to the end of the line.
func (l *lexer) skipLine() {
	for l.off < len(l.src) && l.src[l.off] != '\n' {
		l.off++
	}
}

// token reads the token that starts with c, or says what is wrong with it.
func (l *lexer) token(c byte) (t token, msg string) {
	start := l.off
	t.off = start
	switch {
	case isNameStart(c):
		t.kind = tokName
		for l.off < len(l.src) && (isNameStart(l.src[l.off]) || isDigit(l.src[l.off])) {
			l.off++
		}
	case isDigit(c):
		t.kind = tokInt
		for l.off < len(l.src) && (isNameStart(l.src[l.off]) || isDigit(l.src[l.off])) {
			l.off++
		}
		text := string(l.src[start:l.off])
		if l.arm64 && strings.Contains(text, ".") {
			f, err := strconv.ParseFloat(text, 64)
			if err != nil {
				return t, "invalid number " + text
			}
			t.kind, t.real = tokFloat, f
			break
		}
		n, err := strconv.ParseUint(text, 0, 64)
		if err != nil {
			if n != 0 { // the largest number stands for one that is too large
				return t, "the number " + text + " does not fit in 64 bits"
			}
			return t, "invalid number " + text
		}
		t.num = n
	case c == '"':
		t.kind = tokString
		for l.off++; ; l.off++ {
			if l.off == len(l.src) || l.src[l.off] == '\n' {
				return t, "string literal not terminated"
			}
			if l.src[l.off] == '"' {
				l.off++
				break
			}
			if l.src[l.off] == '\\' && l.off+1 < len(l.src) && l.src[l.off+1] != '\n' {
				l.off++
			}
		}
		text, err := strconv.Unquote(string(l.src[start:l.off]))
		if err != nil {
			return t, "invalid escape sequence in a string"
		}
		t.text = text
		return t, ""
	case c == ':' || c == ',' || c == '[' || c == ']' || c == '+' || c == '-' || c == '*', l.arm64 && (c == '#' || c == '!' || c == '{' || c == '}'):
		t.kind = tokPunct
		l.off++
	default:
		r, size := utf8.DecodeRune(l.src[start:])
		l.off += size
		return t, "illegal character " + strconv.QuoteRune(r)
	}
	t.text = string(l.src[start:l.off])
	return t, ""
}
