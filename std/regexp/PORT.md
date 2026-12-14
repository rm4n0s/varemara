# `regexp`, ported

Source: Go 1.27.3, `reference/go/src/regexp` (`regexp.go`, `exec.go`, `backtrack.go`, `onepass.go`, the tests `all_test.go`, `find_test.go`, `exec_test.go`, `onepass_test.go`, and of `testdata` the files `basic.dat`, `nullsubexpr.dat`, `repetition.dat`, `re2-search.txt` and `README`), BSD 3-Clause, see `third_party/go/LICENSE`. The data of the tests come from AT&T (`third_party/testregex/LICENSE`) and from RE2 (`third_party/re2/LICENSE`).

The package searches text with regular expressions, in a time that grows linearly with the text. All of Go's package is here. Its errors are the tags of `regexp/syntax`.

`go run ./cmd/portcheck regexp` prints nothing for this package.

The files have Go's names (ending in `.vare`), Go's declarations in Go's order and Go's comments. `memory.vare` is of this port: the arenas, and the lists that are one block.

## Changed

**A `Regexp` owns its memory and has `Free`.** `Compile` returns a `*Regexp` that is a block of the allocator given. Its text, the names of the groups and the prefix are copies in an arena of its own, the program is the arena of `regexp/syntax`, and the machines of its searches are made by the first search and kept.

**The machines are in lists of the `Regexp`, behind one mutex.** In Go they are in five pools that all regular expressions share: the garbage collector empties them. Here `get`, `newBitState` and `newOnePassMachine` take one from the list of the `Regexp`, or make one when the list is empty, so there are as many as threads searched at the same time, and `Free` gives them back. A machine then fits its program, so the sizes of the pools (`matchSize`) are gone, and the bit vector of the backtracker grows with the texts, up to the 32 KB that Go takes at once.

**A list is one block.** In Go `FindAllStringSubmatch` returns a slice of slices, each a block of its own. Here the list and the lists in it are one block (`rows`), so `free(list, a)` gives back all of it.

| Go | Here | Why |
|---|---|---|
| `func Compile(expr string) (*Regexp, error)` | `func Compile(expr string, a mem.Allocator = context.allocator) *Regexp cant` | new memory; the error of `syntax.Parse` passes through |
| `func CompilePOSIX(expr string) (*Regexp, error)` | `func CompilePOSIX(expr string, a mem.Allocator = context.allocator) *Regexp cant` | the same |
| `func MustCompile(str string) *Regexp`, `MustCompilePOSIX` | the same with `a mem.Allocator = context.allocator` | new memory |
| `func (re *Regexp) Copy() *Regexp` | `func (re *Regexp) Copy(a mem.Allocator = context.allocator) *Regexp` | a `Regexp` of its own, compiled again: in Go the copy shares the program |
| `func Match(pattern string, b []byte) (matched bool, err error)`, `MatchString`, `MatchReader` | `func Match(pattern string, b []byte) (matched bool) cant`, and the two alike | what they compile is freed before they return |
| `func (re *Regexp) ReplaceAllString(src, repl string) string`, and the five others with `ReplaceAll` in their name | the same with `a mem.Allocator = context.allocator` | new memory in every case |
| `func QuoteMeta(s string) string` | `func QuoteMeta(s string, a mem.Allocator = context.allocator) string` | new memory in every case |
| the 16 methods with `Find` in their name that return a list, `Split` | the same with `a mem.Allocator = context.allocator` | the list is new memory |
| `func (re *Regexp) Expand(dst []byte, template []byte, src []byte, match []int) []byte`, `ExpandString` | `dst` and the result are `[dynamic]byte` | appends to a dynamic array |
| `func (re *Regexp) AppendText(b []byte) ([]byte, error)` | `func (re *Regexp) AppendText(b [dynamic]byte) [dynamic]byte` | the same; never fails |
| `func (re *Regexp) MarshalText() ([]byte, error)` | `func (re *Regexp) MarshalText(a mem.Allocator = context.allocator) []byte` | new memory; never fails |
| `func (re *Regexp) UnmarshalText(text []byte) error` | `func (re *Regexp) UnmarshalText(text []byte, a mem.Allocator = context.allocator) cant` | gives back what `re` had, and takes its memory from `a` |
| | `func (re *Regexp) Free()` | not in Go, where the collector frees |

