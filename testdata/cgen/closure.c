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
typedef struct main_Counter main_Counter;
typedef struct main_counting_func1_env main_counting_func1_env;
typedef struct main_scaled_func1_env main_scaled_func1_env;
typedef struct main_nested_func1_env main_nested_func1_env;
typedef struct main_nested_func2_env main_nested_func2_env;
typedef struct main_Counter_add_bound_env main_Counter_add_bound_env;
typedef struct main_Counter_get_bound_env main_Counter_get_bound_env;
typedef struct runtime_Type_1 runtime_Type_1;
typedef struct vr_array_1 vr_array_1;
typedef struct itab1_1 itab1_1;
typedef struct main_Getter_get_bound_env main_Getter_get_bound_env;
typedef struct vr_array_2 vr_array_2;
typedef int64_t (*vr_fn_1)(vr_ctx *, void *, int64_t);
typedef void (*vr_fn_2)(vr_ctx *, void *, int64_t, int64_t, int64_t *, int64_t *);
typedef vr_func (*vr_fn_3)(vr_ctx *, void *, int64_t);
typedef int64_t (*vr_fn_4)(vr_ctx *, void *);
typedef int64_t (*vr_fn_5)(vr_ctx *, void *, main_Counter *, int64_t);
typedef int64_t (*vr_fn_6)(vr_ctx *, void *, main_Counter);
typedef int64_t (*vr_fn_7)(vr_ctx *, void *, vr_iface);
typedef void (*vr_fn_8)(vr_ctx *, void *);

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

struct main_Counter {
    int64_t n;
};
_Static_assert(sizeof(main_Counter) == 8 && _Alignof(main_Counter) == 8 && offsetof(main_Counter, n) == 0, "the layout of main_Counter");

struct main_counting_func1_env {
    void *vars;
    int64_t *p0;
};
_Static_assert(sizeof(main_counting_func1_env) == 16 && _Alignof(main_counting_func1_env) == 8 && offsetof(main_counting_func1_env, vars) == 0 && offsetof(main_counting_func1_env, p0) == 8, "the layout of main_counting_func1_env");

struct main_scaled_func1_env {
    void *vars;
    int64_t *p0;
};
_Static_assert(sizeof(main_scaled_func1_env) == 16 && _Alignof(main_scaled_func1_env) == 8 && offsetof(main_scaled_func1_env, vars) == 0 && offsetof(main_scaled_func1_env, p0) == 8, "the layout of main_scaled_func1_env");

struct main_nested_func1_env {
    void *vars;
    int64_t *p0;
    void *e0;
};
_Static_assert(sizeof(main_nested_func1_env) == 24 && _Alignof(main_nested_func1_env) == 8 && offsetof(main_nested_func1_env, vars) == 0 && offsetof(main_nested_func1_env, p0) == 8 && offsetof(main_nested_func1_env, e0) == 16, "the layout of main_nested_func1_env");

struct main_nested_func2_env {
    void *vars;
    int64_t *p0;
};
_Static_assert(sizeof(main_nested_func2_env) == 16 && _Alignof(main_nested_func2_env) == 8 && offsetof(main_nested_func2_env, vars) == 0 && offsetof(main_nested_func2_env, p0) == 8, "the layout of main_nested_func2_env");

struct main_Counter_add_bound_env {
    void *vars;
    main_Counter **p0;
};
_Static_assert(sizeof(main_Counter_add_bound_env) == 16 && _Alignof(main_Counter_add_bound_env) == 8 && offsetof(main_Counter_add_bound_env, vars) == 0 && offsetof(main_Counter_add_bound_env, p0) == 8, "the layout of main_Counter_add_bound_env");

struct main_Counter_get_bound_env {
    void *vars;
    main_Counter *p0;
};
_Static_assert(sizeof(main_Counter_get_bound_env) == 16 && _Alignof(main_Counter_get_bound_env) == 8 && offsetof(main_Counter_get_bound_env, vars) == 0 && offsetof(main_Counter_get_bound_env, p0) == 8, "the layout of main_Counter_get_bound_env");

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

