package testutil

import (
	"strings"
)

// The checks of strict C that read declarations and calls (SPEC §22.11, SC-9,
// SC-10 and SC-12). Two of them take all files of a program: what one file
// defines may be there for another one.

// A declaration is a function or a variable that a file declares or defines.
type declaration struct {
	name     string // in the C
	link     string // for the linker, when the declaration gives another one
	line     int
	function bool
	static   bool
	defined  bool
}

// CheckResults is SC-10: a statement that is a call, or any other value, stores
// the value or drops it with "(void)".
func CheckResults(tokens []CToken) []Finding {
	return onCode(tokens, func(code []CToken) []Finding { return readTypes(code).dropped })
}

// CheckDeclarations is SC-9 for the file with the index of files: every
// variable of a function has a start value; a function that other files see has
// a prototype before its definition; and what is not static is used by another
// file, or under another name, or is for somebody else: the function main, a
// name that starts with "__", which the C compiler and its libraries call, and
// a function with the comment "exported" beside its prototype
// (//vare:export).
func CheckDeclarations(files []CFile, index int) []Finding {
	exported := map[int]bool{}
	for _, t := range files[index].Tokens {
		if t.Kind == CComment && t.Text == "/* exported */" {
			exported[t.Line] = true
		}
	}
	// The names for the linker that a file wants of somebody: declared and not
	// defined there under the same name.
	wanted := map[string]bool{}
	for i, f := range files {
		for _, last := range []bool{false, true} {
			declared := readTypes(branch(f.Tokens, last)).declared
			defined := map[string]bool{}
			for _, d := range declared {
				defined[d.name] = defined[d.name] || d.defined
			}
			for _, d := range declared {
				if !d.defined && (i != index && !defined[d.name] || d.link != d.name && !defined[d.name]) {
					wanted[d.link] = true
				}
			}
		}
	}
	return onCode(files[index].Tokens, func(code []CToken) []Finding {
		r := readTypes(code)
		found := r.unset
		before := map[string]declaration{}
		definitions := map[string]bool{}
		for _, d := range r.declared {
			first, seen := before[d.name]
			if !seen {
				before[d.name] = d
			}
			if !d.defined {
				continue
			}
			if definitions[d.name] {
				found = append(found, Finding{d.line, d.name + " is defined twice"})
			}
			definitions[d.name] = true
			if d.static || first.static || d.name == "main" {
				continue
			}
			if d.function && !seen {
				found = append(found, Finding{d.line, d.name + " has no prototype"})
			}
			if !wanted[d.link] && !exported[first.line] && !strings.HasPrefix(d.name, "__") {
				found = append(found, Finding{d.line, d.name + " is not static, and no other file uses it"})
			}
		}
		return found
	})
}

// significantC is how many characters of a name with external linkage C11
// promises to tell apart (5.2.4.1).
const significantC = 31

// CheckNames is SC-12 for the file with the index of files: no function and no
// variable of it, static or not, has the same first 31 characters as another
// one of the program.
func CheckNames(files []CFile, index int) []Finding {
	of := map[string]string{} // the name with these first characters
	start := func(name string) string { return name[:min(len(name), significantC)] }
	for _, f := range files {
		for _, d := range readTypes(branch(f.Tokens, false)).declared {
			for _, name := range []string{d.link, d.name} {
				if of[start(name)] == "" || name < of[start(name)] {
					of[start(name)] = name
				}
			}
		}
	}
	return onCode(files[index].Tokens, func(code []CToken) []Finding {
		var found []Finding
		for _, d := range readTypes(code).declared {
			for _, name := range []string{d.link, d.name} {
				if other := of[start(name)]; other != "" && other != name {
					found = append(found, Finding{d.line, name + " starts as " + other})
				}
			}
		}
		return found
	})
}
