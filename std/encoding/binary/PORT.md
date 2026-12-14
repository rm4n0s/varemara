# `encoding/binary`, ported

Source: Go 1.27.3, `reference/go/src/encoding/binary/` (`binary.go`, `varint.go`, `native_endian_little.go`), with its tests `binary_test.go` and `varint_test.go`, BSD 3-Clause, see `third_party/go/LICENSE`.

All of the package: the byte orders, the varints, and `Read`, `Write`, `Encode`, `Decode`, `Append` and `Size` for values of any type of a fixed size.

`go run ./cmd/portcheck encoding/binary` prints nothing for this package.

## Changed

| Go | Here | Why |
|---|---|---|
| `AppendUint16(b []byte, v uint16) []byte` and the five others of the byte orders, `AppendByteOrder`, `AppendUvarint`, `AppendVarint` | `b [dynamic]byte`, and a `[dynamic]byte` as the result | `append` works on a dynamic array |
| `func Append(buf []byte, order ByteOrder, data any) ([]byte, error)` | `func Append(buf [dynamic]byte, order ByteOrder, data any) [dynamic]byte cant InvalidType` | the same |
| `func Read(r io.Reader, order ByteOrder, data any) error` | `... cant InvalidType` | and what `io.ReadFull` fails with |
| `func Write(w io.Writer, order ByteOrder, data any) error` | `... cant InvalidType` | and what `w` fails with |
| `func Decode(...) (int, error)`, `func Encode(...) (int, error)` | `int cant BufferTooSmall, InvalidType` | |
| `func ReadUvarint(r io.ByteReader) (uint64, error)` | `uint64 cant UnexpectedEOF, Overflow` | what Go returns beside its error is the metadata `x` |
| `func ReadVarint(r io.ByteReader) (int64, error)` | `int64 cant` | it passes on what `ReadUvarint` fails with; `x` is the number before the bit of the sign is taken off |

- **Values are walked by their shapes** (SPEC §21), where Go uses reflection and, for the numbers and slices of numbers, a switch over their types. Here the numbers of one size are read and written by one loop, whatever their type, so a named type is as fast as the one that it is made of.
- **A dynamic array is encoded as a slice**: its elements, without their number. Go has no such type.
- **Complex numbers** (since the review of M39) are two floats of half their size, the real part first, in the byte order that is asked for: 8 bytes for a `complex64` and 16 for a `complex128`, as in Go. They are read and written by the loops of the floats (so with vectors from 64 bytes on), where Go has a case of its `switch` for each.
- **A nil pointer** in `data` is an `InvalidType`. Go panics for a pointer to a number, and fails for any other.
- **`Read` into a struct with a field that is not exported** is a panic, as in Go, with the name of the field. An embedded struct whose type is not exported is no such field: `Read` goes into its fields as Go's does, and a field of it that is not exported is a panic again (step 38.4, question 304). An embedded type that is not exported and no struct is a panic, as in Go.
- **There is no cache of the sizes of structs** (Go's `structSize`): a size is the sum over constant data, and nothing is kept.
- **`NativeEndian`** is little-endian on every processor that the compiler knows. `native_endian_big.go` is not here.

## Left out

Nothing.

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `binary.Read: invalid type T`, `binary.Decode: invalid type T` | `Read.InvalidType`, `Decode.InvalidType` | `typeName` |
| `binary.Write: some values are not fixed-sized in type T`, and of `Encode` and `Append` | `Write.InvalidType`, `Encode.InvalidType`, `Append.InvalidType` | `typeName` |
| `buffer too small` | `Decode.BufferTooSmall`, `Encode.BufferTooSmall` | `size`: what `data` needs, `len` |
| `io.EOF` of `Read` | the tag of the reader's `Read`, `io.Reader.Read.EOF` | |
| `io.ErrUnexpectedEOF` of `Read` | `io.ReadFull.UnexpectedEOF` | `n` |
| `io.ErrUnexpectedEOF` of `ReadUvarint` | `ReadUvarint.UnexpectedEOF` | `x` |
| `binary: varint overflows a 64-bit integer` | `ReadUvarint.Overflow` | `x` |

## Memory

- `Append`, `AppendUvarint`, `AppendVarint` and the `Append...` methods of the byte orders grow the array through the allocator that it holds; with enough room they take no memory. They take no allocator: `Append`, `AppendUvarint`, `AppendVarint` each does not allocate but through `buf`.
- `Read` and `Write` work in 512 bytes on the stack. A longer value is one block of `context.allocator`, which they free. `Write` gives a slice of bytes to the writer as it is.
- `Encode`, `Decode`, `Size`, the varints and the byte orders use no memory.
- The methods `String` and `GoString` of the byte orders return constants.

## SIMD

Since step 25.10, `decoder.values` and `encoder.values` move a slice of numbers of one of the orders of the package as one block from 64 bytes on (`simd.vare`): a copy in the order of the processor, and a shuffle of 16 bytes at once in the other one, with SSSE3 or NEON. The loop over another `ByteOrder` is Go's. `simd_test.vare` compares the two; the numbers, and why bools have no version, are in `docs/SIMD.md`. What the loops are:

| Function | What vectors do |
|---|---|
| `decoder.values`, `encoder.values` | The loops over slices and arrays of numbers. In the byte order of the processor a block is a copy (`copy` is one already for elements of one byte). In the other order a shuffle turns the bytes of 8 numbers of 16 bits, 4 of 32 or 2 of 64 in 16 bytes at once (`PSHUFB`, `REV16`, `REV32`, `REV64`). The call of a method of the `ByteOrder` for every number goes away: the two orders of the package are recognised once for the whole slice |
| `decoder.values` for bools | compare 16 bytes with zero and keep one bit of each |
| `Uvarint`, `ReadUvarint` | one number is at most 10 bytes: the bit 7 of 8 bytes at once gives its length. Numbers in a row are the case for vectors (the "masked VByte" decoders), and Go's package has no function for them |

Go has no assembly for this package; its compiler turns the byte orders into single loads and stores, which gcc and clang do too.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `binary_test.go` | 25 | 22 | `TestSizeStructCache`: there is no cache. `TestUnexportedRead` and `TestEarlyBoundsChecks`, which recover from a panic, are the programs `testdata/run/11.25-panic-unexported`, `11.25-panic-get` and `11.25-panic-put` |
| `varint_test.go` | 7 | 7 | |
| `example_test.go` | 10 examples | | they are in the program `testdata/run/11.25-binary` |

The struct of Go's tests has its two fields of complex numbers, and their bytes; the cases of the complex types in `TestSizeInvalid` and `TestSizeAllocs` are there. The tables that Go's tests walk by reflection (`TestSliceRoundTrip`) are calls of a generic function.

Added, in `varemara_test.vare` (11 tests): the tags and their metadata, a writer that fails, values inside values, dynamic arrays, the memory of long values, values without bytes, floats, the names of the orders, the failures of `ReadVarint`, embedded structs that are not exported, and complex numbers (their bytes are those that Go 1.27.3 writes; the bits of the zeros, infinities and NaNs stay). 42 tests in all, of which 2 are of the versions with vectors (`simd_test.vare`, which moves slices of complex numbers too).

`testdata/run/11.25-binary` prints what the same program prints in Go.