struct main_Getter_get_bound_env {
    void *vars;
    vr_iface *p0;
};
_Static_assert(sizeof(main_Getter_get_bound_env) == 16 && _Alignof(main_Getter_get_bound_env) == 8 && offsetof(main_Getter_get_bound_env, vars) == 0 && offsetof(main_Getter_get_bound_env, p0) == 8, "the layout of main_Getter_get_bound_env");

struct vr_array_2 { /* [4]uint64 */
    uint64_t a[4];
};
_Static_assert(sizeof(vr_array_2) == 32 && _Alignof(vr_array_2) == 8, "the layout of vr_array_2");

/* The runtime ends the program for a mistake that a check found. */
_Noreturn void vr_panic(vr_ctx *ctx, int32_t kind, int64_t a, int64_t b, int64_t c);

/* Functions. */
int64_t main_double(vr_ctx *ctx, int64_t n);
void main_divmod(vr_ctx *ctx, int64_t a, int64_t b, int64_t *result0, int64_t *result1);
int64_t main_apply(vr_ctx *ctx, vr_func f, int64_t n);
int64_t main_results(vr_ctx *ctx, vr_func f, int64_t a, int64_t b);
vr_func main_getDouble(vr_ctx *ctx);
vr_func main_getDivmod(vr_ctx *ctx);
vr_func main_getSquare(vr_ctx *ctx);
int64_t main_counting(vr_ctx *ctx, int64_t start, int64_t steps);
int64_t main_scaled(vr_ctx *ctx, int64_t n, int64_t by);
int64_t main_nested(vr_ctx *ctx, int64_t base);
int64_t main_Counter_add(vr_ctx *ctx, main_Counter *c, int64_t by);
int64_t main_Counter_get(vr_ctx *ctx, main_Counter c);
int64_t main_bound(vr_ctx *ctx, main_Counter *c, int64_t by);
int64_t main_fromInterface(vr_ctx *ctx, main_Counter *c);
int64_t main_expressions(vr_ctx *ctx, main_Counter *c);
int64_t main_fromStart(vr_ctx *ctx, int64_t n);
bool main_isNil(vr_ctx *ctx, vr_func f);
void main_callNil(vr_ctx *ctx);
void main_nilMethodValue(vr_ctx *ctx);
int64_t main_init_func1(vr_ctx *ctx, void *env, int64_t n);
void main_init(vr_ctx *ctx);
int64_t main_double_value(vr_ctx *ctx, void *env, int64_t a0);
void main_divmod_value(vr_ctx *ctx, void *env, int64_t a0, int64_t a1, int64_t *result0, int64_t *result1);
int64_t main_getSquare_func1(vr_ctx *ctx, void *env, int64_t n);
int64_t main_counting_func1(vr_ctx *ctx, void *env, int64_t by);
int64_t main_scaled_func1(vr_ctx *ctx, void *env, int64_t m);
vr_func main_nested_func1(vr_ctx *ctx, void *env, int64_t step);
int64_t main_nested_func2(vr_ctx *ctx, void *env);
int64_t main_Counter_add_bound(vr_ctx *ctx, void *env, int64_t a0);
int64_t main_Counter_get_bound(vr_ctx *ctx, void *env);
int64_t main_Counter_get_iface_1(vr_ctx *ctx, void *data);
int64_t main_Getter_get_bound(vr_ctx *ctx, void *env);
int64_t main_Counter_add_expr(vr_ctx *ctx, void *env, main_Counter *a0, int64_t a1);
int64_t main_Counter_get_expr(vr_ctx *ctx, void *env, main_Counter a0);
int64_t main_Getter_get_expr(vr_ctx *ctx, void *env, vr_iface a0);

