package c

import (
	"fmt"
	"slices"
	"strings"

	"github.com/rm4n0s/varemara/check/lowered"
	"github.com/rm4n0s/varemara/check/meaning"
)

// The functions of C that the lowered form names and that this file has a text
// for.
const (
	reflectName = "vr_reflect_call"
	threadName  = "vr_thread_start"
	installName = "vr_asan_install"
	callName    = "vr_rcall_" // and the number of a line `shape`
)

// panicText is vr_panic, which calls the function of the line `check`.
const panicText = `static _Noreturn void vr_panic(vr_ctx *ctx, int32_t kind, int64_t a, int64_t b, int64_t c) {
	CHECK(ctx, kind, a, b, c);
	while (true) {
	}
}`

const installText = `static void vr_asan_install(void) {}`

const poisonText = `static void vr_asan_poison(void *p, uint64_t n) {
	(void)p;
	(void)n;
}
static void vr_asan_unpoison(void *p, uint64_t n) {
	(void)p;
	(void)n;
}
static int32_t vr_asan_active(void) {
	return 0;
}`

// The same functions in a build with the address sanitizer. REPORT is the
// function of the line `asanreport`; without such a line vr_asan_install has the
// text that it has in every other build.
const (
	installAddressText = `void __asan_set_error_report_callback(void (*callback)(const char *));
void *__asan_get_report_address(void);
const char *__asan_get_report_description(void);
static void vr_asan_report(const char *text);
static void vr_asan_report(const char *text) {
	vr_ctx ctx = {0};
	REPORT(&ctx, (uint8_t *)text, (uint64_t)(uintptr_t)__asan_get_report_address(), (uint8_t *)__asan_get_report_description());
}
static void vr_asan_install(void) {
	__asan_set_error_report_callback(vr_asan_report);
}`

	poisonAddressText = `void __asan_poison_memory_region(void const volatile *addr, size_t size);
static void vr_asan_poison(void *p, uint64_t n) {
	uint64_t a = (uint64_t)(uintptr_t)p;
	if (n <= UINT64_MAX - a - UINT64_C(7)) {
		uint64_t lo = (a + UINT64_C(7)) & ~UINT64_C(7);
		uint64_t hi = (a + n) & ~UINT64_C(7);
		if (hi > lo) {
			__asan_poison_memory_region((void *)(uintptr_t)lo, (size_t)(hi - lo));
		}
	}
}
void __asan_unpoison_memory_region(void const volatile *addr, size_t size);
static void vr_asan_unpoison(void *p, uint64_t n) {
	if (n > UINT64_C(0)) {
		__asan_unpoison_memory_region(p, (size_t)n);
	}
}
static int32_t vr_asan_active(void) {
	return 1;
}`
)

// optionsText is what a program tells the sanitizer that it is built with; OPTIONS
// is the function that the sanitizer asks (sanitizerNames).
const optionsText = `const char *OPTIONS(void);
const char *OPTIONS(void) {
	return "allocator_may_return_null=1";
}`

const threadText = `void vr_thread_main(void *arg);
void vr_thread_main(void *arg) {
	vr_ctx ctx = {0};
	THREAD(&ctx, arg);
}`

const profiledThreadText = `void vr_thread_main(void *arg);
void vr_thread_main(void *arg) {
	vr_ctx ctx = {0};
	void (*volatile entry)(vr_ctx *, void *) = THREAD;
	entry(&ctx, arg);
}`

const mainText = `int main(int argc, char **argv) {
	vr_ctx ctx = {0};
	START(&ctx, (int32_t)argc, (void *)argv);
	return 0;
}`

// isPart says whether the grammar has no text for the function.
// sanitizer is that of the build: only a build with one has its functions.
func isPart(name, sanitizer string) bool {
	return strings.HasPrefix(name, callName) || slices.Contains(sanitizerNames()[sanitizer], name) ||
		slices.Contains([]string{reflectName, installName, "vr_asan_poison", "vr_asan_unpoison", "vr_asan_active", "vr_thread_main", "main"}, name)
}

// sanitizerNames has the functions that the C of a build with a sanitizer has
// besides those of every build; the first is the one that the sanitizer asks for
// its options.
func sanitizerNames() map[string][]string {
	return map[string][]string{
		lowered.SanitizeAddress: {"__asan_default_options", "__asan_set_error_report_callback", "__asan_get_report_address", "__asan_get_report_description",
			"__asan_poison_memory_region", "__asan_unpoison_memory_region", "vr_asan_report"},
		lowered.SanitizeThread: {"__tsan_default_options"},
	}
}

