# `encoding/pem`, ported

Source: Go 1.27.3, `reference/go/src/encoding/pem` (`pem.go` and `pem_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

Ported from audited code; this port itself has not been audited.

Reads and writes blocks of PEM, the text form of keys and certificates. All of Go's package is here.

`go run ./cmd/portcheck encoding/pem` prints nothing for this package.

## Changed

```go
for rest := data; ; {
	var b *pem.Block
	b, rest = pem.Decode(rest)
	if b == nil {
		break
	}
	...
	b.Free()
}
```

| Go | Here | Why |
|---|---|---|
| `func Decode(data []byte) (p *Block, rest []byte)` | `func Decode(data []byte, a mem.Allocator = context.allocator) (p *Block, rest []byte)` | new memory |
| | `func (b *Block) Free()` | gives a block of `Decode` back, with everything in it |
| `func Encode(out io.Writer, b *Block) error` | `func Encode(out io.Writer, b *Block) cant HeaderKey` | |
| `func EncodeToMemory(b *Block) []byte` | `func EncodeToMemory(b *Block, a mem.Allocator = context.allocator) []byte` | new memory |

- **The caller of `Decode` frees the block**, with `Free`, once. The block has copies of its type, its headers and its contents, so it does not need `data`. `rest` is a view of `data`. A block that a program fills in for `Encode` is a struct like another and is not freed. (`Block` has two fields more that are not exported.)
- **`Headers` is nil when there are none**, and `Bytes` is nil when the block is empty. Go gives an empty map and an empty slice. Reading them is the same; a program that wants to add a header to a block that it read makes the map.
- **The headers are copied when the block turns out to be a good one.** Go fills the map while it looks, and throws it away for text that is no block.
- **White space inside the base64 text** is replaced by newlines in the copy that is decoded, and not taken out: the decoder goes over them.
- `lineBreaker.Write` is a loop where Go's calls itself for the rest.

## Left out

Nothing.

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| "pem: cannot encode a header key that contains a colon" | the tag `HeaderKey` of `Encode` | `key` |
| an error of the writer | passed on as it is | |

`Decode` does not fail: what is no block is gone over, as in Go. `EncodeToMemory` returns nil for a header with a colon, as in Go.

## Memory

- `Decode(data, a)` allocates the `Block`, its contents, the text of its type and headers, and for headers a map: three blocks, or five. `Block.Free` gives them back. Nothing stays for a nil block.
- `Encode` takes a small block for the encoder of base64, and a list of the keys when there are headers, both from `context.allocator`, and gives them back.
- `EncodeToMemory(b, a)` allocates the text, one block that the caller frees with `free(text, a)`. It is written into a buffer of `context.allocator` first.
- `Free` does not overwrite the bytes of a key.

## SIMD

Go has no assembly for this package. Decoding and encoding are the work of `encoding/base64`, and the search for the next line is `bytes.IndexByte` and `bytes.Index`. What is left:

- `removeSpacesAndTabs`: from 128 bytes on, a block of 16 without a space and a tab is copied as a whole, the others byte by byte as Go does (`simd.vare`).

What became of each is in `docs/SIMD.md`, "Every function of the PORT.md files".

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `pem_test.go` | 11, 2 benchmarks, 1 fuzz test | 11 | the benchmarks and the fuzz test |
| `example_test.go` | 2 examples | | `varemara test` has no example tests |

- `TestFuzz` makes its 300 blocks with `math/rand` where Go's asks `testing/quick`.
- `TestCVE202224675` has a million lines where Go's has ten.
- `TestBadEncode` asks for the tag by its route.

`TestWriterPassesOn`, `TestHeaders` and `TestMemory` are of this port, in `varemara_test.vare`. 15 tests in all, of which 1 is of the versions with vectors (`simd_test.vare`).

Beyond the tests, it was compared once with Go's over 30000 inputs, under the sanitizers: the PEM files and texts of Go's tests, and copies of them that were changed, cut and joined. Every block, what is left after it, and the text that `EncodeToMemory` makes of it are the same.
