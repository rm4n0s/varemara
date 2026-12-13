# `archive/tar`, ported

Source: Go 1.27.3, `reference/go/src/archive/tar` (`common.go`, `format.go`, `reader.go`, `strconv.go`, `writer.go`, and the tests `tar_test.go`, `reader_test.go`, `strconv_test.go` and `writer_test.go` with the files of `testdata`), BSD 3-Clause, see `third_party/go/LICENSE`.

The package reads and writes tar archives in the formats USTAR, PAX and GNU, reads the old formats V7 and STAR, and reads sparse files. All of Go's package is here but the questions to the system about the owner of a file. What a `Writer` writes is what Go 1.27.3 writes for the same calls, byte for byte.

`go run ./cmd/portcheck archive/tar` prints nothing for this package.

The files have Go's names (ending in `.vare`), Go's declarations in Go's order and Go's comments.

## Changed

| Go | Here | Why |
|---|---|---|
| `func NewReader(r io.Reader) *Reader` | `func NewReader(r io.Reader, a mem.Allocator = context.allocator) *Reader` | new memory |
| | `func (tr *Reader) Free()` | gives the memory back |
| `func NewWriter(w io.Writer) *Writer` | `func NewWriter(w io.Writer, a mem.Allocator = context.allocator) Writer` | a value, whose `Close` gives its memory back |
| `func FileInfoHeader(fi fs.FileInfo, link string) (*Header, error)` | `func FileInfoHeader(fi fs.FileInfo, link string, a mem.Allocator = context.allocator) *Header cant Socket, UnknownMode` | new memory |
| `type FileInfoNames interface { fs.FileInfo; Uname() (string, error); Gname() (string, error) }` | `type FileInfoNames interface { Uname() string cant; Gname() string cant }` | `fs.FileInfo` is a value here. `FileInfoHeader` asks the `Sys()` of the value for this interface, where Go asks the `FileInfo` |
| `func (f Format) String() string` | `func (f Format) String(a mem.Allocator = context.allocator) string` | new memory |

- **The `Header` of `Reader.Next` is memory of the `Reader`**, with its strings and maps, until the next call of `Next` or of `Free`. A program that keeps a name clones it. So reading an archive allocates nothing for each file.
- **`Reader` has `Free`, `Writer` has `Close`.** Go's `Reader` has no `Close`. `Writer.Close` gives the memory back also when it fails, and a second `Close` does nothing.
- **`Header.FileInfo` is a value** with what the fields are at that moment; Go's reads the `Header` at every call. Its `Sys` is the `*Header`, as in Go, and its `Name` is a view of the name.
- **`FileInfoHeader` knows no owner for a file of the system**: `Uid`, `Gid`, `AccessTime`, `ChangeTime`, `Devmajor` and `Devminor` stay zero, since `fs.FileInfo.Sys` of `os` is nil. `Uname` and `Gname` are never looked up. A `FileInfo` that came from a `Header` gives all of it, as in Go, but the maps are the ones of that `Header`, not clones.
- **A `Read` returns bytes or fails**, the rule of `io`.
- **The status of a reader is a small number** (`status`) beside the error that came from the input: each exported method fails with its own tags. `source` is the input with that error. `fileReader` is the interface of the two readers of a file, whose `Read` returns bytes and a status, as Go's returns bytes and an error.
- **`WriteHeader` that fails with `FieldTooLong` leaves the `Writer` as it was**, since nothing was written. In Go this error stays, and `Close` fails with it. Every error of the writer underneath stays, as in Go.
- **`Write` of too many bytes** writes the ones that have room, as in Go, and fails; the number is the metadata `written`.
- The records of a PAX header, the strings of a header and the map of a sparse file are in buffers of the `Reader` that are used again. The name of a directory in `FileInfo` is found in the name of the header, not made.
- The parts of Go's package that write sparse files have no caller in Go but its tests (`Reader.writeTo`, `Writer.readFrom`, `sparseFileWriter`, `alignSparseEntries`, `zeroWriter`, `ensureEOF`; https://golang.org/issue/22735). They are not here.

## Left out

| What | Why |
|---|---|
| `ErrHeader`, `ErrFieldTooLong`, `ErrWriteTooLong`, `ErrWriteAfterClose` | they are tags (next section) |
| `ErrInsecurePath` | `Next` returns it in Go only when the environment has `GODEBUG=tarinsecurepath=0`, together with the header. There is no `GODEBUG` here. `filepath.IsLocal(hdr.Name)` is the question that it answers |
| `stat_unix.go`, `stat_actime1.go`, `stat_actime2.go` | they ask the system for the names of users, and read `syscall.Stat_t` |

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `io.EOF` | the tag `EOF` of `Reader.Next`, at the end of the archive, and of `Reader.Read`, at the end of a file, which is `io.Reader.Read.EOF` | |
| `io.ErrUnexpectedEOF` | the tag `UnexpectedEOF` of `Reader.Next` and `Reader.Read` | |
| `ErrHeader` | the tag `Header` of the same two | |
| `ErrFieldTooLong` | the tag `FieldTooLong` of the same two, and of `Writer.WriteHeader` | |
| "sparse file references non-existent data", "sparse file contains unreferenced data", "sparse map too long" | the tag `Sparse` of the same two | `what`: Go's text |
| "archive/tar: cannot encode header: ..." | the tag `NotEncodable` of `Writer.WriteHeader` | `why`: the rest of Go's text |
| `ErrWriteTooLong` | the tag `WriteTooLong` of `Writer.Write` | `written` |
| `ErrWriteAfterClose` | the tag `WriteAfterClose` of `Writer.Write` and `Writer.Flush` | |
| "archive/tar: missed writing %d bytes" | the tag `MissedWriting` of `Writer.Flush` | `missed` |
| "tar: cannot add non-regular file" | the tag `NotRegular` of `Writer.AddFS` | `path` |
| "archive/tar: sockets not supported" | the tag `Socket` of `FileInfoHeader` | |
| "archive/tar: unknown file mode %v" | the tag `UnknownMode` of `FileInfoHeader` | `mode`: the bits |
| an error of the input, of the writer underneath, of the file system or of a `FileInfoNames` | passed on as it is | |

