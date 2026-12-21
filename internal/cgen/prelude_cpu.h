
/*
 * What the processor has (section 5.4), as the bits of the package cpu.
 * The registers of AVX count only when the system saves them.
 */
#if defined(__x86_64__)
VR_HELPER void vr_cpuid(uint32_t leaf, uint32_t r[4]) {
    __asm__("cpuid" : "=a"(r[0]), "=b"(r[1]), "=c"(r[2]), "=d"(r[3]) : "a"(leaf), "c"(0));
}
VR_HELPER uint32_t vr_cpu_features(void) {
    uint32_t r[4], have = 0, last, lo = 0, hi = 0;
    vr_cpuid(0, r);
    last = r[0];
    vr_cpuid(1, r);
    if ((r[2] >> 27 & 1) != 0) { /* xgetbv is there */
        __asm__("xgetbv" : "=a"(lo), "=d"(hi) : "c"(0));
    }
    (void)hi;
    const bool ymm = (lo & 6) == 6;
    have |= (r[2] >> 9 & 1) << 0;         /* ssse3 */
    have |= (r[2] >> 19 & 1) << 1;        /* sse4.1 */
    have |= (r[2] >> 20 & 1) << 2;        /* sse4.2 */
    have |= (ymm ? r[2] >> 28 & 1 : 0) << 3; /* avx */
    have |= (r[2] >> 25 & 1) << 6;        /* aes */
    have |= (r[2] >> 1 & 1) << 7;         /* pclmul */
    if (last >= 7) {
        vr_cpuid(7, r);
        have |= (ymm ? r[1] >> 5 & 1 : 0) << 4; /* avx2 */
        have |= (r[1] >> 8 & 1) << 5;     /* bmi2 */
        have |= (r[1] >> 29 & 1) << 8;    /* sha */
    }
    return have;
}
#elif defined(__aarch64__) && defined(__linux__) && __STDC_HOSTED__
unsigned long vr_getauxval(unsigned long) __asm__("getauxval");
VR_HELPER uint32_t vr_cpu_features(void) {
    const unsigned long has = vr_getauxval(16); /* AT_HWCAP */
    uint32_t have = 0;
    have |= (uint32_t)(has >> 3 & 1) << 6;  /* aes */
    have |= (uint32_t)(has >> 1 & 1) << 9;  /* asimd: NEON */
    have |= (uint32_t)(has >> 4 & 1) << 10; /* pmull */
    have |= (uint32_t)(has >> 6 & 1) << 11; /* sha2 */
    return have;
}
#elif defined(__aarch64__)
/* Every arm64 processor of Apple has them all. */
VR_HELPER uint32_t vr_cpu_features(void) {
    uint32_t have = UINT32_C(1) << 9;
#if defined(__APPLE__)
    have = UINT32_C(1) << 6 | UINT32_C(7) << 9;
#endif
    return have;
}
#else
VR_HELPER uint32_t vr_cpu_features(void) { return 0; }
#endif
