#include "driver.h"

static vr_string text(const char *s) {
    vr_string v = {(uint8_t *)s, (int64_t)strlen(s)};
    return v;
}

/* The empty string has no bytes, and may have no pointer to them. */
static void show(vr_string s) {
    printf("[");
    if (s.len > 0) {
        fwrite(s.data, 1, (size_t)s.len, stdout);
    }
    printf("(%lld)] ", I(s.len));
}

int main(void) {
    vr_ctx ctx = {0};
    vr_ctx *c = &ctx;
    main_init(c);

    printf("structs %lld\n", I(main_structs(c)));
    main_Point p = {3, 4};
    main_Point q = main_swapFields(c, p);
    printf("swapFields %lld %lld (%lld %lld)\n", I(q.x), I(q.y), I(p.x), I(p.y));
    int64_t g1 = main_globals(c);
    int64_t g2 = main_globals(c);
    printf("globals %lld %lld\n", I(g1), I(g2));
    printf("arrays %lld %lld\n", I(main_arrays(c, 1)), I(main_arrays(c, 2)));
    printf("arrayValues %lld\n", I(main_arrayValues(c)));
    printf("slices %lld\n", I(main_slices(c, 2, 5)));
    printf("primesSum %lld literalSlice %lld\n", I(main_primesSum(c)), I(main_literalSlice(c, 5)));
    printf("copies %lld\n", I(main_copies(c)));
    printf("ranges %lld\n", I(main_ranges(c)));
    printf("equal %lld\n", I(main_equal(c, 1, 2)));
    printf("packed %llu sizeof %d\n", U(main_packed(c, 3, 4000000000u)), (int)sizeof(main_Header));

    printf("pick ");
    show(main_pick(c, 0));
    show(main_pick(c, 1));
    show(main_pick(c, 2));
    printf("\n");
    printf("sameText %d %d %d\n", main_sameText(c, text("abc"), text("abc")), main_sameText(c, text("abc"), text("abd")), main_sameText(c, text(""), text("")));
    printf("order %lld %lld %lld %lld\n", I(main_order(c, text("abc"), text("abd"))), I(main_order(c, text("b"), text("abc"))), I(main_order(c, text("ab"), text("abc"))), I(main_order(c, text("x"), text("x"))));
    printf("word %lld %lld %lld %lld %lld\n", I(main_word(c, text("one"))), I(main_word(c, text("two"))), I(main_word(c, text("zwei"))), I(main_word(c, text(""))), I(main_word(c, text("three"))));
    printf("people %lld\n", I(main_people(c)));

    printf("results %lld chain %lld pointers %lld\n", I(main_results(c)), I(main_chain(c)), I(main_pointers(c)));
    printf("hidden %lld\n", I(main_hidden(c, 3)));
    printf("orderOf %lld readFirst %lld assignOrder %lld\n", I(main_orderOf(c)), I(main_readFirst(c)), I(main_assignOrder(c)));
    return 0;
}
