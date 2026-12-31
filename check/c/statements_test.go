package c

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"
)

// A codeCase is a block of the document with its C, or its lowered form, changed at
// one place; or, without the name of one, a function f of its own.
type codeCase struct {
	name  string
	block string
	low   [2]string
	c     [2]string
	want  string // "shown", or the line of the function, from 0, and the reason
}

// verdicts compares the function of each case.
func verdicts(t *testing.T, cases []codeCase) {
	t.Helper()
	around, list := blocks(t)
	for _, c := range cases {
		b := block{"f", c.low[1], c.c[1]}
		if c.block != "" {
			i := slices.IndexFunc(list, func(b block) bool { return b.name == c.block })
			if i < 0 {
				t.Fatalf("the document has no block %s", c.block)
			}
			b = list[i]
			for _, x := range []struct {
				text *string
				by   [2]string
			}{{&b.low, c.low}, {&b.c, c.c}} {
				if x.by[0] == "" {
					continue
				}
				if n := strings.Count(*x.text, x.by[0]); n != 1 {
					t.Fatalf("%s: the block has %q %d times:\n%s", c.name, x.by[0], n, *x.text)
				}
				*x.text = strings.Replace(*x.text, x.by[0], x.by[1], 1)
			}
		}
		var got string
		if !t.Run(c.name, func(t *testing.T) { got = verdictOf(t, around, b) }) {
			continue
		}
		if got != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.name, got, c.want)
		}
	}
}

func verdictOf(t *testing.T, around string, b block) string {
	t.Helper()
	low, text := whole(t, around, b)
	r, err := Check(low, text)
	if err != nil {
		appErr, _ := errors.FromError(err)
		t.Fatalf("%s: %v: %v\n%s", b.name, err, appErr.Metadata, b.c)
	}
	v := r.Functions[len(r.Functions)-1]
	if v.Shown {
		if v.Why != "" || v.Line != 0 || v.Taken {
			t.Errorf("%s is shown, and has the verdict %+v", b.name, v)
		}
		return "shown"
	}
	first := strings.Count(text[:strings.LastIndex(text, b.c)], "\n") + 1
	why := relative(t, strings.Join(append([]string{v.Why}, r.Problems...), "; "), first)
	if v.Line == 0 {
		return "-: " + why
	}
	return fmt.Sprintf("%d: %s", v.Line-first, why)
}

// relative counts the lines in a text from the first one of what the test wrote.
func relative(t *testing.T, text string, first int) string {
	t.Helper()
	return regexp.MustCompile(`\bline \d+`).ReplaceAllStringFunc(text, func(s string) string {
		n, err := strconv.Atoi(strings.TrimPrefix(s, "line "))
		if err != nil {
			t.Fatal(err)
		}
		return fmt.Sprintf("line %d", n-first)
	})
}

// f is a function with the parameters b, x and p, its variable t, and these
// statements.
func f(low, c string) (l, cc [2]string) {
	l[1] = "func @f \"f\" (%b bool, %x int64, %p *int64) void {\n\tvar %t int64\n" + low + "}\n"
	cc[1] = "static void f(bool b, int64_t x, int64_t *p) {\n    int64_t t = INT64_C(0);\n" + c + "}\n"
	return l, cc
}

// sumLow gives the second of two parameters, and sumC is the C for it, with the second parameter,
// the first variable, and what is returned.
const sumLow = "func @f \"f\" (%x int64, %y int64) int64 {\n\treturn %y\n}\n"

func sumC(parameter, variable, value string) string {
	return "static int64_t f(int64_t x, " + parameter + ") {\n    " + variable + ";\n    int64_t result = INT64_C(0);\n    bool done = false;\n    result = " + value + ";\n    done = true;\n    return result;\n}\n"
}

// TestVariables changes the variables of a function, the result and the flags.
// covers c: VR-1996
func TestVariables(t *testing.T) {
	none := [2]string{}
	verdicts(t, []codeCase{
		{"a parameter that is copied", "", [2]string{"", sumLow}, [2]string{"", sumC("int64_t vr_p1", "int64_t y = vr_p1", "y")}, "shown"},
		{"a parameter that is copied, and used where it was passed", "", [2]string{"", sumLow}, [2]string{"", sumC("int64_t vr_p1", "int64_t y = vr_p1", "vr_p1")}, "4: the C has no variable vr_p1"},
		{"a copy of another parameter", "", [2]string{"", sumLow}, [2]string{"", sumC("int64_t vr_p1", "int64_t y = x", "y")}, "1: the variable y does not start as zero"},
		{"a copy of a parameter with the number of another one", "", [2]string{"", sumLow}, [2]string{"", sumC("int64_t vr_p0", "int64_t y = vr_p0", "y")}, "1: the variable y does not start as zero"},
		{"a copy of another type", "", [2]string{"", sumLow}, [2]string{"", sumC("int64_t vr_p1", "uint64_t y = vr_p1", "y")}, "1: the variable y is a copy of a parameter of another type"},
		{"a variable that is not zero", "variables", none, [2]string{"b = INT64_C(0)", "b = INT64_C(1)"}, "2: the variable b does not start as zero"},
		{"a variable of another type", "variables", none, [2]string{"int64_t b = INT64_C(0)", "uint64_t b = UINT64_C(0)"}, "2: the variable b: the C has the type uint64_t, and the lowered form int64"},
		{"a variable with a zero of another type", "variables", none, [2]string{"b = INT64_C(0)", "b = UINT64_C(0)"}, "2: the variable b does not start as zero"},
		{"a struct with a zero of another type", "variables", none, [2]string{"Pair c = {0}", "Pair c = (Large){0}"}, "3: the variable c does not start as zero"},
		{"a struct that starts as another one", "structBehindTwo", none, [2]string{"Pair result = {0}", "Pair result = p"}, "1: the variable result does not start as zero"},
		{"a variable missing", "variables", none, [2]string{"    int8_t a = (int8_t)0;\n", ""}, "1: the variable b: the C has the type int64_t, and the lowered form int8"},
		{"all variables missing", "variables", [2]string{"\treturn\n", ""}, [2]string{"    int8_t a = (int8_t)0;\n    int64_t b = INT64_C(0);\n    Pair c = {0};\n    vr_array_3 d = {0};\n    bool done = false;\n    done = true;\n", ""}, "0: the function has 0 variables, and in the lowered form 4"},
		{"a variable too many", "variables", none, [2]string{"    bool done", "    int64_t more = INT64_C(0);\n    bool done"}, "5: the lowered form has no variable for more"},
		{"a flag that nobody uses", "variables", none, [2]string{"    bool done", "    bool more = false;\n    bool done"}, "shown"},
		{"a flag that is set at the start", "variables", none, [2]string{"done = false", "done = true"}, "5: the variable done does not start as zero"},
		{"a volatile flag", "variables", none, [2]string{"    bool done", "    bool volatile done"}, "shown"},
		{"a volatile variable", "variables", none, [2]string{"    int64_t b", "    int64_t volatile b"}, "shown"},
		{"a null for a function", "variablesOfAllKinds", none, none, "shown"},
		{"a null for a number", "variablesOfAllKinds", none, [2]string{"uint64_t b = UINT64_C(0)", "uint64_t b = NULL"}, "2: the variable b does not start as zero"},
		{"a result of another type", "add", none, [2]string{"int64_t result = INT64_C(0)", "uint64_t result = UINT64_C(0)"}, "1: the variable result: the C has the type uint64_t, and the lowered form int64"},
		{"a volatile result", "add", none, [2]string{"int64_t result", "int64_t volatile result"}, "shown"},
		{"a parameter as the result", "add", none, [2]string{"return result;", "return x;"}, "1: the lowered form has no variable for result"},
		{"no result", "add", none, [2]string{"    return result;\n", ""}, "1: the lowered form has no variable for result"},
		{"a result that nobody wants", "ifOnly", none, [2]string{"    if (b) {\n        number = INT64_C(1);\n    } else {\n    }\n", "    bool more = false;\n    if (b) {\n        number = INT64_C(1);\n    } else {\n    }\n    return more;\n"}, "1: the variable more: the C has the type bool, and the lowered form void"},
		{"a flag as the result", "ifOnly", none, [2]string{"    if (b) {\n        number = INT64_C(1);\n    } else {\n    }\n", "    if (b) {\n        number = INT64_C(1);\n    } else {\n    }\n    return b;\n"}, "0: the function gives b, which is not its result"},
		{"a function for everybody", "add", none, [2]string{"static ", ""}, "-: the names of the C file are not those of the lowered form; line -9: add can be called from outside, or cannot, and the lowered form says otherwise"},
		{"an exported function", "add", [2]string{") int64 {", ") int64 export \"add\" {"}, [2]string{"static ", ""}, "shown"},
		{"an exported function that is static", "add", [2]string{") int64 {", ") int64 export \"add\" {"}, none, "-: the names of the C file are not those of the lowered form; line -9: add can be called from outside, or cannot, and the lowered form says otherwise"},
		{"a parameter of another type", "add", none, [2]string{"int64_t y)", "uint64_t y)"}, "0: the C has the type uint64_t, and the lowered form int64"},
		{"a parameter too many", "add", none, [2]string{"int64_t y)", "int64_t y, bool z)"}, "0: the function of C has 3 parameters, and the one of the lowered form 2"},
		{"a variable that starts with a read", "", [2]string{"", "func @f \"f\" (%p *int64) void {\n\tvar %t int64\n}\n"}, [2]string{"", "static void f(int64_t *p) {\n    int64_t t = vr_and_s64((*p), INT64_C(0));\n}\n"}, "1: the variable t starts with what is read from memory"},
		{"a variable that starts with one read", "", [2]string{"", "func @f \"f\" () void {\n\tvar %t int64\n}\n"}, [2]string{"", "static void f(void) {\n    int64_t t = vr_and_s64(number, INT64_C(0));\n}\n"}, "1: the variable t starts with what is read from memory"},
		{"a volatile variable that is read", "", [2]string{"", "func @f \"f\" (%p *int64) void {\n\tvar %t int64\n\t(*%p) = %t\n}\n"}, [2]string{"", "static void f(int64_t *p) {\n    int64_t volatile t = INT64_C(0);\n    (*p) = t;\n}\n"}, "shown"},
		{"a volatile variable that is assigned", "", [2]string{"", "func @f \"f\" (%p *int64) void {\n\tvar %t int64\n\t%t = 7\n\t(*%p) = %t\n}\n"}, [2]string{"", "static void f(int64_t *p) {\n    int64_t volatile t = INT64_C(0);\n    t = INT64_C(7);\n    (*p) = t;\n}\n"}, "shown"},
		{"a function that gives a number and never ends", "", [2]string{"", "func @f \"f\" () int64 {\n\tloop A {\n\t}\n}\n"}, [2]string{"", "static int64_t f(void) {\n    while (true) {\n    }\n}\n"}, "1: the function ends without its result, or with one that it does not have"},
		{"a function that gives a number and ends", "", [2]string{"", "func @f \"f\" () int64 {\n\tloop A {\n\t}\n}\n"}, [2]string{"", "static int64_t f(void) {\n    int64_t result = INT64_C(0);\n    while (true) {\n    }\n    return result;\n}\n"}, "shown"},
		{"a lowered form that does not fit its types", "add", [2]string{"(%x + %y)", "((%x + %y) == 1)"}, none, "0: the lowered form does not fit its types: the result is of the type bool, and not int64"},
	})
}

