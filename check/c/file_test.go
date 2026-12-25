package c

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/check/lowered"
)

// dump writes a parsed file with everything that the parser found: each thing with
// its line.
func dump(f *file) string {
	var b strings.Builder
	line := func(at int, format string, args ...any) {
		fmt.Fprintf(&b, "%d "+format+"\n", append([]any{at}, args...)...)
	}
	for _, name := range slices.Sorted(maps.Keys(f.structs)) {
		s := f.structs[name]
		text := ""
		for _, x := range s.fields {
			text += fmt.Sprintf(" %s:%s", x.name, dumpType(x.typ))
			if x.align != 0 {
				text += fmt.Sprintf("/%d", x.align)
			}
			if at, ok := s.offsets[x.name]; ok {
				text += fmt.Sprintf("@%d", at)
			}
		}
		if s.packed {
			text += " packed"
		}
		if s.layout {
			text += fmt.Sprintf(" size %d align %d", s.size, s.align)
		}
		line(s.line, "struct %s%s", s.name, text)
	}
	for _, name := range slices.Sorted(maps.Keys(f.functions)) {
		s := f.functions[name]
		line(0, "typedef %s%s", name, dumpSignature(s))
	}
	for _, p := range f.prototypes {
		line(p.line, "%s", dumpPrototype(p))
	}
	for _, v := range f.variables {
		text := ""
		if v.static {
			text += "static "
		}
		if v.extern {
			text += "extern "
		}
		if v.constant {
			text += "const "
		}
		text += dumpType(v.typ) + " " + v.name
		if v.value != nil {
			text += " = " + dumpInitial(v.value)
		}
		if len(v.more) > 0 {
			text += fmt.Sprintf(" asm %q", v.more)
		}
		line(v.line, "%s", text)
	}
	for _, x := range f.bodies {
		line(x.line, "%s {", dumpPrototype(&x.prototype))
		for _, v := range x.locals {
			line(v.line, "  var %s %s = %s", dumpType(v.typ), v.name, dumpExpr(v.value))
		}
		dumpStatements(line, "  ", x.body)
		if x.result != "" {
			line(0, "  return %s", x.result)
		}
	}
	for _, x := range f.parts {
		var words []string
		for _, t := range x.tokens {
			words = append(words, t.text)
		}
		line(x.line, "part %s %t: %s", x.name, x.definition, strings.Join(words, " "))
	}
	return b.String()
}

func dumpType(t *ctype) string {
	if t.kind == arrayKind {
		return fmt.Sprintf("%s[%d]", dumpType(t.elem), t.count)
	}
	return t.String()
}

func dumpSignature(s *signature) string {
	var list []string
	for i, p := range s.params {
		x := dumpType(p)
		if i < len(s.names) {
			x += " " + s.names[i]
		}
		list = append(list, x)
	}
	if s.variadic {
		list = append(list, "...")
	}
	return "(" + strings.Join(list, ", ") + ") " + dumpType(s.result)
}

func dumpPrototype(p *prototype) string {
	text := ""
	if p.static {
		text += "static "
	}
	if p.noReturn {
		text += "noreturn "
	}
	return text + p.name + dumpSignature(&p.signature)
}

func dumpInitial(v *initial) string {
	switch {
	case v.bytes != nil:
		return fmt.Sprintf("%d:%q", v.line, *v.bytes)
	case v.value != nil:
		return dumpExpr(v.value)
	}
	var list []string
	for _, x := range v.list {
		list = append(list, dumpInitial(x))
	}
	return fmt.Sprintf("%d:{%s}", v.line, strings.Join(list, ", "))
}

