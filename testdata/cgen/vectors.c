/*
 * Written by the Varemara compiler. Do not edit.
 *
 * The prelude: what every program needs from C, and the operations that C
 * leaves undefined, with the meaning that the Varemara specification
 * gives them (section 7.1).
 */
#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>

/*
 * This file is built with -Wall -Wextra -Werror. A few of those warnings
 * are about what a person means, and a Varemara program may mean it: a
 * comparison that is always true ("u >= 0", "x == x") or always false (a
 * float32 with a number that only a float64 holds, the address of a
 * variable that is nil), a variable that is assigned to itself, the
 * address of a variable that lives shorter than the pointer, a function
 * that calls itself on every path. Others are what the optimizer thinks
 * of one path of the program: a write through a pointer that is nil
 * there, an index past the end of an array. The program is right or wrong
 * by the rules of Varemara (section 7.1), and a program that those rules
 * allow is built, so these are off.
 */
#if defined(__clang__)
#pragma clang diagnostic ignored "-Wunknown-warning-option"
#pragma clang diagnostic ignored "-Wtautological-compare"
#pragma clang diagnostic ignored "-Wliteral-range"
#pragma clang diagnostic ignored "-Wself-assign"
#pragma clang diagnostic ignored "-Wreturn-stack-address"
#pragma clang diagnostic ignored "-Winfinite-recursion"
#elif defined(__GNUC__)
#pragma GCC diagnostic ignored "-Wpragmas"
#pragma GCC diagnostic ignored "-Wtype-limits"
#pragma GCC diagnostic ignored "-Wtautological-compare"
#pragma GCC diagnostic ignored "-Waddress"
#pragma GCC diagnostic ignored "-Wreturn-local-addr"
#pragma GCC diagnostic ignored "-Wdangling-pointer"
#pragma GCC diagnostic ignored "-Winfinite-recursion"
#pragma GCC diagnostic ignored "-Wstringop-overflow"
#pragma GCC diagnostic ignored "-Wstringop-overread"
#pragma GCC diagnostic ignored "-Warray-bounds"
#pragma GCC diagnostic ignored "-Wnonnull"
#endif

/* A helper that a program does not use is no mistake. */
#define VR_HELPER __attribute__((unused)) static inline

/*
 * Shifts by any count: 0 when the count is the width or more, and -1 for
 * a negative number shifted right. A left shift is done without a sign,
 * so that it never overflows. Division and remainder of signed numbers:
 * the smallest value by -1 is itself, with the remainder 0. The divisor
 * is never 0: the statements before the division checked it.
 */
#define VR_INT_HELPERS(N, U, S)                                                \
    VR_HELPER U vr_shl_u##N(U x, uint64_t n) {                             \
        return n >= N ? (U)0 : (U)(x << n);                                    \
    }                                                                          \
    VR_HELPER S vr_shl_s##N(S x, uint64_t n) {                             \
        return n >= N ? (S)0 : (S)(U)((U)x << n);                              \
    }                                                                          \
    VR_HELPER U vr_shr_u##N(U x, uint64_t n) {                             \
        return n >= N ? (U)0 : (U)(x >> n);                                    \
    }                                                                          \
    VR_HELPER S vr_shr_s##N(S x, uint64_t n) {                             \
        return n >= N ? (S)(x < 0 ? -1 : 0) : (S)(x >> n);                     \
    }                                                                          \
    VR_HELPER S vr_div_s##N(S x, S y) {                                    \
        return y == -1 ? (S)(U)(0 - (U)x) : (S)(x / y);                        \
    }                                                                          \
    VR_HELPER S vr_rem_s##N(S x, S y) {                                    \
        return y == -1 ? (S)0 : (S)(x % y);                                    \
    }

VR_INT_HELPERS(8, uint8_t, int8_t)
VR_INT_HELPERS(16, uint16_t, int16_t)
VR_INT_HELPERS(32, uint32_t, int32_t)
VR_INT_HELPERS(64, uint64_t, int64_t)

/* Every bit turned, of a number that was a smaller one without a sign. */
VR_HELPER int32_t vr_turned_s32(int32_t x) { return ~x; }
VR_HELPER int64_t vr_turned_s64(int64_t x) { return ~x; }

