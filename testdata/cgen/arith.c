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

/* The runtime ends the program for a mistake that a check found. */
_Noreturn void vr_panic(vr_ctx *ctx, int32_t kind, int64_t a, int64_t b, int64_t c);

/* Functions. */
int8_t main_add8(vr_ctx *ctx, int8_t a, int8_t b);
int8_t main_sub8(vr_ctx *ctx, int8_t a, int8_t b);
int8_t main_mul8(vr_ctx *ctx, int8_t a, int8_t b);
int8_t main_div8(vr_ctx *ctx, int8_t a, int8_t b);
int8_t main_rem8(vr_ctx *ctx, int8_t a, int8_t b);
int8_t main_neg8(vr_ctx *ctx, int8_t a);
uint8_t main_addu8(vr_ctx *ctx, uint8_t a, uint8_t b);
uint8_t main_subu8(vr_ctx *ctx, uint8_t a, uint8_t b);
uint8_t main_mulu8(vr_ctx *ctx, uint8_t a, uint8_t b);
uint8_t main_divu8(vr_ctx *ctx, uint8_t a, uint8_t b);
int16_t main_add16(vr_ctx *ctx, int16_t a, int16_t b);
int16_t main_mul16(vr_ctx *ctx, int16_t a, int16_t b);
int16_t main_div16(vr_ctx *ctx, int16_t a, int16_t b);
int16_t main_rem16(vr_ctx *ctx, int16_t a, int16_t b);
uint16_t main_mulu16(vr_ctx *ctx, uint16_t a, uint16_t b);
uint16_t main_subu16(vr_ctx *ctx, uint16_t a, uint16_t b);
int32_t main_add32(vr_ctx *ctx, int32_t a, int32_t b);
int32_t main_sub32(vr_ctx *ctx, int32_t a, int32_t b);
int32_t main_mul32(vr_ctx *ctx, int32_t a, int32_t b);
int32_t main_div32(vr_ctx *ctx, int32_t a, int32_t b);
int32_t main_rem32(vr_ctx *ctx, int32_t a, int32_t b);
int32_t main_neg32(vr_ctx *ctx, int32_t a);
uint32_t main_mulu32(vr_ctx *ctx, uint32_t a, uint32_t b);
uint32_t main_divu32(vr_ctx *ctx, uint32_t a, uint32_t b);
uint32_t main_remu32(vr_ctx *ctx, uint32_t a, uint32_t b);
int64_t main_add64(vr_ctx *ctx, int64_t a, int64_t b);
int64_t main_sub64(vr_ctx *ctx, int64_t a, int64_t b);
int64_t main_mul64(vr_ctx *ctx, int64_t a, int64_t b);
int64_t main_div64(vr_ctx *ctx, int64_t a, int64_t b);
int64_t main_rem64(vr_ctx *ctx, int64_t a, int64_t b);
int64_t main_neg64(vr_ctx *ctx, int64_t a);
uint64_t main_addu64(vr_ctx *ctx, uint64_t a, uint64_t b);
uint64_t main_mulu64(vr_ctx *ctx, uint64_t a, uint64_t b);
uint64_t main_divu64(vr_ctx *ctx, uint64_t a, uint64_t b);
uint64_t main_remu64(vr_ctx *ctx, uint64_t a, uint64_t b);
uint32_t main_bits(vr_ctx *ctx, uint32_t a, uint32_t b);
int8_t main_bits8(vr_ctx *ctx, int8_t a, int8_t b);
void main_incdec(vr_ctx *ctx, int8_t a, uint16_t u, int8_t *result0, uint16_t *result1);
int64_t main_compound(vr_ctx *ctx, int64_t a);
double main_floats(vr_ctx *ctx, double x, double y);
float main_floats32(vr_ctx *ctx, float x, float y);
double main_divf(vr_ctx *ctx, double x, double y);
int64_t main_compare(vr_ctx *ctx, int32_t a, int32_t b, uint32_t u, uint32_t v, double f, double g);
void main_constants(vr_ctx *ctx, int8_t *result0, uint8_t *result1, int16_t *result2, uint32_t *result3, int64_t *result4, uint64_t *result5, float *result6, double *result7);

#line 4 "../../testdata/cgen/arith.vare"
int8_t main_add8(vr_ctx *ctx, int8_t a, int8_t b) {
    (void)ctx;
#line 4
    return (int8_t)(a + b);
}