func dumpExpr(e *expr) string {
	if e == nil {
		return "-"
	}
	name := []string{"name", "number", "neg", "zero", "cast", "address", "deref", "field", "index", "sum", "nil", "call"}[e.op]
	text := fmt.Sprintf("%d:%s", e.line, name)
	if e.typ != nil {
		text += "<" + dumpType(e.typ) + ">"
	}
	if e.text != "" {
		text += " " + e.text
	}
	if e.op == numberExpr {
		text += fmt.Sprintf(" %#x", e.bits)
	}
	for _, x := range append([]*expr{e.x, e.y}, e.args...) {
		if x != nil {
			text += " " + dumpExpr(x)
		}
	}
	return "(" + text + ")"
}

func dumpStatements(line func(at int, format string, args ...any), in string, list []*stmt) {
	for _, s := range list {
		text := []string{"assign", "value", "if", "while", "block"}[s.op]
		if s.asks {
			text += " unset " + strings.Join(s.flags, ",")
		}
		if s.place != nil {
			text += " " + dumpExpr(s.place)
		}
		if s.value != nil {
			text += " " + dumpExpr(s.value)
		}
		if s.local != nil {
			text += fmt.Sprintf(" with %d:%s %s = %s", s.local.line, dumpType(s.local.typ), s.local.name, dumpExpr(s.local.value))
		}
		line(s.line, "%s%s", in, text)
		dumpStatements(line, in+"  ", s.body)
		if s.hasElse {
			line(0, "%selse", in)
			dumpStatements(line, in+"  ", s.other)
		}
	}
}

// parsed is a file, or the error for it with everything that it knows.
func parsed(text, sanitizer string) string {
	list, err := lex(text, 1)
	var f *file
	if err == nil {
		f, err = parse(list, sanitizer, 8)
	}
	if err == nil {
		return dump(f)
	}
	appErr, ok := errors.FromError(err)
	if !ok {
		return fmt.Sprintf("no error of ours: %v", err)
	}
	s := fmt.Sprintf("error in line %v: %v", appErr.Metadata["line"], err)
	if found, ok := appErr.Metadata["found"]; ok {
		s += fmt.Sprintf(": found %q", found)
	}
	return s + "\n"
}

