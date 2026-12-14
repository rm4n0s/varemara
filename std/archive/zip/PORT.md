# `archive/zip`, ported

Source: Go 1.27.3, `reference/go/src/archive/zip` (`reader.go`, `register.go`, `struct.go`, `writer.go`, and the tests `reader_test.go`, `writer_test.go`, `zip_test.go`, `zip64_test.go` and `zip64_sparse_test.go` with the files of `testdata`), BSD 3-Clause, see `third_party/go/LICENSE`.

The package reads and writes ZIP archives, with ZIP64, and gives an archive as an `fs.FS`. All of Go's package is here. What a `Writer` writes is what Go 1.27.3 writes for the same calls, byte for byte.

`go run ./cmd/portcheck archive/zip` prints nothing for this package.

The files have Go's names (ending in `.vare`), Go's declarations in Go's order and Go's comments.

## Changed

| Go | Here | Why |
|---|---|---|
| `func NewReader(r io.ReaderAt, size int64) (*Reader, error)` | `func NewReader(r io.ReaderAt, size int64, a mem.Allocator = context.allocator) *Reader cant Format, EOF, UnexpectedEOF, NegativeSize` | new memory |
| | `func (r *Reader) Free()` | gives the memory back |
| `func OpenReader(name string) (*ReadCloser, error)` | `func OpenReader(name string, a mem.Allocator = context.allocator) *ReadCloser cant` | new memory, which `ReadCloser.Close` gives back |
| `type ReadCloser struct { f *os.File; Reader }` | `type ReadCloser struct { *Reader; ... }`, and the method `Free` | the `Reader` is embedded as in Go (step 38.4), as a pointer, since a `Reader` is memory of an allocator. `Open` of the `Reader` makes a `ReadCloser` an `fs.FS`, as in Go. `Free` is not in Go: without it the `Free` of the `Reader` would be the `ReadCloser`'s and give half of its memory back; it is `Close` and ignores what `Close` reports |
| `type File struct { FileHeader; ... }` | the same (step 38.4) | `f.Name`, `f.Mode()` and `f.FileInfo()` are the `FileHeader`'s, as in Go; a program of an earlier version that wrote `f.FileHeader.Name` builds as it was |
| `func (f *File) Open() (io.ReadCloser, error)` | `func (f *File) Open(a mem.Allocator = context.allocator) *FileReader cant Algorithm` | new memory, which `FileReader.Close` gives back |
| `func (f *File) OpenRaw() (io.Reader, error)` | `func (f *File) OpenRaw(a mem.Allocator = context.allocator) *io.SectionReader cant` | new memory, one block for `free(r, a)` |
| `func (r *Reader) Open(name string) (fs.File, error)` | `func (r *Reader) Open(name string, a mem.Allocator = context.allocator) fs.File cant NotExist, Invalid` | the method of `fs.FS` |
| `checksumReader`, `dirReader` | `type FileReader` | the one type that `File.Open` returns, exported for its tags. It is an `io.ReadCloser` and an `fs.File` |
| `func NewWriter(w io.Writer) *Writer` | `func NewWriter(w io.Writer, a mem.Allocator = context.allocator) Writer` | a value, whose `Close` gives its memory back |
| `func (w *Writer) Create(name string) (io.Writer, error)`, and `CreateHeader`, `CreateRaw` | they return `*FileWriter` | the one type of a file that is written, exported for its tags. It is memory of the `Writer` until its `Close` |
| `func FileInfoHeader(fi fs.FileInfo) (*FileHeader, error)` | `func FileInfoHeader(fi fs.FileInfo) FileHeader` | a value, and it never fails |
| `type Compressor func(w io.Writer) (io.WriteCloser, error)` | `type Compressor func(w io.Writer, a mem.Allocator) io.WriteCloser cant` | new memory, which the `Close` of the result gives back |
| `type Decompressor func(r io.Reader) io.ReadCloser` | `type Decompressor func(r io.Reader, a mem.Allocator) io.ReadCloser` | the same |

