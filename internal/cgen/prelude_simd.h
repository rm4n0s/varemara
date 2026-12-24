
/*
 * Vectors (section 5.4): a vector type of gcc and clang for each of the
 * twenty, with the size of the whole as its alignment. The operators of C work
 * on them element by element.
 */

#define VR_VECTOR(T, NAME, N)                                                  \
    typedef T NAME __attribute__((vector_size(N), aligned(N)));

VR_VECTOR(int8_t, vr_I8x16, 16)
VR_VECTOR(int16_t, vr_I16x8, 16)
VR_VECTOR(int32_t, vr_I32x4, 16)
VR_VECTOR(int64_t, vr_I64x2, 16)
VR_VECTOR(uint8_t, vr_U8x16, 16)
VR_VECTOR(uint16_t, vr_U16x8, 16)
VR_VECTOR(uint32_t, vr_U32x4, 16)
VR_VECTOR(uint64_t, vr_U64x2, 16)
VR_VECTOR(float, vr_F32x4, 16)
VR_VECTOR(double, vr_F64x2, 16)
VR_VECTOR(int8_t, vr_I8x32, 32)
VR_VECTOR(int16_t, vr_I16x16, 32)
VR_VECTOR(int32_t, vr_I32x8, 32)
VR_VECTOR(int64_t, vr_I64x4, 32)
VR_VECTOR(uint8_t, vr_U8x32, 32)
VR_VECTOR(uint16_t, vr_U16x16, 32)
VR_VECTOR(uint32_t, vr_U32x8, 32)
VR_VECTOR(uint64_t, vr_U64x4, 32)
VR_VECTOR(float, vr_F32x8, 32)
VR_VECTOR(double, vr_F64x4, 32)

/*
 * A value that is one vector of 256 bits goes to a function and comes back
 * as four numbers: how C passes the vector itself depends on the
 * instructions that a function may use, and two functions of a program need
 * not agree on them (//vare:cpu). VR_PASS makes the numbers of a value of
 * the type T, VR_TAKE the value of the numbers.
 */
typedef struct vr_pass {
    uint64_t w[4];
} vr_pass;
#define VR_PASS(T, X)                                                          \
    (((union {                                                                 \
         T v;                                                                  \
         vr_pass p;                                                            \
     }){.v = (X)})                                                             \
         .p)
#define VR_TAKE(T, X)                                                          \
    (((union {                                                                 \
         vr_pass p;                                                            \
         T v;                                                                  \
     }){.p = (X)})                                                             \
         .v)

/*
 * Reading and writing memory: at any address, and exactly the bytes that
 * are asked for. With a number of elements the others are zero, or stay
 * unwritten.
 */
#define VR_LOAD(T, P)                                                          \
    __extension__({                                                            \
        T vr_v;                                                                \
        __builtin_memcpy(&vr_v, (P), sizeof(T));                               \
        vr_v;                                                                  \
    })
#define VR_LOAD_PART(T, P, N)                                                  \
    __extension__({                                                            \
        T vr_v = {0};                                                          \
        if ((N) != 0) {                                                        \
            __builtin_memcpy(&vr_v, (P), (size_t)(N) * sizeof(vr_v[0]));       \
        }                                                                      \
        vr_v;                                                                  \
    })
#define VR_STORE(T, P, X)                                                      \
    do {                                                                       \
        T vr_v = (X);                                                          \
        __builtin_memcpy((P), &vr_v, sizeof(T));                               \
    } while (0)
#define VR_STORE_PART(T, P, X, N)                                              \
    do {                                                                       \
        T vr_v = (X);                                                          \
        if ((N) != 0) {                                                        \
            __builtin_memcpy((P), &vr_v, (size_t)(N) * sizeof(vr_v[0]));       \
        }                                                                      \
    } while (0)

/*
 * The elements of A and then those of B, by their numbers. M is a vector of
 * integers of the size of an element.
 */
