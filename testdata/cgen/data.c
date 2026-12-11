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

/* Types. */
typedef struct vr_string vr_string;
typedef struct vr_slice vr_slice;
typedef struct vr_iface vr_iface;
typedef struct vr_dynamic vr_dynamic;
typedef struct vr_func vr_func;
typedef struct vr_frame vr_frame;
typedef struct vr_ctx vr_ctx;
typedef struct main_Point main_Point;
typedef struct main_Line main_Line;
typedef struct main_Empty main_Empty;
typedef struct main_Header main_Header;
typedef struct main_Person main_Person;
typedef struct vr_array_1 vr_array_1;
typedef struct vr_array_2 vr_array_2;
typedef struct vr_array_3 vr_array_3;
typedef struct vr_array_4 vr_array_4;
typedef struct vr_array_5 vr_array_5;
typedef struct vr_array_6 vr_array_6;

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

struct main_Point {
    int64_t x;
    int64_t y;
};
_Static_assert(sizeof(main_Point) == 16 && _Alignof(main_Point) == 8 && offsetof(main_Point, x) == 0 && offsetof(main_Point, y) == 8, "the layout of main_Point");

struct main_Line {
    main_Point from;
    main_Point to;
    uint8_t width;
    main_Line *next;
};
_Static_assert(sizeof(main_Line) == 48 && _Alignof(main_Line) == 8 && offsetof(main_Line, from) == 0 && offsetof(main_Line, to) == 16 && offsetof(main_Line, width) == 32 && offsetof(main_Line, next) == 40, "the layout of main_Line");

struct main_Empty {
};
_Static_assert(sizeof(main_Empty) == 0 && _Alignof(main_Empty) == 1, "the layout of main_Empty");

struct __attribute__((packed)) main_Header {
    uint8_t kind;
    uint32_t size;
};
_Static_assert(sizeof(main_Header) == 5 && _Alignof(main_Header) == 1 && offsetof(main_Header, kind) == 0 && offsetof(main_Header, size) == 1, "the layout of main_Header");

struct main_Person {
    vr_string name;
    int64_t age;
};
_Static_assert(sizeof(main_Person) == 24 && _Alignof(main_Person) == 8 && offsetof(main_Person, name) == 0 && offsetof(main_Person, age) == 16, "the layout of main_Person");

struct vr_array_1 { /* [4]int64 */
    int64_t a[4];
};
_Static_assert(sizeof(vr_array_1) == 32 && _Alignof(vr_array_1) == 8, "the layout of vr_array_1");

struct vr_array_2 { /* [3]int64 */
    int64_t a[3];
};
_Static_assert(sizeof(vr_array_2) == 24 && _Alignof(vr_array_2) == 8, "the layout of vr_array_2");

struct vr_array_3 { /* [2][3]int64 */
    vr_array_2 a[2];
};
_Static_assert(sizeof(vr_array_3) == 48 && _Alignof(vr_array_3) == 8, "the layout of vr_array_3");

struct vr_array_4 { /* [8]int64 */
    int64_t a[8];
};
_Static_assert(sizeof(vr_array_4) == 64 && _Alignof(vr_array_4) == 8, "the layout of vr_array_4");

struct vr_array_5 { /* [5]int64 */
    int64_t a[5];
};
_Static_assert(sizeof(vr_array_5) == 40 && _Alignof(vr_array_5) == 8, "the layout of vr_array_5");

struct vr_array_6 { /* [2]main_Point */
    main_Point a[2];
};
_Static_assert(sizeof(vr_array_6) == 32 && _Alignof(vr_array_6) == 8, "the layout of vr_array_6");

/* The runtime ends the program for a mistake that a check found. */
_Noreturn void vr_panic(vr_ctx *ctx, int32_t kind, int64_t a, int64_t b, int64_t c);

