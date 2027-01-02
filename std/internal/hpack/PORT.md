# `internal/hpack`, ported

Source: Go 1.27.3, `reference/go/src/vendor/golang.org/x/net/http2/hpack` (`hpack.go`, `encode.go`, `huffman.go`, `tables.go`, `static_table.go`), BSD 3-Clause, see `third_party/go/LICENSE`. It is a package that Go's standard library has in its `vendor` directory (`golang.org/x/net/http2/hpack`); here only `net/http/internal/http2` imports it. `portcheck` does not know packages of the `vendor` directory, so it does not check this one.

HPACK, the compression of header fields of HTTP/2 (RFC 7541): the `Decoder` (the dynamic table, the representations of a field, the Huffman code), the `Encoder`, and `AppendHuffmanString`, `HuffmanDecode`, `HuffmanDecodeToString` and `HuffmanEncodeLength`. All of the package is here.

## Changed

| Go | Here | Why |
|---|---|---|
| `func NewDecoder(maxDynamicTableSize uint32, emitFunc func(f HeaderField)) *Decoder` | `func NewDecoder(maxDynamicTableSize uint32, emitFunc func(f HeaderField), a mem.Allocator = context.allocator) *Decoder` | the decoder owns its table; `emitFunc` must live as long as the decoder (a literal that is kept is cloned by the caller) |
| `func NewEncoder(w io.Writer) *Encoder` | `func NewEncoder(w io.Writer, a mem.Allocator = context.allocator) *Encoder` | the same |
| | `func (d *Decoder) Free()`, `func (e *Encoder) Free()` | not in Go, where the collector frees |
| `func (d *Decoder) DecodeFull(p []byte) ([]HeaderField, error)` | `func (d *Decoder) DecodeFull(p []byte, a mem.Allocator = context.allocator) []HeaderField cant` | the result is one block of `a`, the fields with their texts: `free(fields, a)`. It is nil for a block without a field |
| `func (d *Decoder) Write(p []byte) (n int, err error)` | `func (d *Decoder) Write(p []byte) (n int) cant` | |
| `func (e *Encoder) WriteField(f HeaderField) error` | `func (e *Encoder) WriteField(f HeaderField) cant ShortWrite` | the error of `w` is passed on |
| `func (hf HeaderField) String() string` | `func (hf HeaderField) String(a mem.Allocator = context.allocator) string` | new memory |
| `func AppendHuffmanString(dst []byte, s string) []byte` | `func AppendHuffmanString(dst [dynamic]byte, s string) [dynamic]byte` | a function that appends works on a dynamic array (`std/README.md`, rule 3); `appendIndexed`, `appendVarInt` and the others of `encode.go` too |
| `func HuffmanDecodeToString(v []byte) (string, error)` | `func HuffmanDecodeToString(v []byte, a mem.Allocator = context.allocator) string cant` | new memory: `strings.Free(s, a)` |
| `func HuffmanDecode(w io.Writer, v []byte) (int, error)` | `func HuffmanDecode(w io.Writer, v []byte) int cant` | |
| `huffmanDecode(buf *bytes.Buffer, maxLen int, v []byte) error` | `huffmanDecode(buf *[dynamic]byte, maxLen int, v []byte) cant InvalidHuffman, StringLength` | the same, the limit counts from the length that `buf` has when it is called |
| `readVarInt(n byte, p []byte) (i uint64, remain []byte, err error)` | `readVarInt(n byte, p []byte) (i uint64, remain []byte, ok bool) cant VarintOverflow` | Go's `errNeedMore` is `ok` false: an internal signal, which is no failure |
| `parseHeaderFieldRepr() error`, `parseFieldIndexed`, `parseFieldLiteral`, `parseDynamicTableSizeUpdate`, `readString` | the same with a result `more bool` (`readString`: `ok bool`) | Go's `errNeedMore` |
| | `Decoder.saveLimit(n int) cant StringLength` | the last check of `Write` against a buffer that grows, as a function of its own: no input reaches it, since `readString` refuses long strings first (the test calls it) |

**Who owns what.** In Go a `HeaderField` is two strings that nobody frees. Here:

