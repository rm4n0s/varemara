package lexer

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/token"
)

const (
	eof = -1     // the character after the last one
	bom = 0xFEFF // byte order mark, allowed only as the first character
)

// DirectivePrefix starts a comment that is a directive (SPEC §4.5).
const DirectivePrefix = "//vare:"

// Lexer turns one source file into tokens. Mistakes in the source are added
// to the diagnostics; the lexer never stops before the end of the file.
type Lexer struct {
	file  *source.File
	src   []byte
	diags *source.Diagnostics

	ch         rune // the current character, or eof
	offset     int  // offset of ch
	rdOffset   int  // offset of the character after ch
	insertSemi bool // a newline or the end of the file is a semicolon now
	quiet      bool // looking ahead: report nothing
	badOffset  int  // offset of the last character that next reported, or -1

	// reported holds the offsets that have a diagnostic: a position gets
	// one, the first that is found for it.
	reported map[int]bool
}

// New returns a lexer for file, which must have been added to a source.Set,
// so that its positions are those of the set.
func New(file *source.File, diags *source.Diagnostics) *Lexer {
	l := &Lexer{file: file, src: file.Content, diags: diags, ch: ' ', badOffset: -1}
	l.next()
	if l.ch == bom {
		l.next() // a byte order mark at the very start is ignored
	}
	return l
}

// next reads the next character into l.ch.
func (l *Lexer) next() {
	if l.rdOffset >= len(l.src) {
		l.offset = len(l.src)
		l.ch = eof
		return
	}
	l.offset = l.rdOffset
	r, w := rune(l.src[l.rdOffset]), 1
	switch {
	case r == 0:
		l.badChar("illegal character NUL")
	case r >= utf8.RuneSelf:
		r, w = utf8.DecodeRune(l.src[l.rdOffset:])
		if r == utf8.RuneError && w == 1 {
			l.badChar("illegal UTF-8 encoding")
		} else if r == bom && l.offset > 0 {
			l.badChar("illegal byte order mark")
		}
	}
	l.rdOffset += w
	l.ch = r
}

// peek returns the byte after l.ch without moving, or 0 at the end.
func (l *Lexer) peek() byte {
	if l.rdOffset < len(l.src) {
		return l.src[l.rdOffset]
	}
	return 0
}

// badChar reports the character at l.offset and remembers that it did, so
// that Next does not report the same character again.
func (l *Lexer) badChar(msg string) {
	if l.quiet {
		return
	}
	l.badOffset = l.offset
	l.errorf(l.offset, "%s", msg)
}

// errorf reports a mistake at offset, unless that position has one already.
func (l *Lexer) errorf(offset int, format string, args ...any) {
	if l.quiet || l.reported[offset] {
		return
	}
	if l.reported == nil {
		l.reported = map[int]bool{}
	}
	l.reported[offset] = true
	l.diags.Add(l.file.Pos(offset), format, args...)
}

func isLetter(ch rune) bool {
	return 'a' <= lower(ch) && lower(ch) <= 'z' || ch == '_' || ch >= utf8.RuneSelf && unicode.IsLetter(ch)
}

func isDigit(ch rune) bool {
	return isDecimal(ch) || ch >= utf8.RuneSelf && unicode.IsDigit(ch)
}

func lower(ch rune) rune     { return ('a' - 'A') | ch }
func isDecimal(ch rune) bool { return '0' <= ch && ch <= '9' }
func isHex(ch rune) bool     { return '0' <= ch && ch <= '9' || 'a' <= lower(ch) && lower(ch) <= 'f' }

func digitVal(ch rune) int {
	switch {
	case '0' <= ch && ch <= '9':
		return int(ch - '0')
	case 'a' <= lower(ch) && lower(ch) <= 'f':
		return int(lower(ch) - 'a' + 10)
	}
	return 16 // larger than any legal digit value
}

func (l *Lexer) skipWhitespace() {
	for l.ch == ' ' || l.ch == '\t' || l.ch == '\n' && !l.insertSemi || l.ch == '\r' {
		l.next()
	}
}

func (l *Lexer) scanIdentifier() string {
	start := l.offset
	for isLetter(l.ch) || isDigit(l.ch) {
		l.next()
	}
	return string(l.src[start:l.offset])
}

