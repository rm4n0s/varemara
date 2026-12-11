# `container/heap`, ported

Source: Go 1.27.3, `reference/go/src/container/heap` (`heap.go`, and the test `heap_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

The package keeps the elements of a type that implements `Interface` in the order of a heap: the smallest one is at index 0. All of Go's package is here. The algorithm, its order of calls of `Less` and `Swap`, and so the place of every element after every call, are Go's.

`go run ./cmd/portcheck container/heap` prints nothing for this package.

## Changed

`Interface` has the type of the elements as a parameter, where Go's `Push` and `Pop` have an `any`. No element goes into an interface, and no call needs a type assertion.

| Go | Here | Why |
|---|---|---|
| `type Interface interface { sort.Interface; Push(x any); Pop() any }` | `type Interface[T any] interface { sort.Interface; Push(x T); Pop() T }` | `Pop` could not return an `any` that holds a value (SPEC §5.1): the copy would be gone |
| `func Init(h Interface)` | `func Init(h sort.Interface)` | `Init` uses `Len`, `Less` and `Swap` only. With `Interface[T]` every call would have to name `T`, which the compiler cannot work out |
| `func Push(h Interface, x any)` | `func Push[T any](h Interface[T], x T)` | `T` is worked out from `x`: `heap.Push(h, 3)` |
| `func Pop(h Interface) any` | `func Pop[T any](h Interface[T]) T` | called `heap.Pop[int](h)` in place of `heap.Pop(h).(int)` |
| `func Remove(h Interface, i int) any` | `func Remove[T any](h Interface[T], i int) T` | called `heap.Remove[int](h, i)` |
| `func Fix(h Interface, i int)` | `func Fix(h sort.Interface, i int)` | as `Init` |

- **Why `Pop` and `Remove` name their type.** Type arguments are worked out from the types of the arguments, laid over the types of the parameters, and not from the methods of an argument (SPEC §5.3). `heap.Pop(h)` for an `h` that is a `*IntHeap` is the diagnostic `in call to Pop, cannot infer T`. A wrong type argument is a diagnostic too: `*IntHeap` is no `Interface[string]`.
- **`Push` of a number without a type** is a push of an `int`. A heap of another type of number is given `heap.Push(h, int64(3))` or `heap.Push[int64](h, 3)`.
- **`Init` and `Fix` take any `sort.Interface`**, so also a type without `Push` and `Pop`, for which Go's do not compile. Every call that compiles in Go compiles here.

A type that is a heap is usually a `[dynamic]T` here, where Go's is a `[]T`: its `Push` appends, and only a dynamic array grows. Its `Pop` shortens the array with `*h = (*h)[:n-1]`.

## Left out

Nothing.

## Errors and their tags

None: no function of the package fails. As in Go, `Pop` of an empty heap and an index that is not in the heap reach the `Swap` of the program with an index outside its array, which is a panic there.

## Memory

No function of the package allocates, frees or keeps anything. `TestNoMemory` runs every one of them under an allocator that counts and asks for zero.

- The array is the program's: its `Push` takes memory when the array grows, from the allocator that the array holds, and the program frees the array.
- An element that owns memory belongs to the heap until `Pop` or `Remove` returns it, and then to the caller. What is still in the heap when the program is done is freed by the program: it goes over its array.
- `Pop` does not allocate, and neither does `Remove`: the result is the element.

## SIMD

Nothing here is a loop over bytes or numbers: every comparison and every swap is a call of a method of the program. Go has no assembly for the package.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `heap_test.go` | 7, 1 benchmark | 7 | the benchmark `BenchmarkDup` (`varemara test` has none yet) |
| `example_intheap_test.go`, `example_pq_test.go` | 2 examples | | both: `varemara test` has no example tests. The program `11.23-heap` has them |

Four tests are of this port (`varemara_test.vare`): `TestNoMemory`, `TestRandom` (4000 random operations beside a plain array), `TestPointers` (elements that are pointers, freed by the program) and `TestTypes` (a heap of `int8`, and a variable of the type `Interface[int8]`). In all, 11 tests. The package has no tags, so `varemara test` asks for none.

One program under `testdata/run`: `11.23-heap` has Go's two examples and prints the whole array after each of 12 pushes, a `Remove` and a `Fix`. Its output is what the same program prints in Go 1.27.3.

What changed in the tests that were ported: `myHeap` is a dynamic array, made by `newHeap` in the temporary memory of the test; there is no `t.Helper`; `TestFix` takes its random indexes from SplitMix64 (`random`) in place of `math/rand`.
