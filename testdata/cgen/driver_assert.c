#include "driver.h"

/*
 * The functions of the runtime that step 4.3 calls, in C: they read the
 * descriptions and the Itabs that the compiler wrote.
 */
static int uncomparable;

static const runtime_Type_1 *held(void *tab) {
    return tab == NULL ? NULL : (const runtime_Type_1 *)((itab0_1 *)tab)->typ;
}

void *runtime_convItab(vr_ctx *ctx, void *target, void *tab) {
    (void)ctx;
    const runtime_Type_1 *typ = held(tab);
    if (typ == NULL) {
        return NULL;
    }
    for (int64_t i = 0; i < typ->Itabs.len; i++) {
        void *it = ((void **)typ->Itabs.data)[i];
        if (((itab0_1 *)it)->iface == target) {
            return it;
        }
    }
    return NULL;
}

void runtime_panicAssert(vr_ctx *ctx, void *have, void *want, int64_t place) {
    (void)ctx;
    (void)place;
    const runtime_Type_1 *h = have;
    const runtime_Type_1 *w = want;
    if (h == NULL) {
        printf("assert: nil");
    } else {
        printf("assert: %.*s", (int)h->Name.len, (const char *)h->Name.data);
    }
    printf(" is not %.*s\n", (int)w->Name.len, (const char *)w->Name.data);
    fflush(stdout);
    if (vr_recovering) {
        vr_recovering = 0;
        longjmp(vr_recover, 1);
    }
    exit(2);
}

void *runtime_assertItab(vr_ctx *ctx, void *target, void *tab, int64_t place) {
    void *it = runtime_convItab(ctx, target, tab);
    if (it == NULL) {
        runtime_panicAssert(ctx, (void *)held(tab), target, place);
    }
    return it;
}

bool runtime_ifaceEqual(vr_ctx *ctx, void *tab_a, void *data_a, void *tab_b, void *data_b) {
    if (tab_a == NULL || tab_b == NULL) {
        return tab_a == tab_b;
    }
    const runtime_Type_1 *typ = held(tab_a);
    if (typ != held(tab_b)) {
        return false;
    }
    if (typ->Equal == NULL) {
        uncomparable = 1; /* the runtime ends the program here */
        return false;
    }
    if (typ->Kind == 17) { /* a pointer: the data word is the value */
        return data_a == data_b;
    }
    return ((bool (*)(vr_ctx *, void *, void *))typ->Equal)(ctx, data_a, data_b);
}

#define VALUES 17

int main(void) {
    vr_ctx ctx = {0};
    vr_ctx *c = &ctx;
    int64_t n;
    bool ok;

    main_init(c);

    printf("intOf %lld\n", I(main_intOf(c, 1)));
    PANICS(main_intOf(c, 2));
    PANICS(main_intOf(c, 0));
    PANICS(main_intOf(c, 16));

    printf("rectOf %lld\n", I(main_rectOf(c, 3)));
    PANICS(main_rectOf(c, 4));

    static const int64_t squares[] = {4, 3, 0};
    for (int i = 0; i < 3; i++) {
        main_squareOf(c, squares[i], &n, &ok);
        printf("squareOf %lld: %lld %d\n", I(squares[i]), I(n), (int)ok);
    }

    printf("nameOf %d\n", (int)main_nameOf(c, 4));
    PANICS(main_nameOf(c, 3));
    PANICS(main_nameOf(c, 0));

    static const int64_t shapes[] = {3, 4, 1, 0};
    for (int i = 0; i < 4; i++) {
        main_shapeOf(c, shapes[i], &n, &ok);
        printf("shapeOf %lld: %lld %d\n", I(shapes[i]), I(n), (int)ok);
    }

    printf("kindOf");
    for (int64_t i = 0; i < VALUES; i++) {
        printf(" %lld", I(main_kindOf(c, i)));
    }
    printf("\n");

    /* Every value against every value; x where the types cannot be compared. */
    for (int64_t i = 0; i < VALUES; i++) {
        for (int64_t j = 0; j < VALUES; j++) {
            uncomparable = 0;
            bool eq = main_same(c, i, j);
            bool ne = main_differ(c, i, j);
            if (uncomparable) {
                putchar('x');
            } else if (eq == ne) {
                putchar('?'); /* == and != must disagree */
            } else {
                putchar(eq ? '1' : '0');
            }
        }
        putchar('\n');
    }

    printf("isSeven %d %d %d %d\n", (int)main_isSeven(c, 1), (int)main_isSeven(c, 16), (int)main_isSeven(c, 0), (int)main_isSeven(c, 2));
    return 0;
}
