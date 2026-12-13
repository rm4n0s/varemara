# `hash`, ported

Source: Go 1.27.3, `reference/go/src/hash` (`hash.go`, `marshal_test.go`, `example_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

The package has the interfaces that every hash function satisfies: `Hash`, `Hash32`, `Hash64`, `Cloner` and `XOF`. All of it is here. The hashes are in packages of their own: `hash/crc32`, `hash/crc64`, `hash/adler32` and `hash/fnv` came with this one (step 11.24); those of `crypto` come later. `hash/maphash` is left out (below).

`go run ./cmd/portcheck hash` prints nothing for this package.

## Changed

| Go | Here | Why |
|---|---|---|
| `Sum(b []byte) []byte` of `Hash` | `Sum(b [dynamic]byte) [dynamic]byte` | it appends, and only a dynamic array grows. `Sum(nil)` works as in Go: the result is a new array from `context.allocator`, freed with `free(sum)`. For another allocator give it `make([dynamic]byte, 0, h.Size(), a)` |
| `Clone() (Cloner, error)` of `Cloner` | `Clone(a mem.Allocator = context.allocator) Cloner cant Unsupported` | new memory; `errors.ErrUnsupported` is the tag |
| | `func Free(h Hash, a mem.Allocator = context.allocator)` | new: it gives back what `Clone` returned. See below |

- **`Write` of a `Hash` has `cant`**, because `Hash` embeds `io.Writer` (an interface in an interface works as in Go). The `Write` of a hash of the library never fails and has none (SPEC §6): on the value the call is `h.Write(p)`, and through the interface it is `_, _ = h.Write(p)`, or uses `try`. `bytes.Buffer` and `strings.Builder` are the same.
- **The `New` functions of the hashes return a value, not an interface.** In Go `crc32.NewIEEE()` returns a `hash.Hash32` over memory that the collector frees. An interface here holds a pointer and frees nothing, and a hash has no memory besides its state, so `New` returns the state, as `strings.NewReader` does: `h := crc32.NewIEEE()`, then `h.Write(p)`, and `&h` where a `hash.Hash` or an `io.Writer` is wanted (`io.Copy(&h, r)`). Nothing is allocated and nothing is freed.
- **The types of the hashes are exported** (`crc32.Digest`, `fnv.Sum32a`), where Go's are not (`digest`, `sum32a`). A program must name the type to keep a hash in a field of a struct, and to name a tag of `UnmarshalBinary`.
- **`Free` is for code that has only the interface.** `free(x)` needs a pointer. A `Cloner` is therefore one block of its allocator, whatever the hash is, and `Free` gives that block back. Code that knows the type needs neither: `d := h` is a clone of `h`.

## Left out

| What | Why |
|---|---|
| the package `hash/maphash` | step 11.24 leaves it out, and there is no package for it. It gives a program the hash function of Go's maps, with a random seed for each process, from Go's runtime; `hash/fnv` and `hash/crc64` hash bytes |
| the interfaces `encoding.BinaryMarshaler`, `BinaryAppender` and `BinaryUnmarshaler` | this package does not name them: the hashes have the methods, and satisfy the interfaces of the package `encoding` (since step 19.1) |

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| an error that wraps `errors.ErrUnsupported` | the tag `Unsupported` of the interface method `Cloner.Clone` | none |

No function of the package fails by itself. `Clone` of the hashes of `hash/...` never fails.

## Memory

- `Clone(a)` of a `Cloner` allocates: one block of `a`, freed with `Free(c, a)`.
- `Sum(b)` appends to `b`, which grows through the allocator that it holds.
- `Free(h, a)` gives the block to `a`. It is for the result of `Clone` and for a pointer from `new(T, a)`, never for the address of a variable. A nil `h` is no memory.

## SIMD

No function of the package is a loop.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `marshal_test.go` | 1 (17 rows) | 1 (9 rows), in `std/internal/testhash/marshal_test.vare` | 8 rows: md5, sha1, sha224, sha256, sha384, sha512/224, sha512/256, sha512, whose packages do not exist yet |
| `example_test.go` | 1 example | 0 | it uses `crypto/sha256`; `testdata/run/11.24-hash` does the same with `hash/crc32` |

`TestMarshalHash` cannot be a test of this package: it imports the hashes, which import `hash`, and that is a cycle (SPEC §15).

`varemara_test.vare` has 2 tests that are written for this port: `TestCloneFree` (one block, freed by `Free`, with two allocators, and nothing for nil) and `TestUnsupported` (the tag of a hash that cannot be cloned).
