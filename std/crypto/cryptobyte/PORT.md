# `crypto/cryptobyte`, ported

Source: `golang.org/x/crypto/cryptobyte`, as Go 1.27.3 has it in `reference/go/src/vendor/golang.org/x/crypto/cryptobyte` (`asn1.go`, `builder.go`, `string.go`), and the tests `cryptobyte_test.go`, `asn1_test.go` and `example_test.go` of golang.org/x/crypto v0.59.0, whose package is the same, byte for byte (Go does not vendor tests). BSD 3-Clause, the licence of Go, see `third_party/go/LICENSE`.

Ported from audited code; this port itself has not been audited.

`String` reads, and `Builder` writes, values of a fixed length, values with a length before them, and ASN.1 DER. In Go it is the package that `crypto/x509`, `crypto/ecdsa` and `crypto/tls` read and write with. It has no import path of the standard library there; here it is `crypto/cryptobyte`.

`go run ./cmd/portcheck crypto/cryptobyte` prints nothing for this package.

## Changed

```go
var b cryptobyte.Builder
defer b.Free()
b.AddASN1(asn1.SEQUENCE, func(b *cryptobyte.Builder) {
	b.AddASN1BigInt(&r)
	b.AddASN1BigInt(&s)
})
sig := bytes.Clone(try b.Bytes(), a)
```

| Go | Here | Why |
|---|---|---|
| `func NewBuilder(buffer []byte) *Builder` | `func NewBuilder(buffer [dynamic]byte) Builder` | a value, as a `bytes.Buffer`; the array brings its allocator: `NewBuilder(make([dynamic]byte, a))`. The zero value takes memory of `context.allocator` |
| `func NewFixedBuilder(buffer []byte) *Builder` | `func NewFixedBuilder(buffer []byte) Builder` | a value. Go writes between the length and the capacity of `buffer`; a slice has no capacity here, so it writes from the first byte up to the length |
| | `func (b *Builder) Free()` | gives the memory back |
| `func (b *Builder) Bytes() ([]byte, error)` | `func (b *Builder) Bytes() []byte cant PrefixTooShort, BufferFull, HighTag, InvalidOID, InvalidTime` | the errors are tags |
| `type MarshalingValue interface { Marshal(b *Builder) error }` | `Marshal(b *Builder) cant` | |
| `func (s *String) ReadASN1ObjectIdentifier(out *encoding_asn1.ObjectIdentifier) bool` | the same with `a mem.Allocator = context.allocator` | new memory: the one thing that reading allocates, besides the words of a `big.Int` |

- **A `String` is a value over bytes that it does not own.** Everything that it gives out, a `String`, a `[]byte` or the `Bytes` of a `BitString`, is a view of the same bytes. So a parser allocates nothing, and a certificate that keeps a copy of its bytes keeps all its parts with it.
- **`Builder.Bytes` and `Builder.BytesOrPanic` return a view**, as in Go, until the next write and until `Free`.
- **A continuation that cannot go on calls `SetError` of its child and returns.** In Go it can panic with a `BuildError` too, which the package recovers. There is no `recover` here, so the type is gone, and the field that tells the outermost continuation. `SetError` keeps a clone of the error, as everything does that stores one.
- **The child of a continuation is a variable of the function that calls it**, and has the buffer until the continuation returns: nothing is allocated for it. The memory goes back to the parent also when the child failed.
- **`AddASN1BigInt` writes the bytes of the number where they belong**, where Go makes a slice first. A negative number is inverted there.
- **`ReadASN1Integer` and `ReadOptionalASN1Integer`** have one case for each type where Go asks `reflect`. The types are the same; the default has the type that `out` points to, and it panics otherwise, as in Go.
- A child that is longer than 4 GB is a `PrefixTooShort` too. In Go it has a text of its own, "pending ASN.1 child too long". "cryptobyte: length overflow" cannot happen: no slice is that long.

