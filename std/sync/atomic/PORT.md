# `sync/atomic`, ported

Source: Go 1.27.3, `reference/go/src/sync/atomic` (`doc.go`, `doc_64.go`, `type.go`, `atomic_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

The package has Go's names and Go's comments. It is `//vare:nostep`: none of its functions is a step of a route (SPEC §12.3).

## How it differs

- **The compiler writes the functions.** In Go the functions of `doc.go` have no body: they are assembly, or the compiler knows them. Here each has a body in the source that says what the operation does (`*addr += delta; return *addr`), and the compiler writes one atomic operation in its place (SPEC §12.2, `internal/lower/atomic.go`); the C backend writes it with the `__atomic` builtins of gcc and clang, sequentially consistent. A test of the compiler looks at every one of the 39 (`TestAtomic`).
- **The types have no fields against copying and for alignment** (`noCopy`, `align64`, and the `[0]*T` of `Pointer`): `go vet` reads the first, and no target of Varemara has words of 32 bits.

## SIMD

None (SPEC §17.4): every function works on one word. Go's assembly for the package (`asm.s`, and `internal/runtime/atomic`) is the atomic instructions themselves, which the compiler writes here (SPEC §16.5).

## Left out

| What | Why |
|---|---|
| `Value` (`value.go`), with `Load`, `Store`, `Swap`, `CompareAndSwap` | it reads the two words of an `any` as Go's runtime lays them out, and compares what types two interfaces hold; `Pointer[T]` holds a value of one type |
| `doc_32.go` | the processors with words of 32 bits |
| the note `BUG(rsc)` of `doc.go` | it is about those processors |

## Tests

`atomic_test.vare`, 85 tests, with Go's names.

| | Tests in Go | Ported | Left out |
|---|---|---|---|
| without contention (`TestSwapInt32` to `TestStorePointerMethod`) | 78 | 78 | |
| with contention (`TestHammer32`, `TestHammer64`, `TestHammerStoreLoad`) | 3 | 3 | |
| the order of stores and loads (`TestStoreLoadSeqCst32`, `...64`, `TestStoreLoadRelAcq32`, `...64`) | 4 | 4 | |
| `TestUnaligned64`, `TestAutoAligned64` | 2 | | 2: words of 32 bits, and `reflect` |
| `TestNilDeref` | 1 | | 1: it recovers from a nil pointer, and a panic ends a program of Varemara (SPEC §7) |
| `value_test.go` | 8 | | 8: `Value` is left out |
| `example_test.go` | 2 examples | | examples are not ported |

What changed in the tests that were ported:

- The tests are in the package itself (`package atomic`): Go's are in `atomic_test` and import the package with a dot.
- `testPointers` returns an array of twelve pointers; Go appends to a slice, and one of its pointers is a byte of the heap that is left to the collector (here a variable of the package). The two `CompareAndSwapPointer` tests free the byte that they allocate.
- A goroutine is a thread of the package `thread`, and the test joins it where Go's test reads a channel. `TestHammer32` and `TestHammer64` take the hammer functions from an array where Go has a map, without the six for a `uintptr` of 32 bits, which Go's test deletes from the map on a machine with words of 64 bits.
- A hammer function that finds a mistake calls `panic` with a constant text (Go formats the value into it).
- The functions that run on other threads do not call the methods of the `testing.T`, which are for the thread of the test: the `hammerStoreLoad` functions and the four tests of the order count what is wrong in an `Int32`, and the test reports.
- `TestHammerStoreLoad` runs 100,000 rounds on each of 8 threads, where Go runs a million on each of 8 goroutines.
