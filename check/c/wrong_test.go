package c

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/check/lowered"
	"github.com/rm4n0s/varemara/check/meaning"
	"github.com/rm4n0s/varemara/check/testbuild"
)

// A mistake is a way to make wrong C from right C: what it is, and what it
// makes of each place where the pattern stands.
type mistake struct {
	name    string
	pattern string
	change  func(found []string) []string // the texts that can stand there
}

func mistakes() []mistake {
	to := func(pairs ...string) func([]string) []string {
		return func(found []string) []string {
			for i := 0; i < len(pairs); i += 2 {
				if found[1] == pairs[i] {
					return []string{strings.Replace(found[0], pairs[i], pairs[i+1], 1)}
				}
			}
			return nil
		}
	}
	return []mistake{
		{"another operation", `vr_([a-z]+)_[su](?:8|16|32|64)\(`, to("add", "sub", "sub", "add", "mul", "add", "div", "rem", "rem", "div", "and", "or", "or", "xor", "xor", "and",
			"andnot", "and", "shl", "shr", "shr", "shl", "eq", "ne", "ne", "eq", "lt", "le", "le", "lt", "gt", "ge", "ge", "gt", "neg", "compl")},
		{"another operation on floats", `vr_([a-z]+)_f(?:32|64)\(`, to("add", "sub", "sub", "add", "mul", "div", "div", "mul", "lt", "le", "le", "lt", "gt", "ge", "ge", "gt", "eq", "ne", "ne", "eq")},
		{"another type", `vr_[a-z]+_([su](?:8|16|32|64))\(`, to("s8", "u8", "u8", "s8", "s16", "u16", "u16", "s16", "s32", "u32", "u32", "s32", "s64", "u64", "u64", "s64")},
		{"another cast", `\((u?int(?:8|16|32|64)_t)\)`, to("uint8_t", "uint16_t", "uint16_t", "uint8_t", "uint32_t", "uint16_t", "uint64_t", "uint32_t",
			"int8_t", "int16_t", "int16_t", "int8_t", "int32_t", "int16_t", "int64_t", "int32_t")},
		{"another number", `(\w*INT64_C\(|\(u?int\d+_t\)-?)(\d+)`, func(found []string) []string {
			n, _ := strconv.Atoi(found[2])
			return []string{found[1] + strconv.Itoa(n+1)}
		}},
		{"another float", `0x1\.([0-9a-f]*)p([+-]\d+)`, func(found []string) []string { return []string{"0x1." + found[1] + "8p" + found[2]} }},
		{"operands swapped", `(\w+)\((\w+(?:\.\w+)*), (\w+(?:\.\w+)*)\)`, func(found []string) []string {
			return []string{found[1] + "(" + found[3] + ", " + found[2] + ")"}
		}},
		{"a statement taken out", `\n( *)[^ #}\n][^\n]*;[^\n]*`, func([]string) []string { return []string{""} }},
		{"a statement twice", `\n( *)[^ #}\n][^\n]*;[^\n]*`, func(found []string) []string { return []string{found[0] + found[0]} }},
		{"the opposite condition", `(\n *if \()([^!\n][^\n]*)\) \{`, func(found []string) []string { return []string{found[1] + "vr_not_bool(" + found[2] + ")) {"} }},
		{"a flag that is not asked", `!\((\w+) \|\| ([^)]*)\)`, func(found []string) []string { return []string{"!(" + found[1] + ")", "!(" + found[2] + ")"} }},
		{"no question for the flags", `(if|while) \(!\([^)]*\)\)`, func(found []string) []string {
			return []string{map[string]string{"if": "if (true)", "while": "while (true)"}[found[1]]}
		}},
		{"another flag", `\b(done|left_L\d+)\b`, func(found []string) []string {
			var list []string
			for _, other := range []string{"done", "left_L1", "left_L2", "left_L3"} {
				if other != found[1] {
					list = append(list, other)
				}
			}
			return list
		}},
		{"a flag that is not set", ` = (true|false);`, to("true", "false", "false", "true")},
		{"another field", `\.(\w+)`, to("len", "cap", "cap", "len", "x", "y", "y", "x", "route", "fateRoot", "parent", "fn", "code", "env", "tab", "data", "side", "name")},
		{"another function", `\b(main_\w+)\(ctx`, to("main_sign", "main_twice", "main_integers", "main_multiply")},
		{"another pointer", `\(\*(\w+)\)`, func(found []string) []string { return []string{"(*(&" + found[1] + "))", "(" + found[1] + ")"} }},
		{"an object that is not atomic", `_Atomic\((\w+)\)`, func(found []string) []string { return []string{found[1]} }},
		{"an else in place of an if", `\} else \{`, func([]string) []string { return []string{"} if (true) {"} }},
	}
}

