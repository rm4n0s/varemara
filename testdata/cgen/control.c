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

struct vr_array_1 { /* [3]int64 */
    int64_t a[3];
};
_Static_assert(sizeof(vr_array_1) == 24 && _Alignof(vr_array_1) == 8, "the layout of vr_array_1");

struct vr_array_2 { /* [3][3]int64 */
    vr_array_1 a[3];
};
_Static_assert(sizeof(vr_array_2) == 72 && _Alignof(vr_array_2) == 8, "the layout of vr_array_2");

/* The runtime ends the program for a mistake that a check found. */
_Noreturn void vr_panic(vr_ctx *ctx, int32_t kind, int64_t a, int64_t b, int64_t c);

/* Functions. */
int64_t main_abs(vr_ctx *ctx, int64_t x);
int64_t main_sum(vr_ctx *ctx, int64_t n);
int64_t main_forever(vr_ctx *ctx);
int64_t main_while(vr_ctx *ctx, int64_t n);
int64_t main_labels(vr_ctx *ctx, vr_array_2 grid);
int64_t main_kind(vr_ctx *ctx, int64_t x);
int64_t main_grade(vr_ctx *ctx, int64_t score);
int64_t main_withInit(vr_ctx *ctx, int64_t a, int64_t b);
int64_t main_scopes(vr_ctx *ctx);
int64_t main_labelsOf(vr_ctx *ctx, int64_t a, int64_t b, int64_t c, int64_t d, int64_t e, int64_t f, int64_t g, int64_t h, int64_t i);
int64_t main_mixed(vr_ctx *ctx, int64_t limit);
int64_t main_collatz(vr_ctx *ctx, int64_t n);

#line 4 "../../testdata/cgen/control.vare"
int64_t main_abs(vr_ctx *ctx, int64_t x) {
    (void)ctx;
#line 5
    if (x < 0) {
#line 6
        return -x;
    } else {
#line 7
        if (x == 0) {
#line 8
            return 0;
        }
    }
#line 10
    return x;
}

#line 13 "../../testdata/cgen/control.vare"
int64_t main_sum(vr_ctx *ctx, int64_t n) {
    int64_t total = 0;
    int64_t i = 0;
    (void)ctx;
#line 14
    total = 0;
#line 15
    i = 0;
#line 15
    for (;;) {
#line 15
        if (!(i < n)) {
#line 15
            goto L1;
        }
        {
#line 16
            if (vr_rem_s64(i, 2) == 0) {
#line 17
                goto L2;
            }
#line 19
            if (total > 1000) {
#line 20
                goto L1;
            }
#line 22
            total = total + i;
        }
#line 22
    L2:;
#line 15
        i = i + 1;
    }
#line 15
L1:;
#line 24
    return total;
}

#line 27 "../../testdata/cgen/control.vare"
int64_t main_forever(vr_ctx *ctx) {
    int64_t n = 0;
#line 28
    n = 0;
#line 29
    for (;;) {
#line 30
        n = n + 1;
#line 31
        if (n > 10) {
#line 32
            return n;
        }
    }
#line 35
    vr_panic(ctx, 5, 0, 0, 0); /* Unreachable */
}

#line 37 "../../testdata/cgen/control.vare"
int64_t main_while(vr_ctx *ctx, int64_t n) {
    (void)ctx;
#line 38
    for (;;) {
#line 38
        if (!(n > 1)) {
#line 38
            goto L1;
        }
#line 39
        n = vr_div_s64(n, 2);
    }
#line 39
L1:;
#line 41
    return n;
}

