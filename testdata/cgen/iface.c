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
typedef struct main_Rect main_Rect;
typedef struct main_Square main_Square;
typedef struct runtime_Type_1 runtime_Type_1;
typedef struct vr_array_1 vr_array_1;
typedef struct itab2_1 itab2_1;
typedef int64_t (*vr_fn_1)(vr_ctx *, void *);
typedef void (*vr_fn_2)(vr_ctx *, void *, int64_t, int64_t *, bool *);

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

struct main_Rect {
    int64_t w;
    int64_t h;
};
_Static_assert(sizeof(main_Rect) == 16 && _Alignof(main_Rect) == 8 && offsetof(main_Rect, w) == 0 && offsetof(main_Rect, h) == 8, "the layout of main_Rect");

struct main_Square {
    int64_t side;
};
_Static_assert(sizeof(main_Square) == 8 && _Alignof(main_Square) == 8 && offsetof(main_Square, side) == 0, "the layout of main_Square");

struct runtime_Type_1 {
    vr_string Name;
    uint64_t Size;
    uint64_t Align;
    uint8_t Kind;
    bool Methods;
    void *Shape;
    void *Hash;
    void *Equal;
    vr_slice Itabs;
};
_Static_assert(sizeof(runtime_Type_1) == 88 && _Alignof(runtime_Type_1) == 8 && offsetof(runtime_Type_1, Name) == 0 && offsetof(runtime_Type_1, Size) == 16 && offsetof(runtime_Type_1, Align) == 24 && offsetof(runtime_Type_1, Kind) == 32 && offsetof(runtime_Type_1, Methods) == 33 && offsetof(runtime_Type_1, Shape) == 40 && offsetof(runtime_Type_1, Hash) == 48 && offsetof(runtime_Type_1, Equal) == 56 && offsetof(runtime_Type_1, Itabs) == 64, "the layout of runtime_Type_1");

struct vr_array_1 { /* [2]ptr */
    void *a[2];
};
_Static_assert(sizeof(vr_array_1) == 16 && _Alignof(vr_array_1) == 8, "the layout of vr_array_1");

struct itab2_1 {
    void *iface;
    void *typ;
    vr_array_1 methods;
};
_Static_assert(sizeof(itab2_1) == 32 && _Alignof(itab2_1) == 8 && offsetof(itab2_1, iface) == 0 && offsetof(itab2_1, typ) == 8 && offsetof(itab2_1, methods) == 16, "the layout of itab2_1");

/* The runtime ends the program for a mistake that a check found. */
_Noreturn void vr_panic(vr_ctx *ctx, int32_t kind, int64_t a, int64_t b, int64_t c);

/* Functions. */
int64_t main_Rect_Area(vr_ctx *ctx, main_Rect r);
void main_Rect_Scale(vr_ctx *ctx, main_Rect r, int64_t by, int64_t *result0, bool *result1);
int64_t main_Square_Area(vr_ctx *ctx, main_Square *s);
void main_Square_Scale(vr_ctx *ctx, main_Square *s, int64_t by, int64_t *result0, bool *result1);
int64_t main_Unit_Area(vr_ctx *ctx, int8_t u);
void main_Unit_Scale(vr_ctx *ctx, int8_t u, int64_t by, int64_t *result0, bool *result1);
int64_t main_area(vr_ctx *ctx, vr_iface s);
int64_t main_scaled(vr_ctx *ctx, vr_iface s, int64_t by);
int64_t main_ofRect(vr_ctx *ctx, int64_t w, int64_t h);
int64_t main_ofSquare(vr_ctx *ctx, main_Square *sq);
int64_t main_ofUnit(vr_ctx *ctx, int8_t u);
int64_t main_ofNothing(vr_ctx *ctx);
bool main_isNil(vr_ctx *ctx, vr_iface s);
bool main_nothing(vr_ctx *ctx);
int64_t main_ofKept(vr_ctx *ctx);
int64_t main_Rect_Area_iface_1(vr_ctx *ctx, void *data);
void main_Rect_Scale_iface_1(vr_ctx *ctx, void *data, int64_t a0, int64_t *a1, bool *a2);
void main_init(vr_ctx *ctx);
int64_t main_Square_Area_iface_1(vr_ctx *ctx, void *data);
void main_Square_Scale_iface_1(vr_ctx *ctx, void *data, int64_t a0, int64_t *a1, bool *a2);
int64_t main_Unit_Area_iface_1(vr_ctx *ctx, void *data);
void main_Unit_Scale_iface_1(vr_ctx *ctx, void *data, int64_t a0, int64_t *a1, bool *a2);