- **The names, the comments and the extra data of an archive are memory of the `Reader`**, until its `Free`. Each file has one block for them, in an arena.
- **A `Writer` copies every `FileHeader`.** In Go the header belongs to the `Writer` from then on: it is changed, it has the sizes after the file, and the same pointer twice is an error ("invalid duplicate FileHeader"). Here the header of the caller stays as it is and can be used for the next file, as a variable of a loop is. The error has no use. The sizes of a written file are in the archive only.
- **`RegisterCompressor` and `RegisterDecompressor` clone their function into memory of the heap that is never freed**, since it is used until the program ends. The maps are there too, behind a `sync.RWMutex`, so several threads can call them. The methods of `Reader` and `Writer` with the same names clone into the memory of those.
- **`Store` and `Deflate` are built in** and are not in the maps. Registering one of them for the program panics, as in Go; for one `Reader` or `Writer` it works, as in Go. Go keeps its flate writers and readers in two pools; here each file has its own in the memory of the caller, and gives it back.
- **`FileHeader.FileInfo` is a value** with what the fields are at that moment; Go's reads the header at every call. Its `Sys` is the `*FileHeader`, as in Go, and its `Name` is a view of the name. The entries of a directory and what `Stat` says of one are values too.
- **A `Read` returns bytes or fails**, the rule of `io`. When the data of a file is shorter than its header says, Go drops the bytes of the last read and returns `io.ErrUnexpectedEOF`; here they are returned, and the next `Read` fails.
- **The status of a reader is a small number** (`status`) beside the error that came from the input: each exported method fails with its own tags. `section` is an `io.SectionReader` that is a value.
- **The lengths of the name and of the extra data are asked before the file is in the directory.** In Go `CreateHeader` fails too, but `Close` then writes the entry, with a length that is cut to 16 bits, and the archive is broken.
- **`Writer.Close` gives the memory back also when it fails**, and a second `Close` does nothing; Go returns "zip: writer closed twice". After `Close` the other methods fail with `Closed`; Go writes on into its buffer.
- **`AddFS` stops at the first file that it cannot add**, as in Go, and copies through one buffer.
- **A comment of a file with more than 65535 bytes is refused.** `CreateHeader` and `CreateRaw` fail with `CommentTooLong` before anything of the file is written. Go asks for no length, writes it cut to 16 bits, and its archive is broken. (`SetComment`, the one for the archive, asks in Go too.)

## Left out

| What | Why |
|---|---|
| `ErrFormat`, `ErrAlgorithm`, `ErrChecksum` | they are tags (next section) |
| `ErrInsecurePath` | `NewReader` and `OpenReader` return it in Go only when the environment has `GODEBUG=zipinsecurepath=0`, together with the `Reader`. There is no `GODEBUG` here. `filepath.IsLocal(f.FileHeader.Name)`, and a look for a backslash, is the question that it answers |

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `ErrFormat` | the tag `Format` of `NewReader`, `File.DataOffset` and `FileReader.Read` | |
| `ErrAlgorithm` | the tag `Algorithm` of `File.Open` and `Writer.CreateHeader` | `method` |
| `ErrChecksum` | the tag `Checksum` of `FileReader.Read` | |
| `io.EOF` | the tag `EOF` of `FileReader.Read`, which is `io.Reader.Read.EOF`, and of the `ReadDir` of a directory | |
| `io.ErrUnexpectedEOF` | the tag `UnexpectedEOF` of `NewReader`, `File.DataOffset` and `FileReader.Read` | |
| `io.EOF` of `NewReader` and `OpenReader`, when the input ends in a record of ZIP64 or before a header of the directory | the tag `EOF` of `NewReader` | |
| `io.EOF` of `File.DataOffset`, when the header begins at the end of the archive | the tag `UnexpectedEOF` too: an `EOF` would look like the end of a file | |
| "zip: size cannot be negative" | the tag `NegativeSize` of `NewReader` | `size` |
| `fs.ErrNotExist`, `fs.ErrInvalid` of `Reader.Open` | its tags `NotExist` and `Invalid` | `op`, `path` |
| "duplicate entries in zip file" | the tag `Duplicate` of the `Stat` and the `ReadDir` of a directory | `op`, `path`, and `name` for `ReadDir` |
| "invalid file name" | the tag `InvalidName` of the `ReadDir` of a directory | `op`, `path`, `name` |
| "is a directory" | the tag `IsDirectory` of the `Read` of a directory | `op`, `path` |
| "zip: FileHeader.Name too long" | the tag `NameTooLong` of `Writer.CreateHeader` and `Writer.CreateRaw` | |
| "zip: FileHeader.Extra too long" | the tag `ExtraTooLong` of the same two | |
| "zip: Writer.Comment too long" | the tag `CommentTooLong` of `Writer.SetComment` | |
| | the tag `CommentTooLong` of `Writer.CreateHeader` and `Writer.CreateRaw`, "zip: FileHeader.Comment too long"; Go has no such error | |
| "zip: write to directory" | the tag `Directory` of `FileWriter.Write` | |
| "zip: write to closed file" | the tag `Closed` of `FileWriter.Write` | |
| | the tag `Closed` of `Writer.CreateHeader`, `CreateRaw`, `SetComment` and `Flush`, after `Close` | |
| "zip: cannot add non-regular file" | the tag `NotRegular` of `Writer.AddFS` | `path` |
| "zip: SetOffset called after data was written", "compressor already registered", "decompressor already registered" | a panic, as in Go | |
| an error of the input, of the writer underneath, of a compressor or a decompressor, or of the file system | passed on as it is | |

`Writer.Create`, `CreateHeader` and `CreateRaw` finish the file before, and then have the error of that. A failure of `FileReader.Read` stays: every later `Read` fails in the same way.

## Memory

