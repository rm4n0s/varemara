package main

import (
	"regexp"
	"strings"

	"github.com/rm4n0s/errors"
)

// A package of the library is one rule, VL- and four digits (SPEC §22.2),
// kept in the last column of the table of the packages of std/README.md:
// "`VL-0042`: does what Go's package does, but for what its `PORT.md`
// lists", or for a package that Go does not have "does what SPEC §12
// says". The rules are numbered in the order of the table.

var (
	libraryCellRe    = regexp.MustCompile("^`(VL-[0-9]{4})`: (.+)$")
	librarySectionRe = regexp.MustCompile(`SPEC §([0-9]+(?:\.[0-9]+)*)`)
)

// librarySection is the section of the rule of a package that is a port of
// Go's: the conventions of a port.
const librarySection = "17.1"

// readLibrary returns the rules of the packages of the library, from the
// table of std/README.md whose first row starts with "| Package |" and
// ends with "Rule |". A row of that table without a rule, and a rule that
// stands twice, are errors.
func readLibrary(readme string) ([]Rule, error) {
	var rules []Rule
	seen := map[string]int{}
	inTable := false
	for i, line := range strings.Split(readme, "\n") {
		n := i + 1
		trimmed := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(trimmed, "| Package |") && strings.HasSuffix(trimmed, "| Rule |"):
			inTable = true
			continue
		case !strings.HasPrefix(trimmed, "|"):
			inTable = false
			continue
		case !inTable || separatorRe.MatchString(trimmed):
			continue
		}
		cells := strings.Split(strings.Trim(trimmed, "|"), "|")
		pkg := strings.Trim(strings.TrimSpace(cells[0]), "`")
		m := libraryCellRe.FindStringSubmatch(strings.TrimSpace(cells[len(cells)-1]))
		if m == nil {
			return nil, errors.New(tagLibraryRowWithoutRule, "a row of the table of the packages has no rule `VL-nnnn`: <text> in its last column", "line", n, "package", pkg)
		}
		if first, ok := seen[m[1]]; ok {
			return nil, errors.New(tagMarkTwice, "a rule of a package stands twice", "id", m[1], "first", first, "line", n)
		}
		seen[m[1]] = n
		section := librarySection
		if s := librarySectionRe.FindStringSubmatch(m[2]); s != nil {
			section = s[1]
		}
		rules = append(rules, Rule{ID: m[1], Section: section, Need: needBoth, State: stateInForce, Text: "`" + pkg + "`: " + m[2], Line: n})
	}
	return rules, nil
}

const tagLibraryRowWithoutRule = "LibraryRowWithoutRule"
