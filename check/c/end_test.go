package c

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/check/lowered"
	"github.com/rm4n0s/varemara/check/meaning"
)

// endLow is a program with everything that a C file has besides the functions of
// the lowered form.
const endLow = `file 1 "x"
type Context size 8 align 8 builtin {
	route ptr at 0
}
type runtime_CallFrame size 56 align 8 {
	Fn ptr at 0
	Shape uint64 at 8
	N uint64 at 16
	Words ptr at 24
	Classes ptr at 32
	Ret uint64 at 40
	RetF uint64 at 48
}
type Pair size 16 align 8 {
	a int64 at 0
	b int32 at 8
}
type Nothing size 0 align 1 {
}
data @text "text"
global @number int64
global @other int64 extern "elsewhere"
func @check "runtime.check" (%ctx *Context, %kind int32, %a int64, %b int64, %c int64) void extern "check"
func @reflectCall "reflectCall" (%ctx ptr, %fr *runtime_CallFrame) void extern "vr_reflect_call"
func @install "install" () void extern "vr_asan_install"
func @poison "poison" (%p ptr, %n uint64) void extern "vr_asan_poison"
func @active "active" () int32 extern "vr_asan_active"
func @startThread "startThread" (%p ptr) int32 extern "vr_thread_start"
func @thread "thread" (%ctx *Context, %arg ptr) void {
	return
}
func @given "given" (%ctx *Context) void export "given" {
	return
}
func @takesGiven "takesGiven" (%ctx *Context) void extern "given"
func @again "again" () int32 extern "vr_asan_active"
func @puts "puts" (%p ptr) int32 extern "puts"
func @rt0 "rt0" (%ctx *Context, %n int32, %p ptr) void {
	return
}
func @report "report" (%ctx *Context, %text *uint8, %at uint64, %what *uint8) void {
	return
}
start @rt0
check @check
thread @thread
asanreport @report
shape func(*Context, ptr, Pair, int32, bool, int64, float32, *int64, Nothing, uint16, int8) float64
shape func(*Context) Pair
shape func(*Context, ptr) ptr
shape func(*Context, func(*Context) void) int32
shape func(*Context) void
shape func(*Context) Nothing
shape func(*Context) float32
`

// endC is the C file for it.
const endC = `typedef struct vr_ctx vr_ctx;
typedef struct runtime_CallFrame runtime_CallFrame;
typedef struct Pair Pair;
typedef struct Nothing Nothing;
typedef double (*fn_1)(vr_ctx *, void *, Pair, int32_t, bool, int64_t, float, int64_t *, Nothing, uint16_t, int8_t);
typedef Pair (*fn_2)(vr_ctx *);
typedef void *(*fn_3)(vr_ctx *, void *);
typedef void (*fn_5)(vr_ctx *);
typedef int32_t (*fn_4)(vr_ctx *, fn_5);
typedef Nothing (*fn_6)(vr_ctx *);
typedef float (*fn_7)(vr_ctx *);
struct vr_ctx { void *route; };
_Static_assert(sizeof(vr_ctx) == 8 && _Alignof(vr_ctx) == 8 && offsetof(vr_ctx, route) == 0, "");
struct runtime_CallFrame { void *Fn; uint64_t Shape; uint64_t N; void *Words; void *Classes; uint64_t Ret; uint64_t RetF; };
_Static_assert(sizeof(runtime_CallFrame) == 56 && _Alignof(runtime_CallFrame) == 8 && offsetof(runtime_CallFrame, Fn) == 0 && offsetof(runtime_CallFrame, Shape) == 8 && offsetof(runtime_CallFrame, N) == 16 && offsetof(runtime_CallFrame, Words) == 24 && offsetof(runtime_CallFrame, Classes) == 32 && offsetof(runtime_CallFrame, Ret) == 40 && offsetof(runtime_CallFrame, RetF) == 48, "");
struct Pair { int64_t a; int32_t b; };
_Static_assert(sizeof(Pair) == 16 && _Alignof(Pair) == 8 && offsetof(Pair, a) == 0 && offsetof(Pair, b) == 8, "");
struct Nothing { uint8_t none; };
static _Noreturn void vr_panic(vr_ctx *ctx, int32_t kind, int64_t a, int64_t b, int64_t c);
void check(vr_ctx *ctx, int32_t kind, int64_t a, int64_t b, int64_t c);
static void vr_reflect_call(void *ctx, runtime_CallFrame *fr);
static void vr_asan_install(void);
static void vr_asan_poison(void *p, uintptr_t n);
static int32_t vr_asan_active(void);
int32_t vr_thread_start(void *p);
static void thread(vr_ctx *ctx, void *arg);
void given(vr_ctx *ctx);
int32_t puts(void *p);
static void rt0(vr_ctx *ctx, int32_t n, void *p);
static void report(vr_ctx *ctx, uint8_t *text, uint64_t at, uint8_t *what);
static _Noreturn void vr_panic(vr_ctx *ctx, int32_t kind, int64_t a, int64_t b, int64_t c) {
    check(ctx, kind, a, b, c);
    while (true) {
    }
}
static const uint8_t text[5] = "text";
static int64_t number = INT64_C(0);
extern int64_t elsewhere;
static void thread(vr_ctx *ctx, void *arg) {
    bool done = false;
    done = true;
}
void given(vr_ctx *ctx) {
    bool done = false;
    done = true;
}
static void rt0(vr_ctx *ctx, int32_t n, void *p) {
    bool done = false;
    done = true;
}
static void report(vr_ctx *ctx, uint8_t *text, uint64_t at, uint8_t *what) {
    bool done = false;
    done = true;
}
static void vr_rcall_0(vr_ctx *ctx, void *fn, uint64_t *w, runtime_CallFrame *fr) {
    (void)w;
    (void)fr;
    uint64_t bits = UINT64_C(0);
    *(double *)(&bits) = ((fn_1)(uintptr_t)fn)(ctx, (void *)(uintptr_t)w[0], *(Pair *)(uintptr_t)w[1], vr_s32((uint32_t)w[2]), (bool)((w[3] & UINT64_C(0xff)) != UINT64_C(0)), vr_s64(w[4]), *(float *)(&w[5]), (int64_t *)(uintptr_t)w[6], (Nothing){0}, (uint16_t)w[7], vr_s8((uint8_t)w[8]));
    fr->RetF = bits;
}
static void vr_rcall_1(vr_ctx *ctx, void *fn, uint64_t *w, runtime_CallFrame *fr) {
    (void)w;
    (void)fr;
    *(Pair *)(uintptr_t)w[0] = ((fn_2)(uintptr_t)fn)(ctx);
}
static void vr_rcall_2(vr_ctx *ctx, void *fn, uint64_t *w, runtime_CallFrame *fr) {
    (void)w;
    (void)fr;
    fr->Ret = (uint64_t)(uintptr_t)((fn_3)(uintptr_t)fn)(ctx, (void *)(uintptr_t)w[0]);
}
static void vr_rcall_3(vr_ctx *ctx, void *fn, uint64_t *w, runtime_CallFrame *fr) {
    (void)w;
    (void)fr;
    fr->Ret = (uint64_t)((fn_4)(uintptr_t)fn)(ctx, (fn_5)(uintptr_t)w[0]);
}
static void vr_rcall_4(vr_ctx *ctx, void *fn, uint64_t *w, runtime_CallFrame *fr) {
    (void)w;
    (void)fr;
    ((fn_5)(uintptr_t)fn)(ctx);
}
static void vr_rcall_5(vr_ctx *ctx, void *fn, uint64_t *w, runtime_CallFrame *fr) {
    (void)w;
    (void)fr;
    (void)((fn_6)(uintptr_t)fn)(ctx);
}
static void vr_rcall_6(vr_ctx *ctx, void *fn, uint64_t *w, runtime_CallFrame *fr) {
    (void)w;
    (void)fr;
    uint64_t bits = UINT64_C(0);
    *(float *)(&bits) = ((fn_7)(uintptr_t)fn)(ctx);
    fr->RetF = bits;
}
static void vr_reflect_call(void *ctx, runtime_CallFrame *fr) {
    uint64_t *w = (uint64_t *)fr->Words;
    (void)w;
    switch (fr->Shape) {
    case 0:
        vr_rcall_0((vr_ctx *)ctx, fr->Fn, w, fr);
        break;
    case 1:
        vr_rcall_1((vr_ctx *)ctx, fr->Fn, w, fr);
        break;
    case 2:
        vr_rcall_2((vr_ctx *)ctx, fr->Fn, w, fr);
        break;
    case 3:
        vr_rcall_3((vr_ctx *)ctx, fr->Fn, w, fr);
        break;
    case 4:
        vr_rcall_4((vr_ctx *)ctx, fr->Fn, w, fr);
        break;
    case 5:
        vr_rcall_5((vr_ctx *)ctx, fr->Fn, w, fr);
        break;
    case 6:
        vr_rcall_6((vr_ctx *)ctx, fr->Fn, w, fr);
        break;
    default:
        break;
    }
}
static void vr_asan_install(void) {}
static void vr_asan_poison(void *p, uintptr_t n) {
    (void)p;
    (void)n;
}
static void vr_asan_unpoison(void *p, uintptr_t n) {
    (void)p;
    (void)n;
}
static int32_t vr_asan_active(void) {
    return 0;
}
void vr_thread_main(void *arg);
void vr_thread_main(void *arg) {
    vr_ctx ctx = {0};
    thread(&ctx, arg);
}
int main(int argc, char **argv) {
    vr_ctx ctx = {0};
    rt0(&ctx, (int32_t)argc, (void *)argv);
    return 0;
}
`