- **What the function of `ReplaceAllStringFunc` and `ReplaceAllFunc` returns is copied and not freed**: it may be a part of its argument or a constant. When it is new memory, the function takes it from `context.temp` or from an arena: `func(s string) string { return strings.ToUpper(s, context.temp) }`.
- **`find` reports whether there is a match** and writes the positions into a list of the caller. Go's appends them to a slice and returns nil for no match. A search for up to 10 groups takes no memory for the positions (`capList`).
- **The iterators of Go 1.27 that are behind the `FindAll` methods** (`matches`, `all`, `allString` and six others, which are not exported) are the function `matches` with a callback, and `allIndex`.
- **`(*machine).add` has a list of what is left to do** where Go's calls itself for the first way of a branch and for what stands behind a capture. The depth is the number of instructions that need no character, so an expression of 60 KB (`(y)??` again and again) would be 20000 calls deep or more. The stack of a goroutine grows; the one of a thread does not. The order of the threads is Go's.
- **The gotos** of `tryBacktrack` and `doOnePass` are an inner loop and the function `runOnePass`.
- **`onePassInst` has the field `Inst`** where Go embeds `syntax.Inst`; the type is not exported, so it stays as it was written (step 38.4). What `makeOnePass` needs is an arena that goes when `compileOnePass` returns (its memory comes from the allocator of the constructor, not from the arena of the `Regexp`); the runes and the `Next` of the instructions that use them are copied.
- **`specialBytes` is constant data**, which Go's `init` computes.
- `input.context` is `input.around`: `context` is a keyword.

The comment of the package in Go names 24 methods, with eight `All` methods that return iterators; Go 1.27.3 itself does not export them. Here it names the 16 `Find` methods.

## Left out

Nothing.

## Errors and their tags

The package has no tags of its own. An expression that cannot be parsed is the error of `syntax.Parse` (`std/regexp/syntax/PORT.md` has the 14 tags), with the part of the expression that is wrong as the metadata `expr`: `err.Tag == syntax.Parse.MissingParen`. Its route is `Compile->compile->Parse.MissingParen`.

`MustCompile` and `MustCompilePOSIX` panic with Go's text.

## Memory

- `Compile`, `CompilePOSIX`, `MustCompile`, `MustCompilePOSIX` and `Regexp.Copy` allocate a `Regexp` from their allocator `a`: the struct, an arena with the copies of the text and the names and the one-pass program, and the arena of the program. Nothing stays allocated when `Compile` fails. The trees of the expression are memory of `a` too, freed before `Compile` returns.
- **Searches take memory from the same allocator**, which the `Regexp` keeps: a machine, when all that there are are in use, and more room in the queue and the bit vector of the backtracker. After the first search with a text of some length the next ones take nothing (`TestNoMemory`). So an arena in which a `Regexp` was compiled must live as long as the `Regexp`, and threads that share a `Regexp` need an allocator that is safe for them: the heap, or `mem.NewLocked`.
- `Regexp.Free` gives all of that back.
- `Regexp.String` does not allocate: the text belongs to the `Regexp`.
- `Regexp.SubexpNames` does not allocate: the list belongs to the `Regexp`.
- `Regexp.LiteralPrefix` does not allocate: the prefix belongs to the `Regexp`.
- `Regexp.Find` does not allocate: the match is a part of the text.
- `Regexp.FindString` does not allocate: the match is a part of the text.
- The other `Find` methods and `Split` allocate one block, which the caller frees with `free(list, a)`; nil, and no memory, when nothing matches. The strings and the slices of bytes in a list are parts of the text. While they run, `FindAllIndex`, `FindAllStringIndex`, the four `FindAll...Submatch...` methods and `Split` gather the matches in a second block of `a`, freed before they return.
- `ReplaceAllString`, `ReplaceAllLiteralString`, `ReplaceAllStringFunc` and `QuoteMeta` allocate the string, one block, freed with `strings.Free(s, a)`; `ReplaceAll`, `ReplaceAllLiteral`, `ReplaceAllFunc` and `MarshalText` a slice, freed with `free(b, a)`. A result without bytes is no memory.
- `Match`, `MatchString` and `MatchReader` (the functions) compile in memory of `context.allocator` and free it.

