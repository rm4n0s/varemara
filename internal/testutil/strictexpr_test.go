package testutil

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// typedC is what the pieces of C of TestCheckTypes stand after.
const typedC = `
typedef struct point point;
typedef int64_t (*vr_fn)(void *ctx, int32_t n);
struct __attribute__((packed)) point { _Alignas(8) int32_t x; uint8_t b[4]; point *next; vr_fn call; double f; };
_Static_assert(sizeof(point) == 40, "the size");
int32_t puts2(const uint8_t *s);
int32_t open2(const uint8_t *s, int32_t flags, ...);
int32_t link2(int32_t n) __asm__("link$2");
static const point origin = {0, {0}, NULL, NULL, 0.0};
int64_t total = INT64_C(0);
static inline int32_t vr_s32(uint32_t x) { return x <= (uint32_t)INT32_MAX ? (int32_t)x : -1 - (int32_t)~x; }
static inline int32_t vr_add_s32(int32_t x, int32_t y) { return vr_s32((uint32_t)x + (uint32_t)y); }
`

// TestCheckTypes: what SC-2, SC-6, SC-7 and SC-10 find in the body of a function with
// parameters of several types, and that they find nothing in what is right.
func TestCheckTypes(t *testing.T) {
	tests := []struct {
		name string
		body string
		want string // the findings of both rules, with their lines from the body on
	}{
		{"right", `
    int64_t i = INT64_C(0);
    uint8_t *volatile q = p->b;
    bool ok = a < b && !flag;
    s8 = (int8_t)-5;
    s8 = (int8_t)(s8 & (int8_t)~s8);
    s8 = (int8_t)((int8_t)(s8 | s8) ^ s8);
    total = (int64_t)u32 == INT64_C(0) ? (int64_t)a : (int64_t)(int32_t)INT8_MAX;
    u32 = (u32 + (uint32_t)1) >> n;
    u8 = (uint8_t)((uint32_t)u8 * (uint32_t)u8);
    (*p).b[2] = (uint8_t)7;
    a = p->x;
    a = vr_add_s32(a, (*p).next->x);
    d = d * 0x1p+0 + (double)f;
    f = -f;
    total = p->call(NULL, a);
    i = p->next->call(p, 5);
    void *any = (void *)p;
    any = p;
    p = NULL;
    p = (point *)&origin;
    q = q + i;
    i = -INT64_C(5);
    ok = p == NULL || p->next != p;
    while (ok) { ok = flag ? false : a == 0; }
    switch (a) { case 1: a = 2; break; default: break; }
    *(int32_t volatile *)&a = open2(&u8, 1) == 2 ? open2(&u8, a, 5) : open2(&u8, a, u64, p);
    *p = (point){0};
    u64 = sizeof(point) + offsetof(point, x);
    (void)puts2(&u8);`, ""},

		{"signed sum", "a = a + b;", "SC-2 1: + on int32_t in f"},
		{"signed product", "total = total * total;", "SC-2 1: * on int64_t in f"},
		{"signed division", "a = a / b;", "SC-2 1: / on int32_t in f"},
		{"signed shift", "a = a >> n;", "SC-2 1: >> on int32_t in f"},
		{"signed negation", "a = -a;", "SC-2 1: - on int32_t in f"},
		{"signed step", "a++;\n--a;", "SC-2 1: ++ on int32_t in f; SC-2 2: -- on int32_t in f"},
		{"signed assignment", "a += b;", "SC-2 1: + on int32_t in f"},
		{"a small number is widened to an int", "u8 = (uint8_t)(u8 * u8);", "SC-2 1: * on uint8_t in f"},
		{"in an index", "a = (int32_t)p->b[a - b];", "SC-2 1: - on int32_t in f"},
		{"in a condition", "if (a - b == 0) { a = b; }", "SC-2 1: - on int32_t in f"},
		{"in an argument", "(void)puts2(p->b + (a % b));", "SC-2 1: % on int32_t in f"},

		{"cast to a smaller type", "a = (int32_t)total;", "SC-2 1: a cast of int64_t to int32_t in f"},
		{"cast of a number without a sign", "total = (int64_t)u64;", "SC-2 1: a cast of uint64_t to int64_t in f"},
		{"cast of a float", "a = (int32_t)d;", "SC-2 1: a cast of double to int32_t in f"},
		{"cast of a pointer", "total = (int64_t)p;", "SC-2 1: a cast of a pointer to int64_t in f"},
		{"cast of a widened sum", "s8 = (int8_t)(s8 & u8);", "SC-2 1: a cast of int32_t to int8_t in f; SC-7 1: int8_t & uint8_t"},

		{"assignment", "total = a;", "SC-7 1: int32_t becomes int64_t without a cast"},
		{"start value", "uint32_t v = a;", "SC-7 1: int32_t becomes uint32_t without a cast"},
		{"constant", "total = 5;", "SC-7 1: int32_t becomes int64_t without a cast"},
		{"small constant", "u8 = 5;", "SC-7 1: int32_t becomes uint8_t without a cast"},
		{"float", "f = d;", "SC-7 1: double becomes float without a cast"},
		{"integer to float", "d = a;", "SC-7 1: int32_t becomes double without a cast"},
		{"argument of a function with another name for the linker", "a = link2(s8);", "SC-7 1: int8_t becomes int32_t without a cast"},
		{"argument", "a = vr_add_s32(s8, a);", "SC-7 1: int8_t becomes int32_t without a cast"},
		{"argument of a pointer", "total = p->call(NULL, u32);", "SC-7 1: uint32_t becomes int32_t without a cast"},
		{"too few arguments", "a = vr_add_s32(a);", "SC-7 1: a call with 1 arguments of a function with 2"},
		{"result", "return total;", "SC-7 1: int64_t becomes int32_t without a cast"},
		{"comparison", "flag = total == 0;", "SC-7 1: int64_t == int32_t"},
		{"small comparison", "flag = u8 < 5;", "SC-7 1: uint8_t < int32_t"},
		{"two kinds", "u32 = u32 & a;", "SC-7 1: uint32_t & int32_t"},
		{"widened result", "u8 = u8 & u8;", "SC-7 1: int32_t becomes uint8_t without a cast"},
		{"widened choice", "s8 = flag ? s8 : s8;", "SC-7 1: int32_t becomes int8_t without a cast"},
		{"two choices", "a = flag ? a : u32;", "SC-7 1: int32_t ?: uint32_t"},
		{"number as condition", "while (a) { a = 0; }", "SC-7 1: int32_t is a condition"},
		{"truth value as number", "a = flag;", "SC-7 1: bool becomes int32_t without a cast"},
		{"numbers of truth values", "flag = flag | flag;", "SC-7 1: int32_t becomes bool without a cast"},
		{"element", "p->b[0] = a;", "SC-7 1: int32_t becomes uint8_t without a cast"},
		{"atomic", "atomic_store((_Atomic(int64_t) *)&total, a);", "SC-6 1: int64_t * becomes an atomic int64_t *; SC-7 1: int32_t becomes int64_t without a cast"},
		{"atomic, right but for the pointer", "a = atomic_load((_Atomic(int32_t) *)&a);\nflag = atomic_compare_exchange_strong((_Atomic(int32_t) *)&a, &b, a);\na = atomic_fetch_add((_Atomic(int32_t) *)&a, b);",
			"SC-6 1: int32_t * becomes an atomic int32_t *; SC-6 2: int32_t * becomes an atomic int32_t *; SC-6 3: int32_t * becomes an atomic int32_t *"},
		{"atomic, of another value", "flag = atomic_compare_exchange_strong((_Atomic(int32_t) *)&a, &total, a);",
			"SC-6 1: int32_t * becomes an atomic int32_t *; SC-6 1: int64_t * becomes int32_t *"},
		{"atomic, of an object that is none", "a = atomic_load(&a);", "SC-7 1: atomic_load of an object that is not atomic"},
		{"too few arguments before the others", "(void)open2(&u8);", "SC-7 1: a call with 1 arguments of a function with 2"},
		{"NULL behind the ...", "(void)open2(&u8, a, NULL, NULL);\n(void)open2(&u8, a, (uint8_t *)(NULL), (void *)NULL);",
			"SC-7 1: NULL behind the ... of a function without a cast; SC-7 1: NULL behind the ... of a function without a cast"},
		{"number as pointer", "p = a;", "SC-6 1: int32_t becomes point *; SC-7 1: int32_t becomes a pointer without a cast"},

		{"a type for a void pointer", "void *v = p;\np = (point *)v;", "SC-6 2: void * becomes point *"},
		{"the same without a cast", "void *v = p;\np = v;", "SC-6 2: void * becomes point *"},
		{"another type", "a = *(int32_t *)p;", "SC-6 1: point * becomes int32_t *"},
		{"another sign", "a = *(int32_t *)&u32;", "SC-6 1: uint32_t * becomes int32_t *"},
		{"a pointer of a number", "p = (point *)u64;", "SC-6 1: uint64_t becomes point *"},
		{"a function of a word", "total = ((vr_fn)(void *)p)(p, a);", "SC-6 1: void * becomes a function pointer"},
		{"an argument", "puts2(p);", "SC-6 1: point * becomes uint8_t *; SC-10 1: a result of the type int32_t is dropped"},
		{"the elements of an array", "u8 = *(uint8_t *)p->b;", ""},
		{"the characters of a string", "(void)puts2((const uint8_t *)\"text\" \"more\");", "SC-6 1: int8_t * becomes uint8_t *"},
		{"a pointer to a pointer", "void *v = &p;\n(void)*(void **)v;", "SC-6 2: void * becomes void **"},

		{"a dropped result", "vr_add_s32(a, b);\n(void)vr_add_s32(a, b);\np->call(NULL, a);\na = vr_add_s32(a, b);",
			"SC-10 1: a result of the type int32_t is dropped; SC-10 3: a result of the type int64_t is dropped"},
		{"a value that is no statement", "a == b;", "SC-10 1: a result of the type bool is dropped"},

		{"unknown name", "a = nobody;", "SC-7 1: the check does not know the name nobody"},
		{"unknown field", "a = p->y;", "SC-7 1: the check does not know the field y of point"},
		{"unknown atomic function", "a = atomic_fetch_xor((_Atomic(int32_t) *)&a, a);", "SC-6 1: int32_t * becomes an atomic int32_t *; SC-7 1: the check does not know the name atomic_fetch_xor"},
		{"unknown builtin", "a = __builtin_clz(u32);", "SC-7 1: the check does not know the name __builtin_clz"},
		{"no C", "a = @;", ""},
		{"C that is not read", "a = b c;\na = b;", `SC-7 1: C that the check cannot read, at "c"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			head := typedC + "int32_t f(point *p, int32_t a, int32_t b, uint32_t u32, uint64_t u64, uint64_t n, int8_t s8, uint8_t u8, float f, double d, bool flag) {\n"
			tokens, err := TokenizeC("f.c", []byte(head+tt.body+"\nreturn a;\n}\n"))
			if tt.name == "no C" {
				if err == nil {
					t.Error("the character @ is a token")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, rule := range []struct {
				name  string
				check func([]CToken) []Finding
			}{{"SC-2", CheckArithmetic}, {"SC-6", CheckPointers}, {"SC-7", CheckConversions}, {"SC-10", CheckResults}} {
				for _, f := range rule.check(tokens) {
					got = append(got, fmt.Sprintf("%s %d: %s", rule.name, f.Line-strings.Count(head, "\n"), f.Text))
				}
			}
			if list := strings.Join(got, "; "); list != tt.want {
				t.Errorf("found %q, want %q", list, tt.want)
			}
		})
	}
}

// TestCheckUnionTypes checks how the strict rules read tagged union types and
// their members, including conversions and dropped union results.
func TestCheckUnionTypes(t *testing.T) {
	const head = `typedef union word word;
union word { int64_t wide; int32_t narrow; };
union other { int64_t wide; };
word copy_word(word *p) { return *p; }
void f(word *p) {
`
	tests := []struct {
		name string
		body string
		want []Finding
	}{
		{"copy and cast", "word copy = (union word){0}; *p = copy_word(&copy); p->wide = (int64_t)copy.narrow;", nil},
		{"member conversion", "p->wide = p->narrow;", []Finding{{6, "int32_t becomes int64_t without a cast"}}},
		{"different tag", "union other *next = (union other *)p;", []Finding{{6, "word * becomes other *"}}},
		{"dropped result", "copy_word(p);", []Finding{{6, "a result of the type word is dropped"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens, err := TokenizeC("union.c", []byte(head+tt.body+"\n}\n"))
			if err != nil {
				t.Fatal(err)
			}
			got := slices.Concat(CheckPointers(tokens), CheckConversions(tokens), CheckResults(tokens))
			got = append(got, CheckLibrary([]CFile{{Tokens: tokens}}, 0, Library{})...)
			if !slices.Equal(got, tt.want) {
				t.Errorf("found %v, want %v", got, tt.want)
			}
		})
	}
}

// TestNumberType: the type of a number of C (C11, 6.4.4.1 and 6.4.4.2).
func TestNumberType(t *testing.T) {
	tests := []struct{ text, want string }{
		{"0", "int32_t"}, {"2147483647", "int32_t"}, {"2147483648", "int64_t"}, {"0x7fffffff", "int32_t"}, {"0x80000000", "uint32_t"},
		{"1u", "uint32_t"}, {"1UL", "uint64_t"}, {"1l", "int64_t"}, {"18446744073709551615", "uint64_t"},
		{"1.5", "double"}, {"1.5f", "float"}, {"0x1p+0", "double"}, {"0x1.8p-1f", "float"}, {"1e9", "double"}, {"0xe", "int32_t"},
	}
	for _, tt := range tests {
		if got := numberType(tt.text).String(); got != tt.want {
			t.Errorf("the type of %s is %s, want %s", tt.text, got, tt.want)
		}
	}
}
