#include "driver.h"

static void ints(vr_ctx *c, double f) {
    int8_t a = 0;
    int16_t b = 0;
    int32_t d = 0;
    int64_t e = 0;
    main_toInts(c, f, &a, &b, &d, &e);
    if (f != f) {
        printf("toInts(nan) %lld %lld %lld %lld\n", I(a), I(b), I(d), I(e));
        return;
    }
    printf("toInts(%g) %lld %lld %lld %lld\n", f, I(a), I(b), I(d), I(e));
}

static void uints(vr_ctx *c, double f) {
    uint8_t a = 0;
    uint16_t b = 0;
    uint32_t d = 0;
    uint64_t e = 0;
    main_toUints(c, f, &a, &b, &d, &e);
    if (f != f) {
        printf("toUints(nan) %llu %llu %llu %llu\n", U(a), U(b), U(d), U(e));
        return;
    }
    printf("toUints(%g) %llu %llu %llu %llu\n", f, U(a), U(b), U(d), U(e));
}

int main(void) {
    vr_ctx ctx = {0};
    vr_ctx *c = &ctx;

    int64_t w[6] = {0};
    main_widen(c, -1, 255, INT16_MIN, 65535, INT32_MIN, UINT32_MAX, &w[0], &w[1], &w[2], &w[3], &w[4], &w[5]);
    printf("widen %lld %lld %lld %lld %lld %lld\n", I(w[0]), I(w[1]), I(w[2]), I(w[3]), I(w[4]), I(w[5]));

    int8_t n8 = 0;
    uint8_t nu8 = 0;
    int16_t n16 = 0;
    uint16_t nu16 = 0;
    int32_t n32 = 0;
    uint32_t nu32 = 0;
    main_narrow(c, INT64_C(0x123456789abcdef0), &n8, &nu8, &n16, &nu16, &n32, &nu32);
    printf("narrow %lld %llu %lld %llu %lld %llu\n", I(n8), U(nu8), I(n16), U(nu16), I(n32), U(nu32));
    main_narrow(c, -1, &n8, &nu8, &n16, &nu16, &n32, &nu32);
    printf("narrow %lld %llu %lld %llu %lld %llu\n", I(n8), U(nu8), I(n16), U(nu16), I(n32), U(nu32));

    uint8_t s0 = 0;
    int8_t s1 = 0;
    uint64_t s2 = 0;
    int64_t s3 = 0;
    main_signs(c, -1, 200, &s0, &s1, &s2, &s3);
    printf("signs %llu %lld %llu %lld\n", U(s0), I(s1), U(s2), I(s3));

    double f0 = 0, f1 = 0;
    float f2 = 0;
    main_toFloat(c, INT64_MAX, UINT64_MAX, 16777217, &f0, &f1, &f2);
    printf("toFloat %.17g %.17g %.9g\n", f0, f1, (double)f2);
    main_floatWidth(c, 0.1, 0.1f, &f2, &f0);
    printf("floatWidth %.9g %.17g\n", (double)f2, f0);

    double zero = 0.0;
    double nan = zero / zero;
    double inf = 1.0 / zero;
    ints(c, 3.99);
    ints(c, -3.99);
    ints(c, 127.9);
    ints(c, 128.0);
    ints(c, -128.9);
    ints(c, -129.0);
    ints(c, 1e10);
    ints(c, -1e10);
    ints(c, 9223372036854775807.0);
    ints(c, 9223372036854774784.0);
    ints(c, -9223372036854775808.0);
    ints(c, 1e30);
    ints(c, -1e30);
    ints(c, inf);
    ints(c, -inf);
    ints(c, nan);

    uints(c, -0.5);
    uints(c, -5.0);
    uints(c, 255.9);
    uints(c, 256.0);
    uints(c, 9223372036854775808.0);
    uints(c, 18446744073709549568.0);
    uints(c, 18446744073709551616.0);
    uints(c, 1e30);
    uints(c, inf);
    uints(c, -inf);
    uints(c, nan);

    int32_t g0 = 0;
    uint8_t g1 = 0;
    main_fromFloat32(c, 3e9f, &g0, &g1);
    printf("fromFloat32 %lld %llu\n", I(g0), U(g1));
    main_fromFloat32(c, -1.5f, &g0, &g1);
    printf("fromFloat32 %lld %llu\n", I(g0), U(g1));

    double t0 = 0, t2 = 0;
    int64_t t1 = 0;
    main_namedTypes(c, 36.6, 65535, &t0, &t1, &t2);
    printf("namedTypes %g %lld %g\n", t0, I(t1), t2);
    return 0;
}