// TestWrongC changes one place after the other in the C of the functions of two
// programs, for a word of 64 bits and for one of 32. The validator reports every change, but for those that this test has
// a reason for.
func TestWrongC(t *testing.T) {
	cc := fixtureCC(t)
	compiler := testbuild.Compiler(t)
	made, quiet := map[string]int{}, map[string]int{}
	builds := [][]string{{"straight", "-cc", cc}, {"ways", "-cc", cc}}
	if testbuild.HasWasm() {
		builds = append(builds, []string{"straight", "-target", "wasip1/wasm32"}, []string{"ways", "-target", "wasip1/wasm32"})
	}
	for _, build := range builds {
		name := build[0]
		b := testbuild.Build(t, compiler, filepath.Join("..", "native", "testdata", name), append([]string{"-backend", "c"}, build[1:]...)...)
		low, err := lowered.ReadFile(b.Lowered)
		if err != nil {
			t.Fatal(err)
		}
		x := readFixture(t, b.Lowered).changed(t, low, "", "")
		p, err := x.parse(low)
		if err != nil {
			t.Fatal(err)
		}
		if r := p.check(); !r.Shown() {
			t.Fatalf("the program %s is not shown", name)
		}
		for _, f := range low.Functions {
			if !f.HasBody || !strings.HasPrefix(f.Name, "main_") && !strings.HasPrefix(f.Name, "sync__atomic_") {
				continue
			}
			right := functionText(x.files[x.owner[p.named(f)]], p.named(f))
			if v := again(p, f, right); v != "" {
				t.Fatalf("%s: %s", f.Name, v)
			}
			for _, m := range mistakes() {
				pattern := regexp.MustCompile(m.pattern)
				for _, at := range pattern.FindAllStringSubmatchIndex(right, -1) {
					found := pattern.FindStringSubmatch(right[at[0]:at[1]])
					for _, now := range m.change(found) {
						if now == found[0] {
							continue
						}
						made[m.name]++
						if again(p, f, right[:at[0]]+now+right[at[1]:]) != "" {
							continue
						}
						quiet[m.name]++
						if !harmless(m.name, found[0], right[:at[0]]) {
							t.Errorf("%s: %s: %q became %q, and the validator does not see it", f.Text, m.name, found[0], now)
						}
					}
				}
			}
		}
	}
	for _, m := range mistakes() {
		t.Logf("%5d of %-32s %3d not reported, and they make no difference", made[m.name], m.name+",", quiet[m.name])
	}
}

