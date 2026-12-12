# `crypto/sha256`, ported

Source: Go 1.27.3, `reference/go/src/crypto/sha256` (`sha256.go` and the test `sha256_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

Ported from audited code; this port itself has not been audited.

SHA-256 and SHA-224. All of Go's package is here. The work is in `crypto/internal/sha256`.

`go run ./cmd/portcheck crypto/sha256` prints nothing for this package.

## Changed

| Go | Here | Why |
|---|---|---|
| `func New() hash.Hash`, `New224` | `func New() Digest` | a value, as the hashes of `std/hash`: nothing is allocated. `Digest` is the type of `crypto/internal/sha256`; Go hides it behind the interface |
| `MarshalBinary() ([]byte, error)`, `AppendBinary(b []byte) ([]byte, error)` | `MarshalBinary(a mem.Allocator = context.allocator) []byte cant`, `AppendBinary(b [dynamic]byte) [dynamic]byte cant` | new memory, and they never fail. `cant` is there for the interfaces of `encoding` |
| `UnmarshalBinary(b []byte) error` | `UnmarshalBinary(b []byte, _ mem.Allocator = context.allocator) cant ...` | the allocator is for the interface of `encoding`; this method takes no memory |
| `Sum(in []byte) []byte` | `Sum(in [dynamic]byte) [dynamic]byte` | it appends |
| `Clone() (hash.Cloner, error)` | `Clone(a mem.Allocator = context.allocator) hash.Cloner cant` | new memory, as in `std/hash` |

- **Nothing is registered when the program starts.** Go's package calls `crypto.RegisterHash` in an `init` function, and Varemara has none. Here `crypto.Hash.New` knows the hashes of the library (`std/crypto/PORT.md`).
- **The rotations are written out**, `x>>7 | x<<25` for Go's `bits.RotateLeft32(x, -7)`, as Go's SHA-3 has them. The native backend puts no call inline, and with the calls sha256 took twice the time there. A C compiler makes one instruction of either.
- The methods of the digest have comments, which Go leaves out.

The state of a hash has the bytes that Go's has, so each reads what the other wrote. It holds the last bytes of the input, up to a block, as they were written.

## Left out

No exported name. `boring` and the modes of FIPS 140-3 (the hash refused when they are enforced) are not ported, as the plan says.

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `crypto/sha256: invalid hash state identifier` | the tag `InvalidIdentifier` of `Digest.UnmarshalBinary` | |
| `crypto/sha256: invalid hash state size` | the tag `InvalidSize` of `Digest.UnmarshalBinary` | `size`, `want` |

A state that is refused changes nothing.

## Memory

- A `Digest` is a value without memory of its own. Nothing is allocated for it and nothing is freed. The address of the variable is a `hash.Hash`.
- `Sum256` and `Sum224` do not allocate. They return arrays.
- `Digest.Sum(b)` grows `b` through its allocator; `Sum(nil)` is a new array of `context.allocator`, freed with `free(sum)`.
- `Digest.MarshalBinary(a)` allocates one block of `a`, freed with `free(b, a)`. `Digest.Clone(a)` allocates one, freed with `hash.Free(c, a)`.

Free zeroes nothing, here as in Go: the memory of a digest keeps what was hashed last. A program that hashes secrets and minds that overwrites the variable.

## SIMD

Go has assembly with the SHA instructions and with AVX2 (`crypto/internal/fips140/sha256/sha256block_amd64.s`, `sha256block_386.s`, `sha256block_arm64.s`, `sha256block_loong64.s`, `sha256block_ppc64x.s`, `sha256block_riscv64.s`, `sha256block_s390x.s`). A digest is one chain: each block needs the one before it, so vectors help inside a block and for several digests at once.

- `blockGeneric`: with the SHA instructions of x86-64 (in the package `simd`, SPEC §5.4) or of arm64, two rounds are one instruction: some ten times faster. This is the one that TLS, HMAC and every signature wait for.
- `blockGeneric` without them: the schedule `w[16..63]` is made 4 (SSE) or 8 words (AVX2, two blocks at once) at a time; the rounds stay scalar. Go's AVX2 version does that.
- Reading a block: 16 words with their bytes in the other order are one load and one shuffle for each 4 or 8.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `sha256_test.go` | 13, 5 benchmarks | 10 | `TestCgo`; `TestExtraMethods` (a method that the interface does not say); `TestAllocatonsWithTypeAsserts` is a part of `TestAllocations`; the benchmarks: `varemara test` has none yet |

Go's tests are written out for each hash; here they go over a table of the kinds. The tables of vectors are Go's, whole. Added in `varemara_test.vare`: `TestUnmarshalErrors` (the two tags by their routes) and `TestClone`. The program `testdata/run/21.2-hashes` prints what it prints in Go: sums over all lengths to 699.

Speed, measured on a busy machine: about 20 MB/s natively, 80 MB/s with clang in a release.