/* Functions. */
int64_t main_start(vr_ctx *ctx);
main_Point main_newPoint(vr_ctx *ctx, int64_t x, int64_t y);
main_Point main_addPoints(vr_ctx *ctx, main_Point a, main_Point b);
void main_scale(vr_ctx *ctx, main_Point *p, int64_t k);
int64_t main_byValue(vr_ctx *ctx, main_Point p);
int64_t main_structs(vr_ctx *ctx);
main_Point main_swapFields(vr_ctx *ctx, main_Point p);
int64_t main_globals(vr_ctx *ctx);
int64_t main_arrays(vr_ctx *ctx, int64_t i);
int64_t main_arrayByValue(vr_ctx *ctx, vr_array_2 a);
int64_t main_arrayValues(vr_ctx *ctx);
int64_t main_sumSlice(vr_ctx *ctx, vr_slice s);
int64_t main_slices(vr_ctx *ctx, int64_t i, int64_t j);
int64_t main_primesSum(vr_ctx *ctx);
int64_t main_literalSlice(vr_ctx *ctx, int64_t a);
int64_t main_copies(vr_ctx *ctx);
int64_t main_ranges(vr_ctx *ctx);
int64_t main_equal(vr_ctx *ctx, int64_t a, int64_t b);
uint32_t main_packed(vr_ctx *ctx, uint8_t kind, uint32_t size);
vr_string main_pick(vr_ctx *ctx, int64_t n);
bool main_sameText(vr_ctx *ctx, vr_string a, vr_string b);
int64_t main_order(vr_ctx *ctx, vr_string a, vr_string b);
int64_t main_word(vr_ctx *ctx, vr_string s);
int64_t main_people(vr_ctx *ctx);
void main_divmod(vr_ctx *ctx, int64_t x, int64_t y, int64_t *result0, int64_t *result1);
void main_swap(vr_ctx *ctx, int64_t x, int64_t y, int64_t *result0, int64_t *result1);
int64_t main_results(vr_ctx *ctx);
void main_named(vr_ctx *ctx, int64_t x, int64_t *result0, int64_t *result1);
int64_t main_chain(vr_ctx *ctx);
int64_t main_pointers(vr_ctx *ctx);
int64_t main_hidden(vr_ctx *ctx, int64_t n);
int64_t main_mark(vr_ctx *ctx, int64_t n);
int64_t main_add3(vr_ctx *ctx, int64_t a, int64_t b, int64_t c);
int64_t main_orderOf(vr_ctx *ctx);
int64_t main_readFirst(vr_ctx *ctx);
int64_t main_assignOrder(vr_ctx *ctx);
void main_init(vr_ctx *ctx);
void runtime_memmove(vr_ctx *ctx, void *a0, void *a1, uint64_t a2);
bool runtime_stringEqual(vr_ctx *ctx, vr_string a0, vr_string a1);
int64_t runtime_stringCompare(vr_ctx *ctx, vr_string a0, vr_string a1);

/* Constant bytes and variables. */
const uint8_t str_1_data[6] = "hello";
const uint8_t str_2_data[5] = "zero";
const uint8_t str_4_data[4] = "one";
const uint8_t str_5_data[4] = "two";
const uint8_t str_6_data[5] = "zwei";
const uint8_t str_7_data[4] = "ann";
const uint8_t str_8_data[4] = "bob";
main_Point main_origin = {0};
main_Point main_unit = {0};
vr_slice main_primes = {0};
main_Point *main_first = NULL;
vr_string main_greeting = {(uint8_t *)str_1_data, 5};
int64_t main_counter = 0;
int64_t main_trace = 0;
vr_array_1 main_hidden_1 = {0};
main_Point main_hidden_2 = {0};
const vr_string str_1 = {(uint8_t *)str_1_data, 5};
const vr_string str_2 = {(uint8_t *)str_2_data, 4};
const vr_string str_3 = {0};
const vr_string str_4 = {(uint8_t *)str_4_data, 3};
const vr_string str_5 = {(uint8_t *)str_5_data, 3};
const vr_string str_6 = {(uint8_t *)str_6_data, 4};
const vr_string str_7 = {(uint8_t *)str_7_data, 3};
const vr_string str_8 = {(uint8_t *)str_8_data, 3};

#line 43 "../../testdata/cgen/data.vare"
int64_t main_start(vr_ctx *ctx) {
    (void)ctx;
    return 10;
}

#line 45 "../../testdata/cgen/data.vare"
main_Point main_newPoint(vr_ctx *ctx, int64_t x, int64_t y) {
    main_Point lit = {0};
    (void)ctx;
    lit = (main_Point){0};
    lit.x = x;
    lit.y = y;
    return lit;
}

#line 47 "../../testdata/cgen/data.vare"
main_Point main_addPoints(vr_ctx *ctx, main_Point a, main_Point b) {
    main_Point lit = {0};
    (void)ctx;
    lit = (main_Point){0};
    lit.x = a.x + b.x;
    lit.y = a.y + b.y;
    return lit;
}

#line 49 "../../testdata/cgen/data.vare"
void main_scale(vr_ctx *ctx, main_Point *p, int64_t k) {
    (void)ctx;
#line 50
    (*p).x = (*p).x * k;
#line 51
    (*p).y = (*p).y * k;
#line 52
    return;
}

#line 54 "../../testdata/cgen/data.vare"
int64_t main_byValue(vr_ctx *ctx, main_Point p) {
    (void)ctx;
#line 55
    p.x = 100;
#line 56
    return p.x;
}

#line 59 "../../testdata/cgen/data.vare"
int64_t main_structs(vr_ctx *ctx) {
    main_Point p = {0};
    main_Point t = {0};
    main_Point q = {0};
    main_Point t_1 = {0};
    int64_t n = 0;
    int64_t t_2 = 0;
    main_Line l = {0};
    main_Line lit = {0};
    main_Line lit_1 = {0};
    main_Line hidden = {0};
    main_Line m = {0};
#line 60
    t = main_newPoint(ctx, 1, 2);
    p = t;
#line 61
    t_1 = main_addPoints(ctx, p, main_unit);
    q = t_1;
#line 62
    main_scale(ctx, &q, 10);
#line 63
    t_2 = main_byValue(ctx, q);
    n = t_2;
#line 64
    lit = (main_Line){0};
    lit.from = p;
    lit.to = q;
    lit.width = (uint8_t)7;
    l = lit;
#line 65
    lit_1 = (main_Line){0};
    lit_1.width = (uint8_t)1;
    hidden = lit_1;
    l.next = &hidden;
#line 66
    (*l.next).from = l.to;
#line 67
    m = l;
#line 68
    m.from.x = 99;
#line 69
    return ((((((q.x + q.y) + n) + l.from.x) + (int64_t)l.width) + (int64_t)(*l.next).width) + (*l.next).from.y) + m.from.x;
}