// named finds the function of C for one of the lowered form.
func (p *program) named(f *lowered.Function) string {
	for name, symbol := range p.symbols {
		if f != nil && symbol == meaning.Symbol(f) && p.prototypes[name] != nil {
			return name
		}
	}
	return "?"
}

// parts compares the functions that stand behind those of the lowered form with
// the texts that they have, one after the other.
func (p *program) parts(r *Report, bodies map[string]*function) {
	body := bodies[panicName]
	delete(bodies, panicName)
	if body == nil {
		r.say("%s has no body", panicName)
	} else if !p.isPanic(body) {
		r.say("line %d: %s does something else than to call the function of the line `check`", body.line, panicName)
	}
	extern := map[string]bool{}
	for _, f := range p.low.Functions {
		extern[f.Extern] = true
	}
	rest := p.f.parts
	next := func(text string) {
		if p.shared != nil {
			for _, name := range fixedNames() {
				for _, typ := range []string{"void", "int32_t"} {
					start := typ + " " + name + "("
					text = strings.ReplaceAll(text, "static "+start, start)
				}
			}
		}
		want, err := lex(text, 1)
		if err != nil {
			r.say("the text of a part is no C: %v", err)
			return
		}
		want = want[:len(want)-1]
		for len(want) > 0 {
			if len(rest) == 0 {
				r.say("the file ends before the function with the text %s", first(want))
				return
			}
			have := rest[0]
			rest = rest[1:]
			n := min(len(want), len(have.tokens))
			if !slices.EqualFunc(have.tokens, want[:n], func(a, b token) bool { return a.kind == b.kind && a.text == b.text }) {
				r.say("line %d: %s has another text than SHAPES-c.md gives it", have.line, have.name)
				return
			}
			want = want[n:]
		}
	}
	if extern[reflectName] {
		p.calls(r, &rest, next)
	}
	install, poison := installText, poisonText
	if p.low.Sanitizer == lowered.SanitizeAddress {
		poison = poisonAddressText
		if p.low.AsanReport != nil {
			install = strings.Replace(installAddressText, "REPORT", p.named(p.low.AsanReport), 1)
		}
	}
	if extern[installName] {
		next(install)
	}
	if extern["vr_asan_poison"] {
		next(poison)
	}
	if extern[threadName] {
		text := threadText
		if slices.ContainsFunc(p.low.Functions, func(f *lowered.Function) bool { return meaning.Symbol(f) == "runtime_ProfileStart" }) {
			text = profiledThreadText
		}
		next(strings.Replace(text, "THREAD", p.named(p.low.Thread), 1))
	}
	if p.low.Start != nil && p.low.Word != 4 { // the start of a module is a function of the program
		before := len(r.Problems)
		if names := sanitizerNames()[p.low.Sanitizer]; len(names) > 0 {
			next(strings.ReplaceAll(optionsText, "OPTIONS", names[0]))
		}
		next(strings.Replace(mainText, "START", p.named(p.low.Start), 1))
		r.Entries = 1
		if len(r.Problems) == before {
			r.EntriesShown = 1
		}
	}
	for _, x := range rest {
		r.say("line %d: nothing asks for %s", x.line, x.name)
	}
}

// first is the start of some tokens, for people.
func first(list []token) string {
	var words []string
	for _, t := range list[:min(len(list), 8)] {
		words = append(words, t.text)
	}
	return strings.Join(words, " ")
}

// isPanic compares vr_panic with its text.
func (p *program) isPanic(f *function) bool {
	text := panicText
	if p.shared != nil {
		text = strings.TrimPrefix(text, "static ")
	}
	tokens, err := lex(strings.Replace(text, "CHECK", p.named(p.low.Check), 1), 1)
	if err != nil {
		return false
	}
	q := &parser{list: tokens, types: map[string]*ctype{"vr_ctx": {kind: structKind, name: "vr_ctx"}}, f: &file{}}
	for name, k := range baseTypes(p.low.Word) {
		q.types[name] = &ctype{kind: k}
	}
	q.declaration()
	if q.err != nil || len(q.f.bodies) != 1 {
		return false
	}
	want := q.f.bodies[0]
	return agree(p.prototypes[panicName], &f.prototype) == "" && agree(&want.prototype, &f.prototype) == "" && slices.Equal(want.names, f.names) &&
		len(f.locals) == 0 && f.result == "" && sameStatements(want.body, f.body)
}

