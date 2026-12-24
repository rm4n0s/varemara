# `bytes`, ported

Source: Go 1.27.3, `reference/go/src/bytes` (`bytes.go`, `buffer.go`, `reader.go`, and the tests `bytes_test.go`, `buffer_test.go`, `reader_test.go`, `compare_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

The package has the functions that work on slices of bytes (to find, to split, to join, to trim, to change the case, to replace), the type `Buffer`, a buffer of bytes that grows and that is read and written, and the type `Reader`, which reads from a slice. All of Go's package is here but its five iterators and the deprecated `Title`. The functions that find and compare are those of `std/internal/bytealg`, which this step brought with it.

`go run ./cmd/portcheck bytes` prints nothing for this package.

The files have Go's names (ending in `.vare`), Go's declarations in Go's order and Go's comments.

## Changed

Beyond the conventions of SPEC §17.1 (`std/README.md`):

**A function that returns new bytes takes an allocator; one that returns a part of its argument does not.** Go's comments already say which is which ("returns a copy", "returns a subslice"); here the signature says it.

| Go | Here | Why |
|---|---|---|
| `func Split(s, sep []byte) [][]byte`, and `SplitN`, `SplitAfter`, `SplitAfterN` with their `n` | the same with `a mem.Allocator = context.allocator` as the last parameter | the list is new memory; its elements are parts of `s` |
| `func Fields(s []byte) [][]byte`, `func FieldsFunc(s []byte, f func(rune) bool) [][]byte` | the same with `a` | the same |
| `func Join(s [][]byte, sep []byte) []byte` | the same with `a` | new bytes |
| `func Map(mapping func(r rune) rune, s []byte) []byte` | the same with `a` | new bytes |
| `func Repeat(b []byte, count int) []byte` | the same with `a` | new bytes |
| `func ToUpper(s []byte) []byte`, `ToLower`, `ToTitle` | the same with `a` | new bytes, also when no letter changes, as in Go |
| `func ToUpperSpecial(c unicode.SpecialCase, s []byte) []byte`, `ToLowerSpecial`, `ToTitleSpecial` | the same with `a` | new bytes |
| `func ToValidUTF8(s, replacement []byte) []byte` | the same with `a` | new bytes |
| `func Runes(s []byte) []rune` | the same with `a` | new runes |
| `func Replace(s, old, new []byte, n int) []byte`, `func ReplaceAll(s, old, new []byte) []byte` | the same with `a` | new bytes, also when nothing is replaced, as in Go |
| `func Clone(b []byte) []byte` | the same with `a` | new bytes; `Clone(nil)` is nil |

**The methods of `Buffer` and `Reader` return their result or fail, never both** (SPEC §9.1), as in `io` (`std/io/PORT.md`):

| Go | Here | Why |
|---|---|---|
| `func (b *Buffer) Write(p []byte) (n int, err error)`, and `WriteString`, `WriteRune` | `func (b *Buffer) Write(p []byte) int`, the others alike | they never fail, and have no `cant`. A `Buffer` is an `io.Writer`, an `io.StringWriter` and an `io.ByteWriter` all the same (SPEC §6): through such an interface the call is one that can fail, and its error is nil |
| `func (b *Buffer) WriteByte(c byte) error` | `func (b *Buffer) WriteByte(c byte)` | the same |
| `func (b *Buffer) Read(p []byte) (n int, err error)` | `func (b *Buffer) Read(p []byte) int cant EOF` | the tag `EOF` of the method `Read` of `io.Reader` |
| `func (b *Buffer) ReadByte() (byte, error)`, `func (b *Buffer) ReadRune() (r rune, size int, err error)` | `ReadByte() byte cant EOF`, `ReadRune() (r rune, size int) cant EOF` | |
| `func (b *Buffer) UnreadByte() error`, `func (b *Buffer) UnreadRune() error` | `UnreadByte() cant NotRead`, `UnreadRune() cant NotReadRune` | |
| `func (b *Buffer) ReadBytes(delim byte) (line []byte, err error)` | `func (b *Buffer) ReadBytes(delim byte, a mem.Allocator = context.allocator) []byte cant EOF` | new bytes. Go returns the last line, which has no delimiter, together with `io.EOF`; here that line is returned without an error and the call after it fails with `EOF`. A line that does not end in `delim` is the last one, as in Go |
| `func (b *Buffer) ReadString(delim byte) (line string, err error)` | `func (b *Buffer) ReadString(delim byte, a mem.Allocator = context.allocator) string cant EOF` | the same, as a new string |
| `func (b *Buffer) Peek(n int) ([]byte, error)` | `func (b *Buffer) Peek(n int) []byte` | Go returns fewer bytes than `n` together with `io.EOF`; here fewer bytes are the end, and nothing fails |
| `func (b *Buffer) ReadFrom(r io.Reader) (n int64, err error)` | `func (b *Buffer) ReadFrom(r io.Reader) int64 cant` | the error of the reader is passed on; the bytes read before it are in the buffer |
| `func (b *Buffer) WriteTo(w io.Writer) (n int64, err error)` | `func (b *Buffer) WriteTo(w io.Writer) int64 cant ShortWrite` | the error of the writer is passed on, and the buffer keeps its bytes then: a `Write` that fails does not say how many it wrote |
| `func (r *Reader) Read(b []byte) (n int, err error)`, `ReadByte`, `ReadRune` | `Read(b []byte) int cant EOF`, `ReadByte() byte cant EOF`, `ReadRune() (ch rune, size int) cant EOF` | |
| `func (r *Reader) ReadAt(b []byte, off int64) (n int, err error)` | `func (r *Reader) ReadAt(b []byte, off int64) int cant EOF, Offset` | fewer bytes than `len(b)` are the end, as `io.ReaderAt` says here; Go returns them with `io.EOF` |
| `func (r *Reader) UnreadByte() error`, `func (r *Reader) UnreadRune() error` | `UnreadByte() cant AtBeginning`, `UnreadRune() cant AtBeginning, NotReadRune` | |
| `func (r *Reader) Seek(offset int64, whence int) (int64, error)` | `func (r *Reader) Seek(offset int64, whence int) int64 cant Whence, Offset` | the tags of `io.SectionReader.Seek` |
| `func (r *Reader) WriteTo(w io.Writer) (n int64, err error)` | `func (r *Reader) WriteTo(w io.Writer) int64 cant ShortWrite` | as `Buffer.WriteTo` |

**A `Buffer` owns a dynamic array, and a constructor returns a value:**

| Go | Here | Why |
|---|---|---|
| the field `buf []byte` | `buf [dynamic]byte` | the buffer grows, and a slice is a view that does not (SPEC §5). A zero `Buffer` takes the allocator of the context at its first write |
| | `func (b *Buffer) Free()` | new: it gives the bytes back and leaves the zero value, which is ready to use. Go's collector frees them |
| `func NewBuffer(buf []byte) *Buffer` | `func NewBuffer(buf [dynamic]byte) Buffer` | the buffer takes the array with its allocator, and grows through it. The value is returned, not a pointer to new memory: there is one thing to free, the bytes, with `Free`. The methods are called on the variable, and `&b` is the `io.Reader` or the `io.Writer` |
| `func NewBufferString(s string) *Buffer` | `func NewBufferString(s string, a mem.Allocator = context.allocator) Buffer` | the bytes of `s` are copied to new memory of `a`, as Go's `[]byte(s)` copies them |
| `func NewReader(b []byte) *Reader` | `func NewReader(b []byte) Reader` | a `Reader` has no memory of its own: nothing is allocated and nothing is freed |
| `func (b *Buffer) String() string` | the same | it returns a view of the unread bytes, not a copy, valid as long as the slice of `Bytes` is. Go's `string(b.buf[b.off:])` copies |
| `func (b *Buffer) AvailableBuffer() []byte` | the same | the slice has no length and the capacity `Available()`, as in Go, and Go's callers append to it. Here `append` takes a dynamic array (SPEC §5): a caller fills `s[:cap(s)]`, or makes a dynamic array in it through a `mem.Fixed`, as `TestWriteAppend` does, and writes what it filled |
| `var ErrTooLarge = errors.New("bytes.Buffer: too large")` | `const ErrTooLarge = "bytes.Buffer: too large"` | it is passed to `panic`, which takes a message here; a program compares nothing with it, since there is no `recover` |
| `growSlice`, which turns the panic of an allocation that fails into `ErrTooLarge` with `recover` | no `recover`: no memory is the panic of the runtime, and `ErrTooLarge` is the panic for a size that an `int` does not hold | SPEC §7 |

And the rest:

- **`grow` is `growBy`.** `grow` is a keyword of Varemara. The unread bytes slide to the start of the array and the array grows where it is, through `runtime.GrowDynamic`, when its allocator can do that; Go allocates a new slice and copies. The sizes are Go's: 64 bytes at first, then at least twice the capacity.
- **No `goto`.** `IndexRune` and `EqualFold` have three of them in Go; the loops are written with a flag and a `break`.
- **`Equal` calls `bytealg.Equal`** where Go writes `string(a) == string(b)`, which its compiler turns into the same call. `view(b)`, a string over the bytes of `b` without a copy, stands for Go's `string(b)` wherever the bytes are only read.
- **`Map` and `ToValidUTF8` build their result in a dynamic array** of `a`, which grows when the result is longer than the room that Go's code also starts with; Go grows a slice with `append`. `FieldsFunc` keeps its list of spans in `context.temp`, and gives it back.
- **A copy is never nil.** Where Go writes `append([]byte(nil), b...)`, which is nil for an empty `b` (`Join` of one empty element, `Replace` in an empty slice), the result here is empty and not nil. `Clone(nil)` is nil, as in Go.
- **The note about `go:linkname` above `Repeat`** is not kept: it is about a program that reaches into Go's package, and names no behaviour.

## Left out

| What | Why |
|---|---|
| `Lines`, `SplitSeq`, `SplitAfterSeq`, `FieldsSeq`, `FieldsFuncSeq` (`iter.go`) | Varemara has no iterators (SPEC §3): `Split`, `SplitAfter`, `Fields` and `FieldsFunc` return the same parts as a list |
| `Title` | deprecated in Go (with its helper `isSeparator`) |
| the field of `Buffer` that Go's comment speaks of, and `new(Buffer)` in the comments of the constructors | a comment about `go vet`, and Go's `new` without an allocator |

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `io.EOF` | the tag `EOF` of `Buffer.Read`, `Buffer.ReadByte`, `Buffer.ReadRune`, `Buffer.ReadBytes`, `Buffer.ReadString`, `Reader.Read`, `Reader.ReadAt`, `Reader.ReadByte` and `Reader.ReadRune`. A caller asks through the interface, `err.Tag == io.Reader.Read.EOF`, or by the method, `err.Tag == bytes.Buffer.ReadString.EOF` | |
| `io.ErrShortWrite` | `ShortWrite` of `Buffer.WriteTo` and `Reader.WriteTo` | `written`, what the writer took |
| `errors.New("bytes.Buffer: UnreadRune: previous operation was not a successful ReadRune")` | `NotReadRune` of `Buffer.UnreadRune` | |
| `errUnreadByte` | `NotRead` of `Buffer.UnreadByte` | |
| `errors.New("bytes.Reader.ReadAt: negative offset")` | `Offset` of `Reader.ReadAt` | `offset` |
| `errors.New("bytes.Reader.UnreadByte: at beginning of slice")`, and the one of `UnreadRune` | `AtBeginning` of `Reader.UnreadByte` and of `Reader.UnreadRune` | |
| `errors.New("bytes.Reader.UnreadRune: previous operation was not ReadRune")` | `NotReadRune` of `Reader.UnreadRune` | |
| `errors.New("bytes.Reader.Seek: invalid whence")` | `Whence` of `Reader.Seek` | `whence` |
| `errors.New("bytes.Reader.Seek: negative position")` | `Offset` of `Reader.Seek` | `offset`, the position that was asked for |
| `ErrTooLarge`, `errNegativeRead` | messages of a panic, as in Go | |

19 tags in all; the message of each is Go's text. The panics are Go's, with Go's messages: `bytes.Buffer.Grow: negative count`, `bytes.Buffer: truncation out of range`, `bytes.Buffer: too large`, `bytes.Buffer: reader returned negative count from Read`, `bytes.Buffer.WriteTo: invalid Write count`, `bytes.Reader.WriteTo: invalid Write count`, `bytes: negative Repeat count`, `bytes: Repeat output length overflow`.

## Memory

- `Split(s, sep, a)`, `SplitN`, `SplitAfter`, `SplitAfterN`, `Fields(s, a)` and `FieldsFunc(s, f, a)` allocate the list, one block of `a`, which the caller frees with `free(list, a)`. The elements are parts of `s` and are never freed. A list without elements is no block, and `SplitN` with `n == 0` returns nil.
- `Join`, `Repeat`, `ToUpper`, `ToLower`, `Replace`, `ReplaceAll` and `Clone` allocate one block of `a` of exactly the length of the result, which the caller frees with `free(b, a)`. A result without bytes is no block; `free` takes it all the same.
- `Map`, `ToTitle`, `ToUpperSpecial`, `ToLowerSpecial`, `ToTitleSpecial` and `ToValidUTF8` allocate one block of `a`, the dynamic array that the result is built in: it has the length of the argument at first (for `ToValidUTF8` with the replacement added) and grows when the result is longer. The slice is the start of that block, and `free(b, a)` frees it.
- `Runes(s, a)` allocates one block of `a` for the runes.
- `FieldsFunc` takes the memory for its spans from `context.temp`, and gives it back (`TestFieldsFuncGivesItsMemoryBack`).
- `TrimSpace` has a contract of ownership (SPEC §27.5, step 59.3): `// vet:borrow s` and `// vet:result 1 borrow s`. Its body was read for it: every result is `s` sliced, nil, or what `TrimFunc` returns of a slice of `s` (a call without a contract, which `vet` does not follow); a caller that frees the result, or gives it to an owner, is a finding, and the result is stale when the block of `s` is freed.
- A `Buffer` is one block: of the allocator of the context for a zero `Buffer`, 64 bytes at the first write of up to 64; of the allocator of the array that `NewBuffer` was given; of `a` for `NewBufferString(s, a)`, as long as `s`. When a write does not fit, the unread bytes slide to the start if they and the new bytes fill at most half of the capacity; otherwise the array grows to at least twice its capacity. `Buffer.Free` gives it back. `Grow(n)` makes room for `n` bytes that the next writes take without an allocation.
- `Buffer.ReadBytes(delim, a)` allocates the line, one block of `a`, freed with `free(line, a)`. `Buffer.ReadString(delim, a)` allocates the string, one block of `a`, freed with `strings.Free(line, a)`. Nothing is allocated when they fail.
- `Buffer.Bytes` does not allocate: the slice is the unread part of the buffer, valid until the buffer changes or is freed.
- `Buffer.String` does not allocate: the string is a view of the same bytes (in Go it is a copy).
- `Buffer.Next` does not allocate: the slice is a part of the buffer.
- `Buffer.Peek` does not allocate: the slice is a part of the buffer.
- `Buffer.AvailableBuffer` does not allocate: the slice is the room after the bytes of the buffer.
- A function of the family of `Cut` (`Cut`, `CutLast`, `CutPrefix`, `CutSuffix`) does not allocate: the slices are parts of `s`.
- A function of the family of `Trim` (`Trim`, `TrimLeft`, `TrimRight`, `TrimSpace`, `TrimPrefix`, `TrimSuffix`, `TrimFunc`, `TrimLeftFunc`, `TrimRightFunc`) does not allocate: the slice is a part of `s`.
- A `Reader` allocates nothing, and neither do `Index`, `LastIndex`, `IndexByte`, `IndexRune`, `IndexAny`, `IndexFunc`, `Count`, `Contains`, `Compare`, `Equal`, `EqualFold`, `HasPrefix`, `HasSuffix` and the others that return a number or a bool.
- The end of a `Buffer` or a `Reader` is an error, and an error is a block of `context.allocator` (SPEC §9.4), which its caller holds and which is freed with its variable.

`TestMemory` counts the blocks of every function that allocates and frees each with the allocator of the test, `TestNoMemory` asks 34 calls for no allocation, `TestBufferMemory`, `TestGrow`, `TestWriteAppend` and `TestNewBufferShallow` count those of a `Buffer`, and every test runs under the tracking allocator.

## SIMD

The versions with vectors (step 25.3, SPEC §17.4) are in `simd.vare`, over the loops of `std/internal/bytealg`; the ported code of each keeps its body under its name with the suffix `Generic`, and is what runs with `-no-simd`, for short data, and where the table says so. `simd_test.vare` compares the two with `testing/simdtest` and has the benchmarks; the numbers are in `docs/SIMD.md`. Go has no assembly in this package: its assembly is in `internal/bytealg`, whose `PORT.md` lists the files. All of them are written anew; a method that is someone's is named in `NOTICE`.

| Function | With vectors | Where the method comes from |
|---|---|---|
| `IndexByte`, `LastIndexByte`, `Count` of one byte, `Compare` | one call of `internal/bytealg` each, which has the vectors (step 25.2) | `std/internal/bytealg/PORT.md` |
| `Index`, `Contains`, `Cut`, `Count` of more bytes, `Replace` | `bytealg.Index` for a short needle (step 25.2), and `IndexByte` before it, as in Go | the same |
| `LastIndex`, `CutLast` | the first and the last byte of a needle of 2 to 64 bytes compared at 16 places at once, 64 with AVX2, from the end | Wojciech Muła, "SIMD-friendly Rabin-Karp" (`NOTICE`), from the end |
| `IndexAny`, `ContainsAny`, `LastIndexAny`, for 16 bytes and more and a set of ASCII characters | two tables of 16 entries for the halves of a byte, looked up at 16 or 32 places at once; any number of characters. It needs SSSE3 or NEON: without them the ported code | Wojciech Muła, "SIMDized check which bytes are in a set" (`NOTICE`) |
| `Split`, `SplitN`, `SplitAfter`, `SplitAfterN` on a separator of one byte, 64 bytes and more | the places of the separator in 64 bytes as the bits of one number; parts of 64 bytes and more on the average are the ported code's, which finds each with `IndexByte` | the usual bit scan |
| `Fields`, 64 bytes and more | the fields counted, and their ends found, in the bits of the white space of 64 bytes | the usual bit scan |
| `ToUpper`, `ToLower`, 128 bytes and more, and `ToTitle`, 64 and more | ASCII and its letters looked for, and the case changed, 16 or 32 bytes at once; `ToTitle` of ASCII is `ToUpper` | the usual range comparison |
| `EqualFold`, 64 bytes and more | what is ASCII and the same at the start, 16 or 32 bytes at once; the ported code goes on from there | the same |
| `ToValidUTF8`, 64 bytes and more | data that is all ASCII, or that `utf8.Valid` accepts with vectors, is copied at once | step 25.4 |
| `Runes` | runs of ASCII widened 16 bytes at once | the usual widening |
| `Equal`, `HasPrefix`, `HasSuffix`, `CutPrefix`, `CutSuffix`, `TrimPrefix`, `TrimSuffix` | the comparison of the runtime, which has vectors (step 25.2) |  |

Without a version: `Map`, `ToUpperSpecial`, `ToLowerSpecial`, `ToTitleSpecial`, `IndexFunc`, `LastIndexFunc`, `ContainsFunc`, `FieldsFunc`, `TrimFunc`, `TrimLeftFunc` and `TrimRightFunc` call a function of the program for every rune (`docs/SIMD.md`, "Without a version"), and `Split` on an empty separator makes a part for every rune. `Repeat`, `Join`, `Clone`, `Replace` and `Buffer` copy with `copy`, the runtime's `memmove`; `Buffer.ReadBytes` and `ReadString` look for the delimiter with `IndexByte`.

Tried and not kept, since they were not 1.5 times as fast from 64 bytes on or were slower below (`docs/SIMD.md`, "Tried and not kept", with the numbers): `Trim`, `TrimLeft`, `TrimRight`, `TrimSpace` and `IndexRune` of `utf8.RuneError`. All five are the ported code.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `bytes_test.go` | 46, 44 benchmarks, 1 fuzz test | 40, and the fuzz test as `TestFuzzReplace` | `TestLines` (an iterator); `TestTitle` (`Title` is left out); `TestRepeatCatchesOverflow`, `TestBufferGrowNegative`, `TestBufferTruncateNegative` and `TestBufferTruncateOutOfRange`, which recover a panic: they are programs, see below; the benchmarks (`varemara test` has none yet) |
| `buffer_test.go` | 28, 7 benchmarks | 26 | `TestReadFromNegativeReader` and `TestGrowOverflow`, which recover a panic: programs; the benchmarks |
| `reader_test.go` | 13 | 13 | |
| `compare_test.go` | 4, 10 benchmarks | 4 | the benchmarks |
| `boundary_test.go` | 4 | | all: they put the bytes at the end of a page of memory that `syscall.Mmap` gave, next to one that cannot be read, to catch a read past the end. The package `syscall` comes with M12; until then the address sanitizer catches such a read in every test (`-sanitize`), and step 25.2 asks the same of the versions with vectors, with buffers that end at the end of a block (`simdtest`) |
| `iter_test.go` | 6 benchmarks | | all |
| `example_test.go` | 69 examples | | all: `varemara test` has no example tests |
| `bytes_js_wasm_test.go` | 1 | | it is for `GOOS=js` |

Seven tests are of this port: `TestWriteToFailures`, `TestReaderWriteToFailures` and `TestReaderSeekWhence` assert the routes and the metadata of the tags that Go's tests do not reach; `TestBufferMemory`, `TestMemory` and `TestNoMemory` count allocations; and `TestFuzzReplace` runs the function of Go's `FuzzReplace` on its corpus, which is what `go test` does without `-fuzz`. In all, 83 of Go's 91 tests and 7 of this port: 90 tests; and `simd_test.vare`, written for this port, has 12 more, which compare each version with vectors with the ported code (102 tests). `varemara test` asks for all 19 tags and gets them.

Seven programs under `testdata/run`:

- `11.11-bytes` uses the package from a program; its 23 lines are the lines that the same calls print in Go 1.27.3.
- `11.11-buffer-grow`, `11.11-buffer-truncate`, `11.11-buffer-too-large`, `11.11-buffer-negative-read`, `11.11-repeat-negative` and `11.11-repeat-overflow` are the six tests of Go that recover a panic: each ends with Go's message and the exit code 2. (`TestBufferTruncateNegative` and `TestBufferTruncateOutOfRange` are one condition and one message, and one program. The last case of `TestRepeatCatchesOverflow`, a result of `maxInt` bytes, is no panic of the package: the allocator has no such block, and the runtime ends the program.)

What changed in the tests that were ported:

- They are in the package itself (`package bytes`); Go's are in `bytes_test` and import the package with a dot.
- Go's `[]byte(s)` is `asBytes(s)`, the bytes of the string without a copy, and `string(b)` is `view(b)`. A function that allocates is given `context.temp`, which a test does not free; `TestMemory` frees.
- `testing.AllocsPerRun` is `allocsOf`, which makes an allocator that counts the allocator of the context while a function runs, or an allocator that counts is given to the function.
- `testing.Short()` does not exist. The tests take Go's long sizes (steps 11.11 and 25.3); the four lengths of `TestCompareBytes` from 65535 to 99999 run in a build with vectors only (`simd.Enabled()`), since with `-no-simd` they cost minutes. `TestLargeStringWrites` and `TestLargeByteWrites` run their long form.
- The data that `init` makes in Go (`testString`, `testBytes`) is made by `testData()` in each test that needs it, in temporary memory; `longString` and the table of `TestRepeat` are made in the test.
- "Appending to the results should not change future results", which `TestSplit`, `TestSplitAfter`, `TestFields` and `TestFieldsFunc` ask in Go with `append(v, 'z')`, is not asked: a slice is a view and does not grow.
- `not(p)` of the tests of `TrimFunc` and `IndexFunc` returns a closure over `p` in Go. A closure lives in the function that makes it (SPEC §5.2), so the three negated predicates are functions (`notSpace`, `notDigit`, `notValidRune`).
- The tables of `ReadBytes` and `Peek` have a bool where Go's have `io.EOF` or nil: whether the buffer ended before a delimiter, and whether `Peek` returned fewer bytes. `TestReader` and `TestReaderAt` name the tag that they expect where Go compares messages; one row of `TestReaderAt` differs, the read over the end, which returns its bytes without an error.
- `TestReadFromPanicReader` keeps its first half; in place of the reader that panics it has one that fails, whose error `ReadFrom` passes on.
- `TestNewBufferShallow` counts that `NewBuffer` allocates nothing; Go's copies the struct out of the pointer that its `NewBuffer` returns.
- `TestWriteAppend` appends to a dynamic array that it makes in the slice of `AvailableBuffer`, after `Grow` (see "Changed").
- `TestGrow` counts that the `Write` after a `Grow` allocates nothing, with the allocator of the buffer; Go averages over a hundred runs of both.
- `TestReaderAtConcurrent` and `TestEmptyReaderConcurrent` start threads with `sync.WaitGroup.Go`; they also pass under the thread sanitizer with clang.
- `TestReaderCopyNothing` has two types with a field and a method where Go embeds the interface (test code inside the package, left as it was written in step 38.4), and compares the two counts and whether each call failed.
- `TestClone` compares where the bytes are with the first word of the slice (`dataOf`), Go's `unsafe.SliceData`.
- The random numbers of `TestMixedReadsAndWrites` are SplitMix64 in place of `math/rand`, and `sprint` and `cat` stand for `fmt.Sprintf` and `+` of strings.
