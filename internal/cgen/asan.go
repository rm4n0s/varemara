package cgen

import (
	"strings"

	"github.com/rm4n0s/varemara/internal/lower"
)

// asanHooks writes the bodies of the functions that mark a range of memory
// for the address sanitizer (lower.PoisonExtern and its two companions, SPEC
// §27.4) that the program declares, and nothing for a program that does not.
// Their declaration is the one that every function of C has; here is the
// definition, with the sanitizer's own functions in a build that has the
// sanitizer and nothing in the others: a build with the thread sanitizer, a
// release build and the one of the plain flags never refer to them.
func (g *generator) asanHooks() {
	var names []string
	for _, f := range g.prog.Funcs {
		names = append(names, f.Extern)
	}
	if text := AsanHooks(names...); text != "" {
		g.printf("\n/* The address sanitizer's view of a range (SPEC §27.4). */\n%s", text)
	}
}

// AsanHooks returns the C that defines the functions of the names given, the
// ones of lower.PoisonExtern, lower.UnpoisonExtern and lower.SanitizedExtern,
// and nothing for another name. The C backend has them in its file, and the
// start file of a native program that stands on the C library has them too
// (internal/build), so the runtime has the same functions in both.
func AsanHooks(names ...string) string {
	var b strings.Builder
	for _, name := range names {
		body, ok := asanBodies[name]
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

// asanBodies has the definition of each function, by its name in C. Only the
// whole granules of eight bytes inside a poisoned range are marked: a partial
// granule would make a live byte next to the range inaccessible.
var asanBodies = map[string]string{
	lower.PoisonExtern: `void vr_asan_poison(void *p, uintptr_t n);
void vr_asan_poison(void *p, uintptr_t n) {
#if defined(VR_ASAN_HOOKS)
    uintptr_t a = (uintptr_t)p;
    if (n <= UINTPTR_MAX - a - 7) {
        uintptr_t lo = (a + 7) & ~(uintptr_t)7, hi = (a + n) & ~(uintptr_t)7;
        if (hi > lo) {
            __asan_poison_memory_region((void *)lo, (size_t)(hi - lo));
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
    if (n > 0) {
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
#if defined(VR_ASAN_HOOKS)
    return 1;
#else
    return 0;
#endif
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