// TestWrongEnd changes what stands behind the functions of a program.
func TestWrongEnd(t *testing.T) {
	cc := fixtureCC(t)
	b := testbuild.Build(t, testbuild.Compiler(t), filepath.Join("..", "native", "testdata", "straight"), "-backend", "c", "-cc", cc)
	low, err := lowered.ReadFile(b.Lowered)
	if err != nil {
		t.Fatal(err)
	}
	fixture := readFixture(t, b.Lowered)
	text := fixture.files[entryPath]
	for _, c := range []struct{ name, old, now, why string }{
		{"another hook", "(void) {\n    return 0;", "(void) {\n    return 1;", "vr_asan_active has another text than SHAPES-c.md gives it"},
		{"another start", "runtime_rt0(&ctx, (int32_t)argc", "runtime_seedHashes(&ctx, (int32_t)argc", "main has another text than SHAPES-c.md gives it"},
		{"another end", "argv);\n    return 0;", "argv);\n    return 1;", "main has another text than SHAPES-c.md gives it"},
		{"no start", "int main(int argc, char **argv) {\n    vr_ctx ctx = {0};\n    runtime_rt0(&ctx, (int32_t)argc, (void *)argv);\n    return 0;\n}\n", "", "the file ends before the function with the text int main"},
		{"a second start", "/* The start of the program. */", "int32_t main(void) {\n}", "main has another text than SHAPES-c.md gives it"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if strings.Count(string(text), c.old) != 1 {
				t.Fatalf("the file has %q %d times", c.old, strings.Count(string(text), c.old))
			}
			r, err := fixture.compare(t, low, c.old, c.now)
			if err != nil {
				t.Fatal(err)
			}
			if r.Shown() || !strings.Contains(strings.Join(r.Problems, "\n"), c.why) {
				t.Errorf("no message has %q: %q", c.why, r.Problems)
			}
		})
	}
}

