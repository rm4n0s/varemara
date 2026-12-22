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
typedef struct itab0_1 itab0_1;
typedef struct main_Pair main_Pair;
typedef struct main_Box main_Box;
typedef struct vr_array_1 vr_array_1;
typedef struct itab1_1 itab1_1;
typedef struct vr_array_2 vr_array_2;
typedef struct vr_array_3 vr_array_3;
typedef struct vr_array_4 vr_array_4;
typedef struct vr_array_5 vr_array_5;
typedef int64_t (*vr_fn_1)(vr_ctx *, void *);
typedef vr_string (*vr_fn_2)(vr_ctx *, void *);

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

struct itab0_1 {
    void *iface;
    void *typ;
};
_Static_assert(sizeof(itab0_1) == 16 && _Alignof(itab0_1) == 8 && offsetof(itab0_1, iface) == 0 && offsetof(itab0_1, typ) == 8, "the layout of itab0_1");

struct main_Pair {
    int8_t a;
    vr_string b;
};
_Static_assert(sizeof(main_Pair) == 24 && _Alignof(main_Pair) == 8 && offsetof(main_Pair, a) == 0 && offsetof(main_Pair, b) == 8, "the layout of main_Pair");

struct main_Box {
    vr_string label;
    vr_iface inside;
};
_Static_assert(sizeof(main_Box) == 32 && _Alignof(main_Box) == 8 && offsetof(main_Box, label) == 0 && offsetof(main_Box, inside) == 16, "the layout of main_Box");

struct vr_array_1 { /* [1]ptr */
    void *a[1];
};
_Static_assert(sizeof(vr_array_1) == 8 && _Alignof(vr_array_1) == 8, "the layout of vr_array_1");

struct itab1_1 {
    void *iface;
    void *typ;
    vr_array_1 methods;
};
_Static_assert(sizeof(itab1_1) == 24 && _Alignof(itab1_1) == 8 && offsetof(itab1_1, iface) == 0 && offsetof(itab1_1, typ) == 8 && offsetof(itab1_1, methods) == 16, "the layout of itab1_1");

struct vr_array_2 { /* [17]Interface */
    vr_iface a[17];
};
_Static_assert(sizeof(vr_array_2) == 272 && _Alignof(vr_array_2) == 8, "the layout of vr_array_2");

struct vr_array_3 { /* [2]int8 */
    int8_t a[2];
};
_Static_assert(sizeof(vr_array_3) == 2 && _Alignof(vr_array_3) == 1, "the layout of vr_array_3");

struct vr_array_4 { /* [1]int64 */
    int64_t a[1];
};
_Static_assert(sizeof(vr_array_4) == 8 && _Alignof(vr_array_4) == 8, "the layout of vr_array_4");

struct vr_array_5 { /* [2]ptr */
    void *a[2];
};
_Static_assert(sizeof(vr_array_5) == 16 && _Alignof(vr_array_5) == 8, "the layout of vr_array_5");

/* The runtime ends the program for a mistake that a check found. */
_Noreturn void vr_panic(vr_ctx *ctx, int32_t kind, int64_t a, int64_t b, int64_t c);

/* Functions. */
int64_t main_Rect_Area(vr_ctx *ctx, main_Rect *r);
int64_t main_Square_Area(vr_ctx *ctx, main_Square s);
vr_string main_Square_Name(vr_ctx *ctx, main_Square s);
int64_t main_toInt(vr_ctx *ctx, vr_iface a);
main_Rect *main_toRect(vr_ctx *ctx, vr_iface a);
void main_maybeSquare(vr_ctx *ctx, vr_iface a, int64_t *result0, bool *result1);
vr_iface main_toNamed(vr_ctx *ctx, vr_iface a);
void main_maybeShape(vr_ctx *ctx, vr_iface a, int64_t *result0, bool *result1);
int64_t main_kind(vr_ctx *ctx, vr_iface a);
int64_t main_intOf(vr_ctx *ctx, int64_t i);
int64_t main_rectOf(vr_ctx *ctx, int64_t i);
void main_squareOf(vr_ctx *ctx, int64_t i, int64_t *result0, bool *result1);
bool main_nameOf(vr_ctx *ctx, int64_t i);
void main_shapeOf(vr_ctx *ctx, int64_t i, int64_t *result0, bool *result1);
int64_t main_kindOf(vr_ctx *ctx, int64_t i);
bool main_same(vr_ctx *ctx, int64_t i, int64_t j);
bool main_differ(vr_ctx *ctx, int64_t i, int64_t j);
bool main_isSeven(vr_ctx *ctx, int64_t i);
void main_init(vr_ctx *ctx);
void runtime_panicAssert(vr_ctx *ctx, void *a0, void *a1, int64_t a2);
void *runtime_assertItab(vr_ctx *ctx, void *a0, void *a1, int64_t a2);
void *runtime_convItab(vr_ctx *ctx, void *a0, void *a1);
bool runtime_stringEqual(vr_ctx *ctx, vr_string a0, vr_string a1);
bool runtime_ifaceEqual(vr_ctx *ctx, void *a0, void *a1, void *a2, void *a3);
bool type_2_equal(vr_ctx *ctx, void *a, void *b);
bool type_3_equal(vr_ctx *ctx, void *a, void *b);
bool type_4_equal(vr_ctx *ctx, void *a, void *b);
int64_t main_Rect_Area_iface_1(vr_ctx *ctx, void *data);
bool type_5_equal(vr_ctx *ctx, void *a, void *b);
vr_string main_Square_Name_iface_1(vr_ctx *ctx, void *data);
int64_t main_Square_Area_iface_1(vr_ctx *ctx, void *data);
bool type_6_equal(vr_ctx *ctx, void *a, void *b);
bool type_7_equal(vr_ctx *ctx, void *a, void *b);
bool type_8_equal(vr_ctx *ctx, void *a, void *b);
bool type_10_equal(vr_ctx *ctx, void *a, void *b);
bool type_11_equal(vr_ctx *ctx, void *a, void *b);

