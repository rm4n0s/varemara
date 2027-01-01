# `math/rand/v2`, ported

Ported from Go 1.27.3, `reference/go/src/math/rand/v2` (pcg.go, rand.go,
exp.go, normal.go, zipf.go and the tests below). BSD 3-Clause, see
`third_party/go/LICENSE`. The scope is caller-seeded PCG for animation.
Do not use these numbers for secrets.

## Changed

| Go | Here | Why |
|---|---|---|
| NewPCG returns *PCG | Returns PCG | Two words of caller state |
| New returns *Rand | Returns Rand | Borrows a Source, typically &p |
| r.N(bound) | N(&r, bound) | Methods cannot have their own type parameters |
| Perm, NewZipf, MarshalBinary | Final allocator | Caller owns the result |
| AppendBinary | Dynamic byte array | Uses the array's allocator |
| UnmarshalBinary | Final optional allocator | Matches encoding.BinaryUnmarshaler |

Normal, exponential and Zipf use std/math. See math/rand/PORT.md for
the last-bit differences possible with assembly versions of Exp and Log.

## Left out

The separate source `NewChaCha8`, `ChaCha8`, `ChaCha8.Seed`, `ChaCha8.Read`,
`ChaCha8.Uint64`, `ChaCha8.MarshalBinary`, `ChaCha8.AppendBinary` and
`ChaCha8.UnmarshalBinary` is outside §17.9. The generic `Rand.N` is a
function as described above. No implicit global stream for `Int`,
`Int32`, `Int64`, `IntN`, `Int32N`, `Int64N`, `Uint`, `Uint32`, `Uint64`,
`UintN`, `Uint32N`, `Uint64N`, `Float32`, `Float64`, `NormFloat64`,
`ExpFloat64`, `Perm` or `Shuffle`. Use the Rand methods.

## Errors and their tags

PCG.UnmarshalBinary fails with InvalidPCG for a wrong length or prefix
and leaves the receiver unchanged. Invalid bounds, a nil Zipf and
allocation failure panic. NewZipf returns nil for invalid parameters.

## Memory

Keep the source alive for every Rand borrowing it and the Rand alive
for every Zipf borrowing it. Copy a PCG for independent state. Copies of
a Rand share the source. Serialize shared use. No generator startup
allocation. Free each Perm slice, MarshalBinary slice and NewZipf result
with its allocator. AppendBinary extends the caller's dynamic array.

## Outcomes

None.

## SIMD

`Rand.Perm` initializes consecutive indices before `Rand.Shuffle`. Four
indices per iteration failed the speed threshold. Each swap depends on
earlier draws and swaps. All rejection loops produce one value at a time.

## Tests

Both pcg_test.go tests, the ten rand_test.go tests for distributions,
tables, bounds, small shuffles and permutations and all 340 regress_test.go
seeded values. On 32-bit targets consume an equivalent wide draw for
bounds outside the word size, as in Go. Skip the update utility,
unseeded concurrency and ChaCha8 tests. Also check invalid states, Zipf,
independent streams and reseeding. To generate the 75.7-pcg golden, change
`rand.New(&p)` to `rand.New(p)` and run the program in Go.