// told is everything that a report says, with the lines from the one where the C
// file starts behind its head.
func told(r *Report) string {
	all, shown, taken := r.Count()
	tables, tablesShown := r.CountTables()
	first := strings.Count(head, "\n") + 1
	list := []string{fmt.Sprintf("%t %d/%d functions, %d/%d tables, %d/%d entries, taken %s", r.Shown(), shown, all, tablesShown, tables, r.EntriesShown, r.Entries, strings.Join(taken, " "))}
	before := ""
	for i := range r.Functions {
		v := &r.Functions[i]
		if v.Shown || v.Taken {
			continue
		}
		if name := meaning.Symbol(v.Function); v.String() == before {
			list[len(list)-1] = name + ", " + list[len(list)-1]
		} else {
			list = append(list, name+": "+v.String())
		}
		before = v.String()
	}
	for _, x := range r.Tables {
		if !x.Shown {
			list = append(list, x.Name+": "+x.Why)
		}
	}
	list = append(list, r.Problems...)
	for i, s := range list {
		var at int
		if _, number, ok := strings.Cut(s, "line "); ok {
			if n, err := fmt.Sscanf(number, "%d:", &at); n == 1 && err == nil {
				list[i] = strings.Replace(s, fmt.Sprintf("line %d:", at), fmt.Sprintf("line %d:", at-first), 1)
			}
		}
	}
	return strings.Join(list, "; ")
}

