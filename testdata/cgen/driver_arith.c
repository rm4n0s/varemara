#include "driver.h"

int main(void) {
    vr_ctx ctx = {0};
    vr_ctx *c = &ctx;

    printf("add8 %lld %lld\n", I(main_add8(c, 127, 1)), I(main_add8(c, -128, -1)));
    printf("sub8 %lld %lld\n", I(main_sub8(c, -128, 1)), I(main_sub8(c, 127, -1)));
    printf("mul8 %lld %lld %lld\n", I(main_mul8(c, 127, 2)), I(main_mul8(c, -128, -1)), I(main_mul8(c, 16, 16)));
    printf("div8 %lld %lld %lld\n", I(main_div8(c, -128, -1)), I(main_div8(c, -7, 2)), I(main_div8(c, 7, -2)));
    printf("rem8 %lld %lld %lld\n", I(main_rem8(c, -128, -1)), I(main_rem8(c, -7, 2)), I(main_rem8(c, 7, -2)));
    printf("neg8 %lld %lld\n", I(main_neg8(c, -128)), I(main_neg8(c, 5)));
    printf("addu8 %llu subu8 %llu\n", U(main_addu8(c, 255, 1)), U(main_subu8(c, 0, 1)));
    printf("mulu8 %llu %llu divu8 %llu\n", U(main_mulu8(c, 16, 16)), U(main_mulu8(c, 255, 255)), U(main_divu8(c, 255, 2)));

    printf("add16 %lld\n", I(main_add16(c, 32767, 1)));
    printf("mul16 %lld %lld\n", I(main_mul16(c, -32768, -1)), I(main_mul16(c, 256, 256)));
    printf("div16 %lld rem16 %lld\n", I(main_div16(c, -32768, -1)), I(main_rem16(c, -32768, -1)));
    printf("mulu16 %llu subu16 %llu\n", U(main_mulu16(c, 65535, 65535)), U(main_subu16(c, 0, 1)));

    printf("add32 %lld sub32 %lld\n", I(main_add32(c, INT32_MAX, 1)), I(main_sub32(c, INT32_MIN, 1)));
    printf("mul32 %lld %lld\n", I(main_mul32(c, 65536, 65536)), I(main_mul32(c, INT32_MIN, -1)));
    printf("div32 %lld rem32 %lld neg32 %lld\n", I(main_div32(c, INT32_MIN, -1)), I(main_rem32(c, INT32_MIN, -1)), I(main_neg32(c, INT32_MIN)));
    printf("mulu32 %llu divu32 %llu remu32 %llu\n", U(main_mulu32(c, UINT32_MAX, UINT32_MAX)), U(main_divu32(c, UINT32_MAX, 2)), U(main_remu32(c, UINT32_MAX, 10)));

    printf("add64 %lld sub64 %lld\n", I(main_add64(c, INT64_MAX, 1)), I(main_sub64(c, INT64_MIN, 1)));
    printf("mul64 %lld %lld\n", I(main_mul64(c, INT64_MAX, 2)), I(main_mul64(c, INT64_MIN, -1)));
    printf("div64 %lld rem64 %lld neg64 %lld\n", I(main_div64(c, INT64_MIN, -1)), I(main_rem64(c, INT64_MIN, -1)), I(main_neg64(c, INT64_MIN)));
    printf("div64 %lld %lld rem64 %lld %lld\n", I(main_div64(c, -7, 2)), I(main_div64(c, 7, -2)), I(main_rem64(c, -7, 2)), I(main_rem64(c, 7, -2)));
    printf("addu64 %llu mulu64 %llu\n", U(main_addu64(c, UINT64_MAX, 1)), U(main_mulu64(c, UINT64_MAX, UINT64_MAX)));
    printf("divu64 %llu remu64 %llu\n", U(main_divu64(c, UINT64_MAX, 3)), U(main_remu64(c, UINT64_MAX, 10)));

    printf("bits %08llx bits8 %lld %lld\n", U(main_bits(c, 0x12345678u, 0x00ff00ffu)), I(main_bits8(c, 85, -86)), I(main_bits8(c, 127, 1)));

    int8_t a = 0;
    uint16_t u = 0;
    main_incdec(c, 127, 0, &a, &u);
    printf("incdec %lld %llu\n", I(a), U(u));
    printf("compound %lld %lld\n", I(main_compound(c, 10)), I(main_compound(c, -7)));

    printf("floats %g floats32 %g\n", main_floats(c, 1.5, 0.5), (double)main_floats32(c, 3.0f, 2.0f));
    double inf = main_divf(c, 1.0, 0.0);
    double nan = main_divf(c, 0.0, 0.0);
    printf("divf %g %g nan %d\n", inf, main_divf(c, -1.0, 0.0), nan != nan);
    printf("compare %lld %lld\n", I(main_compare(c, 1, 2, 1, 2, 1.0, 2.0)), I(main_compare(c, -1, -1, 4000000000u, 3, nan, nan)));

    int8_t k8 = 0;
    uint8_t ku8 = 0;
    int16_t k16 = 0;
    uint32_t ku32 = 0;
    int64_t k64 = 0;
    uint64_t ku64 = 0;
    float kf32 = 0;
    double kf64 = 0;
    main_constants(c, &k8, &ku8, &k16, &ku32, &k64, &ku64, &kf32, &kf64);
    printf("constants %lld %llu %lld %llu %lld %llu %.9g %.17g\n", I(k8), U(ku8), I(k16), U(ku32), I(k64), U(ku64), (double)kf32, kf64);
    return 0;
}