/*
 * A float as an integer: the fraction is cut; a value that does not fit
 * gives the nearest value of the integer type, and NaN gives 0. The
 * limits are compared as doubles: the largest int64 and uint64 are
 * rounded up to 2^63 and 2^64 there, which is why the test is ">=".
 */
#define VR_FLOAT_TO_INT(NAME, T, LO, HI)                                       \
    VR_HELPER T NAME(double x) {                                           \
        T r = (T)0;                                                            \
        if (x <= (double)(LO)) {                                               \
            r = (T)(LO);                                                       \
        } else if (x >= (double)(HI)) {                                        \
            r = (T)(HI);                                                       \
        } else if (x == x) {                                                   \
            r = (T)x;                                                          \
        }                                                                      \
        return r;                                                              \
    }

VR_FLOAT_TO_INT(vr_float_to_s8, int8_t, INT8_MIN, INT8_MAX)
VR_FLOAT_TO_INT(vr_float_to_s16, int16_t, INT16_MIN, INT16_MAX)
VR_FLOAT_TO_INT(vr_float_to_s32, int32_t, INT32_MIN, INT32_MAX)
VR_FLOAT_TO_INT(vr_float_to_s64, int64_t, INT64_MIN, INT64_MAX)
VR_FLOAT_TO_INT(vr_float_to_u8, uint8_t, 0, UINT8_MAX)
VR_FLOAT_TO_INT(vr_float_to_u16, uint16_t, 0, UINT16_MAX)
VR_FLOAT_TO_INT(vr_float_to_u32, uint32_t, 0, UINT32_MAX)
VR_FLOAT_TO_INT(vr_float_to_u64, uint64_t, 0, UINT64_MAX)

#if defined(__clang__)
#pragma clang diagnostic ignored "-Wpsabi"
#pragma clang diagnostic ignored "-Winteger-overflow"
#elif defined(__GNUC__)
#pragma GCC diagnostic ignored "-Wpsabi"
#pragma GCC diagnostic ignored "-Wpacked-not-aligned"
#endif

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

/* What some functions may use besides the instructions of every processor. */
#if defined(__x86_64__)
#define VR_X86(X) X
#else
#define VR_X86(X)
#endif
#if defined(__aarch64__)
#define VR_ARM64(X) X
#else
#define VR_ARM64(X)
#endif

/* Types. */
typedef struct vr_string vr_string;
typedef struct vr_slice vr_slice;
typedef struct vr_iface vr_iface;
typedef struct vr_dynamic vr_dynamic;
typedef struct vr_func vr_func;
typedef struct vr_frame vr_frame;
typedef struct vr_ctx vr_ctx;
typedef struct main_One main_One;
typedef struct main_Pair main_Pair;
typedef struct vr_array_1 vr_array_1;
typedef vr_pass (*vr_fn_1)(vr_ctx *, void *, vr_pass);

struct vr_string {
    uint8_t *data;
    int64_t len;
};
_Static_assert(sizeof(vr_string) == 16 && _Alignof(vr_string) == 8 && offsetof(vr_string, data) == 0 && offsetof(vr_string, len) == 8, "the layout of vr_string");

struct vr_slice {
    void *data;
    int64_t len;
    int64_t cap;
};
_Static_assert(sizeof(vr_slice) == 24 && _Alignof(vr_slice) == 8 && offsetof(vr_slice, data) == 0 && offsetof(vr_slice, len) == 8 && offsetof(vr_slice, cap) == 16, "the layout of vr_slice");

struct vr_iface {
    void *tab;
    void *data;
};
_Static_assert(sizeof(vr_iface) == 16 && _Alignof(vr_iface) == 8 && offsetof(vr_iface, tab) == 0 && offsetof(vr_iface, data) == 8, "the layout of vr_iface");

struct vr_dynamic {
    void *data;
    int64_t len;
    int64_t cap;
    vr_iface alloc;
};
_Static_assert(sizeof(vr_dynamic) == 40 && _Alignof(vr_dynamic) == 8 && offsetof(vr_dynamic, data) == 0 && offsetof(vr_dynamic, len) == 8 && offsetof(vr_dynamic, cap) == 16 && offsetof(vr_dynamic, alloc) == 24, "the layout of vr_dynamic");