// digits accepts the digits of a number in base, and '_'. It returns bit 0
// set when a digit was seen and bit 1 set when a '_' was. The offset of the
// first digit that base does not have is stored in *invalid.
func (l *Lexer) digits(base int, invalid *int) (digsep int) {
	if base <= 10 {
		limit := rune('0' + base)
		for isDecimal(l.ch) || l.ch == '_' {
			ds := 1
			if l.ch == '_' {
				ds = 2
			} else if l.ch >= limit && *invalid < 0 {
				*invalid = l.offset
			}
			digsep |= ds
			l.next()
		}
		return digsep
	}
	for isHex(l.ch) || l.ch == '_' {
		ds := 1
		if l.ch == '_' {
			ds = 2
		}
		digsep |= ds
		l.next()
	}
	return digsep
}

func litname(prefix rune) string {
	switch prefix {
	case 'x':
		return "hexadecimal literal"
	case 'o', '0':
		return "octal literal"
	case 'b':
		return "binary literal"
	}
	return "decimal literal"
}

// invalidSep returns the index of the first '_' in the number x that does
// not separate two digits, or -1.
func invalidSep(x string) int {
	x1 := ' ' // the prefix character; only 'x' matters
	d := '.'  // the previous character: '_', '0' (a digit) or '.' (anything else)
	i := 0

	// A prefix counts as a digit.
	if len(x) >= 2 && x[0] == '0' {
		x1 = lower(rune(x[1]))
		if x1 == 'x' || x1 == 'o' || x1 == 'b' {
			d = '0'
			i = 2
		}
	}

	for ; i < len(x); i++ {
		p := d
		d = rune(x[i])
		switch {
		case d == '_':
			if p != '0' {
				return i
			}
		case isDecimal(d) || x1 == 'x' && isHex(d):
			d = '0'
		default:
			if p == '_' {
				return i - 1
			}
			d = '.'
		}
	}
	if d == '_' {
		return len(x) - 1
	}
	return -1
}

// scanNumber scans an integer, a floating-point or an imaginary literal. An
// imaginary literal is an integer or a floating-point literal followed by
// 'i' (SPEC §24.5). As in Go, its digits are decimal when it has a leading 0
// and no prefix: 0123i is 123i, and 089i is fine.
//
// A literal gets one diagnostic, for its first mistake, at a position
// inside the literal: what is missing at its end is reported at its last
// character, never at the character after it, which belongs to the next
// token and may have a diagnostic of its own.
func (l *Lexer) scanNumber() (token.Kind, string) {
	start := l.offset
	kind := token.Illegal

	reported := false
	report := func(offset int, format string, args ...any) {
		if !reported {
			reported = true
			l.errorf(offset, format, args...)
		}
	}

	base := 10        // the base of the number
	prefix := rune(0) // 0 (decimal), '0' (octal with a leading 0), 'x', 'o' or 'b'
	digsep := 0       // bit 0: a digit was seen, bit 1: a '_' was seen
	invalid := -1     // offset of an invalid digit, or negative

	// The integer part.
	if l.ch != '.' {
		kind = token.Int
		if l.ch == '0' {
			l.next()
			switch lower(l.ch) {
			case 'x':
				l.next()
				base, prefix = 16, 'x'
			case 'o':
				l.next()
				base, prefix = 8, 'o'
			case 'b':
				l.next()
				base, prefix = 2, 'b'
			default:
				base, prefix = 8, '0'
				digsep = 1 // the leading 0
			}
		}
		digsep |= l.digits(base, &invalid)
	}

	// The fraction.
	if l.ch == '.' {
		kind = token.Float
		if prefix == 'o' || prefix == 'b' {
			report(l.offset, "invalid radix point in %s", litname(prefix))
		}
		l.next()
		digsep |= l.digits(base, &invalid)
	}

	if digsep&1 == 0 {
		report(l.offset-1, "%s has no digits", litname(prefix))
	}

	// The exponent.
	if e := lower(l.ch); e == 'e' || e == 'p' {
		switch {
		case e == 'e' && prefix != 0 && prefix != '0':
			report(l.offset, "%q exponent requires decimal mantissa", l.ch)
		case e == 'p' && prefix != 'x':
			report(l.offset, "%q exponent requires hexadecimal mantissa", l.ch)
		}
		l.next()
		kind = token.Float
		if l.ch == '+' || l.ch == '-' {
			l.next()
		}
		none := -1
		ds := l.digits(10, &none)
		digsep |= ds
		if ds&1 == 0 {
			report(l.offset-1, "exponent has no digits")
		}
	} else if prefix == 'x' && kind == token.Float {
		report(l.offset-1, "hexadecimal mantissa requires a 'p' exponent")
	}

	// The suffix 'i'.
	imaginary := false
	if l.ch == 'i' {
		imaginary = true
		l.next()
	}

	lit := string(l.src[start:l.offset])
	if invalid >= 0 && kind == token.Int && (!imaginary || prefix != '0') {
		report(invalid, "invalid digit %q in %s", lit[invalid-start], litname(prefix))
	}
	if imaginary {
		kind = token.Imag
	}
	if digsep&2 != 0 {
		if i := invalidSep(lit); i >= 0 {
			report(start+i, "'_' must separate successive digits")
		}
	}
	return kind, lit
}

