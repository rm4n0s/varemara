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

struct __attribute__((packed)) main_Tight {
    int8_t a;
    int64_t b;
};
_Static_assert(sizeof(main_Tight) == 9 && _Alignof(main_Tight) == 1 && offsetof(main_Tight, a) == 0 && offsetof(main_Tight, b) == 1, "the layout of main_Tight");

struct main_Empty {
};
_Static_assert(sizeof(main_Empty) == 0 && _Alignof(main_Empty) == 1, "the layout of main_Empty");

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

/* The runtime ends the program for a mistake that a check found. */
__attribute__((unused)) static _Noreturn void vr_panic(vr_ctx *ctx, int32_t kind, int64_t a, int64_t b, int64_t c);

/* Functions. */
void runtime_poison(void *p, uint64_t n) __asm__("vr_asan_poison");
void runtime_unpoison(void *p, uint64_t n) __asm__("vr_asan_unpoison");
int32_t runtime_active(void) __asm__("vr_asan_active");
void runtime_install(void) __asm__("vr_asan_install");
int32_t runtime_save(void *buf) __asm__("_setjmp") __attribute__((returns_twice));
int32_t runtime_spawn(void *arg) __asm__("vr_thread_start");
void runtime_asanExplain(vr_ctx *ctx, uint8_t *text, uint64_t addr, uint8_t *kind);
void runtime_threadMain(vr_ctx *ctx, void *arg);
void runtime_panicCheck(vr_ctx *ctx, int32_t kind, int64_t a, int64_t b, int64_t c);
__attribute__((unused)) static inline int64_t bits_Both(vr_ctx *ctx, int64_t x);
__attribute__((unused)) static inline int64_t byteorder_Load(vr_ctx *ctx, int64_t x);
__attribute__((unused)) static inline int64_t bits_Idle(vr_ctx *ctx, int64_t x);
void sha_block(vr_ctx *ctx);
void crypto_Equal(vr_ctx *ctx);
void cryptox_no(vr_ctx *ctx);
VR_X86(__attribute__((target("avx2")))) void main_wide(vr_ctx *ctx);
int64_t main_forC(void) __asm__("c_name");
void runtime_rt0(vr_ctx *ctx, int32_t argc, void *argv);

static _Noreturn void vr_panic(vr_ctx *ctx, int32_t kind, int64_t a, int64_t b, int64_t c) {
    runtime_panicCheck(ctx, kind, a, b, c);
    __builtin_trap(); /* the runtime does not come back */
}

/* Constant bytes and variables. */
extern const uint8_t text[5];
extern const uint8_t unused_text[3];
extern main_Starts main_start;
extern int64_t main_counter;
extern main_Pair main_pairs;
extern main_Tight main_tights;
extern main_Empty main_none;
extern const vr_array_2 main_list;
extern int32_t main_constant __asm__("vr_const_1");
extern int32_t main_unread;
extern int32_t main_forgotten;

__attribute__((unused)) static inline int64_t bits_Both(vr_ctx *ctx, int64_t x) {
    (void)ctx;
    return x + 1;
}

__attribute__((unused)) static inline int64_t byteorder_Load(vr_ctx *ctx, int64_t x) {
    (void)ctx;
    return x + 1;
}

__attribute__((unused)) static inline int64_t bits_Idle(vr_ctx *ctx, int64_t x) {
    (void)ctx;
    return x + 1;
}

void sha_block(vr_ctx *ctx) {
    bits_Both(ctx, 1);
    byteorder_Load(ctx, 1);
    return;
}

void crypto_Equal(vr_ctx *ctx) {
    (void)ctx;
    return;
}
