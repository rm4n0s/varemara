/*
 * Written by the Varemara compiler. Do not edit.
 *
 * The prelude: what every program needs from C, and the operations that C
 * leaves undefined, with the meaning that the Varemara specification
 * gives them (section 7.1).
 */
#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>

/*
 * This file is built with -Wall -Wextra -Werror. A few of those warnings
 * are about what a person means, and a Varemara program may mean it: a
 * comparison that is always true ("u >= 0", "x == x") or always false (a
 * float32 with a number that only a float64 holds, the address of a
 * variable that is nil), a variable that is assigned to itself, the
 * address of a variable that lives shorter than the pointer, a function
 * that calls itself on every path. Others are what the optimizer thinks
 * of one path of the program: a write through a pointer that is nil
 * there, an index past the end of an array. The program is right or wrong
 * by the rules of Varemara (section 7.1), and a program that those rules
 * allow is built, so these are off.
 */
#if defined(__clang__)
#pragma clang diagnostic ignored "-Wunknown-warning-option"
#pragma clang diagnostic ignored "-Wtautological-compare"
#pragma clang diagnostic ignored "-Wliteral-range"
#pragma clang diagnostic ignored "-Wself-assign"
#pragma clang diagnostic ignored "-Wreturn-stack-address"
#pragma clang diagnostic ignored "-Winfinite-recursion"
#elif defined(__GNUC__)
#pragma GCC diagnostic ignored "-Wpragmas"
#pragma GCC diagnostic ignored "-Wtype-limits"
#pragma GCC diagnostic ignored "-Wtautological-compare"
#pragma GCC diagnostic ignored "-Waddress"
#pragma GCC diagnostic ignored "-Wreturn-local-addr"
#pragma GCC diagnostic ignored "-Wdangling-pointer"
#pragma GCC diagnostic ignored "-Winfinite-recursion"
#pragma GCC diagnostic ignored "-Wstringop-overflow"
#pragma GCC diagnostic ignored "-Wstringop-overread"
#pragma GCC diagnostic ignored "-Warray-bounds"
#pragma GCC diagnostic ignored "-Wnonnull"
#endif

/* A helper that a program does not use is no mistake. */
#define VR_HELPER __attribute__((unused)) static inline

/*
 * Shifts by any count: 0 when the count is the width or more, and -1 for
 * a negative number shifted right. A left shift is done without a sign,
 * so that it never overflows. Division and remainder of signed numbers:
 * the smallest value by -1 is itself, with the remainder 0. The divisor
 * is never 0: the statements before the division checked it.
 */
#define VR_INT_HELPERS(N, U, S)                                                \
    VR_HELPER U vr_shl_u##N(U x, uint64_t n) {                             \
        return n >= N ? (U)0 : (U)(x << n);                                    \
    }                                                                          \
    VR_HELPER S vr_shl_s##N(S x, uint64_t n) {                             \
        return n >= N ? (S)0 : (S)(U)((U)x << n);                              \
    }                                                                          \
    VR_HELPER U vr_shr_u##N(U x, uint64_t n) {                             \
        return n >= N ? (U)0 : (U)(x >> n);                                    \
    }                                                                          \
    VR_HELPER S vr_shr_s##N(S x, uint64_t n) {                             \
        return n >= N ? (S)(x < 0 ? -1 : 0) : (S)(x >> n);                     \
    }                                                                          \
    VR_HELPER S vr_div_s##N(S x, S y) {                                    \
        return y == -1 ? (S)(U)(0 - (U)x) : (S)(x / y);                        \
    }                                                                          \
    VR_HELPER S vr_rem_s##N(S x, S y) {                                    \
        return y == -1 ? (S)0 : (S)(x % y);                                    \
    }

VR_INT_HELPERS(8, uint8_t, int8_t)
VR_INT_HELPERS(16, uint16_t, int16_t)
VR_INT_HELPERS(32, uint32_t, int32_t)
VR_INT_HELPERS(64, uint64_t, int64_t)

/* Every bit turned, of a number that was a smaller one without a sign. */
VR_HELPER int32_t vr_turned_s32(int32_t x) { return ~x; }
VR_HELPER int64_t vr_turned_s64(int64_t x) { return ~x; }

/*
 * A float as an integer: the fraction is cut; a value that does not fit
 * gives the nearest value of the integer type, and NaN gives 0. The
 * limits are compared as doubles: the largest int64 and uint64 are
 * rounded up to 2^63 and 2^64 there, which is why the test is ">=".
 */
#define VR_FLOAT_TO_INT(NAME, T, LO, HI)                                       \
    VR_HELPER T NAME(double x) {                                           \
        T r = (T)0;                                                            \
        if (x <= (double)(LO)) {                                               \
            r = (T)(LO);                                                       \
        } else if (x >= (double)(HI)) {                                        \
            r = (T)(HI);                                                       \
        } else if (x == x) {                                                   \
            r = (T)x;                                                          \
        }                                                                      \
        return r;                                                              \
    }

