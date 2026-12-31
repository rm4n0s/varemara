#include "payload.h"

void set_payload(union payload *p, uint64_t bits) {
    p->bits = bits;
}

uint64_t payload_bits(const union payload *p) {
    return p->bits;
}

uint32_t pair_count(const Pair *p) {
    return p->count;
}