- `NewReader(r, size, a)` allocates the `Reader`: 4.3 KB with room for some files, and 0.2 KB for each file more. A block of 65 KB is taken for the search of the end and given back. The first `Reader.Open` makes the list of the directories: 0.1 KB for each file. `Reader.Free` gives everything back.
- `File.Open(a)` allocates the `FileReader`, 0.2 KB, and for `Deflate` the 44 KB of a `flate.Decompressor`. `FileReader.Close` gives both back; it is called once.
- A `Reader` can be used by several threads at once, each of which opens its own files, with an allocator for each or one that is safe for that.
- `NewWriter(w, a)` takes a buffer of 4 KB. The first file takes a block of 4 KB for the headers, and each file 0.4 KB until `Writer.Close`. The method `Deflate` has a compressor of 0.7 MB from the first byte of a file to the begin of the next one or to `Close`.
- `Writer.Copy` and `Writer.AddFS` take a buffer of 32 KB from the allocator of the `Writer`, and `AddFS` takes what it asks of the file system from `context.allocator`. Everything is given back before they return.
- The functions of `RegisterCompressor` and `RegisterDecompressor` stay for the life of the program: one clone for each call.
- `FileInfoHeader`, `FileHeader.FileInfo` and the other methods of `FileHeader` allocate nothing.

## SIMD

The versions with vectors (step 25.10, SPEC §17.4) are in `simd.vare`; the ported code of each keeps its body under its name with the suffix `Generic`. They are written for Varemara. `simd_test.vare` compares the two and has the benchmarks; the numbers are in `docs/SIMD.md`. Go has no assembly for this package. The checksum is the one of `hash/crc32` and the compression that of `compress/flate`.

| Function | With vectors | How |
|---|---|---|
| `findSignatureInBlock` | from 128 bytes on | `bytes.LastIndex` of the four bytes, then Go's check of the comment |
| `detectUTF8` | from 64 bytes on | the plain text at the start, 16 bytes at once; Go's loop goes on from there |

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `reader_test.go` | 22, and 3 benchmarks | 21 | `TestDisableInsecurePathCheck` sets `GODEBUG`; `TestInsecurePaths` has its name. The benchmarks (`varemara test` has none yet) |
| `writer_test.go` | 12, and 1 benchmark | 12 | the benchmark |
| `zip_test.go` | 18, and 2 benchmarks | 18 | the benchmarks |
| `zip64_test.go` | 2 | 2 | |
| `fuzz_test.go` | 1 fuzz test | | `varemara test` has no fuzzing |
| `example_test.go` | 3 examples | | `varemara test` has no example tests |

All files of `testdata` are copied as they are (no one has more than 22 KB). `gophercolor16x16.png`, which the archives `test*.zip` hold too, shows the Go gopher by Renee French, licensed under the Creative Commons Attribution 4.0 licence.

What is smaller in the tests that were ported:

- **The tests with files of 4 GB and more** (`TestZip64`, `TestZip64EdgeCase`, `TestZip64DirectoryOffset`, and the 24 archives of `TestZip64WriterCDGoldens`) write and read the first and the last megabyte of a file, and move the counters of the `Writer`, of the `FileReader` and of the output on between them (`writeMany`). The numbers in the headers and in the directory are those of the large file. Go pushes every byte through, which is about 100 GB.
- **`TestZip64LargeDirectory`** writes its directories of 4 GB, but makes them by hand, with headers that share one name, where `CreateHeader` would copy 64 KB for each. It does not read them back: that takes 4 GB of memory. What Go's test reads them for, a directory of which only the size has the mark of ZIP64, is in `TestDirectorySizePlaceholder`.

What changed besides:

- `TestReader` reads the files at the same time on threads, as Go's does. A thread returns what is wrong as a string, since the methods of `t` are for the thread of the test.
- The tests that Go marks with `t.Parallel` run one after the other.
- `TestCVE202127919`, `TestOpenReaderInsecurePath`, `TestCVE202141772` and `TestInsecurePaths` have no `GODEBUG`: the archive is read, and `filepath.IsLocal` is asked for the names.
- `TestHeaderTooLongErr` also reads the archive, which has no file.
- The checksum is left out in the tests with large files by a function in a field of `FileWriter` and `FileReader`, where Go's put a `fakeHash32` into the interface `hash.Hash32`.

Fifteen tests are of this port, in `varemara_test.vare`: `TestSameAsGo` (the length and the CRC-32 of nine archives that Go 1.27.3 writes), `TestReaderTags`, `TestSection`, `TestDirectories`, `TestWriterTags`, `TestLongFileComment`, `TestDirectorySizePlaceholder`, `TestReaderPassesOn` (an input that fails at each read, and an archive that is cut at each byte), `TestWriterPassesOn` (a writer that fails at each write), `TestRegister`, `TestCompressorFails`, `TestFileReaderStat`, `TestNewReaderEOF` (where Go's `NewReader` returns `io.EOF`), `TestMemory` and `TestEmbeddedFields` (step 38.4: the fields and the methods of the embedded `Reader` and `FileHeader`, the `Free` of a `ReadCloser`). 70 tests in all, of which 2 are of the versions with vectors (`simd_test.vare`).

Beyond the tests of the package, it was compared with Go's over 48000 archives, under the sanitizers: the files of `testdata`, archives of Python's `zipfile`, and copies of them that were cut, joined and changed. Every field of every header, the offsets, the data of the files, the failures, the walk over the `fs.FS`, and the two archives that a `Writer` makes of each one (with `CreateHeader` and with `Copy`) are the same, but for the differences that stand above.
