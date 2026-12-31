package c

import (
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/check/lowered"
)

// TestNotInSubset gives C that the grammar of SHAPES-c.md does not have.
func TestNotInSubset(t *testing.T) {
	around, list := blocks(t)
	var b block
	for _, x := range list {
		if x.name == "returnEarly" {
			b = x
		}
	}
	p, text := whole(t, around, b)
	line := func(s string) int { return strings.Count(text[:strings.LastIndex(text, s)], "\n") + 1 }
	for _, c := range []struct{ name, old, now, route, found string }{
		{"another head", "/* Arithmetic on signed", "/* Mathematics on signed", "Check->load.NotInSubset", ""},
		{"a goto", "        done = true;\n    } else", "        goto end;\n    } else", "parser.name.NotInSubset", "goto"},
		{"a for", "    if (b) {", "    for (;;) {", "parser.name.NotInSubset", "for"},
		{"a do", "    if (b) {", "    do {", "parser.name.NotInSubset", "do"},
		{"an operator", "number = x;", "number = x - 1;", "parser.want.NotInSubset", "-"},
		{"a product", "number = x;", "number = x * x;", "parser.want.NotInSubset", "*"},
		{"an increment", "number = x;", "number++;", "parser.primary->parser.name.NotInSubset", "+"},
		{"a compound assignment", "number = x;", "number += x;", "parser.primary->parser.name.NotInSubset", "="},
		{"two assignments", "number = x;", "number = pair.a = x;", "parser.want.NotInSubset", "="},
		{"a conditional", "number = x;", "number = b ? x : x;", "parser.want.NotInSubset", "?"},
		{"an int", "number = x;", "int y = 1;", "parser.name.NotInSubset", "int"},
		{"a declaration in the middle", "number = x;", "int64_t y = x;", "parser.statement->parser.want.NotInSubset", "y"},
		{"a macro", "    if (b) {", "#define b true\n    if (b) {", "lex.NotInSubset", ""},
		{"an include", "static int64_t returnEarly(bool b, int64_t x) {", "#include <math.h>\nstatic int64_t returnEarly(bool b, int64_t x) {", "lex.NotInSubset", ""},
		{"a character", "number = x;", "number = 'x';", "lex.NotInSubset", ""},
		{"a comment without an end", "number = x;", "number = x; /* and", "lex.NotInSubset", ""},
		{"a string with an escape", "\"text\"", "\"te\\nt\"", "lex.NotInSubset", ""},
		{"an octal number", "INT64_C(2)", "INT64_C(02)", "parser.digits.NotInSubset", "02"},
		{"a number that is too large", "INT64_C(2)", "INT64_C(9223372036854775808)", "parser.digits.NotInSubset", "9223372036854775808"},
		{"a static variable of a function", "    bool done = false;", "    static bool done = false;", "parser.name.NotInSubset", "static"},
		{"two variables with one name", "    bool done = false;", "    bool done = false;\n    bool x = false;", "parser.hide.NotInSubset", "x"},
		{"a variable without a value", "    bool done = false;", "    bool done;", "parser.local->parser.want.NotInSubset", ";"},
		{"a return in the middle", "        done = true;\n    } else", "        return x;\n    } else", "parser.want.NotInSubset", "return"},
		{"an inline function", "static int64_t returnEarly(bool b, int64_t x) {", "static inline int64_t returnEarly(bool b, int64_t x) {", "parser.typ.NotInSubset", "inline"},
		{"a type behind the functions", "static int64_t returnEarly(bool b, int64_t x) {", "typedef struct Late Late;\nstatic int64_t returnEarly(bool b, int64_t x) {", "parser.come.NotInSubset", "typedef"},
		{"a union with a struct typedef", "struct Pair {", "union Pair {", "parser.structure.NotInSubset", "Pair"},
	} {
		t.Run(c.name, func(t *testing.T) {
			i := strings.LastIndex(text, c.old)
			if i < 0 {
				t.Fatalf("the C has no %q", c.old)
			}
			_, err := Check(p, text[:i]+c.now+text[i+len(c.old):])
			if err == nil {
				t.Fatal("no error")
			}
			appErr, ok := errors.FromError(err)
			if !ok {
				t.Fatalf("expected *errors.Error, got %T", err)
			}
			if !appErr.HasRoute(c.route) {
				t.Errorf("unexpected failure path: %s: %v %v", appErr.Route(), err, appErr.Metadata)
			}
			if at := line(c.old); appErr.Metadata["line"].(int) < at || appErr.Metadata["line"].(int) > at+4 {
				t.Errorf("the line is %v, and the change is in line %d", appErr.Metadata["line"], at)
			}
			if found, _ := appErr.Metadata["found"].(string); found != c.found {
				t.Errorf("found %q", found)
			}
		})
	}
}

// TestNoFile reads a C file that is not there.
func TestNoFile(t *testing.T) {
	_, err := ReadFile(&lowered.Program{}, "/nowhere/program.c")
	appErr, ok := errors.FromError(err)
	if !ok {
		t.Fatalf("expected *errors.Error, got %T", err)
	}
	if !appErr.HasRoute("ReadFile.FileUnreadable") {
		t.Errorf("unexpected failure path: %s", appErr.Route())
	}
}

// TestWrongHead gives a file that does not start with the text that every file starts
// with: the line is the one of the first other byte.
// covers c: VR-1964
func TestWrongHead(t *testing.T) {
	lines := strings.SplitAfter(head, "\n")
	three := strings.Join(lines[:3], "")
	for _, c := range []struct {
		name, text string
		line       int
	}{
		{"nothing", "", 1},
		{"one byte", head[:1], 1},
		{"another first byte", "x" + head[1:], 1},
		{"an empty line in front", "\n" + head, 1},
		{"three lines", three, 4},
		{"three lines and another one", three + "x\n" + head[len(three):], 4},
		{"a line that is cut off", three[:len(three)-1], 3},
		{"all but the last byte", head[:len(head)-1], strings.Count(head[:len(head)-1], "\n") + 1},
	} {
		p, err := Check(&lowered.Program{}, c.text)
		appErr, ok := errors.FromError(err)
		if !ok || p != nil {
			t.Errorf("%s: a report, or no error of ours: %v", c.name, err)
			continue
		}
		if !appErr.HasRoute("Check->load.NotInSubset") || appErr.Metadata["line"] != c.line {
			t.Errorf("%s: %s %v, want the line %d", c.name, appErr.Route(), appErr.Metadata, c.line)
		}
	}
}

// TestNoType leaves out the type inside of another one: what is said is the first
// mistake, and nothing asks for the type that is not there.
// covers: VR-1983
func TestNoType(t *testing.T) {
	for _, c := range []struct{ text, route, found string }{
		{"_Atomic(5) x;\n", "parser.typ->parser.typ.NotInSubset", "5"},
		{"_Atomic(_Atomic()) x;\n", "parser.typ->parser.typ->parser.typ.NotInSubset", ")"},
		{"5 x;\n", "parser.typ.NotInSubset", "5"},
	} {
		p, err := Check(&lowered.Program{}, head+c.text)
		appErr, ok := errors.FromError(err)
		if !ok || p != nil {
			t.Errorf("%s: a report, or no error of ours: %v", c.text, err)
			continue
		}
		if !appErr.HasRoute(c.route) || appErr.Metadata["found"] != c.found {
			t.Errorf("%s: %s %v", c.text, appErr.Route(), appErr.Metadata)
		}
	}
}
