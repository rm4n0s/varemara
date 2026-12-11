# `container/list`, ported

Source: Go 1.27.3, `reference/go/src/container/list` (`list.go`, and the test `list_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

The package is a doubly linked list. All of Go's package is here, with `Free`, which Go does not need.

`go run ./cmd/portcheck container/list` prints nothing for this package.

## Changed

The list and its elements have the type of the values as a parameter, where a value is an `any` in Go. `Element[T]` has the field `Value T`.

| Go | Here | Why |
|---|---|---|
| `type Element struct { Value any }` | `type Element[T any] struct { Value T }` | the values have their type: no assertion, and no pointer to a hidden copy |
| `type List struct` | `type List[T any] struct` | the same |
| `func New() *List` | `func New[T any](a mem.Allocator = context.allocator) *List[T]` | new memory; called `list.New[int]()` |
| `func (l *List) Init() *List` | `func (l *List[T]) Init(a mem.Allocator = nil) *List[T]` | frees the elements that the list has; names the allocator of a list that `New` did not make |
| | `func (l *List[T]) Free()` | not in Go |
| `func (e *Element) Next() *Element` | `func (e *Element[T]) Next() *Element[T]` | the type parameter |
| `func (e *Element) Prev() *Element` | `func (e *Element[T]) Prev() *Element[T]` | the same |
| `func (l *List) Len() int` | `func (l *List[T]) Len() int` | the same |
| `func (l *List) Front() *Element` | `func (l *List[T]) Front() *Element[T]` | the same |
| `func (l *List) Back() *Element` | `func (l *List[T]) Back() *Element[T]` | the same |
| `func (l *List) Remove(e *Element) any` | `func (l *List[T]) Remove(e *Element[T]) T` | returns the value and frees the element |
| `func (l *List) PushFront(v any) *Element` | `func (l *List[T]) PushFront(v T) *Element[T]` | the type parameter; the element is memory of the list's allocator |
| `func (l *List) PushBack(v any) *Element` | `func (l *List[T]) PushBack(v T) *Element[T]` | the same |
| `func (l *List) InsertBefore(v any, mark *Element) *Element` | `func (l *List[T]) InsertBefore(v T, mark *Element[T]) *Element[T]` | the same |
| `func (l *List) InsertAfter(v any, mark *Element) *Element` | `func (l *List[T]) InsertAfter(v T, mark *Element[T]) *Element[T]` | the same |
| `func (l *List) MoveToFront(e *Element)` | `func (l *List[T]) MoveToFront(e *Element[T])` | the type parameter |
| `func (l *List) MoveToBack(e *Element)` | `func (l *List[T]) MoveToBack(e *Element[T])` | the same |
| `func (l *List) MoveBefore(e, mark *Element)` | `func (l *List[T]) MoveBefore(e, mark *Element[T])` | the same |
| `func (l *List) MoveAfter(e, mark *Element)` | `func (l *List[T]) MoveAfter(e, mark *Element[T])` | the same |
| `func (l *List) PushBackList(other *List)` | `func (l *List[T]) PushBackList(other *List[T])` | the type parameter; both lists hold values of one type |
| `func (l *List) PushFrontList(other *List)` | `func (l *List[T]) PushFrontList(other *List[T])` | the same |

- **An element is gone after `Remove`.** In Go a removed element lives on: it has its `Value`, its `Next` and `Prev` are nil, and a second `Remove` of it does nothing. Here its memory went back to the allocator, and every use of the pointer is undefined (SPEC §7.1): `e.Value` (it is what `Remove` returned), `e.Next()`, and a second `Remove(e)`, which can also hit a new element that got the same memory. A loop that removes elements takes `e.Next()` before it calls `Remove`. The same holds for every element after `Init` and after `Free`.
- **`Remove` of an element of another list** does nothing but return its value, as in Go: the element is not freed.
- **`New` returns a pointer**, as in Go, and not a value as `bufio.NewReader` and `bytes.NewBuffer` do here. The elements point to the list, and the first and the last one to the sentinel inside it. A list that was returned by value after something was inserted would leave them pointing to a variable that is gone.

## Left out

Nothing.

## Errors and their tags

None: no function of the package fails. No memory is a panic (`out of memory`), as for `new`.

## Memory

- `New[T](a)` allocates the list, one block of `a`. The list keeps `a`.
- `PushFront`, `PushBack`, `InsertBefore` and `InsertAfter` allocate the element, one block of the list's allocator. With a mark that is not in the list, the last two allocate nothing and return nil. `PushBackList` and `PushFrontList` allocate one block for each element of the other list.
- `Remove` frees the element, and `Init` frees all of them. The `Move` methods, `Next`, `Prev`, `Front`, `Back` and `Len` neither allocate nor free.
- `Free` frees every element, and the list itself when `New` made it: the pointer must not be used after that. `Free` of a nil list does nothing.
- **The zero value** is an empty list without an allocator. It takes `context.allocator` at its first insertion, as a dynamic array does, and keeps it when the context has another one later. `l.Init(a)` names the allocator instead: this is the way for a `List[T]` that is a variable or a field. `Free` makes it the zero value again, so it can be used again (and then takes the allocator that the context has at that time), and a second `Free` does nothing.
- **`Init(a)` of a list that has elements** gives those back to the old allocator first. A list from `New` whose elements move to another allocator keeps its own block in the allocator of `New`, and `Free` gives each back to the right one.
- **The values are not freed.** The list does not know what a value owns. `Remove` hands the value to the caller; before `Init` and `Free` the program goes over the list and frees what the values own. `PushBackList` and `PushFrontList` copy the values by assignment: a pointer is in both lists then, and what it points to is freed once. In a `List[any]` the interface points to a value that must live as long as the list (SPEC §5.1).

## SIMD

Nothing here is a loop over bytes or numbers: the loops follow pointers from element to element. Go has no assembly for the package.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `list_test.go` | 10 | 10 | |
| `example_test.go` | 1 example | | `varemara test` has no example tests. The program `11.23-list` has it |

Eight tests are of this port (`varemara_test.vare`): `TestMemory`, `TestZeroListMemory` and `TestInitAllocator` count the blocks of tracking allocators after every step; `TestFreeNil`; `TestRemoveForeign`; `TestRemoveInLoop`; `TestOwnedValues`; and `TestRandom`, 5000 random operations beside a plain array, with Go's `checkListPointers` after each. In all, 18 tests. The package has no tags, so `varemara test` asks for none.

One program under `testdata/run`: `11.23-list` has Go's example, every other method, and a cache that forgets its least recently used entry. Its output is what the same program prints in Go 1.27.3.

What changed in the tests that were ported:

- `TestList` has a `List[any]`, since Go's puts numbers and a string into one list; the others have a `List[int]`, and `checkList` compares numbers. Every list is freed.
- `TestRemove` removes one element twice in Go. The second `Remove` here is of an element that the test made and that is in no list.
- `TestIssue6349` reads the `Value`, `Next` and `Prev` of a removed element in Go. Here the value is the result of `Remove`, and `Next` and `Prev` are asked of an element that is in no list. What Go's test checks, that a removed element keeps its value, does not hold here.