#if defined(__clang__) || __GNUC__ >= 12
#define VR_SHUFFLE(M, A, B, ...) __builtin_shufflevector((A), (B), __VA_ARGS__)
#else
#define VR_SHUFFLE(M, A, B, ...) __builtin_shuffle((A), (B), (M){__VA_ARGS__})
#endif

/* The elements of X where MASK, of the type M, is set, and of Y elsewhere. */
#define VR_SELECT(T, M, MASK, X, Y)                                            \
    __extension__({                                                            \
        M vr_m = (MASK);                                                       \
        (T)(((M)(X) & vr_m) | ((M)(Y) & ~vr_m));                               \
    })

/*
 * An operation on a vector of 256 bits, of the type T, as the same on its
 * halves, of the type H.
 */
#define VR_HALVES_1(T, H, F, X)                                                \
    __extension__({                                                            \
        union {                                                                \
            T v;                                                               \
            H h[2];                                                            \
        } vr_x = {.v = (X)};                                                   \
        vr_x.h[0] = F(vr_x.h[0]);                                              \
        vr_x.h[1] = F(vr_x.h[1]);                                              \
        vr_x.v;                                                                \
    })
#define VR_HALVES_2(T, H, F, X, Y)                                             \
    __extension__({                                                            \
        union {                                                                \
            T v;                                                               \
            H h[2];                                                            \
        } vr_x = {.v = (X)}, vr_y = {.v = (Y)};                                \
        vr_x.h[0] = F(vr_x.h[0], vr_y.h[0]);                                   \
        vr_x.h[1] = F(vr_x.h[1], vr_y.h[1]);                                   \
        vr_x.v;                                                                \
    })
#define VR_HALVES_BITS(M, H, F, BITS, X)                                       \
    __extension__({                                                            \
        union {                                                                \
            M v;                                                               \
            H h[2];                                                            \
        } vr_x = {.v = (X)};                                                   \
        F(vr_x.h[0]) | F(vr_x.h[1]) << BITS;                                   \
    })

/*
 * One bit for each element of a mask, element 0 the lowest. Without the
 * instruction of SSE2 each byte keeps one bit, a different one, and a
 * multiplication adds the eight bytes of a number up in its highest one.
 * (The targets have the lowest byte of a number first.)
 */
VR_HELPER uint32_t VR_BITS_8x16(vr_U8x16 m) {
#if defined(__SSE2__)
    typedef char chars __attribute__((vector_size(16)));
    return (uint32_t)__builtin_ia32_pmovmskb128((chars)m);
#else
    vr_U64x2 w = (vr_U64x2)m & UINT64_C(0x8040201008040201);
    w = (w * UINT64_C(0x0101010101010101)) >> 56;
    return (uint32_t)(w[0] | w[1] << 8);
#endif
}
VR_HELPER uint32_t VR_BITS_16x8(vr_U16x8 m) {
#if defined(__SSE2__)
    /* The elements are 0 or -1, which packing to bytes keeps. gcc builds the
     * shuffle below a byte at a time, without SSSE3. */
    typedef short shorts __attribute__((vector_size(16)));
    typedef char chars __attribute__((vector_size(16)));
    return (uint32_t)__builtin_ia32_pmovmskb128((chars)__builtin_ia32_packsswb128((shorts)m, (shorts){0}));
#else
    vr_U8x16 zero = {0};
    return VR_BITS_8x16(VR_SHUFFLE(vr_U8x16, (vr_U8x16)m, zero, 0, 2, 4, 6, 8, 10, 12, 14, 16, 16, 16, 16, 16, 16, 16, 16));
#endif
}
VR_HELPER uint32_t VR_BITS_32x4(vr_U32x4 m) {
#if defined(__SSE2__)
    return (uint32_t)__builtin_ia32_movmskps((vr_F32x4)m);
#else
    m &= (vr_U32x4){1, 2, 4, 8};
    return m[0] | m[1] | m[2] | m[3];
#endif
}
VR_HELPER uint32_t VR_BITS_64x2(vr_U64x2 m) {
#if defined(__SSE2__)
    return (uint32_t)__builtin_ia32_movmskpd((vr_F64x2)m);
#else
    return (uint32_t)((m[0] & 1) | (m[1] & 2));
#endif
}
#define VR_BITS_8x32(X) VR_HALVES_BITS(vr_U8x32, vr_U8x16, VR_BITS_8x16, 16, X)
#define VR_BITS_16x16(X) VR_HALVES_BITS(vr_U16x16, vr_U16x8, VR_BITS_16x8, 8, X)
#define VR_BITS_32x8(X) VR_HALVES_BITS(vr_U32x8, vr_U32x4, VR_BITS_32x4, 4, X)
#define VR_BITS_64x4(X) VR_HALVES_BITS(vr_U64x4, vr_U64x2, VR_BITS_64x2, 2, X)