// TestSanitizers compares the C of programs that are built with a sanitizer, and
// then with what the sanitizer brings changed, taken out, or put into a build of
// another kind. In the program with tests the runtime explains a report.
// covers c: VR-3178
func TestSanitizers(t *testing.T) {
	cc := fixtureCC(t)
	testbuild.NeedTools(t, "clang")
	compiler := testbuild.Compiler(t)
	type built struct {
		low  string
		text *projectFixture
	}
	build := func(dir, command string, flags ...string) built {
		keep := t.TempDir()
		args := append([]string{"-k", "5", "300", compiler, command, "-checked", "-backend", "c", "-cc", cc, "-keep", keep}, flags...)
		if command == "build" {
			args = append(args, "-o", filepath.Join(keep, "program"))
		}
		if out, err := exec.Command("timeout", append(args, filepath.Join(testbuild.Root(t), dir))...).CombinedOutput(); err != nil {
			t.Fatalf("%s %q %s: %v\n%s", command, flags, dir, err, out)
		}
		files, err := filepath.Glob(filepath.Join(keep, "*.low"))
		if err != nil || len(files) != 1 {
			t.Fatalf("the files with a lowered form: %q (%v)", files, err)
		}
		text, err := os.ReadFile(files[0])
		if err != nil {
			t.Fatal(err)
		}
		return built{string(text), readFixture(t, files[0])}
	}
	plain := build("examples/threads", "build")
	address := build("examples/threads", "build", "-sanitize")
	thread := build("examples/threads", "build", "-sanitize-threads", "-cc", "clang") // the library of gcc is often not installed
	tests := build("testdata/asan/58.4-routes", "test", "-sanitize", "-mem-history", "16", "-run", "TestClean")
	const mark = `sanitize "address"` + "\n"
	const another = " has another text than SHAPES-c.md gives it"
	for _, c := range []struct {
		name, low    string
		text         *projectFixture
		old, now     string // in the C
		why          string // of what is not shown, or "" when all is
		route, found string // of the error, or ""
	}{
		{name: "none", low: plain.low, text: plain.text},
		{name: "address", low: address.low, text: address.text},
		{name: "thread", low: thread.low, text: thread.text},
		{name: "tests, with address", low: tests.low, text: tests.text},
		{name: "address, and the lowered form says none", low: strings.Replace(address.low, mark, "", 1), text: address.text,
			route: "parseUnit->parser.declaration->parser.parameters->parser.name.NotInSubset", found: "const"},
		{name: "thread, and the lowered form says none", low: strings.Replace(thread.low, `sanitize "thread"`+"\n", "", 1), text: thread.text,
			route: "parseUnit->parser.declaration->parser.typ.NotInSubset", found: "char"},
		{name: "thread, and the lowered form says address", low: strings.Replace(thread.low, `"thread"`, `"address"`, 1), text: thread.text,
			route: "parser.declaration->parser.typ.NotInSubset", found: "char"},
		{name: "none, and the lowered form says address", low: address.low, text: plain.text, why: "vr_asan_poison" + another},
		{name: "none, and the lowered form says thread", low: thread.low, text: plain.text, why: "main" + another},
		{name: "another function of the sanitizer", low: address.low, text: address.text, old: "void __asan_poison_memory_region(void const", now: "void __asan_describe_address(void *p);\nvoid __asan_poison_memory_region(void const",
			route: "parser.declaration->parser.come.NotInSubset", found: "void"},
		{name: "another type", low: address.low, text: address.text, old: "__asan_unpoison_memory_region(void const volatile *addr, size_t size);", now: "__asan_unpoison_memory_region(void *addr, size_t size);", why: "__asan_unpoison_memory_region" + another},
		{name: "a range that is a byte longer", low: address.low, text: address.text, old: "(size_t)(hi - lo)", now: "(size_t)(hi - lo + 1)", why: "vr_asan_poison" + another},
		{name: "a range of too few bytes", low: address.low, text: address.text, old: "if (n > UINT64_C(0)) {", now: "if (n > UINT64_C(8)) {", why: "vr_asan_unpoison" + another},
		{name: "not active", low: address.low, text: address.text, old: "(void) {\n    return 1;", now: "(void) {\n    return 0;", why: "vr_asan_active" + another},
		{name: "another option", low: address.low, text: address.text, old: "may_return_null=1", now: "may_return_null=0", why: "__asan_default_options" + another},
		{name: "another option for threads", low: thread.low, text: thread.text, old: "may_return_null=1", now: "may_return_null=1:report_bugs=0", why: "__tsan_default_options" + another},
		{name: "a prototype twice", low: thread.low, text: thread.text, old: "const char *__tsan_default_options(void);", now: "const char *__tsan_default_options(void);\nconst char *__tsan_default_options(void);", why: "__tsan_default_options" + another},
		{name: "a global in front of the options", low: address.low, text: address.text, old: "const char *__asan_default_options(void);", now: "const char *options;\nconst char *__asan_default_options(void);",
			route: "parser.declaration->parser.typ.NotInSubset", found: "char"},
		{name: "a report to another function", low: tests.low, text: tests.text, old: "runtime_asanExplain(&ctx, (uint8_t *)text", now: "runtime_writeError(&ctx, (uint8_t *)text", why: "vr_asan_report" + another},
		{name: "no report", low: tests.low, text: tests.text, old: "    __asan_set_error_report_callback(vr_asan_report);\n", now: "", why: "vr_asan_install" + another},
		{name: "a report that nothing asks for", low: strings.Replace(tests.low, "asanreport @runtime_asanExplain\n", "", 1), text: tests.text, why: "__asan_set_error_report_callback" + another},
	} {
		t.Run(c.name, func(t *testing.T) {
			low, err := lowered.Read([]byte(c.low))
			if err != nil {
				t.Fatal(err)
			}
			x := c.text.changed(t, low, c.old, c.now)
			p, err := x.parse(low)
			// A mismatched sanitizer can change the project layout too.
			// Verify that rejection, then isolate the hook comparison.
			if c.text == plain.text && c.low == address.low && x.files[threadPath] != address.text.files[threadPath] {
				expectProjectFailure(t, err, "incorrect thread adapter", "")
				x.files[threadPath] = address.text.files[threadPath]
				p, err = x.parse(low)
			}
			if c.text == tests.text && low.AsanReport == nil {
				expectProjectFailure(t, err, "wrong prototype linkage, owner or count", "runtime_asanExplain")
				// Parse with the original linkage, then remove the request
				// for a report before comparing the actual callback.
				original, readErr := lowered.Read([]byte(tests.low))
				if readErr != nil {
					t.Fatal(readErr)
				}
				p, err = c.text.changed(t, original, "", "").parse(original)
				original.AsanReport = nil
			}
			if c.route != "" {
				appErr, ok := errors.FromError(err)
				if !ok {
					t.Fatalf("expected *errors.Error, got %T", err)
				}
				if !appErr.HasRoute(c.route) || appErr.Metadata["found"] != c.found {
					t.Errorf("unexpected failure path: %s: %v %v", appErr.Route(), err, appErr.Metadata)
				}
				return
			}
			if err != nil {
				appErr, _ := errors.FromError(err)
				t.Fatalf("%v: %v", err, appErr.Metadata)
			}
			r := p.check()
			if r.Shown() != (c.why == "") || !strings.Contains(strings.Join(r.Problems, "\n"), c.why) {
				t.Errorf("no message has %q: %q", c.why, r.Problems)
			}
		})
	}
}

