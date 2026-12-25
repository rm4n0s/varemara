package c

import (
	"fmt"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/check/lowered"
)

const dataTypes = `type Context size 8 align 8 builtin {
	route ptr at 0
}
type Pair size 16 align 8 {
	a int64 at 0
	b int32 at 8
}
type Odd size 16 align 8 {
	a int64 at 0
	n Nothing at 8
	b int32 at 8
}
type Two size 40 align 8 {
	p Pair at 0
	q Pair at 16
	r int64 at 32
}
type Nothing size 0 align 1 {
}
`

// withVariables makes a lowered program with these constant bytes and variables,
// and the C file with the types that they need and these definitions.
func withVariables(t *testing.T, globals, definitions string) (*lowered.Program, string) {
	t.Helper()
	low := "varemara lowered 2\nfile 1 \"x\"\n" + dataTypes + globals +
		"func @runtime_check \"runtime.check\" (%ctx *Context, %kind int32, %a int64, %b int64, %c int64) void\n" +
		"func @callee \"callee\" (%ctx *Context) void\ncheck @runtime_check\n"
	count := func(word string) int { return strings.Count("\n"+low, "\n"+word+" ") }
	low += fmt.Sprintf("end %d %d %d %d\n", count("type"), count("data"), count("global"), count("func"))
	p, err := lowered.Read([]byte(low))
	if err != nil {
		appErr, _ := errors.FromError(err)
		t.Fatalf("%v: %v\n%s", err, appErr.Metadata, low)
	}
	w := &writer{done: map[string]bool{}}
	w.typ(p.Struct("Context").Type)
	for _, g := range p.Globals {
		w.typ(g.Type)
	}
	return p, head + w.names.String() + w.structs.String() +
		"static _Noreturn void vr_panic(vr_ctx *ctx, int32_t kind, int64_t a, int64_t b, int64_t c);\n" +
		"void runtime_check(vr_ctx *ctx, int32_t kind, int64_t a, int64_t b, int64_t c);\nvoid callee(vr_ctx *ctx);\n" +
		strings.Replace(panicText, "CHECK", "runtime_check", 1) + "\n" + definitions
}