/* Constant bytes and variables. */
const uint8_t str_1_data[12] = "main.Getter";
const uint8_t str_2_data[14] = "*main.Counter";
extern const runtime_Type_1 type_1;
extern const runtime_Type_1 type_2;
vr_func main_atStart = {0};
const vr_array_2 main_counting_func1_vars = {{UINT64_C(1), UINT64_C(8), UINT64_C(8), UINT64_C(0)}};
const vr_array_2 main_scaled_func1_vars = {{UINT64_C(1), UINT64_C(8), UINT64_C(8), UINT64_C(0)}};
const vr_array_2 main_nested_func1_vars = {{UINT64_C(1), UINT64_C(8), UINT64_C(8), UINT64_C(1)}};
const vr_array_2 main_nested_func2_vars = {{UINT64_C(1), UINT64_C(8), UINT64_C(8), UINT64_C(0)}};
const vr_array_2 main_Counter_add_bound_vars = {{UINT64_C(1), UINT64_C(8), UINT64_C(8), UINT64_C(0)}};
const vr_array_2 main_Counter_get_bound_vars = {{UINT64_C(1), UINT64_C(8), UINT64_C(8), UINT64_C(0)}};
const runtime_Type_1 type_1 = {{(uint8_t *)str_1_data, 11}, UINT64_C(16), UINT64_C(8), (uint8_t)23, false, NULL, NULL, NULL, {NULL, 0, 0}};
const runtime_Type_1 type_2 = {{(uint8_t *)str_2_data, 13}, UINT64_C(8), UINT64_C(8), (uint8_t)17, false, NULL, NULL, NULL, {NULL, 0, 0}};
const itab1_1 itab_1 = {(void *)&type_1, (void *)&type_2, {{(void *)main_Counter_get_iface_1}}};
const vr_array_2 main_Getter_get_bound_vars = {{UINT64_C(1), UINT64_C(16), UINT64_C(8), UINT64_C(0)}};

#line 7 "../../testdata/cgen/closure.vare"
int64_t main_double(vr_ctx *ctx, int64_t n) {
    (void)ctx;
#line 7
    return 2 * n;
}

#line 9 "../../testdata/cgen/closure.vare"
void main_divmod(vr_ctx *ctx, int64_t a, int64_t b, int64_t *result0, int64_t *result1) {
    int64_t t = 0;
    int64_t t_1 = 0;
#line 9
    if (b == 0) {
#line 9
        vr_panic(ctx, 1, 0, 0, 0); /* DivideByZero */
    }
#line 9
    t = vr_div_s64(a, b);
#line 9
    if (b == 0) {
#line 9
        vr_panic(ctx, 1, 0, 0, 0); /* DivideByZero */
    }
#line 9
    t_1 = vr_rem_s64(a, b);
#line 9
    *result0 = t;
#line 9
    *result1 = t_1;
#line 9
    return;
}

#line 11 "../../testdata/cgen/closure.vare"
int64_t main_apply(vr_ctx *ctx, vr_func f, int64_t n) {
    void *t = NULL;
    void *t_1 = NULL;
    int64_t t_2 = 0;
#line 11
    t = f.code;
#line 11
    t_1 = f.env;
#line 11
    if (t == NULL) {
#line 11
        vr_panic(ctx, 7, 0, 0, 0); /* NilFunc */
    }
#line 11
    t_2 = ((vr_fn_1)t)(ctx, t_1, n);
#line 11
    return t_2;
}

#line 13 "../../testdata/cgen/closure.vare"
int64_t main_results(vr_ctx *ctx, vr_func f, int64_t a, int64_t b) {
    int64_t q = 0;
    int64_t r = 0;
    void *t = NULL;
    void *t_1 = NULL;
    int64_t t_2 = 0;
    int64_t t_3 = 0;
#line 14
    t = f.code;
#line 14
    t_1 = f.env;
#line 14
    if (t == NULL) {
#line 14
        vr_panic(ctx, 7, 0, 0, 0); /* NilFunc */
    }
#line 14
    ((vr_fn_2)t)(ctx, t_1, a, b, &t_2, &t_3);
#line 14
    q = t_2;
#line 14
    r = t_3;
#line 15
    return (q * 100) + r;
}