// TestValues changes expressions.
// covers c: VR-1996
func TestValues(t *testing.T) {
	none := [2]string{}
	verdicts(t, []codeCase{
		{"no such variable", "add", none, [2]string{"(x, y)", "(x, z)"}, "3: the C has no variable z"},
		{"no such function", "add", none, [2]string{"vr_add_s64(", "vr_sum_s64("}, "3: line 3 calls a function inside of an expression"},
		{"too few arguments", "add", none, [2]string{"(x, y)", "(x)"}, "3: vr_add_s64 has 1 arguments"},
		{"too many arguments", "add", none, [2]string{"(x, y)", "(x, y, y)"}, "3: vr_add_s64 has 3 arguments"},
		{"an argument of another type", "add", none, [2]string{"(x, y)", "(x, (uint64_t)y)"}, "3: vr_add_s64 gets a uint64_t"},
		{"a function of another type", "add", none, [2]string{"vr_add_s64(x, y)", "vr_add_u64((uint64_t)x, (uint64_t)y)"}, "3: returns a uint64_t as a int64_t, which C would convert"},
		{"a function that gives a function", "add", none, [2]string{"vr_add_s64(x, y)", "(*p)(x, y)"}, "3: line 3 calls a function inside of an expression"},
		{"a cast that changes nothing", "add", none, [2]string{"(x, y)", "((int64_t)x, y)"}, "shown"},
		{"a cast that cuts", "add", none, [2]string{"(x, y)", "((int64_t)(uint32_t)x, y)"}, "3: returns (low32(mem64[&x]) + mem64[&y]), and the lowered form (mem64[&x] + mem64[&y])"},
		{"a cast to a smaller number with a sign", "add", none, [2]string{"(x, y)", "((int64_t)(int32_t)x, y)"}, "3: line 3: a int64_t may not fit into a int32_t, and C11 leaves open what the cast gives"},
		{"a cast without a sign to one with", "add", none, [2]string{"(x, y)", "((int64_t)(uint64_t)x, y)"}, "3: line 3: a uint64_t may not fit into a int64_t, and C11 leaves open what the cast gives"},
		{"a cast to a bool", "ifOnly", none, [2]string{"if (b)", "if ((bool)b)"}, "shown"},
		{"a number that is a bool", "ifOnly", [2]string{"if %b", "if not((@number == 0))"}, [2]string{"if (b)", "if ((bool)number)"}, "shown"},
		{"a number for a bool", "ifOnly", [2]string{"if %b", "if not((@number == 0))"}, [2]string{"if (b)", "if (number)"}, "1: asks for mem64[&number], and the lowered form (0 below+less|below+greater|above+less|above+greater mem64[&number])"},
		{"a cast to a struct", "storeStruct", none, [2]string{"= (*p)", "= (Pair)(*p)"}, "1: line 1: C has no cast of a Pair to a Pair"},
		{"a cast to void", "add", none, [2]string{"= vr_add_s64(x, y)", "= (void)x"}, "3: line 3: C has no cast of a int64_t to a void"},
		{"a cast to a volatile one", "add", none, [2]string{"(x, y)", "((int64_t volatile)x, y)"}, "3: line 3: C has no cast of a int64_t to a int64_t volatile"},
		{"a cast of a float to an integer", "floatToInt", none, [2]string{"vr_float_to_s64((double)x)", "(int64_t)x"}, "3: line 3: C has no cast of a double to a int64_t"},
		{"a cast of a float to an integer without a sign", "floatToUint64", none, [2]string{"vr_float_to_u64((double)x)", "(uint64_t)x"}, "3: line 3: C has no cast of a double to a uint64_t"},
		{"a cast of a float to a bool", "floatToInt", [2]string{"return convert(int64, %x)", "@number = 0\n\treturn 0"}, [2]string{"result = vr_float_to_s64((double)x)", "number = (int64_t)(bool)x"}, "3: line 3: C has no cast of a double to a bool"},
		{"a cast of a pointer to a number with a sign", "pointerToSigned", none, [2]string{"vr_s64((uint64_t)(uintptr_t)p)", "(int64_t)p"}, "3: line 3: C has no cast of a Pair * to a int64_t"},
		{"a cast of a pointer to a smaller number", "pointerToWord", none, [2]string{"(uint64_t)(uintptr_t)p", "(uint64_t)(uint32_t)p"}, "3: line 3: C has no cast of a Pair * to a uint32_t"},
		{"a cast that cuts the address of a local variable", "addressOfVariable", none, [2]string{"&x", "(int64_t *)(uintptr_t)(uint32_t)(uintptr_t)&x"}, "3: returns low32(&x), and the lowered form &x"},
		{"a cast that cuts the address of a global variable", "addressOfGlobal", none, [2]string{"&number", "(int64_t *)(uintptr_t)(uint32_t)(uintptr_t)&number"}, "3: returns low32(&number), and the lowered form &number"},
		{"a cast of a number with a sign to a pointer", "wordToPointer", none, [2]string{"(uintptr_t)x", "(int64_t)x"}, "3: line 3: a uint64_t may not fit into a int64_t, and C11 leaves open what the cast gives"},
		{"a cast of a function to a pointer", "functionToRaw", none, [2]string{"(void *)(uintptr_t)f", "(void *)f"}, "3: line 3: C has no cast of a vr_fn_1 to a void *"},
		{"a cast of a pointer to a function", "rawToFunction", none, [2]string{"(vr_fn_1)(uintptr_t)p", "(vr_fn_1)p"}, "3: line 3: C has no cast of a void * to a vr_fn_1"},
		{"a cast of a null to a function", "rawToFunction", [2]string{"convert.runtime(func(*Context) void, %p)", "nil:func(*Context) void"}, [2]string{"(vr_fn_1)(uintptr_t)p", "(vr_fn_1)NULL"}, "shown"},
		{"a constant that fits", "constantNegative", none, [2]string{"(int32_t)-7", "(int32_t)(-INT64_C(7))"}, "shown"},
		{"a constant that does not fit", "constantNegative", none, [2]string{"(int32_t)-7", "(int32_t)INT64_C(4294967289)"}, "3: line 3: a int64_t may not fit into a int32_t, and C11 leaves open what the cast gives"},
		{"a constant without a sign that is too large", "constantNegative64", none, [2]string{"(-INT64_C(7))", "(int64_t)UINT64_C(18446744073709551609)"}, "3: line 3: a uint64_t may not fit into a int64_t, and C11 leaves open what the cast gives"},
		{"a constant without a sign that fits", "constantSmall", none, [2]string{"INT64_C(7)", "(int64_t)UINT64_C(7)"}, "shown"},
		{"a larger type without a sign", "constantSmall", none, [2]string{"INT64_C(7)", "(int64_t)(uint32_t)7"}, "shown"},
		{"an int for an int64_t", "constantSmall", none, [2]string{"INT64_C(7)", "7"}, "3: returns a int32_t as a int64_t, which C would convert"},
		{"a minus in front of a variable", "negate", none, [2]string{"vr_neg_s64(x)", "-x"}, "3: line 3: a minus stands in front of what is no number with a sign"},
		{"a minus in front of a number without a sign", "constantSmall", none, [2]string{"INT64_C(7)", "(int64_t)-UINT64_C(7)"}, "3: line 3: a minus stands in front of what is no number with a sign"},
		{"a minus in front of a float", "zeroValue", [2]string{"zero(float64)", "-1.5:float64"}, [2]string{"result = 0x0p+00;\n    done", "result = -0x1.8p+00;\n    done"}, "shown"},
		{"zeros of a number", "constantSmall", none, [2]string{"INT64_C(7)", "(int64_t){0}"}, "3: line 3: {0} is no value of a int64_t"},
		{"a struct for a number", "constantSmall", none, [2]string{"INT64_C(7)", "(Pair){0}"}, "3: returns a Pair as a int64_t, which C would convert"},
		{"a number for a struct", "smallStruct", none, [2]string{"result = p", "result = INT64_C(0)"}, "3: returns a int64_t as a Pair, which C would convert"},
		{"zeros for a struct", "smallStruct", none, [2]string{"result = p", "result = (Pair){0}"}, "3: returns 16 zeros, and the lowered form the 16 bytes at &p"},
		{"another struct", "structBehindTwo", none, [2]string{"result = q", "result = p"}, "3: returns the 16 bytes at &p, and the lowered form the 16 bytes at &q"},
		{"a struct of another size", "storeZeroStruct", none, [2]string{"(Large){0}", "(Pair){0}"}, "1: writes a Pair as a Large, which C would convert"},
		{"a number for nothing", "callWithNothing", none, [2]string{"(Nothing){0}", "INT64_C(0)"}, "1: argument 2 is a int64_t and the parameter a Nothing, which C would convert"},

		{"through a number", "load_uint32", none, [2]string{"(*p)", "(*number)"}, "3: reads through a int64_t"},
		{"through a void pointer", "pointerToRaw", none, [2]string{"(void *)p", "(void *)&(*(void *)p)"}, "3: reads through a void *"},
		{"no such field", "addressOfField", none, [2]string{".b)", ".c)"}, "3: Pair has no field c with a known place"},
		{"another field", "addressOfField", none, [2]string{".b)", ".a)"}, "3: returns mem64[&p], and the lowered form (mem64[&p] + 8)"},
		{"a field of a number", "addressOfVariable", none, [2]string{"&x)", "&x.a)"}, "3: asks a int64_t for the field a"},
		{"the only field, whose place nobody says", "addressOfElement", none, none, "shown"},
		{"an element of a struct", "addressOfField", none, [2]string{".b)", "[INT64_C(0)])"}, "3: asks a Pair for an element"},
		{"an element by a bool", "addressOfElement", none, [2]string{"[i]", "[true]"}, "3: asks a Pair [] for an element"},
		{"an element by a number without a sign", "addressOfElement", none, [2]string{"[i]", "[(uint64_t)i]"}, "shown"},
		{"another element", "addressOfElement", none, [2]string{"[i]", "[vr_add_s64(i, INT64_C(1))]"}, "3: returns (mem64[&p] + ((mem64[&i] + 1) * 16)), and the lowered form (mem64[&p] + (mem64[&i] * 16))"},
		{"an array as a value", "addressOfElement", none, [2]string{"(Pair *)(&(*p).a[i])", "(Pair *)(*p).a"}, "3: reads a Pair [] as a value"},
		{"the address of a value", "addressOfVariable", none, [2]string{"&x)", "&vr_neg_s64(x))"}, "3: line 3 stores to what is no place"},
		{"the address of a volatile object", "registerLoad", none, [2]string{"*(uint8_t volatile *)p", "*(uint8_t volatile *)&*(uint8_t volatile *)p"}, "4: line 4: takes the address of a uint8_t volatile"},
		{"a sum with a void pointer", "elementOf", none, [2]string{"(p + i)", "((void *)p + i)"}, "3: line 3 adds a void * and a int64_t"},
		{"a sum with a float", "elementOf", none, [2]string{"(p + i)", "(p + 0x1p+00)"}, "3: line 3 adds a Pair * and a double"},
		{"a sum with a bool", "elementOf", none, [2]string{"(p + i)", "(p + true)"}, "3: line 3 adds a Pair * and a bool"},
		{"a sum of two numbers", "add", none, [2]string{"vr_add_s64(x, y)", "x + y"}, "3: line 3 adds a int64_t and a int64_t"},
		{"a sum with a number without a sign", "elementOf", none, [2]string{"(p + i)", "(p + (uint64_t)i)"}, "shown"},
		{"a sum of elements of another size", "elementOf", none, [2]string{"(p + i)", "(Pair *)((int64_t *)p + i)"}, "3: returns (mem64[&p] + (mem64[&i] * 8)), and the lowered form (mem64[&p] + (mem64[&i] * 16))"},
		{"a sum of nothing", "addressOfNothing", none, [2]string{"INT64_C(0)", "INT64_C(1)"}, "3: returns (mem64[&p] + 1), and the lowered form mem64[&p]"},
		{"an array of bytes by another pointer", "addressOfData", none, [2]string{"(uint8_t *)text", "(uint8_t *)(int8_t *)text"}, "3: reads a uint8_t [] as a value"},
		{"a string without a cast", "addressOfData", none, [2]string{"(uint8_t *)text", "text"}, "3: reads a uint8_t [] as a value"},
		{"another function for its address", "addressOfFunction", none, [2]string{"= callee", "= runtime_check"}, "3: returns &runtime_check, and the lowered form &callee"},
		{"the function that panics for its address", "addressOfFunction", none, [2]string{"= callee", "= vr_panic"}, "3: the C has no variable vr_panic"},
		{"a function with a cast", "addressOfFunction", none, [2]string{"= callee", "= (vr_fn_1)callee"}, "shown"},
		{"a constant of 0 without a sign", "constantSmall", [2]string{"return 7", "return 0"}, [2]string{"INT64_C(7)", "(int64_t)UINT64_C(0)"}, "shown"},
		{"a cast to an atomic number", "add", none, [2]string{"(x, y)", "((_Atomic(int64_t))x, y)"}, "3: line 3: C has no cast of a int64_t to a _Atomic(int64_t)"},
		{"an atomic object that is read", "load_uint32", none, [2]string{"(*p)", "(*(_Atomic(uint32_t) *)p)"}, "3: reads a _Atomic(uint32_t) as a value"},
		{"a struct as a number", "ifOnly", none, [2]string{"if (b)", "if (pair)"}, "1: asks for a struct in place of a number"},
		{"the highest bit of the address of a variable of the program", "constantSmall", [2]string{"int64 {\n\treturn 7", "uint64 {\n\treturn 0:uint64"}, [2]string{"static int64_t constantSmall(void) {\n    int64_t result = INT64_C(0);\n    bool done = false;\n    result = INT64_C(7)", "static uint64_t constantSmall(void) {\n    uint64_t result = UINT64_C(0);\n    bool done = false;\n    result = vr_shr_u64((uint64_t)(uintptr_t)&number, UINT64_C(63))"}, "3: returns (&number >> 63), and the lowered form 0"},
		{"the highest bit of the address of a parameter", "addressOfVariable", [2]string{"*int64 {\n\treturn &%x", "uint64 {\n\treturn 0:uint64"}, [2]string{"static int64_t *addressOfVariable(int64_t x) {\n    int64_t *result = NULL;\n    bool done = false;\n    result = (int64_t *)(&x)", "static uint64_t addressOfVariable(int64_t x) {\n    uint64_t result = UINT64_C(0);\n    bool done = false;\n    result = vr_shr_u64((uint64_t)(uintptr_t)&x, UINT64_C(63))"}, "3: returns (&x >> 63), and the lowered form 0"},
		{"a number as a struct", "smallStruct", none, [2]string{"result = p", "result = (Pair)INT64_C(0)"}, "3: line 3: C has no cast of a int64_t to a Pair"},
		{"an array of bytes as a number", "addressOfData", none, [2]string{"(uint8_t *)text", "(uint8_t *)(uintptr_t)text"}, "3: reads a uint8_t [] as a value"},
		{"a pointer as a function", "rawToFunction", none, [2]string{"(vr_fn_1)(uintptr_t)p", "p"}, "3: returns a void * as a vr_fn_1, which C would convert"},
		{"a function as a pointer", "functionToRaw", none, [2]string{"(void *)(uintptr_t)f", "f"}, "3: returns a vr_fn_1 as a void *, which C would convert"},
		{"the name of a function as a pointer", "functionToRaw", [2]string{"convert(ptr, %f)", "convert(ptr, fn(@callee))"}, [2]string{"(void *)(uintptr_t)f", "callee"}, "3: returns a function as a void *, which C would convert"},
		{"a float as a float32", "load_float64", none, [2]string{"(*p)", "(float)(*p)"}, "3: returns a float as a double, which C would convert"},
	})
}

