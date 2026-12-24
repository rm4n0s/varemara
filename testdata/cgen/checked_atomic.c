static void pkg_int32(vr_ctx *ctx, int32_t *at, int32_t x);
static void pkg_uint(vr_ctx *ctx, uint64_t *at, uint64_t x);
static void pkg_pointer(vr_ctx *ctx, void **at, void *x);

static void pkg_int32(vr_ctx *ctx, int32_t *at, int32_t x) {
    int32_t got = (int32_t)0;
    bool done = false;
    bool done_ = false;
    (void)atomic_load((_Atomic(int32_t) *)at); /* E-10 */
    got = atomic_load((_Atomic(int32_t) *)at); /* E-10 */
    atomic_store((_Atomic(int32_t) *)at, x); /* E-10 */
    (void)atomic_exchange((_Atomic(int32_t) *)at, x); /* E-10 */
    got = atomic_exchange((_Atomic(int32_t) *)at, x); /* E-10 */
    {
        int32_t vr_more = x;
        (void)vr_add_s32(atomic_fetch_add((_Atomic(int32_t) *)at, vr_more), vr_more); /* E-10 */
    }
    {
        int32_t vr_more = x;
        got = vr_add_s32(atomic_fetch_add((_Atomic(int32_t) *)at, vr_more), vr_more); /* E-10 */
    }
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
    done_ = true;
}

static void pkg_uint(vr_ctx *ctx, uint64_t *at, uint64_t x) {
    uint64_t got = UINT64_C(0);
    bool done = false;
    bool done_ = false;
    {
        uint64_t vr_more = x;
        (void)vr_add_u64(atomic_fetch_add((_Atomic(uint64_t) *)at, vr_more), vr_more); /* E-10 */
    }
    {
        uint64_t vr_more = x;
        got = vr_add_u64(atomic_fetch_add((_Atomic(uint64_t) *)at, vr_more), vr_more); /* E-10 */
    }
    (void)atomic_fetch_or((_Atomic(uint64_t) *)at, x); /* E-10 */
    got = atomic_fetch_or((_Atomic(uint64_t) *)at, x); /* E-10 */
    done_ = true;
}

static void pkg_pointer(vr_ctx *ctx, void **at, void *x) {
    void *got = NULL;
    bool done = false;
    bool done_ = false;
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
    done_ = true;
}
