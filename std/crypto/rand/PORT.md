# `crypto/rand`, ported

Source: Go 1.27.3, `reference/go/src/crypto/rand` (`rand.go`, `text.go`, `util.go` and their tests), BSD 3-Clause, see `third_party/go/LICENSE`.

Ported from audited code; this port itself has not been audited.

Random bytes, numbers, primes and texts that are good for secrets. All of Go's package is here.

`go run ./cmd/portcheck crypto/rand` prints nothing for this package.

## Changed

| Go | Here | Why |
|---|---|---|
| `func Read(b []byte) (n int, err error)` | `func Read(b []byte)` | it always fills `b` and never returns an error, in Go either. `Reader.Read` is the form with both, for `io.Reader` |
| `func Int(rand io.Reader, max *big.Int) (n *big.Int, err error)` | `func Int(rand io.Reader, max *big.Int, a mem.Allocator = context.allocator) big.Int cant` | a value whose words are new memory, as `big.NewInt` |
| `func Prime(r io.Reader, bits int) (*big.Int, error)` | `func Prime(_ io.Reader, bits int, a mem.Allocator = context.allocator) big.Int cant TooFewBits` | the same |
| `func Text() string` | `func Text(a mem.Allocator = context.allocator) string` | new memory |

- **The reader of `Prime` is ignored**, as in Go since 1.26. Go has a setting of the environment that brings the old behavior back; it is not here.
- **A failure is a panic.** Go ends the program with `fatal`, which no `recover` stops; a panic of Varemara is not stopped either. A `Reader` that a program has set and that fails is one too.
- A `Reader` that a program has set writes into `b` at once. Go takes a buffer between the two, for its escape analysis.

## Left out

No exported name. `boring` and the modes of FIPS 140-3, with their generator (`drbg`), are not ported: `Read` gives the bytes of the system, as Go does outside of that mode.

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `crypto/rand: prime size must be at least 2-bit` | the tag `TooFewBits` of `Prime` | `bits` |

`Int` fails with the error of its reader; with `rand.Reader` it cannot. The panics: `crypto/rand: argument to Int is <= 0`, and `crypto/rand: failed to read random data ...`.

## Memory

- `Read` and `Reader` take none.
- `Int(rand, max, a)` and `Prime(nil, bits, a)` return a number with words of `a`, given back with `n.Free()`. The bytes that it was made of are memory of `context.allocator`, freed before they return.
- `Text(a)` allocates one string of `a`, freed with `strings.Free(s, a)`.

Free zeroes nothing, here as in Go: the bytes of a prime stay in freed memory until something else is written there.

## Constant time

`Text` takes the letter of a byte from a table, as Go does: the text is a secret, and the index depends on it. A table of 32 bytes is one line of the cache, if it starts at one. `Int` and `Prime` use `math/big`, which is not constant in time (its documentation says so), and try again for a number that does not fit, which tells nothing about the one that does.

## SIMD

No function is a loop over much data. The time goes into the call of the system and, for `Prime`, into `math/big`.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `rand_test.go` | 10, 1 benchmark | 8 | `TestReadError` is the program `testdata/run/21.6-panic-reader`; `TestSynctest` is about goroutines; the benchmark |
| `util_test.go` | 8, 1 benchmark | 6 | `TestIntEmptyMaxPanics` and `TestIntNegativeMaxPanics` are the programs `21.6-panic-int` and `21.6-panic-int-negative`; the benchmark |
| `text_test.go` | 1 | 1 | |
| `example_test.go` | | | `testdata/run/21.6-keys` does what the examples do, and more |

`TestRead` counts how often each byte comes, where Go asks `compress/flate`, which is not in the library, whether it can make the bytes shorter. `TestConcurrentRead` has 10 threads with 1000 calls, not 100. Added in `varemara_test.vare`: the bits of a prime, the errors of `Int`, and the allocator.
