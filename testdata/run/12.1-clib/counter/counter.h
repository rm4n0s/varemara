// A small library of C: a counter with a name and a limit.
#ifndef COUNTER_H
#define COUNTER_H

#include <stddef.h>
#include <stdint.h>

#define COUNTER_VERSION 3
#define COUNTER_NAME "counter"
#define COUNTER_MAX INT64_C(1000000000000)
#define COUNTER_STEP 0.25

enum { COUNTER_OK = 0, COUNTER_FULL = -1, COUNTER_NO_NAME = -2 };

struct counter {
    int64_t value;
    int64_t limit;
    double weight;
    char name[16];
    uint8_t steps;
};

int counter_init(struct counter *c, const char *name, int64_t limit);
int counter_add(struct counter *c, int64_t n);
const char *counter_name(const struct counter *c);
double counter_weight(const struct counter *c, float factor);
void counter_fill(uint16_t *list, size_t n, uint16_t first);
unsigned counter_hash(const unsigned char *bytes, size_t n);
static inline int counter_twice(int n) { return 2 * n; }

#endif
