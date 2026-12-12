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
 * float32 with a number that only a float64 holds), a variable that is
 * assigned to itself, the address of a variable that lives shorter than
 * the pointer, a function that calls itself on every path. Others are
 * what the optimizer thinks of one path of the program: a write through
 * a pointer that is nil there, an index past the end of an array. The
 * program is right or wrong by the rules of Varemara (section 7.1), and
 * a program that those rules allow is built, so these are off.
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

/*
 * A float as an integer: the fraction is cut; a value that does not fit
 * gives the nearest value of the integer type, and NaN gives 0. The
 * limits are compared as doubles: the largest int64 and uint64 are
 * rounded up to 2^63 and 2^64 there, which is why the test is ">=".
 */
#define VR_FLOAT_TO_INT(NAME, T, LO, HI)                                       \
    VR_HELPER T NAME(double x) {                                           \
        if (x != x) {                                                          \
            return (T)0;                                                       \
        }                                                                      \
        if (x <= (double)(LO)) {                                               \
            return (T)(LO);                                                    \
        }                                                                      \
        if (x >= (double)(HI)) {                                               \
            return (T)(HI);                                                    \
        }                                                                      \
        return (T)x;                                                           \
    }

VR_FLOAT_TO_INT(vr_float_to_s8, int8_t, INT8_MIN, INT8_MAX)
VR_FLOAT_TO_INT(vr_float_to_s16, int16_t, INT16_MIN, INT16_MAX)
VR_FLOAT_TO_INT(vr_float_to_s32, int32_t, INT32_MIN, INT32_MAX)
VR_FLOAT_TO_INT(vr_float_to_s64, int64_t, INT64_MIN, INT64_MAX)
VR_FLOAT_TO_INT(vr_float_to_u8, uint8_t, 0, UINT8_MAX)
VR_FLOAT_TO_INT(vr_float_to_u16, uint16_t, 0, UINT16_MAX)
VR_FLOAT_TO_INT(vr_float_to_u32, uint32_t, 0, UINT32_MAX)
VR_FLOAT_TO_INT(vr_float_to_u64, uint64_t, 0, UINT64_MAX)

#if defined(__clang__)
#pragma clang diagnostic ignored "-Wpsabi"
#elif defined(__GNUC__)
#pragma GCC diagnostic ignored "-Wpsabi"
#pragma GCC diagnostic ignored "-Wpacked-not-aligned"
#endif

/*
 * Vectors (section 5.4): a vector type of gcc and clang for each of the
 * twenty, with the size of the whole as its alignment. The operators of C work
 * on them element by element.
 */

#define VR_VECTOR(T, NAME, N)                                                  \
    typedef T NAME __attribute__((vector_size(N), aligned(N)));

VR_VECTOR(int8_t, vr_I8x16, 16)
VR_VECTOR(int16_t, vr_I16x8, 16)
VR_VECTOR(int32_t, vr_I32x4, 16)
VR_VECTOR(int64_t, vr_I64x2, 16)
VR_VECTOR(uint8_t, vr_U8x16, 16)
VR_VECTOR(uint16_t, vr_U16x8, 16)
VR_VECTOR(uint32_t, vr_U32x4, 16)
VR_VECTOR(uint64_t, vr_U64x2, 16)
VR_VECTOR(float, vr_F32x4, 16)
VR_VECTOR(double, vr_F64x2, 16)
VR_VECTOR(int8_t, vr_I8x32, 32)
VR_VECTOR(int16_t, vr_I16x16, 32)
VR_VECTOR(int32_t, vr_I32x8, 32)
VR_VECTOR(int64_t, vr_I64x4, 32)
VR_VECTOR(uint8_t, vr_U8x32, 32)
VR_VECTOR(uint16_t, vr_U16x16, 32)
VR_VECTOR(uint32_t, vr_U32x8, 32)
VR_VECTOR(uint64_t, vr_U64x4, 32)
VR_VECTOR(float, vr_F32x8, 32)
VR_VECTOR(double, vr_F64x4, 32)

/*
 * A value that is one vector of 256 bits goes to a function and comes back
 * as four numbers: how C passes the vector itself depends on the
 * instructions that a function may use, and two functions of a program need
 * not agree on them (//vare:cpu). VR_PASS makes the numbers of a value of
 * the type T, VR_TAKE the value of the numbers.
 */
