#include "driver.h"

int main(void) {
    vr_ctx ctx = {0};
    vr_ctx *c = &ctx;

    printf("divide %lld\n", I(main_divide(c, 7, 2)));
    PANICS(main_divide(c, 7, 0));
    PANICS(main_remainder(c, 1, 0));

    printf("index %lld %lld\n", I(main_index(c, 0)), I(main_index(c, 3)));
    PANICS(main_index(c, 4));
    PANICS(main_index(c, -1));
    PANICS(main_unsignedIndex(c, UINT64_C(1) << 63));
    PANICS(main_unsignedIndex(c, 4));

    printf("indexSlice %lld\n", I(main_indexSlice(c, 2, 1)));
    PANICS(main_indexSlice(c, 2, 2));
    PANICS(main_indexSlice(c, 0, 0));

    printf("slice %lld %lld %lld\n", I(main_slice(c, 1, 3)), I(main_slice(c, 4, 4)), I(main_slice(c, 0, 0)));
    PANICS(main_slice(c, 3, 1));
    PANICS(main_slice(c, 0, 5));
    PANICS(main_slice(c, -1, 2));

    printf("slice3 %lld %lld\n", I(main_slice3(c, 2, 3)), I(main_slice3(c, 4, 4)));
    PANICS(main_slice3(c, 3, 2));
    PANICS(main_slice3(c, 2, 5));

    printf("reslice %lld\n", I(main_reslice(c, 2, 6)));
    PANICS(main_reslice(c, 2, 9));

    printf("shift %lld\n", I(main_shift(c, 1, 4)));
    PANICS(main_shift(c, 1, -1));

    PANICS(main_before(c, 9));
    printf("before: trace %lld\n", I(main_traced(c)));
    PANICS(main_after(c, 0));
    printf("after: trace %lld\n", I(main_traced(c)));

    /* A panic that nothing catches ends the program with the code 2. */
    main_divide(c, 1, 0);
    printf("not reached\n");
    return 0;
}