/*
 * Sums and differences that stay at the limit of the type in place of
 * wrapping around. Without an instruction: a sum without a sign is smaller
 * than its parts when it wrapped, and one with a sign has another sign than
 * both of them.
 */
#if defined(__has_builtin)
#define VR_HAS(X) __has_builtin(X)
#else
#define VR_HAS(X) 0
#endif
#define VR_SATURATE_U(U, NAME)                                                 \
    VR_HELPER U vr_addsat_##NAME(U x, U y) {                                   \
        U r = x + y;                                                           \
        return r | (U)(r < x);                                                 \
    }                                                                          \
    VR_HELPER U vr_subsat_##NAME(U x, U y) {                                   \
        return (x - y) & (U)(x >= y);                                          \
    }
#define VR_SATURATE_S(S, NAME, BITS, MAX)                                      \
    VR_HELPER S vr_addsat_##NAME(S x, S y) {                                   \
        S r = x + y;                                                           \
        S over = (S)(((x ^ r) & (y ^ r)) < 0);                                 \
        return (r & ~over) | (((x >> (BITS - 1)) ^ MAX) & over);               \
    }                                                                          \
    VR_HELPER S vr_subsat_##NAME(S x, S y) {                                   \
        S r = x - y;                                                           \
        S over = (S)(((x ^ y) & (x ^ r)) < 0);                                 \
        return (r & ~over) | (((x >> (BITS - 1)) ^ MAX) & over);               \
    }