/* Constant bytes and variables. */
const uint8_t str_1_data[11] = "main.Shape";
const uint8_t str_2_data[10] = "main.Rect";
const uint8_t str_3_data[13] = "*main.Square";
const uint8_t str_4_data[10] = "main.Unit";
extern const runtime_Type_1 type_1;
extern const runtime_Type_1 type_2;
extern const runtime_Type_1 type_3;
extern const runtime_Type_1 type_4;
vr_iface main_kept = {0};
const runtime_Type_1 type_1 = {{(uint8_t *)str_1_data, 10}, UINT64_C(16), UINT64_C(8), (uint8_t)23, false, NULL, NULL, NULL, {NULL, 0, 0}};
const runtime_Type_1 type_2 = {{(uint8_t *)str_2_data, 9}, UINT64_C(16), UINT64_C(8), (uint8_t)18, false, NULL, NULL, NULL, {NULL, 0, 0}};
const itab2_1 itab_1 = {(void *)&type_1, (void *)&type_2, {{(void *)main_Rect_Area_iface_1, (void *)main_Rect_Scale_iface_1}}};
main_Rect main_hidden_1 = {0};
const runtime_Type_1 type_3 = {{(uint8_t *)str_3_data, 12}, UINT64_C(8), UINT64_C(8), (uint8_t)17, false, NULL, NULL, NULL, {NULL, 0, 0}};
const itab2_1 itab_2 = {(void *)&type_1, (void *)&type_3, {{(void *)main_Square_Area_iface_1, (void *)main_Square_Scale_iface_1}}};
const runtime_Type_1 type_4 = {{(uint8_t *)str_4_data, 9}, UINT64_C(1), UINT64_C(1), (uint8_t)3, false, NULL, NULL, NULL, {NULL, 0, 0}};
const itab2_1 itab_3 = {(void *)&type_1, (void *)&type_4, {{(void *)main_Unit_Area_iface_1, (void *)main_Unit_Scale_iface_1}}};

#line 13 "../../testdata/cgen/iface.vare"
int64_t main_Rect_Area(vr_ctx *ctx, main_Rect r) {
    (void)ctx;
#line 13
    return r.w * r.h;
}

#line 15 "../../testdata/cgen/iface.vare"
void main_Rect_Scale(vr_ctx *ctx, main_Rect r, int64_t by, int64_t *result0, bool *result1) {
    (void)ctx;
#line 15
    *result0 = (r.w * r.h) * by;
#line 15
    *result1 = by > 1;
#line 15
    return;
}

#line 19 "../../testdata/cgen/iface.vare"
int64_t main_Square_Area(vr_ctx *ctx, main_Square *s) {
    (void)ctx;
#line 19
    return (*s).side * (*s).side;
}

#line 21 "../../testdata/cgen/iface.vare"
void main_Square_Scale(vr_ctx *ctx, main_Square *s, int64_t by, int64_t *result0, bool *result1) {
    (void)ctx;
#line 22
    (*s).side = (*s).side * by;
#line 23
    *result0 = (*s).side;
#line 23
    *result1 = false;
#line 23
    return;
}

#line 28 "../../testdata/cgen/iface.vare"
int64_t main_Unit_Area(vr_ctx *ctx, int8_t u) {
    (void)ctx;
#line 28
    return (int64_t)u;
}

