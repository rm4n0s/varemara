#include "driver.h"

/* A function of C with the form of the code of a function value. */
static int64_t triple(vr_ctx *ctx, void *env, int64_t n) {
    (void)ctx;
    (void)env;
    return 3 * n;
}

/* One that uses env: C can make a closure too. */
static int64_t add_env(vr_ctx *ctx, void *env, int64_t n) {
    (void)ctx;
    return n + *(int64_t *)env;
}

typedef int64_t (*unary)(vr_ctx *, void *, int64_t);
typedef void (*two_results)(vr_ctx *, void *, int64_t, int64_t, int64_t *, int64_t *);

int main(void) {
    vr_ctx ctx = {0};
    vr_ctx *c = &ctx;
    int64_t q, r;

    main_init(c);

    /* Values made in C, called by the program. */
    vr_func from_c = {(void *)triple, NULL};
    int64_t offset = 100;
    vr_func with_env = {(void *)add_env, &offset};
    printf("apply %lld %lld\n", I(main_apply(c, from_c, 5)), I(main_apply(c, with_env, 5)));

    /* Values made by the program, called from C. */
    vr_func dbl = main_getDouble(c);
    printf("double %lld env %d\n", I(((unary)dbl.code)(c, dbl.env, 21)), (int)(dbl.env != NULL));
    vr_func dm = main_getDivmod(c);
    ((two_results)dm.code)(c, dm.env, 17, 5, &q, &r);
    int64_t results = main_results(c, dm, 17, 5);
    printf("divmod %lld %lld results %lld\n", I(q), I(r), I(results));
    vr_func sq = main_getSquare(c);
    printf("square %lld %lld\n", I(((unary)sq.code)(c, sq.env, 9)), I(main_apply(c, sq, 7)));

    printf("counting %lld\n", I(main_counting(c, 10, 4)));
    printf("scaled %lld\n", I(main_scaled(c, 6, 7)));
    printf("nested %lld\n", I(main_nested(c, 5)));

    main_Counter counter = {5};
    int64_t bound = main_bound(c, &counter, 3); /* before counter.n is read */
    printf("bound %lld n %lld\n", I(bound), I(counter.n));
    printf("fromInterface %lld\n", I(main_fromInterface(c, &counter)));
    printf("expressions %lld\n", I(main_expressions(c, &counter)));
    printf("fromStart %lld\n", I(main_fromStart(c, 41)));

    vr_func none = {NULL, NULL};
    printf("isNil %d %d\n", (int)main_isNil(c, none), (int)main_isNil(c, dbl));

    /* A nil function value that is called, and the method value of an
       interface that holds nothing. */
    PANICS(main_callNil(c));
    PANICS(main_nilMethodValue(c));
    return 0;
}
