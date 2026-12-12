#include "counter.h"

#include <string.h>

int counter_init(struct counter *c, const char *name, int64_t limit) {
    if (name[0] == 0) {
        return COUNTER_NO_NAME;
    }
    memset(c, 0, sizeof *c);
    strncpy(c->name, name, sizeof c->name - 1);
    c->limit = limit;
    c->weight = 1;
    return COUNTER_OK;
}

int counter_add(struct counter *c, int64_t n) {
    if (c->value + n > c->limit) {
        return COUNTER_FULL;
    }
    c->value += n;
    c->steps++;
    c->weight += COUNTER_STEP;
    return COUNTER_OK;
}

const char *counter_name(const struct counter *c) { return c->name; }

double counter_weight(const struct counter *c, float factor) { return c->weight * factor; }

void counter_fill(uint16_t *list, size_t n, uint16_t first) {
    for (size_t i = 0; i < n; i++) {
        list[i] = (uint16_t)(first + i);
    }
}

unsigned counter_hash(const unsigned char *bytes, size_t n) {
    unsigned h = 2166136261u;
    for (size_t i = 0; i < n; i++) {
        h = (h ^ bytes[i]) * 16777619u;
    }
    return h;
}
