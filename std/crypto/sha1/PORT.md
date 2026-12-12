# `crypto/sha1`, ported

Source: Go 1.27.3, `reference/go/src/crypto/sha1` (`sha1.go`, `sha1block.go`, `sha1block_generic.go` and the test `sha1_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

Ported from audited code; this port itself has not been audited.

SHA-1, for the protocols that still have it. It is broken as a signature. All of Go's package is here.

`go run ./cmd/portcheck crypto/sha1` prints nothing for this package.

## Changed

| Go | Here | Why |
|---|---|---|
| `func New() hash.Hash` | `func New() Digest` | a value, as the hashes of `std/hash`: nothing is allocated. `Digest` is Go's `digest`; Go hides it behind the interface |
| `ConstantTimeSum(in []byte) []byte` of the hidden type | `func (d *Digest) ConstantTimeSum(in [dynamic]byte) [dynamic]byte` | it appends. It is seen here, since the type is |
| `MarshalBinary() ([]byte, error)`, `AppendBinary(b []byte) ([]byte, error)` | `MarshalBinary(a mem.Allocator = context.allocator) []byte cant`, `AppendBinary(b [dynamic]byte) [dynamic]byte cant` | new memory, and they never fail. `cant` is there for the interfaces of `encoding` |
| `UnmarshalBinary(b []byte) error` | `UnmarshalBinary(b []byte, _ mem.Allocator = context.allocator) cant ...` | the allocator is for the interface of `encoding`; this method takes no memory |
| `Sum(in []byte) []byte` | `Sum(in [dynamic]byte) [dynamic]byte` | it appends |
| `Clone() (hash.Cloner, error)` | `Clone(a mem.Allocator = context.allocator) hash.Cloner cant` | new memory, as in `std/hash` |

- **Nothing is registered when the program starts.** Go's package calls `crypto.RegisterHash` in an `init` function, and Varemara has none. Here `crypto.Hash.New` knows the hashes of the library (`std/crypto/PORT.md`).
- **The rotations are written out**, `x>>7 | x<<25` for Go's `bits.RotateLeft32(x, -7)`, as Go's SHA-3 has them. The native backend puts no call inline, and with the calls sha1 took twice the time there. A C compiler makes one instruction of either.
- The methods of the digest have comments, which Go leaves out.

The state of a hash has the bytes that Go's has, so each reads what the other wrote. It holds the last bytes of the input, up to a block, as they were written.

## Left out

No exported name. `boring` and the modes of FIPS 140-3 (the hash refused when they are enforced) are not ported, as the plan says.

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `crypto/sha1: invalid hash state identifier` | the tag `InvalidIdentifier` of `Digest.UnmarshalBinary` | |
| `crypto/sha1: invalid hash state size` | the tag `InvalidSize` of `Digest.UnmarshalBinary` | `size`, `want` |

A state that is refused changes nothing.

## Memory

- A `Digest` is a value without memory of its own. Nothing is allocated for it and nothing is freed. The address of the variable is a `hash.Hash`.
- `Sum` do not allocate. They return arrays.
- `Digest.Sum(b)` grows `b` through its allocator; `Sum(nil)` is a new array of `context.allocator`, freed with `free(sum)`.
- `Digest.MarshalBinary(a)` allocates one block of `a`, freed with `free(b, a)`. `Digest.Clone(a)` allocates one, freed with `hash.Free(c, a)`.

Free zeroes nothing, here as in Go: the memory of a digest keeps what was hashed last. A program that hashes secrets and minds that overwrites the variable.

## SIMD

Go has assembly (`sha1block_386.s`, `sha1block_amd64.s` with AVX2 and the SHA instructions, `sha1block_arm.s`, `sha1block_arm64.s`, `sha1block_loong64.s`, `sha1block_riscv64.s`, `sha1block_s390x.s`). A digest is one chain: each block needs the one before it, so vectors help inside a block and for several digests at once.

- `blockGeneric`: with the SHA instructions of x86-64 or arm64, four rounds are one instruction.
- `blockGeneric` without them: the schedule 4 words at a time, with a correction for the word that needs the one before it (the method of Max Locktyukhin); Go's AVX2 version does that for two blocks.
- Reading a block: a shuffle of the bytes for each 4 words.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `sha1_test.go` | 9, 4 benchmarks | 8 | `TestExtraMethods`; the benchmarks |

Go's tests are written out for each hash; here they go over a table of the kinds. The tables of vectors are Go's, whole. Added in `varemara_test.vare`: `TestUnmarshalErrors` (the two tags by their routes) and `TestClone`. The program `testdata/run/21.2-hashes` prints what it prints in Go: sums over all lengths to 699.

Speed, measured on a busy machine: about 28 MB/s natively, 200 MB/s with clang in a release.
