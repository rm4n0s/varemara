
/*
 * For a processor whose word has 32 bits: the upper half of the product of
 * two numbers of 64 bits, from the products of their halves. C has no number
 * of 128 bits there, or one whose multiplication is a function of a library
 * that this program is not linked with.
 */
VR_HELPER uint64_t vr_mulhigh_u64(uint64_t x, uint64_t y) {
    const uint64_t low = UINT64_C(0xffffffff);
    const uint64_t a = x & low, b = x >> 32, c = y & low, d = y >> 32;
    const uint64_t m = b * c + ((a * c) >> 32);
    const uint64_t n = a * d + (m & low);
    return b * d + (m >> 32) + (n >> 32);
}