#line 72 "../../testdata/cgen/data.vare"
main_Point main_swapFields(vr_ctx *ctx, main_Point p) {
    main_Point lit = {0};
    (void)ctx;
#line 73
    lit = (main_Point){0};
    lit.x = p.y;
    lit.y = p.x;
    p = lit;
#line 74
    return p;
}

#line 77 "../../testdata/cgen/data.vare"
int64_t main_globals(vr_ctx *ctx) {
    (void)ctx;
#line 78
    (*main_first).y = (*main_first).x + 1;
#line 79
    main_origin.x = main_origin.x + 5;
#line 80
    return ((main_unit.x + (*main_first).y) + main_origin.x) + main_counter;
}

#line 83 "../../testdata/cgen/data.vare"
int64_t main_arrays(vr_ctx *ctx, int64_t i) {
    vr_array_1 a = {0};
    int64_t t = 0;
    vr_array_1 b = {0};
    vr_array_3 grid = {0};
    vr_array_3 lit = {0};
    vr_array_1 sparse = {0};
    vr_array_1 lit_1 = {0};
    vr_array_1 *pa = NULL;
#line 84
    a = (vr_array_1){0};
#line 85
    a.a[0] = 1;
#line 86
    if ((uint64_t)i >= UINT64_C(4)) {
        vr_panic(ctx, 2, i, 4, 0); /* IndexOutOfRange */
    }
    t = i - 1;
    if ((uint64_t)t >= UINT64_C(4)) {
        vr_panic(ctx, 2, t, 4, 0); /* IndexOutOfRange */
    }
    a.a[i] = a.a[t] + 10;
#line 87
    b = a;
#line 88
    b.a[1] = b.a[1] + 1;
#line 89
    lit = (vr_array_3){0};
    lit.a[0].a[0] = 1;
    lit.a[0].a[1] = 2;
    lit.a[0].a[2] = 3;
    lit.a[1].a[0] = 4;
    lit.a[1].a[1] = 5;
    lit.a[1].a[2] = 6;
    grid = lit;
#line 90
    lit_1 = (vr_array_1){0};
    lit_1.a[2] = 5;
    lit_1.a[3] = 6;
    sparse = lit_1;
#line 91
    pa = &a;
#line 92
    (*pa).a[3] = 10;
#line 93
    if ((uint64_t)i >= UINT64_C(3)) {
        vr_panic(ctx, 2, i, 3, 0); /* IndexOutOfRange */
    }
    if ((uint64_t)i >= UINT64_C(4)) {
        vr_panic(ctx, 2, i, 4, 0); /* IndexOutOfRange */
    }
    return (((grid.a[1].a[i] + sparse.a[3]) + (b.a[i] * 100)) + (a.a[3] * 1000)) + (a.a[1] * 10000);
}

#line 96 "../../testdata/cgen/data.vare"
int64_t main_arrayByValue(vr_ctx *ctx, vr_array_2 a) {
    (void)ctx;
#line 97
    a.a[0] = 9;
#line 98
    return a.a[0];
}

#line 101 "../../testdata/cgen/data.vare"
int64_t main_arrayValues(vr_ctx *ctx) {
    vr_array_2 a = {0};
    vr_array_2 lit = {0};
    int64_t n = 0;
    int64_t t = 0;
    vr_array_2 b = {0};
    bool t_1 = false;
    vr_array_2 lit_1 = {0};
    bool eq = false;
    int64_t i = 0;
    bool eq_1 = false;
    int64_t i_1 = 0;
#line 102
    lit = (vr_array_2){0};
    lit.a[0] = 1;
    lit.a[1] = 2;
    lit.a[2] = 3;
    a = lit;
#line 103
    t = main_arrayByValue(ctx, a);
    n = t;
#line 104
    b = a;
#line 105
    b.a[2] = 30;
#line 106
    lit_1 = (vr_array_2){0};
    lit_1.a[0] = 1;
    lit_1.a[1] = 2;
    lit_1.a[2] = 3;
    eq = true;
    i = 0;
    for (;;) {
        if (i >= 3) {
            goto L1;
        }
        if (!(a.a[i] == lit_1.a[i])) {
            eq = false;
            goto L1;
        }
        i = i + 1;
    }
L1:;
    t_1 = eq;
    if (t_1) {
        eq_1 = true;
        i_1 = 0;
        for (;;) {
            if (i_1 >= 3) {
                goto L2;
            }
            if (!(a.a[i_1] == b.a[i_1])) {
                eq_1 = false;
                goto L2;
            }
            i_1 = i_1 + 1;
        }
    L2:;
        t_1 = !eq_1;
    }
    if (t_1) {
#line 107
        n = n + 100;
    }
#line 109
    return (n + a.a[0]) + b.a[2];
}

