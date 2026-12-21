/* Types. */
typedef struct vr_string vr_string;
typedef struct vr_slice vr_slice;
typedef struct vr_iface vr_iface;
typedef struct vr_dynamic vr_dynamic;
typedef struct vr_func vr_func;
typedef struct vr_frame vr_frame;
typedef struct vr_ctx vr_ctx;
typedef struct main_named_func1_env main_named_func1_env;
typedef struct vr_array_1 vr_array_1;
typedef struct vr_array_2 vr_array_2;
typedef void (*vr_fn_1)(vr_ctx *, void *);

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

struct main_named_func1_env {
    void *vars;
    int64_t *p0;
};
_Static_assert(sizeof(main_named_func1_env) == 16 && _Alignof(main_named_func1_env) == 8 && offsetof(main_named_func1_env, vars) == 0 && offsetof(main_named_func1_env, p0) == 8, "the layout of main_named_func1_env");

struct vr_array_1 { /* [4]uint64 */
    uint64_t a[4];
};
_Static_assert(sizeof(vr_array_1) == 32 && _Alignof(vr_array_1) == 8, "the layout of vr_array_1");

struct vr_array_2 { /* [3]int64 */
    int64_t a[3];
};
_Static_assert(sizeof(vr_array_2) == 24 && _Alignof(vr_array_2) == 8, "the layout of vr_array_2");

/* The runtime ends the program for a mistake that a check found. */
_Noreturn void vr_panic(vr_ctx *ctx, int32_t kind, int64_t a, int64_t b, int64_t c);

/* Functions. */
void main_note(vr_ctx *ctx, int64_t n);
int64_t main_deep(vr_ctx *ctx, int64_t n, int64_t stop);
int64_t main_deferred(vr_ctx *ctx, int64_t n);
int64_t main_named(vr_ctx *ctx, int64_t n);
void main_early(vr_ctx *ctx, int64_t n);
int64_t main_halves(vr_ctx *ctx, double x);
int64_t main_small(vr_ctx *ctx, double x);
int64_t main_first(vr_ctx *ctx, vr_slice xs, int64_t want);
int64_t main_never(vr_ctx *ctx, int64_t n);
int64_t main_three(vr_ctx *ctx);
void main_named_func1(vr_ctx *ctx, void *env);

/* Constant bytes and variables. */
int64_t main_trace = 0;
const vr_array_1 main_named_func1_vars = {{UINT64_C(1), UINT64_C(8), UINT64_C(8), UINT64_C(0)}};

void main_note(vr_ctx *ctx, int64_t n) {
    (void)ctx;
    main_trace = (main_trace * 10) + n;
}

int64_t main_deep(vr_ctx *ctx, int64_t n, int64_t stop) {
    int64_t total = 0;
    int64_t i = 0;
    int64_t j = 0;
    int64_t k = 0;
    int64_t x = 0;
    int64_t sel = 0;
    int64_t result = 0;
    bool left_L4 = false;
    bool done = false;
    bool left_L5 = false;
    bool left_L6 = false;
    bool left_L7 = false;
    bool left_L2 = false;
    bool left_L1 = false;
    (void)ctx;
    total = 0;
    i = 0;
    left_L1 = false;
    while (!(done || left_L1) && (i < n)) {
        j = 0;
        left_L2 = false;
        while (!(done || left_L2 || left_L1) && (j < n)) {
            left_L7 = false;
            {
                k = 0;
                while (!(done || left_L7 || left_L2 || left_L1) && (k < n)) {
                    left_L6 = false;
                    {
                        x = ((i * 100) + (j * 10)) + k;
                        sel = -1;
                        left_L4 = false;
                        {
                            if (x == stop) {
                                sel = 0;
                                left_L4 = true;
                            }
                            if (!left_L4) {
                                if (k == 3) {
                                    sel = 1;
                                    left_L4 = true;
                                }
                            }
                            if (!left_L4) {
                                if (vr_rem_s64(x, 7) == 6) {
                                    sel = 2;
                                    left_L4 = true;
                                }
                            }
                            if (!left_L4) {
                                if (vr_rem_s64(x, 11) == 10) {
                                    sel = 3;
                                    left_L4 = true;
                                }
                            }
                            if (!left_L4) {
                                if (vr_rem_s64(x, 50) == 45) {
                                    sel = 4;
                                    left_L4 = true;
                                }
                            }
                            if (!left_L4) {
                                if (x > 300) {
                                    sel = 5;
                                    left_L4 = true;
                                }
                            }
                        }
                        left_L5 = false;
                        {
                            if (sel == 0) {
                                result = -total;
                                done = true;
                            }
                            if (!done) {
                                if (sel == 1) {
                                    left_L5 = true;
                                }
                            }
                            if (!(done || left_L5)) {
                                if (sel == 2) {
                                    left_L6 = true;
                                }
                            }
                            if (!(done || left_L5 || left_L6)) {
                                if (sel == 3) {
                                    left_L7 = true;
                                }
                            }
                            if (!(done || left_L5 || left_L6 || left_L7)) {
                                if (sel == 4) {
                                    left_L2 = true;
                                }
                            }
                            if (!(done || left_L5 || left_L6 || left_L7 || left_L2)) {
                                if (sel == 5) {
                                    left_L1 = true;
                                }
                            }
                        }
                        if (!(done || left_L6 || left_L7 || left_L2 || left_L1)) {
                            total = total + k;
                        }
                    }
                    if (!(done || left_L7 || left_L2 || left_L1)) {
                        k = k + 1;
                    }
                }
                if (!(done || left_L7 || left_L2 || left_L1)) {
                    total = total + 1000;
                }
            }
            if (!(done || left_L2 || left_L1)) {
                j = j + 1;
            }
        }
        if (!(done || left_L1)) {
            total = total + 100000;
            i = i + 1;
        }
    }
    if (!done) {
        result = total;
    }
    return result;
}