#line 5 "../../testdata/cgen/arith.vare"
int8_t main_sub8(vr_ctx *ctx, int8_t a, int8_t b) {
    (void)ctx;
#line 5
    return (int8_t)(a - b);
}

#line 6 "../../testdata/cgen/arith.vare"
int8_t main_mul8(vr_ctx *ctx, int8_t a, int8_t b) {
    (void)ctx;
#line 6
    return (int8_t)(a * b);
}

#line 7 "../../testdata/cgen/arith.vare"
int8_t main_div8(vr_ctx *ctx, int8_t a, int8_t b) {
    int8_t t = 0;
#line 7
    if (b == (int8_t)0) {
#line 7
        vr_panic(ctx, 1, 0, 0, 0); /* DivideByZero */
    }
#line 7
    t = vr_div_s8(a, b);
#line 7
    return t;
}

#line 8 "../../testdata/cgen/arith.vare"
int8_t main_rem8(vr_ctx *ctx, int8_t a, int8_t b) {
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

#line 9 "../../testdata/cgen/arith.vare"
int8_t main_neg8(vr_ctx *ctx, int8_t a) {
    (void)ctx;
#line 9
    return (int8_t)(-a);
}

#line 10 "../../testdata/cgen/arith.vare"
uint8_t main_addu8(vr_ctx *ctx, uint8_t a, uint8_t b) {
    (void)ctx;
#line 10
    return (uint8_t)(a + b);
}

#line 11 "../../testdata/cgen/arith.vare"
uint8_t main_subu8(vr_ctx *ctx, uint8_t a, uint8_t b) {
    (void)ctx;
#line 11
    return (uint8_t)(a - b);
}

#line 12 "../../testdata/cgen/arith.vare"
uint8_t main_mulu8(vr_ctx *ctx, uint8_t a, uint8_t b) {
    (void)ctx;
#line 12
    return (uint8_t)(a * b);
}

#line 13 "../../testdata/cgen/arith.vare"
uint8_t main_divu8(vr_ctx *ctx, uint8_t a, uint8_t b) {
    uint8_t t = 0;
#line 13
    if (b == (uint8_t)0) {
#line 13
        vr_panic(ctx, 1, 0, 0, 0); /* DivideByZero */
    }
#line 13
    t = (uint8_t)(a / b);
#line 13
    return t;
}

#line 15 "../../testdata/cgen/arith.vare"
int16_t main_add16(vr_ctx *ctx, int16_t a, int16_t b) {
    (void)ctx;
#line 15
    return (int16_t)(a + b);
}

#line 16 "../../testdata/cgen/arith.vare"
int16_t main_mul16(vr_ctx *ctx, int16_t a, int16_t b) {
    (void)ctx;
#line 16
    return (int16_t)(a * b);
}

#line 17 "../../testdata/cgen/arith.vare"
int16_t main_div16(vr_ctx *ctx, int16_t a, int16_t b) {
    int16_t t = 0;
#line 17
    if (b == (int16_t)0) {
#line 17
        vr_panic(ctx, 1, 0, 0, 0); /* DivideByZero */
    }
#line 17
    t = vr_div_s16(a, b);
#line 17
    return t;
}

#line 18 "../../testdata/cgen/arith.vare"
int16_t main_rem16(vr_ctx *ctx, int16_t a, int16_t b) {
    int16_t t = 0;
#line 18
    if (b == (int16_t)0) {
#line 18
        vr_panic(ctx, 1, 0, 0, 0); /* DivideByZero */
    }
#line 18
    t = vr_rem_s16(a, b);
#line 18
    return t;
}

#line 19 "../../testdata/cgen/arith.vare"
uint16_t main_mulu16(vr_ctx *ctx, uint16_t a, uint16_t b) {
    (void)ctx;
#line 19
    return (uint16_t)(a * b);
}

#line 20 "../../testdata/cgen/arith.vare"
uint16_t main_subu16(vr_ctx *ctx, uint16_t a, uint16_t b) {
    (void)ctx;
#line 20
    return (uint16_t)(a - b);
}

#line 22 "../../testdata/cgen/arith.vare"
int32_t main_add32(vr_ctx *ctx, int32_t a, int32_t b) {
    (void)ctx;
#line 22
    return a + b;
}

#line 23 "../../testdata/cgen/arith.vare"
int32_t main_sub32(vr_ctx *ctx, int32_t a, int32_t b) {
    (void)ctx;
#line 23
    return a - b;
}

#line 24 "../../testdata/cgen/arith.vare"
int32_t main_mul32(vr_ctx *ctx, int32_t a, int32_t b) {
    (void)ctx;
#line 24
    return a * b;
}

#line 25 "../../testdata/cgen/arith.vare"
int32_t main_div32(vr_ctx *ctx, int32_t a, int32_t b) {
    int32_t t = 0;
#line 25
    if (b == (int32_t)0) {
#line 25
        vr_panic(ctx, 1, 0, 0, 0); /* DivideByZero */
    }
#line 25
    t = vr_div_s32(a, b);
#line 25
    return t;
}

#line 26 "../../testdata/cgen/arith.vare"
int32_t main_rem32(vr_ctx *ctx, int32_t a, int32_t b) {
    int32_t t = 0;
#line 26
    if (b == (int32_t)0) {
#line 26
        vr_panic(ctx, 1, 0, 0, 0); /* DivideByZero */
    }
#line 26
    t = vr_rem_s32(a, b);
#line 26
    return t;
}

#line 27 "../../testdata/cgen/arith.vare"
int32_t main_neg32(vr_ctx *ctx, int32_t a) {
    (void)ctx;
#line 27
    return -a;
}

#line 28 "../../testdata/cgen/arith.vare"
uint32_t main_mulu32(vr_ctx *ctx, uint32_t a, uint32_t b) {
    (void)ctx;
#line 28
    return a * b;
}

#line 29 "../../testdata/cgen/arith.vare"
uint32_t main_divu32(vr_ctx *ctx, uint32_t a, uint32_t b) {
    uint32_t t = 0;
#line 29
    if (b == (uint32_t)0) {
#line 29
        vr_panic(ctx, 1, 0, 0, 0); /* DivideByZero */
    }
#line 29
    t = a / b;
#line 29
    return t;
}

#line 30 "../../testdata/cgen/arith.vare"
uint32_t main_remu32(vr_ctx *ctx, uint32_t a, uint32_t b) {
    uint32_t t = 0;
#line 30
    if (b == (uint32_t)0) {
#line 30
        vr_panic(ctx, 1, 0, 0, 0); /* DivideByZero */
    }
#line 30
    t = a % b;
#line 30
    return t;
}

#line 32 "../../testdata/cgen/arith.vare"
int64_t main_add64(vr_ctx *ctx, int64_t a, int64_t b) {
    (void)ctx;
#line 32
    return a + b;
}

#line 33 "../../testdata/cgen/arith.vare"
int64_t main_sub64(vr_ctx *ctx, int64_t a, int64_t b) {
    (void)ctx;
#line 33
    return a - b;
}

#line 34 "../../testdata/cgen/arith.vare"
int64_t main_mul64(vr_ctx *ctx, int64_t a, int64_t b) {
    (void)ctx;
#line 34
    return a * b;
}

#line 35 "../../testdata/cgen/arith.vare"
int64_t main_div64(vr_ctx *ctx, int64_t a, int64_t b) {
    int64_t t = 0;
#line 35
    if (b == 0) {
#line 35
        vr_panic(ctx, 1, 0, 0, 0); /* DivideByZero */
    }
#line 35
    t = vr_div_s64(a, b);
#line 35
    return t;
}

#line 36 "../../testdata/cgen/arith.vare"
int64_t main_rem64(vr_ctx *ctx, int64_t a, int64_t b) {
    int64_t t = 0;
#line 36
    if (b == 0) {
#line 36
        vr_panic(ctx, 1, 0, 0, 0); /* DivideByZero */
    }
#line 36
    t = vr_rem_s64(a, b);
#line 36
    return t;
}

#line 37 "../../testdata/cgen/arith.vare"
int64_t main_neg64(vr_ctx *ctx, int64_t a) {
    (void)ctx;
#line 37
    return -a;
}

#line 38 "../../testdata/cgen/arith.vare"
uint64_t main_addu64(vr_ctx *ctx, uint64_t a, uint64_t b) {
    (void)ctx;
#line 38
    return a + b;
}

#line 39 "../../testdata/cgen/arith.vare"
uint64_t main_mulu64(vr_ctx *ctx, uint64_t a, uint64_t b) {
    (void)ctx;
#line 39
    return a * b;
}

#line 40 "../../testdata/cgen/arith.vare"
uint64_t main_divu64(vr_ctx *ctx, uint64_t a, uint64_t b) {
    uint64_t t = 0;
#line 40
    if (b == UINT64_C(0)) {
#line 40
        vr_panic(ctx, 1, 0, 0, 0); /* DivideByZero */
    }
#line 40
    t = a / b;
#line 40
    return t;
}

#line 41 "../../testdata/cgen/arith.vare"
uint64_t main_remu64(vr_ctx *ctx, uint64_t a, uint64_t b) {
    uint64_t t = 0;
#line 41
    if (b == UINT64_C(0)) {
#line 41
        vr_panic(ctx, 1, 0, 0, 0); /* DivideByZero */
    }
#line 41
    t = a % b;
#line 41
    return t;
}

#line 43 "../../testdata/cgen/arith.vare"
uint32_t main_bits(vr_ctx *ctx, uint32_t a, uint32_t b) {
    (void)ctx;
#line 44
    return (((a & b) | a) ^ (b & ~a)) | (~b);
}

#line 47 "../../testdata/cgen/arith.vare"
int8_t main_bits8(vr_ctx *ctx, int8_t a, int8_t b) {
    (void)ctx;
#line 48
    return (int8_t)((int8_t)((int8_t)(~a) & b) | (int8_t)(a & ~b));
}

#line 51 "../../testdata/cgen/arith.vare"
void main_incdec(vr_ctx *ctx, int8_t a, uint16_t u, int8_t *result0, uint16_t *result1) {
    (void)ctx;
#line 52
    a = (int8_t)(a + (int8_t)1);
#line 53
    u = (uint16_t)(u - (uint16_t)1);
#line 54
    *result0 = a;
#line 54
    *result1 = u;
#line 54
    return;
}

#line 57 "../../testdata/cgen/arith.vare"
int64_t main_compound(vr_ctx *ctx, int64_t a) {
    (void)ctx;
#line 58
    a = a + 5;
#line 59
    a = a - 2;
#line 60
    a = a * 3;
#line 61
    a = vr_div_s64(a, 2);
#line 62
    a = vr_rem_s64(a, 100);
#line 63
    a = a & 127;
#line 64
    a = a | 256;
#line 65
    a = a ^ 3;
#line 66
    a = a & ~1;
#line 67
    return a;
}

#line 70 "../../testdata/cgen/arith.vare"
double main_floats(vr_ctx *ctx, double x, double y) {
    (void)ctx;
#line 71
    return ((x + y) / y) - (x * 0x1p+01);
}

#line 74 "../../testdata/cgen/arith.vare"
float main_floats32(vr_ctx *ctx, float x, float y) {
    (void)ctx;
#line 75
    return ((x * y) + (x / y)) - y;
}

#line 78 "../../testdata/cgen/arith.vare"
double main_divf(vr_ctx *ctx, double x, double y) {
    (void)ctx;
#line 78
    return x / y;
}

#line 80 "../../testdata/cgen/arith.vare"
int64_t main_compare(vr_ctx *ctx, int32_t a, int32_t b, uint32_t u, uint32_t v, double f, double g) {
    int64_t n = 0;
    (void)ctx;
#line 81
    n = 0;
#line 82
    if (a < b) {
#line 83
        n = n + 1;
    }
#line 85
    if (a >= b) {
#line 86
        n = n + 2;
    }
#line 88
    if (u < v) {
#line 89
        n = n + 4;
    }
#line 91
    if (u >= v) {
#line 92
        n = n + 8;
    }
#line 94
    if (f < g) {
#line 95
        n = n + 16;
    }
#line 97
    if (f == g) {
#line 98
        n = n + 32;
    }
#line 100
    if (f != f) {
#line 101
        n = n + 64;
    }
#line 103
    if (u >= (uint32_t)0) {
#line 104
        n = n + 128;
    }
#line 106
    if (a == a) {
#line 107
        n = n + 256;
    }
#line 109
    return n;
}

#line 112 "../../testdata/cgen/arith.vare"
void main_constants(vr_ctx *ctx, int8_t *result0, uint8_t *result1, int16_t *result2, uint32_t *result3, int64_t *result4, uint64_t *result5, float *result6, double *result7) {
    (void)ctx;
#line 113
    *result0 = (int8_t)-128;
#line 113
    *result1 = (uint8_t)255;
#line 113
    *result2 = (int16_t)-32768;
#line 113
    *result3 = (uint32_t)4294967295;
#line 113
    *result4 = INT64_MIN;
#line 113
    *result5 = UINT64_C(18446744073709551615);
#line 113
    *result6 = 0x1.99999ap-04f;
#line 113
    *result7 = -0x1.47ae147ae147bp-09;
#line 113
    return;
}