#line 30 "../../testdata/cgen/iface.vare"
void main_Unit_Scale(vr_ctx *ctx, int8_t u, int64_t by, int64_t *result0, bool *result1) {
    (void)ctx;
#line 30
    *result0 = (int64_t)u * by;
#line 30
    *result1 = true;
#line 30
    return;
}

#line 32 "../../testdata/cgen/iface.vare"
int64_t main_area(vr_ctx *ctx, vr_iface s) {
    void *t = NULL;
    void *t_1 = NULL;
    void *t_2 = NULL;
    int64_t t_3 = 0;
#line 32
    t = s.tab;
#line 32
    t_1 = s.data;
#line 32
    if (t == NULL) {
#line 32
        vr_panic(ctx, 6, 0, 0, 0); /* NilInterface */
    }
#line 32
    t_2 = *(void **)((uint8_t *)t + 16);
#line 32
    t_3 = ((vr_fn_1)t_2)(ctx, t_1);
#line 32
    return t_3;
}

#line 34 "../../testdata/cgen/iface.vare"
int64_t main_scaled(vr_ctx *ctx, vr_iface s, int64_t by) {
    int64_t n = 0;
    bool big = false;
    void *t = NULL;
    void *t_1 = NULL;
    void *t_2 = NULL;
    int64_t t_3 = 0;
    bool t_4 = false;
#line 35
    t = s.tab;
#line 35
    t_1 = s.data;
#line 35
    if (t == NULL) {
#line 35
        vr_panic(ctx, 6, 0, 0, 0); /* NilInterface */
    }
#line 35
    t_2 = *(void **)((uint8_t *)t + 24);
#line 35
    ((vr_fn_2)t_2)(ctx, t_1, by, &t_3, &t_4);
#line 35
    n = t_3;
#line 35
    big = t_4;
#line 36
    if (big) {
#line 37
        return -n;
    }
#line 39
    return n;
}

#line 42 "../../testdata/cgen/iface.vare"
int64_t main_ofRect(vr_ctx *ctx, int64_t w, int64_t h) {
    main_Rect lit = {0};
    vr_iface t = {0};
    main_Rect hidden = {0};
    int64_t t_1 = 0;
#line 42
    lit = (main_Rect){0};
#line 42
    lit.w = w;
#line 42
    lit.h = h;
#line 42
    hidden = lit;
#line 42
    t.tab = (void *)(&itab_1);
#line 42
    t.data = (void *)(&hidden);
#line 42
    t_1 = main_area(ctx, t);
#line 42
    return t_1;
}

#line 44 "../../testdata/cgen/iface.vare"
int64_t main_ofSquare(vr_ctx *ctx, main_Square *sq) {
    vr_iface t = {0};
    int64_t t_1 = 0;
    vr_iface t_2 = {0};
    int64_t t_3 = 0;
#line 44
    t.tab = (void *)(&itab_2);
#line 44
    t.data = (void *)sq;
#line 44
    t_1 = main_area(ctx, t);
#line 44
    t_2.tab = (void *)(&itab_2);
#line 44
    t_2.data = (void *)sq;
#line 44
    t_3 = main_scaled(ctx, t_2, 2);
#line 44
    return t_1 + t_3;
}

#line 46 "../../testdata/cgen/iface.vare"
int64_t main_ofUnit(vr_ctx *ctx, int8_t u) {
    vr_iface t = {0};
    int8_t hidden = 0;
    int64_t t_1 = 0;
    vr_iface t_2 = {0};
    int8_t hidden_1 = 0;
    int64_t t_3 = 0;
#line 46
    hidden = u;
#line 46
    t.tab = (void *)(&itab_3);
#line 46
    t.data = (void *)(&hidden);
#line 46
    t_1 = main_area(ctx, t);
#line 46
    hidden_1 = u;
#line 46
    t_2.tab = (void *)(&itab_3);
#line 46
    t_2.data = (void *)(&hidden_1);
#line 46
    t_3 = main_scaled(ctx, t_2, 3);
#line 46
    return t_1 + t_3;
}