## Left out

| What | Why |
|---|---|
| `Builder.MarshalASN1` | it calls `asn1.Marshal`, which walks over structs by reflection |
| `BuildError` | see above |

## Errors and their tags

All are tags of `Builder.Bytes`. The `Read...` methods of `String` return a bool, as in Go.

| Go | Here | Metadata |
|---|---|---|
| "cryptobyte: pending child length %d exceeds %d-byte length prefix", "pending ASN.1 child too long" | `PrefixTooShort` | `length`, `lenLen` |
| "cryptobyte: Builder is exceeding its fixed-size buffer" | `BufferFull` | `size` |
| "cryptobyte: high-tag number identifier octets not supported: 0x%x" | `HighTag` | `tag` |
| "cryptobyte: invalid OID: %v" | `InvalidOID` | |
| "cryptobyte: cannot represent %v as a GeneralizedTime", "... as a UTCTime" | `InvalidTime` | `year` |
| an error that `SetError` or `AddValue` was given | passed on as a copy | |

The first error stays: what is written after it is ignored, and continuations are not called. The panics are Go's: a write to a parent while its child is pending, `Unwrite` of more than there is, a continuation that puts another buffer into its child, and `BytesOrPanic`, which panics with the text of the error.

## Memory

- A `Builder` has one block, its buffer, which grows through its allocator. `Builder.Free` gives it back. A fixed one has none.
- `Builder.Bytes` and `Builder.BytesOrPanic` do not allocate: `Builder.Bytes` does not allocate, and `Builder.BytesOrPanic` does not allocate. An error of `Bytes` is memory of `context.allocator`, as every error.
- `String.ReadASN1ObjectIdentifier(out, a)` allocates one block of the size of the identifier, which the caller frees with `free(oid, a)`. Go takes the worst case, the number of the bytes.
- `String.ReadASN1Integer` into a `*big.Int` gives the number its words, as `SetBytes` does.
- The other methods of `String` allocate nothing that stays; the times are parsed and written again in a buffer of the function. `time.FixedZone` keeps one `Location` for each distance from UTC.
- A `Builder` that has written a key is not overwritten by `Free`.

## SIMD

Nothing here is a loop over many bytes: `AddBytes` and the move of a content whose length takes more bytes are `copy`.

## Tests

| File of x/crypto | Tests there | Ported | Left out |
|---|---|---|---|
| `cryptobyte_test.go` | 23 | 19 | `TestContinuationNonError` and `TestGeneratedPanic` (a panic that is not a `BuildError` ends the program here); `TestWriteWithPendingChild` and `TestFixedBuilderPanicReallocate`, which recover a panic: programs, see below |
| `asn1_test.go` | 14 | 14 | |
| `example_test.go` | 6 examples | `TestExamples`, `TestTags` | |

The panics of `TestUnwrite` are programs too. `TestPreallocatedBuffer` begins with a dynamic array that has a byte, since no capacity is given.

Eleven tests are of this port, in `varemara_test.vare`: `TestBigInt`, `TestLengths`, `TestKinds` (what Go's package writes for the same calls), `TestIntegerTypes`, `TestOptionalDefaults`, `TestCopyBytes`, `TestTags`, `TestAddValue`, `TestExamples`, `TestMemory` and `TestIntegerIntoUsedVariable`. 44 tests in all.

The programs `testdata/run/21.11-panic-pending`, `21.11-panic-unwrite`, `21.11-panic-unwrite-pending`, `21.11-panic-reallocate` and `21.11-panic-bytes` end with the texts of Go's panics.

Beyond the tests, it was compared once with the package in Go over 12000 inputs, under the sanitizers: the certificates and keys of Go's `crypto` tests, made-up values of every type, and copies of both that were changed, shortened and cut. Every element at every depth was read with seventeen of the methods, and the numbers, identifiers and times were written again. The two outputs are the same.
