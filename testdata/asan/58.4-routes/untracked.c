#include <stdlib.h>

/* A block that the C library gives: no tracker of the program sees it. */
void *c_block(void) {
    return calloc(1, 64);
}

void c_release(void *p) {
    free(p);
}
