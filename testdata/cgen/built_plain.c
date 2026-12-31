typedef struct vr_string vr_string;
typedef struct vr_slice vr_slice;
typedef struct vr_iface vr_iface;
typedef struct vr_dynamic vr_dynamic;
typedef struct vr_func vr_func;
typedef struct vr_frame vr_frame;
typedef struct vr_ctx vr_ctx;
typedef struct vr_array_1 vr_array_1;
typedef struct main_Pair main_Pair;
typedef struct main_Tight main_Tight;
typedef struct main_Empty main_Empty;
typedef struct vr_array_2 vr_array_2;
typedef struct main_Starts main_Starts;

struct vr_string {
    uint8_t *data;
    int64_t len;
};
_Static_assert(sizeof(vr_string) == 16 && _Alignof(vr_string) == 8 && offsetof(vr_string, data) == 0 && offsetof(vr_string, len) == 8, "the layout of vr_string");

struct vr_slice {
    void *data;
    int64_t len;
    int64_t cap;
};
_Static_assert(sizeof(vr_slice) == 24 && _Alignof(vr_slice) == 8 && offsetof(vr_slice, data) == 0 && offsetof(vr_slice, len) == 8 && offsetof(vr_slice, cap) == 16, "the layout of vr_slice");

struct vr_iface {
    void *tab;
    void *data;
};
_Static_assert(sizeof(vr_iface) == 16 && _Alignof(vr_iface) == 8 && offsetof(vr_iface, tab) == 0 && offsetof(vr_iface, data) == 8, "the layout of vr_iface");

struct vr_dynamic {
    void *data;
    int64_t len;
    int64_t cap;
    vr_iface alloc;
};
_Static_assert(sizeof(vr_dynamic) == 40 && _Alignof(vr_dynamic) == 8 && offsetof(vr_dynamic, data) == 0 && offsetof(vr_dynamic, len) == 8 && offsetof(vr_dynamic, cap) == 16 && offsetof(vr_dynamic, alloc) == 24, "the layout of vr_dynamic");

struct vr_func {
    void *code;
    void *env;
};
_Static_assert(sizeof(vr_func) == 16 && _Alignof(vr_func) == 8 && offsetof(vr_func, code) == 0 && offsetof(vr_func, env) == 8, "the layout of vr_func");

struct vr_frame {
    vr_frame *parent;
    void *fn;
};
_Static_assert(sizeof(vr_frame) == 16 && _Alignof(vr_frame) == 8 && offsetof(vr_frame, parent) == 0 && offsetof(vr_frame, fn) == 8, "the layout of vr_frame");

struct vr_ctx {
    vr_frame *route;
    vr_frame *fateRoot;
    vr_iface allocator;
    vr_iface temp;
    void *fate;
    void *cancel;
    void *caller;
    void *test;
};
_Static_assert(sizeof(vr_ctx) == 80 && _Alignof(vr_ctx) == 8 && offsetof(vr_ctx, route) == 0 && offsetof(vr_ctx, fateRoot) == 8 && offsetof(vr_ctx, allocator) == 16 && offsetof(vr_ctx, temp) == 32 && offsetof(vr_ctx, fate) == 48 && offsetof(vr_ctx, cancel) == 56 && offsetof(vr_ctx, caller) == 64 && offsetof(vr_ctx, test) == 72, "the layout of vr_ctx");

struct vr_array_1 { /* [2]int8 */
    int8_t a[2];
};
_Static_assert(sizeof(vr_array_1) == 2 && _Alignof(vr_array_1) == 1, "the layout of vr_array_1");

struct main_Pair {
    vr_array_1 first;
    double second;
};
_Static_assert(sizeof(main_Pair) == 16 && _Alignof(main_Pair) == 8 && offsetof(main_Pair, first) == 0 && offsetof(main_Pair, second) == 8, "the layout of main_Pair");

struct __attribute__((packed)) main_Tight {
    int8_t a;
    int64_t b;
};
_Static_assert(sizeof(main_Tight) == 9 && _Alignof(main_Tight) == 1 && offsetof(main_Tight, a) == 0 && offsetof(main_Tight, b) == 1, "the layout of main_Tight");

