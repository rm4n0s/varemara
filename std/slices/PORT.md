# `slices`, ported

Source: Go 1.27.3, `reference/go/src/slices` (`slices.go`, `sort.go`, `zsortordered.go`, `zsortanyfunc.go`, `slices_test.go`, `sort_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

The package without `iter.go`: comparing, searching, inserting, deleting, replacing, compacting, reversing, joining and repeating slices, sorting them (Go's pattern-defeating quicksort and its stable insertion and merge sort, unchanged) and the binary search. It imports `cmp`, `math/bits`, `mem`, `runtime` and `unsafe`; Go's imports `cmp`, `iter`, `math/bits` and `unsafe`.

`go run ./cmd/portcheck slices` prints nothing for this package: 40 exported names in Go, 31 here, 9 named below as left out.

## Changed

A slice is a view and does not grow (SPEC §5): what grows is a dynamic array, which holds its allocator. So the functions of Go that may return a longer slice work on a dynamic array, the ones that return a new slice take an allocator, and the ones that read, reorder or shorten work on slices, as in Go.

| Go | Here | Why |
|---|---|---|
| `func Insert[S ~[]E, E any](s S, i int, v ...E) S` | `func Insert[E any](s [dynamic]E, i int, v ...E) [dynamic]E` | it may grow: a dynamic array (SPEC §17.1), `s = slices.Insert(s, i, v...)`. Where the array has room the body is Go's. Where it has not, Go makes a new slice and copies the three parts into it; here the values are appended, which the runtime does right also when they are a part of the array and its memory moves, and are then turned to their place with `rotateRight`, as Go's own hard case does |
| `func Replace[S ~[]E, E any](s S, i, j int, v ...E) S` | `func Replace[E any](d [dynamic]E, i, j int, v ...E) [dynamic]E` | the same. With room the body is Go's, on a view of the array, and the array gets its new length at the end. Without room the values are appended, turned to the front of what follows the replaced part, and moved down over it |
| `func Grow[S ~[]E, E any](s S, n int) S` | `func Grow[E any](s [dynamic]E, n int) [dynamic]E` | it makes room: `runtime.GrowDynamic` (SPEC §16.6) grows the array once, as an append of `n` elements would, and the length stays. Go's `append(s[:cap(s)], make([]E, n)...)[:len(s)]` has no form here |
| `func Clone[S ~[]E, E any](s S) S` | `func Clone[S ~[]E, E any](s S, a mem.Allocator = context.allocator) S` | new memory: one block of exactly `len(s)` elements. Go's result "may have additional unused capacity"; this one has none |
| `func Concat[S ~[]E, E any](slices ...S) S` | the same, from `context.allocator`, and `func ConcatIn[S ~[]E, E any](a mem.Allocator, slices ...S) S` | new memory, and a `...` parameter (SPEC §17.1). One block of exactly the length; Go rounds the capacity up with `Grow` |
| `func Repeat[S ~[]E, E any](x S, count int) S` | `func Repeat[S ~[]E, E any](x S, count int, a mem.Allocator = context.allocator) S` | new memory |
| `s = append(s[:i], s[j:]...)` in `Delete` | `s = s[:i+copy(s[i:], s[j:])]` | no `append` on a slice; the same move |
| the built-in `clear(s)` | a function `clear` of the package, at the end of `slices.vare` | Varemara has no `clear` |
| the built-in `min` and `max` in `Min` and `Max` | functions `min` and `max` of the package, at the end of `sort.vare`, with `wordOf` | Varemara has neither. They do what Go's specification says of the built-in ones for two values of an ordered type: a NaN is the result when there is one, and the negative zero is less than the positive one. `TestMinMaxOfTwo` checks them |

`Delete`, `DeleteFunc`, `Compact` and `CompactFunc` return a shorter view of the slice that they were given, as in Go, and zero what is left behind it. For a dynamic array `d` the call is `d = d[:len(slices.Delete(d[:], i, j))]`.

`Clip` is Go's: `s[:len(s):len(s)]`. It is of little use here, since nothing appends to a slice.

`zsortordered.vare` and `zsortanyfunc.vare` are Go's files with the line of the port; Go generates them from `sort/gen_sort_variants.go`.

## Left out

| What | Why |
|---|---|
| `All`, `Backward`, `Values`, `AppendSeq`, `Collect`, `Sorted`, `SortedFunc`, `SortedStableFunc`, `Chunk` | the functions of `iter.go`: they take or return an iterator (`iter.Seq`), and the language has no functions as iterators (no `range` over a function) |

## Errors and their tags

None: no function of the package has `cant`. The functions panic where Go's do, with Go's messages where the panic is the function's own: `Insert`, `Delete` and `Replace` for an index outside the slice (the panic of the slice expression, `slice bounds out of range`), `Min`, `Max`, `MinFunc` and `MaxFunc` for a slice without elements (`slices.Min: empty list`), `Grow` and `Repeat` for a negative number (`cannot be negative`), `Repeat` for a result that is too long (`the result of (len(x) * count) overflows`), and `Concat` for lengths that add up to more than an `int` holds (`len out of range`).

## Memory

- `Clone(s, a)` allocates: the copy is one block of `a`, which the caller frees with `free(c, a)`. The copy of a nil slice is nil, and the copy of an empty one takes no memory.
- `Concat(slices...)` allocates from `context.allocator` and `ConcatIn(a, slices...)` from `a`: one block, which the caller frees with `free(c)` or `free(c, a)`. An empty result is nil.
- `Repeat(x, count, a)` allocates: one block of `a`, which the caller frees with `free(r, a)`; a result without elements takes no memory and is not nil.
- `Insert`, `Replace` and `Grow` grow the dynamic array through the allocator that it holds, as `append` does; the zero value of a dynamic array takes `context.allocator` at its first growth. The caller frees the array that is returned, `free(s)`, and no other copy of it.
- `Delete`, `DeleteFunc`, `Compact`, `CompactFunc`, `Clip` and `Reverse` do not allocate: what they return is a view of the slice that they were given.
- The sorts work in place. `SortStableFunc` needs no memory of its own either (Go's merge by rotations). `BinarySearch`, `Index`, `Equal`, `Compare`, `Min`, `Max` and the functions with `Func` read.
- No function uses `context.temp`.

## SIMD

Go has no assembly for this package. The functions whose work is a loop over the elements, for M25; each has a version for elements that are numbers or bytes, where vectors pay, and stays as it is for every other type:

- `Index` and `Contains`: compare 16 or 32 elements at once with the value (the same as `bytes.IndexByte` for bytes).
- `Equal`: compare the memory of two slices of whole numbers (`memequal`); floats need their own compare, because a NaN is not equal to itself.
- `Compare`: find the first element that differs, with vectors, and compare that one.
- `Min` and `Max`: `pminsd` and `pmaxsd` and their kin for whole numbers; for floats the rule for NaN and the zeros has to be kept.
- `Reverse`: reverse the elements inside a vector and swap the two ends, 16 or 32 bytes at once.
- `Compact`: compare every element with the one before it and pack the ones that differ.
- `Repeat`: the copy doubles what is already there; `memmove` does the work and is in the list of the runtime.
- `IsSorted`: compare every element with the next, many at once.
- `Sort` for numbers: sorting networks with vectors exist for the small parts of a quicksort (the insertion sort of 12 elements here); a large piece of work, to be measured before it is kept.
- `BinarySearch`: one element at each step; no work for vectors.

`Insert`, `Delete`, `Replace` and `Clone` move memory with `copy`, which is `memmove`. The functions that take a function (`IndexFunc`, `SortFunc`, `CompactFunc` and the others) call it for every element: nothing for vectors.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `slices_test.go` | 39 tests, 8 benchmarks | 35 as tests, 4 as programs | the 8 benchmarks: `testing.B` comes with a later step (SPEC P37) |
| `sort_test.go` | 13 tests | 12 as tests, 1 as programs | |
| `sort_benchmark_test.go` | 3 benchmarks and their helpers | | all |
| `iter_test.go` | 13 tests | | all: tests of `iter.go` |
| `example_test.go` | 41 examples | | all: a test file of examples |

47 of Go's 52 tests are tests here, and 2 more: `TestSortFloat64sCompare`, which is `TestSort` of Go's package `cmp` (that package cannot import this one for its tests), and `TestMinMaxOfTwo` for the functions `min` and `max`. The package has no tag, so no test of a route is needed. The tests run under the tracking allocator: no leak.

**The tests that recover a panic are programs**, since a panic ends a program of Varemara. Each makes a call that does not panic, prints a line, and must then end with the message of the panic, the route of the function and the exit code 2, with every build:

| Go's test | Programs of `testdata/run` | Cases of Go's test that have no program |
|---|---|---|
| `TestInsertPanics` (8 cases) | `11.7-insert-negative`, `11.7-insert-beyond` | the same two indexes with values and without, and for a slice that is full, has room for one more, and has more room: one check in the function, `_ = s[i:]` |
| `TestDeletePanics` (8) | `11.7-delete-negative`, `11.7-delete-beyond`, `11.7-delete-order` | a negative second index, and indexes after the capacity: the same check, `_ = s[i:j:len(s)]` |
| `TestReplacePanics` (4) | `11.7-replace-order`, `11.7-replace-beyond`, `11.7-replace-negative` | an index after the capacity |
| `TestRepeatPanics` (3) | `11.7-repeat-negative`, `11.7-repeat-overflow` | the overflow that shows in the low word of the product |
| `TestMinMaxPanics` (4) | `11.7-min-empty`, `11.7-max-empty`, `11.7-minfunc-empty`, `11.7-maxfunc-empty` | none |
| the three cases of `TestConcat_too_large` that panic | `11.7-concat-large` | two more sets of lengths; the four cases that do not panic are in the test |
| the last part of `TestGrow` | `11.7-grow-negative` | none |

How the tests are ported (`slices_test.vare` and `sort_test.vare` are written from Go's files by a small program with the changes below, then read and run):

- They are tests of the package itself (`package slices`); Go's are in `slices_test` with a dot import.
- The tests of `Insert`, `Replace` and `Grow` give a dynamic array where Go's give a slice: `dyn(s)` makes one with the elements and the room of a slice of the table, and the test frees what the function returns. `TestInsertOverlap` and `TestReplaceOverlap` take an array for every round, since it grows where it is, and the values are still a part of the array itself, also after its length.
- `TestReplaceGrow` checks in Go that the slice which was given is not changed when `Replace` allocates. A dynamic array grows where it is and gives its old memory back, so there is no original to look at: the test checks the elements of the array that grew, and that it had to grow.
- Where Go counts allocations with `testing.AllocsPerRun` (`TestInsert`, `TestGrow`, `TestConcat`), the test counts with an allocator (`mem.NewFailing(-1)`), and `TestClone` counts too.
- A clone or a result that is new memory is freed, with `defer free(...)` in the loop, which runs at the end of each round (SPEC P11).
- `equalToCmp` and `equalToIndex` return a function literal that uses their parameters after they have returned: a `clone` in temporary memory (SPEC §6.3).
- `TestInference`: Go infers the type arguments of `Reverse` from the parameter of the function that it is given to. Varemara infers type arguments from the arguments of a call only, so the test writes `Reverse[[]int]` and `Reverse[S]`.
- `TestIssue68488` is about the collector in Go (a clone of an empty part must not keep the array alive); here it checks that the clone has none of the array's memory.
- `TestNilness` has the cases of the functions that are here, with a nil and an empty dynamic array for `Insert`, `Replace` and `Grow`.
- `strings.EqualFold`, `strings.Compare`, `strings.ToLower`, `strings.Fields`, `fmt.Sprintf` and `math/rand` are small functions of the test files (`equalFold`, `compareFold`, `letter`, `sprintInts`, `random`), until those packages exist; `strconv.Itoa` takes its string from `context.temp`. `TestSortLarge_Random` and `TestStability` run with Go's full sizes: `testing.Short` does not exist yet.
- The verb `%v` with a slice stays in the messages as Go has it. The formatter of the tests writes `%!v([]int)` for it until `fmt` exists; a message is only seen when a test fails.