// TestFile parses small files, and compares what comes out with what is written
// here: the first number of a line is the one of the source, or 0 for what has none.
// covers c: VR-1964
func TestFile(t *testing.T) {
	const pair = "typedef struct Pair Pair;\nstruct Pair { int64_t a; int32_t b; };\n"
	const panics = "static _Noreturn void vr_panic(void) {\n}\n"
	for _, c := range []struct{ name, text, want string }{
		{"nothing", "", ""},
		{"a prototype", "\nint64_t f(int64_t a, void *b);", `2 f(int64_t a, void * b) int64_t
`},
		{"a prototype without parameters", "static void f(void);", `1 static f() void
`},
		{"a prototype of any number of parameters", "_Noreturn void f(uint8_t *a, ...);", `1 noreturn f(uint8_t * a, ...) void
`},
		{"only any number of parameters", "void f(...);", `error in line 1: expected a type: found "..."
`},
		{"a function type", "typedef bool (*fn)(void *, float, double);\ntypedef void (*none)(void);\nfn f(none x);", `0 typedef fn(void *, float, double) bool
0 typedef none() void
3 f(none x) fn
`},
		{"a function type twice", "typedef void (*fn)(void);\ntypedef void (*fn)(void);", `error in line 2: a name has two types: found "fn"
`},
		{"a struct", pair + "_Static_assert(sizeof(Pair) == 16 && _Alignof(Pair) == 8 && offsetof(Pair, a) == 0 && offsetof(Pair, b) == 8, \"x\");", `2 struct Pair a:int64_t@0 b:int32_t@8 size 16 align 8
`},
		{"a struct without a layout", pair, `2 struct Pair a:int64_t b:int32_t
`},
		{"a packed struct", "typedef struct P P;\n\nstruct __attribute__((packed)) P { _Alignas(4) uint8_t a[3]; P *next; };", `3 struct P a:uint8_t[3]/4 next:P * packed
`},
		{"a struct without a name", "struct P { int64_t a; };", `error in line 1: a struct has no typedef, or two bodies: found "P"
`},
		{"a struct twice", pair + "struct Pair { int64_t a; };", `error in line 3: a struct has no typedef, or two bodies: found "Pair"
`},
		{"a struct with the name of a function type", "typedef void (*fn)(void);\nstruct fn { int64_t a; };", `error in line 2: a struct has no typedef, or two bodies: found "fn"
`},
		{"a struct with another name", "typedef struct Pair Other;", `error in line 1: a type has two names, or a name two types: found "Pair"
`},
		{"a struct named twice", "typedef struct Pair Pair;\ntypedef struct Pair Pair;", `error in line 2: a type has two names, or a name two types: found "Pair"
`},
		{"two fields of one name", "typedef struct P P;\nstruct P { int64_t a; int32_t a; };", `error in line 2: two fields have one name: found "a"
`},
		{"a layout without its text", pair + "_Static_assert(sizeof(Pair) == 16 && _Alignof(Pair) == 8, 5);", `error in line 3: expected a string: found "5"
`},
		{"a layout of another struct", pair + "_Static_assert(sizeof(Other) == 16 && _Alignof(Pair) == 8, \"\");", `error in line 3: expected "Pair": found "Other"
`},

		{"variables", "static const uint8_t a[4] = \"abc\";\nstatic int64_t b;\nextern const int32_t c;\nint64_t d = INT64_C(5);\n", `1 static const uint8_t[4] a = 1:"abc"
2 static int64_t b
3 extern const int32_t c
4 int64_t d = (4:number<int64_t> 0x5)
`},
		{"a variable with lines of assembly", "int64_t d = INT64_C(5);\n__asm__(\"one\");\n__asm__(\"two\");", `1 int64_t d = (1:number<int64_t> 0x5) asm ["one" "two"]
`},
		{"a line of assembly without a text", "int64_t d = INT64_C(5);\n__asm__(one);", `error in line 2: expected a string: found "one"
`},
		{"a list", pair + "Pair p = {INT64_C(1), {(int32_t)2, \"x\"},\n(int32_t)3};", `2 struct Pair a:int64_t b:int32_t
3 Pair p = 3:{(3:number<int64_t> 0x1), 3:{(3:cast<int32_t> (3:number<int32_t> 0x2)), 3:"x"}, (4:cast<int32_t> (4:number<int32_t> 0x3))}
`},
		{"a static and extern variable", "static extern int64_t a;", `error in line 1: a variable has a word that the grammar does not have: found "a"
`},
		{"a variable that does not come back", "_Noreturn int64_t a;", `error in line 1: a variable has a word that the grammar does not have: found "a"
`},
		{"an extern function", "extern void f(void);", `error in line 1: a function has a word that the grammar does not have: found "f"
`},
		{"a constant function", "const int64_t f(void);", `error in line 1: a function has a word that the grammar does not have: found "f"
`},
		{"the largest array", "int64_t a[9223372036854775807];", `1 int64_t[9223372036854775807] a
`},
		{"an array of an unknown number", "int64_t a[x];", `error in line 1: expected a number: found "x"
`},
		{"an array of a number that is too large", "int64_t a[9223372036854775808];", `error in line 1: expected a number: found "9223372036854775808"
`},

		{"types", "void f(int64_t volatile *a, _Atomic(int64_t) *b, int64_t *volatile c, void **d);", `1 f(int64_t volatile * a, _Atomic(int64_t) * b, int64_t * volatile c, void ** d) void
`},
		{"an atomic pointer", "void f(_Atomic(int64_t *) a);", `1 f(_Atomic(int64_t *) a) void
`},
		{"no type", "void f(x a);", `error in line 1: expected a type: found "x"
`},
		{"a type that is a number", "5 a;", `error in line 1: expected a type: found "5"
`},

		{"a prototype behind a variable", "int64_t a = INT64_C(0);\nvoid f(void);", `error in line 2: a part of the file stands behind one that comes after it: found ""
`},
		{"a type behind a struct", pair + "typedef struct Other Other;", `error in line 3: a part of the file stands behind one that comes after it: found "typedef"
`},
		{"a variable behind a function", "void f(void) {\n}\nint64_t a;", `error in line 3: a part of the file stands behind one that comes after it: found ";"
`},
		{"variables behind the panic", panics + "int64_t a;", `3 int64_t a
1 static noreturn vr_panic() void {
`},
		{"a prototype behind the panic", panics + "void f(void);", `3 f() void
1 static noreturn vr_panic() void {
`},
		{"a type behind the panic", panics + "typedef struct P P;", `error in line 3: a part of the file stands behind one that comes after it: found "typedef"
`},

		{"a function", "static int64_t f(int64_t a, bool b) {\n    int64_t c = INT64_C(0);\n    Pair p = {0};\n    c = a;\n    return c;\n}", `error in line 3: expected ";": found "p"
`},
		{"a function with variables", pair + "static int64_t f(int64_t a, bool b) {\n    int64_t c = INT64_C(0);\n    Pair p = {0};\n    volatile bool q = false;\n    bool volatile r = false;\n    c = a;\n    return c;\n}", `2 struct Pair a:int64_t b:int32_t
3 static f(int64_t a, bool b) int64_t {
4   var int64_t c = (4:number<int64_t> 0x0)
5   var Pair p = (5:zero<Pair>)
6   var bool volatile q = (6:number<bool> 0x0)
7   var bool volatile r = (7:number<bool> 0x0)
8   assign (8:name c) (8:name a)
0   return c
`},
		{"a variable that starts as another number", pair + "void f(void) {\n    Pair p = {1};\n}", `error in line 4: expected 0: found "1"
`},
		{"a function without its end", "void f(void) {\n", `error in line 2: expected a name: found ""
`},
		{"a return of a value", "int64_t f(int64_t a) {\n    return INT64_C(5);\n}", `error in line 2: expected a name: found "INT64_C"
`},
		{"a return without a semicolon", "int64_t f(int64_t a) {\n    return a\n}", `error in line 3: expected ";": found "}"
`},
		{"two parameters of one name", "void f(int64_t a, bool a) {\n}", `error in line 1: two variables of a function have one name: found "a"
`},
		{"a variable with the name of a parameter", "void f(int64_t a) {\n    bool a = false;\n}", `error in line 2: two variables of a function have one name: found "a"
`},
		{"a variable with the name of a type", pair + "void f(int64_t Pair) {\n    Pair = INT64_C(1);\n}\nvoid g(Pair x) {\n}", `2 struct Pair a:int64_t b:int32_t
3 f(int64_t Pair) void {
4   assign (4:name Pair) (4:number<int64_t> 0x1)
6 g(Pair x) void {
`},
		{"a variable of a block with the name of a type", pair + "void f(void) {\n    {\n        int64_t Pair = INT64_C(1);\n    }\n    {\n        Pair q = {0};\n    }\n}", `2 struct Pair a:int64_t b:int32_t
3 f() void {
4   block with 5:int64_t Pair = (5:number<int64_t> 0x1)
7   block with 8:Pair q = (8:zero<Pair>)
`},

		{"ifs", "void f(bool a) {\n    if (a) {\n        a = false;\n    }\n    if (a) {\n    } else {\n        a = true;\n    }\n}", `1 f(bool a) void {
2   if (2:name a)
3     assign (3:name a) (3:number<bool> 0x0)
5   if (5:name a)
0   else
7     assign (7:name a) (7:number<bool> 0x1)
`},
		{"questions for flags", "void f(bool a, bool b) {\n    if (!(a)) {\n        a = false;\n    }\n    while (!(a || b)) {\n    }\n    while (true) {\n    }\n}", `1 f(bool a, bool b) void {
2   if unset a
3     assign (3:name a) (3:number<bool> 0x0)
5   while unset a,b
7   while
`},
		{"an else if", "void f(bool a) {\n    if (a) {\n    } else if (a) {\n    }\n}", `error in line 3: expected "{": found "if"
`},
		{"a while with a condition", "void f(bool a) {\n    while (a) {\n    }\n}", `error in line 2: expected "!": found "a"
`},
		{"blocks", "void f(bool a) {\n    {\n        bool c = false;\n        c = a;\n    }\n    {\n        bool c = false;\n    }\n    {\n    }\n}", `1 f(bool a) void {
2   block with 3:bool c = (3:number<bool> 0x0)
4     assign (4:name c) (4:name a)
6   block with 7:bool c = (7:number<bool> 0x0)
9   block
`},
		{"two variables in a block", "void f(bool a) {\n    {\n        bool c = false;\n        bool d = false;\n    }\n}", `error in line 4: expected ";": found "d"
`},
		{"a volatile variable in a block", "void f(bool a) {\n    {\n        volatile bool c = false;\n    }\n}", `error in line 3: expected a name: found "volatile"
`},
		{"statements", "void f(int64_t *a) {\n    *a = INT64_C(1);\n    g(a);\n    (void)g();\n    (g)(a, a);\n}", `1 f(int64_t * a) void {
2   assign (2:deref (2:name a)) (2:number<int64_t> 0x1)
3   value (3:call (3:name g) (3:name a))
4   value (4:cast<void> (4:call (4:name g)))
5   value (5:call (5:name g) (5:name a) (5:name a))
`},
		{"a call with a comma too many", "void f(int64_t *a) {\n    g(a,);\n}", `error in line 2: expected a name: found ")"
`},

		{"expressions", "void f(int64_t *a) {\n    a = &(*a).b[1].c;\n    a = (int64_t *)a + -5;\n    a = (Pair *)a;\n}", `error in line 4: expected ")": found "*"
`},
		{"expressions with a type", pair + "void f(int64_t *a) {\n    a = (Pair *)&(*a).b[1].c;\n    a = (int64_t *)a +\n    -5;\n    a = (Pair){0};\n    a = ((a));\n}", `2 struct Pair a:int64_t b:int32_t
3 f(int64_t * a) void {
4   assign (4:name a) (4:cast<Pair *> (4:address (4:field c (4:index (4:field b (4:deref (4:name a))) (4:number<int32_t> 0x1)))))
5   assign (5:name a) (5:sum (5:cast<int64_t *> (5:name a)) (6:neg (6:number<int32_t> 0x5)))
7   assign (7:name a) (7:zero<Pair>)
8   assign (8:name a) (8:name a)
`},
		{"zeros of another number", pair + "void f(int64_t *a) {\n    a = (Pair){1};\n}", `error in line 4: expected 0: found "1"
`},
		{"three parts of a sum", "void f(int64_t *a) {\n    a = a + a + a;\n}", `error in line 2: expected ";": found "+"
`},
		{"an index of a sum", "void f(int64_t *a) {\n    a = a[a + a](a);\n}", `1 f(int64_t * a) void {
2   assign (2:name a) (2:call (2:index (2:name a) (2:sum (2:name a) (2:name a))) (2:name a))
`},
		{"a field that is a number", "void f(int64_t *a) {\n    a = a.5;\n}", `error in line 2: expected a name: found "5"
`},
		{"a parenthesis without its end", "void f(int64_t *a) {\n    a = (a;\n}", `error in line 2: expected ")": found ";"
`},

		{"numbers", "void f(int64_t a) {\n    a = 0;\n    a = 2147483647;\n    a = 2147483648;\n    a = 9223372036854775807;\n    a = INT64_C(9223372036854775807);\n    a = UINT64_C(18446744073709551615);\n    a = UINT64_C(0xff);\n    a = INT64_C(0);\n    a = INT64_MIN;\n    a = true;\n    a = false;\n    a = NULL;\n}", `1 f(int64_t a) void {
2   assign (2:name a) (2:number<int32_t> 0x0)
3   assign (3:name a) (3:number<int32_t> 0x7fffffff)
4   assign (4:name a) (4:number<int64_t> 0x80000000)
5   assign (5:name a) (5:number<int64_t> 0x7fffffffffffffff)
6   assign (6:name a) (6:number<int64_t> 0x7fffffffffffffff)
7   assign (7:name a) (7:number<uint64_t> 0xffffffffffffffff)
8   assign (8:name a) (8:number<uint64_t> 0xff)
9   assign (9:name a) (9:number<int64_t> 0x0)
10   assign (10:name a) (10:number<int64_t> 0x8000000000000000)
11   assign (11:name a) (11:number<bool> 0x1)
12   assign (12:name a) (12:number<bool> 0x0)
13   assign (13:name a) (13:number<the type of NULL> 0x0)
`},
		{"floats", "void f(double a) {\n    a = 0x1.8p+01;\n    a = 0x1.8p-01f;\n    a = 0x0p+00;\n    a = 0x1.fffffep+127f;\n}", `1 f(double a) void {
2   assign (2:name a) (2:number<double> 0x4008000000000000)
3   assign (3:name a) (3:number<float> 0x3f400000)
4   assign (4:name a) (4:number<double> 0x0)
5   assign (5:name a) (5:number<float> 0x7f7fffff)
`},
		{"a float32 that is none", "void f(float a) {\n    a = 0x1.ffffffp+00f;\n}", `error in line 2: a float is not one of its type: found "0x1.ffffffp+00f"
`},
		{"a float that is too large", "void f(double a) {\n    a = 0x1p+1024;\n}", `error in line 2: a float is not one of its type: found "0x1p+1024"
`},
		{"a float in decimal digits", "void f(double a) {\n    a = 1.5;\n}", `error in line 2: a number without a type does not fit into a long: found "1.5"
`},
		{"a long that is too large", "void f(int64_t a) {\n    a = 9223372036854775808;\n}", `error in line 2: a number without a type does not fit into a long: found "9223372036854775808"
`},
		{"an octal long", "void f(int64_t a) {\n    a = 05;\n}", `error in line 2: a number without a type does not fit into a long: found "05"
`},
		{"a hexadecimal long", "void f(int64_t a) {\n    a = 0x5;\n}", `error in line 2: a number without a type does not fit into a long: found "0x5"
`},
		{"a constant with a letter", "void f(int64_t a) {\n    a = INT64_C(5u);\n}", `error in line 2: a number does not fit into its type: found "5u"
`},
		{"a constant that is no number", "void f(int64_t a) {\n    a = INT64_C(a);\n}", `error in line 2: a number does not fit into its type: found "a"
`},
		{"a constant without a sign that is too large", "void f(int64_t a) {\n    a = UINT64_C(18446744073709551616);\n}", `error in line 2: a number does not fit into its type: found "18446744073709551616"
`},
		{"an octal constant", "void f(int64_t a) {\n    a = UINT64_C(010);\n}", `error in line 2: a number does not fit into its type: found "010"
`},
		{"a string for a sign", "void f(int64_t a) {\n    a = INT64_C\"(\"5);\n}", `error in line 2: expected "(": found "("
`},
		{"a string in a function", "void f(uint8_t *a) {\n    a = \"x\";\n}", `error in line 2: expected a name: found "x"
`},
		{"a constant without its end", "void f(int64_t a) {\n    a = INT64_C(5;\n}", `error in line 2: expected ")": found ";"
`},

		{"a part", panics + "int main(int argc, char **argv) {\n    if (argc) { x(); }\n    return 0;\n}\n", `1 static noreturn vr_panic() void {
3 part main true: int main ( int argc , char * * argv ) { if ( argc ) { x ( ) ; } return 0 ; }
`},
		{"two parts", panics + "static void vr_rcall_0(void) {\n}\nint main(void) {\n}\n", `1 static noreturn vr_panic() void {
3 part vr_rcall_0 true: static void vr_rcall_0 ( void ) { }
5 part main true: int main ( void ) { }
`},
		{"the prototype of a part behind the functions", "void f(void) {\n}\nvoid vr_thread_main(void *arg);\nvoid vr_thread_main(void *arg) {\n}\n", `1 f() void {
3 part vr_thread_main false: void vr_thread_main ( void * arg ) ;
4 part vr_thread_main true: void vr_thread_main ( void * arg ) { }
`},
		{"the prototype of a part in front of the functions", "void vr_asan_poison(void *arg);\n", `1 vr_asan_poison(void * arg) void
`},
		{"a part whose name stands alone in its line", "int\nmain\n(\nvoid) {\n}\n", `2 part main true: int main ( void ) { }
`},
		{"a parenthesis alone", "(", `error in line 1: expected a type: found "("
`},
		{"a variable with the name of a part, behind the functions", panics + "static int64_t main = INT64_C(1);\nint main(void) {\n}\n", `3 static int64_t main = (3:number<int64_t> 0x1)
1 static noreturn vr_panic() void {
4 part main true: int main ( void ) { }
`},
		{"a variable with the name of a part, behind a function", "void f(void) {\n}\nstatic int64_t main = INT64_C(1);\n", `error in line 3: a part of the file stands behind one that comes after it: found "="
`},
		{"a part with a string for its parenthesis", "int64_t main\"(\" ;", `error in line 1: expected ";": found "("
`},
		{"a part without its end", "void f(void) {\n}\nvoid vr_thread_main(void *arg) {\n", `error in line 4: expected a name: found ""
`},
		{"a function behind a part", "int main(void) {\n}\nvoid f(void) {\n}\n", `error in line 3: a part of the file stands behind one that comes after it: found "{"
`},
		{"a part whose text has a string with a sign", "int main(void) {\n    puts(\"}\");\n    x = 5;\n}\n", `1 part main true: int main ( void ) { puts ( } ) ; x = 5 ; }
`},
		{"the name of a part without parentheses", "int64_t main;\n", `1 int64_t main
`},
		{"the name of a part behind another sign", "int64_t f(main);\n", `error in line 1: expected a type: found "main"
`},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := parsed(c.text, ""); got != c.want {
				t.Errorf("the file\n%s\nis\n%s", c.text, got)
			}
		})
	}
}

