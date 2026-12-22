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
typedef struct main_named_func1_env main_named_func1_env;
typedef struct vr_array_1 vr_array_1;
typedef struct vr_array_2 vr_array_2;
typedef void (*vr_fn_1)(vr_ctx *, void *);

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

struct main_named_func1_env {
    void *vars;
    int64_t *p0;
};
_Static_assert(sizeof(main_named_func1_env) == 16 && _Alignof(main_named_func1_env) == 8 && offsetof(main_named_func1_env, vars) == 0 && offsetof(main_named_func1_env, p0) == 8, "the layout of main_named_func1_env");

struct vr_array_1 { /* [4]uint64 */
    uint64_t a[4];
};
_Static_assert(sizeof(vr_array_1) == 32 && _Alignof(vr_array_1) == 8, "the layout of vr_array_1");

struct vr_array_2 { /* [3]int64 */
    int64_t a[3];
};
_Static_assert(sizeof(vr_array_2) == 24 && _Alignof(vr_array_2) == 8, "the layout of vr_array_2");

/* The runtime ends the program for a mistake that a check found. */
_Noreturn void vr_panic(vr_ctx *ctx, int32_t kind, int64_t a, int64_t b, int64_t c);

/* Functions. */
void main_note(vr_ctx *ctx, int64_t n);
int64_t main_deep(vr_ctx *ctx, int64_t n, int64_t stop);
int64_t main_deferred(vr_ctx *ctx, int64_t n);
int64_t main_named(vr_ctx *ctx, int64_t n);
void main_early(vr_ctx *ctx, int64_t n);
int64_t main_halves(vr_ctx *ctx, double x);
int64_t main_small(vr_ctx *ctx, double x);
int64_t main_first(vr_ctx *ctx, vr_slice xs, int64_t want);
int64_t main_never(vr_ctx *ctx, int64_t n);
int64_t main_three(vr_ctx *ctx);
void main_named_func1(vr_ctx *ctx, void *env);

/* Constant bytes and variables. */
int64_t main_trace = 0;
const vr_array_1 main_named_func1_vars = {{UINT64_C(1), UINT64_C(8), UINT64_C(8), UINT64_C(0)}};

#line 7 "../../testdata/cgen/flow.vare"
void main_note(vr_ctx *ctx, int64_t n) {
    (void)ctx;
#line 7
    main_trace = (main_trace * 10) + n;
#line 7
    return;
}

#line 10 "../../testdata/cgen/flow.vare"
int64_t main_deep(vr_ctx *ctx, int64_t n, int64_t stop) {
    int64_t total = 0;
    int64_t i = 0;
    int64_t j = 0;
    int64_t k = 0;
    int64_t x = 0;
    int64_t sel = 0;
    (void)ctx;
#line 11
    total = 0;
#line 13
    i = 0;
#line 13
    for (;;) {
#line 13
        if (!(i < n)) {
#line 13
            goto L1;
        }
#line 15
        j = 0;
#line 15
        for (;;) {
#line 15
            if (!(j < n)) {
#line 15
                goto L2;
            }
            {
#line 16
                k = 0;
#line 16
                for (;;) {
#line 16
                    if (!(k < n)) {
#line 16
                        goto L3;
                    }
                    {
#line 17
                        x = ((i * 100) + (j * 10)) + k;
#line 18
                        sel = -1;
                        {
#line 19
                            if (x == stop) {
#line 19
                                sel = 0;
#line 19
                                goto L4;
                            }
#line 21
                            if (k == 3) {
#line 21
                                sel = 1;
#line 21
                                goto L4;
                            }
#line 23
                            if (vr_rem_s64(x, 7) == 6) {
#line 23
                                sel = 2;
#line 23
                                goto L4;
                            }
#line 25
                            if (vr_rem_s64(x, 11) == 10) {
#line 25
                                sel = 3;
#line 25
                                goto L4;
                            }
#line 27
                            if (vr_rem_s64(x, 50) == 45) {
#line 27
                                sel = 4;
#line 27
                                goto L4;
                            }
#line 29
                            if (x > 300) {
#line 29
                                sel = 5;
#line 29
                                goto L4;
                            }
                        }
#line 29
                    L4:;
#line 18
                        {
#line 19
                            if (sel == 0) {
#line 20
                                return -total;
                            }
#line 21
                            if (sel == 1) {
#line 22
                                goto L5;
                            }
#line 23
                            if (sel == 2) {
#line 24
                                goto L6;
                            }
#line 25
                            if (sel == 3) {
#line 26
                                goto L7;
                            }
#line 27
                            if (sel == 4) {
#line 28
                                goto L2;
                            }
#line 29
                            if (sel == 5) {
#line 30
                                goto L1;
                            }
                        }
#line 30
                    L5:;
#line 32
                        total = total + k;
                    }
#line 32
                L6:;
#line 16
                    k = k + 1;
                }
#line 16
            L3:;
#line 34
                total = total + 1000;
            }
#line 34
        L7:;
#line 15
            j = j + 1;
        }
#line 15
    L2:;
#line 36
        total = total + 100000;
#line 13
        i = i + 1;
    }
#line 13
L1:;
#line 38
    return total;
}

