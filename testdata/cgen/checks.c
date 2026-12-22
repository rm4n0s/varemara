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
typedef struct vr_array_1 vr_array_1;
typedef struct vr_array_2 vr_array_2;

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

struct vr_array_1 { /* [4]int64 */
    int64_t a[4];
};
_Static_assert(sizeof(vr_array_1) == 32 && _Alignof(vr_array_1) == 8, "the layout of vr_array_1");

struct vr_array_2 { /* [8]int64 */
    int64_t a[8];
};
_Static_assert(sizeof(vr_array_2) == 64 && _Alignof(vr_array_2) == 8, "the layout of vr_array_2");

/* The runtime ends the program for a mistake that a check found. */
_Noreturn void vr_panic(vr_ctx *ctx, int32_t kind, int64_t a, int64_t b, int64_t c);

/* Functions. */
int64_t main_divide(vr_ctx *ctx, int64_t a, int64_t b);
int8_t main_remainder(vr_ctx *ctx, int8_t a, int8_t b);
int64_t main_index(vr_ctx *ctx, int64_t i);
int64_t main_unsignedIndex(vr_ctx *ctx, uint64_t i);
int64_t main_indexSlice(vr_ctx *ctx, int64_t n, int64_t i);
int64_t main_slice(vr_ctx *ctx, int64_t lo, int64_t hi);
int64_t main_slice3(vr_ctx *ctx, int64_t hi, int64_t max);
int64_t main_reslice(vr_ctx *ctx, int64_t n, int64_t hi);
int64_t main_shift(vr_ctx *ctx, int64_t a, int64_t n);
int64_t main_mark(vr_ctx *ctx, int64_t n);
int64_t main_before(vr_ctx *ctx, int64_t i);
int64_t main_after(vr_ctx *ctx, int64_t zero);
int64_t main_traced(vr_ctx *ctx);

/* Constant bytes and variables. */
int64_t main_trace = 0;

#line 6 "../../testdata/cgen/checks.vare"
int64_t main_divide(vr_ctx *ctx, int64_t a, int64_t b) {
    int64_t t = 0;
#line 6
    if (b == 0) {
#line 6
        vr_panic(ctx, 1, 0, 0, 0); /* DivideByZero */
    }
#line 6
    t = vr_div_s64(a, b);
#line 6
    return t;
}

#line 8 "../../testdata/cgen/checks.vare"
int8_t main_remainder(vr_ctx *ctx, int8_t a, int8_t b) {
    int8_t t = 0;
#line 8
    if (b == (int8_t)0) {
#line 8
        vr_panic(ctx, 1, 0, 0, 0); /* DivideByZero */
    }
#line 8
    t = vr_rem_s8(a, b);
#line 8
    return t;
}

#line 10 "../../testdata/cgen/checks.vare"
int64_t main_index(vr_ctx *ctx, int64_t i) {
    vr_array_1 arr = {0};
    vr_array_1 lit = {0};
#line 11
    lit = (vr_array_1){0};
#line 11
    lit.a[0] = 1;
#line 11
    lit.a[1] = 2;
#line 11
    lit.a[2] = 3;
#line 11
    lit.a[3] = 4;
#line 11
    arr = lit;
#line 12
    if ((uint64_t)i >= UINT64_C(4)) {
#line 12
        vr_panic(ctx, 2, i, 4, 0); /* IndexOutOfRange */
    }
#line 12
    return arr.a[i];
}

#line 15 "../../testdata/cgen/checks.vare"
int64_t main_unsignedIndex(vr_ctx *ctx, uint64_t i) {
    vr_array_1 arr = {0};
    vr_array_1 lit = {0};
    int64_t t = 0;
#line 16
    lit = (vr_array_1){0};
#line 16
    lit.a[0] = 1;
#line 16
    lit.a[1] = 2;
#line 16
    lit.a[2] = 3;
#line 16
    lit.a[3] = 4;
#line 16
    arr = lit;
#line 17
    t = (int64_t)i;
#line 17
    if ((uint64_t)t >= UINT64_C(4)) {
#line 17
        vr_panic(ctx, 9, t, 4, 0); /* UintOutOfRange */
    }
#line 17
    return arr.a[t];
}

#line 20 "../../testdata/cgen/checks.vare"
int64_t main_indexSlice(vr_ctx *ctx, int64_t n, int64_t i) {
    vr_array_1 arr = {0};
    vr_array_1 lit = {0};
    vr_slice s = {0};
    vr_slice t = {0};
#line 21
    lit = (vr_array_1){0};
#line 21
    lit.a[0] = 1;
#line 21
    lit.a[1] = 2;
#line 21
    lit.a[2] = 3;
#line 21
    lit.a[3] = 4;
#line 21
    arr = lit;
#line 22
    if ((uint64_t)n > UINT64_C(4)) {
#line 22
        vr_panic(ctx, 3, 0, n, 4); /* SliceOutOfRange */
    }
#line 22
    t.data = (void *)(&arr);
#line 22
    t.len = n;
#line 22
    t.cap = 4;
#line 22
    s = t;
#line 23
    if ((uint64_t)i >= (uint64_t)s.len) {
#line 23
        vr_panic(ctx, 2, i, s.len, 0); /* IndexOutOfRange */
    }
#line 23
    return *((int64_t *)s.data + i);
}

