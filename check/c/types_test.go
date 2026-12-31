package c

import (
	"fmt"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/check/lowered"
)

// typesOf reads a lowered program that has these lines, and a C file.
func typesOf(t *testing.T, low, text string) (*lowered.Program, *file) {
	t.Helper()
	low = "varemara lowered 2\nfile 1 \"x\"\n" + low
	count := func(word string) int { return strings.Count(low, "\n"+word+" ") }
	p, err := lowered.Read([]byte(low + fmt.Sprintf("end %d %d %d %d\n", count("type"), count("data"), count("global"), count("func"))))
	if err != nil {
		appErr, _ := errors.FromError(err)
		t.Fatalf("%v: %v\n%s", err, appErr.Metadata, low)
	}
	list, err := lex(text, 1)
	if err != nil {
		t.Fatal(err)
	}
	f, err := parse(list, "", 8)
	if err != nil {
		appErr, _ := errors.FromError(err)
		t.Fatalf("%v: %v\n%s", err, appErr.Metadata, text)
	}
	return p, f
}

// TestPairs compares the type of each variable of a C file with the one of the
// lowered form, in their order.
// covers c: VR-1996
func TestPairs(t *testing.T) {
	const (
		pairLow  = "type Pair size 16 align 8 {\n\ta int64 at 0\n\tb int32 at 8\n}\n"
		pairC    = "typedef struct Pair Pair;\nstruct Pair { int64_t a; int32_t b; };\n_Static_assert(sizeof(Pair) == 16 && _Alignof(Pair) == 8 && offsetof(Pair, a) == 0 && offsetof(Pair, b) == 8, \"\");\n"
		unionLow = "type Word size 8 align 8 union {\n\tu uint64 at 0\n\tf float64 at 0\n}\nglobal @a Word\n"
		unionC   = "typedef union Word Word;\nunion Word { uint8_t vr_union_bytes[8]; uint64_t u; double f; };\n_Static_assert(sizeof(Word) == 8 && _Alignof(Word) == 8 && offsetof(Word, u) == 0 && offsetof(Word, f) == 0, \"\");\nWord a;"
		noneLow  = "type Nothing size 0 align 1 {\n}\n"
		holdLow  = noneLow + "type Hold size 8 align 8 {\n\tn Nothing at 0\n\ta int64 at 0\n\tm Nothing at 8\n}\n"
	)
	array := func(name, elem string, count, size, align int) string {
		return fmt.Sprintf("typedef struct %[1]s %[1]s;\nstruct %[1]s { %[2]s a[%[3]d]; };\n_Static_assert(sizeof(%[1]s) == %[4]d && _Alignof(%[1]s) == %[5]d, \"\");\n", name, elem, count, size, align)
	}
	for _, c := range []struct{ name, low, c, want string }{
		{"numbers", "global @a bool\nglobal @b int8\nglobal @c int16\nglobal @d int32\nglobal @e int64\nglobal @f uint8\nglobal @g uint16\nglobal @h uint32\nglobal @i uint64\nglobal @j float32\nglobal @k float64\n",
			"bool a; int8_t b; int16_t c; int32_t d; int64_t e; uint8_t f; uint16_t g; uint32_t h; uint64_t i; float j; double k;", ""},
		{"a wide number", "global @a uint64\n", "uintptr_t a;", ""},
		{"a volatile number", "global @a uint64\n", "uint64_t volatile a;", ""},
		{"an atomic number", "global @a uint64\n", "_Atomic(uint64_t) a;", "a: the C has the type _Atomic(uint64_t), and the lowered form uint64"},
		{"an address of anything", "global @a ptr\n", "void *a;", ""},
		{"a number for an address of anything", "global @a ptr\n", "uint64_t a;", "a: the C has the type uint64_t, and the lowered form ptr"},
		{"an address of a number for one of anything", "global @a ptr\n", "int64_t *a;", "a: the C has the type int64_t *, and the lowered form ptr"},
		{"an address", "global @a *int64\n", "int64_t *a;", ""},
		{"a number for an address", "global @a *int64\n", "int64_t a;", "a: the C has the type int64_t, and the lowered form *int64"},
		{"an address of anything for one of a number", "global @a *int64\n", "void *a;", "a: the C has the type void *, and the lowered form *int64"},
		{"an address of another number", "global @a *int64\n", "int32_t *a;", "a: the C has the type int32_t, and the lowered form int64"},
		{"an address of an address", "global @a **int64\n", "int64_t **a;", ""},
		{"an address of an atomic number", "global @a *int64\n", "_Atomic(int64_t) *a;", "a: the C has the type _Atomic(int64_t), and the lowered form int64"},

		{"a struct", pairLow + "global @a Pair\nglobal @b *Pair\n", pairC + "Pair a; Pair *b;", ""},
		{"a union", unionLow, unionC, ""},
		{"a struct in place of a union", unionLow, strings.ReplaceAll(unionC, "union Word", "struct Word"), "a: the C and lowered form disagree on whether Word is a union"},
		{"a union with short byte storage", unionLow, strings.Replace(unionC, "vr_union_bytes[8]", "vr_union_bytes[7]", 1), "a: Word has the wrong union storage"},
		{"a number for a struct", pairLow + "global @a Pair\n", "int64_t a;", "a: the C has the type int64_t, and the lowered form Pair"},
		{"a struct for a number", "global @a int64\n", pairC + "Pair a;", "a: the C has the type Pair, and the lowered form int64"},
		{"a struct for two", pairLow + strings.Replace(pairLow, "Pair", "Same", 1) + "global @a Pair\nglobal @b Same\n", pairC + "Pair a; Pair b;", "b: the C has the type Pair, and the lowered form Same: elsewhere it is Pair"},
		{"a struct without a body", pairLow + "global @a *Pair\n", "typedef struct Pair Pair;\nPair *a;", "a: the struct Pair has no body"},
		{"a struct without a layout", pairLow + "global @a Pair\n", "typedef struct Pair Pair;\nstruct Pair { int64_t a; int32_t b; };\nPair a;", "a: nothing says what layout the C compiler gives Pair"},
		{"a struct of another size", pairLow + "global @a Pair\n", strings.Replace(pairC, "== 16", "== 12", 1) + "Pair a;", "a: Pair has 12 bytes at multiples of 8, and Pair of the lowered form 16 at multiples of 8"},
		{"a struct of another alignment", pairLow + "global @a Pair\n", strings.Replace(pairC, "(Pair) == 8", "(Pair) == 16", 1) + "Pair a;", "a: Pair has 16 bytes at multiples of 16, and Pair of the lowered form 16 at multiples of 8"},
		{"a struct with a field somewhere else", pairLow + "global @a Pair\n", strings.Replace(pairC, "b) == 8", "b) == 4", 1) + "Pair a;", "a: nothing says that the field b of Pair lies at 8"},
		{"a struct with a field that nothing is said of", pairLow + "global @a Pair\n", strings.Replace(pairC, " && offsetof(Pair, a) == 0", "", 1) + "Pair a;", "a: nothing says that the field a of Pair lies at 0"},
		{"a struct without its last field", pairLow + "global @a Pair\n", strings.Replace(strings.Replace(pairC, " int32_t b;", "", 1), " && offsetof(Pair, b) == 8", "", 1) + "Pair a;", "a: Pair has no field for b"},
		{"a struct with one more field", pairLow + "global @a Pair\n", strings.Replace(pairC, "b;", "b; int32_t c;", 1) + "Pair a;", "a: Pair has a field c that the lowered form does not have"},
		{"a struct with a field of another type", pairLow + "global @a Pair\n", strings.Replace(pairC, "int32_t b;", "float b;", 1) + "Pair a;", "a: the field b of Pair: the C has the type float, and the lowered form int32"},
		{"a struct for an array", "global @a [2]int64\n", strings.Replace(pairC, "int32_t b", "int64_t b", 1) + "Pair a;", "a: Pair is no array of 2 elements"},

		{"a type without a size", noneLow + "global @a Nothing\n", "typedef struct N N;\nstruct N { uint8_t none; };\nN a;", ""},
		{"a type without a size with two bytes", noneLow + "global @a Nothing\n", "typedef struct N N;\nstruct N { uint8_t none; uint8_t more; };\nN a;", "a: Nothing has no size in the lowered form, and N is not the struct of C for that"},
		{"a type without a size with another byte", noneLow + "global @a Nothing\n", "typedef struct N N;\nstruct N { uint8_t some; };\nN a;", "a: Nothing has no size in the lowered form, and N is not the struct of C for that"},
		{"a type without a size with a number", noneLow + "global @a Nothing\n", "typedef struct N N;\nstruct N { int8_t none; };\nN a;", "a: Nothing has no size in the lowered form, and N is not the struct of C for that"},
		{"a type without a size with a layout", noneLow + "global @a Nothing\n", "typedef struct N N;\nstruct N { uint8_t none; };\n_Static_assert(sizeof(N) == 1 && _Alignof(N) == 1, \"\");\nN a;", "a: Nothing has no size in the lowered form, and N is not the struct of C for that"},
		{"fields without a size", holdLow + "global @a Hold\n", "typedef struct Hold Hold;\nstruct Hold { int64_t a; };\n_Static_assert(sizeof(Hold) == 8 && _Alignof(Hold) == 8 && offsetof(Hold, a) == 0, \"\");\nHold a;", ""},
		{"a type without a size for one with a size", pairLow + "global @a Pair\n", "typedef struct N N;\nstruct N { uint8_t none; };\nN a;", "a: nothing says what layout the C compiler gives N"},

		{"an array", "global @a [3]int32\n", array("A", "int32_t", 3, 12, 4) + "A a;", ""},
		{"an array of another length", "global @a [3]int32\n", array("A", "int32_t", 4, 12, 4) + "A a;", "a: A is no array of 3 elements"},
		{"an array of another number", "global @a [3]int32\n", array("A", "uint32_t", 3, 12, 4) + "A a;", "a: the C has the type uint32_t, and the lowered form int32"},
		{"an array of another size", "global @a [3]int32\n", array("A", "int32_t", 3, 16, 4) + "A a;", "a: A has 16 bytes at multiples of 4, and [3]int32 of the lowered form 12 at multiples of 4"},
		{"an array with another name", "global @a [3]int32\n", strings.Replace(array("A", "int32_t", 3, 12, 4), "a[", "b[", 1) + "A a;", "a: A is no array of 3 elements"},
		{"an array with a field behind it", "global @a [3]int32\n", strings.Replace(array("A", "int32_t", 3, 12, 4), "a[3];", "a[3]; int32_t b;", 1) + "A a;", "a: A is no array of 3 elements"},
		{"a number for an array", "global @a [3]int32\n", strings.Replace(array("A", "int32_t", 3, 12, 4), "a[3];", "a;", 1) + "A a;", "a: A is no array of 3 elements"},
		{"an array of no elements", "global @a [0]int32\n", "typedef struct A A;\nstruct A { int32_t a[1]; };\nA a;", ""},
		{"an array of no elements of another type", "global @a [0]int32\n", "typedef struct A A;\nstruct A { int64_t a[1]; };\nA a;", "a: the C has the type int64_t, and the lowered form int32"},
		{"an array of no elements with another name", "global @a [0]int32\n", "typedef struct A A;\nstruct A { int32_t b[1]; };\nA a;", "a: [0]int32 has no size in the lowered form, and A is not the struct of C for that"},
		{"an array of no elements with a field behind it", "global @a [0]int32\n", "typedef struct A A;\nstruct A { int32_t a[1]; int32_t b; };\nA a;", "a: [0]int32 has no size in the lowered form, and A is not the struct of C for that"},
		{"an array of no elements that is a number", "global @a [0]int32\n", "typedef struct A A;\nstruct A { int32_t a; };\nA a;", "a: [0]int32 has no size in the lowered form, and A is not the struct of C for that"},
		{"an array of no elements with a layout", "global @a [0]int32\n", array("A", "int32_t", 1, 4, 4) + "A a;", "a: [0]int32 has no size in the lowered form, and A is not the struct of C for that"},
		{"an array of elements without a size", noneLow + "global @a [3]Nothing\n", "typedef struct A A;\nstruct A { uint8_t none; };\nA a;", ""},
		{"an array of elements without a size as an array", noneLow + "global @a [3]Nothing\n", "typedef struct N N;\ntypedef struct A A;\nstruct N { uint8_t none; };\nstruct A { N a[1]; };\nA a;", "a: [3]Nothing has no size in the lowered form, and A is not the struct of C for that"},

		{"a function", "global @a func(int64, ptr) bool\n", "typedef bool (*f)(int64_t, void *);\nf a;", ""},
		{"a function twice", "global @a func(int64) bool\nglobal @b func(int64) bool\n", "typedef bool (*f)(int64_t);\nf a; f b;", ""},
		{"a function for two", "global @a func(int64) bool\nglobal @b func(int32) bool\n", "typedef bool (*f)(int64_t);\nf a; f b;", "b: the C has the type f, and the lowered form func(int32) bool: elsewhere it is func(int64) bool"},
		{"a function with another parameter", "global @a func(int64, ptr) bool\n", "typedef bool (*f)(int64_t, uint64_t);\nf a;", "a: the C has the type uint64_t, and the lowered form ptr"},
		{"a function with a parameter missing", "global @a func(int64, ptr) bool\n", "typedef bool (*f)(int64_t);\nf a;", "a: the function of C has 1 parameters, and the one of the lowered form 2"},
		{"a function with a parameter too many", "global @a func(int64) bool\n", "typedef bool (*f)(int64_t, void *);\nf a;", "a: the function of C has 2 parameters, and the one of the lowered form 1"},
		{"a function with another result", "global @a func(int64) bool\n", "typedef void (*f)(int64_t);\nf a;", "a: the C has the type void, and the lowered form bool"},
		{"an address for a function", "global @a func(int64) bool\n", "void *a;", "a: the C has the type void *, and the lowered form func(int64) bool"},
		{"a function for an address", "global @a ptr\n", "typedef bool (*f)(int64_t);\nf a;", "a: the C has the type f, and the lowered form ptr"},
	} {
		p, f := typesOf(t, c.low, c.c)
		ts := &types{f: f, pairs: map[string]*lowered.Type{}}
		var said []string
		for i, v := range f.variables {
			if why := ts.pair(v.typ, p.Globals[i].Type); why != "" {
				said = append(said, v.name+": "+why)
			}
		}
		if got := strings.Join(said, "; "); got != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.name, got, c.want)
		}
	}
}