`Writer.WriteHeader` and `Writer.Close` flush first, and then have the tags of `Writer.Flush`. A failure of `Reader.Next` or `Reader.Read` stays: both fail in the same way from then on, but for the `EOF` of a file.

## Memory

- `NewReader(r, a)` allocates the `Reader`, 1.5 KB. An archive with records of the PAX format takes blocks of 4 KB or more for them. A header has at most 1 MB of records, but the map of them and what it left behind in its arena while it grew take much more: 74,000 short records take 12 MB, and as many as 1 MB holds, some 150,000, take 22 MB, in blocks of up to 10 MB. Long names of the GNU format and sparse files take buffers of the size of the longest. `Reader.Free` gives everything back.
- `Reader.Next` and `Reader.Read` allocate nothing else, except the error that they fail with: `EOF` is one.
- `NewWriter` allocates nothing. `Writer.WriteHeader` works in one block of `a`, of 4 KB or as large as the records of the header, which stays until `Writer.Close`.
- `Writer.AddFS` takes a buffer of 32 KB from the allocator of the `Writer`, and what it asks of the file system from `context.allocator`. Everything is given back before it returns.
- `FileInfoHeader(fi, link, a)` allocates the `Header` and its `Name` in one block, which the caller frees with `free(h, a)`, also after a program has put another name into the field.
- `Header.FileInfo` returns a value. `Format.String(a)` allocates a string, freed with `strings.Free(s, a)`.

## SIMD

The versions with vectors (step 25.10, SPEC §17.4) are in `simd.vare`; the ported code of each keeps its body under its name with the suffix `Generic`. They are written for Varemara. `simd_test.vare` compares the two and has the benchmarks; the numbers are in `docs/SIMD.md`. Go has no assembly for this package.

| Function | With vectors | How |
|---|---|---|
| `block.computeChecksum` | yes | the 512 bytes added 32 at a time, and the bytes above 127 counted beside them: the signed sum is the unsigned one less 256 for each |
| `isASCII` | from 64 bytes on | `bytealg.IndexNonASCII`, and `bytealg.IndexByte` for a zero byte |
| the test for bytes above 127 in `readHeader` | `bytealg.IndexNonASCII` over the block | step 25.3 |
| the count of new lines in `readGNUSparseMap1x0` | `bytealg.Count` | step 25.2 |
| `hasNUL` | `strings.Contains` | step 25.2 |

The comparison with a block of zeros is `bytes.Equal`, the zeros of a hole are `mem.Zero`, and the data of a file is copied by `io.Copy`.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `tar_test.go` | 8, and 1 benchmark | 8 | the benchmark (`varemara test` has none yet) |
| `reader_test.go` | 12 | 11 | `TestDisableInsecurePathCheck` sets `GODEBUG`; `TestInsecurePaths` has its name |
| `strconv_test.go` | 8, and 1 benchmark | 8 | the benchmark |
| `writer_test.go` | 15 | 15 | |
| `fuzz_test.go` | 1 fuzz test | | `varemara test` has no fuzzing |
| `example_test.go` | 1 example | | `varemara test` has no example tests |

The files of `testdata` that a test reads are copied as they are; `gnu-sparse-big.tar.base64` and `pax-sparse-big.tar.base64` are not, since only Go's tests for writing sparse files, which are comments there, read them.

What changed in the tests that were ported:

- `TestFileReader` reads where Go's calls `WriteTo`, and `TestFileWriter` writes where Go's calls `ReadFrom`. The cases of `TestFileWriter` with a sparse file are left out, and the part of `TestSparseEntries` about `alignSparseEntries`.
- `TestReader` compares each header when it comes. Go's gathers them first.
- `TestReadTruncation` copies to `io.Discard` where Go's calls `writeTo`.
- `TestReadOldGNUSparseMap` has 65536 entries where Go's has a million: 43690 are the limit.
- `TestInsecurePaths` asks `filepath.IsLocal` for the names.
- `TestWriterErrors` asks for the tag of each failure by its route.

Ten tests are of this port, in `varemara_test.vare`: `TestSameAsGo` (the length and the CRC-32 of eleven archives that Go 1.27.3 writes), `TestWhy` (Go's texts for twelve headers that cannot be written), `TestReaderTags`, `TestReaderPassesOn`, `TestWriterPassesOn` (a writer that fails at each write, in each format), `TestFileInfoTags`, `TestFileInfoName`, `TestFormatString`, `TestMemoryOfRecords` (what many short PAX records cost) and `TestMemory`. 55 tests in all, of which 3 are of the versions with vectors (`simd_test.vare`).

Beyond the tests of the package, it was compared once with Go's over 12046 archives, under the sanitizers: the files of `testdata`, and copies of them that were cut, joined and changed, most with a checksum that fits again. Every field of every header, the data of the files and the failures are the same, and so is what a `Writer` makes of each header.