// scanEscape scans an escape sequence after its backslash and reports
// whether it is valid. quote is the quote of the literal it is in.
func (l *Lexer) scanEscape(quote rune) bool {
	start := l.offset

	var n int
	var base, limit uint32
	switch l.ch {
	case 'a', 'b', 'f', 'n', 'r', 't', 'v', '\\', quote:
		l.next()
		return true
	case '0', '1', '2', '3', '4', '5', '6', '7':
		n, base, limit = 3, 8, 255
	case 'x':
		l.next()
		n, base, limit = 2, 16, 255
	case 'u':
		l.next()
		n, base, limit = 4, 16, unicode.MaxRune
	case 'U':
		l.next()
		n, base, limit = 8, 16, unicode.MaxRune
	default:
		msg := "unknown escape sequence"
		if l.ch < 0 {
			msg = "escape sequence not terminated"
		}
		l.errorf(start, "%s", msg)
		return false
	}

	var x uint32
	for n > 0 {
		d := uint32(digitVal(l.ch))
		if d >= base {
			if l.ch < 0 {
				l.errorf(l.offset, "escape sequence not terminated")
			} else {
				l.errorf(l.offset, "illegal character %#U in escape sequence", l.ch)
			}
			return false
		}
		x = x*base + d
		l.next()
		n--
	}

	if x > limit || 0xD800 <= x && x < 0xE000 {
		l.errorf(start, "escape sequence is invalid Unicode code point")
		return false
	}
	return true
}

// scanRune scans a rune literal after its opening quote.
func (l *Lexer) scanRune() string {
	start := l.offset - 1

	valid := true
	n := 0
	for {
		ch := l.ch
		if ch == '\n' || ch < 0 {
			if valid {
				l.errorf(start, "rune literal not terminated")
				valid = false
			}
			break
		}
		l.next()
		if ch == '\'' {
			break
		}
		n++
		if ch == '\\' {
			if !l.scanEscape('\'') {
				valid = false
			}
		}
	}

	if valid && n != 1 {
		l.errorf(start, "illegal rune literal")
	}
	return string(l.src[start:l.offset])
}

// scanString scans an interpreted string literal after its opening quote.
func (l *Lexer) scanString() string {
	start := l.offset - 1

	for {
		ch := l.ch
		if ch == '\n' || ch < 0 {
			l.errorf(start, "string literal not terminated")
			break
		}
		l.next()
		if ch == '"' {
			break
		}
		if ch == '\\' {
			l.scanEscape('"')
		}
	}
	return string(l.src[start:l.offset])
}

// scanRawString scans a raw string literal after its opening back quote.
// Carriage returns are removed from it, as in Go.
func (l *Lexer) scanRawString() string {
	start := l.offset - 1

	hasCR := false
	for {
		ch := l.ch
		if ch < 0 {
			l.errorf(start, "raw string literal not terminated")
			break
		}
		l.next()
		if ch == '`' {
			break
		}
		if ch == '\r' {
			hasCR = true
		}
	}

	lit := string(l.src[start:l.offset])
	if hasCR {
		lit = strings.ReplaceAll(lit, "\r", "")
	}
	return lit
}

