package c

import (
	"fmt"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/check/lowered"
)

// TestPositions says where a function is wrong: in which line of the C, and at which
// statement of the source.
// covers c: VR-1996
func TestPositions(t *testing.T) {
	const low = `func @f "f" (%b bool) int64 { !1:2:3
	@number = 1 !10:1
	if %b { !20:2
		@number = 2 !21:3
	}
	loop A { !30:4
		if %b { !31:5
			break A !32:6
		}
		@number = 3 !33:7
	}
	return 4 !40:8
}
`
	const c = `static int64_t f(bool b) {
    int64_t result = INT64_C(0);
    bool left = false;
    bool done = false;
    number = INT64_C(1);
    if (b) {
        number = INT64_C(2);
    } else {
    }
    left = false;
    while (!(left)) {
        if (b) {
            left = true;
        } else {
        }
        if (!(left)) {
            number = INT64_C(3);
        }
    }
    result = INT64_C(4);
    done = true;
    return result;
}
`
	around, _ := blocks(t)
	for _, x := range []struct{ name, low, now, c, by, want string }{
		{"nothing", "", "", "", "", "shown"},
		{"a type", "if %b { !20:2", "if 5 { !20:2", "", "", "line 1, 1:20:2: the lowered form does not fit its types: the condition is of the type int64"},
		{"a variable", "", "", "left = false;\n    bool", "left = true;\n    bool", "line 3, 0:0:0: the variable left does not start as zero"},
		{"a statement", "", "", "INT64_C(1)", "INT64_C(9)", "line 5, 1:10:1: writes 9, and the lowered form 1"},
		{"a statement in an if", "", "", "INT64_C(2)", "INT64_C(9)", "line 7, 1:21:3: writes 9, and the lowered form 2"},
		{"a statement in a loop", "", "", "INT64_C(3)", "INT64_C(9)", "line 17, 1:33:7: writes 9, and the lowered form 3"},
		{"the last statement in a loop", "", "", "        if (!(left)) {\n            number = INT64_C(3);\n        }\n", "", "line 13, 1:33:7: the C has nothing for a statement"},
		{"a statement missing at the end of an if", "", "", "        number = INT64_C(2);\n", "", "line 6, 1:21:3: the C has nothing for a statement"},
		{"the flag of a break", "", "", "            left = true;", "            left = false;", "line 13, 1:32:6: the C does not set the flag of a `break` or a `return`"},
		{"the question of a loop", "", "", "while (!(left))", "while (!(done))", "line 11, 1:30:4: asks for done, and what can be set is left"},
		{"the loop", "", "", "while (!(left))", "if (left)", "line 11, 1:30:4: a loop or a block of the lowered form is none in the C"},
		{"no clearing", "", "", "    left = false;\n    while", "    while", "line 10, 1:30:4: the flag of A is not cleared in front of it"},
		{"the result", "", "", "INT64_C(4)", "INT64_C(9)", "line 20, 1:40:8: returns 9, and the lowered form 4"},
		{"the flag of the return", "", "", "    done = true", "    left = true", "line 21, 1:40:8: the flag left stands for two things, or two flags for one"},
	} {
		p, text := whole(t, around, block{"f", strings.Replace(low, x.low, x.now, 1), strings.Replace(c, x.c, x.by, 1)})
		r, err := Check(p, text)
		if err != nil {
			appErr, _ := errors.FromError(err)
			t.Errorf("%s: %v: %v", x.name, err, appErr.Metadata)
			continue
		}
		v := r.Functions[len(r.Functions)-1]
		got := fmt.Sprintf("line %d, %d:%d:%d: %s", v.Line-strings.Count(text[:strings.LastIndex(text, "static int64_t f(")], "\n"), v.Pos.File, v.Pos.Line, v.Pos.Column, v.Why)
		if v.Shown {
			got = "shown"
		}
		if got != x.want {
			t.Errorf("%s:\n got %s\nwant %s", x.name, got, x.want)
		}
	}
}

