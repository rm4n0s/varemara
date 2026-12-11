#include "driver.h"

int main(void) {
    vr_ctx ctx = {0};
    vr_ctx *c = &ctx;

    printf("names %lld\n", I(main_names(c, 10, 20)));

    vr_string s = main_bytes(c);
    printf("bytes %lld:", I(s.len));
    for (int64_t i = 0; i < s.len; i++) {
        printf(" %02x", s.data[i]);
    }
    printf("\n");

    printf("sizes %lld sizeof %d %d\n", I(main_sizes(c)), (int)sizeof(main_Nothing), (int)sizeof(main_Holder));
    main_Nothing n = main_nothing(c);
    printf("passNothing %lld\n", I(main_passNothing(c, n, 42)));
    printf("warnings %lld\n", I(main_warnings(c, 0, 100, 1.5)));
    /* What the pointer is worth is not defined: gcc gives NULL. */
    (void)main_escapes(c);
    main_unusedThings(c, 1, 2, 3);
    return 0;
}