#line 44 "../../testdata/cgen/control.vare"
int64_t main_labels(vr_ctx *ctx, vr_array_2 grid) {
    int64_t found = 0;
    int64_t i = 0;
    int64_t j = 0;
#line 45
    found = 0;
#line 47
    i = 0;
#line 47
    for (;;) {
#line 47
        if (!(i < 3)) {
#line 47
            goto L1;
        }
        {
#line 48
            j = 0;
#line 48
            for (;;) {
#line 48
                if (!(j < 3)) {
#line 48
                    goto L2;
                }
#line 49
                if ((uint64_t)i >= UINT64_C(3)) {
#line 49
                    vr_panic(ctx, 2, i, 3, 0); /* IndexOutOfRange */
                }
#line 49
                if ((uint64_t)j >= UINT64_C(3)) {
#line 49
                    vr_panic(ctx, 2, j, 3, 0); /* IndexOutOfRange */
                }
#line 49
                if (grid.a[i].a[j] < 0) {
#line 50
                    goto L3;
                }
#line 52
                if ((uint64_t)i >= UINT64_C(3)) {
#line 52
                    vr_panic(ctx, 2, i, 3, 0); /* IndexOutOfRange */
                }
#line 52
                if ((uint64_t)j >= UINT64_C(3)) {
#line 52
                    vr_panic(ctx, 2, j, 3, 0); /* IndexOutOfRange */
                }
#line 52
                if (grid.a[i].a[j] == 0) {
#line 53
                    goto L1;
                }
#line 55
                found = found + 1;
#line 48
                j = j + 1;
            }
#line 48
        L2:;
        }
#line 48
    L3:;
#line 47
        i = i + 1;
    }
#line 47
L1:;
#line 58
    return found;
}

#line 61 "../../testdata/cgen/control.vare"
int64_t main_kind(vr_ctx *ctx, int64_t x) {
    int64_t t = 0;
    int64_t sel = 0;
#line 62
    t = x;
#line 62
    sel = 3;
    {
#line 63
        if (t == 1) {
#line 63
            sel = 0;
#line 63
            goto L1;
        }
#line 63
        if (t == 2) {
#line 63
            sel = 0;
#line 63
            goto L1;
        }
#line 65
        if (t == 3) {
#line 65
            sel = 1;
#line 65
            goto L1;
        }
#line 68
        if (t == 4) {
#line 68
            sel = 2;
#line 68
            goto L1;
        }
    }
#line 68
L1:;
#line 62
    {
#line 63
        if (sel == 0) {
#line 64
            return 10;
        }
#line 65
        if (sel == 1) {
#line 66
            x = x + 1;
#line 66
            sel = 2;
        }
#line 68
        if (sel == 2) {
#line 69
            return x;
        }
#line 70
        if (sel == 3) {
#line 71
            return 0;
        }
    }
#line 73
    vr_panic(ctx, 5, 0, 0, 0); /* Unreachable */
}

#line 75 "../../testdata/cgen/control.vare"
int64_t main_grade(vr_ctx *ctx, int64_t score) {
    int64_t result = 0;
    int64_t sel = 0;
    (void)ctx;
#line 76
    result = 0;
#line 77
    sel = -1;
    {
#line 78
        if (score >= 90) {
#line 78
            sel = 0;
#line 78
            goto L1;
        }
#line 80
        if (score >= 50) {
#line 80
            sel = 1;
#line 80
            goto L1;
        }
    }
#line 80
L1:;
#line 77
    {
#line 78
        if (sel == 0) {
#line 79
            result = 1;
#line 78
            goto L2;
        }
#line 80
        if (sel == 1) {
#line 81
            if (score == 77) {
#line 82
                goto L2;
            }
#line 84
            result = 2;
        }
    }
#line 84
L2:;
#line 86
    return result;
}

#line 89 "../../testdata/cgen/control.vare"
int64_t main_withInit(vr_ctx *ctx, int64_t a, int64_t b) {
    int64_t c = 0;
    int64_t d = 0;
    int64_t t = 0;
    int64_t sel = 0;
    (void)ctx;
#line 90
    c = a + b;
#line 90
    if (c > 0) {
#line 91
        return c;
    }
#line 93
    d = a - b;
#line 93
    t = d;
#line 93
    sel = -1;
    {
#line 94
        if (t == 0) {
#line 94
            sel = 0;
#line 94
            goto L1;
        }
    }
#line 94
L1:;
#line 93
    {
#line 94
        if (sel == 0) {
#line 95
            return 1;
        }
    }
#line 97
    return 0;
}

