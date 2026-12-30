package testutil

import (
	"regexp"
	"slices"
	"strings"
)

// The checks of strict C that look for what is not plain C11 (SPEC §22.11, SC-1,
// SC-8 and SC-11): the words of gcc and clang, the preprocessor, and the
// functions of a C library.

// CheckPlain is SC-1, as far as the compilers do not see to it with
// -pedantic-errors: no word that only gcc and clang know, which C11 keeps for
// them with the two "_" at its start, no #pragma, and no setjmp, which C11
// allows in a few places only. A function that a file declares may have such a
// name: the C library and the sanitizers have some.
func CheckPlain(tokens []CToken) []Finding {
	code := codeOf(tokens)
	functions := map[string]bool{}
	var found []Finding
	for _, d := range readTypes(code).declared {
		functions[d.name] = d.function
		if d.function && returnsTwice[d.name] {
			found = append(found, Finding{d.line, d.name + " returns twice"})
		}
	}
	for _, t := range tokens {
		switch {
		case t.Kind == CDirective && directive(t) == "pragma":
			found = append(found, Finding{t.Line, t.Text})
		case t.Kind == CIdent && (strings.HasPrefix(t.Text, "__") && !functions[t.Text] || compilerWords[t.Text]):
			found = append(found, Finding{t.Line, t.Text + " is no word of C11"})
		}
	}
	return found
}

// compilerWords are the words of gcc and clang that do not start with "__".
var compilerWords = map[string]bool{"asm": true, "typeof": true, "_Float16": true, "_Float128": true, "_BitInt": true}

// returnsTwice are the functions that C11 has as the macro setjmp, under the
// names that C libraries give them.
var returnsTwice = map[string]bool{"setjmp": true, "_setjmp": true, "sigsetjmp": true, "__sigsetjmp": true}

// directive returns the word of a line of the preprocessor: "include".
func directive(t CToken) string {
	return directiveWord.FindString(strings.TrimLeft(t.Text, "# \t"))
}

var directiveWord = regexp.MustCompile(`^[a-z]*`)

// strictHeaders are the headers of C11 that strict C includes.
var strictHeaders = []string{"<stdbool.h>", "<stddef.h>", "<stdint.h>", "<stdatomic.h>"}

// CheckPreprocessor is SC-8: the lines of the preprocessor are #line and the
// #include of one of four headers of C11.
func CheckPreprocessor(tokens []CToken) []Finding {
	var found []Finding
	for _, t := range tokens {
		if t.Kind != CDirective {
			continue
		}
		word := directive(t)
		_, header, _ := strings.Cut(t.Text, word)
		if word == "line" || word == "include" && slices.Contains(strictHeaders, strings.TrimSpace(header)) {
			continue
		}
		found = append(found, Finding{t.Line, t.Text})
	}
	return found
}

// A Library says which functions a program may call that its C does not
// define (SC-11).
type Library struct {
	Hosted map[string]bool // those of the C library; none for a freestanding program
	Own    map[string]bool // those that the program itself asks for (//vare:extern)
}

// CheckLibrary is SC-11 for the file with the index of files: every function
// that no file of the program defines is one of lib, or one of the library of
// Varemara (vr_), which is written in C beside it or in assembly, or one of the
// sanitizer that the program is built with.
func CheckLibrary(files []CFile, index int, lib Library) []Finding {
	defined := map[string]bool{}
	if table := files[index].project; table != nil {
		defined = table.defined
	} else {
		for _, f := range files {
			_, names := declarations(f)
			for name, here := range names {
				defined[name] = defined[name] || here
			}
		}
	}
	var found []Finding
	foreign := func(line int, name string) {
		if !defined[name] && !lib.Hosted[name] && !lib.Own[name] &&
			!strings.HasPrefix(name, "vr_") && !strings.HasPrefix(name, "__asan_") && !strings.HasPrefix(name, "__tsan_") {
			found = append(found, Finding{line, name + " is a function that nothing lists"})
		}
	}
	code := codeOf(files[index].Tokens)
	for _, d := range readTypes(code).declared {
		if d.function {
			foreign(d.line, d.name)
		}
	}
	// A function of a header has no declaration in the file.
	for i, t := range code[:max(len(code)-1, 0)] {
		if known := cNames[t.Text]; known != nil && known.kind == cFunction && code[i+1].Text == "(" {
			foreign(t.Line, t.Text)
		}
	}
	return found
}