#line 26 "../../testdata/cgen/checks.vare"
int64_t main_slice(vr_ctx *ctx, int64_t lo, int64_t hi) {
    vr_array_1 arr = {0};
    vr_array_1 lit = {0};
    vr_slice s = {0};
    vr_slice t = {0};
#line 27
    lit = (vr_array_1){0};
#line 27
    lit.a[0] = 1;
#line 27
    lit.a[1] = 2;
#line 27
    lit.a[2] = 3;
#line 27
    lit.a[3] = 4;
#line 27
    arr = lit;
#line 28
    if (((uint64_t)hi > UINT64_C(4)) | ((uint64_t)lo > (uint64_t)hi)) {
#line 28
        vr_panic(ctx, 3, lo, hi, 4); /* SliceOutOfRange */
    }
#line 28
    t.data = (void *)((int64_t *)(void *)(&arr) + lo);
#line 28
    t.len = hi - lo;
#line 28
    t.cap = 4 - lo;
#line 28
    s = t;
#line 29
    return s.len;
}

#line 32 "../../testdata/cgen/checks.vare"
int64_t main_slice3(vr_ctx *ctx, int64_t hi, int64_t max) {
    vr_array_1 arr = {0};
    vr_slice s = {0};
    vr_slice t = {0};
#line 33
    arr = (vr_array_1){0};
#line 34
    if (((uint64_t)max > UINT64_C(4)) | ((uint64_t)hi > (uint64_t)max)) {
#line 34
        vr_panic(ctx, 10, hi, max, 4); /* MaxOutOfRange */
    }
#line 34
    t.data = (void *)(&arr);
#line 34
    t.len = hi;
#line 34
    t.cap = max;
#line 34
    s = t;
#line 35
    return s.cap;
}

#line 39 "../../testdata/cgen/checks.vare"
int64_t main_reslice(vr_ctx *ctx, int64_t n, int64_t hi) {
    vr_array_2 arr = {0};
    vr_slice s = {0};
    vr_slice t = {0};
    vr_slice t_1 = {0};
    vr_slice t_2 = {0};
#line 40
    arr = (vr_array_2){0};
#line 41
    if ((uint64_t)n > UINT64_C(8)) {
#line 41
        vr_panic(ctx, 3, 0, n, 8); /* SliceOutOfRange */
    }
#line 41
    t.data = (void *)(&arr);
#line 41
    t.len = n;
#line 41
    t.cap = 8;
#line 41
    s = t;
#line 42
    if ((uint64_t)hi > (uint64_t)s.cap) {
#line 42
        vr_panic(ctx, 3, 0, hi, s.cap); /* SliceOutOfRange */
    }
#line 42
    t_2.data = s.data;
#line 42
    t_2.len = hi;
#line 42
    t_2.cap = s.cap;
#line 42
    t_1 = t_2;
#line 43
    return t_1.len;
}

#line 46 "../../testdata/cgen/checks.vare"
int64_t main_shift(vr_ctx *ctx, int64_t a, int64_t n) {
#line 46
    if (n < 0) {
#line 46
        vr_panic(ctx, 4, n, 0, 0); /* NegativeShift */
    }
#line 46
    return vr_shl_s64(a, (uint64_t)n);
}

#line 50 "../../testdata/cgen/checks.vare"
int64_t main_mark(vr_ctx *ctx, int64_t n) {
    (void)ctx;
#line 51
    main_trace = (main_trace * 10) + n;
#line 52
    return n;
}

#line 57 "../../testdata/cgen/checks.vare"
int64_t main_before(vr_ctx *ctx, int64_t i) {
    vr_array_1 arr = {0};
    int64_t t = 0;
    int64_t t_1 = 0;
#line 58
    arr = (vr_array_1){0};
#line 59
    main_trace = 0;
#line 60
    if ((uint64_t)i >= UINT64_C(4)) {
#line 60
        vr_panic(ctx, 2, i, 4, 0); /* IndexOutOfRange */
    }
#line 60
    t = i;
#line 60
    t_1 = main_mark(ctx, 1);
#line 60
    arr.a[t] = t_1;
#line 61
    return arr.a[0];
}

#line 64 "../../testdata/cgen/checks.vare"
int64_t main_after(vr_ctx *ctx, int64_t zero) {
    int64_t t = 0;
    int64_t t_1 = 0;
    int64_t t_2 = 0;
    int64_t t_3 = 0;
    int64_t t_4 = 0;
#line 65
    main_trace = 0;
#line 66
    t = main_mark(ctx, 1);
#line 66
    t_1 = zero;
#line 66
    t_2 = main_mark(ctx, 2);
#line 66
    t_3 = t_1 * t_2;
#line 66
    if (t_3 == 0) {
#line 66
        vr_panic(ctx, 1, 0, 0, 0); /* DivideByZero */
    }
#line 66
    t_4 = vr_div_s64(t, t_3);
#line 66
    return t_4;
}

#line 69 "../../testdata/cgen/checks.vare"
int64_t main_traced(vr_ctx *ctx) {
    (void)ctx;
#line 69
    return main_trace;
}