// TestSignatures is what is not a type of a variable: a function that takes any
// number of values, and one that the C does not have.
func TestSignatures(t *testing.T) {
	number := &lowered.Type{Kind: lowered.Int64}
	l := &lowered.Type{Kind: lowered.Func, Params: []*lowered.Type{number}, Result: number}
	c := &ctype{kind: s64Kind}
	for _, x := range []struct {
		s    *signature
		want string
	}{
		{&signature{params: []*ctype{c}, result: c}, ""},
		{&signature{params: []*ctype{c}, result: c, variadic: true}, "the function of C has 1 parameters, and the one of the lowered form 1"},
		{nil, "the C has no such type of a function"},
	} {
		if got := (&types{f: &file{}}).signature(x.s, l); got != x.want {
			t.Errorf("%+v: %s", x.s, got)
		}
	}
}

// TestSizes is the size of a type of C, and whether the type has none.
func TestSizes(t *testing.T) {
	ts := &types{f: &file{structs: map[string]*structure{"Pair": {layout: true, size: 16}, "None": {size: 5}}}, address: lowered.Address(8)}
	pair, none, gone := &ctype{kind: structKind, name: "Pair"}, &ctype{kind: structKind, name: "None"}, &ctype{kind: structKind, name: "Gone"}
	for _, c := range []struct {
		typ   *ctype
		size  int64
		empty bool
		is    string // address, float, signed, unsigned
	}{
		{&ctype{kind: boolKind}, 1, false, ""}, {&ctype{kind: s8Kind}, 1, false, "s"}, {&ctype{kind: u8Kind}, 1, false, "u"},
		{&ctype{kind: s16Kind}, 2, false, "s"}, {&ctype{kind: u16Kind}, 2, false, "u"}, {&ctype{kind: s32Kind}, 4, false, "s"}, {&ctype{kind: u32Kind}, 4, false, "u"},
		{&ctype{kind: f32Kind}, 4, false, "f"}, {&ctype{kind: f64Kind}, 8, false, "f"}, {&ctype{kind: s64Kind}, 8, false, "s"}, {&ctype{kind: u64Kind}, 8, false, "u"},
		{&ctype{kind: nullKind}, 8, false, "a"}, {&ctype{kind: pointerKind, elem: pair}, 8, false, "a"}, {&ctype{kind: functionKind}, 8, false, "a"},
		{pair, 16, false, ""}, {none, 1, true, ""}, {gone, 1, true, ""},
		{&ctype{kind: arrayKind, elem: pair, count: 3}, 48, false, ""}, {&ctype{kind: arrayKind, elem: &ctype{kind: u16Kind}, count: 5}, 10, false, ""},
	} {
		is := ""
		for _, x := range []struct {
			is   bool
			name string
		}{{c.typ.address(), "a"}, {c.typ.float(), "f"}, {c.typ.signed(), "s"}, {c.typ.unsigned(), "u"}} {
			if x.is {
				is += x.name
			}
		}
		if size, empty := ts.size(c.typ), ts.empty(c.typ); size != c.size || empty != c.empty || is != c.is {
			t.Errorf("%v has %d bytes, is without a size: %t, is %q", c.typ, size, empty, is)
		}
	}
	if basic := ts.basic(&ctype{kind: pointerKind, elem: pair}); basic.Kind != lowered.Ptr {
		t.Errorf("an address has the values of %s", basic)
	}
	if basic := ts.basic(&ctype{kind: u16Kind}); basic.Kind != lowered.Uint16 {
		t.Errorf("an uint16_t has the values of %s", basic)
	}
}