typedef struct vr_pass {
    uint64_t w[4];
} vr_pass;
#define VR_PASS(T, X)                                                          \
    (((union {                                                                 \
         T v;                                                                  \
         vr_pass p;                                                            \
     }){.v = (X)})                                                             \
         .p)
#define VR_TAKE(T, X)                                                          \
    (((union {                                                                 \
         vr_pass p;                                                            \
         T v;                                                                  \
     }){.p = (X)})                                                             \
         .v)

/*
 * Reading and writing memory: at any address, and exactly the bytes that
 * are asked for. With a number of elements the others are zero, or stay
 * unwritten.
 */
#define VR_LOAD(T, P)                                                          \
    __extension__({                                                            \
        T vr_v;                                                                \
        __builtin_memcpy(&vr_v, (P), sizeof(T));                               \
        vr_v;                                                                  \
    })
#define VR_LOAD_PART(T, P, N)                                                  \
    __extension__({                                                            \
        T vr_v = {0};                                                          \
        if ((N) != 0) {                                                        \
            __builtin_memcpy(&vr_v, (P), (size_t)(N) * sizeof(vr_v[0]));       \
        }                                                                      \
        vr_v;                                                                  \
    })
#define VR_STORE(T, P, X)                                                      \
    do {                                                                       \
        T vr_v = (X);                                                          \
        __builtin_memcpy((P), &vr_v, sizeof(T));                               \
    } while (0)
#define VR_STORE_PART(T, P, X, N)                                              \
    do {                                                                       \
        T vr_v = (X);                                                          \
        if ((N) != 0) {                                                        \
            __builtin_memcpy((P), &vr_v, (size_t)(N) * sizeof(vr_v[0]));       \
        }                                                                      \
    } while (0)

/* Types. */
typedef struct vr_string vr_string;
typedef struct vr_slice vr_slice;
typedef struct vr_iface vr_iface;
typedef struct vr_dynamic vr_dynamic;
typedef struct vr_func vr_func;
typedef struct vr_frame vr_frame;
typedef struct vr_ctx vr_ctx;
typedef struct main_One main_One;
typedef struct main_Pair main_Pair;
typedef struct vr_array_1 vr_array_1;
typedef vr_pass (*vr_fn_1)(vr_ctx *, void *, vr_pass);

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
};
_Static_assert(sizeof(vr_ctx) == 72 && _Alignof(vr_ctx) == 8 && offsetof(vr_ctx, route) == 0 && offsetof(vr_ctx, fateRoot) == 8 && offsetof(vr_ctx, allocator) == 16 && offsetof(vr_ctx, temp) == 32 && offsetof(vr_ctx, fate) == 48 && offsetof(vr_ctx, cancel) == 56 && offsetof(vr_ctx, caller) == 64, "the layout of vr_ctx");

struct main_One {
    vr_I32x8 v;
};
_Static_assert(sizeof(main_One) == 32 && _Alignof(main_One) == 32 && offsetof(main_One, v) == 0, "the layout of main_One");

struct main_Pair {
    vr_F64x2 a;
    uint8_t n;
    vr_F64x4 b;
};
_Static_assert(sizeof(main_Pair) == 64 && _Alignof(main_Pair) == 32 && offsetof(main_Pair, a) == 0 && offsetof(main_Pair, n) == 16 && offsetof(main_Pair, b) == 32, "the layout of main_Pair");

struct vr_array_1 { /* [2]int16x8 */
    vr_I16x8 a[2];
};
_Static_assert(sizeof(vr_array_1) == 32 && _Alignof(vr_array_1) == 16, "the layout of vr_array_1");

/* The runtime ends the program for a mistake that a check found. */
_Noreturn void vr_panic(vr_ctx *ctx, int32_t kind, int64_t a, int64_t b, int64_t c);

/* Functions. */
vr_F32x4 main_arith(vr_ctx *ctx, vr_F32x4 a, vr_F32x4 b);
vr_U8x16 main_bits(vr_ctx *ctx, vr_U8x16 a, vr_U8x16 b);
vr_I16x8 main_shifts(vr_ctx *ctx, vr_I16x8 v, uint64_t n);
vr_pass main_add(vr_ctx *ctx, vr_I32x8 *p, vr_pass v);
vr_pass main_wrap(vr_ctx *ctx, vr_pass v);
vr_pass main_twice(vr_ctx *ctx, vr_pass o);
vr_pass main_through(vr_ctx *ctx, vr_func f, vr_pass v);
vr_pass main_call(vr_ctx *ctx, vr_pass v);
double main_elements(vr_ctx *ctx, main_Pair p, int64_t i);
int16_t main_row(vr_ctx *ctx, int64_t i, int64_t j);
float main_sum(vr_ctx *ctx, vr_slice s);
void main_fill(vr_ctx *ctx, vr_slice s, uint16_t x);
vr_pass main_wrap_value(vr_ctx *ctx, void *env, vr_pass a0);

