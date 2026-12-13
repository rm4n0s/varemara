# `crypto/hmac`, ported

Source: Go 1.27.3, `reference/go/src/crypto/hmac/hmac.go`, `reference/go/src/crypto/internal/fips140/hmac/hmac.go` and the test `hmac_test.go`, BSD 3-Clause, see `third_party/go/LICENSE`.

Ported from audited code; this port itself has not been audited.

HMAC over any hash of the library. All of Go's package is here.

`go run ./cmd/portcheck crypto/hmac` prints nothing for this package.

## Changed

| Go | Here | Why |
|---|---|---|
| `func New(h func() hash.Hash, key []byte) hash.Hash` | `func New[H any, P interface{ *H; hash.Hash }](h func() H, key []byte) HMAC[H]` | the hashes of the library are values, and so is an HMAC over one: `hmac.New(sha256.New, key)` is written as in Go and allocates nothing that stays. Go's inner package is generic for the same reason |
| the result is a `hash.Hash` | the address of the variable is a `hash.Hash` and a `hash.Cloner` | |
| `Sum(in []byte) []byte` | `Sum(in [dynamic]byte) [dynamic]byte` | it appends |
| `Clone() (hash.Cloner, error)` | `Clone(a mem.Allocator = context.allocator) hash.Cloner cant` | new memory, as in `std/hash` |

- **One package for Go's two.** `crypto/internal/fips140/hmac` has the work in Go, and `crypto/hmac` hides its type behind the interface. Here the type is seen, and an alias of a generic type does not exist, so it stands in the public package. The packages under `crypto` that need an HMAC import this one.
- **The state after the key is a copy of the hash.** Go keeps the two pads, and their marshaled states after the first `Reset`, because a `hash.Hash` behind an interface cannot be copied. Here `innerStart` and `outerStart` are the two hashes after the key, and `Reset` is an assignment. What comes out is the same; a short message with a key that is used again needs two blocks less from the start.
- **The hash is chosen when the program is compiled.** A program that chooses it when it runs writes a `switch` with one call of `New` for each hash, as `TestHMAC` does.
- `New` does not look whether `h` gives the same hash twice (Go panics then): a function that returns a value cannot give the same one twice.
- `writePad` has no branch on the bytes of the key, only on its length, as Go's.
- **The zero value of `HMAC` panics at its first use.** Go has no such value: `New` is the one way to an HMAC there.

## Left out

No exported name. `boring`, the service indicator and the modes of FIPS 140-3, with the marks for TLS 1.3 (`MarkAsUsedInKDF`), are not ported, as the plan says. `MarshalBinary` is not here, and not in Go.

## Errors and their tags

No tag. `New` does not fail, in Go either, and `Write` and `Clone` are `cant` for `io.Writer` and `hash.Cloner` and never fail.

| Go | Here | Metadata |
|---|---|---|
| `Clone` returns an error that wraps `errors.ErrUnsupported` for a hash without `Clone` | cannot happen: the hash is a value that is copied | |
| `New` panics for a function that gives the same hash twice | cannot happen, see "Changed" | |
| none: no program has a zero value of the type | a panic at the first use of a zero `HMAC`, `crypto/hmac: use of an HMAC that New did not make` | |

## Memory

- An `HMAC[H]` is a value without memory of its own; a copy of it goes on by itself.
- `New` takes memory of `context.allocator` for the hash of a key that is longer than a block, and frees it before it returns.
- `HMAC.Sum(b)` grows `b` through its allocator; `Sum(nil)` is a new array of `context.allocator`, freed with `free(sum)`.
- `HMAC.Clone(a)` allocates one block of `a`, freed with `hash.Free(c, a)`.

Free zeroes nothing, here as in Go. A program that minds what a key leaves in memory overwrites the variable.

## SIMD

Nothing here by itself: an HMAC is as fast as its hash, and the candidates are in the PORT.md of each. Two blocks of the same length under two keys (the inner and the outer pad in `New`) are independent of each other, so `New` could hash both at once; PBKDF2 could hash several blocks at once (`std/crypto/pbkdf2/PORT.md`).

What became of each is in `docs/SIMD.md`, "Every function of the PORT.md files".

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `hmac_test.go` | 7, 3 benchmarks | 4 | `TestNoClone` and `TestNonUniqueHash` (a hash without `Clone` and a function that gives the same hash twice: no value does either); `TestExtraMethods` (a method that the interface does not say); the benchmarks |
| `hmac_wycheproof_test.go` | 1 | 0 | its vectors are read from a module that is not here |

`TestHMACHash` runs inside `TestHMAC`, for every hash and key. The vectors are Go's, whole. Added in `varemara_test.vare`: the self-test of Go's inner package, `TestClone`, `TestKeyLengths` (keys up to 300 bytes) and `TestNoMemory`. The program `testdata/run/21.3-mac` makes MACs and keys with the twelve hashes, and prints what it prints in Go.
