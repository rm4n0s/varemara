# `strings`, ported

Source: Go 1.27.3, `reference/go/src/strings` (`strings.go`, `builder.go`, `reader.go`, `compare.go`, `clone.go`, `replace.go`, `search.go`, and the tests `strings_test.go`, `builder_test.go`, `reader_test.go`, `compare_test.go`, `clone_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

The package has the functions that work on strings (to find, to split, to join, to trim, to change the case, to replace), the type `Builder`, which builds a string piece by piece, the type `Reader`, which reads from a string, and the type `Replacer`, which replaces many strings at once. All of Go's package is here but its five iterators and the deprecated `Title`. Seven functions are added, which are part of the language in Go and need memory: `Concat` for the `+` of two strings, `Bytes`, `FromBytes`, `Runes`, `FromRunes` and `FromRune` for the conversions, and `Free`. The functions that find are those of `std/internal/stringslite` and `std/internal/bytealg`.

`go run ./cmd/portcheck strings` prints nothing for this package.

The files have Go's names (ending in `.vare`), Go's declarations in Go's order and Go's comments. `memory.vare` and `convert.vare` have the seven functions that are not Go's.

## Changed

Beyond the conventions of SPEC §17.1 (`std/README.md`):

**A function that returns a new string takes an allocator, and the string is always new memory of it.** Go returns its argument where nothing changes (`ToUpper` of a string without small letters, `Replace` that finds nothing, `Repeat` once, `Join` of one element, `Map` and `ToValidUTF8` that change nothing), because nobody frees a string there. Here the caller frees the result with `Free(s, a)`, and must be able to do that for every result, so every result is a copy; `docs/QUESTIONS.md` 62 has the other ways. The empty string is no memory. A function that returns a part of its argument (`Trim...`, `Cut...`, the elements of `Split` and `Fields`) takes no allocator, and its result is never freed.

| Go | Here | Why |
|---|---|---|
| `func Split(s, sep string) []string`, and `SplitN`, `SplitAfter`, `SplitAfterN` with their `n` | the same with `a mem.Allocator = context.allocator` as the last parameter | the list is new memory; its elements are parts of `s` |
| `func Fields(s string) []string`, `func FieldsFunc(s string, f func(rune) bool) []string` | the same with `a` | the same |
| `func Join(elems []string, sep string) string` | the same with `a` | a new string, also for one element |
| `func Map(mapping func(rune) rune, s string) string` | the same with `a` | a new string, also when nothing changes |
| `func Repeat(s string, count int) string` | the same with `a` | a new string, also for a count of one |
| `func ToUpper(s string) string`, `ToLower`, `ToTitle` | the same with `a` | a new string, also when no letter changes |
| `func ToUpperSpecial(c unicode.SpecialCase, s string) string`, `ToLowerSpecial`, `ToTitleSpecial` | the same with `a` | a new string |
| `func ToValidUTF8(s, replacement string) string` | the same with `a` | a new string, also for valid UTF-8 |
| `func Replace(s, old, new string, n int) string`, `func ReplaceAll(s, old, new string) string` | the same with `a` | a new string, also when nothing is replaced |
| `func Clone(s string) string` | the same with `a` | a new string; `Clone("")` is `""` and no memory, as in Go |

**The methods of `Reader` return their result or fail, never both** (SPEC §9.1), as those of `bytes.Reader` (`std/bytes/PORT.md`):

| Go | Here |
|---|---|
| `func (r *Reader) Read(b []byte) (n int, err error)`, `ReadByte`, `ReadRune` | `Read(b []byte) int cant EOF`, `ReadByte() byte cant EOF`, `ReadRune() (ch rune, size int) cant EOF` |
| `func (r *Reader) ReadAt(b []byte, off int64) (n int, err error)` | `ReadAt(b []byte, off int64) int cant EOF, Offset`: fewer bytes than `len(b)` are the end, without an error |
| `func (r *Reader) UnreadByte() error`, `func (r *Reader) UnreadRune() error` | `UnreadByte() cant AtBeginning`, `UnreadRune() cant AtBeginning, NotReadRune` |
| `func (r *Reader) Seek(offset int64, whence int) (int64, error)` | `Seek(offset int64, whence int) int64 cant Whence, Offset` |
| `func (r *Reader) WriteTo(w io.Writer) (n int64, err error)` | `WriteTo(w io.Writer) int64 cant ShortWrite`: the error of the writer is passed on, and the `Reader` stays where it was then |
| `func NewReader(s string) *Reader` | `func NewReader(s string) Reader`: a `Reader` has no memory of its own, so the value is returned; `&r` is the `io.Reader` |

**A `Builder` owns a dynamic array, and its string is a view:**

| Go | Here | Why |
|---|---|---|
| the field `buf []byte` | `buf [dynamic]byte` | the buffer grows (SPEC §5). A zero `Builder` takes the allocator of the context at its first write |
| | `func NewBuilder(a mem.Allocator = context.allocator) Builder` | new: a `Builder` that takes its memory from `a`. The functions of the package build their results in one |
| | `func (b *Builder) Free()` | new: it gives the bytes back and leaves the zero value |
| `func (b *Builder) String() string` | the same | the string is a view of the bytes of the `Builder`, valid until the next write, `Reset` or `Free`. In Go a string that was returned stays as it is, whatever is written after it. A program that keeps the string either clones it, or writes no more, does not free the `Builder`, and frees the string with `Free(s, a)`: the string is the start of the one block |
| `func (b *Builder) Reset()` | the same | it keeps the memory for the next string, which is written over the last one. Go's lets the memory go to the string that was returned and leaves a `Builder` that may be copied; here a copy stays a copy that must not be written to |
| `func (b *Builder) Write(p []byte) (int, error)`, and `WriteByte`, `WriteRune`, `WriteString` | `Write(p []byte) int`, `WriteByte(c byte)`, the others alike | they never fail, and have no `cant`; a `*Builder` fits the interfaces of `io` all the same (SPEC §6, `std/bytes/PORT.md`) |
| `grow`, which copies to a new slice of `bytealg.MakeNoZero` | `growBy`, which grows the array where it is when its allocator can | `grow` is a keyword; the new capacity is Go's, twice the old one and `n` |
| `copyCheck` through `abi.NoEscape` | `copyCheck` without it | the call is about Go's escape analysis |

And the rest:

- **`Repeat` has no constants of repeated characters.** Go returns a part of a constant of 128 spaces, dashes, zeros, equal signs or tabs when the result is one: no memory at all. Here the result is memory of `a` that the caller frees, so every result is built.
- **No `goto`.** `IndexRune` and `EqualFold` have three in Go; the loops are written with a flag and a `break`, as in `bytes`.
- **`string(r)` in `IndexRune`** is the rune encoded into an array of the function, and a string over it.
- **`TrimSpace` reads `s[lo]`** where Go ranges over `[]byte(s)`, a conversion that its compiler does not copy for.
- **`FieldsFunc` keeps its list of spans in `context.temp`**, and gives it back.

**A `Replacer` is a value that is built at once and freed:**

| Go | Here | Why |
|---|---|---|
| `func NewReplacer(oldnew ...string) *Replacer` | `func NewReplacer(a mem.Allocator, oldnew ...string) Replacer` | its tables are memory of `a`. The allocator is the first parameter, since nothing can stand behind the strings. The tables are built here, where Go builds them at the first use under a `sync.Once`: so the methods only read, and several threads may use one `Replacer`. The strings are not copied and must live as long |
| | `func (r *Replacer) Free()` | new: it gives the tables back; the `Replacer` replaces nothing afterwards, as the zero value |
| `func (r *Replacer) Replace(s string) string` | the same with `a` | a new string, also when nothing is replaced |
| `func (r *Replacer) WriteString(w io.Writer, s string) (n int, err error)` | `WriteString(w io.Writer, s string) (n int) cant` | the error of `w` is passed on |

Go's four algorithms are here (`singleStringReplacer` with the search of Boyer and Moore in `search.vare`, `byteReplacer`, `byteStringReplacer`, `genericReplacer` with its trie), and the same one is picked. In place of the interface `replacer` a `Replacer` has a pointer to each, of which one is set. Go's `getStringWriter` is `io.WriteString`.

**What is not in Go** (`memory.vare`, `convert.vare`):

| Function | Go | |
|---|---|---|
| `func Concat(a mem.Allocator, parts ...string) string` | `x + y + z` | the plan of the step asks for it; the diagnostic of a `+` names it |
| `func Free(s string, a mem.Allocator = context.allocator)` | the collector | it frees a string that starts where its block starts: the result of a function that says "Allocates", or the string of a `Builder` that was not freed. It does nothing for `""` |
| `func Bytes(s string, a mem.Allocator = context.allocator) []byte` | `[]byte(s)` | SPEC §5 says that the package has the conversions, with an allocator; this step names them, and the diagnostic of each conversion names its function |
| `func FromBytes(b []byte, a mem.Allocator = context.allocator) string` | `string(b)` | |
| `func Runes(s string, a mem.Allocator = context.allocator) []rune` | `[]rune(s)` | |
| `func FromRunes(runes []rune, a mem.Allocator = context.allocator) string` | `string(runes)` | |
| `func FromRune(r rune, a mem.Allocator = context.allocator) string` | `string(r)` | |

## Left out

| What | Why |
|---|---|
| `Lines`, `SplitSeq`, `SplitAfterSeq`, `FieldsSeq`, `FieldsFuncSeq` (`iter.go`) | Varemara has no iterators (SPEC §3): `Split`, `SplitAfter`, `Fields` and `FieldsFunc` return the same parts as a list |
| `Title` | deprecated in Go (with its helper `isSeparator`) |

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `io.EOF` | the tag `EOF` of `Reader.Read`, `Reader.ReadAt`, `Reader.ReadByte` and `Reader.ReadRune`. A caller asks through the interface, `err.Tag == io.Reader.Read.EOF` | |
| `io.ErrShortWrite` | `ShortWrite` of `Reader.WriteTo` | `written`, what the writer took |
| `errors.New("strings.Reader.ReadAt: negative offset")` | `Offset` of `Reader.ReadAt` | `offset` |
| `errors.New("strings.Reader.UnreadByte: at beginning of string")`, and the one of `UnreadRune` | `AtBeginning` of `Reader.UnreadByte` and of `Reader.UnreadRune` | |
| `errors.New("strings.Reader.UnreadRune: previous operation was not ReadRune")` | `NotReadRune` of `Reader.UnreadRune` | |
| `errors.New("strings.Reader.Seek: invalid whence")` | `Whence` of `Reader.Seek` | `whence` |
| `errors.New("strings.Reader.Seek: negative position")` | `Offset` of `Reader.Seek` | `offset`, the position that was asked for |

11 tags in all; the message of each is Go's text. The panics are Go's, with Go's messages: `strings: negative Repeat count`, `strings: Repeat output length overflow`, `strings: Join output length overflow`, `strings.Builder.Grow: negative count`, `strings: illegal use of non-zero Builder copied by value`, `strings.Reader.WriteTo: invalid WriteString count`; and one more, `strings: Concat output length overflow`.

## Memory

- `Split(s, sep, a)`, `SplitN`, `SplitAfter`, `SplitAfterN`, `Fields(s, a)` and `FieldsFunc(s, f, a)` allocate the list, one block of `a`, which the caller frees with `free(list, a)`. The elements are parts of `s` and are never freed. A list without elements is no block, and `SplitN` with `n == 0` returns nil.
- `Join`, `Map`, `Repeat`, `ToUpper`, `ToLower`, `ToTitle`, `ToUpperSpecial`, `ToLowerSpecial`, `ToTitleSpecial`, `ToValidUTF8`, `Replace`, `ReplaceAll`, `Clone` and `Concat` allocate one block of `a`, which the string is the start of, and which the caller frees with `Free(s, a)`. The empty string is no block, and `Free` does nothing for it. `Map` grows its block when the result is longer than its argument and four bytes.
- `FromBytes`, `FromRunes` and `FromRune` allocate the string the same way. `Bytes(s, a)` and `Runes(s, a)` allocate a slice, one block of `a`, freed with `free(b, a)`; for the empty string the slice is empty, not nil, and no block.
- `NewReplacer(a, ...)` allocates an arena over `a` for the tables, which `Replacer.Free` gives back. `Replacer.Replace(s, a)` allocates one block of `a`, the string. `Replacer.WriteString` allocates nothing.
- `Free(s, a)` frees one block of `a`. It must not be given a part of another string, nor a constant: nothing checks it.
- `FieldsFunc` takes the memory for its spans from `context.temp`, and gives it back (`TestFieldsFuncGivesItsMemoryBack`).
- `Clone` has a contract of ownership (SPEC §27.5, step 59.3): `// vet:borrow s` and `// vet:result 1 own`. Its body was read for it: it copies `s` into a new block of `a`, or returns the empty string, which is no block; `varemara vet` holds the body and every caller to it (a caller that loses the copy, or uses it after giving it away, is a finding).
- A `Builder` is one block: of the allocator of the context for a zero `Builder`, of `a` for `NewBuilder(a)`, which allocates nothing itself. A write that does not fit grows it to at least twice its capacity; `Grow(n)` makes room for `n` bytes at once (twice the capacity and `n`). `Builder.Free` gives the block back, or `Free(s, a)` of its string does when the `Builder` is let go.
- `Builder.String` does not allocate: the string is a view of the bytes of the `Builder` (see "Changed").
- A function of the family of `Cut` (`Cut`, `CutLast`, `CutPrefix`, `CutSuffix`) does not allocate: the strings are parts of `s`.
- A function of the family of `Trim` (`Trim`, `TrimLeft`, `TrimRight`, `TrimSpace`, `TrimPrefix`, `TrimSuffix`, `TrimFunc`, `TrimLeftFunc`, `TrimRightFunc`) does not allocate: the string is a part of `s`.
- A `Reader` allocates nothing, and neither do `Index`, `LastIndex`, `IndexByte`, `IndexRune`, `IndexAny`, `IndexFunc`, `Count`, `Contains`, `Compare`, `EqualFold`, `HasPrefix`, `HasSuffix` and the others that return a number or a bool.
- The end of a `Reader` is an error, and an error is a block of `context.allocator` (SPEC §9.4), which its caller holds and which is freed with its variable.

`TestMemory` counts the blocks of every function that allocates (34 cases of a string, 8 of a list, and the two slices), asks that a result which Go returns as its argument is a copy, and frees each with the allocator of the test; `TestNoMemory` asks 33 calls for no allocation; `TestBuilderMemory`, `TestBuilderGrow`, `TestBuilderAllocs` and `TestBuilderReset` count those of a `Builder`; and every test runs under the tracking allocator.

## SIMD

The versions with vectors (step 25.3, SPEC §17.4) are in `simd.vare`, over the loops of `std/internal/bytealg`; the ported code of each keeps its body under its name with the suffix `Generic`, and is what runs with `-no-simd`, for short data, and where the table says so. `simd_test.vare` compares the two with `testing/simdtest` and has the benchmarks; the numbers are in `docs/SIMD.md`. Go has no assembly in this package: its assembly is in `internal/bytealg`, whose `PORT.md` lists the files. All of them are written anew; a method that is someone's is named in `NOTICE`.

| Function | With vectors | Where the method comes from |
|---|---|---|
| `IndexByte`, `LastIndexByte`, `Count` of one byte, `Compare` | one call of `internal/bytealg` each, which has the vectors (step 25.2) | `std/internal/bytealg/PORT.md` |
| `Index`, `Contains`, `Cut`, `Count` of more bytes, `Replace` | `bytealg.Index` for a short needle (step 25.2), and `IndexByte` before it, as in Go | the same |
| `LastIndex`, `CutLast` | the first and the last byte of a needle of 2 to 64 bytes compared at 16 places at once, 64 with AVX2, from the end | Wojciech Muła, "SIMD-friendly Rabin-Karp" (`NOTICE`), from the end |
| `IndexAny`, `ContainsAny`, `LastIndexAny`, for 32 bytes and more and a set of ASCII characters | two tables of 16 entries for the halves of a byte, looked up at 16 or 32 places at once; any number of characters. It needs SSSE3 or NEON: without them the ported code | Wojciech Muła, "SIMDized check which bytes are in a set" (`NOTICE`) |
| `Split`, `SplitN`, `SplitAfter`, `SplitAfterN` on a separator of one byte, 64 bytes and more | the places of the separator in 64 bytes as the bits of one number; parts of 64 bytes and more on the average are the ported code's, which finds each with `IndexByte` | the usual bit scan |
| `Fields`, 128 bytes and more | the fields counted, and their ends found, in the bits of the white space of 64 bytes | the usual bit scan |
| `ToUpper`, `ToLower`, `ToTitle` | ASCII and its letters looked for, and the case changed, 16 or 32 bytes at once; `ToTitle` of ASCII is `ToUpper` | the usual range comparison |
| `EqualFold`, 64 bytes and more | what is ASCII and the same at the start, 16 or 32 bytes at once; the ported code goes on from there | the same |
| `ToValidUTF8`, 128 bytes and more | a string that is all ASCII, or that `utf8.ValidString` accepts with vectors, is copied at once | step 25.4 |
| `HasPrefix`, `HasSuffix`, `CutPrefix`, `CutSuffix`, `TrimPrefix`, `TrimSuffix` | the comparison of strings of the runtime, which has vectors (step 25.2) |  |
| `Replacer` with single bytes for strings, `WriteString`, 128 bytes and more | the bytes to replace found with the set, in the bits of 64 bytes. All of them must be ASCII | the set as above |
| `Replacer` of several strings, `WriteString` and so `Replace`, 64 bytes and more | the next byte that a match can start with found with the set. All those bytes must be ASCII, and no old string empty | the same |

Without a version: `Map`, `ToUpperSpecial`, `ToLowerSpecial`, `ToTitleSpecial`, `IndexFunc`, `LastIndexFunc`, `ContainsFunc`, `FieldsFunc`, `TrimFunc`, `TrimLeftFunc` and `TrimRightFunc` call a function of the program for every rune (`docs/SIMD.md`, "Without a version"), and `Split` on an empty separator makes a part for every rune. `Repeat`, `Join`, `Concat`, `Clone`, `Bytes` and `FromBytes` copy with `copy`, the runtime's `memmove`.

Tried and not kept, since they were not 1.5 times as fast from 64 bytes on or were slower below (`docs/SIMD.md`, "Tried and not kept", with the numbers): `Trim`, `TrimLeft`, `TrimRight`, `TrimSpace`, `IndexRune` of `utf8.RuneError`, `Runes`, the `Replacer` with single bytes for single bytes, `Replace` of the `Replacer` with single bytes for strings, and the `Replacer` of one string (`stringFinder.next`). All of them are the ported code.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `strings_test.go` | 41, 47 benchmarks, 1 fuzz test | 38, and the fuzz test as `TestFuzzReplace` | `TestLines` (an iterator); `TestTitle` (`Title` is left out); `TestRepeatCatchesOverflow`, which recovers a panic: two programs, see below; the benchmarks (`varemara test` has none yet) |
| `builder_test.go` | 10, 3 benchmarks | 9 | `TestBuilderGrowSizeclasses`: it asks that `Grow(18)` makes room for 19 bytes, which Go's allocator does by rounding a size up to one of its classes; a block of an allocator has the size that was asked for here. The benchmarks |
| `reader_test.go` | 9 | 9 | |
| `compare_test.go` | 3 | 3 | |
| `clone_test.go` | 1, 1 benchmark | 1 | the benchmark |
| `search_test.go` | 2 | 2 | |
| `replace_test.go` | 4, 16 benchmarks | 4 | the benchmarks. `TestPickAlgorithm` looks at the pointers; `TestWriteStringError` lets every write fail, one after the other, and not only the first |
| `iter_test.go` | 7 benchmarks | | all |
| `example_test.go` | 57 examples | | all: `varemara test` has no example tests |
| `export_test.go` | helpers | | `printNode` is in `replace_test.vare` |

Ten tests are of this port: `TestReplacerFree`; `TestMemoryOfNothing` asks for the block of a result that is empty; `TestFuzzReplace` runs the function of Go's `FuzzReplace` on its corpus, which is what `go test` does without `-fuzz`; `TestReaderWriteToFailures` and `TestReaderSeekWhence` assert the routes and the metadata of the tags that Go's tests do not reach; `TestBuilderMemory`, `TestMemory` and `TestNoMemory` count allocations and say who frees; `TestConcat` and `TestConversions` test the functions that are not Go's (Go's `TestRunes` tests `[]rune(s)` and `string(runes)`, and here `Runes` and `FromRunes`). In all, 66 of Go's 70 tests and 9 of this port: 75 tests; and `simd_test.vare`, written for this port, has 14 more, which compare each version with vectors with the ported code (89 tests). `varemara test` asks for all 11 tags and gets them.