- The strings of a field that the decoder gives to its emit function are **views**: of the input of `Write`, of the static table, of an entry of the dynamic table, or of a buffer in which a Huffman string was decoded. They are good until the function returns. A function that keeps a field copies it (the tests have `keep`).
- The dynamic table of a decoder or of an encoder owns its entries: each is one block of the allocator (`strings.Concat` of the name and the value), and the maps `byName` and `byNameValue` have keys that are views of those blocks. `addEntry` deletes a key before it sets it again (the key of the older entry that was there is another block), and `evictOldest` deletes a key before it frees the block that it points into. `Free` gives back every entry, the maps and the buffers.
- `Decoder.saveBuf` keeps the unfinished field between two calls of `Write`; Go's `bytes.Buffer` is a `[dynamic]byte`. The strings of one field that came Huffman-coded are decoded into `Decoder.scratch`, which is made big enough for both of them before the first (a code of 5 bits at the least gives a string of 8/5 times its length; the room is twice) so that the first is not moved by the second.
- The decoder emits a field before it adds it to the table; Go adds it first. The name of the field may be a view of an entry that the addition evicts. A field that is too long for `SetMaxStringLength` is therefore not added when `Write` fails with `StringLength`; the connection is closed on that error, so nothing can tell.

**The tables are data.** Go builds the tree of the Huffman code the first time it is used (`sync.Once`, 256 children in a node, about 15 nodes) and the static table with two maps when the program starts. Here the tree is `huffmanNodes` (`huffman_nodes.vare`, written from Go's `buildRootHuffmanNode` by a program that is not in the repository; `TestHuffmanNodes` walks Go's tree, built in the test as Go builds it, and the table together), and the static table is an array, `staticEnts`, with a sorted name index `staticByName` and a bounded search of adjacent values (`staticSearch`; `TestStaticTable` and the tests of the encoder check it). `static_table.vare` is made from Go's `static_table.go` as `huffman_nodes.vare` is. A program that does not use the package has nothing of it. The sync pool of `bytes.Buffer`s (`bufPool`) is not needed: the decoder has its buffer.

## Left out

| What | Why |
|---|---|
| `bufPool`, `incomparable`, `node`, `newInternalNode`, `getRootHuffmanNode`, `buildRootHuffmanNode` | the tree is constant data, see above |
| `DecodingError`, `InvalidIndexError`, `ErrStringLength`, `ErrInvalidHuffman` | tags, see the next section |

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `DecodingError{errors.New("invalid encoding")}` | none: every byte starts one of the five representations, so the end of `parseHeaderFieldRepr` cannot be reached (`TestNoInvalidEncoding` tries the 256 first bytes); it panics | |
| `InvalidIndexError(i)` in a `DecodingError` | the tag `InvalidIndex` of `Decoder.parseFieldIndexed` and `Decoder.parseFieldLiteral` | `index` |
| `DecodingError{errors.New("dynamic table size update MUST occur at the beginning of a header block")}` | the tag `TableSizeUpdateMisplaced` of `Decoder.parseDynamicTableSizeUpdate` | |
| `DecodingError{errors.New("dynamic table size update too large")}` | the tag `TableSizeUpdateTooLarge` of the same | `size` |
| `DecodingError{errors.New("truncated headers")}` | the tag `Truncated` of `Decoder.Close` | |
| `errVarintOverflow` | the tag `VarintOverflow` of `readVarInt` | |
| `ErrStringLength` | the tag `StringLength` of `Decoder.readString`, `Decoder.callEmit`, `huffmanDecode` and `Decoder.saveLimit`; `IsStringLength` | |
| `ErrInvalidHuffman` | the tag `InvalidHuffman` of `huffmanDecode`; `IsInvalidHuffman` | |
| `io.ErrShortWrite` of `WriteField` | the tag `ShortWrite` of `Encoder.WriteField` | `written`, `length` |
| `err.(DecodingError)` | `IsDecodingError(err)`: true for the five tags above that are decoding errors, false for `StringLength` and `InvalidHuffman` | |
| `errNeedMore` | no error: the result `more` or `ok` | |

An error of the writer of `WriteField` is passed on.

## Memory