// TestEnd compares a whole program, and then the program with changes: of the
// lowered form, or of the C, or of both.
// covers c: VR-1996
func TestEnd(t *testing.T) {
	const (
		address = "sanitize \"address\"\nfile 1"
		thread  = "sanitize \"thread\"\nfile 1"
	)
	change := func(t *testing.T, text string, by []string) string {
		t.Helper()
		for i := 0; i < len(by); i += 2 {
			if n := strings.Count(text, by[i]); n != 1 {
				t.Fatalf("the text has %q %d times", by[i], n)
			}
			text = strings.Replace(text, by[i], by[i+1], 1)
		}
		return text
	}
	between := func(text, from, to string) string {
		i := strings.Index(text, from)
		return text[i : i+strings.Index(text[i:], to)]
	}
	lines := func(s string) string { return s + "\n" }
	calls := between(endC, "static void vr_rcall_0", "static void vr_asan_install(void) {}")
	hooks := between(endC, "static void vr_asan_poison(void *p, uintptr_t n) {", "void vr_thread_main(void *arg);")
	starts := between(endC, "int main(", "\n}\n") + "\n}\n"
	given := between(endC, "void given(vr_ctx *ctx) {", "static void rt0(vr_ctx *ctx, int32_t n, void *p) {")
	threads := between(endC, "void vr_thread_main(void *arg);", "int main(")
	shapes := between(endLow, "shape func(*Context, ptr, Pair", "shape func(*Context) float32") + "shape func(*Context) float32\n"
	install := strings.Replace(installAddressText, "REPORT", "report", 1)
	// The start calls a second function puts, which is one of the library.
	callsPuts := []string{"static void rt0(vr_ctx *ctx, int32_t n, void *p) {\n    bool done = false;\n", "static void rt0(vr_ctx *ctx, int32_t n, void *p) {\n    bool done = false;\n    (void)puts(p);\n"}
	putsOf := func(library string) []string {
		return []string{"%p ptr) int32 extern \"puts\"\n", "%p ptr) int32 extern \"puts\" import \"a.dll\"\nfunc @second \"second\" (%p ptr) int32 extern \"puts\" import \"" + library + "\"\n",
			"%n int32, %p ptr) void {\n", "%n int32, %p ptr) void {\n\tcall fn(@second)(%p)\n"}
	}
	options := func(name string) string { return strings.ReplaceAll(optionsText, "OPTIONS", name) }
	for _, c := range []struct {
		name   string
		low, c []string // what is replaced, and by what
		want   string
	}{
		{"nothing changed", nil, nil, "true 4/4 functions, 2/2 tables, 1/1 entries, taken check elsewhere puts vr_thread_start"},
		{"a function of a library of Windows", []string{`extern "puts"`, `extern "puts" import "msvcrt.dll"`}, nil, "true 4/4 functions, 2/2 tables, 1/1 entries, taken check elsewhere puts vr_thread_start"},
		{"a function of a library of Windows with another name", []string{`extern "puts"`, `extern "puts" import "msvcrt.dll"`}, []string{"int32_t puts(void *p);", "int32_t fputs(void *p);"}, "false 0/4 functions, 0/0 tables, 0/1 entries, taken check elsewhere puts vr_thread_start; report, rt0, given, thread: not shown: the names of the C file are not those of the lowered form; line 27: fputs is called puts in the lowered form, and other files know it by that name"},
		{"two functions of libraries of Windows with one name", putsOf("a.dll"), callsPuts, "true 4/4 functions, 2/2 tables, 1/1 entries, taken check elsewhere puts vr_thread_start"},
		{"two functions of two libraries of Windows with one name", putsOf("b.dll"), callsPuts, "false 3/4 functions, 2/2 tables, 1/1 entries, taken check elsewhere puts vr_thread_start; rt0: not shown: line 48: calls &a.dll puts, and the lowered form &b.dll puts"},

		{"no start", []string{"start @rt0\n", ""}, []string{starts, ""}, "true 4/4 functions, 2/2 tables, 0/0 entries, taken check elsewhere puts vr_thread_start"},
		{"a main that nothing asks for", []string{"start @rt0\n", ""}, nil, "false 4/4 functions, 2/2 tables, 0/0 entries, taken check elsewhere puts vr_thread_start; line 139: nothing asks for main"},
		{"no main", nil, []string{starts, ""}, "false 4/4 functions, 2/2 tables, 0/1 entries, taken check elsewhere puts vr_thread_start; the file ends before the function with the text int main ( int argc , char *"},
		{"another main", nil, []string{"rt0(&ctx, (int32_t)argc", "report(&ctx, (int32_t)argc"}, "false 4/4 functions, 2/2 tables, 0/1 entries, taken check elsewhere puts vr_thread_start; line 139: main has another text than SHAPES-c.md gives it"},
		{"a main with a statement behind it", nil, []string{"(void *)argv);\n    return 0;\n}", "(void *)argv);\n    return 0;\n    return 0;\n}"}, "false 4/4 functions, 2/2 tables, 0/1 entries, taken check elsewhere puts vr_thread_start; line 139: main has another text than SHAPES-c.md gives it"},
		{"a main that ends early", nil, []string{"(void *)argv);\n    return 0;\n}", "(void *)argv);\n}"}, "false 4/4 functions, 2/2 tables, 0/1 entries, taken check elsewhere puts vr_thread_start; line 139: main has another text than SHAPES-c.md gives it"},
		{"no thread", []string{"func @startThread \"startThread\" (%p ptr) int32 extern \"vr_thread_start\"\n", ""}, []string{lines("int32_t vr_thread_start(void *p);"), "", threads, ""}, "true 4/4 functions, 2/2 tables, 1/1 entries, taken check elsewhere puts"},
		{"another thread", nil, []string{"thread(&ctx, arg);", "rt0(&ctx, arg);"}, "false 4/4 functions, 2/2 tables, 1/1 entries, taken check elsewhere puts vr_thread_start; line 135: vr_thread_main has another text than SHAPES-c.md gives it"},
		{"a thread function without its prototype", nil, []string{"void vr_thread_main(void *arg);\n", ""}, "false 4/4 functions, 2/2 tables, 1/1 entries, taken check elsewhere puts vr_thread_start; line 134: vr_thread_main has another text than SHAPES-c.md gives it"},
		{"a thread that the lowered form does not name", []string{"thread @thread\n", ""}, nil, "false 4/4 functions, 2/2 tables, 1/1 entries, taken check elsewhere puts vr_thread_start; line 135: vr_thread_main has another text than SHAPES-c.md gives it"},
		{"a thread that nobody names, and nothing is called", []string{"thread @thread\n", ""}, []string{"    thread(&ctx, arg);", "    (&ctx, arg);"}, "false 4/4 functions, 2/2 tables, 1/1 entries, taken check elsewhere puts vr_thread_start; line 135: vr_thread_main has another text than SHAPES-c.md gives it"},
		{"no hooks", []string{"func @poison \"poison\" (%p ptr, %n uint64) void extern \"vr_asan_poison\"\n", ""}, []string{lines("static void vr_asan_poison(void *p, uintptr_t n);"), "", hooks, ""}, "true 4/4 functions, 2/2 tables, 1/1 entries, taken check elsewhere puts vr_thread_start"},
		{"a hook changed", nil, []string{"return 0;\n}\nvoid vr", "return 1;\n}\nvoid vr"}, "false 4/4 functions, 2/2 tables, 1/1 entries, taken check elsewhere puts vr_thread_start; line 131: vr_asan_active has another text than SHAPES-c.md gives it"},
		{"no install", []string{"func @install \"install\" () void extern \"vr_asan_install\"\n", ""}, []string{lines("static void vr_asan_install(void);"), "", lines("static void vr_asan_install(void) {}"), ""}, "true 4/4 functions, 2/2 tables, 1/1 entries, taken check elsewhere puts vr_thread_start"},
		{"an install that is gone", nil, []string{lines("static void vr_asan_install(void) {}"), ""}, "false 4/4 functions, 2/2 tables, 0/1 entries, taken check elsewhere puts vr_thread_start; line 122: vr_asan_poison has another text than SHAPES-c.md gives it; line 126: vr_asan_unpoison has another text than SHAPES-c.md gives it; line 130: vr_asan_active has another text than SHAPES-c.md gives it; line 133: vr_thread_main has another text than SHAPES-c.md gives it; line 134: nothing asks for vr_thread_main; line 138: nothing asks for main"},

		{"address", []string{"file 1", address}, []string{hooks, lines(poisonAddressText), lines("static void vr_asan_install(void) {}"), lines(install), "int main(", lines(options("__asan_default_options")) + "int main("}, "true 4/4 functions, 2/2 tables, 1/1 entries, taken check elsewhere puts vr_thread_start"},
		{"address without a report", []string{"file 1", address, "asanreport @report\n", ""}, []string{hooks, lines(poisonAddressText), "int main(", lines(options("__asan_default_options")) + "int main("}, "true 4/4 functions, 2/2 tables, 1/1 entries, taken check elsewhere puts vr_thread_start"},
		{"address with the other hooks", []string{"file 1", address}, []string{lines("static void vr_asan_install(void) {}"), lines(install), "int main(", lines(options("__asan_default_options")) + "int main("}, "false 4/4 functions, 2/2 tables, 0/1 entries, taken check elsewhere puts vr_thread_start; line 133: vr_asan_poison has another text than SHAPES-c.md gives it; line 137: vr_asan_unpoison has another text than SHAPES-c.md gives it; line 141: vr_asan_active has another text than SHAPES-c.md gives it; line 144: vr_thread_main has another text than SHAPES-c.md gives it; line 145: nothing asks for vr_thread_main; line 149: nothing asks for __asan_default_options; line 150: nothing asks for __asan_default_options; line 153: nothing asks for main"},
		{"address without options", []string{"file 1", address}, []string{hooks, lines(poisonAddressText), lines("static void vr_asan_install(void) {}"), lines(install)}, "false 4/4 functions, 2/2 tables, 0/1 entries, taken check elsewhere puts vr_thread_start; line 158: main has another text than SHAPES-c.md gives it; the file ends before the function with the text int main ( int argc , char *"},
		{"thread", []string{"file 1", thread}, []string{"int main(", lines(options("__tsan_default_options")) + "int main("}, "true 4/4 functions, 2/2 tables, 1/1 entries, taken check elsewhere puts vr_thread_start"},
		{"thread with the options of address", []string{"file 1", thread}, []string{"int main(", lines(options("__asan_default_options")) + "int main("}, "line 139: expected a type: char"},
		{"options that nothing asks for", nil, []string{"int main(", lines(options("__asan_default_options")) + "int main("}, "line 139: expected a type: char"},

		{"no calls by address", []string{"func @reflectCall \"reflectCall\" (%ctx ptr, %fr *runtime_CallFrame) void extern \"vr_reflect_call\"\n", ""}, []string{lines("static void vr_reflect_call(void *ctx, runtime_CallFrame *fr);"), "", calls, ""}, "true 4/4 functions, 2/2 tables, 1/1 entries, taken check elsewhere puts vr_thread_start"},
		{"calls that nothing asks for", []string{"func @reflectCall \"reflectCall\" (%ctx ptr, %fr *runtime_CallFrame) void extern \"vr_reflect_call\"\n", ""}, []string{lines("static void vr_reflect_call(void *ctx, runtime_CallFrame *fr);"), ""}, "false 4/4 functions, 2/2 tables, 0/1 entries, taken check elsewhere puts vr_thread_start; line 53: vr_rcall_0 has another text than SHAPES-c.md gives it; line 60: vr_rcall_1 has another text than SHAPES-c.md gives it; line 65: vr_rcall_2 has another text than SHAPES-c.md gives it; line 70: vr_rcall_3 has another text than SHAPES-c.md gives it; line 75: nothing asks for vr_rcall_4; line 80: nothing asks for vr_rcall_5; line 85: nothing asks for vr_rcall_6; line 92: nothing asks for vr_reflect_call; line 121: nothing asks for vr_asan_install; line 122: nothing asks for vr_asan_poison; line 126: nothing asks for vr_asan_unpoison; line 130: nothing asks for vr_asan_active; line 133: nothing asks for vr_thread_main; line 134: nothing asks for vr_thread_main; line 138: nothing asks for main"},
		{"no calls, and they are asked for", nil, []string{calls, ""}, "false 4/4 functions, 2/2 tables, 1/1 entries, taken check elsewhere puts vr_thread_start; the file has no vr_rcall_0 for the type func(*Context, ptr, Pair, int32, bool, int64, float32, *int64, Nothing, uint16, int8) float64"},
		{"the file ends behind the first call by address", nil, []string{endC[strings.Index(endC, "static void vr_rcall_1"):], ""}, "false 4/4 functions, 2/2 tables, 0/1 entries, taken check elsewhere puts vr_thread_start; the file has no vr_rcall_1 for the type func(*Context) Pair; the file ends before the function with the text static void vr_asan_install ( void ) { }; the file ends before the function with the text static void vr_asan_poison ( void * p ,; the file ends before the function with the text void vr_thread_main ( void * arg ) ;; the file ends before the function with the text int main ( int argc , char *"},
		{"the file ends behind the functions", nil, []string{endC[strings.Index(endC, "static void vr_rcall_0"):], ""}, "false 4/4 functions, 2/2 tables, 0/1 entries, taken check elsewhere puts vr_thread_start; the file has no vr_rcall_0 for the type func(*Context, ptr, Pair, int32, bool, int64, float32, *int64, Nothing, uint16, int8) float64; the file ends before the function with the text static void vr_asan_install ( void ) { }; the file ends before the function with the text static void vr_asan_poison ( void * p ,; the file ends before the function with the text void vr_thread_main ( void * arg ) ;; the file ends before the function with the text int main ( int argc , char *"},
		{"a line shape missing", []string{"shape func(*Context) float32\n", ""}, nil, "false 4/4 functions, 2/2 tables, 0/1 entries, taken check elsewhere puts vr_thread_start; line 86: vr_rcall_6 has another text than SHAPES-c.md gives it; line 93: vr_reflect_call has another text than SHAPES-c.md gives it; line 122: vr_asan_install has another text than SHAPES-c.md gives it; line 123: vr_asan_poison has another text than SHAPES-c.md gives it; line 127: vr_asan_unpoison has another text than SHAPES-c.md gives it; line 131: nothing asks for vr_asan_active; line 134: nothing asks for vr_thread_main; line 135: nothing asks for vr_thread_main; line 139: nothing asks for main"},
		{"all lines shape missing", []string{shapes, ""}, nil, "false 4/4 functions, 2/2 tables, 0/1 entries, taken check elsewhere puts vr_thread_start; line 54: vr_rcall_0 has another text than SHAPES-c.md gives it; line 61: vr_rcall_1 has another text than SHAPES-c.md gives it; line 66: vr_rcall_2 has another text than SHAPES-c.md gives it; line 71: vr_rcall_3 has another text than SHAPES-c.md gives it; line 76: vr_rcall_4 has another text than SHAPES-c.md gives it; line 81: nothing asks for vr_rcall_5; line 86: nothing asks for vr_rcall_6; line 93: nothing asks for vr_reflect_call; line 122: nothing asks for vr_asan_install; line 123: nothing asks for vr_asan_poison; line 127: nothing asks for vr_asan_unpoison; line 131: nothing asks for vr_asan_active; line 134: nothing asks for vr_thread_main; line 135: nothing asks for vr_thread_main; line 139: nothing asks for main"},
		{"another shape", []string{"shape func(*Context) float32", "shape func(*Context) uint32"}, nil, "false 4/4 functions, 2/2 tables, 0/1 entries, taken check elsewhere puts vr_thread_start; vr_rcall_6: the C has the type float, and the lowered form uint32; line 86: vr_rcall_6 has another text than SHAPES-c.md gives it; line 93: vr_reflect_call has another text than SHAPES-c.md gives it; line 122: vr_asan_install has another text than SHAPES-c.md gives it; line 123: vr_asan_poison has another text than SHAPES-c.md gives it; line 127: nothing asks for vr_asan_unpoison; line 131: nothing asks for vr_asan_active; line 134: nothing asks for vr_thread_main; line 135: nothing asks for vr_thread_main; line 139: nothing asks for main"},
		{"a word of another number", nil, []string{"(uint32_t)w[2]", "(uint32_t)w[3]"}, "false 4/4 functions, 2/2 tables, 1/1 entries, taken check elsewhere puts vr_thread_start; line 54: vr_rcall_0 has another text than SHAPES-c.md gives it"},
		{"a word that is not extended", nil, []string{"vr_s8((uint8_t)w[8])", "(int8_t)w[8]"}, "false 4/4 functions, 2/2 tables, 1/1 entries, taken check elsewhere puts vr_thread_start; line 54: vr_rcall_0 has another text than SHAPES-c.md gives it"},
		{"a result that goes nowhere", nil, []string{"*(Pair *)(uintptr_t)w[0] = ", "(void)"}, "false 4/4 functions, 2/2 tables, 1/1 entries, taken check elsewhere puts vr_thread_start; line 61: vr_rcall_1 has another text than SHAPES-c.md gives it"},
		{"a result for the other register", nil, []string{"fr->Ret = (uint64_t)((fn_4)", "fr->RetF = (uint64_t)((fn_4)"}, "false 4/4 functions, 2/2 tables, 1/1 entries, taken check elsewhere puts vr_thread_start; line 71: vr_rcall_3 has another text than SHAPES-c.md gives it"},
		{"another case", nil, []string{"case 1:", "case 7:"}, "false 4/4 functions, 2/2 tables, 1/1 entries, taken check elsewhere puts vr_thread_start; line 93: vr_reflect_call has another text than SHAPES-c.md gives it"},
		{"a frame with its fields somewhere else", nil, []string{"offsetof(runtime_CallFrame, N) == 16", "offsetof(runtime_CallFrame, N) == 24"}, "false 4/4 functions, 2/2 tables, 1/1 entries, taken check elsewhere puts vr_thread_start; the field N of runtime_CallFrame lies somewhere else"},
		{"a frame with a field that nothing is said of", nil, []string{" && offsetof(runtime_CallFrame, N) == 16", ""}, "false 4/4 functions, 2/2 tables, 1/1 entries, taken check elsewhere puts vr_thread_start; the field N of runtime_CallFrame lies somewhere else"},
		{"a frame with another name in the lowered form", []string{"type runtime_CallFrame size", "type runtime_Frame size", "%fr *runtime_CallFrame", "%fr *runtime_Frame"}, nil, "false 4/4 functions, 2/2 tables, 0/1 entries, taken check elsewhere puts vr_thread_start; the file has no runtime_CallFrame, and calls by address; line 54: vr_rcall_0 has another text than SHAPES-c.md gives it; line 61: vr_rcall_1 has another text than SHAPES-c.md gives it; line 66: vr_rcall_2 has another text than SHAPES-c.md gives it; line 71: vr_rcall_3 has another text than SHAPES-c.md gives it; line 76: nothing asks for vr_rcall_4; line 81: nothing asks for vr_rcall_5; line 86: nothing asks for vr_rcall_6; line 93: nothing asks for vr_reflect_call; line 122: nothing asks for vr_asan_install; line 123: nothing asks for vr_asan_poison; line 127: nothing asks for vr_asan_unpoison; line 131: nothing asks for vr_asan_active; line 134: nothing asks for vr_thread_main; line 135: nothing asks for vr_thread_main; line 139: nothing asks for main"},

		{"no function for the panic", []string{"check @check\n", ""}, nil, "false 4/4 functions, 2/2 tables, 1/1 entries, taken check elsewhere puts vr_thread_start; line 30: vr_panic does something else than to call the function of the line `check`"},
		{"another panic", nil, []string{"check(ctx, kind, a, b, c);", "check(ctx, kind, a, c, b);"}, "false 4/4 functions, 2/2 tables, 1/1 entries, taken check elsewhere puts vr_thread_start; line 30: vr_panic does something else than to call the function of the line `check`"},
		{"a panic that calls another function", nil, []string{"    check(ctx, kind, a, b, c);", "    rt0(ctx, kind, a, b, c);"}, "false 4/4 functions, 2/2 tables, 1/1 entries, taken check elsewhere puts vr_thread_start; line 30: vr_panic does something else than to call the function of the line `check`"},
		{"a panic with a variable", nil, []string{"    check(ctx, kind, a, b, c);", "    int64_t d = INT64_C(0);\n    check(ctx, kind, a, b, c);"}, "false 4/4 functions, 2/2 tables, 1/1 entries, taken check elsewhere puts vr_thread_start; line 30: vr_panic does something else than to call the function of the line `check`"},
		{"a panic with a result", nil, []string{"    while (true) {\n    }\n}", "    while (true) {\n    }\n    return a;\n}"}, "false 4/4 functions, 2/2 tables, 1/1 entries, taken check elsewhere puts vr_thread_start; line 30: vr_panic does something else than to call the function of the line `check`"},
		{"a panic with a statement in its loop", nil, []string{"    while (true) {\n    }\n}", "    while (true) {\n        check(ctx, kind, a, b, c);\n    }\n}"}, "false 4/4 functions, 2/2 tables, 1/1 entries, taken check elsewhere puts vr_thread_start; line 30: vr_panic does something else than to call the function of the line `check`"},
		{"a panic with a block for its loop", nil, []string{"    while (true) {\n    }\n}", "    {\n    }\n}"}, "false 4/4 functions, 2/2 tables, 1/1 entries, taken check elsewhere puts vr_thread_start; line 30: vr_panic does something else than to call the function of the line `check`"},
		{"a panic whose parameters have other names", nil, []string{"int64_t a, int64_t b, int64_t c) {", "int64_t b, int64_t a, int64_t c) {"}, "false 4/4 functions, 2/2 tables, 1/1 entries, taken check elsewhere puts vr_thread_start; line 30: vr_panic does something else than to call the function of the line `check`"},
		{"a panic with another type than its prototype", nil, []string{"int64_t a, int64_t b, int64_t c) {", "int64_t a, int64_t b, uint64_t c) {"}, "false 4/4 functions, 2/2 tables, 1/1 entries, taken check elsewhere puts vr_thread_start; line 30: vr_panic does something else than to call the function of the line `check`"},
		{"a panic with another type", nil, []string{"static _Noreturn void vr_panic(vr_ctx *ctx, int32_t kind, int64_t a, int64_t b, int64_t c);", "static _Noreturn void vr_panic(vr_ctx *ctx, int32_t kind, int64_t a, int64_t b, uint64_t c);",
			"int64_t a, int64_t b, int64_t c) {", "int64_t a, int64_t b, uint64_t c) {"}, "false 4/4 functions, 2/2 tables, 1/1 entries, taken check elsewhere puts vr_thread_start; line 30: vr_panic does something else than to call the function of the line `check`"},
		{"a panic that may come back", nil, []string{"static _Noreturn void vr_panic(vr_ctx *ctx, int32_t kind, int64_t a, int64_t b, int64_t c);", "static void vr_panic(vr_ctx *ctx, int32_t kind, int64_t a, int64_t b, int64_t c);",
			"static _Noreturn void vr_panic(vr_ctx *ctx, int32_t kind, int64_t a, int64_t b, int64_t c) {", "static void vr_panic(vr_ctx *ctx, int32_t kind, int64_t a, int64_t b, int64_t c) {"}, "false 4/4 functions, 2/2 tables, 1/1 entries, taken check elsewhere puts vr_thread_start; line 30: vr_panic does something else than to call the function of the line `check`"},
		{"no body of the panic", nil, []string{between(endC, "static _Noreturn void vr_panic(vr_ctx *ctx, int32_t kind, int64_t a, int64_t b, int64_t c) {", "static const uint8_t text"), ""}, "false 4/4 functions, 2/2 tables, 1/1 entries, taken check elsewhere puts vr_thread_start; vr_panic has no body"},
		{"no prototype of the panic", nil, []string{"static _Noreturn void vr_panic(vr_ctx *ctx, int32_t kind, int64_t a, int64_t b, int64_t c);\n", ""}, "false 0/4 functions, 0/0 tables, 0/1 entries, taken check elsewhere puts vr_thread_start; report, rt0, given, thread: not shown: the names of the C file are not those of the lowered form; the file has no prototype of vr_panic"},

		{"a prototype missing", nil, []string{lines("static void report(vr_ctx *ctx, uint8_t *text, uint64_t at, uint8_t *what);"), ""}, "false 0/4 functions, 0/0 tables, 0/1 entries, taken check elsewhere puts vr_thread_start; report, rt0, given, thread: not shown: the names of the C file are not those of the lowered form; the file has no prototype for report"},
		{"a prototype too many", nil, []string{lines("static void report(vr_ctx *ctx, uint8_t *text, uint64_t at, uint8_t *what);"), "static void report(vr_ctx *ctx, uint8_t *text, uint64_t at, uint8_t *what);\nstatic void more(void);\n"}, "false 0/4 functions, 0/0 tables, 0/1 entries, taken check elsewhere puts vr_thread_start; report, rt0, given, thread: not shown: the names of the C file are not those of the lowered form; line 30: the lowered form has no function for the prototype of more"},
		{"a prototype twice", nil, []string{lines("static void rt0(vr_ctx *ctx, int32_t n, void *p);"), "static void thread(vr_ctx *ctx, void *arg);\n"}, "false 0/4 functions, 0/0 tables, 0/1 entries, taken check elsewhere puts vr_thread_start; report, rt0, given, thread: not shown: the names of the C file are not those of the lowered form; line 28: two functions have the name thread"},
		{"a function for outside with another name", nil, []string{"void given(vr_ctx *ctx);", "void gives(vr_ctx *ctx);"}, "false 0/4 functions, 0/0 tables, 0/1 entries, taken check elsewhere puts vr_thread_start; report, rt0, given, thread: not shown: the names of the C file are not those of the lowered form; line 26: gives is called given in the lowered form, and other files know it by that name"},
		{"a function for outside that is static", nil, []string{"\nvoid given(vr_ctx *ctx);", "\nstatic void given(vr_ctx *ctx);"}, "false 0/4 functions, 0/0 tables, 0/1 entries, taken check elsewhere puts vr_thread_start; report, rt0, given, thread: not shown: the names of the C file are not those of the lowered form; line 26: given can be called from outside, or cannot, and the lowered form says otherwise"},
		{"a function of C with another name", nil, []string{"int32_t puts(void *p);", "int32_t fputs(void *p);"}, "false 0/4 functions, 0/0 tables, 0/1 entries, taken check elsewhere puts vr_thread_start; report, rt0, given, thread: not shown: the names of the C file are not those of the lowered form; line 27: fputs is called puts in the lowered form, and other files know it by that name"},
		{"another function with a name of its own", nil, []string{"static void thread(vr_ctx *ctx, void *arg);", "static void threads(vr_ctx *ctx, void *arg);", "static void thread(vr_ctx *ctx, void *arg) {", "static void threads(vr_ctx *ctx, void *arg) {", "    thread(&ctx, arg)", "    threads(&ctx, arg)"}, "true 4/4 functions, 2/2 tables, 1/1 entries, taken check elsewhere puts vr_thread_start"},
		{"a function that is not static", nil, []string{"static void thread(vr_ctx *ctx, void *arg);", "void thread(vr_ctx *ctx, void *arg);"}, "false 0/4 functions, 0/0 tables, 0/1 entries, taken check elsewhere puts vr_thread_start; report, rt0, given, thread: not shown: the names of the C file are not those of the lowered form; line 25: thread can be called from outside, or cannot, and the lowered form says otherwise"},
		{"a body missing", nil, []string{given, ""}, "false 3/4 functions, 2/2 tables, 1/1 entries, taken check elsewhere puts vr_thread_start; given: not shown: the C has no body for it"},
		{"a body twice", nil, []string{given, given + given}, "false 4/4 functions, 2/2 tables, 1/1 entries, taken check elsewhere puts vr_thread_start; line 46: given has two bodies"},
		{"a body that nothing asks for", nil, []string{given, given + "static void more(vr_ctx *ctx) {\n}\n"}, "false 4/4 functions, 2/2 tables, 1/1 entries, taken check elsewhere puts vr_thread_start; line 46: the lowered form has no function for more"},
		{"a body with another parameter", nil, []string{"static void thread(vr_ctx *ctx, void *arg) {", "static void thread(vr_ctx *ctx, uint64_t arg) {"}, "false 3/4 functions, 2/2 tables, 1/1 entries, taken check elsewhere puts vr_thread_start; thread: not shown: line 38: the function has another type than its prototype"},
		{"a body with a parameter missing", nil, []string{"static void thread(vr_ctx *ctx, void *arg) {", "static void thread(vr_ctx *ctx) {"}, "false 3/4 functions, 2/2 tables, 1/1 entries, taken check elsewhere puts vr_thread_start; thread: not shown: line 38: the function has another type than its prototype"},
		{"a body with a parameter too many", nil, []string{"static void thread(vr_ctx *ctx, void *arg) {", "static void thread(vr_ctx *ctx, void *arg, void *more) {"}, "false 3/4 functions, 2/2 tables, 1/1 entries, taken check elsewhere puts vr_thread_start; thread: not shown: line 38: the function has another type than its prototype"},
		{"a body with another result", nil, []string{"static void thread(vr_ctx *ctx, void *arg) {", "static bool thread(vr_ctx *ctx, void *arg) {"}, "false 3/4 functions, 2/2 tables, 1/1 entries, taken check elsewhere puts vr_thread_start; thread: not shown: line 38: the function has another type than its prototype"},
		{"a body that is not static", nil, []string{"static void thread(vr_ctx *ctx, void *arg) {", "void thread(vr_ctx *ctx, void *arg) {"}, "false 3/4 functions, 2/2 tables, 1/1 entries, taken check elsewhere puts vr_thread_start; thread: not shown: line 38: the function has another type than its prototype"},
		{"a body that does not come back", nil, []string{"static void thread(vr_ctx *ctx, void *arg) {", "static _Noreturn void thread(vr_ctx *ctx, void *arg) {"}, "false 3/4 functions, 2/2 tables, 1/1 entries, taken check elsewhere puts vr_thread_start; thread: not shown: line 38: the function has another type than its prototype"},

		{"a text changed", nil, []string{`"text"`, `"Text"`}, `false 4/4 functions, 1/2 tables, 1/1 entries, taken check elsewhere puts vr_thread_start; text: line 35: has "Text" in 5 bytes, and the lowered form "text" and a 0`},
		{"a text of another type", nil, []string{`uint8_t text[5]`, `int8_t text[5]`}, "false 4/4 functions, 1/2 tables, 1/1 entries, taken check elsewhere puts vr_thread_start; text: line 35: text is no array of bytes"},
		{"a text as numbers", nil, []string{`"text"`, `{(uint8_t)116, (uint8_t)101, (uint8_t)120, (uint8_t)116}`}, "true 4/4 functions, 2/2 tables, 1/1 entries, taken check elsewhere puts vr_thread_start"},
		{"a text as other numbers", nil, []string{`"text"`, `{(uint8_t)116, (uint8_t)101, (uint8_t)120, (uint8_t)117}`}, `false 4/4 functions, 1/2 tables, 1/1 entries, taken check elsewhere puts vr_thread_start; text: line 35: has "texu" in 5 bytes, and the lowered form "text" and a 0`},
		{"a text as numbers without a type", nil, []string{`"text"`, `{116, 101, 120, 116}`}, "false 4/4 functions, 1/2 tables, 1/1 entries, taken check elsewhere puts vr_thread_start; text: line 35: text is no array of bytes"},
		{"a text as numbers of another type", nil, []string{`"text"`, `{(int8_t)116, (int8_t)101, (int8_t)120, (int8_t)116}`}, "false 4/4 functions, 1/2 tables, 1/1 entries, taken check elsewhere puts vr_thread_start; text: line 35: text is no array of bytes"},
		{"a text as lists", nil, []string{`"text"`, `{{(uint8_t)116}, (uint8_t)101, (uint8_t)120, (uint8_t)116}`}, "false 4/4 functions, 1/2 tables, 1/1 entries, taken check elsewhere puts vr_thread_start; text: line 35: text is no array of bytes"},
		{"a text as a number that is too large", nil, []string{`"text"`, `{(uint8_t)116, (uint8_t)101, (uint8_t)120, (uint8_t)372}`}, "false 4/4 functions, 1/2 tables, 1/1 entries, taken check elsewhere puts vr_thread_start; text: line 35: text is no array of bytes"},
		{"a text as a sum", nil, []string{`"text"`, `{(uint8_t)116, (uint8_t)101, (uint8_t)120, (uint8_t)(115 + 1)}`}, "false 4/4 functions, 1/2 tables, 1/1 entries, taken check elsewhere puts vr_thread_start; text: line 35: text is no array of bytes"},
		{"a text that is a number", nil, []string{`uint8_t text[5] = "text"`, `uint8_t text = (uint8_t)5`}, "false 4/4 functions, 1/2 tables, 1/1 entries, taken check elsewhere puts vr_thread_start; text: line 35: text is no array of bytes"},
		{"a variable of another file with another type", nil, []string{"extern int64_t elsewhere", "extern int32_t elsewhere"}, "false 4/4 functions, 2/2 tables, 1/1 entries, taken check elsewhere puts vr_thread_start; elsewhere: the C has the type int32_t, and the lowered form int64"},
		{"a variable of another file with another name", nil, []string{"extern int64_t elsewhere", "extern int64_t somewhere"}, "false 0/4 functions, 0/0 tables, 0/1 entries, taken check elsewhere puts vr_thread_start; report, rt0, given, thread: not shown: the names of the C file are not those of the lowered form; line 37: somewhere stands where the lowered form has elsewhere"},
		{"a variable with the name of a function", nil, []string{"static int64_t number", "static int64_t rt0"}, "false 0/4 functions, 0/0 tables, 0/1 entries, taken check elsewhere puts vr_thread_start; report, rt0, given, thread: not shown: the names of the C file are not those of the lowered form; line 36: two things have the name rt0"},
	} {
		t.Run(c.name, func(t *testing.T) {
			low := "varemara lowered 2\n" + change(t, endLow, c.low)
			count := func(word string) int { return strings.Count(low, "\n"+word+" ") }
			p, err := lowered.Read([]byte(low + fmt.Sprintf("end %d %d %d %d\n", count("type"), count("data"), count("global"), count("func"))))
			if err != nil {
				appErr, _ := errors.FromError(err)
				t.Fatalf("%v: %v", err, appErr.Metadata)
			}
			r, err := Check(p, head+change(t, endC, c.c))
			got := ""
			if err == nil {
				got = told(r)
			} else if appErr, ok := errors.FromError(err); ok {
				got = fmt.Sprintf("line %d: %v: %v", appErr.Metadata["line"].(int)-strings.Count(head, "\n")-1, err, appErr.Metadata["found"])
			}
			if got != c.want {
				t.Errorf("%s:\n got %s\nwant %s", c.name, got, c.want)
			}
		})
	}
}