struct vr_func {
    void *code;
    void *env;
};
_Static_assert(sizeof(vr_func) == 16 && _Alignof(vr_func) == 8 && offsetof(vr_func, code) == 0 && offsetof(vr_func, env) == 8, "the layout of vr_func");

struct vr_frame {
    vr_frame *parent;
    void *fn;
};
_Static_assert(sizeof(vr_frame) == 16 && _Alignof(vr_frame) == 8 && offsetof(vr_frame, parent) == 0 && offsetof(vr_frame, fn) == 8, "the layout of vr_frame");

struct vr_ctx {
    vr_frame *route;
    vr_frame *fateRoot;
    vr_iface allocator;
    vr_iface temp;
    void *fate;
    void *cancel;
    void *caller;
    void *test;
};
_Static_assert(sizeof(vr_ctx) == 80 && _Alignof(vr_ctx) == 8 && offsetof(vr_ctx, route) == 0 && offsetof(vr_ctx, fateRoot) == 8 && offsetof(vr_ctx, allocator) == 16 && offsetof(vr_ctx, temp) == 32 && offsetof(vr_ctx, fate) == 48 && offsetof(vr_ctx, cancel) == 56 && offsetof(vr_ctx, caller) == 64 && offsetof(vr_ctx, test) == 72, "the layout of vr_ctx");

struct main_One {
    vr_I32x8 v;
};
_Static_assert(sizeof(main_One) == 32 && _Alignof(main_One) == 32 && offsetof(main_One, v) == 0, "the layout of main_One");

struct main_Pair {
    vr_F64x2 a;
    uint8_t n;
    vr_F64x4 b;
};
_Static_assert(sizeof(main_Pair) == 64 && _Alignof(main_Pair) == 32 && offsetof(main_Pair, a) == 0 && offsetof(main_Pair, n) == 16 && offsetof(main_Pair, b) == 32, "the layout of main_Pair");

struct vr_array_1 { /* [2]int16x8 */
    vr_I16x8 a[2];
};
_Static_assert(sizeof(vr_array_1) == 32 && _Alignof(vr_array_1) == 16, "the layout of vr_array_1");

/* The runtime ends the program for a mistake that a check found. */
_Noreturn void vr_panic(vr_ctx *ctx, int32_t kind, int64_t a, int64_t b, int64_t c);

/* Functions. */
vr_F32x4 main_arith(vr_ctx *ctx, vr_F32x4 a, vr_F32x4 b);
vr_U8x16 main_bits(vr_ctx *ctx, vr_U8x16 a, vr_U8x16 b);
vr_I16x8 main_shifts(vr_ctx *ctx, vr_I16x8 v, uint64_t n);
vr_pass main_add(vr_ctx *ctx, vr_I32x8 *p, vr_pass v);
vr_pass main_wrap(vr_ctx *ctx, vr_pass v);
vr_pass main_twice(vr_ctx *ctx, vr_pass o);
vr_pass main_through(vr_ctx *ctx, vr_func f, vr_pass v);
vr_pass main_call(vr_ctx *ctx, vr_pass v);
double main_elements(vr_ctx *ctx, main_Pair p, int64_t i);
int16_t main_row(vr_ctx *ctx, int64_t i, int64_t j);
float main_sum(vr_ctx *ctx, vr_slice s);
vr_pass main_clamp(vr_ctx *ctx, vr_pass v, vr_pass low, vr_pass high);
void main_where(vr_ctx *ctx, vr_U8x16 a, vr_U8x16 b, uint16_t *result0, int64_t *result1, bool *result2);
uint8_t main_wide(vr_ctx *ctx, vr_pass a, vr_pass b);
double main_lengths(vr_ctx *ctx, vr_pass a, vr_F32x4 b);
void main_sat(vr_ctx *ctx, vr_I8x16 a, vr_I8x16 b, vr_pass c, vr_pass d, vr_I8x16 *result0, vr_U16x16 *result1);
void main_halves(vr_ctx *ctx, vr_pass v, vr_U8x16 *result0, vr_U16x8 *result1, vr_U32x8 *result2);
vr_U8x16 main_pack(vr_ctx *ctx, vr_I16x8 a, vr_I16x8 b, vr_U8x16 t);
void main_whole(vr_ctx *ctx, vr_F32x4 v, vr_I32x4 *result0, vr_U32x4 *result1, vr_F64x2 *result2);
void main_once(vr_ctx *ctx, vr_pass a, vr_pass b, vr_F32x4 *result0, vr_F32x4 *result1);
vr_pass main_twins(vr_ctx *ctx, vr_F64x2 a, vr_F64x2 b);
VR_X86(__attribute__((target("ssse3,sse4.1,sse4.2,avx,avx2,aes")))) VR_ARM64(__attribute__((target("+aes")))) void main_newer(vr_ctx *ctx, vr_pass a, vr_pass b, vr_pass f, vr_U8x32 *result0, uint32_t *result1, vr_F32x8 *result2, vr_U8x16 *result3);
void main_fill(vr_ctx *ctx, vr_slice s, uint16_t x);
vr_pass main_wrap_value(vr_ctx *ctx, void *env, vr_pass a0);