// harmless says whether a change that the validator does not report does the
// same as before: two values are equal, or not, from either side, and a small number
// that is an index is the same place with any type (with a word of 32 bits an index is
// a cast).
func harmless(name, was, before string) bool {
	return name == "operands swapped" && (strings.HasPrefix(was, "vr_eq_") || strings.HasPrefix(was, "vr_ne_")) ||
		name == "another cast" && strings.HasSuffix(before, "[")
}

// functionText is the definition of a function in the text of a C file.
func functionText(text, name string) string {
	body := regexp.MustCompile(`\n[^\n;]*\b` + name + `\([^\n;]*\) \{\n`).FindStringIndex(text)
	end := strings.Index(text[body[0]:], "\n}\n")
	return text[body[0] : body[0]+end+3]
}

// again compares another text for one function. It returns why it is not shown,
// or "".
func again(p *program, f *lowered.Function, text string) string {
	list, err := lex(text, 1)
	if err != nil {
		return err.Error()
	}
	q := &parser{list: list, types: p.f.types, f: &file{structs: p.f.structs, functions: p.f.functions}, phase: functionPhase}
	for q.at().kind != endToken {
		q.declaration()
	}
	if q.err != nil {
		return q.err.Error()
	}
	if len(q.f.bodies) != 1 {
		return "no function"
	}
	v := p.compare(f, q.f.bodies[0])
	if v.Shown {
		return ""
	}
	return v.String()
}

