#include "driver.h"

static void show8(const char *name, vr_I32x8 v) {
    printf("%s", name);
    for (int i = 0; i < 8; i++) {
        printf(" %lld", I(v[i]));
    }
    printf("\n");
}

int main(void) {
    vr_ctx ctx = {0};
    vr_ctx *c = &ctx;

    vr_F32x4 f = main_arith(c, (vr_F32x4){1, 2, 3, 4}, (vr_F32x4){2, 2, -2, 0.5f});
    printf("arith %g %g %g %g\n", f[0], f[1], f[2], f[3]);
    vr_U8x16 u = main_bits(c, (vr_U8x16){0, 1, 0xF0, 255}, (vr_U8x16){1, 3, 0x3C, 0});
    printf("bits %u %u %u %u\n", u[0], u[1], u[2], u[3]);
    vr_I16x8 s = main_shifts(c, (vr_I16x8){1, -1, 32767, -32768, 100, 0, 7, -7}, 1);
    printf("shifts %d %d %d %d %d %d %d %d\n", s[0], s[1], s[2], s[3], s[4], s[5], s[6], s[7]);
    s = main_shifts(c, (vr_I16x8){1, -1, 32767, -32768, 100, 0, 7, -7}, 65536 + 1);
    printf("shifts %d %d %d %d %d %d %d %d\n", s[0], s[1], s[2], s[3], s[4], s[5], s[6], s[7]);

    vr_I32x8 v = {1, 2, 3, 4, 5, 6, 7, INT32_MAX};
    vr_I32x8 w = v;
    show8("add", VR_TAKE(vr_I32x8, main_add(c, &w, VR_PASS(vr_I32x8, v))));
    show8("in place", w);
    main_One o = {v};
    show8("twice", VR_TAKE(main_One, main_twice(c, VR_PASS(main_One, o))).v);
    show8("call", VR_TAKE(vr_I32x8, main_call(c, VR_PASS(vr_I32x8, v))));

    main_Pair p = {{1, 2}, 4, {0, 0, 0, 10}};
    printf("elements %g %g\n", main_elements(c, p, 0), main_elements(c, p, 1));
    PANICS(main_elements(c, p, 2));
    printf("row %lld %lld\n", I(main_row(c, 0, 7)), I(main_row(c, 1, 0)));

    show8("clamp", VR_TAKE(vr_I32x8, main_clamp(c, VR_PASS(vr_I32x8, v), VR_PASS(vr_I32x8, ((vr_I32x8){3, 3, 3, 3, 3, 3, 3, 3})), VR_PASS(vr_I32x8, ((vr_I32x8){6, 6, 6, 6, 6, 6, 6, 6})))));

    float data[7] = {1, 2, 3, 4, 5, 6, 7};
    for (int64_t n = 0; n <= 7; n++) {
        printf("sum %lld %g\n", I(n), main_sum(c, (vr_slice){data, n, n}));
    }
    uint16_t out[12] = {0};
    main_fill(c, (vr_slice){out, 11, 12}, 40000);
    printf("fill %u %u %u %u\n", out[0], out[7], out[10], out[11]);
    PANICS(main_fill(c, (vr_slice){out, 7, 12}, 1));
    return 0;
}