VR_SATURATE_U(vr_U8x16, U8x16)
VR_SATURATE_U(vr_U16x8, U16x8)
VR_SATURATE_S(vr_I8x16, I8x16, 8, INT8_MAX)
VR_SATURATE_S(vr_I16x8, I16x8, 16, INT16_MAX)
#if VR_HAS(__builtin_elementwise_add_sat)
#define VR_ADDSAT_I8x16(X, Y) __builtin_elementwise_add_sat((X), (Y))
#define VR_SUBSAT_I8x16(X, Y) __builtin_elementwise_sub_sat((X), (Y))
#define VR_ADDSAT_I8x32 VR_ADDSAT_I8x16
#define VR_SUBSAT_I8x32 VR_SUBSAT_I8x16
#define VR_ADDSAT_I16x8 VR_ADDSAT_I8x16
#define VR_SUBSAT_I16x8 VR_SUBSAT_I8x16
#define VR_ADDSAT_I16x16 VR_ADDSAT_I8x16
#define VR_SUBSAT_I16x16 VR_SUBSAT_I8x16
#define VR_ADDSAT_U8x16 VR_ADDSAT_I8x16
#define VR_SUBSAT_U8x16 VR_SUBSAT_I8x16
#define VR_ADDSAT_U8x32 VR_ADDSAT_I8x16
#define VR_SUBSAT_U8x32 VR_SUBSAT_I8x16
#define VR_ADDSAT_U16x8 VR_ADDSAT_I8x16
#define VR_SUBSAT_U16x8 VR_SUBSAT_I8x16
#define VR_ADDSAT_U16x16 VR_ADDSAT_I8x16
#define VR_SUBSAT_U16x16 VR_SUBSAT_I8x16
#else
#if defined(__SSE2__) && VR_HAS(__builtin_ia32_paddsb128)
typedef char vr_chars __attribute__((vector_size(16)));
typedef short vr_shorts __attribute__((vector_size(16)));
#define VR_ADDSAT_I8x16(X, Y) ((vr_I8x16)__builtin_ia32_paddsb128((vr_chars)(X), (vr_chars)(Y)))
#define VR_SUBSAT_I8x16(X, Y) ((vr_I8x16)__builtin_ia32_psubsb128((vr_chars)(X), (vr_chars)(Y)))
#define VR_ADDSAT_I16x8(X, Y) ((vr_I16x8)__builtin_ia32_paddsw128((vr_shorts)(X), (vr_shorts)(Y)))
#define VR_SUBSAT_I16x8(X, Y) ((vr_I16x8)__builtin_ia32_psubsw128((vr_shorts)(X), (vr_shorts)(Y)))
#define VR_ADDSAT_U8x16(X, Y) ((vr_U8x16)__builtin_ia32_paddusb128((vr_chars)(X), (vr_chars)(Y)))
#define VR_SUBSAT_U8x16(X, Y) ((vr_U8x16)__builtin_ia32_psubusb128((vr_chars)(X), (vr_chars)(Y)))
#define VR_ADDSAT_U16x8(X, Y) ((vr_U16x8)__builtin_ia32_paddusw128((vr_shorts)(X), (vr_shorts)(Y)))
#define VR_SUBSAT_U16x8(X, Y) ((vr_U16x8)__builtin_ia32_psubusw128((vr_shorts)(X), (vr_shorts)(Y)))
#else
#define VR_ADDSAT_I8x16 vr_addsat_I8x16
#define VR_SUBSAT_I8x16 vr_subsat_I8x16
#define VR_ADDSAT_I16x8 vr_addsat_I16x8
#define VR_SUBSAT_I16x8 vr_subsat_I16x8
#define VR_ADDSAT_U8x16 vr_addsat_U8x16
#define VR_SUBSAT_U8x16 vr_subsat_U8x16
#define VR_ADDSAT_U16x8 vr_addsat_U16x8
#define VR_SUBSAT_U16x8 vr_subsat_U16x8
#endif
#define VR_ADDSAT_I8x32(X, Y) VR_HALVES_2(vr_I8x32, vr_I8x16, VR_ADDSAT_I8x16, X, Y)
#define VR_SUBSAT_I8x32(X, Y) VR_HALVES_2(vr_I8x32, vr_I8x16, VR_SUBSAT_I8x16, X, Y)
#define VR_ADDSAT_I16x16(X, Y) VR_HALVES_2(vr_I16x16, vr_I16x8, VR_ADDSAT_I16x8, X, Y)
#define VR_SUBSAT_I16x16(X, Y) VR_HALVES_2(vr_I16x16, vr_I16x8, VR_SUBSAT_I16x8, X, Y)
#define VR_ADDSAT_U8x32(X, Y) VR_HALVES_2(vr_U8x32, vr_U8x16, VR_ADDSAT_U8x16, X, Y)
#define VR_SUBSAT_U8x32(X, Y) VR_HALVES_2(vr_U8x32, vr_U8x16, VR_SUBSAT_U8x16, X, Y)
#define VR_ADDSAT_U16x16(X, Y) VR_HALVES_2(vr_U16x16, vr_U16x8, VR_ADDSAT_U16x8, X, Y)
#define VR_SUBSAT_U16x16(X, Y) VR_HALVES_2(vr_U16x16, vr_U16x8, VR_SUBSAT_U16x8, X, Y)
#endif