Six programs under `testdata/run` (`19.14-leftovers` is the sixth, with `Replacer`):

- `11.12-strings` uses the package from a program; its 23 lines are the lines that the same calls print in Go 1.27.3, where `Concat` is `+` and the conversion functions are conversions.
- `11.12-builder-grow`, `11.12-builder-copy`, `11.12-repeat-negative` and `11.12-repeat-overflow` are the cases of Go's tests that recover a panic (`TestBuilderGrow`, `TestBuilderCopyPanic`, `TestRepeatCatchesOverflow`): each ends with Go's message and the exit code 2.

What changed in the tests that were ported:

- They are in the package itself (`package strings`); Go's are in `strings_test` and import the package with a dot.
- A function that allocates is given `context.temp`, which a test does not free; `TestMemory` frees. Go's `+` of two strings is `Concat(context.temp, ...)`, `string(runes)` is `FromRunes`, `[]rune(s)` is `Runes`, and `string(b)` of bytes that the test only reads is a view.
- `testing.AllocsPerRun` is `allocsOf`, or an allocator that counts is given to the function.
- `TestMap`, case 6: Go asks that `Map` with a function that changes nothing returns its argument without a copy. Here it asks for the copy.
- `TestBuilderString` keeps a copy of the first two strings, since a string of a `Builder` is valid until the next write; `TestBuilderReset` asks that `Reset` keeps the memory, where Go's asks that a write after `Reset` leaves the earlier string alone.
- `TestBuilderCopyPanic` has the methods that a copy may call; the methods that panic are the program. `Reset` and then a write on a copy is no longer among the first: `Reset` keeps the memory, and with it the mark of the `Builder` that owns it.
- `TestCaseConsistency` runs its long form, all 1,114,112 code points; `TestCompareStrings` takes Go's long lengths too, up to 99999, in a build with vectors (`simd.Enabled()`); with `-no-simd` it stops at 4097.
- "Appending to the results" is not a part of Go's tests here, as it is in `bytes`: a string cannot be appended to.
- `not(p)` of the tests of `TrimFunc` and `IndexFunc` returns a closure over `p` in Go. A closure lives in the function that makes it (SPEC §5.2), so the three negated predicates are functions (`notSpace`, `notDigit`, `notValidRune`).
- `longString`, `longSpaces` and the table of `TestRepeat`, variables of the package in Go that are made when the program starts, are made in the test; so is the table of `TestUnreadRuneError`.
- `reader_test.vare` is written from the one of `bytes`: Go's two files are the same test for test, but that `strings` has `TestWriteTo` over ten strings and lacks four of the tests of `bytes`. The route of a writer's error goes through `io.WriteString` here.
- `TestReaderAtConcurrent` and `TestEmptyReaderConcurrent` start threads with `sync.WaitGroup.Go`; they also pass under the thread sanitizer with clang.
- The random numbers of `TestIndexRandom` are SplitMix64 in place of `math/rand`, and `sprint` stands for `fmt.Sprintf` of a list.
