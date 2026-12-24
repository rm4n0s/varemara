/* A program of C that calls the library from two threads. */
#include "tally.h"
#include <pthread.h>
#include <stdio.h>
#include <string.h>

static void *work(void *arg) {
    char out[64];
    for (int i = 0; i < 1000; i++) {
        tally_count(3);
        if (tally_repeat((uint8_t *)out, sizeof out, arg, 3) != 6 || strlen(out) != 6 || memcmp(out, arg, 2) != 0) {
            return "a wrong string";
        }
    }
    return NULL;
}

int main(void) {
    printf("add %d\n", tally_add(40, 2));
    printf("sum %lld %lld\n", (long long)tally_sum(100), (long long)tally_sum(101));
    pthread_t one, two;
    if (pthread_create(&one, NULL, work, "ab") != 0 || pthread_create(&two, NULL, work, "cd") != 0) {
        return 1;
    }
    void *first, *second;
    pthread_join(one, &first);
    pthread_join(two, &second);
    printf("threads: %s, %s\n", first == NULL ? "well" : (char *)first, second == NULL ? "well" : (char *)second);
    printf("total %lld\n", (long long)tally_total());
    float f = 3;
    printf("mean %.2f %.2f\n", tally_mean(&f, NULL, 1, &f, NULL, 2), tally_mean(NULL, NULL, 7, NULL, NULL, 65535));
    char small[4];
    printf("no room %d\n", tally_repeat((uint8_t *)small, sizeof small, (uint8_t *)"abcd", 1));
    return 0;
}