// TestStatements changes statements.
// covers c: VR-1996
func TestStatements(t *testing.T) {
	none := [2]string{}
	own := func(name, low, c, want string) codeCase {
		l, cc := f(low, c)
		return codeCase{name, "", l, cc, want}
	}
	list := []codeCase{
		{"a call for an assignment", "storeStruct", none, [2]string{"pair = (*p);", "(void)callee(NULL, INT64_C(0));"}, "1: the C has no assignment for one of the lowered form"},
		{"another place", "storeStruct", none, [2]string{"pair = (*p);", "(*p) = pair;"}, "1: writes to mem64[&p], and the lowered form to &pair"},
		{"a statement for nothing", "storeNothing", none, [2]string{"{\n", "{\n    (*p) = (Nothing){0};\n"}, "1: the C has a statement that the lowered form does not have"},
		{"nothing before a statement", "storeNothing", [2]string{"zero(Nothing)\n", "zero(Nothing)\n\t@number = 1\n"}, [2]string{"{\n", "{\n    number = INT64_C(1);\n"}, "shown"},

		{"an assignment for an if", "ifOnly", none, [2]string{"    if (b) {\n        number = INT64_C(1);\n    } else {\n    }\n", "    number = INT64_C(1);\n"}, "1: an `if` of the lowered form is no `if` in the C"},
		{"a question for a flag in place of an if", "ifOnly", none, [2]string{"if (b) {", "if (!(b)) {"}, "1: asks for b, and what can be set is no flag"},
		{"no else", "ifOnly", none, [2]string{"} else {\n    }", "}"}, "shown"},
		{"another condition", "ifOnly", none, [2]string{"if (b) {", "if (vr_not_bool(b)) {"}, "1: asks for (mem8[&b] ^ 1), and the lowered form mem8[&b]"},
		{"a condition that reads more", "ifOnly", none, [2]string{"if (b) {", "if (vr_and_bool(b, vr_eq_s64(number, number))) {"}, "1: asks for (mem8[&b] & 1), and the lowered form mem8[&b]"},
		{"an else that is run", "ifOnly", none, [2]string{"} else {\n", "} else {\n        number = INT64_C(2);\n"}, "4: the C has a statement that the lowered form does not have"},

		{"no result kept", "returnEarly", none, [2]string{"        result = INT64_C(1);\n", ""}, "4: the C does not keep the result of a `return`"},
		{"another result", "returnEarly", none, [2]string{"result = INT64_C(1)", "result = INT64_C(2)"}, "4: returns 2, and the lowered form 1"},
		{"a result into another variable", "add", none, [2]string{"result = vr_add_s64(x, y)", "x = vr_add_s64(x, y)"}, "3: the C does not keep the result of a `return`"},
		{"a call for a result", "add", none, [2]string{"result = vr_add_s64(x, y)", "callee(NULL, x)"}, "3: the C does not keep the result of a `return`"},
		{"a result that is stored through a pointer", "", [2]string{"", "func @f \"f\" (%p *int64) int64 {\n\treturn 5\n}\n"}, [2]string{"", "static int64_t f(int64_t *p) {\n    int64_t result = INT64_C(0);\n    bool done = false;\n    (*p) = INT64_C(5);\n    done = true;\n    return result;\n}\n"}, "3: the C does not keep the result of a `return`"},
		{"a result without a size", "", [2]string{"", "func @f \"f\" (%n Nothing) Nothing {\n\treturn %n\n}\n"}, [2]string{"", "static Nothing f(Nothing n) {\n    Nothing result = {0};\n    bool done = false;\n    done = true;\n    return result;\n}\n"}, "shown"},
		{"the result cleared in front of a loop", "", [2]string{"", "func @f \"f\" () bool {\n\tloop A {\n\t}\n}\n"}, [2]string{"", "static bool f(void) {\n    bool result = false;\n    result = false;\n    while (true) {\n    }\n    return result;\n}\n"}, "2: the C has a statement that the lowered form does not have"},
		{"a result into a flag", "returnEarly", none, [2]string{"result = INT64_C(1)", "done = true"}, "4: the C does not keep the result of a `return`"},
		{"a result that is converted", "returnEarly", none, [2]string{"result = INT64_C(1)", "result = (int32_t)1"}, "4: returns a int32_t as a int64_t, which C would convert"},
		{"a result without its flag", "add", none, [2]string{"    done = true;\n", ""}, "3: the C goes on behind a `return`"},
		{"a result behind its flag", "add", none, [2]string{"    result = vr_add_s64(x, y);\n    done = true;\n", "    done = true;\n    result = vr_add_s64(x, y);\n"}, "3: the C does not keep the result of a `return`"},
		{"a flag that is cleared", "add", none, [2]string{"done = true", "done = false"}, "4: the C does not set the flag of a `break` or a `return`"},
		{"a flag that is a variable", "variablesOfAllKinds", none, [2]string{"done = true", "d = true"}, "12: sets d, which is no flag"},
		{"a flag that is no variable", "variables", none, [2]string{"done = true", "more = true"}, "6: sets more, which is no flag"},
		{"a flag that is set to a number", "variables", none, [2]string{"done = true", "done = 1"}, "6: the C does not set the flag of a `break` or a `return`"},
		{"a flag that is set by a function", "variables", none, [2]string{"done = true", "done = vr_not_bool(false)"}, "6: the C does not set the flag of a `break` or a `return`"},
		{"a flag of a struct", "variables", none, [2]string{"done = true", "c.a = true"}, "6: the C does not set the flag of a `break` or a `return`"},
		{"a call for a flag", "variables", none, [2]string{"done = true", "callee(NULL, INT64_C(0))"}, "6: the C does not set the flag of a `break` or a `return`"},
		{"a flag that is read", "returnEarly", none, [2]string{"number = x", "number = vr_s64((uint64_t)done)"}, "9: the value of done is used, which the lowered form does not have"},
		{"the result for a flag", "andOfBools", none, [2]string{"done = true", "result = true"}, "4: sets result, which is no flag"},

		{"a flag that is not cleared", "loopAndBreak", none, [2]string{"    left_L1 = false;\n    while", "    while"}, "2: the flag of L1 is not cleared in front of it"},
		{"a flag that is not cleared, of a block", "blockAndBreak", none, [2]string{"    left_L1 = false;\n    {", "    {"}, "2: the flag of L1 is not cleared in front of it"},
		{"a flag that is set in front of a loop", "loopAndBreak", none, [2]string{"left_L1 = false;\n    while", "left_L1 = true;\n    while"}, "2: the C has a statement that the lowered form does not have"},
		{"another flag that is cleared", "manyWays", none, [2]string{"left_L2 = false;\n        {", "left_L1 = false;\n        {"}, "7: the flag left_L1 stands for two things, or two flags for one"},
		{"a break that sets another flag", "manyWays", none, [2]string{"if ((*p)) {\n                left_L2 = true;", "if ((*p)) {\n                left_L1 = true;"}, "10: the flag left_L1 stands for two things, or two flags for one"},
		{"a break that sets the flag of the function", "manyWays", none, [2]string{"if ((*p)) {\n                left_L2 = true;", "if ((*p)) {\n                done = true;"}, "10: the flag done stands for two things, or two flags for one"},
		{"a break out of another loop", "manyWays", [2]string{"break L2", "break L1"}, none, "10: the flag left_L2 stands for two things, or two flags for one"},
		{"a loop that is no loop", "loopWithoutEnd", none, [2]string{"while (true) {", "if (true) {"}, "1: a loop or a block of the lowered form is none in the C"},
		{"a loop with a question that nobody needs", "loopWithoutEnd", none, [2]string{"while (true) {", "while (!(done)) {"}, "1: asks for done, and what can be set is no flag"},
		{"an endless loop", "loopWithoutEnd", none, none, "shown"},
		{"a question with nothing in it", "returnEarly", none, [2]string{"        number = x;\n        result = INT64_C(2);\n        done = true;\n", ""}, "8: a question for the flags has an else, or nothing in it"},
		{"a question with an else", "returnEarly", none, [2]string{"        done = true;\n    }\n    return", "        done = true;\n    } else {\n    }\n    return"}, "8: a question for the flags has an else, or nothing in it"},
		{"a statement behind the last question", "returnEarly", none, [2]string{"        done = true;\n    }\n    return", "        done = true;\n    }\n    number = x;\n    return"}, "13: a statement is run though a `break` or a `return` may have run before it"},
		{"a statement behind a return in a question", "returnEarly", none, [2]string{"        done = true;\n    }\n    return", "        done = true;\n        number = x;\n    }\n    return"}, "12: a statement is run though a `break` or a `return` may have run before it"},
	}
	list = append(list,
		own("a flag that is cleared with a number", "\tloop A {\n\t\t@number = 1\n\t}\n", "    bool left = false;\n    left = 0;\n    while (true) {\n        number = INT64_C(1);\n    }\n", "3: the C has a statement that the lowered form does not have"),
		own("a flag that is cleared by another one", "\tloop A {\n\t\t@number = 1\n\t}\n", "    bool left = false;\n    left = b;\n    while (true) {\n        number = INT64_C(1);\n    }\n", "3: the C has a statement that the lowered form does not have"),
		own("the second of two flags for one loop comes first", "\tloop A {\n\t\tif %b {\n\t\t\tbreak A\n\t\t} else {\n\t\t\tbreak A\n\t\t}\n\t}\n",
			"    bool more = false;\n    bool left = false;\n    left = false;\n    while (!(left)) {\n        if (b) {\n            left = true;\n        } else {\n            more = true;\n        }\n    }\n", "9: the flag more stands for two things, or two flags for one"),
		own("a cleared flag in front of an if", "\tloop A {\n\t\tbreak A\n\t}\n", "    bool left = false;\n    left = false;\n    if (true) {\n        left = true;\n    }\n", "4: a loop or a block of the lowered form is none in the C"),
		own("a condition that reads what nobody wants", "\tif (0 == 0) {\n\t\t@number = 1\n\t}\n", "    if (vr_eq_s64(vr_and_s64((*p), INT64_C(0)), INT64_C(0))) {\n        number = INT64_C(1);\n    } else {\n    }\n", "2: reads memory that the lowered form does not read: mem64[&p]"),
		own("a condition with a cast that C leaves open", "\tif (convert(uint32, %x) == 5:uint32) {\n\t\t@number = 1\n\t}\n", "    if (vr_eq_u32((uint32_t)(int32_t)x, (uint32_t)5)) {\n        number = INT64_C(1);\n    } else {\n    }\n", "2: line 2: a int64_t may not fit into a int32_t, and C11 leaves open what the cast gives"),
		own("a break that leads nowhere", "\tbreak A\n", "    bool left = false;\n    left = true;\n", "0: the lowered form does not fit its types: no loop and no block around it has the label"),
		own("a loop in a loop with the same label", "\tloop A {\n\t\tloop A {\n\t\t}\n\t}\n", "    while (true) {\n        while (true) {\n        }\n    }\n", "0: the lowered form does not fit its types: the label stands around itself"),
		own("an if whose sides leave in one way", "\tif %b {\n\t\treturn\n\t} else {\n\t\treturn\n\t}\n\t@number = 2\n",
			"    bool done = false;\n    if (b) {\n        done = true;\n    } else {\n        done = true;\n    }\n    if (!(done)) {\n        number = INT64_C(2);\n    }\n", "shown"),
		codeCase{"a panic by a variable with its name", "", [2]string{"", "func @f \"f\" () void {\n\tvar %t int64\n\tpanic IndexOutOfRange(1, 2, 3)\n}\n"},
			[2]string{"", "static void f(void) {\n    int64_t vr_panic = INT64_C(0);\n    vr_panic(NULL, 2, INT64_C(1), INT64_C(2), INT64_C(3));\n}\n"}, "2: vr_panic is a variable here"},
		own("the highest bit of the address of a variable", "\t@number = 0\n", "    number = (int64_t)vr_shr_u64((uint64_t)(uintptr_t)&t, UINT64_C(63));\n", "2: line 2: a uint64_t may not fit into a int64_t, and C11 leaves open what the cast gives"),
		own("a place of another type", "\t(*%p) = %x\n", "    (*(uint64_t *)p) = (uint64_t)x;\n", "2: the C has the type uint64_t, and the lowered form int64"),
		own("a volatile place", "\t(*%p) = %x\n", "    (*(int64_t volatile *)p) = x;\n", "2: writes to a int64_t volatile"),
		own("an atomic place", "\t(*%p) = %x\n", "    (*(_Atomic(int64_t) *)p) = x;\n", "2: writes to a _Atomic(int64_t)"),
		own("an assignment that converts", "\t(*%p) = %x\n", "    (*p) = (int32_t)0;\n", "2: writes a int32_t as a int64_t, which C would convert"),
		own("a place that is a value", "\t(*%p) = %x\n", "    vr_neg_s64(x) = x;\n", "2: line 2 stores to what is no place"),
		own("a statement too many", "\t(*%p) = %x\n", "    (*p) = x;\n    (*p) = x;\n", "3: the C has a statement that the lowered form does not have"),
		own("a statement missing", "\t(*%p) = %x\n", "", "1: the C has nothing for a statement"),
		own("a read that nobody wants", "\t(*%p) = %x\n", "    (*p) = vr_add_s64(x, vr_and_s64(number, INT64_C(0)));\n", "2: reads memory that the lowered form does not read: mem64[&number]"),
		own("an if for an assignment", "\t(*%p) = %x\n", "    if (true) {\n        (*p) = x;\n    }\n", "2: the C has no assignment for one of the lowered form"),
		own("a question in front of everything", "\t(*%p) = %x\n", "    if (!(b)) {\n        (*p) = x;\n    }\n", "2: asks for b, and what can be set is no flag"),
		own("two loops with one flag", "\tloop A {\n\t\tbreak A\n\t}\n\tloop B {\n\t\tbreak B\n\t}\n",
			"    bool left = false;\n    left = false;\n    while (!(left)) {\n        left = true;\n    }\n    left = false;\n    while (!(left)) {\n        left = true;\n    }\n", "7: the flag left stands for two things, or two flags for one"),
		own("one loop with two flags", "\tloop A {\n\t\tif %b {\n\t\t\tbreak A\n\t\t} else {\n\t\t\tbreak A\n\t\t}\n\t}\n",
			"    bool left = false;\n    bool more = false;\n    left = false;\n    while (!(left)) {\n        if (b) {\n            left = true;\n        } else {\n            more = true;\n        }\n    }\n", "9: the flag more stands for two things, or two flags for one"),
		own("loops behind each other with one label", "\tloop A {\n\t\tbreak A\n\t}\n\tloop A {\n\t\tbreak A\n\t}\n",
			"    bool left = false;\n    left = false;\n    while (!(left)) {\n        left = true;\n    }\n    left = false;\n    while (!(left)) {\n        left = true;\n    }\n", "shown"),
		own("a flag that is cleared for a loop that is not left", "\tloop A {\n\t\t@number = 1\n\t}\n",
			"    bool left = false;\n    left = false;\n    while (true) {\n        number = INT64_C(1);\n    }\n", "shown"),
		own("a variable that is cleared in front of a loop", "\tloop A {\n\t\t@number = 1\n\t}\n",
			"    b = false;\n    while (true) {\n        number = INT64_C(1);\n    }\n", "2: the C has a statement that the lowered form does not have"),
		own("an assignment for a loop", "\tloop A {\n\t\t@number = 1\n\t}\n", "    number = INT64_C(1);\n", "2: a loop or a block of the lowered form is none in the C"),
		own("a cleared flag and nothing else", "\tloop A {\n\t\tbreak A\n\t}\n", "    bool left = false;\n    left = false;\n", "3: a loop or a block of the lowered form is none in the C"),
		own("a block with a variable", "\tblock A {\n\t\t@number = 1\n\t}\n", "    {\n        int64_t more = INT64_C(0);\n        number = INT64_C(1);\n    }\n", "2: a loop or a block of the lowered form is none in the C"),
		own("a block in a block", "\tblock A {\n\t\tblock B {\n\t\t\tbreak A\n\t\t}\n\t\t@number = 1\n\t}\n\t@number = 2\n",
			"    bool left = false;\n    left = false;\n    {\n        {\n            left = true;\n        }\n        if (!(left)) {\n            number = INT64_C(1);\n        }\n    }\n    number = INT64_C(2);\n", "shown"),
		own("a block in a block, and a statement that is run", "\tblock A {\n\t\tblock B {\n\t\t\tbreak A\n\t\t}\n\t\t@number = 1\n\t}\n\t@number = 2\n",
			"    bool left = false;\n    left = false;\n    {\n        {\n            left = true;\n        }\n        number = INT64_C(1);\n    }\n    number = INT64_C(2);\n", "8: a statement is run though a `break` or a `return` may have run before it"),
		own("an if whose sides leave in two ways", "\tblock A {\n\t\tif %b {\n\t\t\tbreak A\n\t\t} else {\n\t\t\treturn\n\t\t}\n\t\t@number = 1\n\t}\n\t@number = 2\n",
			"    bool left = false;\n    bool done = false;\n    left = false;\n    {\n        if (b) {\n            left = true;\n        } else {\n            done = true;\n        }\n        if (!(left || done)) {\n            number = INT64_C(1);\n        }\n    }\n    if (!(done)) {\n        number = INT64_C(2);\n    }\n", "shown"),
		own("an if whose sides leave in two ways, and one is asked for", "\tblock A {\n\t\tif %b {\n\t\t\tbreak A\n\t\t} else {\n\t\t\treturn\n\t\t}\n\t\t@number = 1\n\t}\n\t@number = 2\n",
			"    bool left = false;\n    bool done = false;\n    left = false;\n    {\n        if (b) {\n            left = true;\n        } else {\n            done = true;\n        }\n        if (!(left)) {\n            number = INT64_C(1);\n        }\n    }\n    if (!(done)) {\n        number = INT64_C(2);\n    }\n", "11: asks for left, and what can be set is done, left"),
		own("two statements in one question", "\tif %b {\n\t\treturn\n\t}\n\t@number = 1\n\t@number = 2\n",
			"    bool done = false;\n    if (b) {\n        done = true;\n    } else {\n    }\n    if (!(done)) {\n        number = INT64_C(1);\n        number = INT64_C(2);\n    }\n", "shown"),
		own("two statements in two questions", "\tif %b {\n\t\treturn\n\t}\n\t@number = 1\n\t@number = 2\n",
			"    bool done = false;\n    if (b) {\n        done = true;\n    } else {\n    }\n    if (!(done)) {\n        number = INT64_C(1);\n    }\n    if (!(done)) {\n        number = INT64_C(2);\n    }\n", "shown"),
		own("two statements in one question that is not asked again", "\tif %b {\n\t\treturn\n\t}\n\tif %b {\n\t\treturn\n\t}\n\t@number = 2\n",
			"    bool done = false;\n    if (b) {\n        done = true;\n    } else {\n    }\n    if (!(done)) {\n        if (b) {\n            done = true;\n        } else {\n        }\n        number = INT64_C(2);\n    }\n", "12: a statement is run though a `break` or a `return` may have run before it"),
		own("a return that is the last statement of an if", "\tif %b {\n\t\treturn\n\t}\n", "    bool done = false;\n    if (b) {\n        done = true;\n    } else {\n    }\n", "shown"),
	)
	verdicts(t, list)
}