#line 48 "../../testdata/cgen/iface.vare"
int64_t main_ofNothing(vr_ctx *ctx) {
    int64_t t = 0;
#line 48
    t = main_area(ctx, (vr_iface){0});
#line 48
    return t;
}

#line 50 "../../testdata/cgen/iface.vare"
bool main_isNil(vr_ctx *ctx, vr_iface s) {
    (void)ctx;
#line 50
    return s.tab == NULL;
}

#line 52 "../../testdata/cgen/iface.vare"
bool main_nothing(vr_ctx *ctx) {
    vr_iface s = {0};
    bool t = false;
    bool t_1 = false;
    vr_iface t_2 = {0};
    int8_t hidden = 0;
    bool t_3 = false;
#line 53
    s = (vr_iface){0};
#line 54
    t_1 = main_isNil(ctx, s);
#line 54
    t = t_1;
#line 54
    if (t) {
#line 54
        hidden = (int8_t)0;
#line 54
        t_2.tab = (void *)(&itab_3);
#line 54
        t_2.data = (void *)(&hidden);
#line 54
        t_3 = main_isNil(ctx, t_2);
#line 54
        t = !t_3;
    }
#line 54
    return t;
}

#line 59 "../../testdata/cgen/iface.vare"
int64_t main_ofKept(vr_ctx *ctx) {
    int64_t t = 0;
#line 59
    t = main_scaled(ctx, main_kept, 2);
#line 59
    return t;
}

#line 13 "../../testdata/cgen/iface.vare"
int64_t main_Rect_Area_iface_1(vr_ctx *ctx, void *data) {
    int64_t result = 0;
#line 13
    result = main_Rect_Area(ctx, *(main_Rect *)data);
#line 13
    return result;
}

#line 15 "../../testdata/cgen/iface.vare"
void main_Rect_Scale_iface_1(vr_ctx *ctx, void *data, int64_t a0, int64_t *a1, bool *a2) {
#line 15
    main_Rect_Scale(ctx, *(main_Rect *)data, a0, a1, a2);
#line 15
    return;
}

#line 57 "../../testdata/cgen/iface.vare"
void main_init(vr_ctx *ctx) {
    main_Rect lit = {0};
    vr_iface t = {0};
    (void)ctx;
#line 57
    lit = (main_Rect){0};
#line 57
    lit.w = 3;
#line 57
    lit.h = 4;
#line 57
    main_hidden_1 = lit;
#line 57
    t.tab = (void *)(&itab_1);
#line 57
    t.data = (void *)(&main_hidden_1);
#line 57
    main_kept = t;
#line 57
    return;
}

#line 19 "../../testdata/cgen/iface.vare"
int64_t main_Square_Area_iface_1(vr_ctx *ctx, void *data) {
    int64_t result = 0;
#line 19
    result = main_Square_Area(ctx, (main_Square *)data);
#line 19
    return result;
}

#line 21 "../../testdata/cgen/iface.vare"
void main_Square_Scale_iface_1(vr_ctx *ctx, void *data, int64_t a0, int64_t *a1, bool *a2) {
#line 21
    main_Square_Scale(ctx, (main_Square *)data, a0, a1, a2);
#line 21
    return;
}

#line 28 "../../testdata/cgen/iface.vare"
int64_t main_Unit_Area_iface_1(vr_ctx *ctx, void *data) {
    int64_t result = 0;
#line 28
    result = main_Unit_Area(ctx, *(int8_t *)data);
#line 28
    return result;
}

#line 30 "../../testdata/cgen/iface.vare"
void main_Unit_Scale_iface_1(vr_ctx *ctx, void *data, int64_t a0, int64_t *a1, bool *a2) {
#line 30
    main_Unit_Scale(ctx, *(int8_t *)data, a0, a1, a2);
#line 30
    return;
}