// TestStartValues compares the start values of variables, one program for each
// case, and the names that variables have in C.
// covers c: VR-1996
func TestStartValues(t *testing.T) {
	for _, c := range []struct {
		name, low, c string
		want         string // what the report says, or "" when all is shown
	}{
		{"a number", "global @x int64 = 5\n", "static int64_t x = INT64_C(5);\n", ""},
		{"another number", "global @x int64 = 5\n", "static int64_t x = INT64_C(6);\n", "x: line 0: has 6 as a int64_t, and the lowered form 5"},
		{"a number of another type", "global @x int64 = 5\n", "static int64_t x = (int32_t)5;\n", "x: line 0: has 5 as a int32_t, and the lowered form 5"},
		{"a variable of another type", "global @x int64 = 5\n", "static uint64_t x = UINT64_C(5);\n", "x: line 0: the C has the type uint64_t, and the lowered form int64"},
		{"no number", "global @x int64\n", "static int64_t x = INT64_C(0);\n", ""},
		{"a number for zeros", "global @x int64\n", "static int64_t x = INT64_C(1);\n", "x: line 0: has 1 as a int64_t, and the lowered form 0"},
		{"zero", "global @x int64 = zero(int64)\n", "static int64_t x = INT64_C(0);\n", ""},
		{"the address of a variable as another one", "global @x int64\nglobal @y *int64 = &@x\n", "static int64_t x = INT64_C(0);\nstatic int64_t *y = (uint64_t *)&x;\n", "y: line 1: has &x as a uint64_t *, and the lowered form &x"},
		{"a list for a number", "global @x int64 = 5\n", "static int64_t x = {5};\n", "x: line 0: a list stands for a int64"},
		{"a string for a number", "global @x int64 = 5\n", "static int64_t x = \"a\";\n", "x: line 0: a list stands for a int64"},
		{"a float", "global @x float32 = 1.5:float32\n", "static float x = 0x1.8p+00f;\n", ""},
		{"a null", "global @x ptr = nil:ptr\n", "static void *x = NULL;\n", ""},
		{"a null for a number", "global @x int64\n", "static int64_t x = NULL;\n", "x: line 0: has 0 as a the type of NULL, and the lowered form 0"},
		{"a function", "global @x func(*Context) void = fn(@callee)\n", "static vr_fn_1 x = callee;\n", ""},
		{"another function", "global @x func(*Context) void = fn(@callee)\n", "static vr_fn_1 x = runtime_check;\n", "x: line 0: has &runtime_check as a function, and the lowered form &callee"},
		{"no function by a pointer", "global @x func(*Context) void\n", "static vr_fn_1 x = (void *)NULL;\n", "x: line 0: has 0 as a void *, and the lowered form 0"},
		{"no function", "global @x func(*Context) void\n", "static vr_fn_1 x = NULL;\n", ""},
		{"the highest bit of an address", "global @x uint64\n", "static uint64_t x = vr_shr_u64((uint64_t)(uintptr_t)&x, UINT64_C(63));\n", "x: line 0: has (&x >> 63) as a uint64_t, and the lowered form 0"},
		{"a cast that cuts an address", "global @x int64\nglobal @y *int64 = &@x\n", "static int64_t x = INT64_C(0);\nstatic int64_t *y = (int64_t *)(uintptr_t)(uint32_t)(uintptr_t)&x;\n", "y: line 1: has low32(&x) as a int64_t *, and the lowered form &x"},
		{"a function for a number", "global @x uint64 = 5:uint64\n", "static uint64_t x = callee;\n", "x: line 0: has &callee as a function, and the lowered form 5"},
		{"the address of another variable", "global @x int64\nglobal @y *int64 = &@x\n", "static int64_t x = INT64_C(0);\nstatic int64_t *y = &x;\n", ""},
		{"the address of itself", "global @x *int64 = &@y\nglobal @y int64\n", "static int64_t y;\nstatic int64_t *x = &x;\nstatic int64_t y = INT64_C(0);\n", "x: line 1: has &x as a int64_t **, and the lowered form &y"},
		{"the value of another variable", "global @x int64\nglobal @y int64\n", "static int64_t x = INT64_C(0);\nstatic int64_t y = x;\n", "y: line 1: has mem64[&x] as a int64_t, and the lowered form 0"},
		{"a read of another variable that changes nothing", "global @x int64\nglobal @y int64\n", "static int64_t x = INT64_C(0);\nstatic int64_t y = vr_and_s64(x, INT64_C(0));\n", "y: line 1: reads a variable"},
		{"a read-only number", "global @x int64 readonly = 5\n", "static const int64_t x = INT64_C(5);\n", ""},
		{"a read-only number that is not constant", "global @x int64 readonly = 5\n", "static int64_t x = INT64_C(5);\n", ""},
		{"a number that may change and is constant", "global @x int64 = 5\n", "static const int64_t x = INT64_C(5);\n", "x: line 0: x is constant, and the program may write to it"},

		{"a struct", "global @x Pair = list(Pair, 5, 6:int32)\n", "static Pair x = {INT64_C(5), (int32_t)6};\n", ""},
		{"a struct with its second field missing", "global @x Pair = list(Pair, 5, 6:int32)\n", "static Pair x = {INT64_C(5)};\n", "x: line 0: has no value for b, and the lowered form has one"},
		{"a struct whose second field is zero", "global @x Pair = list(Pair, 5, zero(int32))\n", "static Pair x = {INT64_C(5)};\n", ""},
		{"a struct whose second field is not there", "global @x Pair = list(Pair, 5, _)\n", "static Pair x = {INT64_C(5), (int32_t)0};\n", ""},
		{"a struct whose second field is not zero", "global @x Pair = list(Pair, 5, _)\n", "static Pair x = {INT64_C(5), (int32_t)1};\n", "x: line 0: has 1 as a int32_t, and the lowered form 0"},
		{"a struct with a value too many", "global @x Pair = list(Pair, 5, 6:int32)\n", "static Pair x = {INT64_C(5), (int32_t)6, (int32_t)7};\n", "x: line 0: has a value for more fields than there are"},
		{"a struct of zeros", "global @x Pair\n", "static Pair x = {0};\n", ""},
		{"a struct of a zero with a type", "global @x Pair\n", "static Pair x = {INT64_C(0)};\n", ""},
		{"a struct of a one", "global @x Pair\n", "static Pair x = {1};\n", "x: line 0: has 1 as a int32_t, and the lowered form 0"},
		{"zeros for a struct", "global @x Pair = list(Pair, 5, 6:int32)\n", "static Pair x = {0};\n", "x: line 0: has zeros, and the lowered form a value"},
		{"zeros for a list of zeros", "global @x Pair = zero(Pair)\n", "static Pair x = {0};\n", ""},
		{"zeros of a type", "global @x Pair\n", "static Pair x = (Pair){0};\n", ""},
		{"a number for a struct", "global @x Pair\n", "static Pair x = INT64_C(0);\n", "x: line 0: a value stands for a Pair"},
		{"a string for a struct", "global @x Pair\n", "static Pair x = \"\";\n", "x: line 0: a value stands for a Pair"},
		{"a struct with a field of nothing", "global @x Odd = list(Odd, 5, zero(Nothing), 6:int32)\n", "static Odd x = {INT64_C(5), (int32_t)6};\n", ""},
		{"structs in a struct", "global @x Two = list(Two, list(Pair, 1, 2:int32), list(Pair, 3, 4:int32), 5)\n", "static Two x = {{INT64_C(1), (int32_t)2}, {INT64_C(3), (int32_t)4}, INT64_C(5)};\n", ""},
		{"a list of zeros in a struct", "global @x Two = list(Two, list(Pair, _, _), list(Pair, 3, 4:int32), 5)\n", "static Two x = {{INT64_C(0), (int32_t)0}, {INT64_C(3), (int32_t)4}, INT64_C(5)};\n", ""},
		{"structs in a struct on lines of their own", "global @x Two = list(Two, list(Pair, 1, 2:int32), list(Pair, 3, 4:int32), 5)\n", "static Two x = {\n{INT64_C(1), (int32_t)2},\n{INT64_C(3), (int32_t)5},\nINT64_C(5)};\n", "x: line 2: has 5 as a int32_t, and the lowered form 4"},
		{"a zero for a struct in a struct", "global @x Two = list(Two, zero(Pair), list(Pair, 3, 4:int32), 5)\n", "static Two x = {{0}, {INT64_C(3), (int32_t)4}, INT64_C(5)};\n", ""},
		{"no value for a struct of zeros at the end", "global @x Two = list(Two, list(Pair, 1, 2:int32), list(Pair, _, zero(int32)), _)\n", "static Two x = {{INT64_C(1), (int32_t)2}};\n", ""},
		{"no value for a struct at the end", "global @x Two = list(Two, list(Pair, 1, 2:int32), list(Pair, _, 7:int32), _)\n", "static Two x = {{INT64_C(1), (int32_t)2}};\n", "x: line 0: has no value for q, and the lowered form has one"},

		{"an array", "global @x [3]int64 = list([3]int64, 5, 6, 7)\n", "static vr_array_1 x = {{INT64_C(5), INT64_C(6), INT64_C(7)}};\n", ""},
		{"an array without its own list", "global @x [3]int64 = list([3]int64, 5, 6, 7)\n", "static vr_array_1 x = {INT64_C(5), INT64_C(6), INT64_C(7)};\n", "x: line 0: an array has no list of its own"},
		{"an array with one value and no list", "global @x [3]int64 = list([3]int64, 5, _, _)\n", "static vr_array_1 x = {INT64_C(5)};\n", "x: line 0: an array has no list of its own"},
		{"an array of too many", "global @x [3]int64 = list([3]int64, 5, 6, 7)\n", "static vr_array_1 x = {{INT64_C(5), INT64_C(6), INT64_C(7), INT64_C(0)}};\n", "x: line 0: has 4 elements"},
		{"an array of too few", "global @x [3]int64 = list([3]int64, 5, 6, 7)\n", "static vr_array_1 x = {{INT64_C(5), INT64_C(6)}};\n", "x: line 0: has no element 2, and the lowered form a value"},
		{"an array of too few with zeros", "global @x [3]int64 = list([3]int64, 5, _, zero(int64))\n", "static vr_array_1 x = {{INT64_C(5)}};\n", ""},
		{"an array of zeros", "global @x [3]int64\n", "static vr_array_1 x = {0};\n", ""},
		{"an array of zeros in a list", "global @x [3]int64\n", "static vr_array_1 x = {{INT64_C(0)}};\n", ""},
		{"an array without elements", "global @x [0]int64 = list([0]int64)\n", "static vr_array_1 x = {0};\n", ""},
		{"zeros for an array of one byte", "global @x [1]bool = list([1]bool, true)\n", "static vr_array_1 x = {0};\n", "x: line 0: has zeros, and the lowered form a value"},
		{"an array with another element", "global @x [3]int64 = list([3]int64, 5, 6, 7)\n", "static vr_array_1 x = {{INT64_C(5), INT64_C(7), INT64_C(6)}};\n", "x: line 0: has 7 as a int64_t, and the lowered form 6"},

		{"bytes", "data @d \"abc\"\n", "static const uint8_t d[4] = \"abc\";\n", ""},
		{"no bytes", "data @d \"\"\n", "static const uint8_t d[1] = \"\";\n", ""},
		{"bytes as numbers", "data @d \"ab\\xff\"\n", "static const uint8_t d[4] = {(uint8_t)97, (uint8_t)98, (uint8_t)255};\n", ""},
		{"bytes as numbers, and one of them another one", "data @d \"ab\"\n", "static const uint8_t d[3] = {(uint8_t)97, (uint8_t)99};\n", `d: line 0: has "ac" in 3 bytes, and the lowered form "ab" and a 0`},
		{"bytes as numbers that are too large", "data @d \"ab\"\n", "static const uint8_t d[3] = {(uint8_t)97, (uint8_t)354};\n", "d: line 0: d is no array of bytes"},
		{"bytes as numbers without a type", "data @d \"ab\"\n", "static const uint8_t d[3] = {97, 98};\n", "d: line 0: d is no array of bytes"},
		{"bytes as numbers with a sign", "data @d \"ab\"\n", "static const uint8_t d[3] = {(int8_t)97, (int8_t)98};\n", "d: line 0: d is no array of bytes"},
		{"bytes as other values", "data @d \"ab\"\n", "static const uint8_t d[3] = {(uint8_t)97, (uint8_t)d};\n", "d: line 0: d is no array of bytes"},
		{"bytes in a list", "data @d \"ab\"\n", "static const uint8_t d[3] = {{(uint8_t)97}, (uint8_t)98};\n", "d: line 0: d is no array of bytes"},
		{"other bytes", "data @d \"abc\"\n", "static const uint8_t d[4] = \"abd\";\n", `d: line 0: has "abd" in 4 bytes, and the lowered form "abc" and a 0`},
		{"bytes without their zero", "data @d \"abc\"\n", "static const uint8_t d[3] = \"abc\";\n", `d: line 0: has "abc" in 3 bytes, and the lowered form "abc" and a 0`},
		{"bytes with a sign", "data @d \"abc\"\n", "static const int8_t d[4] = \"abc\";\n", "d: line 0: d is no array of bytes"},
		{"bytes behind a pointer", "data @d \"abc\"\n", "static const uint8_t *d = \"abc\";\n", "d: line 0: d is no array of bytes"},

		{"a variable with another name", "global @x int64\n", "static int64_t y = INT64_C(0);\n", ""},
		{"a variable missing", "global @x int64\nglobal @y int64\n", "static int64_t x = INT64_C(0);\n", "the file has no variable for y"},
		{"a variable too many", "global @x int64\n", "static int64_t x = INT64_C(0);\nstatic int64_t y = INT64_C(0);\n", "line 1: the lowered form has no variable for y"},
		{"one name twice", "global @x int64\nglobal @y int64\n", "static int64_t x = INT64_C(0);\nstatic int64_t x = INT64_C(0);\n", "line 1: two things have the name x"},
		{"the name of a function", "global @x int64\n", "static int64_t callee = INT64_C(0);\n", "line 0: two things have the name callee"},
		{"a variable for everybody", "global @x int64\n", "int64_t x = INT64_C(0);\n", "line 0: other files can use x"},
		{"a declaration first", "global @x int64 = 5\n", "static int64_t x;\nstatic int64_t x = INT64_C(5);\n", ""},
		{"a declaration alone", "global @x int64\n", "static int64_t x;\n", "the file has no variable for x; line 0: x has no value"},
		{"two declarations", "global @x int64\n", "static int64_t x;\nstatic int64_t x;\nstatic int64_t x = INT64_C(0);\n", "line 1: x is declared twice"},
		{"a declaration of another type", "global @x int64\n", "static uint64_t x;\nstatic int64_t x = INT64_C(0);\n", "line 1: x was declared with another type"},
		{"a declaration for everybody", "global @x int64\n", "int64_t x;\nstatic int64_t x = INT64_C(0);\n", "line 1: x was declared with another type"},
		{"a declaration that is constant", "global @x int64\n", "static const int64_t x;\nstatic int64_t x = INT64_C(0);\n", "line 1: x was declared with another type"},

		{"a value of C", "global @x int32 readonly extern \"VALUE\"\n", "extern const int32_t VALUE;\n", ""},
		{"a value of C of another type", "global @x int32 readonly extern \"VALUE\"\n", "extern const uint32_t VALUE;\n", "VALUE: the C has the type uint32_t, and the lowered form int32"},
		{"a value of C with another name", "global @x int32 readonly extern \"VALUE\"\n", "extern const int32_t OTHER;\n", "line 0: OTHER stands where the lowered form has VALUE"},
		{"a value of C that is a variable", "global @x int32 readonly extern \"VALUE\"\n", "static int32_t VALUE = (int32_t)0;\n", "line 0: VALUE stands where the lowered form has VALUE"},
		{"a variable that is a value of C", "global @x int32\n", "extern const int32_t x;\n", "line 0: x stands where the lowered form has x"},

		{"more names", "global @x int64 name \"one\" name \"two\" endname \"three\"\n", "int64_t x = INT64_C(0);\n__asm__(\".globl one\\012\\011.set one, x\");\n__asm__(\".globl two\\012\\011.set two, x\");\n__asm__(\".globl three\\012\\011.set three, x + 8\");\n", ""},
		{"more names in another order", "global @x int64 name \"one\" name \"two\"\n", "int64_t x = INT64_C(0);\n__asm__(\".globl two\\012\\011.set two, x\");\n__asm__(\".globl one\\012\\011.set one, x\");\n",
			`line 0: the other names of x are given by [".globl two\n\t.set two, x" ".globl one\n\t.set one, x"], and the lowered form wants [".globl one\n\t.set one, x" ".globl two\n\t.set two, x"]`},
		{"more names of a static variable", "global @x int64 name \"one\"\n", "static int64_t x = INT64_C(0);\n__asm__(\".globl one\\012\\011.set one, x\");\n", "line 0: a C compiler may leave out x, which others find by another name"},
		{"more names that nobody wants", "global @x int64\n", "static int64_t x = INT64_C(0);\n__asm__(\".globl one\\012\\011.set one, x\");\n", `line 0: the other names of x are given by [".globl one\n\t.set one, x"], and the lowered form wants []`},
	} {
		t.Run(c.name, func(t *testing.T) {
			p, text := withVariables(t, c.low, c.c)
			r, err := Check(p, text)
			if err != nil {
				appErr, _ := errors.FromError(err)
				t.Fatalf("%v: %v", err, appErr.Metadata)
			}
			var said []string
			for _, x := range r.Tables {
				if x.Shown != (x.Why == "") {
					t.Errorf("the table is %+v", x)
				}
				if !x.Shown {
					said = append(said, x.Name+": "+x.Why)
				}
			}
			said = append(said, r.Problems...)
			first := strings.Count(text[:len(text)-len(c.c)], "\n") + 1
			got := relative(t, strings.Join(said, "; "), first)
			if got != c.want {
				t.Errorf("\n got %s\nwant %s", got, c.want)
			}
			if (c.want == "") != r.Shown() {
				t.Errorf("the file is shown: %t", r.Shown())
			}
		})
	}
}