#line 19 "../../testdata/cgen/closure.vare"
vr_func main_getDouble(vr_ctx *ctx) {
    vr_func t = {0};
    (void)ctx;
#line 19
    t.code = (void *)main_double_value;
#line 19
    t.env = NULL;
#line 19
    return t;
}

#line 21 "../../testdata/cgen/closure.vare"
vr_func main_getDivmod(vr_ctx *ctx) {
    vr_func t = {0};
    (void)ctx;
#line 21
    t.code = (void *)main_divmod_value;
#line 21
    t.env = NULL;
#line 21
    return t;
}

#line 24 "../../testdata/cgen/closure.vare"
vr_func main_getSquare(vr_ctx *ctx) {
    vr_func t = {0};
    (void)ctx;
#line 25
    t.code = (void *)main_getSquare_func1;
#line 25
    t.env = NULL;
#line 25
    return t;
}

#line 29 "../../testdata/cgen/closure.vare"
int64_t main_counting(vr_ctx *ctx, int64_t start, int64_t steps) {
    main_counting_func1_env env = {0};
    int64_t count = 0;
    vr_func next = {0};
    vr_func t = {0};
    int64_t sum = 0;
    int64_t i = 0;
    int64_t t_1 = 0;
    void *t_2 = NULL;
    void *t_3 = NULL;
    int64_t t_4 = 0;
#line 29
    env.vars = (void *)(&main_counting_func1_vars);
#line 29
    env.p0 = &count;
#line 30
    count = start;
#line 31
    t.code = (void *)main_counting_func1;
#line 31
    t.env = (void *)(&env);
#line 31
    next = t;
#line 35
    sum = 0;
#line 36
    i = 0;
#line 36
    for (;;) {
#line 36
        if (!(i < steps)) {
#line 36
            goto L1;
        }
#line 37
        t_1 = sum;
#line 37
        t_2 = next.code;
#line 37
        t_3 = next.env;
#line 37
        if (t_2 == NULL) {
#line 37
            vr_panic(ctx, 7, 0, 0, 0); /* NilFunc */
        }
#line 37
        t_4 = ((vr_fn_1)t_2)(ctx, t_3, i);
#line 37
        sum = t_1 + t_4;
#line 36
        i = i + 1;
    }
#line 36
L1:;
#line 39
    return (sum * 1000) + count;
}

#line 43 "../../testdata/cgen/closure.vare"
int64_t main_scaled(vr_ctx *ctx, int64_t n, int64_t by) {
    main_scaled_func1_env env = {0};
    vr_func t = {0};
    int64_t t_1 = 0;
#line 43
    env.vars = (void *)(&main_scaled_func1_vars);
#line 43
    env.p0 = &by;
#line 44
    t.code = (void *)main_scaled_func1;
#line 44
    t.env = (void *)(&env);
#line 44
    t_1 = main_apply(ctx, t, n);
#line 44
    return t_1;
}