#line 112 "../../testdata/cgen/data.vare"
int64_t main_sumSlice(vr_ctx *ctx, vr_slice s) {
    int64_t t = 0;
    vr_slice t_1 = {0};
    int64_t t_2 = 0;
    int64_t index = 0;
    int64_t v = 0;
    (void)ctx;
#line 113
    t = 0;
#line 114
    t_1 = s;
    t_2 = t_1.len;
    index = 0;
    for (;;) {
        if (index >= t_2) {
            goto L1;
        }
        v = *((int64_t *)t_1.data + index);
#line 115
        t = t + v;
#line 114
        index = index + 1;
    }
L1:;
#line 117
    return t;
}

#line 120 "../../testdata/cgen/data.vare"
int64_t main_slices(vr_ctx *ctx, int64_t i, int64_t j) {
    vr_array_4 arr = {0};
    int64_t index = 0;
    int64_t k = 0;
    vr_slice s = {0};
    vr_slice t = {0};
    vr_slice t_1 = {0};
    vr_slice t_2 = {0};
    vr_slice u = {0};
    vr_slice t_3 = {0};
    vr_slice w = {0};
    vr_slice t_4 = {0};
    vr_slice none = {0};
    int64_t r = 0;
    bool t_5 = false;
    int64_t t_6 = 0;
    int64_t t_7 = 0;
    int64_t t_8 = 0;
#line 121
    arr = (vr_array_4){0};
#line 122
    index = 0;
    for (;;) {
        if (index >= 8) {
            goto L1;
        }
        k = index;
#line 123
        if ((uint64_t)k >= UINT64_C(8)) {
            vr_panic(ctx, 2, k, 8, 0); /* IndexOutOfRange */
        }
        arr.a[k] = k * k;
#line 122
        index = index + 1;
    }
L1:;
#line 125
    t.data = (void *)(&arr);
    t.len = 8;
    t.cap = 8;
    s = t;
#line 126
    t_2.data = (void *)((int64_t *)(void *)(&arr) + 2);
    t_2.len = 3;
    t_2.cap = 6;
    t_1 = t_2;
#line 127
    if (((uint64_t)j > (uint64_t)s.cap) | ((uint64_t)i > (uint64_t)j)) {
        vr_panic(ctx, 3, i, j, s.cap); /* SliceOutOfRange */
    }
    t_3.data = (void *)((int64_t *)s.data + i);
    t_3.len = j - i;
    t_3.cap = s.cap - i;
    u = t_3;
#line 128
    if (((UINT64_C(8) > (uint64_t)s.cap) | ((uint64_t)j > UINT64_C(8))) | (UINT64_C(1) > (uint64_t)j)) {
        vr_panic(ctx, 3, 1, j, s.cap); /* SliceOutOfRange */
    }
    t_4.data = (void *)((int64_t *)s.data + 1);
    t_4.len = j - 1;
    t_4.cap = 7;
    w = t_4;
#line 129
    if (UINT64_C(0) >= (uint64_t)t_1.len) {
        vr_panic(ctx, 2, 0, t_1.len, 0); /* IndexOutOfRange */
    }
    *(int64_t *)t_1.data = 100;
#line 130
    none = (vr_slice){0};
#line 131
    r = 0;
#line 132
    t_5 = none.data == NULL;
    if (t_5) {
        t_5 = u.data != NULL;
    }
    if (t_5) {
#line 133
        r = 1;
    }
#line 135
    t_6 = main_sumSlice(ctx, u);
    t_7 = (((((t_6 * 1000) + (u.len * 100)) + (u.cap * 10)) + w.cap) + (r * 100000)) + none.len;
    t_8 = main_sumSlice(ctx, none);
    return ((t_7 + t_8) + t_1.len) + (t_1.cap * 1000000);
}

#line 138 "../../testdata/cgen/data.vare"
int64_t main_primesSum(vr_ctx *ctx) {
    int64_t t = 0;
    t = main_sumSlice(ctx, main_primes);
    return t + main_primes.len;
}

#line 140 "../../testdata/cgen/data.vare"
int64_t main_literalSlice(vr_ctx *ctx, int64_t a) {
    vr_slice s = {0};
    vr_array_2 lit = {0};
    vr_array_2 hidden = {0};
    vr_slice t = {0};
    int64_t t_1 = 0;
#line 141
    lit = (vr_array_2){0};
    lit.a[0] = a;
    lit.a[1] = a * 2;
    lit.a[2] = 30;
    hidden = lit;
    t.data = (void *)(&hidden);
    t.len = 3;
    t.cap = 3;
    s = t;
#line 142
    if (UINT64_C(0) >= (uint64_t)s.len) {
        vr_panic(ctx, 2, 0, s.len, 0); /* IndexOutOfRange */
    }
    *(int64_t *)s.data = (*(int64_t *)s.data) + 1;
#line 143
    t_1 = main_sumSlice(ctx, s);
    return t_1 + s.cap;
}