// TestForeign compares calls of functions of C. The prototype in the C file is the one
// of the first use, and says other types than the lowered form where another use
// has other ones: then the result needs a cast, and what a cast of C leaves open is
// not shown.
// covers c: VR-1996
func TestForeign(t *testing.T) {
	const types = `file 1 "x"
type Context size 8 align 8 builtin {
	route ptr at 0
}
type Pair size 16 align 8 {
	a int64 at 0
	b int32 at 8
}
type Other size 16 align 8 {
	a int64 at 0
	b int32 at 8
}
type Nothing size 0 align 1 {
}
func @check "runtime.check" (%ctx *Context, %kind int32, %a int64, %b int64, %c int64) void extern "check"
`
	const structs = `typedef struct vr_ctx vr_ctx;
typedef struct Pair Pair;
typedef struct Other Other;
typedef struct Nothing Nothing;
typedef struct Gone Gone;
typedef struct Loose Loose;
typedef int64_t (*fn_1)(int64_t);
typedef uint64_t (*fn_2)(int64_t);
struct vr_ctx { void *route; };
_Static_assert(sizeof(vr_ctx) == 8 && _Alignof(vr_ctx) == 8 && offsetof(vr_ctx, route) == 0, "");
struct Pair { int64_t a; int32_t b; };
_Static_assert(sizeof(Pair) == 16 && _Alignof(Pair) == 8 && offsetof(Pair, a) == 0 && offsetof(Pair, b) == 8, "");
struct Other { int64_t a; int32_t b; };
_Static_assert(sizeof(Other) == 16 && _Alignof(Other) == 8 && offsetof(Other, a) == 0 && offsetof(Other, b) == 8, "");
struct Nothing { uint8_t none; };
struct Loose { int64_t a; int64_t b; };
static _Noreturn void vr_panic(vr_ctx *ctx, int32_t kind, int64_t a, int64_t b, int64_t c);
void check(vr_ctx *ctx, int32_t kind, int64_t a, int64_t b, int64_t c);
`
	const panics = "static _Noreturn void vr_panic(vr_ctx *ctx, int32_t kind, int64_t a, int64_t b, int64_t c) {\n    check(ctx, kind, a, b, c);\n    while (true) {\n    }\n}\n"
	// The function f of the lowered form and of the C, with the function ext of C:
	// what it takes and gives, and the statement.
	for _, c := range []struct {
		name         string
		ext, f, call string // of the lowered form
		proto        string // of ext
		cf, c        string
		want         string
	}{
		{"a number", "(%a int64) int64", "(%x int64)", "%x = call fn(@ext)(%x)", "int64_t ext(int64_t a);", "int64_t x", "x = ext(x);", "shown"},
		{"a number without a sign", "(%a int64) int64", "(%x int64)", "%x = call fn(@ext)(%x)", "uint64_t ext(int64_t a);", "int64_t x", "x = vr_s64(ext(x));", "shown"},
		{"a number without a sign and no cast", "(%a int64) int64", "(%x int64)", "%x = call fn(@ext)(%x)", "uint64_t ext(int64_t a);", "int64_t x", "x = ext(x);", "a uint64_t is kept as a int64_t, which C would convert"},
		{"a cast that C leaves open", "(%a int64) int64", "(%x int64)", "%x = call fn(@ext)(%x)", "uint64_t ext(int64_t a);", "int64_t x", "x = (int64_t)ext(x);", "line 1: a uint64_t may not fit into a int64_t, and C11 leaves open what the cast gives"},
		{"a number with a sign", "(%a int64) uint8", "(%x int64, %y uint8)", "%y = call fn(@ext)(%x)", "int8_t ext(int64_t a);", "int64_t x, uint8_t y", "y = (uint8_t)ext(x);", "shown"},
		{"a number for a bool", "(%a int64) bool", "(%x int64, %y bool)", "%y = call fn(@ext)(%x)", "uint8_t ext(int64_t a);", "int64_t x, bool y", "y = (bool)ext(x);", "the result of the call is (0 below+less|below+greater|above+less|above+greater what the call gives)"},
		{"a bool for a number", "(%a int64) uint8", "(%x int64, %y uint8)", "%y = call fn(@ext)(%x)", "bool ext(int64_t a);", "int64_t x, uint8_t y", "y = (uint8_t)ext(x);", "shown"},
		{"a shorter number", "(%a int64) int64", "(%x int64)", "%x = call fn(@ext)(%x)", "int32_t ext(int64_t a);", "int64_t x", "x = (int64_t)ext(x);", "the result of the call is a int32_t, and in the lowered form a int64"},
		{"a longer number", "(%a int64) uint32", "(%x int64, %y uint32)", "%y = call fn(@ext)(%x)", "uint64_t ext(int64_t a);", "int64_t x, uint32_t y", "y = (uint32_t)ext(x);", "the result of the call is a uint64_t, and in the lowered form a uint32"},
		{"a float for a number", "(%a int64) uint64", "(%x int64, %y uint64)", "%y = call fn(@ext)(%x)", "double ext(int64_t a);", "int64_t x, uint64_t y", "y = (uint64_t)ext(x);", "the result of the call is a double, and in the lowered form a uint64"},
		{"a number for a float", "(%a int64) float64", "(%x int64, %y float64)", "%y = call fn(@ext)(%x)", "int64_t ext(int64_t a);", "int64_t x, double y", "y = (double)ext(x);", "the result of the call is a int64_t, and in the lowered form a float64"},
		{"a float32 for a float64", "(%a int64) float64", "(%x int64, %y float64)", "%y = call fn(@ext)(%x)", "float ext(int64_t a);", "int64_t x, double y", "y = (double)ext(x);", "the result of the call is a float, and in the lowered form a float64"},
		{"a float64", "(%a int64) float64", "(%x int64, %y float64)", "%y = call fn(@ext)(%x)", "double ext(int64_t a);", "int64_t x, double y", "y = ext(x);", "shown"},
		{"nothing for a number", "(%a int64) int64", "(%x int64)", "%x = call fn(@ext)(%x)", "void ext(int64_t a);", "int64_t x", "x = (int64_t)ext(x);", "the result of the call is a void, and in the lowered form a int64"},
		{"a struct for a number", "(%a int64) int64", "(%x int64)", "%x = call fn(@ext)(%x)", "Pair ext(int64_t a);", "int64_t x", "x = (int64_t)ext(x);", "the result of the call is a Pair, and in the lowered form a int64"},
		{"an address", "(%a int64) *int64", "(%x int64, %y *int64)", "%y = call fn(@ext)(%x)", "void *ext(int64_t a);", "int64_t x, int64_t *y", "y = (int64_t *)ext(x);", "shown"},
		{"an address without a cast", "(%a int64) *int64", "(%x int64, %y *int64)", "%y = call fn(@ext)(%x)", "void *ext(int64_t a);", "int64_t x, int64_t *y", "y = ext(x);", "a void * is kept as a int64_t *, which C would convert"},
		{"a struct", "(%a int64) Pair", "(%x int64, %y Pair)", "%y = call fn(@ext)(%x)", "Pair ext(int64_t a);", "int64_t x, Pair y", "y = ext(x);", "shown"},
		{"another struct", "(%a int64) Pair", "(%x int64, %y Pair)", "%y = call fn(@ext)(%x)", "Other ext(int64_t a);", "int64_t x, Pair y", "y = ext(x);", "a Other is kept as a Pair, which C would convert"},
		{"a struct by way of a helper", "(%a int64) Pair", "(%x int64, %y Pair)", "%y = call fn(@ext)(%x)", "Pair ext(int64_t a);", "int64_t x, Pair y", "y = vr_s64(ext(x));", "a int64_t is kept as a Pair, which C would convert"},
		{"a type without a size", "(%a int64) Nothing", "(%x int64, %y Nothing)", "%y = call fn(@ext)(%x)", "Nothing ext(int64_t a);", "int64_t x, Nothing y", "(void)ext(x);", "shown"},
		{"a type without a size that is kept", "(%a int64) Nothing", "(%x int64, %y Nothing)", "%y = call fn(@ext)(%x)", "Nothing ext(int64_t a);", "int64_t x, Nothing y", "y = ext(x);", "the C keeps the result of a call, and the lowered form does not"},
		{"a result that is dropped", "(%a int64) int64", "(%x int64)", "call fn(@ext)(%x)", "int64_t ext(int64_t a);", "int64_t x", "(void)ext(x);", "shown"},
		{"a result that is kept and not wanted", "(%a int64) int64", "(%x int64)", "call fn(@ext)(%x)", "int64_t ext(int64_t a);", "int64_t x", "x = ext(x);", "the C keeps the result of a call, and the lowered form does not"},

		{"more values than the prototype has", "(%a int64, %b int64) int64", "(%x int64)", "%x = call fn(@ext)(%x, 5)", "int64_t ext(int64_t a, ...);", "int64_t x", "x = ext(x, INT64_C(5));", "shown"},
		{"more values with another one", "(%a int64, %b int64) int64", "(%x int64)", "%x = call fn(@ext)(%x, 5)", "int64_t ext(int64_t a, ...);", "int64_t x", "x = ext(x, INT64_C(6));", "argument 2 of the call is 6, and the lowered form 5"},
		{"more values, and one too many", "(%a int64, %b int64) int64", "(%x int64)", "%x = call fn(@ext)(%x, 5)", "int64_t ext(int64_t a, ...);", "int64_t x", "x = ext(x, INT64_C(5), INT64_C(5));", "the call has 3 arguments, and in the lowered form 2"},
		{"more values, and one missing", "(%a int64, %b int64) int64", "(%x int64)", "%x = call fn(@ext)(%x, 5)", "int64_t ext(int64_t a, ...);", "int64_t x", "x = ext(x);", "the call has 1 arguments, and in the lowered form 2"},
		{"fewer values than the prototype has", "(%a int64) int64", "(%x int64)", "%x = call fn(@ext)(%x)", "int64_t ext(int64_t a, int64_t b);", "int64_t x", "x = ext(x);", "the call has 1 arguments, and in the lowered form 1"},
		{"more values than a prototype without more", "(%a int64, %b int64) int64", "(%x int64)", "%x = call fn(@ext)(%x, 5)", "int64_t ext(int64_t a);", "int64_t x", "x = ext(x, INT64_C(5));", "the call has 2 arguments, and in the lowered form 2"},
		{"a value of another type", "(%a int64) int64", "(%x int64)", "%x = call fn(@ext)(%x)", "int64_t ext(uint64_t a);", "int64_t x", "x = ext((uint64_t)x);", "shown"},
		{"a value read from memory that the lowered form does not read", "(%a int64) int64", "(%x int64, %p *int64)", "%x = call fn(@ext)(0)", "int64_t ext(int64_t a);", "int64_t x, int64_t *p", "x = ext(vr_and_s64((*p), INT64_C(0)));", "reads memory that the lowered form does not read: mem64[&p]"},

		{"a call through an address", "() void", "(%x int64, %g func(int64) int64)", "%x = call %g(%x)", "void ext(void);", "int64_t x, fn_1 g", "x = (g)(x);", "shown"},
		{"a call through an address of another type", "() void", "(%x int64, %g func(int64) int64)", "%x = call %g(%x)", "void ext(void);", "int64_t x, fn_1 g", "x = vr_s64(((fn_2)g)(x));", "the C has the type uint64_t, and the lowered form int64"},
		{"a field of a struct without a body", "() void", "(%x int64, %p *int64)", "%x = (*%p)", "void ext(void);", "int64_t x, int64_t *p", "x = (*(Gone *)p).a;", "Gone has no body"},
		{"a field whose place nobody says", "() void", "(%x int64, %p *int64)", "%x = (*%p)", "void ext(void);", "int64_t x, int64_t *p", "x = (*(Loose *)p).a;", "Loose has no field a with a known place"},
		{"the field of another struct at the same place", "() void", "(%x int64, %p *int64)", "%x = (*%p)", "void ext(void);", "int64_t x, int64_t *p", "x = (*(Pair *)p).a;", "shown"},
		{"a register with the address of another struct", "() void", "(%x *Pair, %p **Pair)", "%x = atomic registerload(%p)", "void ext(void);", "Pair *x, Pair **p", "x = *(Other *volatile *)p;", "a Other * is kept as a Pair *, which C would convert"},
		{"a register with an address", "() void", "(%x *Pair, %p **Pair)", "%x = atomic registerload(%p)", "void ext(void);", "Pair *x, Pair **p", "x = *(Pair *volatile *)p;", "shown"},
		{"an address that is a number", "() void", "(%x int64, %g func(int64) int64)", "%x = call %g(%x)", "void ext(void);", "int64_t x, fn_1 g", "x = ((uintptr_t)g)(x);", "calls a uint64_t"},
	} {
		low := "varemara lowered 2\n" + types + "func @ext \"ext\" " + c.ext + " extern \"ext\"\nfunc @f \"f\" " + c.f + " void {\n\t" + c.call + "\n}\ncheck @check\nend 4 0 0 3\n"
		p, err := lowered.Read([]byte(low))
		if err != nil {
			appErr, _ := errors.FromError(err)
			t.Errorf("%s: %v: %v", c.name, err, appErr.Metadata)
			continue
		}
		text := head + structs + c.proto + "\nstatic void f(" + c.cf + ");\n" + panics + "static void f(" + c.cf + ") {\n    " + c.c + "\n}\n"
		r, err := Check(p, text)
		if err != nil {
			appErr, _ := errors.FromError(err)
			t.Errorf("%s: %v: %v", c.name, err, appErr.Metadata)
			continue
		}
		first := strings.Count(text[:strings.LastIndex(text, "static void f(")], "\n") + 1
		got := relative(t, strings.Join(append([]string{r.Functions[2].Why}, r.Problems...), "; "), first)
		if r.Shown() {
			got = "shown"
		}
		if got != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.name, got, c.want)
		}
	}
}