#line 48 "../../testdata/cgen/closure.vare"
int64_t main_nested(vr_ctx *ctx, int64_t base) {
    main_nested_func1_env env = {0};
    main_nested_func2_env env_1 = {0};
    vr_func make = {0};
    vr_func t = {0};
    void *t_1 = NULL;
    void *t_2 = NULL;
    vr_func t_3 = {0};
    void *t_4 = NULL;
    void *t_5 = NULL;
    int64_t t_6 = 0;
    void *t_7 = NULL;
    void *t_8 = NULL;
    vr_func t_9 = {0};
    void *t_10 = NULL;
    void *t_11 = NULL;
    int64_t t_12 = 0;
#line 48
    env.vars = (void *)(&main_nested_func1_vars);
#line 48
    env.p0 = &base;
#line 48
    env.e0 = (void *)(&env_1);
#line 48
    env_1.vars = (void *)(&main_nested_func2_vars);
#line 48
    env_1.p0 = &base;
#line 49
    t.code = (void *)main_nested_func1;
#line 49
    t.env = (void *)(&env);
#line 49
    make = t;
#line 53
    t_1 = make.code;
#line 53
    t_2 = make.env;
#line 53
    if (t_1 == NULL) {
#line 53
        vr_panic(ctx, 7, 0, 0, 0); /* NilFunc */
    }
#line 53
    t_3 = ((vr_fn_3)t_1)(ctx, t_2, 1);
#line 53
    t_4 = t_3.code;
#line 53
    t_5 = t_3.env;
#line 53
    if (t_4 == NULL) {
#line 53
        vr_panic(ctx, 7, 0, 0, 0); /* NilFunc */
    }
#line 53
    t_6 = ((vr_fn_4)t_4)(ctx, t_5);
#line 53
    t_7 = make.code;
#line 53
    t_8 = make.env;
#line 53
    if (t_7 == NULL) {
#line 53
        vr_panic(ctx, 7, 0, 0, 0); /* NilFunc */
    }
#line 53
    t_9 = ((vr_fn_3)t_7)(ctx, t_8, 10);
#line 53
    t_10 = t_9.code;
#line 53
    t_11 = t_9.env;
#line 53
    if (t_10 == NULL) {
#line 53
        vr_panic(ctx, 7, 0, 0, 0); /* NilFunc */
    }
#line 53
    t_12 = ((vr_fn_4)t_10)(ctx, t_11);
#line 53
    return t_6 + t_12;
}

#line 58 "../../testdata/cgen/closure.vare"
int64_t main_Counter_add(vr_ctx *ctx, main_Counter *c, int64_t by) {
    (void)ctx;
#line 59
    (*c).n = (*c).n + by;
#line 60
    return (*c).n;
}

#line 63 "../../testdata/cgen/closure.vare"
int64_t main_Counter_get(vr_ctx *ctx, main_Counter c) {
    (void)ctx;
#line 63
    return c.n;
}

#line 70 "../../testdata/cgen/closure.vare"
int64_t main_bound(vr_ctx *ctx, main_Counter *c, int64_t by) {
    vr_func add = {0};
    main_Counter *hidden = NULL;
    main_Counter_add_bound_env hidden_1 = {0};
    vr_func t = {0};
    vr_func get = {0};
    main_Counter hidden_2 = {0};
    main_Counter_get_bound_env hidden_3 = {0};
    vr_func t_1 = {0};
    int64_t t_2 = 0;
    void *t_3 = NULL;
    void *t_4 = NULL;
    int64_t t_5 = 0;
#line 71
    hidden = c;
#line 71
    hidden_1.vars = (void *)(&main_Counter_add_bound_vars);
#line 71
    hidden_1.p0 = &hidden;
#line 71
    t.code = (void *)main_Counter_add_bound;
#line 71
    t.env = (void *)(&hidden_1);
#line 71
    add = t;
#line 72
    hidden_2 = *c;
#line 72
    hidden_3.vars = (void *)(&main_Counter_get_bound_vars);
#line 72
    hidden_3.p0 = &hidden_2;
#line 72
    t_1.code = (void *)main_Counter_get_bound;
#line 72
    t_1.env = (void *)(&hidden_3);
#line 72
    get = t_1;
#line 73
    t_2 = main_apply(ctx, add, by);
#line 73
    t_3 = get.code;
#line 73
    t_4 = get.env;
#line 73
    if (t_3 == NULL) {
#line 73
        vr_panic(ctx, 7, 0, 0, 0); /* NilFunc */
    }
#line 73
    t_5 = ((vr_fn_4)t_3)(ctx, t_4);
#line 73
    return (t_2 * 100) + t_5;
}

