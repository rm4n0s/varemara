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
typedef struct main_Nothing main_Nothing;
typedef struct main_Words main_Words;
typedef struct vr_array_1 vr_array_1;
typedef struct main_Holder main_Holder;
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

struct main_Nothing {
};
_Static_assert(sizeof(main_Nothing) == 0 && _Alignof(main_Nothing) == 1, "the layout of main_Nothing");

struct main_Words {
    int64_t int_;
    int64_t char_;
    int64_t goto_;
    int64_t NULL_;
    int64_t bool_;
    main_Words *register_;
};
_Static_assert(sizeof(main_Words) == 48 && _Alignof(main_Words) == 8 && offsetof(main_Words, int_) == 0 && offsetof(main_Words, char_) == 8 && offsetof(main_Words, goto_) == 16 && offsetof(main_Words, NULL_) == 24 && offsetof(main_Words, bool_) == 32 && offsetof(main_Words, register_) == 40, "the layout of main_Words");

struct vr_array_1 { /* [0]int64 */
    int64_t a[0];
};
_Static_assert(sizeof(vr_array_1) == 0 && _Alignof(vr_array_1) == 8, "the layout of vr_array_1");

struct main_Holder {
    int8_t before;
    main_Nothing none;
    vr_array_1 zero;
    int8_t after;
};
_Static_assert(sizeof(main_Holder) == 16 && _Alignof(main_Holder) == 8 && offsetof(main_Holder, before) == 0 && offsetof(main_Holder, none) == 1 && offsetof(main_Holder, zero) == 8 && offsetof(main_Holder, after) == 8, "the layout of main_Holder");

struct vr_array_2 { /* [4]int64 */
    int64_t a[4];
};
_Static_assert(sizeof(vr_array_2) == 32 && _Alignof(vr_array_2) == 8, "the layout of vr_array_2");

/* The runtime ends the program for a mistake that a check found. */
_Noreturn void vr_panic(vr_ctx *ctx, int32_t kind, int64_t a, int64_t b, int64_t c);

/* Functions. */
int64_t main_names(vr_ctx *ctx, int64_t p1, int64_t p2);
vr_string main_bytes(vr_ctx *ctx);
int64_t main_sizes(vr_ctx *ctx);
main_Nothing main_nothing(vr_ctx *ctx);
int64_t main_passNothing(vr_ctx *ctx, main_Nothing n, int64_t x);
int64_t main_warnings(vr_ctx *ctx, uint32_t u, int64_t x, double f);
int64_t *main_escapes(vr_ctx *ctx);
void main_unusedThings(vr_ctx *ctx, int64_t a, int64_t b, int64_t c);

/* Constant bytes and variables. */
const uint8_t str_1_data[75] = "quote\" back\\ slash, a question\?\?= mark, a tab\011, a zero\000, \303\251 and a newline\012";
int64_t main_long = 7;
int64_t main_vr_ctx = 1;
const vr_string str_1 = {(uint8_t *)str_1_data, 74};

#line 27 "../../testdata/cgen/odd.vare"
int64_t main_names(vr_ctx *ctx, int64_t register_, int64_t auto_) {
    int64_t goto_ = 0;
    int64_t while_ = 0;
    main_Words static_ = {0};
    main_Words lit = {0};
    int64_t int8_t_ = 0;
    int64_t main_ = 0;
    (void)ctx;
#line 28
    goto_ = register_ + 1;
#line 29
    while_ = auto_ + 2;
#line 30
    lit = (main_Words){0};
#line 30
    lit.int_ = goto_;
#line 30
    lit.char_ = while_;
#line 30
    lit.goto_ = 3;
#line 30
    lit.NULL_ = 4;
#line 30
    lit.bool_ = 5;
#line 30
    static_ = lit;
#line 31
    static_.register_ = &static_;
#line 32
    int8_t_ = (*static_.register_).int_ + static_.char_;
#line 33
    main_ = ((((int8_t_ + static_.goto_) + static_.NULL_) + static_.bool_) + main_long) + main_vr_ctx;
#line 34
    return main_;
}