/* Square roots, correctly rounded, as the single one is. */
#if VR_HAS(__builtin_elementwise_sqrt)
#define VR_SQRT_F32x4(X) __builtin_elementwise_sqrt(X)
#define VR_SQRT_F64x2(X) __builtin_elementwise_sqrt(X)
#define VR_SQRT_F32x8(X) __builtin_elementwise_sqrt(X)
#define VR_SQRT_F64x4(X) __builtin_elementwise_sqrt(X)
#else
VR_HELPER vr_F32x4 VR_SQRT_F32x4(vr_F32x4 x) {
#if defined(__SSE2__)
    return (vr_F32x4)__builtin_ia32_sqrtps(x);
#else
    return (vr_F32x4){__builtin_sqrtf(x[0]), __builtin_sqrtf(x[1]), __builtin_sqrtf(x[2]), __builtin_sqrtf(x[3])};
#endif
}
VR_HELPER vr_F64x2 VR_SQRT_F64x2(vr_F64x2 x) {
#if defined(__SSE2__)
    return (vr_F64x2)__builtin_ia32_sqrtpd(x);
#else
    return (vr_F64x2){__builtin_sqrt(x[0]), __builtin_sqrt(x[1])};
#endif
}
#define VR_SQRT_F32x8(X) VR_HALVES_1(vr_F32x8, vr_F32x4, VR_SQRT_F32x4, X)
#define VR_SQRT_F64x4(X) VR_HALVES_1(vr_F64x4, vr_F64x2, VR_SQRT_F64x2, X)
#endif

/*
 * The halves of a vector of 256 bits, and back: T is the type of the result
 * and the other one that of an operand. I is 0 or 1.
 */
#define VR_HALF(T, W, I, X)                                                    \
    __extension__({                                                            \
        union {                                                                \
            W v;                                                               \
            T h[2];                                                            \
        } vr_w = {.v = (X)};                                                   \
        vr_w.h[I];                                                             \
    })
#define VR_JOIN(T, H, X, Y)                                                    \
    __extension__({                                                            \
        union {                                                                \
            H h[2];                                                            \
            T v;                                                               \
        } vr_w = {.h = {(X), (Y)}};                                            \
        vr_w.v;                                                                \
    })

/*
 * Four floats of 32 bits as four of 64, where no AVX may be used. gcc 16
 * ends with an internal error of its own (in convert_mode_scalar, at -O1 and
 * above) when it converts such a vector that it has in memory and takes bits
 * of the result, as Select does, so each half is converted by itself there.
 */
#if defined(__SSE2__) && !defined(__clang__) && VR_HAS(__builtin_ia32_cvtps2pd)
#define VR_TO_F64x4(X)                                                         \
    __extension__({                                                            \
        vr_F32x4 vr_x = (X);                                                   \
        union {                                                                \
            vr_F64x2 h[2];                                                     \
            vr_F64x4 v;                                                        \
        } vr_w = {.h = {__builtin_ia32_cvtps2pd(vr_x),                         \
                        __builtin_ia32_cvtps2pd(                               \
                            __builtin_ia32_movhlps(vr_x, vr_x))}};             \
        vr_w.v;                                                                \
    })
#else
#define VR_TO_F64x4(X) __builtin_convertvector((X), vr_F64x4)
#endif

/*
 * Four whole numbers of 64 bits, of the type W, as floats of 32 bits, each rounded
 * once. For arm64, without -O, the clang 21.0 of Android's NDK makes floats of 64
 * bits of a vector of them first, and rounds twice; it converts one number rightly.
 */
#if defined(__clang__) && defined(__aarch64__)
#define VR_TO_F32x4(W, X)                                                      \
    __extension__({                                                            \
        W vr_w = (X);                                                          \
        (vr_F32x4){(float)vr_w[0], (float)vr_w[1], (float)vr_w[2],             \
                   (float)vr_w[3]};                                            \
    })