#line 76 "../../testdata/cgen/closure.vare"
int64_t main_fromInterface(vr_ctx *ctx, main_Counter *c) {
    vr_iface g = {0};
    vr_iface t = {0};
    vr_func get = {0};
    vr_iface hidden = {0};
    main_Getter_get_bound_env hidden_1 = {0};
    vr_func t_1 = {0};
    void *t_2 = NULL;
    void *t_3 = NULL;
    int64_t t_4 = 0;
#line 77
    t.tab = (void *)(&itab_1);
#line 77
    t.data = (void *)c;
#line 77
    g = t;
#line 78
    if (g.tab == NULL) {
#line 78
        vr_panic(ctx, 6, 0, 0, 0); /* NilInterface */
    }
#line 78
    hidden = g;
#line 78
    hidden_1.vars = (void *)(&main_Getter_get_bound_vars);
#line 78
    hidden_1.p0 = &hidden;
#line 78
    t_1.code = (void *)main_Getter_get_bound;
#line 78
    t_1.env = (void *)(&hidden_1);
#line 78
    get = t_1;
#line 79
    (*c).n = (*c).n + 1;
#line 80
    t_2 = get.code;
#line 80
    t_3 = get.env;
#line 80
    if (t_2 == NULL) {
#line 80
        vr_panic(ctx, 7, 0, 0, 0); /* NilFunc */
    }
#line 80
    t_4 = ((vr_fn_4)t_2)(ctx, t_3);
#line 80
    return t_4;
}

#line 83 "../../testdata/cgen/closure.vare"
int64_t main_expressions(vr_ctx *ctx, main_Counter *c) {
    vr_func add = {0};
    vr_func t = {0};
    vr_func get = {0};
    vr_func t_1 = {0};
    vr_func viaInterface = {0};
    vr_func t_2 = {0};
    void *t_3 = NULL;
    void *t_4 = NULL;
    int64_t t_5 = 0;
    void *t_6 = NULL;
    void *t_7 = NULL;
    int64_t t_8 = 0;
    void *t_9 = NULL;
    void *t_10 = NULL;
    vr_iface t_11 = {0};
    int64_t t_12 = 0;
#line 84
    t.code = (void *)main_Counter_add_expr;
#line 84
    t.env = NULL;
#line 84
    add = t;
#line 85
    t_1.code = (void *)main_Counter_get_expr;
#line 85
    t_1.env = NULL;
#line 85
    get = t_1;
#line 86
    t_2.code = (void *)main_Getter_get_expr;
#line 86
    t_2.env = NULL;
#line 86
    viaInterface = t_2;
#line 87
    t_3 = add.code;
#line 87
    t_4 = add.env;
#line 87
    if (t_3 == NULL) {
#line 87
        vr_panic(ctx, 7, 0, 0, 0); /* NilFunc */
    }
#line 87
    t_5 = ((vr_fn_5)t_3)(ctx, t_4, c, 5);
#line 87
    t_6 = get.code;
#line 87
    t_7 = get.env;
#line 87
    if (t_6 == NULL) {
#line 87
        vr_panic(ctx, 7, 0, 0, 0); /* NilFunc */
    }
#line 87
    t_8 = ((vr_fn_6)t_6)(ctx, t_7, *c);
#line 87
    t_9 = viaInterface.code;
#line 87
    t_10 = viaInterface.env;
#line 87
    if (t_9 == NULL) {
#line 87
        vr_panic(ctx, 7, 0, 0, 0); /* NilFunc */
    }
#line 87
    t_11.tab = (void *)(&itab_1);
#line 87
    t_11.data = (void *)c;
#line 87
    t_12 = ((vr_fn_7)t_9)(ctx, t_10, t_11);
#line 87
    return ((t_5 * 10000) + (t_8 * 100)) + t_12;
}