/* Constant bytes and variables. */
vr_array_1 main_table = {{{(int16_t)1, (int16_t)2, (int16_t)3, (int16_t)4, (int16_t)5, (int16_t)6, (int16_t)7, (int16_t)8}, {0}}};

#line 17 "../../testdata/cgen/vectors.vare"
vr_F32x4 main_arith(vr_ctx *ctx, vr_F32x4 a, vr_F32x4 b) {
    (void)ctx;
#line 17
    return ((-a) * b) + (vr_F32x4){0x1p+00f, 0x1p+01f, 0x1.8p+01f, 0x1p+02f};
}

#line 19 "../../testdata/cgen/vectors.vare"
vr_U8x16 main_bits(vr_ctx *ctx, vr_U8x16 a, vr_U8x16 b) {
    (void)ctx;
#line 19
    return ((a & b) | (a & ~b)) ^ (~a);
}

#line 21 "../../testdata/cgen/vectors.vare"
vr_I16x8 main_shifts(vr_ctx *ctx, vr_I16x8 v, uint64_t n) {
    (void)ctx;
#line 21
    return ((vr_I16x8)((vr_U16x8)v << (uint16_t)(UINT64_C(3))) + (v >> (int16_t)((n) < 16 ? (n) : 15))) - ((n) < 16 ? (vr_I16x8)((vr_U16x8)v << (uint16_t)(n)) : (vr_I16x8){0});
}

#line 23 "../../testdata/cgen/vectors.vare"
vr_pass main_add(vr_ctx *ctx, vr_I32x8 *p, vr_pass vr_p2) {
    vr_I32x8 v = VR_TAKE(vr_I32x8, vr_p2);
    (void)ctx;
#line 24
    *p = (*p) + v;
#line 25
    return VR_PASS(vr_I32x8, *p);
}

#line 28 "../../testdata/cgen/vectors.vare"
vr_pass main_wrap(vr_ctx *ctx, vr_pass vr_p1) {
    vr_I32x8 v = VR_TAKE(vr_I32x8, vr_p1);
    main_One lit = {0};
    (void)ctx;
#line 28
    lit = (main_One){0};
#line 28
    lit.v = v;
#line 28
    return VR_PASS(main_One, lit);
}

#line 30 "../../testdata/cgen/vectors.vare"
vr_pass main_twice(vr_ctx *ctx, vr_pass vr_p1) {
    main_One o = VR_TAKE(main_One, vr_p1);
    vr_I32x8 t = {0};
    main_One t_1 = {0};
#line 30
    t = VR_TAKE(vr_I32x8, main_add(ctx, &o.v, VR_PASS(vr_I32x8, o.v)));
#line 30
    t_1 = VR_TAKE(main_One, main_wrap(ctx, VR_PASS(vr_I32x8, t)));
#line 30
    return VR_PASS(main_One, t_1);
}

#line 32 "../../testdata/cgen/vectors.vare"
vr_pass main_through(vr_ctx *ctx, vr_func f, vr_pass vr_p2) {
    vr_I32x8 v = VR_TAKE(vr_I32x8, vr_p2);
    void *t = NULL;
    void *t_1 = NULL;
    main_One t_2 = {0};
#line 32
    t = f.code;
#line 32
    t_1 = f.env;
#line 32
    if (t == NULL) {
#line 32
        vr_panic(ctx, 7, 0, 0, 0); /* NilFunc */
    }
#line 32
    t_2 = VR_TAKE(main_One, ((vr_fn_1)t)(ctx, t_1, VR_PASS(vr_I32x8, v)));
#line 32
    return VR_PASS(vr_I32x8, t_2.v);
}

