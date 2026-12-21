#include "driver.h"

int main(void) {
    vr_ctx ctx = {0};
    vr_ctx *c = &ctx;
    double zero = 0;

    printf("deep %lld %lld %lld %lld\n", I(main_deep(c, 4, -1)), I(main_deep(c, 6, 112)), I(main_deep(c, 9, 999)), I(main_deep(c, 0, 0)));
    main_trace = 0;
    printf("deferred %lld", I(main_deferred(c, -1)));
    printf(" %lld", I(main_deferred(c, 0)));
    printf(" %lld", I(main_deferred(c, 1)));
    printf(" trace %lld\n", I(main_trace));
    printf("named %lld %lld\n", I(main_named(c, 3)), I(main_named(c, 0)));
    main_trace = 0;
    main_early(c, 1);
    main_early(c, 0);
    printf("early %lld\n", I(main_trace));
    printf("halves %lld %lld\n", I(main_halves(c, 100)), I(main_halves(c, zero / zero)));
    printf("small %lld %lld\n", I(main_small(c, 100)), I(main_small(c, zero / zero)));
    printf("first %lld\n", I(main_three(c)));
    printf("never %lld\n", I(main_never(c, 2)));
    return 0;
}
