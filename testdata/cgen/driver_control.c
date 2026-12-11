#include "driver.h"

int main(void) {
    vr_ctx ctx = {0};
    vr_ctx *c = &ctx;

    printf("abs %lld %lld %lld\n", I(main_abs(c, -5)), I(main_abs(c, 0)), I(main_abs(c, 7)));
    printf("sum %lld %lld %lld\n", I(main_sum(c, 10)), I(main_sum(c, 100)), I(main_sum(c, 0)));
    printf("forever %lld\n", I(main_forever(c)));
    printf("while %lld %lld %lld\n", I(main_while(c, 100)), I(main_while(c, 1)), I(main_while(c, 0)));
    printf("labels %lld %lld\n", I(main_labelsOf(c, 1, 2, 3, 4, -1, 6, 7, 0, 9)), I(main_labelsOf(c, 1, 1, 1, 1, 1, 1, 1, 1, 1)));
    printf("kind %lld %lld %lld %lld %lld\n", I(main_kind(c, 1)), I(main_kind(c, 2)), I(main_kind(c, 3)), I(main_kind(c, 4)), I(main_kind(c, 9)));
    printf("grade %lld %lld %lld %lld\n", I(main_grade(c, 95)), I(main_grade(c, 60)), I(main_grade(c, 77)), I(main_grade(c, 10)));
    printf("withInit %lld %lld %lld\n", I(main_withInit(c, 2, 3)), I(main_withInit(c, -1, -1)), I(main_withInit(c, -3, 1)));
    printf("scopes %lld\n", I(main_scopes(c)));
    printf("mixed %lld %lld\n", I(main_mixed(c, 4)), I(main_mixed(c, 20)));
    printf("collatz %lld %lld\n", I(main_collatz(c, 27)), I(main_collatz(c, 1)));
    return 0;
}
