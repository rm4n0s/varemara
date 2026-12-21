package testutil

import (
	"slices"
	"strconv"
	"testing"
)

// TestStrictFlowChecks: small pieces of C that keep SC-3, SC-4 and SC-5, and
// each way in which one breaks them, with its line.
func TestStrictFlowChecks(t *testing.T) {
	tests := []struct {
		name  string
		check func([]CToken) []Finding
		src   string
		want  []string // "line: text"
	}{
		{"SC-3: one return at the end", CheckReturns, "int f(int x) {\n    if (x) { x = 1; }\n    return x;\n}\nvoid g(void) { f(1); }\n", nil},
		{"SC-3: two returns", CheckReturns, "int f(int x) {\nif (x) {\nreturn 1;\n}\nreturn x;\n}\n",
			[]string{"3: the return of f is not its last statement", "5: f has another return"}},
		{"SC-3: no return", CheckReturns, "int f(void) { g(); }", []string{"1: f has a result, and no return"}},
		{"SC-3: a return in a void function", CheckReturns, "static void f(void) {\nreturn;\n}", []string{"2: f has no result, and a return"}},
		{"SC-3: a pointer to void is a result", CheckReturns, "void *f(void) { return 0; }\nvoid *g(void) { }", []string{"2: g has a result, and no return"}},
		{"SC-3: a struct and a list are no function", CheckReturns, "struct s { int a; };\nint xs[2] = {1, 2};\nint (*fp)(int);\n", nil},
		{"SC-3: attributes before a function", CheckReturns, "__attribute__((unused)) static inline int f(int (*p)(int)) { return p(1); }", nil},
		{"SC-3: one return in each branch of an #if", CheckReturns, "int f(void) {\n#if A\nreturn 1;\n#else\nreturn 0;\n#endif\n}", nil},
		{"SC-3: a return too many in the last branch", CheckReturns, "int f(void) {\n#if A\ng();\n#elif B\nh();\n#else\nreturn 0;\n#endif\nreturn 1;\n}",
			[]string{"7: the return of f is not its last statement", "9: f has another return"}},
		{"SC-3: a function in a macro", CheckReturns, "\n#define F(N) \\\nint f##N(int x) { \\\nif (x) { return 1; } \\\nreturn 0; }\n",
			[]string{"2: the return of N is not its last statement", "2: N has another return"}},

		{"SC-4: loops that end by their condition", CheckJumps, "void f(void) { while (a) { b(); } do { c(); } while (d); for (;x < 3;) { } }", nil},
		{"SC-4: goto and label", CheckJumps, "void f(void) {\ngoto L;\nL:;\n}", []string{"2: a goto", "3: the label L"}},
		{"SC-4: continue and break", CheckJumps, "void f(void) {\nwhile (a) {\nif (b) { continue; }\nif (c) { break; }\n}\n}",
			[]string{"3: a continue", "4: a break that leaves no switch"}},
		{"SC-4: the break of a switch in a loop", CheckJumps, "void f(void) { while (a) { switch (b) { case 1: if (c) { break; } break; default: break; } } }", nil},
		{"SC-4: the break of a loop in a switch", CheckJumps, "void f(void) { switch (b) { default:\nwhile (a) { break; }\nbreak; } }", []string{"2: a break that leaves no switch"}},
		{"SC-4: a for without a condition", CheckJumps, "void f(void) { for (;;) { } }", []string{"1: a for without a condition"}},
		{"SC-4: a ? b : c and case are no label", CheckJumps, "int f(int x) { switch (x) { case A: break; default: break; } x = a ? b : c; return x; }", nil},

		{"SC-5: braces everywhere", CheckBraces, "void f(void) { if (a) { } else if (b) { } else { } while (c) { } do { } while (d); }", nil},
		{"SC-5: without braces", CheckBraces, "void f(void) {\nif (a) b();\nif (a) { } else\nc();\nwhile (d) e();\nfor (;x;) y();\ndo z(); while (w);\n}",
			[]string{"2: if without braces", "3: else without braces", "5: while without braces", "6: for without braces", "7: do without braces", "7: while without braces"}},
		{"SC-5: a switch as it should be", CheckBraces, "void f(void) { switch (x) { case 1: case 2: a(); break; case 3: { b(); } break; default: c(); break; } }", nil},
		{"SC-5: no default", CheckBraces, "void f(void) {\nswitch (x) { case 1: break; }\n}", []string{"2: a switch without default"}},
		{"SC-5: a case that falls through", CheckBraces, "void f(void) { switch (x) {\ncase 1: a();\ncase 2: b(); break;\ndefault: c(); } }",
			[]string{"3: the case before this one does not end with break", "4: the last case does not end with break"}},
		{"a comment and a string are no code", CheckJumps, "/* goto L; */ const char *s = \"goto\"; // continue\n", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens, err := TokenizeC("a.c", []byte(tt.src))
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, f := range tt.check(tokens) {
				got = append(got, strconv.Itoa(f.Line)+": "+f.Text)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("got  %q\nwant %q", got, tt.want)
			}
		})
	}
}
