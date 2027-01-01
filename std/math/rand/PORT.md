# `math/rand`, ported

Source: Go 1.27.3, `reference/go/src/math/rand` (`rand.go`, `rng.go`, `exp.go`, `normal.go`, `zipf.go`, and the tests `auto_test.go`, `default_test.go`, `race_test.go`, `rand_test.go`, `regress_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

Pseudo-random numbers: a `Source`, a `Rand` over it with the numbers, the distributions, `Perm`, `Shuffle` and `Read`, a `Zipf`, and the functions of the package, which any thread may call. All of Go's package is here. The separate `math/rand/v2` port has its own PCG state.

A seed gives the numbers that it gives in Go, to the last bit, for every method of a `Rand` (a `Zipf` has one exception, below).

`go run ./cmd/portcheck math/rand` prints nothing for this package.

The seed of the functions of the package comes from the system (`seed_hosted.vare`). A freestanding program (SPEC §13.1) has no such source, so there they give the same numbers in every run, until `Seed` is called (`seed_freestanding.vare`).

## Changed

```go
r := rand.New(rand.NewSource(1))
defer r.Free()
p := r.Perm(5)
defer free(p)
```

| Go | Here | Why |
|---|---|---|
| `func NewSource(seed int64) Source` | `func NewSource(seed int64, a mem.Allocator = context.allocator) *rngSource` | new memory, about 5 KB. The pointer is what `free(src, a)` needs; it is a `Source` and a `Source64` wherever one is wanted, so Go's `NewSource(1).(Source64)` is written without the assertion. The type is not exported, as in Go, where it hides behind the interface |
| `func New(src Source) *Rand` | `func New(src Source) Rand` | a value, as a `bufio.Reader`: a `Rand` is a few words, and nothing is allocated for it. Its methods take its address; a function that uses the `Rand` of its caller has a `*Rand` and is given `&r` |
| | `func (r *Rand) Free()` | new. It gives back the source that `NewSource` made, so that `New(NewSource(1))` needs no name for the source. A source of the program is left alone |
| `func NewZipf(r *Rand, s, v float64, imax uint64) *Zipf` | the same with `a mem.Allocator = context.allocator` as its last parameter | new memory. It stays a pointer because nil is its answer to numbers that make no distribution |
| `func (r *Rand) Perm(n int) []int`, `func Perm(n int) []int` | the same with `a` | new memory |
| `func (r *Rand) Read(p []byte) (n int, err error)` | `func (r *Rand) Read(p []byte) int` | it never fails; a `*Rand` is an `io.Reader` all the same (SPEC §6) |
| `func Read(p []byte) (n int, err error)` | `func Read(p []byte) int` | it never fails |
| `Perm` of a negative n: `makeslice: len out of range` | `make: length -1 out of range` | the panic of `make` |

**`Seed` works.** In Go it does nothing since 1.24, unless the environment has `GODEBUG=randseednop=0`. There is no `GODEBUG` here, and the function does what it says: from then on the top-level functions give the numbers of `New(NewSource(seed))`. `GODEBUG=randautoseed=0` (a program that starts as after `Seed(1)`) is a call of `Seed(1)`.

**The source of the top-level functions before `Seed`.** Go asks its runtime, which has a ChaCha8 generator for each thread of the system, seeded by the system. Here `runtimeSource` is SplitMix64 (Steele, Lea and Flood), whose state is a counter: a number is a mix of `start + n*gamma`, and a thread takes its `n` with one atomic addition, without a lock. `start` is chosen at the first call, from the wall clock and the monotonic clock (`runtime.Now`, `runtime.Nanotime`), the number of the process (`runtime.Getpid`) and the addresses of a variable of the stack and of the package, which the system moves from run to run. The first thread to store its choice decides. No number comes twice in a run. Like Go's package, it is nothing for secrets.

**No state that is made when the program starts** (SPEC §16.5). Go has an atomic pointer to a `Rand` that the first call allocates. Here the two sources, `globalRuntime` and `globalLocked`, are variables that start as zero, `globalSeeded` says which one is used, and each top-level function makes its `Rand` on the stack. What a `Read` leaves over for the next is in the source, under its mutex, where Go has it in the `Rand`. So `Seed` takes no memory, and `Rand.Read` and `Rand.Seed` do not look for the two sources: a program cannot have a `Rand` over them.

**`Zipf.Uint64` and Go on amd64.** It calls `math.Exp` and `math.Log`, which on amd64 are assembly in Go that differs from Go's Go code, and so from `std/math`, in the last bit for some numbers (`std/math/PORT.md`). A large value of a `Zipf` can therefore differ from Go's on amd64 in its last digits, and now and then a value is taken by the one and thrown away by the other, after which the two streams are apart. Compared with the same program in which `zipf.go` calls Go's Go code of the two functions, 60,000,000 values (75 distributions, 4 seeds) and 32,000,000 values with the largest `imax`, are equal. `ExpFloat64` and `NormFloat64` call the same functions for about one number in a hundred: 40,000,000 values of each are equal to Go's on amd64. A value that rounds to 1<<64, which only `imax` = 1<<64 - 1 can give, becomes 1<<64 - 1 here (SPEC §7.1) and 1<<63 in Go on amd64.

The two `goto` of `Float64` and `Float32` are loops.

## Left out

No exported name of Go. Not ported: `gen_cooked.go`, the Go program that writes the table of `rng.go`, which is here as Go has it, copied by a script.

## Errors and their tags

None: no function of the package fails. These are panics, with Go's texts: `invalid argument to Int63n`, `Int31n`, `Intn` and `Shuffle`, and `rand: nil Zipf`.

## Memory

- `NewSource(seed, a)` allocates one block of `a`. `(*Rand).Free()` gives it back to `a`, which the source remembers, or `free(src, a)` does when there is no `Rand`: one of the two, once. When several Rands draw from one source, one of them is freed. A second `Free` of the same `Rand` does nothing; a copy of a `Rand` is another one.
- `New` does not allocate. The source must live as long as the `Rand` is used.
- `NewZipf(r, s, v, imax, a)` allocates one block of `a`, freed with `free(z, a)`; nil takes none. It keeps `r`, which must live as long, and does not free it.
- `Perm(n, a)`, the function and the method, allocate one block of `a`, freed with `free(p, a)`.
- Nothing else takes memory, the top-level functions and `Seed` included. `TestMemory` counts it.

## SIMD

Go has no assembly for the package (its runtime has some for ChaCha8, which is not ported).

- `(*rngSource).Seed` fills 607 numbers, each from three steps of `x = 48271*x mod (1<<31 - 1)`. The steps depend on each other, but k of them are one multiplication by 48271^k: four or eight lanes can run that far apart, with products of 64 bits. It is 1,841 steps, the whole cost of `NewSource`.
- `(*rngSource).Uint64` is one addition of two numbers of `vec`, 273 and 607 places back, so a block of up to 273 numbers can be made at once with additions of 4 or 8. That needs a buffer of numbers made ahead, and is worth it only for `Read` of many bytes.
- `read` writes the low 7 bytes of each number: with numbers made ahead, a shuffle of bytes packs two or four of them at a time.
- `runtimeSource.read` can mix 2 or 4 counters at once, where the processor multiplies lanes of 64 bits.
- `Perm` and `Shuffle` swap one pair at a time, each index from the generator; `ExpFloat64`, `NormFloat64` and `Zipf.Uint64` give one number: no vectors.

What became of each is in `docs/SIMD.md`, "Every function of the PORT.md files".

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `auto_test.go` | 1 | 1 | |
| `default_test.go` | 1 | 1 | the cases with `GODEBUG=randautoseed=0` |
| `race_test.go` | 1 | 1 | |
| `rand_test.go` | 14, 16 benchmarks | 14 | two of the three cases of `TestSeedNop`, which ask that `Seed` does nothing; the benchmarks (`varemara test` has none yet) |
| `regress_test.go` | 1 | 1 | the flag `-printgolden` |
| `example_test.go` | 6 examples | | all: `varemara test` has no example tests. The program `11.22-rand` has the cases of three of them |
| `export_test.go` | helpers | | the tests are in the package and use `rn`, `kn`, `re`, `ke` and `int31n` as they are |

Eleven tests are of this port (`varemara_test.vare`): `TestFirstValues` and `TestFirstValuesDefault` (the first eight values of every function for the seed 1, from a `Rand` and from the top-level functions), `TestSeeds`, `TestOtherSource`, `TestMemory`, `TestZipfNil`, `TestZipfRange`, `TestSplitMix`, `TestDefaultStart`, `TestDefaultDistribution` and `TestThreads`. In all, Go's 18 tests and 11 of this port: 29 tests. The package has no tags, so `varemara test` asks for none. They also pass under the thread sanitizer with clang.

Nine programs under `testdata/run`: `11.22-rand` uses the package as a program does, and its 25 lines are the lines that the same program prints in Go 1.27.3 (where Go's takes a `Rand` for the last line, since its `Seed` does nothing); `11.22-shuffle-huge` is a `Shuffle` of more elements than 31 bits can number, with Go's first five swaps; `11.22-threads` has the cases of `TestDefaultRace` at the start of a process; and `11.22-int63n`, `11.22-int31n`, `11.22-intn`, `11.22-shuffle`, `11.22-perm` and `11.22-nil-zipf` are the panics.

What changed in the tests that were ported:

- They are in the package itself (`package rand`); Go's are in `rand_test` and import the package with a dot.
- `TestRegress` writes out the calls that Go's makes through `reflect`, in the same order and with the same arguments. Its 280 golden values are Go's table.
- `TestDefaultRace` starts no new process: `resetDefault` brings the top-level functions back to their state at the start of a program. It runs 8 threads where Go takes the number of processors.
- `testing` has no `Short` here. The tests take the sizes of Go's long mode, but for `TestUniformFactorial`, which stops at n = 5 where Go goes to 6, and to 3 in its short mode: n = 6 passes, plain, with `-release` and with `-sanitize`, and makes the run take 29 seconds in place of 6.
- `checkSimilarDistribution` reports to `t` where Go's makes an error for its one caller; `oneByteReader` is the one of Go's `testing/iotest`, which is not ported.