// TestSameType compares two types of C.
func TestSameType(t *testing.T) {
	number, wide := &ctype{kind: s32Kind}, &ctype{kind: s64Kind}
	list := []*ctype{number, wide, {kind: s32Kind, volatile: true}, {kind: s32Kind, atomic: true}, {kind: pointerKind, elem: number}, {kind: pointerKind, elem: wide},
		{kind: structKind, name: "A"}, {kind: structKind, name: "B"}, {kind: functionKind, name: "A"}, {kind: arrayKind, elem: number, count: 2}, {kind: arrayKind, elem: number, count: 3}}
	for i, a := range list {
		for j, b := range list {
			again := *b
			if sameType(a, &again) != (i == j) {
				t.Errorf("%v and %v are one type: %t", a, b, i != j)
			}
		}
	}
}

// TestVerdict is what people read of a function.
func TestVerdict(t *testing.T) {
	for _, c := range []struct {
		v    Verdict
		want string
	}{
		{Verdict{Taken: true, Shown: true}, "taken as written"}, {Verdict{Shown: true, Line: 5}, "shown"},
		{Verdict{Why: "x"}, "not shown: x"}, {Verdict{Why: "x", Line: 1}, "not shown: line 1: x"},
	} {
		if got := c.v.String(); got != c.want {
			t.Errorf("%q, want %q", got, c.want)
		}
	}
}