#line 146 "../../testdata/cgen/data.vare"
int64_t main_copies(vr_ctx *ctx) {
    vr_slice src = {0};
    vr_array_5 lit = {0};
    vr_array_5 hidden = {0};
    vr_slice t = {0};
    vr_array_2 dst = {0};
    int64_t n = 0;
    vr_slice t_1 = {0};
    int64_t n_1 = 0;
    int64_t m = 0;
    vr_slice t_2 = {0};
    int64_t n_2 = 0;
#line 147
    lit = (vr_array_5){0};
    lit.a[0] = 1;
    lit.a[1] = 2;
    lit.a[2] = 3;
    lit.a[3] = 4;
    lit.a[4] = 5;
    hidden = lit;
    t.data = (void *)(&hidden);
    t.len = 5;
    t.cap = 5;
    src = t;
#line 148
    dst = (vr_array_2){0};
#line 149
    t_1.data = (void *)(&dst);
    t_1.len = 3;
    t_1.cap = 3;
    n_1 = t_1.len;
    if (src.len < n_1) {
        n_1 = src.len;
    }
    runtime_memmove(ctx, t_1.data, src.data, (uint64_t)n_1 * UINT64_C(8));
    n = n_1;
#line 150
    if (UINT64_C(1) > (uint64_t)src.len) {
        vr_panic(ctx, 3, 1, src.len, src.cap); /* SliceOutOfRange */
    }
    t_2.data = (void *)((int64_t *)src.data + 1);
    t_2.len = src.len - 1;
    t_2.cap = src.cap - 1;
    n_2 = t_2.len;
    if (src.len < n_2) {
        n_2 = src.len;
    }
    runtime_memmove(ctx, t_2.data, src.data, (uint64_t)n_2 * UINT64_C(8));
    m = n_2;
#line 151
    if (UINT64_C(1) >= (uint64_t)src.len) {
        vr_panic(ctx, 2, 1, src.len, 0); /* IndexOutOfRange */
    }
    if (UINT64_C(4) >= (uint64_t)src.len) {
        vr_panic(ctx, 2, 4, src.len, 0); /* IndexOutOfRange */
    }
    return ((((n * 10000) + (m * 1000)) + (dst.a[2] * 100)) + ((*((int64_t *)src.data + 1)) * 10)) + (*((int64_t *)src.data + 4));
}

#line 154 "../../testdata/cgen/data.vare"
int64_t main_ranges(vr_ctx *ctx) {
    vr_array_2 arr = {0};
    vr_array_2 lit = {0};
    int64_t total = 0;
    vr_array_2 range = {0};
    int64_t index = 0;
    int64_t i = 0;
    int64_t v = 0;
    vr_array_2 *pa = NULL;
    vr_array_2 *t = NULL;
    int64_t index_1 = 0;
    int64_t i_1 = 0;
    int64_t v_1 = 0;
    int64_t index_2 = 0;
    int64_t i_2 = 0;
    int64_t index_3 = 0;
    vr_slice pts = {0};
    vr_array_6 lit_1 = {0};
    vr_array_6 hidden = {0};
    vr_slice t_1 = {0};
    vr_slice t_2 = {0};
    int64_t t_3 = 0;
    int64_t index_4 = 0;
    int64_t i_3 = 0;
    vr_slice t_4 = {0};
    int64_t t_5 = 0;
    int64_t index_5 = 0;
    main_Point p = {0};
    int64_t k = 0;
    int64_t e = 0;
    vr_array_2 range_1 = {0};
    int64_t index_6 = 0;
#line 155
    lit = (vr_array_2){0};
    lit.a[0] = 10;
    lit.a[1] = 20;
    lit.a[2] = 30;
    arr = lit;
#line 156
    total = 0;
#line 157
    range = arr;
    index = 0;
    for (;;) {
        if (index >= 3) {
            goto L1;
        }
        i = index;
        v = range.a[index];
#line 158
        arr.a[2] = 0;
#line 159
        total = total + (i * v);
#line 157
        index = index + 1;
    }
L1:;
#line 161
    pa = &arr;
#line 162
    t = pa;
    index_1 = 0;
    for (;;) {
        if (index_1 >= 3) {
            goto L2;
        }
        i_1 = index_1;
        v_1 = (*t).a[index_1];
#line 163
        if (i_1 == 0) {
#line 164
            (*pa).a[1] = 7;
        }
#line 166
        total = total + v_1;
#line 162
        index_1 = index_1 + 1;
    }
L2:;
#line 168
    index_2 = 0;
    for (;;) {
        if (index_2 >= 3) {
            goto L3;
        }
        i_2 = index_2;
#line 169
        total = total + i_2;
#line 168
        index_2 = index_2 + 1;
    }
L3:;
#line 171
    index_3 = 0;
    for (;;) {
        if (index_3 >= 3) {
            goto L4;
        }
#line 172
        total = total + 1;
#line 171
        index_3 = index_3 + 1;
    }
L4:;
#line 174
    lit_1 = (vr_array_6){0};
    lit_1.a[0].x = 1;
    lit_1.a[0].y = 2;
    lit_1.a[1].x = 3;
    lit_1.a[1].y = 4;
    hidden = lit_1;
    t_1.data = (void *)(&hidden);
    t_1.len = 2;
    t_1.cap = 2;
    pts = t_1;
#line 175
    t_2 = pts;
    t_3 = t_2.len;
    index_4 = 0;
    for (;;) {
        if (index_4 >= t_3) {
            goto L5;
        }
        i_3 = index_4;
#line 176
        if ((uint64_t)i_3 >= (uint64_t)pts.len) {
            vr_panic(ctx, 2, i_3, pts.len, 0); /* IndexOutOfRange */
        }
        (*((main_Point *)pts.data + i_3)).y = 0;
#line 175
        index_4 = index_4 + 1;
    }
L5:;
#line 178
    t_4 = pts;
    t_5 = t_4.len;
    index_5 = 0;
    for (;;) {
        if (index_5 >= t_5) {
            goto L6;
        }
        p = *((main_Point *)t_4.data + index_5);
#line 179
        total = total + (p.x + p.y);
#line 178
        index_5 = index_5 + 1;
    }
L6:;
#line 181
    k = 0;
    e = 0;
#line 182
    range_1 = arr;
    index_6 = 0;
    for (;;) {
        if (index_6 >= 3) {
            goto L7;
        }
        k = index_6;
        e = range_1.a[index_6];
        {
#line 183
            if (e == 7) {
#line 184
                goto L8;
            }
#line 186
            total = total + k;
        }
    L8:;
#line 182
        index_6 = index_6 + 1;
    }
L7:;
#line 188
    return (total + (k * 1000)) + e;
}