#line 34 "../../testdata/cgen/vectors.vare"
vr_pass main_call(vr_ctx *ctx, vr_pass vr_p1) {
    vr_I32x8 v = VR_TAKE(vr_I32x8, vr_p1);
    vr_func t = {0};
    vr_I32x8 t_1 = {0};
#line 34
    t.code = (void *)main_wrap_value;
#line 34
    t.env = NULL;
#line 34
    t_1 = VR_TAKE(vr_I32x8, main_through(ctx, t, VR_PASS(vr_I32x8, v)));
#line 34
    return VR_PASS(vr_I32x8, t_1);
}

#line 36 "../../testdata/cgen/vectors.vare"
double main_elements(vr_ctx *ctx, main_Pair p, int64_t i) {
#line 37
    if ((uint64_t)i >= UINT64_C(2)) {
#line 37
        vr_panic(ctx, 2, i, 2, 0); /* IndexOutOfRange */
    }
#line 37
    p.a[i] = p.b[3];
#line 38
    p.n = (uint8_t)(p.n + (uint8_t)1);
#line 39
    return (p.a[0] + p.a[1]) + (double)p.n;
}

#line 42 "../../testdata/cgen/vectors.vare"
int16_t main_row(vr_ctx *ctx, int64_t i, int64_t j) {
#line 42
    if ((uint64_t)i >= UINT64_C(2)) {
#line 42
        vr_panic(ctx, 2, i, 2, 0); /* IndexOutOfRange */
    }
#line 42
    if ((uint64_t)j >= UINT64_C(8)) {
#line 42
        vr_panic(ctx, 2, j, 8, 0); /* IndexOutOfRange */
    }
#line 42
    return main_table.a[i][j];
}

#line 44 "../../testdata/cgen/vectors.vare"
float main_sum(vr_ctx *ctx, vr_slice s) {
    vr_F32x4 total = {0};
    int64_t i = 0;
    vr_slice t = {0};
    vr_slice t_1 = {0};
    int64_t n = 0;
#line 45
    total = (vr_F32x4){0};
#line 46
    i = 0;
#line 47
    for (;;) {
#line 47
        if (!((i + 4) <= s.len)) {
#line 47
            goto L1;
        }
#line 48
        if ((uint64_t)i > (uint64_t)s.len) {
#line 48
            vr_panic(ctx, 3, i, s.len, s.cap); /* SliceOutOfRange */
        }
#line 48
        t.data = (void *)((float *)s.data + i);
#line 48
        t.len = s.len - i;
#line 48
        t.cap = s.cap - i;
#line 48
        if (t.len < 4) {
#line 48
            vr_panic(ctx, 2, 3, t.len, 0); /* IndexOutOfRange */
        }
#line 48
        total = total + VR_LOAD(vr_F32x4, (float *)t.data);
#line 47
        i = i + 4;
    }
#line 47
L1:;
#line 50
    if ((uint64_t)i > (uint64_t)s.len) {
#line 50
        vr_panic(ctx, 3, i, s.len, s.cap); /* SliceOutOfRange */
    }
#line 50
    t_1.data = (void *)((float *)s.data + i);
#line 50
    t_1.len = s.len - i;
#line 50
    t_1.cap = s.cap - i;
#line 50
    n = 4;
#line 50
    if (t_1.len < 4) {
#line 50
        n = t_1.len;
    }
#line 50
    total = total + VR_LOAD_PART(vr_F32x4, (float *)t_1.data, n);
#line 51
    return ((total[0] + total[1]) + total[2]) + total[3];
}