/* Constant bytes and variables. */
vr_array_1 main_table = {{{(int16_t)1, (int16_t)2, (int16_t)3, (int16_t)4, (int16_t)5, (int16_t)6, (int16_t)7, (int16_t)8}, {0}}};

#line 17 "../../testdata/cgen/vectors.vare"
vr_F32x4 main_arith(vr_ctx *ctx, vr_F32x4 a, vr_F32x4 b) {
    (void)ctx;
    return ((-a) * b) + (vr_F32x4){0x1p+00f, 0x1p+01f, 0x1.8p+01f, 0x1p+02f};
}

#line 19 "../../testdata/cgen/vectors.vare"
vr_U8x16 main_bits(vr_ctx *ctx, vr_U8x16 a, vr_U8x16 b) {
    (void)ctx;
    return ((a & b) | (a & ~b)) ^ (~a);
}

#line 21 "../../testdata/cgen/vectors.vare"
vr_I16x8 main_shifts(vr_ctx *ctx, vr_I16x8 v, uint64_t n) {
    (void)ctx;
    return ((vr_I16x8)((vr_U16x8)v << (uint16_t)(UINT64_C(3))) + (v >> (int16_t)((n) < 16 ? (n) : 15))) - ((n) < 16 ? (vr_I16x8)((vr_U16x8)v << (uint16_t)(n)) : (vr_I16x8){0});
}

#line 23 "../../testdata/cgen/vectors.vare"
vr_pass main_add(vr_ctx *ctx, vr_I32x8 *p, vr_pass vr_p2) {
    vr_I32x8 v = VR_TAKE(vr_I32x8, vr_p2);
    (void)ctx;
#line 24
    *p = (*p) + v;
#line 25
    return VR_PASS(vr_I32x8, *p);
}

#line 28 "../../testdata/cgen/vectors.vare"
vr_pass main_wrap(vr_ctx *ctx, vr_pass vr_p1) {
    vr_I32x8 v = VR_TAKE(vr_I32x8, vr_p1);
    main_One lit = {0};
    (void)ctx;
    lit = (main_One){0};
    lit.v = v;
    return VR_PASS(main_One, lit);
}

#line 30 "../../testdata/cgen/vectors.vare"
vr_pass main_twice(vr_ctx *ctx, vr_pass vr_p1) {
    main_One o = VR_TAKE(main_One, vr_p1);
    vr_I32x8 t = {0};
    main_One t_1 = {0};
    t = VR_TAKE(vr_I32x8, main_add(ctx, &o.v, VR_PASS(vr_I32x8, o.v)));
    t_1 = VR_TAKE(main_One, main_wrap(ctx, VR_PASS(vr_I32x8, t)));
    return VR_PASS(main_One, t_1);
}

#line 32 "../../testdata/cgen/vectors.vare"
vr_pass main_through(vr_ctx *ctx, vr_func f, vr_pass vr_p2) {
    vr_I32x8 v = VR_TAKE(vr_I32x8, vr_p2);
    void *t = NULL;
    void *t_1 = NULL;
    main_One t_2 = {0};
    t = f.code;
    t_1 = f.env;
    if (t == NULL) {
        vr_panic(ctx, 7, 0, 0, 0); /* NilFunc */
    }
    t_2 = VR_TAKE(main_One, ((vr_fn_1)t)(ctx, t_1, VR_PASS(vr_I32x8, v)));
    return VR_PASS(vr_I32x8, t_2.v);
}

#line 34 "../../testdata/cgen/vectors.vare"
vr_pass main_call(vr_ctx *ctx, vr_pass vr_p1) {
    vr_I32x8 v = VR_TAKE(vr_I32x8, vr_p1);
    vr_func t = {0};
    vr_I32x8 t_1 = {0};
    t.code = (void *)main_wrap_value;
    t.env = NULL;
    t_1 = VR_TAKE(vr_I32x8, main_through(ctx, t, VR_PASS(vr_I32x8, v)));
    return VR_PASS(vr_I32x8, t_1);
}

