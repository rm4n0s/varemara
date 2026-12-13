# `crypto/md5`, ported

Source: Go 1.27.3, `reference/go/src/crypto/md5` (`md5.go`, `md5block.go`, `md5block_generic.go` and the test `md5_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

Ported from audited code; this port itself has not been audited.

MD5, for checksums of old formats. It is broken for everything else. All of Go's package is here.

`go run ./cmd/portcheck crypto/md5` prints nothing for this package.

## Changed

| Go | Here | Why |
|---|---|---|
| `func New() hash.Hash` | `func New() Digest` | a value, as the hashes of `std/hash`: nothing is allocated. `Digest` is Go's `digest`; Go hides it behind the interface |
| `MarshalBinary() ([]byte, error)`, `AppendBinary(b []byte) ([]byte, error)` | `MarshalBinary(a mem.Allocator = context.allocator) []byte`, `AppendBinary(b [dynamic]byte) [dynamic]byte` | new memory, and they never fail; they fit the interfaces of `encoding` all the same (SPEC §6) |
| `UnmarshalBinary(b []byte) error` | `UnmarshalBinary(b []byte, _ mem.Allocator = context.allocator) cant ...` | the allocator is for the interface of `encoding`; this method takes no memory |
| `Sum(in []byte) []byte` | `Sum(in [dynamic]byte) [dynamic]byte` | it appends |
| `Clone() (hash.Cloner, error)` | `Clone(a mem.Allocator = context.allocator) hash.Cloner` | new memory, as in `std/hash`; it never fails |

- **Nothing is registered when the program starts.** Go's package calls `crypto.RegisterHash` in an `init` function, and Varemara has none. Here `crypto.Hash.New` knows the hashes of the library (`std/crypto/PORT.md`).
- **The rotations are written out**, `x>>7 | x<<25` for Go's `bits.RotateLeft32(x, -7)`, as Go's SHA-3 has them. The native backend puts no call inline, and with the calls md5 took twice the time there. A C compiler makes one instruction of either.
- The methods of the digest have comments, which Go leaves out.

The state of a hash has the bytes that Go's has, so each reads what the other wrote. It holds the last bytes of the input, up to a block, as they were written.

## Left out

No exported name. `gen.go`, the Go program that writes `md5block.go`, is not ported: its output is, by a script. The modes of FIPS 140-3 are not ported, as the plan says.

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `crypto/md5: invalid hash state identifier` | the tag `InvalidIdentifier` of `Digest.UnmarshalBinary` | |
| `crypto/md5: invalid hash state size` | the tag `InvalidSize` of `Digest.UnmarshalBinary` | `size`, `want` |

A state that is refused changes nothing.

## Memory

- A `Digest` is a value without memory of its own. Nothing is allocated for it and nothing is freed. The address of the variable is a `hash.Hash`.
- `Sum` do not allocate. They return arrays.
- `Digest.Sum(b)` grows `b` through its allocator; `Sum(nil)` is a new array of `context.allocator`, freed with `free(sum)`.
- `Digest.MarshalBinary(a)` allocates one block of `a`, freed with `free(b, a)`. `Digest.Clone(a)` allocates one, freed with `hash.Free(c, a)`.

Free zeroes nothing, here as in Go: the memory of a digest keeps what was hashed last. A program that hashes secrets and minds that overwrites the variable.

## SIMD

Go has assembly (`md5block_386.s`, `md5block_amd64.s`, `md5block_arm.s`, `md5block_arm64.s`, `md5block_loong64.s`, `md5block_ppc64x.s`, `md5block_riscv64.s`, `md5block_s390x.s`), none of it with vectors. A digest is one chain: each block needs the one before it, so vectors help inside a block and for several digests at once.

- `blockGeneric`: each of the 64 steps needs the one before it, and there is no schedule to prepare. Vectors help only for several digests at once, which the package has no function for.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `md5_test.go` | 9, 12 benchmarks | 7 | `TestBlockGeneric` compares the assembly with the generic code, which is the only one here; `TestExtraMethods`; the benchmarks |

Go's tests are written out for each hash; here they go over a table of the kinds. The tables of vectors are Go's, whole. Added in `varemara_test.vare`: `TestUnmarshalErrors` (the two tags by their routes) and `TestClone`; `TestSize` and `TestBlockSize`, which Go has for the other hashes. The program `testdata/run/21.2-hashes` prints what it prints in Go: sums over all lengths to 699.

Speed, measured on a busy machine: about 75 MB/s natively, 410 MB/s with clang in a release.
