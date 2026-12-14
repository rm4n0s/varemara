# `sort`, ported

Source: Go 1.27.3, `reference/go/src/sort` (`sort.go`, `slice.go`, `search.go`, `zsortinterface.go`, `zsortfunc.go`, and the tests `sort_test.go`, `search_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

The package sorts what has the three methods of `Interface` (`Len`, `Less`, `Swap`), and slices with a function that compares two indexes; it has the binary search `Search` and `Find`, and the helpers for slices of `int`, `float64` and `string`. All of Go's package is here. The sorting is Go's pattern-defeating quicksort, with its insertion sort and heap sort, and its stable sort by insertion and merging in place, unchanged.

`go run ./cmd/portcheck sort` prints nothing for this package.

The files have Go's names (ending in `.vare`), Go's declarations in Go's order and Go's comments.

## Changed

| Go | Here | Why |
|---|---|---|
| `func Slice(x any, less func(i, j int) bool)` | `func Slice[S ~[]E, E any](x S, less func(i, j int) bool)` | Go takes any value, finds out with `reflect` that it is a slice, and swaps two elements through `reflectlite.Swapper`. Here the type of the slice is a parameter, and the swap is a closure of the function: `x[i], x[j] = x[j], x[i]`. What is no slice does not compile, where Go panics. A call is written as in Go, `sort.Slice(people, func(i, j int) bool { ... })` |
| `func SliceStable(x any, less func(i, j int) bool)` | `func SliceStable[S ~[]E, E any](x S, less func(i, j int) bool)` | the same |
| `func SliceIsSorted(x any, less func(i, j int) bool) bool` | `func SliceIsSorted[S ~[]E, E any](x S, less func(i, j int) bool) bool` | the same; only the length of `x` is read |
| `func Reverse(data Interface) Interface`, which returns `&reverse{data}` | `func Reverse(data Interface) reverse` | the value is returned, and nothing is allocated. `sort.Sort(sort.Reverse(data))` is written as in Go: the value is put into the interface in the function that calls `Sort`, and lives there (SPEC §5.1). The type is not exported, as in Go, where it hides behind the interface |
| `type reverse struct { Interface }`, with the methods `Len` and `Swap` of the embedded field | `type reverse struct { data Interface }`, with `Len` and `Swap` written out | the embedding is inside the package: the type is not exported and stays as it was written (step 38.4) |

`zsortinterface.vare` and `zsortfunc.vare` are Go's files with the line of the port. Go generates them, and the two files of `slices`, from `gen_sort_variants.go`.

The closure that `Slice` is given is a closure of the function that calls it (SPEC §5.2), which `Slice` calls and does not keep: nothing is allocated for it.

## Left out

Nothing of Go's exported names. Of its files: `gen_sort_variants.go`, the Go program that writes the two `zsort` files (and the two of `slices`); the files that it wrote are ported as they are.

## Errors and their tags

None: no function of the package fails. `Sort`, `Stable` and `Search` do not check what they are given, as in Go: a `Less` that is no strict weak ordering sorts into some order and does not panic (`TestNonDeterministicComparison`).

## Memory

No function of the package takes memory: the sorting is in place, `Stable` merges in place (`symMerge`), `Reverse` returns a value, and the closure that `Slice` makes to swap two elements is its own. `TestNoMemory` runs every function of the package under an allocator that counts and asks for zero.

## SIMD

Nothing here is a loop over bytes or numbers that vectors would make faster as it stands: every comparison and every swap is a call of a method of an interface or of a function that the caller gave, one element at a time. `Ints`, `Float64s` and `Strings` call `slices.Sort`, whose `PORT.md` lists what vectors could do for a slice of numbers (a sorting network for the small runs that `insertionSort` handles). Go has no assembly for the package.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `sort_test.go` | 21, 18 benchmarks | 21 | the benchmarks (`varemara test` has none yet) |
| `search_test.go` | 7, 1 benchmark | 7 | the benchmark |
| `sort_slices_benchmark_test.go` | 10 benchmarks | | all |
| `example_test.go`, `example_interface_test.go`, `example_keys_test.go`, `example_multi_test.go`, `example_search_test.go`, `example_wrapper_test.go` | 19 examples | | all: `varemara test` has no example tests. The program `11.13-sort` has the cases of four of the files |
| `export_test.go` | `Heapsort`, `ReverseRange` | | the tests are in the package and call `heapSort` and `reverseRange` |

One test is of this port: `TestNoMemory` (`memory_test.vare`). In all, Go's 28 tests and 1 of this port: 29 tests. The package has no tags, so `varemara test` asks for none.

One program under `testdata/run`: `11.13-sort` uses the package from a program, with the people of Go's example of `Interface`, the three helpers, `Reverse`, `Slice` and `SliceStable` with closures over the variables of `main`, `Search`, `Find`, and 100,000 numbers. Its 27 lines are the lines that the same program prints in Go 1.27.3.

Go's tests have no case that recovers a panic to see it: `TestNonDeterministicComparison` recovers only to report a panic as a failure, and a panic ends the tests here, which reports it too.

What changed in the tests that were ported:

- They are in the package itself (`package sort`); Go's are in `sort_test` and import the package with a dot.
- `testing` has no `Short` and no `Verbose` here. The tests take the sizes of Go's long mode: `TestSortLarge_Random` sorts 1,000,000 numbers, `TestStability` 100,000 pairs, `TestHeapsortBM`, `TestStableBM` and `TestSortBM` the sizes 100, 1023, 1024 and 1025. `TestCountStableOps` and `TestCountSortOps`, which Go skips without `-v`, run for the first five sizes (Go's short mode) and log their counts, which `-v` shows. The package takes 6 seconds to build and to test, 10 with the sanitizers.
- The random numbers are SplitMix64 (`random`, with `IntN`) in place of `math/rand/v2`; `sprintInts`, `sprintFloats` and `sprintStrings` stand for `fmt.Sprintf("%v")` of a slice in a message.
- `testingData` keeps the parts of its description (`n`, `m`, `dist`, `mode`) and writes them when a test fails, where Go writes a string with `fmt.Sprintf` for every one of the slices that it sorts.
- The slices of the tests are made in `context.temp`, which a test does not free.
- `TestSearch`: its table is made in the test, and a row over `data` has the number that its closure asks for, where Go's table is a variable of the package whose rows have the closure that `f(data, x)` returns. A closure lives in the function that makes it (SPEC §5.2).
- `TestSearchWrappersDontAlloc` counts with an allocator that is the allocator of the context while the wrappers run, in place of `testing.AllocsPerRun`; Go skips it in short mode and with more than one processor.
- `TestReverseRange` and the tests of the heap sort call `reverseRange` and `heapSort`, which `export_test.go` exports for Go's tests.