#line 191 "../../testdata/cgen/data.vare"
int64_t main_equal(vr_ctx *ctx, int64_t a, int64_t b) {
    main_Point p = {0};
    main_Point q = {0};
    main_Point lit = {0};
    main_Point lit_1 = {0};
    int64_t n = 0;
    main_Line l = {0};
    main_Line lit_2 = {0};
    main_Line m = {0};
    vr_array_6 x = {0};
    vr_array_6 lit_3 = {0};
    vr_array_6 y = {0};
    bool eq = false;
    int64_t i = 0;
    bool eq_1 = false;
    int64_t i_1 = 0;
    main_Empty e1;
    main_Empty e2;
    main_Header h = {0};
    main_Header lit_4 = {0};
    main_Header g = {0};
    (void)ctx;
    (void)e1;
    (void)e2;
#line 192
    lit = (main_Point){0};
    lit.x = a;
    lit.y = b;
    lit_1 = (main_Point){0};
    lit_1.x = a;
    lit_1.y = b;
    p = lit;
    q = lit_1;
#line 193
    n = 0;
#line 194
    if ((p.x == q.x) & (p.y == q.y)) {
#line 195
        n = n + 1;
    }
#line 197
    q.y = q.y + 1;
#line 198
    if (!((p.x == q.x) & (p.y == q.y))) {
#line 199
        n = n + 2;
    }
#line 201
    lit_2 = (main_Line){0};
    lit_2.from = p;
    lit_2.width = (uint8_t)3;
    l = lit_2;
#line 202
    m = l;
#line 203
    if (((((l.from.x == m.from.x) & (l.from.y == m.from.y)) & ((l.to.x == m.to.x) & (l.to.y == m.to.y))) & (l.width == m.width)) & (l.next == m.next)) {
#line 204
        n = n + 4;
    }
#line 206
    m.next = &l;
#line 207
    if (!(((((l.from.x == m.from.x) & (l.from.y == m.from.y)) & ((l.to.x == m.to.x) & (l.to.y == m.to.y))) & (l.width == m.width)) & (l.next == m.next))) {
#line 208
        n = n + 8;
    }
#line 210
    lit_3 = (vr_array_6){0};
    lit_3.a[0].x = 1;
    lit_3.a[0].y = 2;
    lit_3.a[1].x = 3;
    lit_3.a[1].y = 4;
    x = lit_3;
#line 211
    y = x;
#line 212
    eq = true;
    i = 0;
    for (;;) {
        if (i >= 2) {
            goto L1;
        }
        if (!((x.a[i].x == y.a[i].x) & (x.a[i].y == y.a[i].y))) {
            eq = false;
            goto L1;
        }
        i = i + 1;
    }
L1:;
    if (eq) {
#line 213
        n = n + 16;
    }
#line 215
    y.a[1].y = 5;
#line 216
    eq_1 = true;
    i_1 = 0;
    for (;;) {
        if (i_1 >= 2) {
            goto L2;
        }
        if (!((x.a[i_1].x == y.a[i_1].x) & (x.a[i_1].y == y.a[i_1].y))) {
            eq_1 = false;
            goto L2;
        }
        i_1 = i_1 + 1;
    }
L2:;
    if (!eq_1) {
#line 217
        n = n + 32;
    }
#line 220
    if (true) {
#line 221
        n = n + 64;
    }
#line 223
    lit_4 = (main_Header){0};
    lit_4.kind = (uint8_t)1;
    lit_4.size = (uint32_t)2;
    h = lit_4;
#line 224
    g = h;
#line 225
    if ((h.kind == g.kind) & (h.size == g.size)) {
#line 226
        n = n + 128;
    }
#line 228
    return n;
}

#line 231 "../../testdata/cgen/data.vare"
uint32_t main_packed(vr_ctx *ctx, uint8_t kind, uint32_t size) {
    main_Header h = {0};
    main_Header lit = {0};
    main_Header *hp = NULL;
    (void)ctx;
#line 232
    lit = (main_Header){0};
    lit.kind = kind;
    lit.size = size;
    h = lit;
#line 233
    hp = &h;
#line 234
    (*hp).size = (*hp).size + (uint32_t)(*hp).kind;
#line 235
    return h.size;
}