/* Constant bytes and variables. */
const uint8_t str_1_data[13] = "interface {}";
const uint8_t str_2_data[4] = "int";
const uint8_t str_3_data[6] = "seven";
const uint8_t str_4_data[7] = "string";
const uint8_t str_5_data[11] = "*main.Rect";
const uint8_t str_6_data[12] = "main.Square";
const uint8_t str_7_data[4] = "one";
const uint8_t str_8_data[10] = "main.Pair";
const uint8_t str_9_data[8] = "float64";
const uint8_t str_10_data[8] = "[2]int8";
const uint8_t str_11_data[6] = "[]int";
const uint8_t str_12_data[4] = "box";
const uint8_t str_13_data[9] = "main.Box";
const uint8_t str_14_data[5] = "int8";
const uint8_t str_15_data[7] = "square";
const uint8_t str_16_data[11] = "main.Named";
const uint8_t str_17_data[11] = "main.Shape";
extern const runtime_Type_1 type_1;
extern const runtime_Type_1 type_2;
extern const runtime_Type_1 type_3;
extern const runtime_Type_1 type_4;
extern const runtime_Type_1 type_5;
extern const runtime_Type_1 type_6;
extern const runtime_Type_1 type_7;
extern const runtime_Type_1 type_8;
extern const runtime_Type_1 type_9;
extern const runtime_Type_1 type_10;
extern const runtime_Type_1 type_11;
extern const runtime_Type_1 type_12;
extern const runtime_Type_1 type_13;
extern const itab1_1 itab_11;
extern const itab1_1 itab_12;
extern const itab1_1 itab_13;
extern const vr_array_1 type_4_itabs;
extern const vr_array_5 type_5_itabs;
main_Rect main_rect = {2, 3};
vr_array_2 main_values = {0};
const runtime_Type_1 type_1 = {{(uint8_t *)str_1_data, 12}, UINT64_C(16), UINT64_C(8), (uint8_t)23, false, NULL, NULL, NULL, {NULL, 0, 0}};
const runtime_Type_1 type_2 = {{(uint8_t *)str_2_data, 3}, UINT64_C(8), UINT64_C(8), (uint8_t)2, false, NULL, NULL, (void *)type_2_equal, {NULL, 0, 0}};
const itab0_1 itab_1 = {(void *)&type_1, (void *)&type_2};
int64_t main_hidden_1 = 0;
const vr_string str_3 = {(uint8_t *)str_3_data, 5};
const runtime_Type_1 type_3 = {{(uint8_t *)str_4_data, 6}, UINT64_C(16), UINT64_C(8), (uint8_t)15, false, NULL, NULL, (void *)type_3_equal, {NULL, 0, 0}};
const itab0_1 itab_2 = {(void *)&type_1, (void *)&type_3};
vr_string main_hidden_2 = {0};
const runtime_Type_1 type_4 = {{(uint8_t *)str_5_data, 10}, UINT64_C(8), UINT64_C(8), (uint8_t)17, true, NULL, NULL, (void *)type_4_equal, {(void *)&type_4_itabs, 1, 1}};
const itab0_1 itab_3 = {(void *)&type_1, (void *)&type_4};
const runtime_Type_1 type_5 = {{(uint8_t *)str_6_data, 11}, UINT64_C(8), UINT64_C(8), (uint8_t)18, true, NULL, NULL, (void *)type_5_equal, {(void *)&type_5_itabs, 2, 2}};
const itab0_1 itab_4 = {(void *)&type_1, (void *)&type_5};
main_Square main_hidden_3 = {0};
const vr_string str_7 = {(uint8_t *)str_7_data, 3};
const runtime_Type_1 type_6 = {{(uint8_t *)str_8_data, 9}, UINT64_C(24), UINT64_C(8), (uint8_t)18, false, NULL, NULL, (void *)type_6_equal, {NULL, 0, 0}};
const itab0_1 itab_5 = {(void *)&type_1, (void *)&type_6};
main_Pair main_hidden_4 = {0};
main_Pair main_hidden_5 = {0};
main_Pair main_hidden_6 = {0};
const runtime_Type_1 type_7 = {{(uint8_t *)str_9_data, 7}, UINT64_C(8), UINT64_C(8), (uint8_t)14, false, NULL, NULL, (void *)type_7_equal, {NULL, 0, 0}};
const itab0_1 itab_6 = {(void *)&type_1, (void *)&type_7};
double main_hidden_7 = 0x0p+00;
const runtime_Type_1 type_8 = {{(uint8_t *)str_10_data, 7}, UINT64_C(2), UINT64_C(1), (uint8_t)19, false, NULL, NULL, (void *)type_8_equal, {NULL, 0, 0}};
const itab0_1 itab_7 = {(void *)&type_1, (void *)&type_8};
vr_array_3 main_hidden_8 = {0};
vr_array_3 main_hidden_9 = {0};
vr_array_4 main_hidden_10 = {0};
const runtime_Type_1 type_9 = {{(uint8_t *)str_11_data, 5}, UINT64_C(24), UINT64_C(8), (uint8_t)20, false, NULL, NULL, NULL, {NULL, 0, 0}};
const itab0_1 itab_8 = {(void *)&type_1, (void *)&type_9};
vr_slice main_hidden_11 = {0};
vr_array_4 main_hidden_12 = {0};
vr_slice main_hidden_13 = {0};
const vr_string str_12 = {(uint8_t *)str_12_data, 3};
main_Square main_hidden_14 = {0};
const runtime_Type_1 type_10 = {{(uint8_t *)str_13_data, 8}, UINT64_C(32), UINT64_C(8), (uint8_t)18, false, NULL, NULL, (void *)type_10_equal, {NULL, 0, 0}};
const itab0_1 itab_9 = {(void *)&type_1, (void *)&type_10};
main_Box main_hidden_15 = {0};
main_Square main_hidden_16 = {0};
main_Box main_hidden_17 = {0};
int64_t main_hidden_18 = 0;
main_Box main_hidden_19 = {0};
const runtime_Type_1 type_11 = {{(uint8_t *)str_14_data, 4}, UINT64_C(1), UINT64_C(1), (uint8_t)3, false, NULL, NULL, (void *)type_11_equal, {NULL, 0, 0}};
const itab0_1 itab_10 = {(void *)&type_1, (void *)&type_11};
int8_t main_hidden_20 = (int8_t)0;
const vr_string str_15 = {(uint8_t *)str_15_data, 6};
const runtime_Type_1 type_12 = {{(uint8_t *)str_16_data, 10}, UINT64_C(16), UINT64_C(8), (uint8_t)23, false, NULL, NULL, NULL, {NULL, 0, 0}};
const runtime_Type_1 type_13 = {{(uint8_t *)str_17_data, 10}, UINT64_C(16), UINT64_C(8), (uint8_t)23, false, NULL, NULL, NULL, {NULL, 0, 0}};
const itab1_1 itab_11 = {(void *)&type_13, (void *)&type_4, {{(void *)main_Rect_Area_iface_1}}};
const itab1_1 itab_12 = {(void *)&type_12, (void *)&type_5, {{(void *)main_Square_Name_iface_1}}};
const itab1_1 itab_13 = {(void *)&type_13, (void *)&type_5, {{(void *)main_Square_Area_iface_1}}};
const vr_array_1 type_4_itabs = {{(void *)&itab_11}};
const vr_array_5 type_5_itabs = {{(void *)&itab_12, (void *)&itab_13}};