struct main_Empty {
};
_Static_assert(sizeof(main_Empty) == 0 && _Alignof(main_Empty) == 1, "the layout of main_Empty");

struct vr_array_2 { /* [3]int8 */
    int8_t a[3];
};
_Static_assert(sizeof(vr_array_2) == 3 && _Alignof(vr_array_2) == 1, "the layout of vr_array_2");

struct main_Starts {
    uint8_t *text;
    void *other;
    void *run;
    main_Pair pair;
    vr_array_2 list;
    bool last;
};
_Static_assert(sizeof(main_Starts) == 48 && _Alignof(main_Starts) == 8 && offsetof(main_Starts, text) == 0 && offsetof(main_Starts, other) == 8 && offsetof(main_Starts, run) == 16 && offsetof(main_Starts, pair) == 24 && offsetof(main_Starts, list) == 40 && offsetof(main_Starts, last) == 43, "the layout of main_Starts");

/* The runtime ends the program for a mistake that a check found. */
__attribute__((unused)) static _Noreturn void vr_panic(vr_ctx *ctx, int32_t kind, int64_t a, int64_t b, int64_t c);

/* Functions. */
void runtime_poison(void *p, uint64_t n) __asm__("vr_asan_poison");
void runtime_unpoison(void *p, uint64_t n) __asm__("vr_asan_unpoison");
int32_t runtime_active(void) __asm__("vr_asan_active");
void runtime_install(void) __asm__("vr_asan_install");
int32_t runtime_save(void *buf) __asm__("_setjmp") __attribute__((returns_twice));
int32_t runtime_spawn(void *arg) __asm__("vr_thread_start");
void runtime_asanExplain(vr_ctx *ctx, uint8_t *text, uint64_t addr, uint8_t *kind);
void runtime_threadMain(vr_ctx *ctx, void *arg);
void runtime_panicCheck(vr_ctx *ctx, int32_t kind, int64_t a, int64_t b, int64_t c);
int64_t bits_Both(vr_ctx *ctx, int64_t x);
int64_t byteorder_Load(vr_ctx *ctx, int64_t x);
int64_t bits_Idle(vr_ctx *ctx, int64_t x);
void sha_block(vr_ctx *ctx);
void crypto_Equal(vr_ctx *ctx);
void cryptox_no(vr_ctx *ctx);
VR_X86(__attribute__((target("avx2")))) void main_wide(vr_ctx *ctx);
int64_t main_forC(void) __asm__("c_name");
void runtime_rt0(vr_ctx *ctx, int32_t argc, void *argv);

static _Noreturn void vr_panic(vr_ctx *ctx, int32_t kind, int64_t a, int64_t b, int64_t c) {
    runtime_panicCheck(ctx, kind, a, b, c);
    __builtin_trap(); /* the runtime does not come back */
}

/* Constant bytes and variables. */
const uint8_t text[5] = "a\"\?\012";
const uint8_t unused_text[3] = "no";
extern int64_t main_counter;
main_Starts main_start = {(uint8_t *)text, (void *)&main_counter, (void *)runtime_threadMain, {{{(int8_t)0}}, 0x0p+00}, {{(int8_t)0}}, true};
int64_t main_counter = 0;
__asm__(".globl first_name\012\011.set first_name, main_counter");
__asm__(".globl end_name\012\011.set end_name, main_counter + 8");
main_Pair main_pairs = {0};
main_Tight main_tights = {0};
main_Empty main_none;
const vr_array_2 main_list = {{(int8_t)1, (int8_t)0, (int8_t)-2}};
extern int32_t main_constant __asm__("vr_const_1");
int32_t main_unread = (int32_t)0;
int32_t main_forgotten = (int32_t)0;

void runtime_asanExplain(vr_ctx *ctx, uint8_t *text, uint64_t addr, uint8_t *kind) {
    (void)ctx;
    (void)text;
    (void)addr;
    (void)kind;
    return;
}

void runtime_threadMain(vr_ctx *ctx, void *arg) {
    (void)ctx;
    (void)arg;
    return;
}

void runtime_panicCheck(vr_ctx *ctx, int32_t kind, int64_t a, int64_t b, int64_t c) {
    (void)ctx;
    (void)kind;
    (void)a;
    (void)b;
    (void)c;
    return;
}

