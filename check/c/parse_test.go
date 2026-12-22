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
		{"a union", "struct Pair {", "union Pair {", "parser.typ.NotInSubset", "union"},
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
