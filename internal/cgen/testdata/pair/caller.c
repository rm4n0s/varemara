#include <stdint.h>
#include <stdio.h>

int64_t compute(int64_t x);

int main(void) {
    printf("%lld\n", (long long)compute(20));
    return 0;
}