#line 238 "../../testdata/cgen/data.vare"
vr_string main_pick(vr_ctx *ctx, int64_t n) {
    int64_t t = 0;
    int64_t sel = 0;
    (void)ctx;
#line 239
    t = n;
    sel = -1;
    {
#line 240
        if (t == 0) {
            sel = 0;
            goto L1;
        }
#line 242
        if (t == 1) {
            sel = 1;
            goto L1;
        }
    }
L1:;
#line 239
    {
#line 240
        if (sel == 0) {
#line 241
            return str_2;
        }
#line 242
        if (sel == 1) {
#line 243
            return main_greeting;
        }
    }
#line 245
    return str_3;
}

#line 248 "../../testdata/cgen/data.vare"
bool main_sameText(vr_ctx *ctx, vr_string a, vr_string b) {
    bool t = false;
    t = runtime_stringEqual(ctx, a, b);
    return t;
}

#line 250 "../../testdata/cgen/data.vare"
int64_t main_order(vr_ctx *ctx, vr_string a, vr_string b) {
    int64_t t = 0;
    int64_t t_1 = 0;
#line 251
    t = runtime_stringCompare(ctx, a, b);
    if (t < 0) {
#line 252
        return -1;
    }
#line 254
    t_1 = runtime_stringCompare(ctx, a, b);
    if (t_1 > 0) {
#line 255
        return 1;
    }
#line 257
    return 0;
}

#line 260 "../../testdata/cgen/data.vare"
int64_t main_word(vr_ctx *ctx, vr_string s) {
    vr_string t = {0};
    int64_t sel = 0;
    bool t_1 = false;
    bool t_2 = false;
    bool t_3 = false;
    bool t_4 = false;
#line 261
    t = s;
    sel = -1;
    {
#line 262
        t_1 = runtime_stringEqual(ctx, t, str_4);
        if (t_1) {
            sel = 0;
            goto L1;
        }
#line 264
        t_2 = runtime_stringEqual(ctx, t, str_5);
        if (t_2) {
            sel = 1;
            goto L1;
        }
        t_3 = runtime_stringEqual(ctx, t, str_6);
        if (t_3) {
            sel = 1;
            goto L1;
        }
#line 266
        t_4 = runtime_stringEqual(ctx, t, str_3);
        if (t_4) {
            sel = 2;
            goto L1;
        }
    }
L1:;
#line 261
    {
#line 262
        if (sel == 0) {
#line 263
            return 1;
        }
#line 264
        if (sel == 1) {
#line 265
            return 2;
        }
#line 266
        if (sel == 2) {
#line 267
            return -1;
        }
    }
#line 269
    return 0;
}

#line 272 "../../testdata/cgen/data.vare"
int64_t main_people(vr_ctx *ctx) {
    main_Person a = {0};
    main_Person lit = {0};
    main_Person b = {0};
    main_Person lit_1 = {0};
    main_Person c = {0};
    main_Person lit_2 = {0};
    int64_t n = 0;
    bool t = false;
    bool t_1 = false;
#line 273
    lit = (main_Person){0};
    lit.name = str_7;
    lit.age = 30;
    a = lit;
#line 274
    lit_1 = (main_Person){0};
    lit_1.name = str_7;
    lit_1.age = 30;
    b = lit_1;
#line 275
    lit_2 = (main_Person){0};
    lit_2.name = str_8;
    lit_2.age = 30;
    c = lit_2;
#line 276
    n = 0;
#line 277
    t = runtime_stringEqual(ctx, a.name, b.name);
    if (t & (a.age == b.age)) {
#line 278
        n = n + 1;
    }
#line 280
    t_1 = runtime_stringEqual(ctx, a.name, c.name);
    if (!(t_1 & (a.age == c.age))) {
#line 281
        n = n + 2;
    }
#line 283
    return n;
}

#line 286 "../../testdata/cgen/data.vare"
void main_divmod(vr_ctx *ctx, int64_t x, int64_t y, int64_t *result0, int64_t *result1) {
    int64_t t = 0;
    int64_t t_1 = 0;
    if (y == 0) {
        vr_panic(ctx, 1, 0, 0, 0); /* DivideByZero */
    }
    t = vr_div_s64(x, y);
    if (y == 0) {
        vr_panic(ctx, 1, 0, 0, 0); /* DivideByZero */
    }
    t_1 = vr_rem_s64(x, y);
    *result0 = t;
    *result1 = t_1;
    return;
}

#line 288 "../../testdata/cgen/data.vare"
void main_swap(vr_ctx *ctx, int64_t x, int64_t y, int64_t *result0, int64_t *result1) {
    int64_t t = 0;
    int64_t t_1 = 0;
    (void)ctx;
#line 289
    t = y;
    t_1 = x;
    x = t;
    y = t_1;
#line 290
    *result0 = x;
    *result1 = y;
    return;
}

#line 293 "../../testdata/cgen/data.vare"
int64_t main_results(vr_ctx *ctx) {
    int64_t q = 0;
    int64_t r = 0;
    int64_t t = 0;
    int64_t t_1 = 0;
    int64_t a = 0;
    int64_t b = 0;
    int64_t t_2 = 0;
    int64_t t_3 = 0;
#line 294
    main_divmod(ctx, 17, 5, &t, &t_1);
    q = t;
    r = t_1;
#line 295
    main_swap(ctx, q, r, &t_2, &t_3);
    a = t_2;
    b = t_3;
#line 296
    return (a * 10) + b;
}