#line 37 "../../testdata/cgen/odd.vare"
vr_string main_bytes(vr_ctx *ctx) {
    (void)ctx;
#line 37
    return str_1;
}

#line 39 "../../testdata/cgen/odd.vare"
int64_t main_sizes(vr_ctx *ctx) {
    main_Nothing n = {};
    vr_array_1 z = {};
    main_Nothing m = {};
    vr_array_1 y = {};
    main_Holder h = {0};
    main_Holder lit = {0};
    main_Holder g = {0};
    int64_t k = 0;
    int64_t index = 0;
    bool t = false;
    bool t_1 = false;
    (void)ctx;
    (void)n;
    (void)z;
    (void)m;
    (void)y;
#line 44
    lit = (main_Holder){0};
#line 44
    lit.before = (int8_t)1;
#line 44
    lit.after = (int8_t)2;
#line 44
    h = lit;
#line 45
    g = h;
#line 48
    k = 0;
#line 49
    index = 0;
#line 49
    for (;;) {
#line 49
        if (index >= 0) {
#line 49
            goto L1;
        }
#line 50
        k = k + 1;
#line 49
        index = index + 1;
    }
#line 49
L1:;
#line 52
    t_1 = true;
#line 52
    if (t_1) {
#line 52
        t_1 = true;
    }
#line 52
    t = t_1;
#line 52
    if (t) {
#line 52
        t = (((h.before == g.before) & true) & true) & (h.after == g.after);
    }
#line 52
    if (t) {
#line 53
        k = k + 10;
    }
#line 55
    return ((k + (int64_t)g.before) + (int64_t)g.after) + 0;
}

#line 58 "../../testdata/cgen/odd.vare"
main_Nothing main_nothing(vr_ctx *ctx) {
    main_Nothing n = {};
    (void)ctx;
    (void)n;
#line 60
    return (main_Nothing){};
}

#line 63 "../../testdata/cgen/odd.vare"
int64_t main_passNothing(vr_ctx *ctx, main_Nothing n, int64_t x) {
    main_Nothing m = {};
    main_Nothing t = {};
    (void)n;
    (void)m;
    (void)t;
#line 64
    main_nothing(ctx);
#line 67
    return x;
}

#line 71 "../../testdata/cgen/odd.vare"
int64_t main_warnings(vr_ctx *ctx, uint32_t u, int64_t x, double f) {
    int64_t n = 0;
    (void)ctx;
#line 72
    n = 0;
#line 73
    if (u >= (uint32_t)0) {
#line 74
        n = n + 1;
    }
#line 76
    if (x == x) {
#line 77
        n = n + 2;
    }
#line 79
    if (f != f) {
#line 80
        n = n + 4;
    }
#line 82
    x = x;
#line 83
    if (u < (uint32_t)0) {
#line 84
        n = n + 8;
    }
#line 86
    for (;;) {
#line 86
        if (!false) {
#line 86
            goto L1;
        }
#line 87
        n = n + 16;
    }
#line 87
L1:;
#line 89
    return n + x;
}

#line 95 "../../testdata/cgen/odd.vare"
int64_t *main_escapes(vr_ctx *ctx) {
    int64_t local = 0;
    int64_t *p = NULL;
    (void)ctx;
#line 96
    local = 5;
#line 97
    p = &local;
#line 98
    return p;
}

#line 102 "../../testdata/cgen/odd.vare"
void main_unusedThings(vr_ctx *ctx, int64_t a, int64_t b, int64_t c) {
    vr_array_2 e = {0};
    int64_t t = 0;
    (void)c;
    (void)e;
    (void)t;
#line 103
    e = (vr_array_2){0};
#line 104
    e.a[0] = b;
#line 105
    t = main_names(ctx, a, b);
#line 106
    return;
}