#line 54 "../../testdata/cgen/vectors.vare"
vr_pass main_clamp(vr_ctx *ctx, vr_pass vr_p1, vr_pass vr_p2, vr_pass vr_p3) {
    vr_I32x8 v = VR_TAKE(vr_I32x8, vr_p1);
    vr_I32x8 low = VR_TAKE(vr_I32x8, vr_p2);
    vr_I32x8 high = VR_TAKE(vr_I32x8, vr_p3);
    vr_I32x8 t = {0};
    (void)ctx;
#line 54
    t = VR_SELECT(vr_I32x8, vr_U32x8, (vr_U32x8)(v > low), v, low);
#line 54
    return VR_PASS(vr_I32x8, VR_SELECT(vr_I32x8, vr_U32x8, (vr_U32x8)(t < high), t, high));
}

#line 56 "../../testdata/cgen/vectors.vare"
void main_where(vr_ctx *ctx, vr_U8x16 a, vr_U8x16 b, uint16_t *result0, int64_t *result1, bool *result2) {
    vr_U8x16 m = {0};
    uint64_t t = 0;
    uint64_t t_1 = 0;
    uint64_t t_2 = 0;
    uint64_t t_3 = 0;
    uint64_t t_4 = 0;
    (void)ctx;
#line 57
    m = (vr_U8x16)(a == b);
#line 58
    t = (uint64_t)(uint16_t)VR_BITS_8x16(m);
#line 58
    t_1 = (t & UINT64_C(1431655765)) + ((t >> UINT64_C(1)) & UINT64_C(1431655765));
#line 58
    t_2 = (t_1 & UINT64_C(858993459)) + ((t_1 >> UINT64_C(2)) & UINT64_C(858993459));
#line 58
    t_3 = (t_2 & UINT64_C(252645135)) + ((t_2 >> UINT64_C(4)) & UINT64_C(252645135));
#line 58
    t_4 = (t_3 & UINT64_C(16711935)) + ((t_3 >> UINT64_C(8)) & UINT64_C(16711935));
#line 58
    *result0 = (uint16_t)VR_BITS_8x16(m);
#line 58
    *result1 = (int64_t)t_4;
#line 58
    *result2 = (uint16_t)VR_BITS_8x16(m | (vr_U8x16)(a > b)) == (uint16_t)65535;
#line 58
    return;
}

#line 61 "../../testdata/cgen/vectors.vare"
uint8_t main_wide(vr_ctx *ctx, vr_pass vr_p1, vr_pass vr_p2) {
    vr_I64x4 a = VR_TAKE(vr_I64x4, vr_p1);
    vr_I64x4 b = VR_TAKE(vr_I64x4, vr_p2);
    (void)ctx;
#line 61
    return (uint8_t)VR_BITS_64x4((vr_U64x4)(a <= b));
}

#line 63 "../../testdata/cgen/vectors.vare"
double main_lengths(vr_ctx *ctx, vr_pass vr_p1, vr_F32x4 b) {
    vr_F64x4 a = VR_TAKE(vr_F64x4, vr_p1);
    vr_F64x4 t = {0};
    vr_F64x4 t_1 = {0};
    vr_F64x4 t_2 = {0};
    vr_F32x4 t_3 = {0};
    vr_F32x4 t_4 = {0};
    vr_F32x4 t_5 = {0};
    vr_F32x4 t_6 = {0};
    vr_F32x4 t_7 = {0};
    (void)ctx;
#line 63
    t = (vr_F64x4)((vr_U64x4)VR_SQRT_F64x4(a) & (vr_U64x4){UINT64_C(9223372036854775807), UINT64_C(9223372036854775807), UINT64_C(9223372036854775807), UINT64_C(9223372036854775807)});
#line 63
    t_1 = t + VR_SHUFFLE(vr_U64x4, t, t, 1, 2, 3, 0);
#line 63
    t_2 = t_1 + VR_SHUFFLE(vr_U64x4, t_1, t_1, 2, 3, 0, 1);
#line 63
    t_3 = VR_SQRT_F32x4(b);
#line 63
    t_4 = VR_SHUFFLE(vr_U32x4, t_3, t_3, 1, 2, 3, 0);
#line 63
    t_5 = VR_SELECT(vr_F32x4, vr_U32x4, (vr_U32x4)(t_3 > t_4), t_3, t_4);
#line 63
    t_6 = VR_SHUFFLE(vr_U32x4, t_5, t_5, 2, 3, 0, 1);
#line 63
    t_7 = VR_SELECT(vr_F32x4, vr_U32x4, (vr_U32x4)(t_5 > t_6), t_5, t_6);
#line 63
    return t_2[0] + (double)t_7[0];
}

