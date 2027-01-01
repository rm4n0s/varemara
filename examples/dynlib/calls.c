#include <stdint.h>

/* Each adapter knows the exact prototype. A null address chooses
   the directly compiled reference operation for comparison. */
typedef int32_t (*add_fn)(int32_t, int32_t);
typedef double (*scale_fn)(double, double);
typedef void *(*select_fn)(void *, int32_t);
typedef int32_t (*split_fn)(int32_t, int32_t *);

static int32_t add(int32_t a, int32_t b) { return a + b; }
static double scale(double x, double k) { return x * k; }
static void *item(void *p, int32_t i) { return (int32_t *)p + i; }
static int32_t split(int32_t n, int32_t *r) {
    *r = n % 4;
    return n / 4;
}

int32_t apply_add(void *f, int32_t a, int32_t b) {
    return (f ? (add_fn)f : add)(a, b);
}
double apply_scale(void *f, double x, double k) {
    return (f ? (scale_fn)f : scale)(x, k);
}
void *apply_select(void *f, void *p, int32_t i) {
    return (f ? (select_fn)f : item)(p, i);
}
int32_t apply_split(void *f, int32_t n, int32_t *r) {
    return (f ? (split_fn)f : split)(n, r);
}