#line 93 "../../testdata/cgen/closure.vare"
int64_t main_fromStart(vr_ctx *ctx, int64_t n) {
    void *t = NULL;
    void *t_1 = NULL;
    int64_t t_2 = 0;
#line 93
    t = main_atStart.code;
#line 93
    t_1 = main_atStart.env;
#line 93
    if (t == NULL) {
#line 93
        vr_panic(ctx, 7, 0, 0, 0); /* NilFunc */
    }
#line 93
    t_2 = ((vr_fn_1)t)(ctx, t_1, n);
#line 93
    return t_2;
}

#line 95 "../../testdata/cgen/closure.vare"
bool main_isNil(vr_ctx *ctx, vr_func f) {
    (void)ctx;
#line 95
    return f.code == NULL;
}

#line 97 "../../testdata/cgen/closure.vare"
void main_callNil(vr_ctx *ctx) {
    vr_func f = {0};
    void *t = NULL;
    void *t_1 = NULL;
#line 98
    f = (vr_func){0};
#line 99
    t = f.code;
#line 99
    t_1 = f.env;
#line 99
    if (t == NULL) {
#line 99
        vr_panic(ctx, 7, 0, 0, 0); /* NilFunc */
    }
#line 99
    ((vr_fn_8)t)(ctx, t_1);
#line 100
    return;
}

#line 102 "../../testdata/cgen/closure.vare"
void main_nilMethodValue(vr_ctx *ctx) {
    vr_iface g = {0};
    vr_func get = {0};
    vr_iface hidden = {0};
    main_Getter_get_bound_env hidden_1 = {0};
    vr_func t = {0};
    (void)get;
#line 103
    g = (vr_iface){0};
#line 104
    if (g.tab == NULL) {
#line 104
        vr_panic(ctx, 6, 0, 0, 0); /* NilInterface */
    }
#line 104
    hidden = g;
#line 104
    hidden_1.vars = (void *)(&main_Getter_get_bound_vars);
#line 104
    hidden_1.p0 = &hidden;
#line 104
    t.code = (void *)main_Getter_get_bound;
#line 104
    t.env = (void *)(&hidden_1);
#line 104
    get = t;
#line 106
    return;
}

#line 91 "../../testdata/cgen/closure.vare"
int64_t main_init_func1(vr_ctx *ctx, void *env, int64_t n) {
    (void)ctx;
    (void)env;
#line 91
    return n + 1;
}

#line 91 "../../testdata/cgen/closure.vare"
void main_init(vr_ctx *ctx) {
    vr_func t = {0};
    (void)ctx;
#line 91
    t.code = (void *)main_init_func1;
#line 91
    t.env = NULL;
#line 91
    main_atStart = t;
#line 91
    return;
}

#line 7 "../../testdata/cgen/closure.vare"
int64_t main_double_value(vr_ctx *ctx, void *env, int64_t a0) {
    int64_t result = 0;
    (void)env;
#line 7
    result = main_double(ctx, a0);
#line 7
    return result;
}

#line 9 "../../testdata/cgen/closure.vare"
void main_divmod_value(vr_ctx *ctx, void *env, int64_t a0, int64_t a1, int64_t *result0, int64_t *result1) {
    (void)env;
#line 9
    main_divmod(ctx, a0, a1, result0, result1);
#line 9
    return;
}

#line 25 "../../testdata/cgen/closure.vare"
int64_t main_getSquare_func1(vr_ctx *ctx, void *env, int64_t n) {
    (void)ctx;
    (void)env;
#line 25
    return n * n;
}

#line 31 "../../testdata/cgen/closure.vare"
int64_t main_counting_func1(vr_ctx *ctx, void *env, int64_t by) {
    int64_t *count = NULL;
    (void)ctx;
#line 31
    count = (*(main_counting_func1_env *)env).p0;
#line 32
    *count = (*count) + by;
#line 33
    return *count;
}

#line 44 "../../testdata/cgen/closure.vare"
int64_t main_scaled_func1(vr_ctx *ctx, void *env, int64_t m) {
    int64_t *by = NULL;
    (void)ctx;
#line 44
    by = (*(main_scaled_func1_env *)env).p0;
#line 44
    return m * (*by);
}