// TestCutOff ends the C file behind each of its tokens: the validator says that it is
// no C, or what is missing.
func TestCutOff(t *testing.T) {
	list, err := lex(endC, 1)
	if err != nil {
		t.Fatal(err)
	}
	whole := 0
	for n := range list[1:] {
		f, err := parse(append(slices.Clone(list[:n]), list[len(list)-1]), "", 8)
		if err == nil {
			whole++
			continue
		}
		if appErr, ok := errors.FromError(err); !ok || appErr.Tag != TagNotInSubset || f != nil {
			t.Fatalf("behind token %d: %v", n, err)
		}
	}
	// It is a file behind each of its parts alone.
	if want := 53; whole != want {
		t.Errorf("%d of the %d are files, and not %d", whole, len(list), want)
	}
	low := "varemara lowered 2\n" + endLow
	count := func(word string) int { return strings.Count(low, "\n"+word+" ") }
	p, err := lowered.Read([]byte(low + fmt.Sprintf("end %d %d %d %d\n", count("type"), count("data"), count("global"), count("func"))))
	if err != nil {
		t.Fatal(err)
	}
	r, err := Check(p, head)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(r.Problems, "; "); r.Shown() || got != "the file has no prototype of vr_panic; the file has no prototype for check; the file has no variable for text; the file has no variable for number; the file has no variable for elsewhere" {
		t.Error(got)
	}
	r, err = Check(p, head+"static _Noreturn void vr_panic(void);\n")
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(r.Problems, "; "); r.Shown() || !strings.HasPrefix(got, "the file has no prototype for check; ") {
		t.Error(got)
	}
}
