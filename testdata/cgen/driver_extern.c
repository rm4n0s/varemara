/* Strict C declares the two functions itself, with a uint64_t that is no size_t on macOS. */
#define strlen strlen_of_the_header
#define memset memset_of_the_header
#include "driver.h"
#undef strlen
#undef memset

int main(void) {
    vr_ctx ctx = {0};
    vr_ctx *c = &ctx;

    printf("absolute %d %d\n", (int)main_absolute(c, -7), (int)main_absolute(c, 7));

    uint8_t text[] = "varemara";
    printf("length %llu\n", U(main_length(c, text)));

    vr_array_1 buf = {{0}};
    printf("fill %d", (int)main_fill(c, &buf, 'x', 3));
    for (int i = 0; i < 8; i++) {
        printf(" %d", (int)buf.a[i]);
    }
    printf("\n");

    printf("sign %g %g\n", main_sign(c, 3.0, -1.0), main_sign(c, -2.5, 1.0));

    main_pair p = {1, 2, 3};
    printf("second %lld\n", I(main_second(c, &p)));
    printf("owner %d\n", (int)(main_owner(c, &p.c) == &p));
    printf("distance %llu\n", U(main_distance(c, &p.b, (int64_t *)&p.c)));
    printf("fromNumber %d %d\n", (int)(main_fromNumber(c, 0) == NULL), (int)(main_fromNumber(c, (uint64_t)(uintptr_t)&p) == (void *)&p));
    printf("step %d\n", (int)(main_step(c, &p, 16) == (void *)&p.c));
    printf("sizes %llu\n", U(main_sizes(c)));
    return 0;
}
