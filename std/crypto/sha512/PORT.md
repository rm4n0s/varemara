# `crypto/sha512`, ported

Source: Go 1.27.3, `reference/go/src/crypto/sha512` (`sha512.go` and the test `sha512_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

Ported from audited code; this port itself has not been audited.

SHA-512, SHA-384, SHA-512/224 and SHA-512/256. All of Go's package is here. The work is in `crypto/internal/sha512`.

`go run ./cmd/portcheck crypto/sha512` prints nothing for this package.

## Changed

| Go | Here | Why |
|---|---|---|
| `func New() hash.Hash`, `New384`, `New512_224`, `New512_256` | `func New() Digest` | a value, as the hashes of `std/hash`: nothing is allocated. `Digest` is the type of `crypto/internal/sha512`; Go hides it behind the interface |
| `MarshalBinary() ([]byte, error)`, `AppendBinary(b []byte) ([]byte, error)` | `MarshalBinary(a mem.Allocator = context.allocator) []byte`, `AppendBinary(b [dynamic]byte) [dynamic]byte` | new memory, and they never fail; they fit the interfaces of `encoding` all the same (SPEC §6) |
| `UnmarshalBinary(b []byte) error` | `UnmarshalBinary(b []byte, _ mem.Allocator = context.allocator) cant ...` | the allocator is for the interface of `encoding`; this method takes no memory |
| `Sum(in []byte) []byte` | `Sum(in [dynamic]byte) [dynamic]byte` | it appends |
| `Clone() (hash.Cloner, error)` | `Clone(a mem.Allocator = context.allocator) hash.Cloner` | new memory, as in `std/hash`; it never fails |

- **Nothing is registered when the program starts.** Go's package calls `crypto.RegisterHash` in an `init` function, and Varemara has none. Here `crypto.Hash.New` knows the hashes of the library (`std/crypto/PORT.md`).
- **The rotations are written out**, `x>>7 | x<<25` for Go's `bits.RotateLeft32(x, -7)`, as Go's SHA-3 has them. The native backend puts no call inline, and with the calls sha512 took twice the time there. A C compiler makes one instruction of either.
- The methods of the digest have comments, which Go leaves out.

The state of a hash has the bytes that Go's has, so each reads what the other wrote. It holds the last bytes of the input, up to a block, as they were written.

## Left out

No exported name. `boring` and the modes of FIPS 140-3 (the hash refused when they are enforced) are not ported, as the plan says.

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `crypto/sha512: invalid hash state identifier` | the tag `InvalidIdentifier` of `Digest.UnmarshalBinary` | |
| `crypto/sha512: invalid hash state size` | the tag `InvalidSize` of `Digest.UnmarshalBinary` | `size`, `want` |

A state that is refused changes nothing.

## Memory

- A `Digest` is a value without memory of its own. Nothing is allocated for it and nothing is freed. The address of the variable is a `hash.Hash`.
- `Sum512`, `Sum384`, `Sum512_224` and `Sum512_256` do not allocate. They return arrays.
- `Digest.Sum(b)` grows `b` through its allocator; `Sum(nil)` is a new array of `context.allocator`, freed with `free(sum)`.
- `Digest.MarshalBinary(a)` allocates one block of `a`, freed with `free(b, a)`. `Digest.Clone(a)` allocates one, freed with `hash.Free(c, a)`.

Free zeroes nothing, here as in Go: the memory of a digest keeps what was hashed last. A program that hashes secrets and minds that overwrites the variable.

## SIMD

Go has assembly (`crypto/internal/fips140/sha512/sha512block_amd64.s` with AVX2, `sha512block_arm64.s`, `sha512block_loong64.s`, `sha512block_ppc64x.s`, `sha512block_riscv64.s`, `sha512block_s390x.s`). A digest is one chain: each block needs the one before it, so vectors help inside a block and for several digests at once.

- `blockGeneric`: the schedule `w[16..79]` made 2 (SSE) or 4 (AVX2) words at a time was tried and was not 1.5 times as fast (step 25.9, `docs/SIMD.md`); the rounds stay scalar. The newest processors have instructions for SHA-512 (SHA512 of x86-64, of arm64), two rounds each, which `simd` does not have.
- Reading a block: 16 words of 64 bits with their bytes in the other order are one load and one shuffle for each 2 or 4.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `sha512_test.go` | 9, 3 benchmarks | 8 | `TestExtraMethods`; the benchmarks |

Go's tests are written out for each hash; here they go over a table of the kinds. The tables of vectors are Go's, whole. Added in `varemara_test.vare`: `TestUnmarshalErrors` (the two tags by their routes) and `TestClone`. The program `testdata/run/21.2-hashes` prints what it prints in Go: sums over all lengths to 699.

Speed, measured on a busy machine: about 40 MB/s natively, 230 MB/s with clang in a release.