#line 17 "../../testdata/cgen/assert.vare"
int64_t main_Rect_Area(vr_ctx *ctx, main_Rect *r) {
    (void)ctx;
#line 17
    return (*r).w * (*r).h;
}

#line 21 "../../testdata/cgen/assert.vare"
int64_t main_Square_Area(vr_ctx *ctx, main_Square s) {
    (void)ctx;
#line 21
    return s.side * s.side;
}

#line 22 "../../testdata/cgen/assert.vare"
vr_string main_Square_Name(vr_ctx *ctx, main_Square s) {
    (void)ctx;
    (void)s;
#line 22
    return str_15;
}

#line 57 "../../testdata/cgen/assert.vare"
int64_t main_toInt(vr_ctx *ctx, vr_iface a) {
    void *t = NULL;
    void *t_1 = NULL;
    void *t_2 = NULL;
    int64_t t_3 = 0;
#line 57
    t = a.tab;
#line 57
    t_1 = a.data;
#line 57
    t_2 = NULL;
#line 57
    if (t != NULL) {
#line 57
        t_2 = *(void **)((uint8_t *)t + 8);
    }
#line 57
    if (!(t_2 == (void *)(&type_2))) {
#line 57
        runtime_panicAssert(ctx, t_2, (void *)(&type_2), 0);
    }
#line 57
    t_3 = *(int64_t *)t_1;
#line 57
    return t_3;
}