// TestWritten reads the numbers that stand for constant bytes.
func TestWritten(t *testing.T) {
	number := func(k kind, bits uint64) *initial {
		return &initial{value: &expr{op: castExpr, typ: &ctype{kind: k}, x: &expr{op: numberExpr, bits: bits}}}
	}
	text := "a\x00"
	for _, c := range []struct {
		v    *initial
		want string // or - for what is none
	}{
		{&initial{bytes: &text}, "a\x00"}, {&initial{}, ""},
		{&initial{list: []*initial{number(u8Kind, 0), number(u8Kind, 97), number(u8Kind, 255)}}, "\x00a\xff"},
		{&initial{list: []*initial{number(u8Kind, 97), number(u8Kind, 256)}}, "-"}, {&initial{list: []*initial{number(s8Kind, 97)}}, "-"},
		{&initial{list: []*initial{{value: &expr{op: numberExpr, bits: 97, typ: &ctype{kind: u8Kind}}}}}, "-"},
		{&initial{list: []*initial{{value: &expr{op: castExpr, typ: &ctype{kind: u8Kind}, x: &expr{op: negExpr}}}}}, "-"},
		{&initial{list: []*initial{{list: []*initial{number(u8Kind, 97)}}}}, "-"},
	} {
		got, ok := written(c.v)
		if ok != (c.want != "-") || ok && got != c.want {
			t.Errorf("%q %t, want %q", got, ok, c.want)
		}
	}
}