- `NewDecoder` and `NewEncoder` allocate the value, its table, its maps and its buffers in blocks of `a`; `Free` gives all of it back (`TestDecoderEncoderFree`: 0 blocks and 0 double frees).
- `Decoder.Write` allocates for the dynamic table (a block for each entry that is added, given back when it is evicted), for `saveBuf` when a field is split between two calls, and for `scratch` (twice the length of a Huffman string, kept and reused). It allocates nothing for a field that is indexed in the static or the dynamic table, or that is a plain string and is not added: `TestRepeatedIndexIsFree` has 100,000 references to a table entry of 30 KB and counts the blocks and the bytes before and after.
- The table has at most its maximum size, and the memory that the decoder holds stays near it (`TestTableLimit`: 20,000 fields of 140 bytes under a table of 4096 bytes). A string that says that it is a terabyte long keeps nothing of what was not sent (`TestStringBomb`); under `SetMaxStringLength` it is refused at once.
- `Encoder.WriteField` allocates for the entry that it adds to the table, and for its buffer when it grows.
- `DecodeFull(p, a)` allocates one block with the fields and the texts, `free(fields, a)`. `HeaderField.String(a)` allocates a string, `strings.Free(s, a)`. `HuffmanDecodeToString(v, a)` the same. `HuffmanDecode` allocates its buffer from `context.temp`; both give it back (`TestHuffmanGivesItsBufferBack`).
- `AppendHuffmanString`, `HuffmanEncodeLength`, `HeaderField.Size` and `IsPseudo`, `readVarInt`, `appendVarInt` allocate nothing, but for the growth of the array that they append to.

## SIMD

Go has no assembly for this package.

| Function | With vectors |
|---|---|
| `HuffmanEncodeLength` | **tried and deleted.** The sum of the lengths of the codes of 16 bytes at a time, with `Lookup` of six tables of 16 lengths (one for each high nibble of a printable byte) and a selection by the nibble: 0.86 times as fast as the loop at 8 bytes, 0.29 to 0.36 natively and 0.075 to 0.09 through gcc for 32 bytes and more (`Lookup` is no instruction of the processor here: `docs/SIMD.md`, "`internal/hpack` (step 41.8)"). Go's loop is a table load and an add for each byte, and gcc makes it 2.5 GB/s |
| `AppendHuffmanString` | none: the codes have 5 to 30 bits, and each has to be put behind the one before; the loop is one shift and one or for each byte, with a write of 4 bytes for each 32 bits |
| `huffmanDecode` | none: the length of the code that starts a byte is known only when the one before is decoded; the loop reads a table of 256 entries for each byte (the tree is flat, 15 nodes of 256) |
| `readVarInt`, `readString`, `appendVarInt`, `appendHpackString`, `searchTable`, `staticSearch` | none: a few bytes, or a comparison of strings, or a binary search over 61 entries |
| the copy of a string that is not Huffman-coded, and of the texts of an entry | `copy` and `append`, which the runtime does with its own copy |

## Tests

Go's tests are those of the module `golang.org/x/net` v0.50.0, the version whose `hpack` is the one of Go 1.27.3 (`diff` of the five files); Go's tree has no tests of the package.

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `hpack_test.go` | 22, 2 benchmarks | 21, 2 benchmarks | `TestSlowIncrementalDecode` (Go skips it itself: "too slow in -race mode"); `TestHuffmanDecodeFuzz` and `TestHuffmanRoundtripStress` use the time as the seed, as Go's |
| `encode_test.go` | 11, 1 benchmark | 11, 1 benchmark | |
| `tables_test.go` | 3 (v0.50.0) | 3 | in `TestHeaderFieldTable` the half that swaps the global `staticTable` for the table to see static indexes (`searchStatic`); the static search has its own test, `TestStaticTable`, which checks all 61 entries and their indexes against RFC 7541 Appendix A |

The tests of this port: 17, in `varemara_test.vare` (52 tests in all): `TestHuffmanNodes` (the constant tree against Go's), `TestHuffmanAllBytes`, `TestTags` (each tag with its route), `TestNoInvalidEncoding`, `TestStringLengthRoutes`, `TestSizeUpdateMisplaced`, `TestCloseTruncated`, `TestShortWrite`, the ownership of `Free` and of `DecodeFull`, the copy of the input into the table, `TestOneByteAtATime`, `TestEveryPrefix`, and the hostile input: `TestTableLimit`, `TestRepeatedIndexIsFree`, `TestStringBomb`, `TestHuffmanExpansion`.

Static lookup searches the name index once. Fields of the same name are
contiguous in the RFC table. The name index identifies the last such
field. Dynamic lookup checks the four newest entries first and keeps
the maps for older matches. Sensitive fields use only a name match.
TestStaticSensitiveNames covers every static name and value.