int64_t bits_Both(vr_ctx *ctx, int64_t x) {
    (void)ctx;
    return x + 1;
}

int64_t byteorder_Load(vr_ctx *ctx, int64_t x) {
    (void)ctx;
    return x + 1;
}

int64_t bits_Idle(vr_ctx *ctx, int64_t x) {
    (void)ctx;
    return x + 1;
}

void sha_block(vr_ctx *ctx) {
    bits_Both(ctx, 1);
    byteorder_Load(ctx, 1);
    return;
}

void crypto_Equal(vr_ctx *ctx) {
    (void)ctx;
    return;
}

void cryptox_no(vr_ctx *ctx) {
    (void)ctx;
    return;
}

VR_X86(__attribute__((target("avx2")))) void main_wide(vr_ctx *ctx) {
    (void)ctx;
    return;
}

int64_t main_forC(void) {
    return 7;
}

void runtime_rt0(vr_ctx *ctx, int32_t argc, void *argv) {
    int32_t volatile n = 0;
    int64_t volatile m = 0;
    (void)argc;
    runtime_poison(argv, UINT64_C(8));
    runtime_unpoison(argv, UINT64_C(8));
    n = runtime_active();
    runtime_install();
    n = runtime_save(argv);
    n = runtime_spawn(argv);
    sha_block(ctx);
    crypto_Equal(ctx);
    cryptox_no(ctx);
    main_wide(ctx);
    bits_Both(ctx, 2);
    m = *(int64_t volatile *)(&main_counter);
    *(int64_t volatile *)(&main_counter) = m;
    n = main_constant;
    main_unread = n;
    if (main_start.last) {
        main_tights = (main_Tight){0};
        m = main_tights.b;
        main_pairs = main_pairs;
    }
    vr_panic(ctx, 2, m, (int64_t)main_list.a[2], 0); /* IndexOutOfRange */
}

/* The address sanitizer's view of a range (SPEC §27.4). */
#include <stddef.h>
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
void vr_asan_poison(void *p, uintptr_t n);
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
void vr_asan_unpoison(void *p, uintptr_t n);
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
int32_t vr_asan_active(void);
int32_t vr_asan_active(void) {
    int32_t active = 0;
#if defined(VR_ASAN_HOOKS)
    active = 1;
#endif
    return active;
}
#if defined(VR_ASAN_HOOKS)
void __asan_set_error_report_callback(void (*callback)(const char *));
void *__asan_get_report_address(void);
const char *__asan_get_report_description(void);
static void vr_asan_report(const char *text) {
    vr_ctx ctx = {0};
    runtime_asanExplain(&ctx, (uint8_t *)text, (uint64_t)(uintptr_t)__asan_get_report_address(), (uint8_t *)__asan_get_report_description()); /* E-9 */
}
#endif
void vr_asan_install(void);
void vr_asan_install(void) {
#if defined(VR_ASAN_HOOKS)
    __asan_set_error_report_callback(vr_asan_report);
#endif
}

/* The start of a thread. */
void vr_thread_main(void *arg);
void vr_thread_main(void *arg) {
    vr_ctx ctx = {0};
    runtime_threadMain(&ctx, arg);
}

/* With the address sanitizer: no memory is nil, not the end of the program. */
#if defined(__SANITIZE_ADDRESS__)
#define VR_ASAN 1
#elif defined(__has_feature)
#if __has_feature(address_sanitizer)
#define VR_ASAN 1
#endif
#endif
#if defined(VR_ASAN)
const char *__asan_default_options(void);
const char *__asan_default_options(void) {
    return "allocator_may_return_null=1";
}
#endif

/* The same with the thread sanitizer. */
#if defined(__SANITIZE_THREAD__)
#define VR_TSAN 1
#elif defined(__has_feature)
#if __has_feature(thread_sanitizer)
#define VR_TSAN 1
#endif
#endif
#if defined(VR_TSAN)
const char *__tsan_default_options(void);
const char *__tsan_default_options(void) {
    return "allocator_may_return_null=1";
}
#endif

/* The start of the program. */
int main(int argc, char **argv) {
    vr_ctx ctx = {0};
    runtime_rt0(&ctx, (int32_t)argc, (void *)argv);
    return 0;
}