#line 59 "../../testdata/cgen/assert.vare"
main_Rect *main_toRect(vr_ctx *ctx, vr_iface a) {
    void *t = NULL;
    void *t_1 = NULL;
    void *t_2 = NULL;
    main_Rect *t_3 = NULL;
#line 59
    t = a.tab;
#line 59
    t_1 = a.data;
#line 59
    t_2 = NULL;
#line 59
    if (t != NULL) {
#line 59
        t_2 = *(void **)((uint8_t *)t + 8);
    }
#line 59
    if (!(t_2 == (void *)(&type_4))) {
#line 59
        runtime_panicAssert(ctx, t_2, (void *)(&type_4), 0);
    }
#line 59
    t_3 = (main_Rect *)t_1;
#line 59
    return t_3;
}

#line 61 "../../testdata/cgen/assert.vare"
void main_maybeSquare(vr_ctx *ctx, vr_iface a, int64_t *result0, bool *result1) {
    main_Square sq = {0};
    bool ok = false;
    void *t = NULL;
    void *t_1 = NULL;
    void *t_2 = NULL;
    main_Square t_3 = {0};
    (void)ctx;
#line 62
    t = a.tab;
#line 62
    t_1 = a.data;
#line 62
    t_2 = NULL;
#line 62
    if (t != NULL) {
#line 62
        t_2 = *(void **)((uint8_t *)t + 8);
    }
#line 62
    t_3 = (main_Square){0};
#line 62
    if (t_2 == (void *)(&type_5)) {
#line 62
        t_3 = *(main_Square *)t_1;
    }
#line 62
    sq = t_3;
#line 62
    ok = t_2 == (void *)(&type_5);
#line 63
    *result0 = sq.side;
#line 63
    *result1 = ok;
#line 63
    return;
}

#line 66 "../../testdata/cgen/assert.vare"
vr_iface main_toNamed(vr_ctx *ctx, vr_iface a) {
    void *t = NULL;
    void *t_1 = NULL;
    vr_iface t_2 = {0};
    void *t_3 = NULL;
#line 66
    t = a.tab;
#line 66
    t_1 = a.data;
#line 66
    t_3 = runtime_assertItab(ctx, (void *)(&type_12), t, 0);
#line 66
    t_2.tab = t_3;
#line 66
    t_2.data = t_1;
#line 66
    return t_2;
}

#line 68 "../../testdata/cgen/assert.vare"
void main_maybeShape(vr_ctx *ctx, vr_iface a, int64_t *result0, bool *result1) {
    vr_iface s = {0};
    bool ok = false;
    void *t = NULL;
    void *t_1 = NULL;
    vr_iface t_2 = {0};
    void *t_3 = NULL;
    void *t_4 = NULL;
    void *t_5 = NULL;
    void *t_6 = NULL;
    int64_t t_7 = 0;
#line 69
    t = a.tab;
#line 69
    t_1 = a.data;
#line 69
    t_3 = runtime_convItab(ctx, (void *)(&type_13), t);
#line 69
    t_2.tab = t_3;
#line 69
    t_2.data = NULL;
#line 69
    if (t_3 != NULL) {
#line 69
        t_2.data = t_1;
    }
#line 69
    s = t_2;
#line 69
    ok = t_3 != NULL;
#line 70
    if (!ok) {
#line 71
        *result0 = -1;
#line 71
        *result1 = s.tab == NULL;
#line 71
        return;
    }
#line 73
    t_4 = s.tab;
#line 73
    t_5 = s.data;
#line 73
    if (t_4 == NULL) {
#line 73
        vr_panic(ctx, 6, 0, 0, 0); /* NilInterface */
    }
#line 73
    t_6 = *(void **)((uint8_t *)t_4 + 16);
#line 73
    t_7 = ((vr_fn_1)t_6)(ctx, t_5);
#line 73
    *result0 = t_7;
#line 73
    *result1 = true;
#line 73
    return;
}