// TestForeignPrototypes changes the prototype of a function of C: where its "..."
// begins, and its name for the linker, which one with a "$" has beside the one in C.
// covers c: VR-1996
func TestForeignPrototypes(t *testing.T) {
	around, list := blocks(t)
	var call block
	for _, b := range list {
		if b.name == "callVariadic" {
			call = b
		}
	}
	const own, linked = "int32_t report(uint8_t * format, ...);", `int32_t vr_c1_report_NEW(uint8_t *format, ...) __asm__("report$NEW");`
	for _, x := range []struct{ name, prototype, want string }{
		{"as it is", own, ""},
		{"no ...", "int32_t report(uint8_t *format, int64_t x, double y, double z, uint8_t *last);", "the ... of report begins behind 1 parameters in the lowered form"},
		{"a ... further on", "int32_t report(uint8_t *format, int64_t x, ...);", "the ... of report begins behind 1 parameters in the lowered form"},
		{"a name with a $", linked, ""},
		{"a name with a $ on macOS", strings.Replace(linked, `"report`, `"_report`, 1), ""},
		{"another name for the linker", strings.Replace(linked, "$NEW", "$OLD", 1), "report$OLD is called report$NEW in the lowered form, and other files know it by that name"},
		{"no name for the linker", strings.Replace(linked, ` __asm__("report$NEW")`, "", 1), "vr_c1_report_NEW is called report$NEW in the lowered form, and other files know it by that name"},
		{"a name for the linker without need", strings.Replace(own, ";", ` __asm__("other");`, 1), "other is called report in the lowered form, and other files know it by that name"},
	} {
		around, b, name := around, call, "report"
		if strings.Contains(x.prototype, "vr_c1") {
			name = "vr_c1_report_NEW"
			around = strings.Replace(around, `extern "report"`, `extern "report$NEW"`, 1)
			b.c = strings.Replace(b.c, "report(", name+"(", 1)
		}
		p, text := whole(t, around, b)
		if !strings.Contains(text, own) {
			t.Fatalf("the file has no %s", own)
		}
		r, err := Check(p, strings.Replace(text, own, x.prototype, 1))
		if err != nil {
			appErr, _ := errors.FromError(err)
			t.Errorf("%s: %v: %v", x.name, err, appErr.Metadata)
			continue
		}
		var got string
		if len(r.Problems) > 0 {
			_, got, _ = strings.Cut(r.Problems[0], ": ")
		} else if v := r.Functions[len(r.Functions)-1]; !v.Shown {
			got = v.Why
		}
		if got != x.want {
			t.Errorf("%s: %q, want %q", x.name, got, x.want)
		}
	}
}
