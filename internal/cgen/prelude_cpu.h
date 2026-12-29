
/*
 * What the processor has (section 5.4), as the bits of the package cpu.
 * The registers of AVX count only when the system saves them.
 */
#if defined(__x86_64__)
VR_HELPER void vr_cpuid(uint32_t leaf, uint32_t r[4]) {
    __asm__("cpuid" : "=a"(r[0]), "=b"(r[1]), "=c"(r[2]), "=d"(r[3]) : "a"(leaf), "c"((uint32_t)0));
}
VR_HELPER uint32_t vr_cpu_features(void) {
    uint32_t r[4] = {0}, have = (uint32_t)0, last = (uint32_t)0, lo = (uint32_t)0, hi = (uint32_t)0;
    vr_cpuid((uint32_t)0, r);
    last = r[0];
    vr_cpuid((uint32_t)1, r);
    if ((r[2] >> 27 & (uint32_t)1) != (uint32_t)0) { /* xgetbv is there */
        __asm__("xgetbv" : "=a"(lo), "=d"(hi) : "c"((uint32_t)0));
    }
    (void)hi;
    const bool ymm = (lo & (uint32_t)6) == (uint32_t)6;
    have |= (r[2] >> 9 & (uint32_t)1) << 0;         /* ssse3 */
    have |= (r[2] >> 19 & (uint32_t)1) << 1;        /* sse4.1 */
    have |= (r[2] >> 20 & (uint32_t)1) << 2;        /* sse4.2 */
    have |= (ymm ? r[2] >> 28 & (uint32_t)1 : (uint32_t)0) << 3; /* avx */
    have |= (r[2] >> 25 & (uint32_t)1) << 6;        /* aes */
    have |= (r[2] >> 1 & (uint32_t)1) << 7;         /* pclmul */
    if (last >= (uint32_t)7) {
        vr_cpuid((uint32_t)7, r);
        have |= (ymm ? r[1] >> 5 & (uint32_t)1 : (uint32_t)0) << 4; /* avx2 */
        have |= (r[1] >> 8 & (uint32_t)1) << 5;     /* bmi2 */
        have |= (r[1] >> 29 & (uint32_t)1) << 8;    /* sha */
    }
    return have;
}
#elif defined(__aarch64__) && defined(__linux__) && __STDC_HOSTED__
unsigned long vr_getauxval(unsigned long) __asm__("getauxval");
VR_HELPER uint32_t vr_cpu_features(void) {
    const unsigned long has = vr_getauxval(16); /* AT_HWCAP */
    uint32_t have = (uint32_t)0;
    have |= (uint32_t)(has >> 3 & 1UL) << 6;  /* aes */
    have |= (uint32_t)(has >> 1 & 1UL) << 9;  /* asimd: NEON */
    have |= (uint32_t)(has >> 4 & 1UL) << 10; /* pmull */
    have |= (uint32_t)(has >> 6 & 1UL) << 11; /* sha2 */
    return have;
}
#elif defined(__aarch64__) && defined(__APPLE__) && __STDC_HOSTED__
int vr_sysctlbyname(const char *, void *, size_t *, void *, size_t) __asm__("_sysctlbyname");
VR_HELPER uint32_t vr_arm_feature(const char *name) {
    uint32_t value = 0;
    size_t size = sizeof value;
    return (uint32_t)(vr_sysctlbyname(name, &value, &size, NULL, 0) == 0 &&
                      size == sizeof value && value != 0);
}
VR_HELPER uint32_t vr_cpu_features(void) {
    return vr_arm_feature("hw.optional.arm.FEAT_AES") << 6 |
           vr_arm_feature("hw.optional.arm.AdvSIMD") << 9 |
           vr_arm_feature("hw.optional.arm.FEAT_PMULL") << 10 |
           vr_arm_feature("hw.optional.arm.FEAT_SHA256") << 11;
}
#elif defined(__aarch64__)
VR_HELPER uint32_t vr_cpu_features(void) { return UINT32_C(1) << 9; }
#else
VR_HELPER uint32_t vr_cpu_features(void) { return (uint32_t)0; }
#endif
