/*
 * The product of two numbers of 128 bits, under the name that clang calls it by. For
 * a processor without such a product it finds the four products of a multiplication
 * of 64 bits by hand, makes one of 128 bits of them, and calls this function, which a
 * library of the compiler has elsewhere. Without optnone it would find them here too.
 */
__attribute__((noinline, optnone)) void __multi3(uint64_t *result, uint64_t a, uint64_t a_high, uint64_t b, uint64_t b_high); /* E-22 */
void __multi3(uint64_t *result, uint64_t a, uint64_t a_high, uint64_t b, uint64_t b_high) { /* E-22 */
    const uint64_t low = UINT64_C(0xffffffff);
    const uint64_t c = a & low, d = a >> 32, e = b & low, f = b >> 32;
    const uint64_t m = d * e + ((c * e) >> 32);
    const uint64_t n = c * f + (m & low);
    result[0] = a * b;
    result[1] = d * f + (m >> 32) + (n >> 32) + a * b_high + a_high * b;
}
