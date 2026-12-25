package main

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/rm4n0s/errors"
)

// The needs of a rule: which backends it needs a test with (SPEC §22.2).
const (
	needFront   = "front"
	needNative  = "native"
	needC       = "c"
	needBoth    = "both"
	needWindows = "native-windows"
)

// processors are those beside x86-64 for which the native backend has a column of its own
// (SPEC §22.2). A rule that needs a test with the native backend needs one for each of
// them, and one that needs needNative+"-"+processor is about that one alone.
var processors = []string{"arm64", "riscv64"}

// nativeOn returns the backend for a processor: needNative for x86-64, which is "".
func nativeOn(processor string) string {
	if processor == "" {
		return needNative
	}
	return needNative + "-" + processor
}

// A Rule is one mark of the specification, or one row of the list.
type Rule struct {
	ID      string // VR-0412
	Section string // 11.5, the number of the heading above the mark
	Need    string // front, both, or a backend such as native, c, native-arm64, or native-windows
	State   string // "in force", or "withdrawn <version>"
	Text    string // the sentence, list item or table row that the mark ends
	Line    int    // the line of the mark in the specification, 0 for a row read from the list
}

// stateInForce is the state of a rule whose mark is in the specification.
const stateInForce = "in force"

// The kinds of a block of the specification.
const (
	kindParagraph = iota
	kindItem
	kindRow
	kindHeader // the first row of a table, which names its columns
)

// A block is one paragraph, list item or table row, on the lines that
// it takes (the specification writes each on one line, but a line that
// goes on without a blank line before it joins the block above it).
type block struct {
	kind    int
	text    string // the text, the lines joined with a space; for an item without its bullet
	line    int    // its first line
	section string
}

// markRe is a comment that starts like a mark of a rule. A comment that
// starts so and is no mark (markFullRe) is an error.
var markRe = regexp.MustCompile(`<!--\s*VR-[^>]*-->`)

// markFullRe is a mark: the identifier and an optional word for its need.
var markFullRe = regexp.MustCompile(`^<!--(VR-[0-9]{4})(?: (front|` + anyNative + `|c|both))?-->$`)

// anyNative matches the native backend, its processor variants and native Windows, in a regular expression.
var anyNative = needNative + "(?:-(?:" + strings.Join(processors, "|") + "))?|" + needWindows

// noRule is the mark of an item or a row that is no rule (a reason or an
// example). Step 27.2 tests that every item and row has one of the two.
const noRule = "<!--no rule-->"

var (
	headingRe   = regexp.MustCompile(`^(#{2,6}) ([0-9]+(?:\.[0-9]+)*)\.?(?: |$)`)
	separatorRe = regexp.MustCompile(`^\|[\s:|-]+\|?$`)
	itemRe      = regexp.MustCompile(`^\s*(?:[-*+]|[0-9]+\.)\s+`)
	fenceRe     = regexp.MustCompile("^\\s*(```|~~~)")
)

// readBlocks splits a Markdown document into its blocks. The lines of a
// block of code are left out, and so is a heading, which sets the section
// of the blocks below it.
func readBlocks(doc string) []block {
	var blocks []block
	section := ""
	inCode := false
	fence := ""
	open := false // the last block may go on on the next line
	lines := strings.Split(doc, "\n")
	for i, line := range lines {
		n := i + 1
		if m := fenceRe.FindStringSubmatch(line); m != nil {
			if !inCode {
				inCode, fence = true, m[1]
			} else if m[1] == fence {
				inCode = false
			}
			open = false
			continue
		}
		if inCode {
			continue
		}
		trimmed := strings.TrimSpace(line)
		switch {
		case trimmed == "":
			open = false
		case strings.HasPrefix(trimmed, "#"):
			if m := headingRe.FindStringSubmatch(trimmed); m != nil {
				section = m[2]
			}
			open = false
		case separatorRe.MatchString(trimmed):
			open = false
		case strings.HasPrefix(trimmed, "|"):
			kind := kindRow
			if i+1 < len(lines) && separatorRe.MatchString(strings.TrimSpace(lines[i+1])) {
				kind = kindHeader
			}
			blocks = append(blocks, block{kind: kind, text: trimmed, line: n, section: section})
			open = false
		case itemRe.MatchString(line):
			text := strings.TrimSpace(line[len(itemRe.FindString(line)):])
			blocks = append(blocks, block{kind: kindItem, text: text, line: n, section: section})
			open = true
		case open:
			last := &blocks[len(blocks)-1]
			last.text += " " + trimmed
		default:
			blocks = append(blocks, block{kind: kindParagraph, text: trimmed, line: n, section: section})
			open = true
		}
	}
	return blocks
}

// codeSpans returns, for each byte of text, whether it is between
// backquotes: a span opens with a run of backquotes and closes at the
// next run of the same length.
func codeSpans(text string) []bool {
	in := make([]bool, len(text))
	for i := 0; i < len(text); {
		if text[i] != '`' {
			i++
			continue
		}
		run := 1
		for i+run < len(text) && text[i+run] == '`' {
			run++
		}
		end := -1
		for j := i + run; j < len(text); {
			if text[j] != '`' {
				j++
				continue
			}
			r := 1
			for j+r < len(text) && text[j+r] == '`' {
				r++
			}
			if r == run {
				end = j + r
				break
			}
			j += r
		}
		if end < 0 {
			i += run
			continue
		}
		for k := i; k < end; k++ {
			in[k] = true
		}
		i = end
	}
	return in
}