// scanComment scans a comment after its first '/'. The carriage return of a
// line that ends in "\r\n" is not part of a // comment.
func (l *Lexer) scanComment() string {
	start := l.offset - 1

	if l.ch == '/' {
		l.next()
		for l.ch != '\n' && l.ch >= 0 {
			l.next()
		}
		return strings.TrimRight(string(l.src[start:l.offset]), "\r")
	}

	l.next() // the '*'
	for l.ch >= 0 {
		ch := l.ch
		l.next()
		if ch == '*' && l.ch == '/' {
			l.next()
			return string(l.src[start:l.offset])
		}
	}
	l.errorf(start, "comment not terminated")
	return string(l.src[start:l.offset])
}

// commentEndsLine looks ahead, after the first '/' of a comment, and reports
// whether nothing but comments and white space follows up to the end of the
// line or of the file. It leaves the lexer where it was.
func (l *Lexer) commentEndsLine() bool {
	start := l.offset - 1
	l.quiet = true
	defer func() {
		l.quiet = false
		l.ch = '/'
		l.offset = start
		l.rdOffset = start + 1
		l.next() // the first '/' again
	}()

	for l.ch == '/' || l.ch == '*' {
		if l.ch == '/' {
			return true // a // comment always reaches the end of its line
		}
		// A /* comment: look for a newline in it.
		l.next()
		for l.ch >= 0 {
			ch := l.ch
			if ch == '\n' {
				return true
			}
			l.next()
			if ch == '*' && l.ch == '/' {
				l.next()
				break
			}
		}
		l.skipWhitespace() // insertSemi is set: a newline is not skipped
		if l.ch < 0 || l.ch == '\n' {
			return true
		}
		if l.ch != '/' {
			return false // a token follows on the same line
		}
		l.next() // the '/'
	}
	return false
}

// startsLine reports whether only spaces and tabs stand between the start of
// the line and offset.
func (l *Lexer) startsLine(offset int) bool {
	for i := offset - 1; i >= 0; i-- {
		switch l.src[i] {
		case ' ', '\t':
			continue
		case '\n':
			return true
		default:
			return i == 2 && offset >= 3 && string(l.src[:3]) == "\xEF\xBB\xBF"
		}
	}
	return true
}

func (l *Lexer) switch2(tok0, tok1 token.Kind) token.Kind {
	if l.ch == '=' {
		l.next()
		return tok1
	}
	return tok0
}

func (l *Lexer) switch3(tok0, tok1 token.Kind, ch2 rune, tok2 token.Kind) token.Kind {
	if l.ch == '=' {
		l.next()
		return tok1
	}
	if l.ch == ch2 {
		l.next()
		return tok2
	}
	return tok0
}

func (l *Lexer) switch4(tok0, tok1 token.Kind, ch2 rune, tok2, tok3 token.Kind) token.Kind {
	if l.ch == '=' {
		l.next()
		return tok1
	}
	if l.ch == ch2 {
		l.next()
		if l.ch == '=' {
			l.next()
			return tok3
		}
		return tok2
	}
	return tok0
}