int64_t main_deferred(vr_ctx *ctx, int64_t n) {
    int64_t result = 0;
    bool done = false;
    if (n < 0) {
        result = 7;
        done = true;
    }
    if (!done) {
        if (n == 0) {
            result = 8;
            done = true;
        }
    }
    if (!done) {
        main_note(ctx, 2);
        result = 9;
    }
    main_note(ctx, 1);
    return result;
}

int64_t main_named(vr_ctx *ctx, int64_t n) {
    int64_t r = 0;
    main_named_func1_env env = {0};
    vr_func t = {0};
    void *t_1 = NULL;
    void *t_2 = NULL;
    int64_t t_3 = 0;
    bool done = false;
    env.vars = (void *)(&main_named_func1_vars);
    env.p0 = &r;
    t.code = (void *)main_named_func1;
    t.env = (void *)(&env);
    t_1 = t.code;
    t_2 = t.env;
    if (t_1 == NULL) {
        vr_panic(ctx, 7, 0, 0, 0); /* NilFunc */
    }
    if (n > 0) {
        t_3 = n;
        r = t_3;
        done = true;
    }
    if (!done) {
        r = 40;
    }
    ((vr_fn_1)t_1)(ctx, t_2);
    return r;
}

void main_early(vr_ctx *ctx, int64_t n) {
    bool done = false;
    if (n > 0) {
        main_note(ctx, 4);
        done = true;
    }
    if (!done) {
        main_note(ctx, 5);
    }
    main_note(ctx, 3);
}

int64_t main_halves(vr_ctx *ctx, double x) {
    int64_t n = 0;
    (void)ctx;
    n = 0;
    while (x > 0x1p+00) {
        x = x / 0x1p+01;
        n = n + 1;
    }
    return n;
}

int64_t main_small(vr_ctx *ctx, double x) {
    int64_t n = 0;
    int64_t result = 0;
    bool done = false;
    (void)ctx;
    n = 0;
    while (!done && (!(x < 0x1p+00))) {
        n = n + 1;
        if (n > 9) {
            result = n;
            done = true;
        }
        if (!done) {
            x = x / 0x1p+01;
        }
    }
    if (!done) {
        result = -n;
    }
    return result;
}

int64_t main_first(vr_ctx *ctx, vr_slice xs, int64_t want) {
    int64_t i = 0;
    bool left_L1 = false;
    i = 0;
    left_L1 = false;
    while (!left_L1 && (i < xs.len)) {
        if ((uint64_t)i >= (uint64_t)xs.len) {
            vr_panic(ctx, 2, i, xs.len, 0); /* IndexOutOfRange */
        }
        if ((*((int64_t *)xs.data + i)) == want) {
            left_L1 = true;
        }
        if (!left_L1) {
            i = i + 1;
        }
    }
    return i;
}

int64_t main_never(vr_ctx *ctx, int64_t n) {
    bool done = false;
    while (!done) {
        if (n > 50) {
            done = true;
        }
        if (!done) {
            n = n * 3;
        }
    }
    if (!done) {
        vr_panic(ctx, 5, 0, 0, 0); /* Unreachable */
    }
    return n;
}

int64_t main_three(vr_ctx *ctx) {
    vr_array_2 xs = {0};
    vr_array_2 lit = {0};
    vr_slice t = {0};
    int64_t t_1 = 0;
    vr_slice t_2 = {0};
    int64_t t_3 = 0;
    lit = (vr_array_2){0};
    lit.a[0] = 4;
    lit.a[1] = 5;
    lit.a[2] = 6;
    xs = lit;
    t.data = (void *)(&xs);
    t.len = 3;
    t.cap = 3;
    t_1 = main_first(ctx, t, 5);
    t_2.data = (void *)(&xs);
    t_2.len = 3;
    t_2.cap = 3;
    t_3 = main_first(ctx, t_2, 9);
    return (t_1 * 100) + t_3;
}

void main_named_func1(vr_ctx *ctx, void *env) {
    int64_t *r = NULL;
    (void)ctx;
    r = (*(main_named_func1_env *)env).p0;
    *r = (*r) + 5;
}
