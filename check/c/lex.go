// Package c compares the C that the C backend writes in the checked mode with
// the lowered form that it was written from (SPEC §22.5). It parses the C
// itself, by the grammar of docs/qualification/SHAPES-c.md, and it shares no
// code with the compiler.
package c

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/rm4n0s/errors"
)

// TagNotInSubset is the tag of the error for a file that has something that the
// grammar of SHAPES-c.md does not have, or whose parts do not fit together.
const TagNotInSubset = "NotInSubset"

type tokenKind uint8

const (
	endToken tokenKind = iota
	nameToken
	numberToken
	stringToken
	signToken
)

// A token is one of C11. The text of a string is its bytes.
type token struct {
	kind tokenKind
	text string
	line int
}

// signs are the signs that the grammar has, the longer ones first.
var signs = []string{"...", "==", "||", "&&", "(", ")", "{", "}", "[", "]", ";", ",", "*", "&", "=", ".", "+", "-", "!", ":", "?", "<", ">", "|", "~", "/", "%", "^", "#"}

// lex makes the tokens of the text, which starts at the line. Comments and the
// lines `#line` are left out.
func lex(text string, line int) ([]token, error) {
	var list []token
	startOfLine := true
	for i := 0; i < len(text); {
		c := text[i]
		rest := text[i:]
		switch {
		case c == '\n':
			line++
			i++
			startOfLine = true
			continue
		case c == ' ' || c == '\t':
			i++
			continue
		case strings.HasPrefix(rest, "/*"):
			end := strings.Index(rest[2:], "*/")
			if end < 0 {
				return nil, errors.New(TagNotInSubset, "a comment does not end", "line", line)
			}
			line += strings.Count(rest[:end+4], "\n")
			i += end + 4
			continue
		case startOfLine && lineDirective(rest):
			line, _, _ := strings.Cut(rest, "\n")
			i += len(line)
			continue
		case letter(c):
			n := 1
			for n < len(rest) && (letter(rest[n]) || digit(rest[n])) {
				n++
			}
			list = append(list, token{nameToken, rest[:n], line})
			i += n
		case digit(c):
			n := 1
			for n < len(rest) && (letter(rest[n]) || digit(rest[n]) || rest[n] == '.' || strings.IndexByte("+-", rest[n]) >= 0 && strings.IndexByte("pP", rest[n-1]) >= 0) {
				n++
			}
			list = append(list, token{numberToken, rest[:n], line})
			i += n
		case c == '"':
			value, n, ok := quoted(rest)
			if !ok {
				return nil, errors.New(TagNotInSubset, "a string has something that the grammar does not have", "line", line)
			}
			list = append(list, token{stringToken, value, line})
			i += n
		default:
			sign := ""
			for _, s := range signs {
				if strings.HasPrefix(rest, s) {
					sign = s
					break
				}
			}
			if sign == "" || sign == "#" {
				return nil, errors.New(TagNotInSubset, fmt.Sprintf("the grammar has no %q here", rest[:1]), "line", line)
			}
			list = append(list, token{signToken, sign, line})
			i += len(sign)
		}
		startOfLine = false
	}
	return append(list, token{kind: endToken, line: line}), nil
}

// letter says whether a name can start with the byte. A character outside of
// ASCII is one that C11 (6.4.2.1) leaves to the compiler: gcc and clang take the
// text for UTF-8, and a letter of it for a part of a name.
func letter(c byte) bool {
	return c >= utf8.RuneSelf || c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

func digit(c byte) bool { return c >= '0' && c <= '9' }

// lineDirective says whether the text starts with a line that names a place in
// the source: `#line 12` or `#line 12 "file"`.
func lineDirective(text string) bool {
	line, _, _ := strings.Cut(text, "\n")
	words, ok := strings.CutPrefix(line, "#line ")
	number, file, named := strings.Cut(words, " ")
	if !ok || number == "" || strings.Trim(number, "0123456789") != "" {
		return false
	}
	if !named {
		return true
	}
	_, n, ok := quoted(file)
	return ok && n == len(file)
}

// quoted reads the string that the text starts with: its bytes, and how long it
// is in the text. What stands behind a backslash is a number in octal digits,
// or a quote, a question mark or a backslash.
func quoted(text string) (value string, n int, ok bool) {
	var b strings.Builder
	if !strings.HasPrefix(text, `"`) {
		return "", 0, false
	}
	for i := 1; i < len(text); {
		switch c := text[i]; {
		case c == '"':
			return b.String(), i + 1, true
		case c == '\n':
			return "", 0, false
		case c == '?' && strings.HasPrefix(text[i:], "??"):
			return "", 0, false // a trigraph may start here
		case c != '\\':
			b.WriteByte(c)
			i++
		case i+1 < len(text) && strings.IndexByte("\"\\?", text[i+1]) >= 0:
			b.WriteByte(text[i+1])
			i += 2
		default:
			v, digits := 0, 0
			for digits < 3 && i+1+digits < len(text) && text[i+1+digits] >= '0' && text[i+1+digits] <= '7' {
				v = 8*v + int(text[i+1+digits]-'0')
				digits++
			}
			if digits == 0 || v > 255 {
				return "", 0, false
			}
			b.WriteByte(byte(v))
			i += 1 + digits
		}
	}
	return "", 0, false
}