VR_FLOAT_TO_INT(vr_float_to_s8, int8_t, INT8_MIN, INT8_MAX)
VR_FLOAT_TO_INT(vr_float_to_s16, int16_t, INT16_MIN, INT16_MAX)
VR_FLOAT_TO_INT(vr_float_to_s32, int32_t, INT32_MIN, INT32_MAX)
VR_FLOAT_TO_INT(vr_float_to_s64, int64_t, INT64_MIN, INT64_MAX)
VR_FLOAT_TO_INT(vr_float_to_u8, uint8_t, 0, UINT8_MAX)
VR_FLOAT_TO_INT(vr_float_to_u16, uint16_t, 0, UINT16_MAX)
VR_FLOAT_TO_INT(vr_float_to_u32, uint32_t, 0, UINT32_MAX)
VR_FLOAT_TO_INT(vr_float_to_u64, uint64_t, 0, UINT64_MAX)

/* Types. */
typedef struct vr_string vr_string;
typedef struct vr_slice vr_slice;
typedef struct vr_iface vr_iface;
typedef struct vr_dynamic vr_dynamic;
typedef struct vr_func vr_func;
typedef struct vr_frame vr_frame;
typedef struct vr_ctx vr_ctx;
typedef struct main_pair main_pair;
typedef struct vr_array_1 vr_array_1;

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

struct main_pair {
    int8_t a;
    int64_t b;
    int16_t c;
};
_Static_assert(sizeof(main_pair) == 24 && _Alignof(main_pair) == 8 && offsetof(main_pair, a) == 0 && offsetof(main_pair, b) == 8 && offsetof(main_pair, c) == 16, "the layout of main_pair");

struct vr_array_1 { /* [8]uint8 */
    uint8_t a[8];
};
_Static_assert(sizeof(vr_array_1) == 8 && _Alignof(vr_array_1) == 1, "the layout of vr_array_1");

/* The runtime ends the program for a mistake that a check found. */
_Noreturn void vr_panic(vr_ctx *ctx, int32_t kind, int64_t a, int64_t b, int64_t c);

/* Functions. */
int32_t main_cabs(int32_t x) __asm__("abs");
uint64_t main_strlen(uint8_t *s) __asm__("strlen");
void *main_memset(void *p, int32_t c, uint64_t n) __asm__("memset");
double main_copysign(double x, double y) __asm__("copysign");
int32_t main_absolute(vr_ctx *ctx, int32_t x);
uint64_t main_length(vr_ctx *ctx, uint8_t *s);
bool main_fill(vr_ctx *ctx, vr_array_1 *buf, uint8_t c, uint64_t n);
double main_sign(vr_ctx *ctx, double x, double y);
int64_t main_second(vr_ctx *ctx, main_pair *p);
main_pair *main_owner(vr_ctx *ctx, int16_t *c);
uint64_t main_distance(vr_ctx *ctx, int64_t *a, int64_t *b);
void *main_fromNumber(vr_ctx *ctx, uint64_t n);
void *main_step(vr_ctx *ctx, void *p, uint8_t n);
uint64_t main_sizes(vr_ctx *ctx);

#line 26 "../../testdata/cgen/extern.vare"
int32_t main_absolute(vr_ctx *ctx, int32_t x) {
    int32_t t = 0;
    (void)ctx;
#line 26
    t = main_cabs(x);
#line 26
    return t;
}

#line 28 "../../testdata/cgen/extern.vare"
uint64_t main_length(vr_ctx *ctx, uint8_t *s) {
    uint64_t t = 0;
    (void)ctx;
#line 28
    t = main_strlen(s);
#line 28
    return t;
}

#line 30 "../../testdata/cgen/extern.vare"
bool main_fill(vr_ctx *ctx, vr_array_1 *buf, uint8_t c, uint64_t n) {
    void *t = NULL;
    (void)ctx;
#line 31
    t = main_memset((void *)buf, (int32_t)c, n);
#line 31
    return t == (void *)buf;
}

#line 34 "../../testdata/cgen/extern.vare"
double main_sign(vr_ctx *ctx, double x, double y) {
    double t = 0;
    (void)ctx;
#line 34
    t = main_copysign(x, y);
#line 34
    return t;
}

#line 37 "../../testdata/cgen/extern.vare"
int64_t main_second(vr_ctx *ctx, main_pair *p) {
    (void)ctx;
#line 38
    return *(int64_t *)(void *)((uint8_t *)(void *)p + 8);
}

#line 42 "../../testdata/cgen/extern.vare"
main_pair *main_owner(vr_ctx *ctx, int16_t *c) {
    main_pair p = {0};
    (void)ctx;
    (void)p;
#line 43
    p = (main_pair){0};
#line 44
    return (main_pair *)(void *)((uint8_t *)(void *)c + (-16));
}

#line 47 "../../testdata/cgen/extern.vare"
uint64_t main_distance(vr_ctx *ctx, int64_t *a, int64_t *b) {
    (void)ctx;
#line 48
    return (uint64_t)(void *)b - (uint64_t)(void *)a;
}

#line 51 "../../testdata/cgen/extern.vare"
void *main_fromNumber(vr_ctx *ctx, uint64_t n) {
    (void)ctx;
#line 51
    return (void *)n;
}

#line 53 "../../testdata/cgen/extern.vare"
void *main_step(vr_ctx *ctx, void *p, uint8_t n) {
    (void)ctx;
#line 53
    return (void *)((uint8_t *)p + (int64_t)n);
}

#line 55 "../../testdata/cgen/extern.vare"
uint64_t main_sizes(vr_ctx *ctx) {
    main_pair p = {0};
    (void)ctx;
    (void)p;
#line 56
    p = (main_pair){0};
#line 57
    return UINT64_C(2488);
}
