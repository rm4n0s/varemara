#include "driver.h"

int main(void) {
    vr_ctx ctx = {0};
    vr_ctx *c = &ctx;

    main_init(c);
    printf("ofRect %lld\n", I(main_ofRect(c, 3, 5)));

    main_Square sq = {4};
    int64_t of_square = main_ofSquare(c, &sq);
    printf("ofSquare %lld side %lld\n", I(of_square), I(sq.side));

    printf("ofUnit %lld %lld\n", I(main_ofUnit(c, 7)), I(main_ofUnit(c, -128)));
    printf("nothing %d\n", (int)main_nothing(c));
    printf("ofKept %lld\n", I(main_ofKept(c)));

    /* What the Itab of Rect holds: the two descriptions and the methods. */
    printf("itab %d %d\n", (int)(main_kept.tab != NULL), (int)(main_kept.data != NULL));

    /* A method of an interface that holds nothing is the panic 6. */
    main_ofNothing(c);
    printf("not reached\n");
    return 0;
}