#line 49 "../../testdata/cgen/closure.vare"
vr_func main_nested_func1(vr_ctx *ctx, void *env, int64_t step) {
    int64_t *base = NULL;
    void *env_1 = NULL;
    vr_func t = {0};
    (void)ctx;
#line 49
    base = (*(main_nested_func1_env *)env).p0;
#line 49
    env_1 = (*(main_nested_func1_env *)env).e0;
#line 50
    *base = (*base) + step;
#line 51
    t.code = (void *)main_nested_func2;
#line 51
    t.env = env_1;
#line 51
    return t;
}

#line 51 "../../testdata/cgen/closure.vare"
int64_t main_nested_func2(vr_ctx *ctx, void *env) {
    int64_t *base = NULL;
    (void)ctx;
#line 51
    base = (*(main_nested_func2_env *)env).p0;
#line 51
    return (*base) * 2;
}

#line 58 "../../testdata/cgen/closure.vare"
int64_t main_Counter_add_bound(vr_ctx *ctx, void *env, int64_t a0) {
    int64_t result = 0;
#line 58
    result = main_Counter_add(ctx, *(*(main_Counter_add_bound_env *)env).p0, a0);
#line 58
    return result;
}

#line 63 "../../testdata/cgen/closure.vare"
int64_t main_Counter_get_bound(vr_ctx *ctx, void *env) {
    int64_t result = 0;
#line 63
    result = main_Counter_get(ctx, *(*(main_Counter_get_bound_env *)env).p0);
#line 63
    return result;
}

#line 63 "../../testdata/cgen/closure.vare"
int64_t main_Counter_get_iface_1(vr_ctx *ctx, void *data) {
    int64_t result = 0;
#line 63
    result = main_Counter_get(ctx, *(main_Counter *)data);
#line 63
    return result;
}

#line 66 "../../testdata/cgen/closure.vare"
int64_t main_Getter_get_bound(vr_ctx *ctx, void *env) {
    void *t = NULL;
    void *t_1 = NULL;
    void *t_2 = NULL;
    int64_t result = 0;
#line 66
    t = (*(*(main_Getter_get_bound_env *)env).p0).tab;
#line 66
    t_1 = (*(*(main_Getter_get_bound_env *)env).p0).data;
#line 66
    if (t == NULL) {
#line 66
        vr_panic(ctx, 6, 0, 0, 0); /* NilInterface */
    }
#line 66
    t_2 = *(void **)((uint8_t *)t + 16);
#line 66
    result = ((vr_fn_4)t_2)(ctx, t_1);
#line 66
    return result;
}

#line 58 "../../testdata/cgen/closure.vare"
int64_t main_Counter_add_expr(vr_ctx *ctx, void *env, main_Counter *a0, int64_t a1) {
    int64_t result = 0;
    (void)env;
#line 58
    result = main_Counter_add(ctx, a0, a1);
#line 58
    return result;
}

#line 63 "../../testdata/cgen/closure.vare"
int64_t main_Counter_get_expr(vr_ctx *ctx, void *env, main_Counter a0) {
    int64_t result = 0;
    (void)env;
#line 63
    result = main_Counter_get(ctx, a0);
#line 63
    return result;
}

#line 66 "../../testdata/cgen/closure.vare"
int64_t main_Getter_get_expr(vr_ctx *ctx, void *env, vr_iface a0) {
    void *t = NULL;
    void *t_1 = NULL;
    void *t_2 = NULL;
    int64_t result = 0;
    (void)env;
#line 66
    t = a0.tab;
#line 66
    t_1 = a0.data;
#line 66
    if (t == NULL) {
#line 66
        vr_panic(ctx, 6, 0, 0, 0); /* NilInterface */
    }
#line 66
    t_2 = *(void **)((uint8_t *)t + 16);
#line 66
    result = ((vr_fn_4)t_2)(ctx, t_1);
#line 66
    return result;
}