#line 76 "../../testdata/cgen/assert.vare"
int64_t main_kind(vr_ctx *ctx, vr_iface a) {
    vr_iface t = {0};
    void *t_1 = NULL;
    void *t_2 = NULL;
    void *t_3 = NULL;
    int64_t sel = 0;
    void *t_4 = NULL;
    int64_t v = 0;
    vr_string v_1 = {0};
    bool t_5 = false;
    main_Rect *v_2 = NULL;
    vr_iface v_3 = {0};
    void *t_6 = NULL;
    void *t_7 = NULL;
    void *t_8 = NULL;
    vr_string t_9 = {0};
    bool t_10 = false;
    vr_iface v_4 = {0};
    vr_array_3 v_5 = {0};
#line 77
    t = a;
#line 77
    t_1 = t.tab;
#line 77
    t_2 = t.data;
#line 77
    t_3 = NULL;
#line 77
    if (t_1 != NULL) {
#line 77
        t_3 = *(void **)((uint8_t *)t_1 + 8);
    }
#line 77
    sel = 7;
    {
#line 78
        if (t_1 == NULL) {
#line 78
            sel = 0;
#line 78
            goto L1;
        }
#line 80
        if (t_3 == (void *)(&type_2)) {
#line 80
            sel = 1;
#line 80
            goto L1;
        }
#line 82
        if (t_3 == (void *)(&type_3)) {
#line 82
            sel = 2;
#line 82
            goto L1;
        }
#line 87
        if (t_3 == (void *)(&type_4)) {
#line 87
            sel = 3;
#line 87
            goto L1;
        }
#line 89
        t_4 = runtime_convItab(ctx, (void *)(&type_12), t_1);
#line 89
        if (t_4 != NULL) {
#line 89
            sel = 4;
#line 89
            goto L1;
        }
#line 94
        if (t_3 == (void *)(&type_6)) {
#line 94
            sel = 5;
#line 94
            goto L1;
        }
#line 94
        if (t_3 == (void *)(&type_7)) {
#line 94
            sel = 5;
#line 94
            goto L1;
        }
#line 99
        if (t_3 == (void *)(&type_8)) {
#line 99
            sel = 6;
#line 99
            goto L1;
        }
    }
#line 99
L1:;
#line 77
    {
#line 78
        if (sel == 0) {
#line 79
            return 0;
        }
#line 80
        if (sel == 1) {
#line 80
            v = *(int64_t *)t_2;
#line 81
            return v;
        }
#line 82
        if (sel == 2) {
#line 82
            v_1 = *(vr_string *)t_2;
#line 83
            t_5 = runtime_stringEqual(ctx, v_1, str_3);
#line 83
            if (t_5) {
#line 84
                return 77;
            }
#line 86
            return 70;
        }
#line 87
        if (sel == 3) {
#line 87
            v_2 = (main_Rect *)t_2;
#line 88
            return (*v_2).w * 100;
        }
#line 89
        if (sel == 4) {
#line 89
            v_3.tab = t_4;
#line 89
            v_3.data = t_2;
#line 90
            t_6 = v_3.tab;
#line 90
            t_7 = v_3.data;
#line 90
            if (t_6 == NULL) {
#line 90
                vr_panic(ctx, 6, 0, 0, 0); /* NilInterface */
            }
#line 90
            t_8 = *(void **)((uint8_t *)t_6 + 16);
#line 90
            t_9 = ((vr_fn_2)t_8)(ctx, t_7);
#line 90
            t_10 = runtime_stringEqual(ctx, t_9, str_15);
#line 90
            if (t_10) {
#line 91
                return 400;
            }
#line 93
            return 401;
        }
#line 94
        if (sel == 5) {
#line 94
            v_4 = t;
#line 95
            if (v_4.tab == NULL) {
#line 96
                return -1;
            }
#line 98
            return 500;
        }
#line 99
        if (sel == 6) {
#line 99
            v_5 = *(vr_array_3 *)t_2;
#line 100
            return (int64_t)v_5.a[0] + (int64_t)v_5.a[1];
        }
#line 101
        if (sel == 7) {
#line 102
            return 900;
        }
    }
#line 104
    vr_panic(ctx, 5, 0, 0, 0); /* Unreachable */
}

#line 106 "../../testdata/cgen/assert.vare"
int64_t main_intOf(vr_ctx *ctx, int64_t i) {
    int64_t t = 0;
#line 106
    if ((uint64_t)i >= UINT64_C(17)) {
#line 106
        vr_panic(ctx, 2, i, 17, 0); /* IndexOutOfRange */
    }
#line 106
    t = main_toInt(ctx, main_values.a[i]);
#line 106
    return t;
}

#line 108 "../../testdata/cgen/assert.vare"
int64_t main_rectOf(vr_ctx *ctx, int64_t i) {
    main_Rect *t = NULL;
#line 108
    if ((uint64_t)i >= UINT64_C(17)) {
#line 108
        vr_panic(ctx, 2, i, 17, 0); /* IndexOutOfRange */
    }
#line 108
    t = main_toRect(ctx, main_values.a[i]);
#line 108
    return (*t).h;
}

#line 110 "../../testdata/cgen/assert.vare"
void main_squareOf(vr_ctx *ctx, int64_t i, int64_t *result0, bool *result1) {
    int64_t t = 0;
    bool t_1 = false;
#line 110
    if ((uint64_t)i >= UINT64_C(17)) {
#line 110
        vr_panic(ctx, 2, i, 17, 0); /* IndexOutOfRange */
    }
#line 110
    main_maybeSquare(ctx, main_values.a[i], &t, &t_1);
#line 110
    *result0 = t;
#line 110
    *result1 = t_1;
#line 110
    return;
}

#line 112 "../../testdata/cgen/assert.vare"
bool main_nameOf(vr_ctx *ctx, int64_t i) {
    vr_iface t = {0};
    void *t_1 = NULL;
    void *t_2 = NULL;
    void *t_3 = NULL;
    vr_string t_4 = {0};
    bool t_5 = false;
#line 112
    if ((uint64_t)i >= UINT64_C(17)) {
#line 112
        vr_panic(ctx, 2, i, 17, 0); /* IndexOutOfRange */
    }
#line 112
    t = main_toNamed(ctx, main_values.a[i]);
#line 112
    t_1 = t.tab;
#line 112
    t_2 = t.data;
#line 112
    if (t_1 == NULL) {
#line 112
        vr_panic(ctx, 6, 0, 0, 0); /* NilInterface */
    }
#line 112
    t_3 = *(void **)((uint8_t *)t_1 + 16);
#line 112
    t_4 = ((vr_fn_2)t_3)(ctx, t_2);
#line 112
    t_5 = runtime_stringEqual(ctx, t_4, str_15);
#line 112
    return t_5;
}