// TestCalls changes calls, panics and atomic operations.
// covers c: VR-1996
func TestCalls(t *testing.T) {
	none := [2]string{}
	verdicts(t, []codeCase{
		{"no call", "callDropped", none, [2]string{"(void)callee(ctx, x);", "number = x;"}, "1: the C has no call for one of the lowered form"},
		{"a loop for a call", "callDropped", none, [2]string{"(void)callee(ctx, x);", "while (true) {\n    }"}, "1: the C has no call for one of the lowered form"},
		{"a result that is thrown away without a word", "callDropped", none, [2]string{"(void)callee", "callee"}, "1: the C keeps the result of a call, and the lowered form does not"},
		{"a result that is thrown away by another cast", "callDropped", none, [2]string{"(void)callee", "(int64_t)callee"}, "1: the C keeps the result of a call, and the lowered form does not"},
		{"a call of a function without a result", "callZeroStruct", none, [2]string{"(f)(ctx, (Pair){0}", "(void)(f)(ctx, (Pair){0}"}, "shown"},
		{"an argument missing", "callDropped", none, [2]string{"(ctx, x)", "(ctx)"}, "1: the call has 1 arguments, and in the lowered form 2"},
		{"an argument too many", "callDropped", none, [2]string{"(ctx, x)", "(ctx, x, x)"}, "1: the call has 3 arguments, and in the lowered form 2"},
		{"arguments the other way round", "callDropped", none, [2]string{"(ctx, x)", "(x, ctx)"}, "1: argument 1 is a int64_t and the parameter a vr_ctx *, which C would convert"},
		{"another argument", "callDropped", none, [2]string{"(ctx, x)", "(ctx, vr_neg_s64(x))"}, "1: argument 2 of the call is neg(mem64[&x]), and the lowered form mem64[&x]"},
		{"another context", "callDropped", none, [2]string{"(ctx, x)", "(NULL, x)"}, "1: argument 1 of the call is 0, and the lowered form mem64[&ctx]"},
		{"an argument that reads what nobody wants", "callDropped", none, [2]string{"(ctx, x)", "(ctx, vr_add_s64(x, vr_and_s64(number, INT64_C(0))))"}, "1: reads memory that the lowered form does not read: mem64[&number]"},
		{"a panic that reads what nobody wants", "panics", none, [2]string{", INT64_C(0))", ", vr_and_s64(number, INT64_C(0)))"}, "1: reads memory that the lowered form does not read: mem64[&number]"},
		{"an atomic store that reads what nobody wants", "atomicStore", none, [2]string{"p, x)", "p, vr_add_s64(x, vr_and_s64(number, INT64_C(0))))"}, "1: reads memory that the lowered form does not read: mem64[&number]"},
		{"a register store that reads what nobody wants", "registerStore", [2]string{", %x)", ", 0:uint16)"}, [2]string{"= x", "= vr_and_u16((*p), (uint16_t)0)"}, "1: reads memory that the lowered form does not read: mem16[mem64[&p]]"},
		{"a register load that reads what nobody wants", "registerLoad", none, [2]string{"*)p;", "*)(p + vr_and_s64(number, INT64_C(0)));"}, "4: reads memory that the lowered form does not read: mem64[&number]"},
		{"an add with one value", "atomicAdd", none, [2]string{"p, vr_more), vr_more)", "p, vr_more))"}, "4: the C does not work out what an atomic add gives"},
		{"an add with three values", "atomicAdd", none, [2]string{"p, vr_more), vr_more)", "p, vr_more), vr_more, vr_more)"}, "4: the C does not work out what an atomic add gives"},
		{"the variable of an add without a sum", "atomicAdd", none, [2]string{"t = vr_add_s64(atomic_fetch_add((_Atomic(int64_t) *)p, vr_more), vr_more)", "t = vr_more"}, "4: the C does not work out what an atomic add gives"},
		{"a compare that is kept as a number", "atomicCompareAndSwap", none, [2]string{"bool t = false", "uint8_t t = (uint8_t)0"}, "1: the variable t: the C has the type uint8_t, and the lowered form bool"},
		{"an argument that is converted", "callDropped", none, [2]string{"(ctx, x)", "(ctx, (uint64_t)x)"}, "1: argument 2 is a uint64_t and the parameter a int64_t, which C would convert"},
		{"a call of a helper", "callDropped", none, [2]string{"(void)callee(ctx, x)", "(void)vr_neg_s64(x)"}, "1: the C has no variable vr_neg_s64"},
		{"a call of a variable", "callDropped", none, [2]string{"(void)callee(ctx, x)", "(void)x(ctx, x)"}, "1: calls a int64_t"},
		{"a call with a ...", "callVariadic", none, none, "shown"},
		{"an argument behind the ... of another type", "callVariadic", none, [2]string{"(NULL, x,", "(NULL, (uint64_t)x,"}, "1: argument 2, behind the ...: the C has the type uint64_t, and the lowered form int64"},
		{"a null behind the ... without its type", "callVariadic", none, [2]string{"(uint8_t *)NULL)", "NULL)"}, "1: argument 5, behind the ...: the C has the type the type of NULL, and the lowered form *uint8"},
		{"a float behind the ... in the place of a number", "callVariadic", none, [2]string{"x, y, y", "y, x, y"}, "1: argument 2, behind the ...: the C has the type double, and the lowered form int64"},
		{"a call through another type", "callByAddress", none, [2]string{"(f)(ctx", "(callee)(ctx"}, "4: calls &callee, and the lowered form mem64[&f]"},
		{"a result with a cast", "call", none, [2]string{"t = callee", "t = (int64_t)callee"}, "shown"},
		{"a result that is cut", "call", none, [2]string{"t = callee", "t = (int64_t)(int32_t)callee"}, "4: the C has no call for one of the lowered form"},
		{"a result with a cast to another type", "call", none, [2]string{"t = callee", "t = (uint64_t)callee"}, "4: a uint64_t is kept as a int64_t, which C would convert"},
		{"a result by way of a helper", "call", none, [2]string{"t = callee(ctx, vr_add_s64(x, INT64_C(1)));", "t = vr_s64(callee(ctx, vr_add_s64(x, INT64_C(1))));"}, "4: vr_s64 gets a int64_t"},
		{"a result that is made negative", "call", none, [2]string{"t = callee(ctx, vr_add_s64(x, INT64_C(1)));", "t = vr_neg_s64(callee(ctx, vr_add_s64(x, INT64_C(1))));"}, "4: the result of the call is neg(what the call gives)"},
		{"a result at another place", "call", none, [2]string{"t = callee", "x = callee"}, "4: writes to &x, and the lowered form to &t"},
		{"a struct with a cast", "callWithStruct", none, [2]string{"t = (f)", "t = (Pair)(f)"}, "2: C has no cast of the struct that the call gives"},
		{"a struct that is dropped", "callWithStruct", none, [2]string{"t = (f)", "(void)(f)"}, "2: the C drops the result of a call, and the lowered form keeps it"},
		{"a struct for another one", "callWithStruct", none, [2]string{"(*p), (*q)", "(*p), (*p)"}, "2: argument 3 is a Pair and the parameter a Large, which C would convert"},

		{"a panic that is no call", "panics", none, [2]string{"vr_panic(ctx, 2, vr_s64((uint64_t)i), vr_s64((uint64_t)n), INT64_C(0));", "number = i;"}, "1: the C has no vr_panic for a `panic`"},
		{"a panic that is kept", "panics", none, [2]string{"vr_panic(ctx", "number = vr_panic(ctx"}, "1: the C has no vr_panic for a `panic`"},
		{"a panic that is a number", "panics", none, [2]string{"vr_panic(ctx, 2, vr_s64((uint64_t)i), vr_s64((uint64_t)n), INT64_C(0));", "number;"}, "1: the C has no vr_panic for a `panic`"},
		{"a panic with a cast", "panics", none, [2]string{"vr_panic(", "(void)vr_panic("}, "1: the C has no vr_panic for a `panic`"},
		{"a panic of another function", "panics", none, [2]string{"vr_panic(ctx, 2,", "runtime_check(ctx, 2,"}, "1: the C has no vr_panic for a `panic`"},
		{"a panic with too few values", "panics", none, [2]string{", INT64_C(0));", ");"}, "1: the C has no vr_panic for a `panic`"},
		{"a panic with too many values", "panics", none, [2]string{", INT64_C(0));", ", INT64_C(0), INT64_C(0));"}, "1: the C has no vr_panic for a `panic`"},
		{"a panic with a number of another type", "panics", none, [2]string{"(ctx, 2,", "(ctx, INT64_C(2),"}, "1: the kind of the `panic` is 2, and in the lowered form IndexOutOfRange"},
		{"a panic with another first value", "panics", none, [2]string{"vr_s64((uint64_t)i)", "INT64_C(0)"}, "1: value 1 of the `panic` is 0, and in the lowered form mem64[&i]"},
		{"a panic with another second value", "panics", none, [2]string{"vr_s64((uint64_t)n)", "i"}, "1: value 2 of the `panic` is mem64[&i], and in the lowered form mem32[&n]"},
		{"a panic with another third value", "panics", none, [2]string{", INT64_C(0))", ", INT64_C(1))"}, "1: value 3 of the `panic` is 1, and in the lowered form 0"},
		{"a panic with a value of another type", "panics", none, [2]string{", INT64_C(0))", ", UINT64_C(0))"}, "1: value 3 of the `panic` is 0, and in the lowered form 0"},
		{"a panic with a number for the context", "panicsWithoutContext", none, [2]string{"(NULL,", "(UINT64_C(0),"}, "1: the context of the `panic` is 0, and in the lowered form 0"},
		{"a panic with a context that there is none", "panicsWithoutContext", none, [2]string{"(NULL,", "((vr_ctx *)&number,"}, "1: the context of the `panic` is &number, and in the lowered form 0"},

		{"an atomic load without its cast", "atomicLoad", none, [2]string{"(_Atomic(int32_t) *)p", "p"}, "4: the object of the operation is not taken for an atomic or a volatile one"},
		{"an atomic load of another type", "atomicLoad", none, [2]string{"_Atomic(int32_t)", "_Atomic(uint32_t)"}, "4: the C has the type uint32_t, and the lowered form int32"},
		{"an atomic load of another object", "atomicLoad", none, [2]string{"*)p)", "*)&t)"}, "4: the operation is on &t, and in the lowered form on mem64[&p]"},
		{"an atomic load of an address that is a number", "atomicLoad", none, [2]string{"*)p)", "*)(uintptr_t)p)"}, "4: the operation is on mem64[&p], and in the lowered form on mem64[&p]"},
		{"an ordinary load", "atomicLoad", none, [2]string{"atomic_load((_Atomic(int32_t) *)p)", "(*p)"}, "4: the C has no atomic_load for an atomic load"},
		{"an atomic load that is dropped", "atomicLoad", none, [2]string{"t = atomic_load", "(void)atomic_load"}, "4: one side keeps the result of the atomic operation, and the other does not"},
		{"an atomic load at another place", "atomicLoad", none, [2]string{"t = atomic_load", "(*p) = atomic_load"}, "4: writes to mem64[&p], and the lowered form to &t"},
		{"an atomic store with a cast", "atomicStore", none, [2]string{"atomic_store", "(void)atomic_store"}, "shown"},
		{"an atomic store of another value", "atomicStore", none, [2]string{"p, x)", "p, INT64_C(0))"}, "1: the value of the atomic operation is 0, and the lowered form mem64[&x]"},
		{"an atomic store of another type", "atomicStore", none, [2]string{"p, x)", "p, (uint64_t)x)"}, "1: the C has the type uint64_t, and the lowered form int64"},
		{"an atomic store without its value", "atomicStore", none, [2]string{"p, x)", "p)"}, "1: the C has no atomic_store for an atomic store"},
		{"an exchange for a store", "atomicStore", none, [2]string{"atomic_store(", "(void)atomic_exchange("}, "1: the C has no atomic_store for an atomic store"},
		{"an exchange whose result is thrown away without a word", "atomicOr", none, [2]string{"(void)atomic", "atomic"}, "1: the C has no statement for an atomic or"},
		{"an exchange that is kept", "atomicOr", none, [2]string{"(void)atomic", "x = atomic"}, "1: one side keeps the result of the atomic operation, and the other does not"},
		{"an or for an and", "atomicAnd", none, [2]string{"fetch_and", "fetch_or"}, "4: the C has no atomic_fetch_and for an atomic and"},
		{"an and of another value", "atomicAnd", none, [2]string{"p, x)", "p, t)"}, "4: the value of the atomic operation is mem32[&t], and the lowered form mem32[&x]"},
		{"an exchange in a block", "atomicSwap", none, [2]string{"    t = atomic_exchange((_Atomic(uint32_t) *)p, x);", "    {\n        uint32_t more = x;\n        t = atomic_exchange((_Atomic(uint32_t) *)p, more);\n    }"}, "4: the C has a variable for an atomic swap, or none"},
		{"a null for the value", "atomicSwap", [2]string{"(%p *uint32, %x uint32) uint32 {\n\tvar %t uint32\n\t%t = atomic swap(%p, %x)\n\treturn %t", "(%p *ptr, %x uint32) uint32 {\n\tvar %t ptr\n\t%t = atomic swap(%p, nil:ptr)\n\treturn 0:uint32"},
			[2]string{"(uint32_t *p, uint32_t x) {\n    uint32_t t = (uint32_t)0;\n    uint32_t result = (uint32_t)0;\n    bool done = false;\n    t = atomic_exchange((_Atomic(uint32_t) *)p, x); /* E-10 */\n    result = t;",
				"(void **p, uint32_t x) {\n    void *t = NULL;\n    uint32_t result = (uint32_t)0;\n    bool done = false;\n    t = atomic_exchange((_Atomic(void *) *)p, NULL); /* E-10 */\n    result = (uint32_t)0;"}, "shown"},

		{"an add without its block", "atomicAdd", none, [2]string{"    {\n        int64_t vr_more = x;\n        t = vr_add_s64(atomic_fetch_add((_Atomic(int64_t) *)p, vr_more), vr_more); /* E-10 */\n    }", "    t = vr_add_s64(atomic_fetch_add((_Atomic(int64_t) *)p, x), x);"}, "4: the C has a variable for an atomic add, or none"},
		{"an add of another value", "atomicAdd", none, [2]string{"vr_more = x", "vr_more = INT64_C(1)"}, "4: keeps 1, and the lowered form mem64[&x]"},
		{"an add with another variable", "atomicAdd", none, [2]string{"p, vr_more), vr_more)", "p, x), vr_more)"}, "4: adds something else than the value"},
		{"an add of the variable and another one", "atomicAdd", none, [2]string{"p, vr_more), vr_more)", "p, vr_more), x)"}, "4: the C does not work out what an atomic add gives"},
		{"an add with another sum", "atomicAdd", none, [2]string{"vr_add_s64(", "vr_sub_s64("}, "4: the C does not work out what an atomic add gives"},
		{"an add with a variable of another type", "atomicAdd", none, [2]string{"int64_t vr_more = x", "uint64_t vr_more = (uint64_t)x"}, "4: the C has the type uint64_t, and the lowered form int64"},
		{"two statements in the block of an add", "atomicAdd", none, [2]string{"vr_more); /* E-10 */", "vr_more);\n        t = x;"}, "4: the C has a variable for an atomic add, or none"},
		{"a compare without the address of the expected value", "atomicCompareAndSwap", none, [2]string{"&vr_old", "vr_old"}, "4: does not expect the value"},
		{"a compare that expects something else", "atomicCompareAndSwap", none, [2]string{"&vr_old", "&old"}, "4: does not expect the value"},
		{"a compare with another new value", "atomicCompareAndSwap", none, [2]string{"&vr_old, new)", "&vr_old, old)"}, "4: the value of the atomic operation is signed32(mem32[&old]), and the lowered form signed32(mem32[&new])"},
		{"a compare without a new value", "atomicCompareAndSwap", none, [2]string{"&vr_old, new)", "&vr_old)"}, "4: the C has no atomic_compare_exchange_strong for an atomic cas"},

		{"a register that is dropped", "registerLoad", none, [2]string{"    t = *(uint8_t volatile *)p;", "    (void)*(uint8_t volatile *)p;"}, "4: the C has no access for an atomic registerload"},
		{"a register of another type", "registerLoad", none, [2]string{"uint8_t volatile *)p", "int8_t volatile *)p"}, "4: the C has the type int8_t, and the lowered form uint8"},
		{"a register that is atomic", "registerLoad", none, [2]string{"uint8_t volatile *)p", "_Atomic(uint8_t) volatile *)p"}, "4: the object of the operation is not taken for an atomic or a volatile one"},
		{"a register that is read by its name", "registerLoad", none, [2]string{"t = *(uint8_t volatile *)p", "t = t"}, "4: the C has no access for an atomic registerload"},
		{"a register that is kept elsewhere", "registerLoad", none, [2]string{"t = *(uint8_t volatile *)p", "(*p) = *(uint8_t volatile *)p"}, "4: writes to mem64[&p], and the lowered form to &t"},
		{"a register that is stored to by its name", "registerStore", none, [2]string{"*(uint16_t volatile *)p = x", "x = x"}, "1: the C has no access for an atomic registerstore"},
		{"a register with another value", "registerStore", none, [2]string{"= x", "= (uint16_t)0"}, "1: the value of the atomic operation is 0, and the lowered form mem16[&x]"},
		{"another register", "registerStore", none, [2]string{"*)p = x", "*)&x = x"}, "1: the operation is on &x, and in the lowered form on mem64[&p]"},
		{"a call for a register", "registerStore", none, [2]string{"*(uint16_t volatile *)p = x", "callee(NULL, INT64_C(0))"}, "1: the C has no access for an atomic registerstore"},
	})
}

// TestFieldOfTheResult stores the result of a function into a field that has the name
// of the variable for it.
func TestFieldOfTheResult(t *testing.T) {
	around, _ := blocks(t)
	around = "type Named size 8 align 8 {\n\tresult int64 at 0\n}\n" + around
	b := block{"f", "func @f \"f\" (%p Named) int64 {\n\treturn 5\n}\n",
		"static int64_t f(Named p) {\n    int64_t result = INT64_C(0);\n    bool done = false;\n    p.result = INT64_C(5);\n    done = true;\n    return result;\n}\n"}
	if got := verdictOf(t, around, b); got != "3: the C does not keep the result of a `return`" {
		t.Error(got)
	}
	b.c = strings.Replace(b.c, "p.result", "result", 1)
	if got := verdictOf(t, around, b); got != "shown" {
		t.Error(got)
	}
}
