# `container/ring`, ported

Source: Go 1.27.3, `reference/go/src/container/ring` (`ring.go`, and the test `ring_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

The package has operations on circular lists. All of Go's package is here, with `Free`, which Go does not need.

`go run ./cmd/portcheck container/ring` prints nothing for this package.

## Changed

A ring has the type of its values as a parameter, where a value is an `any` in Go. The field is `Value T`, and an element that was given no value has the zero value of `T`, where Go's has nil.

| Go | Here | Why |
|---|---|---|
| `type Ring struct { Value any }` | `type Ring[T any] struct { Value T }` | the values have their type |
| `func New(n int) *Ring` | `func New[T any](n int, a mem.Allocator = context.allocator) *Ring[T]` | new memory; called `ring.New[int](5)` |
| | `func (r *Ring[T]) Free()` | not in Go |
| `func (r *Ring) Next() *Ring` | `func (r *Ring[T]) Next() *Ring[T]` | the type parameter |
| `func (r *Ring) Prev() *Ring` | `func (r *Ring[T]) Prev() *Ring[T]` | the same |
| `func (r *Ring) Move(n int) *Ring` | `func (r *Ring[T]) Move(n int) *Ring[T]` | the same |
| `func (r *Ring) Link(s *Ring) *Ring` | `func (r *Ring[T]) Link(s *Ring[T]) *Ring[T]` | the same; both rings hold values of one type |
| `func (r *Ring) Unlink(n int) *Ring` | `func (r *Ring[T]) Unlink(n int) *Ring[T]` | the type parameter; the caller frees the result |
| `func (r *Ring) Len() int` | `func (r *Ring[T]) Len() int` | the type parameter |
| `func (r *Ring) Do(f func(any))` | `func (r *Ring[T]) Do(f func(T))` | `f` gets the value with its type |

## Left out

Nothing.

## Errors and their tags

None: no function of the package fails. No memory is a panic (`out of memory`), as for `new`.

## Memory

A ring has no head that could keep an allocator: a `*Ring[T]` is any one of its elements. So **every element holds the allocator that it came from**, two words in each. An element that the program made itself (`var r ring.Ring[int]`, `&ring.Ring[int]{Value: 42}`, `new(ring.Ring[int], a)`) holds none.

- `New[T](n, a)` allocates `n` blocks of `a`, one for each element, so that a part of a ring can be freed without the rest. For an `n` that is not above zero it allocates nothing and returns nil.
- `Free` goes once around the ring and gives every element back to its own allocator. It is called on any element, and frees the whole ring. An element that holds no allocator is not freed: it becomes a ring of one element again, keeps its value, and stays the program's. `Free` of nil, the empty ring, does nothing.
- **`Link` does not allocate and frees nothing.** Two different rings are one ring after it, with elements of both allocators when they had two, and that ring is freed once. `Link` of two elements of one ring cuts out what is between them, and returns it as a ring that the caller frees.
- **`Unlink` does not allocate and frees nothing.** What it cut out is a ring of its own, which the caller frees or links somewhere else: `r.Unlink(3).Free()`. A Go program that drops the result leaks here.
- **When `Unlink` and `Link` remove nothing, the result is still a part of `r`.** `r.Unlink(n)` is `r.Next()` when `n` is a multiple of `r.Len()` above zero, as in Go (whose `TestUnlink` asks for it), and `r.Link(r.Next())` is too: to free that is to free `r`. `Unlink(n)` for `n <= 0` is nil. A caller that does not know that `n % r.Len()` is not 0 looks before it frees.
- `Next`, `Prev`, `Move`, `Len` and `Do` neither allocate nor free.
- **The values are not freed.** What they own is freed by the program before the ring, for example with `Do`. In a `Ring[any]` the interface points to a value that must live as long as the ring (SPEC §5.1).

## SIMD

Nothing here is a loop over bytes or numbers: the loops follow pointers from element to element. Go has no assembly for the package.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `ring_test.go` | 8 | 8 | |
| `example_test.go` | 7 examples | | all: `varemara test` has no example tests. The program `11.23-ring` has them |

Seven tests are of this port (`varemara_test.vare`): `TestMemory` and `TestFreeMixed` count the blocks of tracking allocators (the second frees a ring of two allocators and two elements of the test, from each of its seven elements); `TestFreeUnlinked`; `TestUnlinkMultiple`; `TestFreeZero`; `TestTypes`; and `TestRandom`, 1000 rounds of `Move`, `Unlink` and `Link` beside a plain array. In all, 15 tests. The package has no tags, so `varemara test` asks for none.

One program under `testdata/run`: `11.23-ring` has Go's seven examples, and a ring that keeps the last words of a text and grows. Its output is what the same program prints in Go 1.27.3.

What changed in the tests that were ported: the rings are `Ring[int]`, and `verify` adds every value, where Go's skips the ones that are nil (they are 0 here). Every ring is freed; in `TestUnlink` the result of `Unlink(9)` is the ring itself and is freed once.