// TestWrongBlocks changes a block of the document, on both sides or on one, into
// two functions that do not do the same, in ways that no single change makes.
func TestWrongBlocks(t *testing.T) {
	around, list := blocks(t)
	for _, c := range []struct{ name, block, low, lowNow, c, cNow, why string }{
		{"a read more", "load_uint32", "return (*%p)", "return 0:uint32", "result = (*p);", "result = vr_and_u32((*p), (uint32_t)0);", "reads memory that the lowered form does not read"},
		{"a read less", "load_uint32", "return (*%p)", "return ((*%p) & 0:uint32)", "result = (*p);", "result = (uint32_t)0;", "does not read what the lowered form reads"},
		{"a statement behind a return", "returnEarly", "", "", "if (!(done)) {\n        number = x;", "number = x;\n    if (!(done)) {", "a statement is run though a `break` or a `return` may have run before it"},
		{"a statement behind a break under a question", "manyWays", "", "", "}\n            if (!(left_L2 || left_L1)) {\n", "", "a statement is run though a `break` or a `return` may have run before it"},
		{"a flag of an outer loop", "manyWays", "", "", "if (!(left_L2 || left_L1 || done)) {", "if (!(left_L2 || done)) {", "asks for done, left_L2, and what can be set is done, left_L1, left_L2"},
		{"a flag that is asked too early", "manyWays", "", "", "if (!(left_L2)) {", "if (!(left_L2 || done)) {", "asks for done, left_L2, and what can be set is left_L2"},
		{"a loop with the wrong flags", "loopAndBreak", "", "", "while (!(left_L1)) {", "while (true) {", "asks for no flag, and what can be set is left_L1"},
		{"a loop for a block", "blockAndBreak", "", "", "    {\n", "    while (true) {\n", "a loop or a block of the lowered form is none in the C"},
		{"another function", "callDropped", "func @callDropped", "func @other \"other\" (%ctx *Context, %x int64) int64\nfunc @callDropped", "callee(", "other(", "calls &other, and the lowered form &callee"},
		{"another struct", "pointerToPointer", "", "", "Large *", "Pair *", "the C has the type Pair, and the lowered form Large: elsewhere it is Pair"},
		{"a result that is dropped", "call", "", "", "t = callee(", "(void)callee(", "the C drops the result of a call, and the lowered form keeps it"},
		{"a result that is kept", "callDropped", "", "", "(void)callee(ctx, x)", "x = callee(ctx, x)", "the C keeps the result of a call, and the lowered form does not"},
		{"a register read once more", "registerLoad", "", "", "t = *(uint8_t volatile *)p;", "t = *(uint8_t volatile *)p;\n    t = *(uint8_t volatile *)p;", "the C does not keep the result of a `return`"},
		{"a register that is no register", "registerLoad", "", "", "*(uint8_t volatile *)p", "*(uint8_t *)p", "not taken for an atomic or a volatile one"},
		{"the value of an add from before", "atomicAdd", "", "", "vr_add_s64(atomic_fetch_add((_Atomic(int64_t) *)p, vr_more), vr_more)", "atomic_fetch_add((_Atomic(int64_t) *)p, vr_more)", "the C does not work out what an atomic add gives"},
		{"another expected value", "atomicCompareAndSwap", "", "", "vr_old = old;", "vr_old = new;", "keeps signed32(mem32[&new]), and the lowered form signed32(mem32[&old])"},
		{"a sign that is lost", "toInt_int8", "", "", "vr_s8((uint8_t)x)", "(int8_t)x", "a int64_t may not fit into a int8_t, and C11 leaves open what the cast gives"},
		{"another kind of panic", "panics", "", "", "vr_panic(ctx, 2,", "vr_panic(ctx, 3,", "the kind of the `panic` is 3, and in the lowered form IndexOutOfRange"},
		{"another context of a panic", "panics", "", "", "vr_panic(ctx, 2,", "vr_panic(NULL, 2,", "the context of the `panic` is 0"},
		{"no question for nil", "notNil", "", "", "p == NULL", "false", "asks for 0"},
		{"another pointer that is asked for nil", "notNil", "", "", "p == NULL", "ctx == NULL", "asks for (0 == mem64[&ctx])"},
		{"a number that is asked for nil", "notNil", "func @notNil \"notNil\" (%ctx *Context, %p *int64)", "func @notNil \"notNil\" (%ctx *Context, %p *int64, %n int64)", "int64_t *p) {\n    if (p", "int64_t *p, int64_t n) {\n    if (n", "asks a int64_t for NULL"},
		{"no place of a panic", "panicsAtAPlace", "", "", "4353", "1", "the kind of the `panic` is 1, and in the lowered form DivideByZero"},
		{"the value of the result", "returnEarly", "", "", "number = x;", "number = result;", "the value of result is used, which the lowered form does not have"},
	} {
		t.Run(c.name, func(t *testing.T) {
			b := list[slices.IndexFunc(list, func(b block) bool { return b.name == c.block })]
			if !strings.Contains(b.low, c.low) || !strings.Contains(b.c, c.c) {
				t.Fatalf("the block %s has another text:\n%s%s", c.block, b.low, b.c)
			}
			b.low, b.c = strings.Replace(b.low, c.low, c.lowNow, 1), strings.ReplaceAll(b.c, c.c, c.cNow)
			p, text := whole(t, around, b)
			r, err := Check(p, text)
			if err != nil {
				t.Fatal(err)
			}
			v := r.Functions[len(r.Functions)-1]
			if v.Shown || !strings.Contains(v.Why, c.why) || v.Line == 0 {
				t.Errorf("%s", v.String())
			}
		})
	}
}