#else
#define VR_TO_F32x4(W, X) __builtin_convertvector((X), vr_F32x4)
#endif

/*
 * One half of the elements of a vector of 128 bits, of the type W with the
 * elements E, each converted to the type of those of T, twice as large.
 */
#define VR_WIDEN(T, W, E, I, X)                                                \
    __extension__({                                                            \
        typedef E vr_half __attribute__((vector_size(8)));                     \
        __builtin_convertvector(VR_HALF(vr_half, W, I, X), T);                 \
    })

/*
 * Integers with a sign converted to the type of half the size: the nearest
 * value that fits. The operand has 256 bits and the result 128.
 */
#if defined(__SSE2__) && VR_HAS(__builtin_ia32_packsswb128)
#define VR_PACK(T, W, B, F, X)                                                 \
    __extension__({                                                            \
        typedef B vr_half __attribute__((vector_size(16)));                    \
        union {                                                                \
            W v;                                                               \
            vr_half h[2];                                                      \
        } vr_w = {.v = (X)};                                                   \
        (T) F(vr_w.h[0], vr_w.h[1]);                                           \
    })
#define VR_PACK_I8x16(X) VR_PACK(vr_I8x16, vr_I16x16, short, __builtin_ia32_packsswb128, X)
#define VR_PACK_I16x8(X) VR_PACK(vr_I16x8, vr_I32x8, int, __builtin_ia32_packssdw128, X)
#else
#define VR_PACK(T, W, M, LOW, HIGH, X)                                         \
    __extension__({                                                            \
        W vr_w = (X);                                                          \
        vr_w = VR_SELECT(W, M, (M)(vr_w < LOW), (W){0} + LOW, vr_w);           \
        vr_w = VR_SELECT(W, M, (M)(vr_w > HIGH), (W){0} + HIGH, vr_w);         \
        __builtin_convertvector(vr_w, T);                                      \
    })
#define VR_PACK_I8x16(X) VR_PACK(vr_I8x16, vr_I16x16, vr_U16x16, INT8_MIN, INT8_MAX, X)
#define VR_PACK_I16x8(X) VR_PACK(vr_I16x8, vr_I32x8, vr_U32x8, INT16_MIN, INT16_MAX, X)
#endif

/*
 * The bytes of a table of 16 that the lowest four bits of an index name, and
 * 0 for an index with its highest bit set.
 */
#if defined(__aarch64__)
#include <arm_neon.h>
/* vqtbl1q gives 0 for every index above 15. */
#define VR_LOOKUP_8x16(X, I) ((vr_U8x16)vqtbl1q_u8((uint8x16_t)(X), (uint8x16_t)((I) & 0x8F)))
#else
VR_HELPER vr_U8x16 VR_LOOKUP_8x16(vr_U8x16 x, vr_U8x16 i) {
    union {
        vr_U8x16 v;
        uint8_t b[16];
    } table = {.v = x}, at = {.v = i};
    for (int k = 0; k < 16; k++) {
        at.b[k] = at.b[k] < 0x80 ? table.b[at.b[k] & 15] : 0;
    }
    return at.v;
}
#endif
#define VR_LOOKUP_8x32(X, I) VR_HALVES_2(vr_U8x32, vr_U8x16, VR_LOOKUP_8x16, X, I)

/*
 * With instructions that only some processors for x86-64 have: the function
 * that uses one of these has //vare:cpu, or the whole program -cpu. On another
 * processor they are the same as without.
 */