#line 299 "../../testdata/cgen/data.vare"
void main_named(vr_ctx *ctx, int64_t x, int64_t *result0, int64_t *result1) {
    int64_t double_ = 0;
    int64_t triple = 0;
    (void)ctx;
#line 300
    double_ = x * 2;
#line 301
    triple = x * 3;
#line 302
    *result0 = double_;
    *result1 = triple;
    return;
}

#line 305 "../../testdata/cgen/data.vare"
int64_t main_chain(vr_ctx *ctx) {
    int64_t d = 0;
    int64_t t = 0;
    int64_t t_1 = 0;
    int64_t t_2 = 0;
#line 306
    main_named(ctx, 7, &t_1, &t_2);
    d = t_1;
    t = t_2;
#line 307
    return d + t;
}

#line 310 "../../testdata/cgen/data.vare"
int64_t main_pointers(vr_ctx *ctx) {
    int64_t x = 0;
    int64_t *p = NULL;
    int64_t **pp = NULL;
    int64_t *q = NULL;
    (void)ctx;
#line 311
    x = 5;
#line 312
    p = &x;
#line 313
    pp = &p;
#line 314
    *(*pp) = 6;
#line 315
    *p = (*p) + 1;
#line 316
    q = p;
#line 317
    *q = (*q) * 2;
#line 318
    return x;
}

#line 323 "../../testdata/cgen/data.vare"
int64_t main_hidden(vr_ctx *ctx, int64_t n) {
    main_Point *last = NULL;
    int64_t total = 0;
    int64_t i = 0;
    main_Point *p = NULL;
    main_Point lit = {0};
    main_Point hidden = {0};
    (void)ctx;
#line 324
    last = NULL;
#line 325
    total = 0;
#line 326
    i = 0;
    for (;;) {
        if (!(i < n)) {
            goto L1;
        }
#line 327
        lit = (main_Point){0};
        lit.x = i;
        hidden = lit;
        p = &hidden;
#line 328
        if (last != NULL) {
#line 329
            total = total + (*last).x;
        }
#line 331
        last = p;
#line 326
        i = i + 1;
    }
L1:;
#line 333
    return total;
}

#line 336 "../../testdata/cgen/data.vare"
int64_t main_mark(vr_ctx *ctx, int64_t n) {
    (void)ctx;
#line 337
    main_trace = (main_trace * 10) + n;
#line 338
    return n;
}

#line 341 "../../testdata/cgen/data.vare"
int64_t main_add3(vr_ctx *ctx, int64_t a, int64_t b, int64_t c) {
    (void)ctx;
    return (a + b) + c;
}

#line 344 "../../testdata/cgen/data.vare"
int64_t main_orderOf(vr_ctx *ctx) {
    int64_t t = 0;
    int64_t t_1 = 0;
    int64_t t_2 = 0;
    int64_t t_3 = 0;
    int64_t t_4 = 0;
    (void)t_3;
    (void)t_4;
#line 345
    main_trace = 0;
#line 346
    t = main_mark(ctx, 1);
    t_1 = main_mark(ctx, 2);
    t_2 = main_mark(ctx, 3);
    t_3 = main_add3(ctx, t, t_1, t_2);
    t_4 = main_mark(ctx, 4);
#line 347
    return main_trace;
}

#line 351 "../../testdata/cgen/data.vare"
int64_t main_readFirst(vr_ctx *ctx) {
    int64_t t = 0;
    int64_t t_1 = 0;
#line 352
    main_trace = 5;
#line 353
    t = main_trace;
    t_1 = main_mark(ctx, 1);
    return t + t_1;
}

#line 356 "../../testdata/cgen/data.vare"
int64_t main_assignOrder(vr_ctx *ctx) {
    vr_array_1 arr = {0};
    int64_t i = 0;
    int64_t t = 0;
#line 357
    arr = (vr_array_1){0};
#line 358
    i = 0;
#line 359
    if ((uint64_t)i >= UINT64_C(4)) {
        vr_panic(ctx, 2, i, 4, 0); /* IndexOutOfRange */
    }
    t = i;
    arr.a[t] = 7;
    i = 2;
#line 360
    return (arr.a[0] * 10) + i;
}

#line 30 "../../testdata/cgen/data.vare"
void main_init(vr_ctx *ctx) {
    main_Point lit = {0};
    vr_array_1 lit_1 = {0};
    vr_slice t = {0};
    main_Point lit_2 = {0};
    int64_t t_1 = 0;
    lit = (main_Point){0};
    lit.x = 1;
    lit.y = 1;
    main_unit = lit;
#line 32
    lit_1 = (vr_array_1){0};
    lit_1.a[0] = 2;
    lit_1.a[1] = 3;
    lit_1.a[2] = 5;
    lit_1.a[3] = 7;
    main_hidden_1 = lit_1;
    t.data = (void *)(&main_hidden_1);
    t.len = 4;
    t.cap = 4;
    main_primes = t;
#line 34
    lit_2 = (main_Point){0};
    lit_2.x = 41;
    main_hidden_2 = lit_2;
    main_first = &main_hidden_2;
#line 39
    t_1 = main_start(ctx);
    main_counter = t_1 + 1;
    return;
}
