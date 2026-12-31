#include <stdint.h>

union payload {
    uint64_t bits;
    double value;
};

typedef union {
    uint32_t count;
    uint16_t words[2];
} Pair;

void set_payload(union payload *p, uint64_t bits);
uint64_t payload_bits(const union payload *p);
uint32_t pair_count(const Pair *p);