// A found mark is a mark at its place in the text of a block.
type found struct {
	start, end int
	id, need   string
}

// marksOf returns the marks of a block that are not between backquotes,
// in their order, and the places of the marks "no rule".
func marksOf(b block) ([]found, []int, error) {
	code := codeSpans(b.text)
	var marks []found
	for _, loc := range markRe.FindAllStringIndex(b.text, -1) {
		if code[loc[0]] {
			continue
		}
		m := markFullRe.FindStringSubmatch(b.text[loc[0]:loc[1]])
		if m == nil {
			return nil, nil, errors.New(tagBadMark, "a mark that is not <!--VR-nnnn--> or <!--VR-nnnn need--> with need front, native, "+strings.Join(onProcessors, ", ")+", "+needWindows+", c or both", "line", b.line, "mark", b.text[loc[0]:loc[1]])
		}
		need := m[2]
		if need == "" {
			need = needBoth
		}
		marks = append(marks, found{start: loc[0], end: loc[1], id: m[1], need: need})
	}
	var none []int
	for i := 0; ; {
		j := strings.Index(b.text[i:], noRule)
		if j < 0 {
			break
		}
		if !code[i+j] {
			none = append(none, i+j)
		}
		i += j + len(noRule)
	}
	return marks, none, nil
}

// clean takes the marks out of a piece of text and makes its spaces one.
func clean(text string) string {
	code := codeSpans(text)
	var b strings.Builder
	last := 0
	for _, loc := range markRe.FindAllStringIndex(text, -1) {
		if code[loc[0]] {
			continue
		}
		b.WriteString(text[last:loc[0]])
		last = loc[1]
	}
	b.WriteString(text[last:])
	s := strings.ReplaceAll(b.String(), noRule, "")
	return strings.Join(strings.Fields(s), " ")
}

// sentenceStart returns where the sentence that ends at end starts: behind
// the last full stop, question mark or colon before end that a space
// follows and that is not between backquotes, or behind the mark before
// it, or at the start of the block.
func sentenceStart(text string, code []bool, end, after int) int {
	for i := end - 1; i > after; i-- {
		switch text[i-1] {
		case '.', '?', ':':
			if text[i] == ' ' && !code[i-1] {
				return i
			}
		}
	}
	return after
}

// rowText is the text of a table row: the row without its outer bars.
func rowText(text string) string {
	t := clean(text)
	t = strings.TrimPrefix(t, "|")
	t = strings.TrimSuffix(t, "|")
	return strings.TrimSpace(t)
}

// readSpec returns the rules that the marks of a specification name, in
// the order of the document. A mark that stands twice, a mark without
// text before it and a comment that looks like a mark and is none are
// errors.
func readSpec(doc string) ([]Rule, error) {
	var rules []Rule
	seen := map[string]int{}
	for _, b := range readBlocks(doc) {
		marks, _, err := marksOf(b)
		if err != nil {
			return nil, err
		}
		if b.kind == kindHeader && len(marks) > 0 {
			return nil, errors.New(tagMarkInHeader, "the first row of a table names its columns and has no mark", "line", b.line, "id", marks[0].id)
		}
		if b.kind == kindRow && len(marks) > 1 {
			return nil, errors.New(tagTwoMarksInRow, "a table row has more than one mark", "line", b.line, "id", marks[1].id)
		}
		code := codeSpans(b.text)
		after := 0
		for _, m := range marks {
			var text string
			switch {
			case b.kind == kindRow:
				text = rowText(b.text)
			case b.kind == kindItem && len(marks) == 1 && clean(b.text[m.end:]) == "":
				text = clean(b.text)
			default:
				start := sentenceStart(b.text, code, m.start, after)
				text = clean(b.text[start:m.start])
			}
			after = m.end
			if text == "" {
				return nil, errors.New(tagMarkWithoutText, "a mark has no text before it", "line", b.line, "id", m.id)
			}
			if first, ok := seen[m.id]; ok {
				return nil, errors.New(tagMarkTwice, "a mark stands twice", "id", m.id, "first", first, "line", b.line)
			}
			seen[m.id] = b.line
			rules = append(rules, Rule{ID: m.id, Section: b.section, Need: m.need, State: stateInForce, Text: text, Line: b.line})
		}
	}
	return rules, nil
}

// unmarked returns the list items and table rows of the given chapters
// that have neither a mark nor <!--no rule-->: in a chapter whose rules
// are marked, each says whether it is a rule (step 27.2).
func unmarked(doc string, chapters map[string]bool) ([]block, error) {
	var out []block
	for _, b := range readBlocks(doc) {
		if b.kind != kindItem && b.kind != kindRow {
			continue
		}
		if !chapters[strings.SplitN(b.section, ".", 2)[0]] {
			continue
		}
		marks, none, err := marksOf(b)
		if err != nil {
			return nil, err
		}
		if len(marks) == 0 && len(none) == 0 {
			out = append(out, b)
		}
	}
	return out, nil
}

// idNumber is the number of an identifier, 412 for VR-0412.
func idNumber(id string) int {
	n, err := strconv.Atoi(id[3:])
	if err != nil {
		return 0
	}
	return n
}

const (
	tagBadMark         = "BadMark"
	tagMarkInHeader    = "MarkInHeader"
	tagMarkTwice       = "MarkTwice"
	tagMarkWithoutText = "MarkWithoutText"
	tagTwoMarksInRow   = "TwoMarksInRow"
)
