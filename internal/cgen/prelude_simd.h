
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
