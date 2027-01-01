# `hash/maphash`, ported

Ported from Go 1.27.3, `reference/go/src/hash/maphash` (maphash.go,
hasher.go and maphash_test.go). BSD 3-Clause, third_party/go/LICENSE.

## Changed

MakeSeed draws a nonzero word from crypto/rand. Each caller chooses the
seed for its own table. Hash chooses one lazily and keeps it across Reset.
Seed values can be shared. Hash requires a single writer. Never store a
hash for use in another process. Always compare keys in a matching bucket.

The runtime supplies the same keyed string mixer as maps for every
128-byte block and the remaining tail. Comparable uses the compiler's
map hash for the dynamic type and mixes in the caller state. Signed
zeros match. A non-reflexive key receives a fresh random result.
WriteComparable initializes a zero Hash and normalizes a full buffer
before mixing its length and the key. Numeric results are process-local.

| Go | Here | Why |
|---|---|---|
| Write, WriteString, WriteByte | No error result | Infallible |
| Sum | [dynamic]byte input and result | Appends eight little-endian bytes |
| Clone | Final allocator, no error result | One independent copy |

## Left out

All 22 exported names are present. No binary marshaling of seeds or state.

## Errors and their tags

No tags. A zero Seed, an unhashable value held in an interface and
allocation failure panic. A zero Hash is valid.

## Memory

A Hash includes its buffer. Writing, summing to a scalar and comparing
need no heap storage. Sum grows its array through its allocator. The
caller frees that array. Clone returns one block released by hash.Free.

## Outcomes

None. The random source has its own conventions. Hashing reads the
process key and supplied data without retaining references.

## SIMD

`Bytes`, `String`, `Hash.Write` and `Hash.WriteString` chain blocks through
the previous block's state. Copies use the runtime. Comparable and
WriteComparable use the existing generated map functions.

## Tests

The 16 ordinary maphash_test.go tests are grouped into seven package
tests and the unhashable fixture. Pointers stay on Varemara's fixed
stack. Channels in Go are represented by comparable references here.
Use the upstream testhash contract for cloning, size, state and reset.
Additional fixtures cover a zero seed, refused allocation, forced cache
collisions and an interface inside a nested key. The separate statistical
SMHasher suite and the Bloom filter example are outside this step.
