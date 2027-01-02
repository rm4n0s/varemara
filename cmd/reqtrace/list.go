package main

import (
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/rm4n0s/errors"
)

// idRe is an identifier of a rule of the specification or of a package.
var idRe = regexp.MustCompile(`^V[RL]-[0-9]{4}$`)

// listHeader is the first line of requirements.tsv.
const listHeader = "identifier\tsection\tneed\tstate\ttext"

// statePrefixWithdrawn starts the state of a rule that was taken away:
// "withdrawn 0.13.0".
const statePrefixWithdrawn = "withdrawn "

// readList reads requirements.tsv. An empty text is an empty list.
func readList(text string) ([]Rule, error) {
	var rules []Rule
	for i, line := range strings.Split(text, "\n") {
		if line == "" || (i == 0 && line == listHeader) {
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) != 5 || !idRe.MatchString(f[0]) {
			return nil, errors.New(tagBadListLine, "a line of the list is not identifier, section, need, state and text", "line", i+1)
		}
		// Historical rules keep the backend they originally described.
		retired := f[2] == "native-riscv64" && strings.HasPrefix(f[3], statePrefixWithdrawn)
		if !retired && f[2] != needBoth && !slices.Contains(backends, f[2]) {
			return nil, errors.New(tagBadListLine, "a line of the list has an unknown need", "line", i+1, "need", f[2])
		}
		if f[3] != stateInForce && !strings.HasPrefix(f[3], statePrefixWithdrawn) {
			return nil, errors.New(tagBadListLine, "a line of the list has an unknown state", "line", i+1, "state", f[3])
		}
		rules = append(rules, Rule{ID: f[0], Section: f[1], Need: f[2], State: f[3], Text: f[4]})
	}
	return rules, nil
}

// merge makes the new list: the rules of the specification, and the
// withdrawn rows of the old list as they are. A rule of the old list that
// is in force and has no mark any more, and a withdrawn one whose mark
// stands again, are errors.
func merge(old, spec []Rule) ([]Rule, error) {
	inSpec := map[string]bool{}
	for _, r := range spec {
		inSpec[r.ID] = true
	}
	out := append([]Rule(nil), spec...)
	for _, r := range old {
		withdrawn := strings.HasPrefix(r.State, statePrefixWithdrawn)
		switch {
		case withdrawn && inSpec[r.ID]:
			return nil, errors.New(tagWithdrawnMarkBack, "a withdrawn rule has its mark in the specification again: an identifier is never used again", "id", r.ID)
		case withdrawn:
			out = append(out, r)
		case !inSpec[r.ID]:
			return nil, errors.New(tagRuleGone, "a rule in force is gone from the specification without being withdrawn: write \"withdrawn <version>\" as its state", "id", r.ID)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

// formatList writes the list as requirements.tsv.
func formatList(rules []Rule) string {
	var b strings.Builder
	b.WriteString(listHeader + "\n")
	for _, r := range rules {
		text := strings.ReplaceAll(r.Text, "\t", " ")
		fmt.Fprintf(&b, "%s\t%s\t%s\t%s\t%s\n", r.ID, r.Section, r.Need, r.State, text)
	}
	return b.String()
}

// nextID is the first number of a rule of the specification (VR-) that
// neither the specification nor the list has used.
func nextID(old, spec []Rule) string {
	top := 0
	for _, list := range [][]Rule{old, spec} {
		for _, r := range list {
			if !strings.HasPrefix(r.ID, "VR-") {
				continue
			}
			if n := idNumber(r.ID); n > top {
				top = n
			}
		}
	}
	return fmt.Sprintf("VR-%04d", top+1)
}

const (
	tagBadListLine       = "BadListLine"
	tagRuleGone          = "RuleGone"
	tagWithdrawnMarkBack = "WithdrawnMarkBack"
)