// TestPartsOfSanitizers takes the functions of a sanitizer for parts only in a build
// with that one.
func TestPartsOfSanitizers(t *testing.T) {
	for _, c := range []struct {
		name, sanitizer string
		is              bool
	}{
		{"main", "", true}, {"vr_reflect_call", "", true}, {"vr_rcall_12", "", true}, {"vr_asan_install", "", true}, {"vr_asan_poison", "", true},
		{"vr_asan_unpoison", "", true}, {"vr_asan_active", "", true}, {"vr_thread_main", "", true}, {"vr_panic", "", false}, {"vr_asan_report", "", false},
		{"vr_asan_report", lowered.SanitizeAddress, true}, {"vr_asan_report", lowered.SanitizeThread, false},
		{"__asan_default_options", lowered.SanitizeAddress, true}, {"__tsan_default_options", lowered.SanitizeAddress, false}, {"__tsan_default_options", lowered.SanitizeThread, true},
		{"main", lowered.SanitizeThread, true},
	} {
		if got := isPart(c.name, c.sanitizer); got != c.is {
			t.Errorf("%s with %q is a part: %t", c.name, c.sanitizer, got)
		}
	}
}

// TestLex takes texts apart into tokens, each with its line.
func TestLex(t *testing.T) {
	for _, c := range []struct{ text, want string }{
		{"", "1:0:"},
		{"a b1 _c\n\n12 0x1.8p+01f 1e5 5u", "1:1:a 1:1:b1 1:1:_c 3:2:12 3:2:0x1.8p+01f 3:2:1e5 3:2:5u 3:0:"},
		{"1+2", "1:2:1 1:4:+ 1:2:2 1:0:"},
		{"1p-2", "1:2:1p-2 1:0:"},
		{"1P+2-3", "1:2:1P+2 1:4:- 1:2:3 1:0:"},
		{"... == || && ( ) { } [ ] ; , * & = . + - ! : ? < > | ~ / % ^", "1:4:... 1:4:== 1:4:|| 1:4:&& 1:4:( 1:4:) 1:4:{ 1:4:} 1:4:[ 1:4:] 1:4:; 1:4:, 1:4:* 1:4:& 1:4:= 1:4:. 1:4:+ 1:4:- 1:4:! 1:4:: 1:4:? 1:4:< 1:4:> 1:4:| 1:4:~ 1:4:/ 1:4:% 1:4:^ 1:0:"},
		{"a/* x\ny */b\n/**/c", "1:1:a 2:1:b 3:1:c 3:0:"},
		{"/*/ a */ b", "1:1:b 1:0:"},
		{"/* a */\nb", "2:1:b 2:0:"},
		{"/* a */ #line 5\nb", "2:1:b 2:0:"},
		{"\x80", "1:1:\x80 1:0:"},
		{"#line 5 xab\"", "error in line 1: the grammar has no \"#\" here"},
		{`"\1`, "error in line 1: a string has something that the grammar does not have"},
		{`"\12`, "error in line 1: a string has something that the grammar does not have"},
		{`"\"`, "error in line 1: a string has something that the grammar does not have"},
		{"a\tb", "1:1:a 1:1:b 1:0:"},
		{"#line 5 \"x\"\na\n  #line 7\nb\n#line 8", "2:1:a 4:1:b 5:0:"},
		{`"a\"\\\?\0\12\1234\377"`, "1:3:a\"\\?\x00\nS4\xff 1:0:"},
		{`"\1!\7"`, "1:3:\x01!\a 1:0:"},
		{"\"a\"b", "1:3:a 1:1:b 1:0:"},
		{"\u03b8x", "1:1:\u03b8x 1:0:"},
		{"\n/* a", "error in line 2: a comment does not end"},
		{"\n\"a", "error in line 2: a string has something that the grammar does not have"},
		{"\"a\nb\"", "error in line 1: a string has something that the grammar does not have"},
		{"\"a??b\"", "error in line 1: a string has something that the grammar does not have"},
		{"\"a?b?\"", "1:3:a?b? 1:0:"},
		{`"\n"`, "error in line 1: a string has something that the grammar does not have"},
		{`"\8"`, "error in line 1: a string has something that the grammar does not have"},
		{`"\400"`, "error in line 1: a string has something that the grammar does not have"},
		{`"\`, "error in line 1: a string has something that the grammar does not have"},
		{"a #line 5", "error in line 1: the grammar has no \"#\" here"},
		{"\n#line 5x", "error in line 2: the grammar has no \"#\" here"},
		{"#line ", "error in line 1: the grammar has no \"#\" here"},
		{"#line 5 \"x\" y", "error in line 1: the grammar has no \"#\" here"},
		{"#line 5 x", "error in line 1: the grammar has no \"#\" here"},
		{"#pragma once", "error in line 1: the grammar has no \"#\" here"},
		{"a\n@", "error in line 2: the grammar has no \"@\" here"},
		{"a\r", "error in line 1: the grammar has no \"\\r\" here"},
	} {
		list, err := lex(c.text, 1)
		var words []string
		for _, x := range list {
			words = append(words, fmt.Sprintf("%d:%d:%s", x.line, x.kind, x.text))
		}
		got := strings.Join(words, " ")
		if err != nil {
			appErr, ok := errors.FromError(err)
			if !ok {
				t.Fatalf("expected *errors.Error, got %T", err)
			}
			got = fmt.Sprintf("error in line %v: %v", appErr.Metadata["line"], err)
		}
		if got != c.want {
			t.Errorf("%q is\n%s, want\n%s", c.text, got, c.want)
		}
	}
}
