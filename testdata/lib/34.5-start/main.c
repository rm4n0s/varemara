/* A program of C whose library prints before main starts. */
#include "start.h"
#include <stdio.h>

int main(void) {
    fprintf(stderr, "main of C\n");
    start_calls();
    int32_t n = start_calls();
    fprintf(stderr, "%d calls, %lld\n", n, (long long)start_twice(21));
    return 0;
}
