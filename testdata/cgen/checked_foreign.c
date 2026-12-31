/* Functions. */
void *strchr(void *s, int32_t c);
int32_t fcntl(int32_t fd, int32_t what, ...);
int32_t c_name(int32_t x); /* exported */
static void main_f(vr_ctx *ctx, uint8_t *s, uint8_t **result0, void **result1);
static int32_t main_g(vr_ctx *ctx);
int32_t _setjmp(void *buf); /* E-13 */
int32_t twice_c(void *buf, int32_t n); /* exported */
int32_t once_c(int32_t n); /* exported */
static int32_t main_text(vr_ctx *ctx, vr_string s);

/* Constant bytes and variables. */
static const uint8_t str_1_data[2] = "a";
static const uint8_t str_2_data[2] = "b";
static const vr_string str_1 = {(uint8_t *)str_1_data, INT64_C(1)};
static const vr_string str_2 = {(uint8_t *)str_2_data, INT64_C(1)};

int32_t c_name(int32_t x) {
    vr_ctx *ctx = NULL;
    vr_ctx empty = {0};
    uint8_t *t = NULL;
    void *t_1 = NULL;
    int32_t t_2 = (int32_t)0;
    int32_t result = (int32_t)0;
    bool done = false;
    ctx = (vr_ctx *)(&empty);
    main_f(ctx, NULL, (uint8_t **)(&t), (void **)(&t_1));
    t_2 = main_g(ctx);
    result = vr_add_s32(t_2, x);
    done = true;
    return result;
}

static void main_f(vr_ctx *ctx, uint8_t *s, uint8_t **result0, void **result1) {
    uint8_t *strchr_ = NULL;
    uint8_t *t = NULL;
    void *t_1 = NULL;
    bool done = false;
    strchr_ = s;
    t = (uint8_t *)strchr((void *)strchr_, (int32_t)1); /* E-4 */
    t_1 = strchr((void *)s, vr_s32((uint32_t)(uint32_t)2));
    (*result0) = t;
    (*result1) = t_1;
    done = true;
}

static int32_t main_g(vr_ctx *ctx) {
    int32_t t = (int32_t)0;
    int32_t result = (int32_t)0;
    bool done = false;
    t = fcntl((int32_t)1, (int32_t)2, (int32_t)3);
    result = t;
    done = true;
    return result;
}

int32_t twice_c(void *buf, int32_t n) {
    vr_ctx *volatile ctx = NULL;
    vr_ctx empty = {0};
    int32_t volatile t = (int32_t)0;
    int32_t volatile t_1 = (int32_t)0;
    int32_t volatile result = (int32_t)0;
    bool volatile done = false;
    ctx = (vr_ctx *)(&empty);
    t = _setjmp(buf);
    if (vr_ne_s32(t, (int32_t)0)) {
        result = n;
        done = true;
    } else {
    }
    if (!(done)) {
        t_1 = main_text(ctx, str_1);
        result = t_1;
        done = true;
    }
    return result;
}

int32_t once_c(int32_t n) {
    vr_ctx *ctx = NULL;
    vr_ctx empty = {0};
    int32_t t = (int32_t)0;
    int32_t result = (int32_t)0;
    bool done = false;
    ctx = (vr_ctx *)(&empty);
    if (vr_ne_s32(n, (int32_t)0)) {
        result = n;
        done = true;
    } else {
    }
    if (!(done)) {
        t = main_text(ctx, str_2);
        result = t;
        done = true;
    }
    return result;
}

static int32_t main_text(vr_ctx *ctx, vr_string s) {
    int32_t result = (int32_t)0;
    bool done = false;
    result = vr_s32((uint32_t)s.len);
    done = true;
    return result;
}