#line 36 "../../testdata/cgen/vectors.vare"
double main_elements(vr_ctx *ctx, main_Pair p, int64_t i) {
#line 37
    if ((uint64_t)i >= UINT64_C(2)) {
        vr_panic(ctx, 2, i, 2, 0); /* IndexOutOfRange */
    }
    p.a[i] = p.b[3];
#line 38
    p.n = (uint8_t)(p.n + (uint8_t)1);
#line 39
    return (p.a[0] + p.a[1]) + (double)p.n;
}

#line 42 "../../testdata/cgen/vectors.vare"
int16_t main_row(vr_ctx *ctx, int64_t i, int64_t j) {
    if ((uint64_t)i >= UINT64_C(2)) {
        vr_panic(ctx, 2, i, 2, 0); /* IndexOutOfRange */
    }
    if ((uint64_t)j >= UINT64_C(8)) {
        vr_panic(ctx, 2, j, 8, 0); /* IndexOutOfRange */
    }
    return main_table.a[i][j];
}

#line 44 "../../testdata/cgen/vectors.vare"
float main_sum(vr_ctx *ctx, vr_slice s) {
    vr_F32x4 total = {0};
    int64_t i = 0;
    vr_slice t = {0};
    vr_slice t_1 = {0};
    int64_t n = 0;
#line 45
    total = (vr_F32x4){0};
#line 46
    i = 0;
#line 47
    for (;;) {
        if (!((i + 4) <= s.len)) {
            goto L1;
        }
#line 48
        if ((uint64_t)i > (uint64_t)s.len) {
            vr_panic(ctx, 3, i, s.len, s.cap); /* SliceOutOfRange */
        }
        t.data = (void *)((float *)s.data + i);
        t.len = s.len - i;
        t.cap = s.cap - i;
        if (t.len < 4) {
            vr_panic(ctx, 2, 3, t.len, 0); /* IndexOutOfRange */
        }
        total = total + VR_LOAD(vr_F32x4, (float *)t.data);
#line 47
        i = i + 4;
    }
L1:;
#line 50
    if ((uint64_t)i > (uint64_t)s.len) {
        vr_panic(ctx, 3, i, s.len, s.cap); /* SliceOutOfRange */
    }
    t_1.data = (void *)((float *)s.data + i);
    t_1.len = s.len - i;
    t_1.cap = s.cap - i;
    n = 4;
    if (t_1.len < 4) {
        n = t_1.len;
    }
    total = total + VR_LOAD_PART(vr_F32x4, (float *)t_1.data, n);
#line 51
    return ((total[0] + total[1]) + total[2]) + total[3];
}

#line 54 "../../testdata/cgen/vectors.vare"
void main_fill(vr_ctx *ctx, vr_slice s, uint16_t x) {
    vr_U16x8 v = {0};
    vr_slice t = {0};
    int64_t n = 0;
#line 55
    v = (vr_U16x8){x, x, x, x, x, x, x, x};
#line 56
    if (s.len < 8) {
        vr_panic(ctx, 2, 7, s.len, 0); /* IndexOutOfRange */
    }
    VR_STORE(vr_U16x8, (uint16_t *)s.data, v);
#line 57
    if (UINT64_C(8) > (uint64_t)s.len) {
        vr_panic(ctx, 3, 8, s.len, s.cap); /* SliceOutOfRange */
    }
    t.data = (void *)((uint16_t *)s.data + 8);
    t.len = s.len - 8;
    t.cap = s.cap - 8;
    n = 8;
    if (t.len < 8) {
        n = t.len;
    }
    VR_STORE_PART(vr_U16x8, (uint16_t *)t.data, v, n);
#line 58
    return;
}

#line 28 "../../testdata/cgen/vectors.vare"
vr_pass main_wrap_value(vr_ctx *ctx, void *env, vr_pass vr_p2) {
    vr_I32x8 a0 = VR_TAKE(vr_I32x8, vr_p2);
    main_One result = {0};
    (void)env;
    result = VR_TAKE(main_One, main_wrap(ctx, VR_PASS(vr_I32x8, a0)));
    return VR_PASS(main_One, result);
}