// Next returns the next token: its position, its kind and its text.
//
// The text of an identifier, a literal, a comment or a directive is as it
// stands in the source (a raw string and a // comment without carriage
// returns). The text of a keyword is the keyword. The text of a semicolon is
// ";" when it is written and "\n" when the lexer inserted it at the end of a
// line or of the file. The text of an operator is empty. An illegal
// character is returned as token.Illegal with the character as its text.
//
// At the end of the file Next returns token.EOF, again and again.
func (l *Lexer) Next() (pos source.Pos, kind token.Kind, lit string) {
	l.skipWhitespace()

	pos = l.file.Pos(l.offset)
	start := l.offset
	// Whether next has already reported the character that starts the
	// token. It is asked now: reading on may report the one after it.
	reported := l.badOffset == start

	insertSemi := false
	switch ch := l.ch; {
	case isLetter(ch):
		lit = l.scanIdentifier()
		kind = token.Lookup(lit)
		switch kind {
		case token.Ident, token.Break, token.Continue, token.Fallthrough, token.Return, token.Cant, token.Context:
			insertSemi = true
		}
	case isDecimal(ch) || ch == '.' && isDecimal(rune(l.peek())):
		insertSemi = true
		kind, lit = l.scanNumber()
	default:
		l.next() // always make progress
		switch ch {
		case eof:
			if l.insertSemi {
				l.insertSemi = false
				return pos, token.Semicolon, "\n"
			}
			kind = token.EOF
		case '\n':
			// Only reached when insertSemi was set: skipWhitespace takes
			// every other newline.
			l.insertSemi = false
			return pos, token.Semicolon, "\n"
		case '"':
			insertSemi = true
			kind = token.String
			lit = l.scanString()
		case '\'':
			insertSemi = true
			kind = token.Rune
			lit = l.scanRune()
		case '`':
			insertSemi = true
			kind = token.String
			lit = l.scanRawString()
		case ':':
			kind = l.switch2(token.Colon, token.Define)
		case '.':
			kind = token.Period
			if l.ch == '.' && l.peek() == '.' {
				l.next()
				l.next()
				kind = token.Ellipsis
			}
		case ',':
			kind = token.Comma
		case ';':
			kind = token.Semicolon
			lit = ";"
		case '(':
			kind = token.LParen
		case ')':
			insertSemi = true
			kind = token.RParen
		case '[':
			kind = token.LBrack
		case ']':
			insertSemi = true
			kind = token.RBrack
		case '{':
			kind = token.LBrace
		case '}':
			insertSemi = true
			kind = token.RBrace
		case '+':
			kind = l.switch3(token.Add, token.AddAssign, '+', token.Inc)
			if kind == token.Inc {
				insertSemi = true
			}
		case '-':
			if l.ch == '>' {
				l.next()
				kind = token.Route
			} else {
				kind = l.switch3(token.Sub, token.SubAssign, '-', token.Dec)
				if kind == token.Dec {
					insertSemi = true
				}
			}
		case '*':
			kind = l.switch2(token.Mul, token.MulAssign)
		case '/':
			if l.ch == '/' || l.ch == '*' {
				if l.insertSemi && l.commentEndsLine() {
					// The comment reaches the end of the line: the
					// semicolon of the line comes before it.
					l.ch = '/'
					l.offset = start
					l.rdOffset = start + 1
					l.insertSemi = false
					return pos, token.Semicolon, "\n"
				}
				lit = l.scanComment()
				kind = token.Comment
				if strings.HasPrefix(lit, DirectivePrefix) && l.startsLine(start) {
					kind = token.Directive
				}
				insertSemi = l.insertSemi // a comment does not change it
			} else {
				kind = l.switch2(token.Quo, token.QuoAssign)
			}
		case '%':
			kind = l.switch2(token.Rem, token.RemAssign)
		case '^':
			kind = l.switch2(token.Xor, token.XorAssign)
		case '<':
			// There is no "<-": "<-" is "<" and then "-".
			kind = l.switch4(token.Lss, token.Leq, '<', token.Shl, token.ShlAssign)
		case '>':
			kind = l.switch4(token.Gtr, token.Geq, '>', token.Shr, token.ShrAssign)
		case '=':
			kind = l.switch2(token.Assign, token.Eql)
		case '!':
			kind = l.switch2(token.Not, token.Neq)
		case '&':
			if l.ch == '^' {
				l.next()
				kind = l.switch2(token.AndNot, token.AndNotAssign)
			} else {
				kind = l.switch3(token.And, token.AndAssign, '&', token.LAnd)
			}
		case '|':
			kind = l.switch3(token.Or, token.OrAssign, '|', token.LOr)
		case '~':
			kind = token.Tilde
		default:
			// next has already reported a byte order mark, a NUL and
			// broken UTF-8.
			switch {
			case reported:
			case ch == '“' || ch == '”':
				l.errorf(start, "curly quotation mark %q (use neutral %q)", ch, '"')
			default:
				l.errorf(start, "illegal character %s", fmt.Sprintf("%#U", ch))
			}
			insertSemi = l.insertSemi // an illegal character does not change it
			kind = token.Illegal
			lit = string(ch)
		}
	}
	l.insertSemi = insertSemi
	return pos, kind, lit
}