#line 114 "../../testdata/cgen/assert.vare"
void main_shapeOf(vr_ctx *ctx, int64_t i, int64_t *result0, bool *result1) {
    int64_t t = 0;
    bool t_1 = false;
#line 114
    if ((uint64_t)i >= UINT64_C(17)) {
#line 114
        vr_panic(ctx, 2, i, 17, 0); /* IndexOutOfRange */
    }
#line 114
    main_maybeShape(ctx, main_values.a[i], &t, &t_1);
#line 114
    *result0 = t;
#line 114
    *result1 = t_1;
#line 114
    return;
}

#line 116 "../../testdata/cgen/assert.vare"
int64_t main_kindOf(vr_ctx *ctx, int64_t i) {
    int64_t t = 0;
#line 116
    if ((uint64_t)i >= UINT64_C(17)) {
#line 116
        vr_panic(ctx, 2, i, 17, 0); /* IndexOutOfRange */
    }
#line 116
    t = main_kind(ctx, main_values.a[i]);
#line 116
    return t;
}

#line 118 "../../testdata/cgen/assert.vare"
bool main_same(vr_ctx *ctx, int64_t i, int64_t j) {
    bool t = false;
#line 118
    if ((uint64_t)i >= UINT64_C(17)) {
#line 118
        vr_panic(ctx, 2, i, 17, 0); /* IndexOutOfRange */
    }
#line 118
    if ((uint64_t)j >= UINT64_C(17)) {
#line 118
        vr_panic(ctx, 2, j, 17, 0); /* IndexOutOfRange */
    }
#line 118
    t = runtime_ifaceEqual(ctx, main_values.a[i].tab, main_values.a[i].data, main_values.a[j].tab, main_values.a[j].data);
#line 118
    return t;
}

#line 120 "../../testdata/cgen/assert.vare"
bool main_differ(vr_ctx *ctx, int64_t i, int64_t j) {
    bool t = false;
#line 120
    if ((uint64_t)i >= UINT64_C(17)) {
#line 120
        vr_panic(ctx, 2, i, 17, 0); /* IndexOutOfRange */
    }
#line 120
    if ((uint64_t)j >= UINT64_C(17)) {
#line 120
        vr_panic(ctx, 2, j, 17, 0); /* IndexOutOfRange */
    }
#line 120
    t = runtime_ifaceEqual(ctx, main_values.a[i].tab, main_values.a[i].data, main_values.a[j].tab, main_values.a[j].data);
#line 120
    return !t;
}

#line 122 "../../testdata/cgen/assert.vare"
bool main_isSeven(vr_ctx *ctx, int64_t i) {
    vr_iface t = {0};
    int64_t hidden = 0;
    bool t_1 = false;
#line 122
    if ((uint64_t)i >= UINT64_C(17)) {
#line 122
        vr_panic(ctx, 2, i, 17, 0); /* IndexOutOfRange */
    }
#line 122
    hidden = 7;
#line 122
    t.tab = (void *)(&itab_1);
#line 122
    t.data = (void *)(&hidden);
#line 122
    t_1 = runtime_ifaceEqual(ctx, main_values.a[i].tab, main_values.a[i].data, t.tab, t.data);
#line 122
    return t_1;
}

