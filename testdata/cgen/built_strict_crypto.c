typedef struct vr_string vr_string;
typedef struct vr_slice vr_slice;
typedef struct vr_iface vr_iface;
typedef struct vr_dynamic vr_dynamic;
typedef struct vr_func vr_func;
typedef struct vr_frame vr_frame;
typedef struct vr_ctx vr_ctx;
typedef struct vr_array_1 vr_array_1;
typedef struct main_Pair main_Pair;
typedef struct main_Tight main_Tight;
typedef struct main_Empty main_Empty;
typedef struct vr_array_2 vr_array_2;
typedef struct main_Starts main_Starts;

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

struct vr_array_1 { /* [2]int8 */
    int8_t a[2];
};
_Static_assert(sizeof(vr_array_1) == 2 && _Alignof(vr_array_1) == 1, "the layout of vr_array_1");

struct main_Pair {
    vr_array_1 first;
    double second;
};
_Static_assert(sizeof(main_Pair) == 16 && _Alignof(main_Pair) == 8 && offsetof(main_Pair, first) == 0 && offsetof(main_Pair, second) == 8, "the layout of main_Pair");

struct __attribute__((packed)) main_Tight { /* E-12 */
    int8_t a;
    int64_t b;
};
_Static_assert(sizeof(main_Tight) == 9 && _Alignof(main_Tight) == 1 && offsetof(main_Tight, a) == 0 && offsetof(main_Tight, b) == 1, "the layout of main_Tight");

struct main_Empty {
    uint8_t none;
};

struct vr_array_2 { /* [3]int8 */
    int8_t a[3];
};
_Static_assert(sizeof(vr_array_2) == 3 && _Alignof(vr_array_2) == 1, "the layout of vr_array_2");

struct main_Starts {
    uint8_t *text;
    void *other;
    void *run;
    main_Pair pair;
    vr_array_2 list;
    bool last;
};
_Static_assert(sizeof(main_Starts) == 48 && _Alignof(main_Starts) == 8 && offsetof(main_Starts, text) == 0 && offsetof(main_Starts, other) == 8 && offsetof(main_Starts, run) == 16 && offsetof(main_Starts, pair) == 24 && offsetof(main_Starts, list) == 40 && offsetof(main_Starts, last) == 43, "the layout of main_Starts");

/* Functions. */
static int64_t bits_Both(vr_ctx *ctx, int64_t x);
static int64_t byteorder_Load(vr_ctx *ctx, int64_t x);
void sha_block(vr_ctx *ctx);
void crypto_Equal(vr_ctx *ctx);

/* Constant bytes and variables. */

static int64_t bits_Both(vr_ctx *ctx, int64_t x) {
    (void)ctx;
    return vr_add_s64(x, INT64_C(1));
}

static int64_t byteorder_Load(vr_ctx *ctx, int64_t x) {
    (void)ctx;
    return vr_add_s64(x, INT64_C(1));
}

void sha_block(vr_ctx *ctx) {
    (void)bits_Both(ctx, INT64_C(1));
    (void)byteorder_Load(ctx, INT64_C(1));
}

void crypto_Equal(vr_ctx *ctx) {
    (void)ctx;
}
