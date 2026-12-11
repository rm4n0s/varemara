#include "driver.h"

int main(void) {
    vr_ctx ctx = {0};
    vr_ctx *c = &ctx;

    printf("shl8 %lld %lld %lld %lld\n", I(main_shl8(c, 1, 7)), I(main_shl8(c, 1, 8)), I(main_shl8(c, -1, 3)), I(main_shl8(c, 3, 6)));
    printf("shr8 %lld %lld %lld %lld %lld\n", I(main_shr8(c, -128, 7)), I(main_shr8(c, -128, 8)), I(main_shr8(c, -128, 100)), I(main_shr8(c, 127, 8)), I(main_shr8(c, -128, 1)));
    printf("shlu8 %llu %llu shru8 %llu %llu\n", U(main_shlu8(c, 255, 4)), U(main_shlu8(c, 1, 8)), U(main_shru8(c, 255, 7)), U(main_shru8(c, 255, 8)));

    printf("shl16 %lld %lld shr16 %lld %lld\n", I(main_shl16(c, 1, 15)), I(main_shl16(c, 1, 16)), I(main_shr16(c, INT16_MIN, 15)), I(main_shr16(c, INT16_MIN, 16)));
    printf("shlu16 %llu shru16 %llu\n", U(main_shlu16(c, 0xffff, 8)), U(main_shru16(c, 0xffff, 16)));

    printf("shl32 %lld %lld %lld\n", I(main_shl32(c, 1, 31)), I(main_shl32(c, 1, 32)), I(main_shl32(c, -1, 31)));
    printf("shr32 %lld %lld %lld\n", I(main_shr32(c, INT32_MIN, 31)), I(main_shr32(c, INT32_MIN, 32)), I(main_shr32(c, INT32_MAX, 32)));
    printf("shlu32 %llu %llu shru32 %llu %llu\n", U(main_shlu32(c, 1, 31)), U(main_shlu32(c, 1, 32)), U(main_shru32(c, UINT32_MAX, 31)), U(main_shru32(c, UINT32_MAX, 32)));

    printf("shl64 %lld %lld %lld\n", I(main_shl64(c, 1, 63)), I(main_shl64(c, 1, 64)), I(main_shl64(c, 1, UINT64_C(1) << 40)));
    printf("shr64 %lld %lld %lld %lld\n", I(main_shr64(c, INT64_MIN, 63)), I(main_shr64(c, INT64_MIN, 64)), I(main_shr64(c, INT64_MAX, 64)), I(main_shr64(c, INT64_MIN, 1)));
    printf("shlu64 %llu %llu\n", U(main_shlu64(c, 1, 63)), U(main_shlu64(c, 1, 64)));
    printf("shru64 %llu %llu %llu\n", U(main_shru64(c, UINT64_MAX, 63)), U(main_shru64(c, UINT64_MAX, 64)), U(main_shru64(c, UINT64_MAX, UINT64_MAX)));

    int32_t r0 = 0, r1 = 0, r2 = 0, r5 = 0, r6 = 0;
    uint32_t r3 = 0, r4 = 0;
    main_constant(c, -5, 0x80000001u, &r0, &r1, &r2, &r3, &r4, &r5, &r6);
    printf("constant %lld %lld %lld %llu %llu %lld %lld\n", I(r0), I(r1), I(r2), U(r3), U(r4), I(r5), I(r6));

    printf("signedCount %lld %lld\n", I(main_signedCount(c, 1, 3)), I(main_signedCount(c, 1, 64)));
    PANICS(main_signedCount(c, 1, -1));
    printf("smallCount %llu %llu\n", U(main_smallCount(c, 256, 8)), U(main_smallCount(c, 1, 200)));
    printf("assign %llu\n", U(main_assign(c, 0x00ff, 12)));
    return 0;
}
