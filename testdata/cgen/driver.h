/*
 * What every driver of testdata/cgen needs: the functions that the
 * runtime will have from step 3.4 on, written in C for the tests of the
 * C backend alone.
 */
#include <setjmp.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

/*
 * A panic prints its kind and its numbers and ends the program with the
 * exit code 2. A driver that wants to see several panics wraps each call
 * in PANICS(...), which comes back from the panic and goes on.
 */
static jmp_buf vr_recover;
static int vr_recovering;

_Noreturn void vr_panic(vr_ctx *ctx, int32_t kind, int64_t a, int64_t b, int64_t c) {
    (void)ctx;
    printf("panic %d (%lld, %lld, %lld)\n", (int)kind, (long long)a, (long long)b, (long long)c);
    fflush(stdout);
    if (vr_recovering) {
        vr_recovering = 0;
        longjmp(vr_recover, 1);
    }
    exit(2);
}

#define PANICS(call)                                                           \
    do {                                                                       \
        vr_recovering = 1;                                                     \
        if (setjmp(vr_recover) == 0) {                                         \
            call;                                                              \
            vr_recovering = 0;                                                 \
            printf("no panic\n");                                              \
        }                                                                      \
    } while (0)

bool runtime_stringEqual(vr_ctx *ctx, vr_string a, vr_string b);
bool runtime_stringEqual(vr_ctx *ctx, vr_string a, vr_string b) {
    (void)ctx;
    return a.len == b.len && (a.len == 0 || memcmp(a.data, b.data, (size_t)a.len) == 0);
}

int64_t runtime_stringCompare(vr_ctx *ctx, vr_string a, vr_string b);
int64_t runtime_stringCompare(vr_ctx *ctx, vr_string a, vr_string b) {
    (void)ctx;
    int64_t n = a.len < b.len ? a.len : b.len;
    int order = n == 0 ? 0 : memcmp(a.data, b.data, (size_t)n);
    if (order != 0) {
        return order;
    }
    return a.len < b.len ? -1 : a.len > b.len ? 1 : 0;
}

void runtime_memmove(vr_ctx *ctx, void *dst, void *src, uint64_t n);
void runtime_memmove(vr_ctx *ctx, void *dst, void *src, uint64_t n) {
    (void)ctx;
    if (n != 0) {
        memmove(dst, src, (size_t)n);
    }
}

/* Short names for printf. */
#define I(x) ((long long)(x))
#define U(x) ((unsigned long long)(x))
