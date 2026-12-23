#include <stdatomic.h>

/* An atomic object is like any other of its type. */
_Static_assert(sizeof(_Atomic(int32_t)) == sizeof(int32_t) && _Alignof(_Atomic(int32_t)) == _Alignof(int32_t), "the layout of an atomic object");
_Static_assert(sizeof(_Atomic(uint64_t)) == sizeof(uint64_t) && _Alignof(_Atomic(uint64_t)) == _Alignof(uint64_t), "the layout of an atomic object");
_Static_assert(sizeof(_Atomic(void *)) == sizeof(void *) && _Alignof(_Atomic(void *)) == _Alignof(void *), "the layout of an atomic object");

/* The signed number with the bits of x. */
static inline int32_t vr_s32(uint32_t x) {
    return x <= (uint32_t)INT32_MAX ? (int32_t)x : -1 - (int32_t)~x;
}

/* Arithmetic on signed numbers wraps around (section 7.1). */
static inline int32_t vr_add_s32(int32_t x, int32_t y) {
    return vr_s32((uint32_t)x + (uint32_t)y);
}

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
void pkg_int32(vr_ctx *ctx, int32_t *at, int32_t x);
void pkg_uint(vr_ctx *ctx, uint64_t *at, uint64_t x);
void pkg_pointer(vr_ctx *ctx, void **at, void *x);

void pkg_int32(vr_ctx *ctx, int32_t *at, int32_t x) {
    int32_t got = (int32_t)0;
    bool done = false;
    (void)ctx;
    (void)done;
    (void)atomic_load((_Atomic(int32_t) *)at); /* E-10 */
    got = atomic_load((_Atomic(int32_t) *)at); /* E-10 */
    atomic_store((_Atomic(int32_t) *)at, x); /* E-10 */
    (void)atomic_exchange((_Atomic(int32_t) *)at, x); /* E-10 */
    got = atomic_exchange((_Atomic(int32_t) *)at, x); /* E-10 */
    (void)atomic_fetch_add((_Atomic(int32_t) *)at, x); /* E-10 */
    got = vr_add_s32(atomic_fetch_add((_Atomic(int32_t) *)at, x), x); /* E-10 */
    (void)atomic_fetch_and((_Atomic(int32_t) *)at, x); /* E-10 */
    got = atomic_fetch_and((_Atomic(int32_t) *)at, x); /* E-10 */
    (void)atomic_fetch_or((_Atomic(int32_t) *)at, x); /* E-10 */
    got = atomic_fetch_or((_Atomic(int32_t) *)at, x); /* E-10 */
    {
        int32_t vr_old = x;
        (void)atomic_compare_exchange_strong((_Atomic(int32_t) *)at, &vr_old, got); /* E-10 */
    }
    {
        int32_t vr_old = x;
        done = atomic_compare_exchange_strong((_Atomic(int32_t) *)at, &vr_old, got); /* E-10 */
    }
}

void pkg_uint(vr_ctx *ctx, uint64_t *at, uint64_t x) {
    uint64_t got = UINT64_C(0);
    bool done = false;
    (void)ctx;
    (void)got;
    (void)done;
    (void)atomic_fetch_add((_Atomic(uint64_t) *)at, x); /* E-10 */
    got = atomic_fetch_add((_Atomic(uint64_t) *)at, x) + x; /* E-10 */
    (void)atomic_fetch_or((_Atomic(uint64_t) *)at, x); /* E-10 */
    got = atomic_fetch_or((_Atomic(uint64_t) *)at, x); /* E-10 */
}

void pkg_pointer(vr_ctx *ctx, void **at, void *x) {
    void *got = NULL;
    bool done = false;
    (void)ctx;
    (void)done;
    (void)atomic_load((_Atomic(void *) *)at); /* E-10 */
    got = atomic_load((_Atomic(void *) *)at); /* E-10 */
    atomic_store((_Atomic(void *) *)at, x); /* E-10 */
    (void)atomic_exchange((_Atomic(void *) *)at, x); /* E-10 */
    got = atomic_exchange((_Atomic(void *) *)at, x); /* E-10 */
    {
        void *vr_old = x;
        (void)atomic_compare_exchange_strong((_Atomic(void *) *)at, &vr_old, got); /* E-10 */
    }
    {
        void *vr_old = x;
        done = atomic_compare_exchange_strong((_Atomic(void *) *)at, &vr_old, got); /* E-10 */
    }
}
