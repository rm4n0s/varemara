package cgen

import (
	"strings"

	"github.com/rm4n0s/varemara/internal/lower"
)

// asanHooks writes the bodies of the functions that mark a range of memory
// for the address sanitizer (lower.PoisonExtern and its companions, SPEC
// §27.4) that the program declares, and nothing for a program that does not.
// Their declaration is the one that every function of C has; here is the
// definition, with the sanitizer's own functions in a build that has the
// sanitizer and nothing in the others: a build with the thread sanitizer, a
// release build and the one of the plain flags never refer to them. A program
// with lower.Program.AsanReport has the callback of the reports, which calls it
// with a zero context.
func (g *generator) asanHooks() {
	var names []string
	for _, f := range g.prog.Funcs {
		names = append(names, f.Extern)
	}
	report := ""
	if f := g.prog.AsanReport; f != nil {
		report = g.symbols[f] + "(&ctx, (uint8_t *)text, (uint64_t)(uintptr_t)__asan_get_report_address(), (uint8_t *)__asan_get_report_description()); /* E-9 */"
	}
	if text := AsanHooks(report, names...); text != "" {
		g.printf("\n/* The address sanitizer's view of a range (SPEC §27.4). */\n%s", text)
	}
}

// AsanHooks returns the C that defines the functions of the names given, the
// ones of lower.PoisonExtern, lower.UnpoisonExtern, lower.SanitizedExtern and
// lower.InstallExtern, and nothing for another name. The C backend has them in
// its file, and the start file of a native program that stands on the C
// library has them too (internal/build), so the runtime has the same functions
// in both. report is the C statement that the callback of the reports of the
// sanitizer runs, with a zero context named ctx and the text of the report
// named text; with "" the program has no callback and the function of
// lower.InstallExtern does nothing.
func AsanHooks(report string, names ...string) string {
	var b strings.Builder
	for _, name := range names {
		body, ok := asanBodies[name]
		if name == lower.InstallExtern {
			body, ok = asanInstall(report), true
		}
		if !ok {
			continue
		}
		if b.Len() == 0 {
			b.WriteString(asanDetect)
		}
		b.WriteString(body)
	}
	return b.String()
}

// asanInstall returns the definition of the function of lower.InstallExtern:
// with a report, the callback that the sanitizer calls with the text of a
// report before it ends the program, and the call that sets it; without one,
// nothing.
func asanInstall(report string) string {
	if report == "" {
		return `void vr_asan_install(void);
void vr_asan_install(void) {}
`
	}
	return `#if defined(VR_ASAN_HOOKS)
void __asan_set_error_report_callback(void (*callback)(const char *));
void *__asan_get_report_address(void);
const char *__asan_get_report_description(void);
static void vr_asan_report(const char *text) {
    vr_ctx ctx = {0};
    ` + report + `
}
#endif
void vr_asan_install(void);
void vr_asan_install(void) {
#if defined(VR_ASAN_HOOKS)
    __asan_set_error_report_callback(vr_asan_report);
#endif
}
`
}

// asanBodies has the definition of each function, by its name in C. Only the
// whole granules of eight bytes inside a poisoned range are marked: a partial
// granule would make a live byte next to the range inaccessible.
var asanBodies = map[string]string{
	lower.PoisonExtern: `void vr_asan_poison(void *p, uintptr_t n);
void vr_asan_poison(void *p, uintptr_t n) {
#if defined(VR_ASAN_HOOKS)
    uintptr_t a = (uintptr_t)p;
    if (n <= UINTPTR_MAX - a - (uintptr_t)7) {
        uintptr_t lo = (a + (uintptr_t)7) & ~(uintptr_t)7, hi = (a + n) & ~(uintptr_t)7;
        if (hi > lo) {
            __asan_poison_memory_region((void *)lo, (size_t)(hi - lo)); /* E-9 */
        }
    }
#else
    (void)p;
    (void)n;
#endif
}
`,
	lower.UnpoisonExtern: `void vr_asan_unpoison(void *p, uintptr_t n);
void vr_asan_unpoison(void *p, uintptr_t n) {
#if defined(VR_ASAN_HOOKS)
    if (n > (uintptr_t)0) {
        __asan_unpoison_memory_region(p, (size_t)n);
    }
#else
    (void)p;
    (void)n;
#endif
}
`,
	lower.SanitizedExtern: `int32_t vr_asan_active(void);
int32_t vr_asan_active(void) {
    int32_t active = 0;
#if defined(VR_ASAN_HOOKS)
    active = 1;
#endif
    return active;
}
`,
}

// asanDetect says whether the build has the address sanitizer, and has the
// two functions of its interface that the hooks call (they are declared here,
// so that no header of the sanitizer is needed).
const asanDetect = `#include <stddef.h>
#include <stdint.h>
#if defined(__SANITIZE_ADDRESS__)
#define VR_ASAN_HOOKS 1
#elif defined(__has_feature)
#if __has_feature(address_sanitizer)
#define VR_ASAN_HOOKS 1
#endif
#endif
#if defined(VR_ASAN_HOOKS)
void __asan_poison_memory_region(void const volatile *addr, size_t size);
void __asan_unpoison_memory_region(void const volatile *addr, size_t size);
#endif
`