#line 65 "../../testdata/cgen/vectors.vare"
void main_sat(vr_ctx *ctx, vr_I8x16 a, vr_I8x16 b, vr_pass vr_p3, vr_pass vr_p4, vr_I8x16 *result0, vr_U16x16 *result1) {
    vr_U16x16 c = VR_TAKE(vr_U16x16, vr_p3);
    vr_U16x16 d = VR_TAKE(vr_U16x16, vr_p4);
    (void)ctx;
#line 65
    *result0 = VR_ADDSAT_I8x16(a, b);
#line 65
    *result1 = VR_SUBSAT_U16x16(c, d);
#line 65
    return;
}

#line 67 "../../testdata/cgen/vectors.vare"
void main_halves(vr_ctx *ctx, vr_pass vr_p1, vr_U8x16 *result0, vr_U16x8 *result1, vr_U32x8 *result2) {
    vr_U16x16 v = VR_TAKE(vr_U16x16, vr_p1);
    (void)ctx;
#line 68
    *result0 = __builtin_convertvector((v), vr_U8x16);
#line 68
    *result1 = VR_HALF(vr_U16x8, vr_U16x16, 1, v);
#line 68
    *result2 = __builtin_convertvector((VR_HALF(vr_U16x8, vr_U16x16, 0, v)), vr_U32x8);
#line 68
    return;
}

#line 71 "../../testdata/cgen/vectors.vare"
vr_U8x16 main_pack(vr_ctx *ctx, vr_I16x8 a, vr_I16x8 b, vr_U8x16 t) {
    vr_U8x16 t_1 = {0};
    (void)ctx;
#line 72
    t_1 = VR_LOOKUP_8x16(t, (vr_U8x16)VR_PACK_I8x16(VR_JOIN(vr_I16x16, vr_I16x8, a, b)));
#line 72
    return VR_SHUFFLE(vr_U8x16, t_1, t_1, 0, 2, 4, 6, 8, 10, 12, 14, 1, 3, 5, 7, 9, 11, 13, 15);
}

#line 75 "../../testdata/cgen/vectors.vare"
void main_whole(vr_ctx *ctx, vr_F32x4 v, vr_I32x4 *result0, vr_U32x4 *result1, vr_F64x2 *result2) {
    vr_U32x4 t = {0};
    vr_U32x4 t_1 = {0};
    (void)ctx;
#line 75
    t = (vr_U32x4)(v >= (vr_F32x4){0x1p+31f, 0x1p+31f, 0x1p+31f, 0x1p+31f});
#line 75
    t_1 = (vr_U32x4)(v < (vr_F32x4){-0x1p+31f, -0x1p+31f, -0x1p+31f, -0x1p+31f});
#line 75
    *result0 = VR_SELECT(vr_I32x4, vr_U32x4, t, ((vr_I32x4){(int32_t)2147483647, (int32_t)2147483647, (int32_t)2147483647, (int32_t)2147483647}), (VR_SELECT(vr_I32x4, vr_U32x4, t_1, ((vr_I32x4){(int32_t)-2147483648, (int32_t)-2147483648, (int32_t)-2147483648, (int32_t)-2147483648}), (__builtin_convertvector((VR_SELECT(vr_F32x4, vr_U32x4, ((vr_U32x4)(v < (vr_F32x4){0x1p+31f, 0x1p+31f, 0x1p+31f, 0x1p+31f}) & (vr_U32x4)(v >= (vr_F32x4){-0x1p+31f, -0x1p+31f, -0x1p+31f, -0x1p+31f})), v, ((vr_F32x4){0}))), vr_I32x4)))));
#line 75
    *result1 = (vr_U32x4){vr_float_to_u32((double)v[0]), vr_float_to_u32((double)v[1]), vr_float_to_u32((double)v[2]), vr_float_to_u32((double)v[3])};
#line 75
    *result2 = VR_WIDEN(vr_F64x2, vr_F32x4, float, 1, v);
#line 75
    return;
}