// TestWrongFile changes the C file outside of the functions.
func TestWrongFile(t *testing.T) {
	around, list := blocks(t)
	i := slices.IndexFunc(list, func(b block) bool { return b.name == "callWithStruct" })
	p, text := whole(t, around, list[i])
	if r, err := Check(p, text); err != nil || !r.Shown() {
		t.Fatalf("the file is not shown: %v", err)
	}
	for _, c := range []struct{ name, old, now, why string }{
		{"a size", "sizeof(Pair) == 16", "sizeof(Pair) == 24", "Pair has 24 bytes at multiples of 8, and Pair of the lowered form 16 at multiples of 8"},
		{"an alignment", "_Alignof(Pair) == 8", "_Alignof(Pair) == 4", "Pair has 16 bytes at multiples of 4"},
		{"an offset", "offsetof(Pair, b) == 8", "offsetof(Pair, b) == 12", "nothing says that the field b of Pair lies at 8"},
		{"a field of another type", "int32_t b;", "uint32_t b;", "the field b of Pair: the C has the type uint32_t, and the lowered form int32"},
		{"a field too many", "int32_t b;", "int32_t b; int32_t c;", "Pair has a field c that the lowered form does not have"},
		{"a field missing", "int64_t a; int32_t b;", "int64_t a;", "Pair has no field for b"},
		{"no layout", "_Static_assert(sizeof(Pair) == 16 && _Alignof(Pair) == 8 && offsetof(Pair, a) == 0 && offsetof(Pair, b) == 8, \"the layout\");", "", "nothing says what layout the C compiler gives Pair"},
		{"a string", "\"text\"", "\"Text\"", `has "Text" in 5 bytes, and the lowered form "text" and a 0`},
		{"the size of a string", "text[5]", "text[6]", `has "text" in 6 bytes`},
		{"a start value", "number = INT64_C(0);", "number = INT64_C(1);", "has 1 as a int64_t, and the lowered form 0"},
		{"a constant variable", "static int64_t number", "static const int64_t number", "number is constant, and the program may write to it"},
		{"a variable for everybody", "static int64_t number", "int64_t number", "other files can use number"},
		{"a variable too many", "static Pair pair = {0};", "static Pair pair = {0};\nstatic Pair more = {0};", "the lowered form has no variable for more"},
		{"a variable missing", "static Pair pair = {0};\n", "", "the file has no variable for pair"},
		{"variables in another order", "static int64_t number = INT64_C(0);\nstatic Pair pair = {0};", "static Pair pair = {0};\nstatic int64_t number = INT64_C(0);", "the C has the type Pair, and the lowered form int64"},
		{"a function for everybody", "static void callWithStruct", "void callWithStruct", "can be called from outside, or cannot"},
		{"a function too many", "static void callWithStruct(vr_ctx *ctx, vr_fn_1 f, Pair *p, Large *q) {", "static void more(void) {\n}\nstatic void callWithStruct(vr_ctx *ctx, vr_fn_1 f, Pair *p, Large *q) {", "the lowered form has no function for more"},
		{"another name for what is outside", "runtime_check", "runtime_other", "runtime_other is called runtime_check in the lowered form"},
		{"another panic", "(ctx, kind, a, b, c);\n", "(ctx, kind, b, a, c);\n", "vr_panic does something else"},
		{"a panic that comes back", "\twhile (true) {\n\t}\n", "", "vr_panic does something else"},
		{"a main that nothing asks for", "    t = (f)(ctx, (*p), (*q));\n}", "    t = (f)(ctx, (*p), (*q));\n}\nint main(void) {\n}", "nothing asks for main"},
		{"another signature", "typedef Pair (*vr_fn_1)(vr_ctx *, Pair, Large);", "typedef Pair (*vr_fn_1)(vr_ctx *, Large, Pair);", "Large has 72 bytes at multiples of 8, and Pair of the lowered form 16"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if !strings.Contains(text, c.old) {
				t.Fatalf("the file has no %q:\n%s", c.old, text[len(head):])
			}
			r, err := Check(p, strings.ReplaceAll(text, c.old, c.now))
			if err != nil {
				t.Fatal(err)
			}
			var said []string
			for i := range r.Functions {
				said = append(said, meaning.Symbol(r.Functions[i].Function)+": "+r.Functions[i].String())
			}
			for _, x := range r.Tables {
				said = append(said, x.Name+": "+x.Why)
			}
			said = append(said, r.Problems...)
			if (c.why == "") != r.Shown() || !strings.Contains(strings.Join(said, "\n"), c.why) {
				t.Errorf("no message has %q:\n%s", c.why, strings.Join(said, "\n"))
			}
		})
	}
}