## SIMD

Go has no assembly for this package. A search is a step for each character with a decision that depends on the last one; the loops for vectors are around it:

- **The search for the prefix** (`inputString.index`, `inputBytes.index`) is `strings.Index` and `bytes.Index`, which are in the lists of those packages. It is the only fast way over text that cannot match.
- **A class or a few characters at the start of an expression** have no such way, as in Go: a search for the next byte that can begin a match would be new, and not a port.
- **`special` in `QuoteMeta`**, which looks for the next byte to escape: from 128 bytes on the first search is `bytealg.IndexAnyOf` with the bytes of `specialBytes` (`simd.vare`).
- **`bitState.reset`** makes up to 32 KB zero in a loop, for each search. It is the loop that `sync.clearBytes` is, which was measured (`docs/SIMD.md`, "Step 25.10: tried and not kept").
- **`Inst.MatchRunePos`** of `regexp/syntax` is in the list of that package.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `all_test.go` | 18, 26 benchmarks | 17 | `TestDeepEqual` (`reflect.DeepEqual` of two `Regexp`), the benchmarks (`varemara test` has none yet) |
| `find_test.go` | 18 | 18 | |
| `exec_test.go` | 4, 2 benchmarks | 4 | the benchmarks |
| `exec2_test.go` | 1 | 1, a part of the file by default | |
| `onepass_test.go` | 3 | 3 | |
| `example_test.go` | 31 examples | | all: `varemara test` has no example tests. The program `19.4-regexp` is made of them |

Nine tests are of this port, in `varemara_test.vare`: `TestErrors` (the route through every function that compiles), `TestMatchFunctions`, `TestAllocator` (everything comes from the allocator that is named, and goes back there; a list of lists is one block), `TestNoMemory`, `TestUnmarshalTwice`, `TestLongChain` (20000 branches and captures without a character), `TestManyGroups` and `TestThreads` (four threads with one `Regexp`; the package runs under the thread sanitizer too) and `TestOnePassWorkMemory` (a one-pass program keeps nothing of the memory it was made with). 53 tests in all, of which 1 is of the versions with vectors (`simd_test.vare`). They run under the tracking allocator: no leak.

The tests read `testdata` with `os` and a relative path: `varemara test` runs a package in its directory.

**`TestRE2Exhaustive` runs a part by default:** every hundredth of the 107012 expressions of `re2-exhaustive.txt.bz2` (64 MB unpacked), which is a part of each section, 57315 results. The whole file is 5716884 cases, which pass; they take some 15 to 40 seconds optimized and far more in the sanitized builds, too long for a suite that builds the tests in seven ways. `VAREMARA_RE2_ALL=1 varemara test -cc gcc -release -run RE2Exhaustive std/regexp` runs them all.

What changed in the tests that were ported:

- `errorText` puts Go's text of an error together from the message and `expr`.
- `TestMatchFunction` looks at the result. Go's returns before it does when there is no error (`if err == nil { return }`), which is a mistake there. The rows with `max` 0 are skipped, as `TestMatch` does.
- `TestFowler` also asks that there are three files.
- `tryCompile`, which recovers a panic of `Compile`, is `Compile`.

Programs under `testdata/run`: `19.4-regexp`, whose 99 lines are the ones of Go's examples, and `19.4-panic-must-compile`. Besides, every function was compared with Go's once, when the package was ported, for the 6517 expressions of `std/regexp/syntax/PORT.md`, in Perl's and in POSIX syntax, with eight texts: 88570 equal lines.
