#include <stdint.h>

#ifdef _WIN32
#define API __declspec(dllexport)
#else
#define API __attribute__((visibility("default")))
#endif

API int32_t vare_value = 41;

API int32_t vare_add(int32_t a, int32_t b) { return a + b; }
API double vare_scale(double x, double factor) { return x * factor; }
API void *vare_select(void *base, int32_t index) { return (int32_t *)base + index; }
API int32_t vare_split(int32_t n, int32_t *rest) {
    *rest = n % 4;
    return n / 4;
}

typedef int32_t (*listener)(void *, int32_t);
API int32_t vare_dispatch(listener fn, void *user, int32_t n) {
    return fn(user, n);
}