func sameStatements(a, b []*stmt) bool {
	return slices.EqualFunc(a, b, func(x, y *stmt) bool {
		return x.op == y.op && x.asks == y.asks && x.hasElse == y.hasElse && x.local == nil && y.local == nil && slices.Equal(x.flags, y.flags) &&
			sameExpr(x.place, y.place) && sameExpr(x.value, y.value) && sameStatements(x.body, y.body) && sameStatements(x.other, y.other)
	})
}

func sameExpr(a, b *expr) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.op == b.op && a.text == b.text && a.bits == b.bits && (a.typ == nil) == (b.typ == nil) && (a.typ == nil || sameType(a.typ, b.typ)) &&
		sameExpr(a.x, b.x) && sameExpr(a.y, b.y) && slices.EqualFunc(a.args, b.args, sameExpr)
}

// calls compares the functions that call a function by its address for
// `reflect`: one for each line `shape`, and the one that chooses among them.
// Their text follows from the type of the function.
func (p *program) calls(r *Report, rest *[]part, next func(text string)) {
	frame := p.low.Struct("runtime_CallFrame")
	s := p.f.structs["runtime_CallFrame"]
	if frame == nil || s == nil {
		r.say("the file has no runtime_CallFrame, and calls by address")
		return
	}
	for _, f := range frame.Fields {
		if at, ok := s.offsets[f.Name]; !ok || at != f.Offset {
			r.say("the field %s of runtime_CallFrame lies somewhere else", f.Name)
		}
	}
	var choose strings.Builder
	for i, shape := range p.low.Shapes {
		name := callName + fmt.Sprint(i)
		text := ""
		if len(*rest) > 0 {
			// Which name the type of the function has in C stands in its cast.
			for _, t := range (*rest)[0].tokens {
				if t.kind == nameToken && p.f.functions[t.text] != nil {
					if why := p.ts.pair(&ctype{kind: functionKind, name: t.text}, shape); why != "" {
						r.say("%s: %s", name, why)
						return
					}
					text = callText(name, t.text, p.f.functions[t.text], p.ts)
					break
				}
			}
		}
		if text == "" {
			r.say("the file has no %s for the type %s", name, shape)
			return
		}
		next(text)
		fmt.Fprintf(&choose, "case %d: %s((vr_ctx *)ctx, fr->Fn, w, fr); break;\n", i, name)
	}
	next("static void vr_reflect_call(void *ctx, runtime_CallFrame *fr) { uint64_t *w = (uint64_t *)fr->Words; (void)w; switch (fr->Shape) {\n" +
		choose.String() + "default: break; } }")
}

// callText is the function that calls one of the type: each parameter behind the
// context comes from a word of the frame, and the result goes back to it. It is
// "" for a type that SHAPES-c.md says nothing of.
func callText(name, typ string, s *signature, ts *types) string {
	word := 0
	next := func() string {
		word++
		return fmt.Sprintf("w[%d]", word-1)
	}
	before, after := "", ""
	switch t := s.result; {
	case isVoid(t):
	case t.kind == structKind && !ts.empty(t):
		before = "*(" + t.String() + " *)(uintptr_t)" + next() + " = "
	case t.float():
		before = "uint64_t bits = UINT64_C(0); *(" + t.String() + " *)(&bits) = "
		after = "fr->RetF = bits;"
	case t.address():
		before = "fr->Ret = (uint64_t)(uintptr_t)"
	case t.kind != structKind:
		before = "fr->Ret = (uint64_t)"
	default:
		before = "(void)" // a struct of no bytes comes back in no word
	}
	args := "ctx"
	for _, t := range s.params[1:] {
		args += ", "
		switch {
		case t.kind == structKind && ts.empty(t):
			args += "(" + t.String() + "){0}" // it has no word
		case t.kind == structKind:
			args += "*(" + t.String() + " *)(uintptr_t)" + next()
		case t.float():
			args += "*(" + t.String() + " *)(&" + next() + ")"
		case t.address():
			args += "(" + t.String() + ")(uintptr_t)" + next()
		case t.kind == boolKind:
			args += "(bool)((" + next() + " & UINT64_C(0xff)) != UINT64_C(0))"
		case t.kind == s64Kind:
			args += "vr_s64(" + next() + ")"
		case t.signed():
			args += "vr_s" + strings.Trim(t.String(), "int_") + "((u" + t.String() + ")" + next() + ")"
		default:
			args += "(" + t.String() + ")" + next()
		}
	}
	return "static void " + name + "(vr_ctx *ctx, void *fn, uint64_t *w, runtime_CallFrame *fr) { (void)w; (void)fr; " +
		before + "((" + typ + ")(uintptr_t)fn)(" + args + ");" + after + " }"
}