#line 100 "../../testdata/cgen/control.vare"
int64_t main_scopes(vr_ctx *ctx) {
    int64_t x = 0;
    int64_t x_1 = 0;
    int64_t x_2 = 0;
    (void)ctx;
#line 101
    x = 1;
#line 103
    x_1 = 2;
#line 104
    x_1 = x_1 + 1;
#line 106
    x_2 = 0;
#line 107
    x_2 = x_2 - 1;
#line 110
    return x;
}

#line 113 "../../testdata/cgen/control.vare"
int64_t main_labelsOf(vr_ctx *ctx, int64_t a, int64_t b, int64_t c, int64_t d, int64_t e, int64_t f, int64_t g, int64_t h, int64_t i) {
    vr_array_2 lit = {0};
    int64_t t = 0;
#line 114
    lit = (vr_array_2){0};
#line 114
    lit.a[0].a[0] = a;
#line 114
    lit.a[0].a[1] = b;
#line 114
    lit.a[0].a[2] = c;
#line 114
    lit.a[1].a[0] = d;
#line 114
    lit.a[1].a[1] = e;
#line 114
    lit.a[1].a[2] = f;
#line 114
    lit.a[2].a[0] = g;
#line 114
    lit.a[2].a[1] = h;
#line 114
    lit.a[2].a[2] = i;
#line 114
    t = main_labels(ctx, lit);
#line 114
    return t;
}

#line 119 "../../testdata/cgen/control.vare"
int64_t main_mixed(vr_ctx *ctx, int64_t limit) {
    int64_t total = 0;
    int64_t i = 0;
    int64_t j = 0;
    int64_t sel = 0;
    (void)ctx;
#line 120
    total = 0;
#line 122
    i = 0;
#line 122
    for (;;) {
#line 122
        if (!(i < limit)) {
#line 122
            goto L1;
        }
        {
#line 123
            j = 0;
#line 123
            for (;;) {
#line 124
                sel = 3;
                {
#line 125
                    if (j > i) {
#line 125
                        sel = 0;
#line 125
                        goto L3;
                    }
#line 127
                    if ((i + j) > 12) {
#line 127
                        sel = 1;
#line 127
                        goto L3;
                    }
#line 129
                    if (vr_rem_s64(j, 2) == 1) {
#line 129
                        sel = 2;
#line 129
                        goto L3;
                    }
                }
#line 129
            L3:;
#line 124
                {
#line 125
                    if (sel == 0) {
#line 126
                        goto L5;
                    }
#line 127
                    if (sel == 1) {
#line 128
                        goto L1;
                    }
#line 129
                    if (sel == 2) {
#line 130
                        goto L4;
                    }
#line 131
                    if (sel == 3) {
#line 132
                        total = total + (i * j);
                    }
                }
#line 132
            L4:;
#line 134
                total = total + 1;
#line 123
                j = j + 1;
            }
        }
#line 123
    L5:;
#line 122
        i = i + 1;
    }
#line 122
L1:;
#line 137
    return total;
}

#line 140 "../../testdata/cgen/control.vare"
int64_t main_collatz(vr_ctx *ctx, int64_t n) {
    int64_t steps = 0;
    (void)ctx;
#line 141
    steps = 0;
#line 142
    for (;;) {
#line 142
        if (!(n != 1)) {
#line 142
            goto L1;
        }
#line 143
        if (vr_rem_s64(n, 2) == 0) {
#line 144
            n = vr_div_s64(n, 2);
        } else {
#line 146
            n = (3 * n) + 1;
        }
#line 148
        steps = steps + 1;
    }
#line 148
L1:;
#line 150
    return steps;
}