#if defined(__x86_64__)
typedef char vr_c16 __attribute__((vector_size(16)));
typedef char vr_c32 __attribute__((vector_size(32)));
typedef short vr_s32 __attribute__((vector_size(32)));
typedef int vr_i16 __attribute__((vector_size(16)));
typedef long long vr_l16 __attribute__((vector_size(16)));
#define VR_LOOKUP_8x16_SSSE3(X, I) ((vr_U8x16)__builtin_ia32_pshufb128((vr_c16)(X), (vr_c16)(I)))
#define VR_LOOKUP_8x32_SSSE3(X, I) VR_HALVES_2(vr_U8x32, vr_U8x16, VR_LOOKUP_8x16_SSSE3, X, I)
#define VR_LOOKUP_8x32_AVX2(X, I) ((vr_U8x32)__builtin_ia32_pshufb256((vr_c32)(X), (vr_c32)(I)))
#define VR_BITS_8x32_AVX2(X) ((uint32_t)__builtin_ia32_pmovmskb256((vr_c32)(X)))
#define VR_BITS_16x16_AVX2(X) VR_BITS_16x16(X)
#define VR_BITS_32x8_AVX2(X) ((uint32_t)__builtin_ia32_movmskps256((vr_F32x8)(X)))
#define VR_BITS_64x4_AVX2(X) ((uint32_t)__builtin_ia32_movmskpd256((vr_F64x4)(X)))
#else
#define VR_LOOKUP_8x16_SSSE3 VR_LOOKUP_8x16
#define VR_LOOKUP_8x32_SSSE3 VR_LOOKUP_8x32
#define VR_LOOKUP_8x32_AVX2 VR_LOOKUP_8x32
#define VR_BITS_8x32_AVX2 VR_BITS_8x32
#define VR_BITS_16x16_AVX2 VR_BITS_16x16
#define VR_BITS_32x8_AVX2 VR_BITS_32x8
#define VR_BITS_64x4_AVX2 VR_BITS_64x4
#endif
#if defined(__x86_64__) && VR_HAS(__builtin_ia32_paddsb256)
#define VR_ADDSAT_I8x32_AVX2(X, Y) ((vr_I8x32)__builtin_ia32_paddsb256((vr_c32)(X), (vr_c32)(Y)))
#define VR_SUBSAT_I8x32_AVX2(X, Y) ((vr_I8x32)__builtin_ia32_psubsb256((vr_c32)(X), (vr_c32)(Y)))
#define VR_ADDSAT_I16x16_AVX2(X, Y) ((vr_I16x16)__builtin_ia32_paddsw256((vr_s32)(X), (vr_s32)(Y)))
#define VR_SUBSAT_I16x16_AVX2(X, Y) ((vr_I16x16)__builtin_ia32_psubsw256((vr_s32)(X), (vr_s32)(Y)))
#define VR_ADDSAT_U8x32_AVX2(X, Y) ((vr_U8x32)__builtin_ia32_paddusb256((vr_c32)(X), (vr_c32)(Y)))
#define VR_SUBSAT_U8x32_AVX2(X, Y) ((vr_U8x32)__builtin_ia32_psubusb256((vr_c32)(X), (vr_c32)(Y)))
#define VR_ADDSAT_U16x16_AVX2(X, Y) ((vr_U16x16)__builtin_ia32_paddusw256((vr_s32)(X), (vr_s32)(Y)))
#define VR_SUBSAT_U16x16_AVX2(X, Y) ((vr_U16x16)__builtin_ia32_psubusw256((vr_s32)(X), (vr_s32)(Y)))
#else
/* clang makes one instruction of the plain ones. */
#define VR_ADDSAT_I8x32_AVX2 VR_ADDSAT_I8x32
#define VR_SUBSAT_I8x32_AVX2 VR_SUBSAT_I8x32
#define VR_ADDSAT_I16x16_AVX2 VR_ADDSAT_I16x16
#define VR_SUBSAT_I16x16_AVX2 VR_SUBSAT_I16x16
#define VR_ADDSAT_U8x32_AVX2 VR_ADDSAT_U8x32
#define VR_SUBSAT_U8x32_AVX2 VR_SUBSAT_U8x32
#define VR_ADDSAT_U16x16_AVX2 VR_ADDSAT_U16x16
#define VR_SUBSAT_U16x16_AVX2 VR_SUBSAT_U16x16
#endif
#if defined(__x86_64__) && VR_HAS(__builtin_ia32_sqrtps256)
#define VR_SQRT_F32x8_AVX(X) ((vr_F32x8)__builtin_ia32_sqrtps256(X))
#define VR_SQRT_F64x4_AVX(X) ((vr_F64x4)__builtin_ia32_sqrtpd256(X))
#else
#define VR_SQRT_F32x8_AVX VR_SQRT_F32x8
#define VR_SQRT_F64x4_AVX VR_SQRT_F64x4
#endif