#line 43 "../../testdata/cgen/flow.vare"
int64_t main_deferred(vr_ctx *ctx, int64_t n) {
#line 45
    if (n < 0) {
#line 44
        main_note(ctx, 1);
#line 46
        return 7;
    }
#line 48
    if (n == 0) {
#line 44
        main_note(ctx, 1);
#line 49
        return 8;
    }
#line 51
    main_note(ctx, 2);
#line 44
    main_note(ctx, 1);
#line 52
    return 9;
}

#line 56 "../../testdata/cgen/flow.vare"
int64_t main_named(vr_ctx *ctx, int64_t n) {
    int64_t r = 0;
    main_named_func1_env env = {0};
    vr_func t = {0};
    void *t_1 = NULL;
    void *t_2 = NULL;
    int64_t t_3 = 0;
#line 56
    env.vars = (void *)(&main_named_func1_vars);
#line 56
    env.p0 = &r;
#line 57
    t.code = (void *)main_named_func1;
#line 57
    t.env = (void *)(&env);
#line 57
    t_1 = t.code;
#line 57
    t_2 = t.env;
#line 57
    if (t_1 == NULL) {
#line 57
        vr_panic(ctx, 7, 0, 0, 0); /* NilFunc */
    }
#line 58
    if (n > 0) {
#line 59
        t_3 = n;
#line 59
        r = t_3;
#line 57
        ((vr_fn_1)t_1)(ctx, t_2);
#line 59
        return r;
    }
#line 61
    r = 40;
#line 57
    ((vr_fn_1)t_1)(ctx, t_2);
#line 62
    return r;
}

#line 66 "../../testdata/cgen/flow.vare"
void main_early(vr_ctx *ctx, int64_t n) {
#line 68
    if (n > 0) {
#line 69
        main_note(ctx, 4);
#line 67
        main_note(ctx, 3);
#line 70
        return;
    }
#line 72
    main_note(ctx, 5);
#line 67
    main_note(ctx, 3);
#line 73
    return;
}

#line 76 "../../testdata/cgen/flow.vare"
int64_t main_halves(vr_ctx *ctx, double x) {
    int64_t n = 0;
    (void)ctx;
#line 77
    n = 0;
#line 78
    for (;;) {
#line 78
        if (!(x > 0x1p+00)) {
#line 78
            goto L1;
        }
#line 79
        x = x / 0x1p+01;
#line 80
        n = n + 1;
    }
#line 80
L1:;
#line 82
    return n;
}

#line 87 "../../testdata/cgen/flow.vare"
int64_t main_small(vr_ctx *ctx, double x) {
    int64_t n = 0;
    (void)ctx;
#line 88
    n = 0;
#line 89
    for (;;) {
#line 90
        if (x < 0x1p+00) {
#line 91
            goto L1;
        }
#line 93
        n = n + 1;
#line 94
        if (n > 9) {
#line 95
            return n;
        }
#line 97
        x = x / 0x1p+01;
    }
#line 97
L1:;
#line 99
    return -n;
}

#line 103 "../../testdata/cgen/flow.vare"
int64_t main_first(vr_ctx *ctx, vr_slice xs, int64_t want) {
    int64_t i = 0;
#line 104
    i = 0;
#line 105
    for (;;) {
#line 105
        if (!(i < xs.len)) {
#line 105
            goto L1;
        }
#line 106
        if ((uint64_t)i >= (uint64_t)xs.len) {
#line 106
            vr_panic(ctx, 2, i, xs.len, 0); /* IndexOutOfRange */
        }
#line 106
        if ((*((int64_t *)xs.data + i)) == want) {
#line 107
            goto L1;
        }
#line 105
        i = i + 1;
    }
#line 105
L1:;
#line 110
    return i;
}

#line 114 "../../testdata/cgen/flow.vare"
int64_t main_never(vr_ctx *ctx, int64_t n) {
#line 115
    for (;;) {
#line 116
        if (n > 50) {
#line 117
            return n;
        }
#line 119
        n = n * 3;
    }
#line 121
    vr_panic(ctx, 5, 0, 0, 0); /* Unreachable */
}

#line 123 "../../testdata/cgen/flow.vare"
int64_t main_three(vr_ctx *ctx) {
    vr_array_2 xs = {0};
    vr_array_2 lit = {0};
    vr_slice t = {0};
    int64_t t_1 = 0;
    vr_slice t_2 = {0};
    int64_t t_3 = 0;
#line 124
    lit = (vr_array_2){0};
#line 124
    lit.a[0] = 4;
#line 124
    lit.a[1] = 5;
#line 124
    lit.a[2] = 6;
#line 124
    xs = lit;
#line 125
    t.data = (void *)(&xs);
#line 125
    t.len = 3;
#line 125
    t.cap = 3;
#line 125
    t_1 = main_first(ctx, t, 5);
#line 125
    t_2.data = (void *)(&xs);
#line 125
    t_2.len = 3;
#line 125
    t_2.cap = 3;
#line 125
    t_3 = main_first(ctx, t_2, 9);
#line 125
    return (t_1 * 100) + t_3;
}

#line 57 "../../testdata/cgen/flow.vare"
void main_named_func1(vr_ctx *ctx, void *env) {
    int64_t *r = NULL;
    (void)ctx;
#line 57
    r = (*(main_named_func1_env *)env).p0;
#line 57
    *r = (*r) + 5;
#line 57
    return;
}