#line 77 "../../testdata/cgen/vectors.vare"
void main_once(vr_ctx *ctx, vr_pass vr_p1, vr_pass vr_p2, vr_F32x4 *result0, vr_F32x4 *result1) {
    vr_I64x4 a = VR_TAKE(vr_I64x4, vr_p1);
    vr_U64x4 b = VR_TAKE(vr_U64x4, vr_p2);
    (void)ctx;
#line 77
    *result0 = VR_TO_F32x4(vr_I64x4, a);
#line 77
    *result1 = VR_TO_F32x4(vr_U64x4, b);
#line 77
    return;
}

#line 79 "../../testdata/cgen/vectors.vare"
vr_pass main_twins(vr_ctx *ctx, vr_F64x2 a, vr_F64x2 b) {
    (void)ctx;
#line 79
    return VR_PASS(vr_F32x8, (VR_JOIN(vr_F32x8, vr_F32x4, __builtin_convertvector((VR_JOIN(vr_F64x4, vr_F64x2, a, b)), vr_F32x4), (__builtin_convertvector((VR_JOIN(vr_F64x4, vr_F64x2, b, ((vr_F64x2){0}))), vr_F32x4)))));
}

#line 83 "../../testdata/cgen/vectors.vare"
VR_X86(__attribute__((target("ssse3,sse4.1,sse4.2,avx,avx2,aes")))) VR_ARM64(__attribute__((target("+aes")))) void main_newer(vr_ctx *ctx, vr_pass vr_p1, vr_pass vr_p2, vr_pass vr_p3, vr_U8x32 *result0, uint32_t *result1, vr_F32x8 *result2, vr_U8x16 *result3) {
    vr_U8x32 a = VR_TAKE(vr_U8x32, vr_p1);
    vr_U8x32 b = VR_TAKE(vr_U8x32, vr_p2);
    vr_F32x8 f = VR_TAKE(vr_F32x8, vr_p3);
    (void)ctx;
#line 84
    *result0 = VR_ADDSAT_U8x32_AVX2(VR_LOOKUP_8x32_AVX2(a, b), b);
#line 84
    *result1 = (uint32_t)VR_BITS_8x32_AVX2((vr_U8x32)(a == b));
#line 84
    *result2 = VR_SQRT_F32x8_AVX(f);
#line 84
    *result3 = VR_AESEnc(VR_HALF(vr_U8x16, vr_U8x32, 0, a), VR_LOOKUP_8x16_SSSE3(VR_HALF(vr_U8x16, vr_U8x32, 0, b), VR_HALF(vr_U8x16, vr_U8x32, 1, a)));
#line 84
    return;
}

#line 87 "../../testdata/cgen/vectors.vare"
void main_fill(vr_ctx *ctx, vr_slice s, uint16_t x) {
    vr_U16x8 v = {0};
    vr_slice t = {0};
    int64_t n = 0;
#line 88
    v = (vr_U16x8){x, x, x, x, x, x, x, x};
#line 89
    if (s.len < 8) {
#line 89
        vr_panic(ctx, 2, 7, s.len, 0); /* IndexOutOfRange */
    }
#line 89
    VR_STORE(vr_U16x8, (uint16_t *)s.data, v);
#line 90
    if (UINT64_C(8) > (uint64_t)s.len) {
#line 90
        vr_panic(ctx, 3, 8, s.len, s.cap); /* SliceOutOfRange */
    }
#line 90
    t.data = (void *)((uint16_t *)s.data + 8);
#line 90
    t.len = s.len - 8;
#line 90
    t.cap = s.cap - 8;
#line 90
    n = 8;
#line 90
    if (t.len < 8) {
#line 90
        n = t.len;
    }
#line 90
    VR_STORE_PART(vr_U16x8, (uint16_t *)t.data, v, n);
#line 91
    return;
}

#line 28 "../../testdata/cgen/vectors.vare"
vr_pass main_wrap_value(vr_ctx *ctx, void *env, vr_pass vr_p2) {
    vr_I32x8 a0 = VR_TAKE(vr_I32x8, vr_p2);
    main_One result = {0};
    (void)env;
#line 28
    result = VR_TAKE(main_One, main_wrap(ctx, VR_PASS(vr_I32x8, a0)));
#line 28
    return VR_PASS(main_One, result);
}
