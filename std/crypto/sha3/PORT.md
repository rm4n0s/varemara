# `crypto/sha3`, ported

Source: Go 1.27.3, `reference/go/src/crypto/sha3` (`sha3.go` and the test `sha3_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

Ported from audited code; this port itself has not been audited.

SHA-3 and the functions with an output of any length, SHAKE and cSHAKE. All of Go's package is here. The work is in `crypto/internal/sha3`.

`go run ./cmd/portcheck crypto/sha3` prints nothing for this package.

## Changed

| Go | Here | Why |
|---|---|---|
| `func New256() *SHA3`, `New224`, `New384`, `New512` | `func New256() SHA3` | a value: nothing is allocated. The zero value is a SHA3-256, as in Go |
| `func NewSHAKE128() *SHAKE`, `NewSHAKE256` | `func NewSHAKE128() SHAKE` | the same. The zero value is a SHAKE256 |
| `func NewCSHAKE128(N, S []byte) *SHAKE`, `NewCSHAKE256` | `func NewCSHAKE128(N, S []byte, a mem.Allocator = context.allocator) SHAKE` | `N` and `S` are kept for `Reset` |
| | `func (s *SHAKE) Free()` | new: it gives that memory back |
| `func SumSHAKE128(data []byte, length int) []byte`, `SumSHAKE256` | the same with `a` | new memory |
| `MarshalBinary`, `AppendBinary`, `Sum`, `Clone` | as in `crypto/sha256` | `std/crypto/sha256/PORT.md` |
| `func (s *SHA3) UnmarshalBinary(data []byte) error` | `func (s *SHA3) UnmarshalBinary(data []byte, _ mem.Allocator = context.allocator) cant` | the allocator is for the interface of `encoding` |
| `func (s *SHAKE) UnmarshalBinary(data []byte) error` | `func (s *SHAKE) UnmarshalBinary(data []byte, a mem.Allocator = context.allocator) cant` | the `N` and the `S` of a cSHAKE are new memory |

- **`UnmarshalBinary` changes nothing when it fails.** Go sets a part of the fields before its last two checks.
- **Nothing is registered when the program starts**: `crypto.Hash.New` knows these hashes (`std/crypto/PORT.md`).

The state of a hash has the bytes that Go's has.

## Left out

Nothing.

## Errors and their tags

`SHA3.UnmarshalBinary` and `SHAKE.UnmarshalBinary` pass on the tags of `Digest.UnmarshalBinary` of `crypto/internal/sha3`: `InvalidSize`, `InvalidIdentifier`, `InvalidFunction` and `InvalidState` (see its `PORT.md`), and a SHAKE also `SHAKE.UnmarshalBinary.InvalidSize` of that package. A state that is refused changes nothing.

Panics, with Go's texts: `sha3: Write after Read`, `sha3: Sum after Read`.

## Memory

- A `SHA3`, and a `SHAKE` that is no cSHAKE, is a value without memory of its own.
- `NewCSHAKE128(N, S, a)` and `NewCSHAKE256` allocate one block of `a` with a copy of `N` and `S`, unless both are empty. `SHAKE.Free()` gives it back. A copy of the variable has the same block: one of the two is freed. `SHAKE.UnmarshalBinary(data, a)` keeps that block, or takes one of `a` when there is none.
- `SumSHAKE128(data, length, a)` and `SumSHAKE256` allocate one block of `a`, freed with `free(out, a)`.
- `Sum224`, `Sum256`, `Sum384` and `Sum512` do not allocate. They return arrays.
- `SHA3.Sum(b)` grows `b`. `MarshalBinary(a)` and `SHA3.Clone(a)` allocate one block of `a`.

## SIMD

See `std/crypto/internal/sha3/PORT.md`.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `sha3_test.go` | 10, 9 benchmarks | 9 | `TestCSHAKELargeS`, which has an `S` of 512 MB: `TestLeftEncode` of `crypto/internal/sha3` asks for what it is about, the length in bits; the benchmarks |

The loops of `TestCSHAKEAccumulated` go to 20 and not to 200: the sums that it compares with are what Go's test prints with that number. Random numbers have a fixed start.

Added in `varemara_test.vare`: the tags by their routes, `TestClone`, `TestCSHAKEMemory`, and `TestInterfaces` (a `SHAKE` as a `hash.XOF`). The programs `21.2-hashes` and `21.2-panic-write`.

Speed, measured on a busy machine: about 20 MB/s natively, 80 MB/s with clang in a release.