#line 34 "../../testdata/cgen/assert.vare"
void main_init(vr_ctx *ctx) {
    vr_array_2 lit = {0};
    vr_iface t = {0};
    vr_iface t_1 = {0};
    vr_iface t_2 = {0};
    main_Square lit_1 = {0};
    vr_iface t_3 = {0};
    main_Pair lit_2 = {0};
    vr_iface t_4 = {0};
    main_Pair lit_3 = {0};
    vr_iface t_5 = {0};
    main_Pair lit_4 = {0};
    vr_iface t_6 = {0};
    vr_iface t_7 = {0};
    vr_array_3 lit_5 = {0};
    vr_iface t_8 = {0};
    vr_array_3 lit_6 = {0};
    vr_iface t_9 = {0};
    vr_array_4 lit_7 = {0};
    vr_slice t_10 = {0};
    vr_iface t_11 = {0};
    vr_array_4 lit_8 = {0};
    vr_slice t_12 = {0};
    vr_iface t_13 = {0};
    main_Box lit_9 = {0};
    main_Square lit_10 = {0};
    vr_iface t_14 = {0};
    vr_iface t_15 = {0};
    main_Box lit_11 = {0};
    main_Square lit_12 = {0};
    vr_iface t_16 = {0};
    vr_iface t_17 = {0};
    main_Box lit_13 = {0};
    vr_iface t_18 = {0};
    vr_iface t_19 = {0};
    vr_iface t_20 = {0};
    (void)ctx;
#line 37
    lit = (vr_array_2){0};
#line 37
    lit.a[0] = (vr_iface){0};
#line 37
    main_hidden_1 = 7;
#line 37
    t.tab = (void *)(&itab_1);
#line 37
    t.data = (void *)(&main_hidden_1);
#line 37
    lit.a[1] = t;
#line 37
    main_hidden_2 = str_3;
#line 37
    t_1.tab = (void *)(&itab_2);
#line 37
    t_1.data = (void *)(&main_hidden_2);
#line 37
    lit.a[2] = t_1;
#line 37
    t_2.tab = (void *)(&itab_3);
#line 37
    t_2.data = (void *)(&main_rect);
#line 37
    lit.a[3] = t_2;
#line 37
    lit_1 = (main_Square){0};
#line 37
    lit_1.side = 4;
#line 37
    main_hidden_3 = lit_1;
#line 37
    t_3.tab = (void *)(&itab_4);
#line 37
    t_3.data = (void *)(&main_hidden_3);
#line 37
    lit.a[4] = t_3;
#line 37
    lit_2 = (main_Pair){0};
#line 37
    lit_2.a = (int8_t)1;
#line 37
    lit_2.b = str_7;
#line 37
    main_hidden_4 = lit_2;
#line 37
    t_4.tab = (void *)(&itab_5);
#line 37
    t_4.data = (void *)(&main_hidden_4);
#line 37
    lit.a[5] = t_4;
#line 37
    lit_3 = (main_Pair){0};
#line 37
    lit_3.a = (int8_t)1;
#line 37
    lit_3.b = str_7;
#line 37
    main_hidden_5 = lit_3;
#line 37
    t_5.tab = (void *)(&itab_5);
#line 37
    t_5.data = (void *)(&main_hidden_5);
#line 37
    lit.a[6] = t_5;
#line 37
    lit_4 = (main_Pair){0};
#line 37
    lit_4.a = (int8_t)2;
#line 37
    lit_4.b = str_7;
#line 37
    main_hidden_6 = lit_4;
#line 37
    t_6.tab = (void *)(&itab_5);
#line 37
    t_6.data = (void *)(&main_hidden_6);
#line 37
    lit.a[7] = t_6;
#line 37
    main_hidden_7 = 0x1.8p+00;
#line 37
    t_7.tab = (void *)(&itab_6);
#line 37
    t_7.data = (void *)(&main_hidden_7);
#line 37
    lit.a[8] = t_7;
#line 37
    lit_5 = (vr_array_3){0};
#line 37
    lit_5.a[0] = (int8_t)1;
#line 37
    lit_5.a[1] = (int8_t)2;
#line 37
    main_hidden_8 = lit_5;
#line 37
    t_8.tab = (void *)(&itab_7);
#line 37
    t_8.data = (void *)(&main_hidden_8);
#line 37
    lit.a[9] = t_8;
#line 37
    lit_6 = (vr_array_3){0};
#line 37
    lit_6.a[0] = (int8_t)1;
#line 37
    lit_6.a[1] = (int8_t)3;
#line 37
    main_hidden_9 = lit_6;
#line 37
    t_9.tab = (void *)(&itab_7);
#line 37
    t_9.data = (void *)(&main_hidden_9);
#line 37
    lit.a[10] = t_9;
#line 37
    lit_7 = (vr_array_4){0};
#line 37
    lit_7.a[0] = 1;
#line 37
    main_hidden_10 = lit_7;
#line 37
    t_10.data = (void *)(&main_hidden_10);
#line 37
    t_10.len = 1;
#line 37
    t_10.cap = 1;
#line 37
    main_hidden_11 = t_10;
#line 37
    t_11.tab = (void *)(&itab_8);
#line 37
    t_11.data = (void *)(&main_hidden_11);
#line 37
    lit.a[11] = t_11;
#line 37
    lit_8 = (vr_array_4){0};
#line 37
    lit_8.a[0] = 1;
#line 37
    main_hidden_12 = lit_8;
#line 37
    t_12.data = (void *)(&main_hidden_12);
#line 37
    t_12.len = 1;
#line 37
    t_12.cap = 1;
#line 37
    main_hidden_13 = t_12;
#line 37
    t_13.tab = (void *)(&itab_8);
#line 37
    t_13.data = (void *)(&main_hidden_13);
#line 37
    lit.a[12] = t_13;
#line 37
    lit_9 = (main_Box){0};
#line 37
    lit_9.label = str_12;
#line 37
    lit_10 = (main_Square){0};
#line 37
    lit_10.side = 4;
#line 37
    main_hidden_14 = lit_10;
#line 37
    t_14.tab = (void *)(&itab_4);
#line 37
    t_14.data = (void *)(&main_hidden_14);
#line 37
    lit_9.inside = t_14;
#line 37
    main_hidden_15 = lit_9;
#line 37
    t_15.tab = (void *)(&itab_9);
#line 37
    t_15.data = (void *)(&main_hidden_15);
#line 37
    lit.a[13] = t_15;
#line 37
    lit_11 = (main_Box){0};
#line 37
    lit_11.label = str_12;
#line 37
    lit_12 = (main_Square){0};
#line 37
    lit_12.side = 4;
#line 37
    main_hidden_16 = lit_12;
#line 37
    t_16.tab = (void *)(&itab_4);
#line 37
    t_16.data = (void *)(&main_hidden_16);
#line 37
    lit_11.inside = t_16;
#line 37
    main_hidden_17 = lit_11;
#line 37
    t_17.tab = (void *)(&itab_9);
#line 37
    t_17.data = (void *)(&main_hidden_17);
#line 37
    lit.a[14] = t_17;
#line 37
    lit_13 = (main_Box){0};
#line 37
    lit_13.label = str_12;
#line 37
    main_hidden_18 = 4;
#line 37
    t_18.tab = (void *)(&itab_1);
#line 37
    t_18.data = (void *)(&main_hidden_18);
#line 37
    lit_13.inside = t_18;
#line 37
    main_hidden_19 = lit_13;
#line 37
    t_19.tab = (void *)(&itab_9);
#line 37
    t_19.data = (void *)(&main_hidden_19);
#line 37
    lit.a[15] = t_19;
#line 37
    main_hidden_20 = (int8_t)7;
#line 37
    t_20.tab = (void *)(&itab_10);
#line 37
    t_20.data = (void *)(&main_hidden_20);
#line 37
    lit.a[16] = t_20;
#line 37
    main_values = lit;
#line 37
    return;
}