/*
 * The instructions for cryptography. A round of AES on arm64 adds the key
 * before the rest, and the ones here after it, as on x86-64: the key of the
 * instruction is zero there.
 */
#if defined(__x86_64__)
#define VR_AESEnc(S, K) ((vr_U8x16)__builtin_ia32_aesenc128((vr_l16)(S), (vr_l16)(K)))
#define VR_AESEncLast(S, K) ((vr_U8x16)__builtin_ia32_aesenclast128((vr_l16)(S), (vr_l16)(K)))
#define VR_AESDec(S, K) ((vr_U8x16)__builtin_ia32_aesdec128((vr_l16)(S), (vr_l16)(K)))
#define VR_AESDecLast(S, K) ((vr_U8x16)__builtin_ia32_aesdeclast128((vr_l16)(S), (vr_l16)(K)))
#define VR_CLMul(A, B, W) ((vr_U64x2)__builtin_ia32_pclmulqdq128((vr_l16)(A), (vr_l16)(B), ((W) & 1) | ((W) >> 1) << 4))
#define VR_SHA1Rounds4(S, W, F) ((vr_U32x4)__builtin_ia32_sha1rnds4((vr_i16)(S), (vr_i16)(W), F))
#define VR_SHA1NextE(E, W) ((vr_U32x4)__builtin_ia32_sha1nexte((vr_i16)(E), (vr_i16)(W)))
#define VR_SHA1Msg1(A, B) ((vr_U32x4)__builtin_ia32_sha1msg1((vr_i16)(A), (vr_i16)(B)))
#define VR_SHA1Msg2(A, B) ((vr_U32x4)__builtin_ia32_sha1msg2((vr_i16)(A), (vr_i16)(B)))
#define VR_SHA256Rounds2(C, A, W) ((vr_U32x4)__builtin_ia32_sha256rnds2((vr_i16)(C), (vr_i16)(A), (vr_i16)(W)))
#define VR_SHA256Msg1(A, B) ((vr_U32x4)__builtin_ia32_sha256msg1((vr_i16)(A), (vr_i16)(B)))
#define VR_SHA256Msg2(A, B) ((vr_U32x4)__builtin_ia32_sha256msg2((vr_i16)(A), (vr_i16)(B)))
#elif defined(__aarch64__)
#define VR_AESEnc(S, K) ((vr_U8x16)vaesmcq_u8(vaeseq_u8((uint8x16_t)(S), vdupq_n_u8(0))) ^ (K))
#define VR_AESEncLast(S, K) ((vr_U8x16)vaeseq_u8((uint8x16_t)(S), vdupq_n_u8(0)) ^ (K))
#define VR_AESDec(S, K) ((vr_U8x16)vaesimcq_u8(vaesdq_u8((uint8x16_t)(S), vdupq_n_u8(0))) ^ (K))
#define VR_AESDecLast(S, K) ((vr_U8x16)vaesdq_u8((uint8x16_t)(S), vdupq_n_u8(0)) ^ (K))
#define VR_CLMul(A, B, W) ((vr_U64x2)vreinterpretq_u64_p128(vmull_p64((poly64_t)(A)[(W) & 1], (poly64_t)(B)[(W) >> 1])))
#endif
