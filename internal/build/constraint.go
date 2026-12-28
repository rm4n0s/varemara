package build

import (
	"bytes"
	stdErrors "errors"
	"go/build/constraint"
	"slices"
	"strings"
	"unicode"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/types"
)

// The line //vare:build of a file (SPEC §24.4), which says for which builds the
// file is. The grammar is that of Go's line //go:build, which the standard
// library parses. std/vare/load/constraint.vare is the same in Varemara.

// buildPrefix starts the line.
const buildPrefix = "//vare:build"

// maxNeverWords is how many words a line may have at most for never to try
// every way in which they can be true.
const maxNeverWords = 16

// A lineMistake is what is wrong with the line //vare:build of a file, and
// where.
type lineMistake struct {
	at   int // the offset in the file
	text string
}

// buildLines returns the offsets of the lines //vare:build in the head of a
// file, the empty lines and the comments before its first word, each with its
// expression and the offset of that.
func buildLines(content []byte) (lines []lineMistake) {
	for at := 0; at < len(content); {
		switch rest := content[at:]; {
		case rest[0] == ' ' || rest[0] == '\t' || rest[0] == '\r' || rest[0] == '\n':
			at++
		case bytes.HasPrefix(rest, []byte("/*")):
			end := bytes.Index(rest[2:], []byte("*/"))
			if end < 0 {
				return lines
			}
			at += 2 + end + 2
		case bytes.HasPrefix(rest, []byte("//")):
			end := bytes.IndexByte(rest, '\n')
			if end < 0 {
				end = len(rest)
			}
			if words, ok := strings.CutPrefix(string(rest[:end]), buildPrefix); ok && (words == "" || strings.ContainsRune(" \t\r", rune(words[0]))) {
				lines = append(lines, lineMistake{at, words})
			}
			at += end
		default:
			return lines
		}
	}
	return lines
}

// belongs reports whether the line //vare:build of a file, which has the
// content given, is true for the target; a file without one belongs to every
// build. A file whose line is wrong belongs to none: wrong says what it is.
func (t Target) belongs(content []byte) (ok bool, wrong *lineMistake) {
	if !bytes.Contains(content, []byte(buildPrefix)) {
		return true, nil
	}
	lines := buildLines(content)
	switch {
	case len(lines) == 0:
		return true, nil
	case len(lines) > 1:
		return false, &lineMistake{lines[1].at, "a file has one line " + buildPrefix + ": join the two expressions with && or || (SPEC §24.4)"}
	}
	line := lines[0]
	expr, err := constraint.Parse("//go:build " + strings.TrimSpace(line.text))
	if err != nil {
		at, text := line.at+len(buildPrefix), err.Error()
		var syntax *constraint.SyntaxError
		if stdErrors.As(err, &syntax) {
			at += len(line.text) - len(strings.TrimLeft(line.text, " \t\r")) + syntax.Offset
		}
		return false, &lineMistake{at, "the line " + buildPrefix + ": " + text}
	}
	if expr.Eval(t.holds) {
		return true, nil
	}
	if never(expr) {
		return false, &lineMistake{line.at, "the line " + buildPrefix + " is true for no build, whatever its words are"}
	}
	return false, nil
}

// holds reports whether a word of the line //vare:build is true in a build for
// the target.
func (t Target) holds(word string) bool {
	if holds, known := t.known(word); known {
		return holds
	}
	return slices.Contains(t.Tags, word)
}

// known returns whether the word is one that the compiler knows, and then
// whether it is true in a build for the target. The systems and the processors
// that come with later milestones are known: they are true for no target yet,
// and are no names for a tag.
func (t Target) known(word string) (holds, known bool) {
	switch word {
	case "linux", "android", "darwin", "ios", "windows", "wasip1", "js":
		return slices.Contains(t.systems(), word), true
	case "unix":
		return slices.Contains(t.systems(), "linux") || slices.Contains(t.systems(), "darwin"), true
	case "amd64", "arm64", "riscv64", "wasm32":
		return t.Processor == word, true
	case LayerLibc, LayerSys, LayerFreestanding:
		return t.Layer == word, true
	case layerHosted:
		return t.Layer != LayerFreestanding, true
	case "test":
		return t.Test, true
	case "wordsize64":
		return t.Sizes() == types.Sizes64, true
	case "wordsize32":
		return t.Sizes() == types.Sizes32, true
	}
	return false, false
}

// never reports whether the expression is false whatever its words are, each
// for itself: "linux && !linux". An expression with more words than
// maxNeverWords is not looked at.
func never(expr constraint.Expr) bool {
	var words []string
	expr.Eval(func(word string) bool {
		if !slices.Contains(words, word) {
			words = append(words, word)
		}
		return false
	})
	if len(words) > maxNeverWords {
		return false
	}
	for way := range 1 << len(words) {
		if expr.Eval(func(word string) bool { return way>>slices.Index(words, word)&1 != 0 }) {
			return false
		}
	}
	return true
}

// ParseTags reads the flag -tags: words with commas between them, which are true
// in the lines //vare:build of the program. It fails with the tag BadTags for a
// word that is none, and for one that is the compiler's.
func ParseTags(list string) ([]string, error) {
	if list == "" {
		return nil, nil
	}
	var tags []string
	for _, word := range strings.Split(list, ",") {
		if word == "" || strings.ContainsFunc(word, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' && r != '.' }) {
			return nil, errors.New(TagBadTags, "-tags takes words of letters, digits, _ and . with commas between them", "word", word)
		}
		if _, known := (Target{}).known(word); known {
			return nil, errors.New(TagBadTags, "-tags names words of the program, and this one is the compiler's (SPEC §24.4)", "word", word)
		}
		tags = append(tags, word)
	}
	slices.Sort(tags)
	return slices.Compact(tags), nil
}

// TagBadTags is the tag of the error of ParseTags for a word that -tags cannot
// name.
const TagBadTags = "BadTags"