bool type_2_equal(vr_ctx *ctx, void *a, void *b) {
    (void)ctx;
    return (*(int64_t *)a) == (*(int64_t *)b);
}

bool type_3_equal(vr_ctx *ctx, void *a, void *b) {
    bool t = false;
    t = runtime_stringEqual(ctx, *(vr_string *)a, *(vr_string *)b);
    return t;
}

bool type_4_equal(vr_ctx *ctx, void *a, void *b) {
    (void)ctx;
    return (*(main_Rect **)a) == (*(main_Rect **)b);
}

#line 17 "../../testdata/cgen/assert.vare"
int64_t main_Rect_Area_iface_1(vr_ctx *ctx, void *data) {
    int64_t result = 0;
#line 17
    result = main_Rect_Area(ctx, (main_Rect *)data);
#line 17
    return result;
}

bool type_5_equal(vr_ctx *ctx, void *a, void *b) {
    (void)ctx;
    return (*(main_Square *)a).side == (*(main_Square *)b).side;
}

#line 22 "../../testdata/cgen/assert.vare"
vr_string main_Square_Name_iface_1(vr_ctx *ctx, void *data) {
    vr_string result = {0};
#line 22
    result = main_Square_Name(ctx, *(main_Square *)data);
#line 22
    return result;
}

#line 21 "../../testdata/cgen/assert.vare"
int64_t main_Square_Area_iface_1(vr_ctx *ctx, void *data) {
    int64_t result = 0;
#line 21
    result = main_Square_Area(ctx, *(main_Square *)data);
#line 21
    return result;
}

bool type_6_equal(vr_ctx *ctx, void *a, void *b) {
    bool t = false;
    t = runtime_stringEqual(ctx, (*(main_Pair *)a).b, (*(main_Pair *)b).b);
    return ((*(main_Pair *)a).a == (*(main_Pair *)b).a) & t;
}

bool type_7_equal(vr_ctx *ctx, void *a, void *b) {
    (void)ctx;
    return (*(double *)a) == (*(double *)b);
}

bool type_8_equal(vr_ctx *ctx, void *a, void *b) {
    bool eq = false;
    int64_t i = 0;
    (void)ctx;
    eq = true;
    i = 0;
    for (;;) {
        if (i >= 2) {
            goto L1;
        }
        if (!((*(vr_array_3 *)a).a[i] == (*(vr_array_3 *)b).a[i])) {
            eq = false;
            goto L1;
        }
        i = i + 1;
    }
L1:;
    return eq;
}

bool type_10_equal(vr_ctx *ctx, void *a, void *b) {
    bool eq = false;
    bool t = false;
    bool t_1 = false;
    eq = true;
    {
        t = runtime_stringEqual(ctx, (*(main_Box *)a).label, (*(main_Box *)b).label);
        if (!t) {
            eq = false;
            goto L1;
        }
        t_1 = runtime_ifaceEqual(ctx, (*(main_Box *)a).inside.tab, (*(main_Box *)a).inside.data, (*(main_Box *)b).inside.tab, (*(main_Box *)b).inside.data);
        if (!t_1) {
            eq = false;
            goto L1;
        }
    }
L1:;
    return eq;
}

bool type_11_equal(vr_ctx *ctx, void *a, void *b) {
    (void)ctx;
    return (*(int8_t *)a) == (*(int8_t *)b);
}