// TestMoreNames compares the C of a program whose counters have names for others,
// and then with each of the lines for them changed.
func TestMoreNames(t *testing.T) {
	cc := fixtureCC(t)
	if runtime.GOOS == "darwin" {
		testbuild.NeedTools(t, "ld.lld")
		cc = filepath.Join(t.TempDir(), "elf-cc")
		const script = `#!/bin/sh
case " $* " in *" -r "*) set -- -fuse-ld=lld "$@";; esac
exec clang --target=x86_64-unknown-linux-gnu "$@"
`
		if err := os.WriteFile(cc, []byte(script), 0700); err != nil {
			t.Fatal(err)
		}
	}
	b := testbuild.Build(t, testbuild.Compiler(t), filepath.Join(testbuild.Root(t), "examples", "kernel"), "-target", "freestanding/amd64", "-backend", "c", "-cc", cc, "-cover")
	p, err := lowered.ReadFile(b.Lowered)
	if err != nil {
		t.Fatal(err)
	}
	fixture := readFixture(t, b.Lowered)
	const end = `__asm__(".globl vr_cover_end\012\011.set vr_cover_end, runtime_cover_counters + 592"); /* E-21 */`
	for _, c := range []struct{ name, old, now, why string }{
		{"the program", "", "", ""},
		{"a line missing", end, "", "the other names of runtime_cover_counters are given by"},
		{"another end", "runtime_cover_counters + 592", "runtime_cover_counters + 584", "the other names of runtime_cover_counters are given by"},
		{"a line too many", end, end + "\n" + end, "the other names of runtime_cover_counters are given by"},
		{"a static variable", "const int64_t runtime_cover_mode =", "static const int64_t runtime_cover_mode =", "a C compiler may leave out runtime_cover_mode"},
	} {
		t.Run(c.name, func(t *testing.T) {
			r, err := fixture.compare(t, p, c.old, c.now)
			if c.name == "a static variable" {
				failure, ok := errors.FromError(err)
				if !ok || !failure.HasRoute("placementIndex.parse.BadCProject") || failure.Metadata["symbol"] != "runtime_cover_mode" {
					t.Fatalf("wrong linkage diagnostic: %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if said := strings.Join(r.Problems, "\n"); (c.why == "") != r.Shown() || !strings.Contains(said, c.why) {
				t.Errorf("no message has %q:\n%s", c.why, said)
			}
		})
	}
}

func fixtureCC(t *testing.T) string {
	t.Helper()
	cc := "gcc"
	if runtime.GOOS == "darwin" {
		cc = "clang"
	}
	testbuild.NeedTools(t, cc)
	return cc
}

func expectProjectFailure(t *testing.T, err error, want, symbol string) {
	t.Helper()
	e, ok := errors.FromError(err)
	if !ok || !e.HasRoute("placementIndex.parse.BadCProject") || e.Message != want || symbol != "" && e.Metadata["symbol"] != symbol {
		t.Fatalf("expected project rejection %q for %q, got %v", want, symbol, err)
	}
}
