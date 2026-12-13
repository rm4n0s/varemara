# `encoding/asn1`, its types

Source: Go 1.27.3, `reference/go/src/encoding/asn1` (from `asn1.go` the types `BitString`, `ObjectIdentifier`, `Enumerated` and `RawValue` with their methods, `NullRawValue` and `NullBytes`; from `common.go` the constants; and three tests of `asn1_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

Ported from audited code; this port itself has not been audited.

The types that packages share which read and write ASN.1. Reading and writing itself is `crypto/cryptobyte`: Go's `Marshal` and `Unmarshal` walk over structs by reflection (SPEC §17.2), and Go's own `crypto/x509` left them for that package where it reads certificates.

`go run ./cmd/portcheck encoding/asn1` prints nothing for this package.

## Changed

| Go | Here | Why |
|---|---|---|
| `func (oi ObjectIdentifier) String() string` | `func (oi ObjectIdentifier) String(a mem.Allocator = context.allocator) string` | new memory |
| `func (b BitString) RightAlign() []byte` | `func (b BitString) RightAlign(a mem.Allocator = context.allocator) []byte` | new memory, always: Go returns `Bytes` itself when there are no padding bits, and then nobody could say whether to free it. A caller that knows that `BitLength` is a multiple of 8 takes `Bytes` |

The `Bytes` of a `BitString`, and `Bytes` and `FullBytes` of a `RawValue`, are views of what they were read from.

## Left out

| What | Why |
|---|---|
| `Marshal`, `MarshalWithParams`, `Unmarshal`, `UnmarshalWithParams` | reflection, see above |
| `RawContent`, `Flag` | types that only mean something to `Unmarshal` |
| `StructuralError`, `SyntaxError` with their `Error` methods (`StructuralError.Error`, `SyntaxError.Error`) | the errors of `Unmarshal`. A tag belongs to a function that fails with it, and no function of this package fails. The functions of `crypto/x509` and `pkix` that are rewritten with `cryptobyte` have tags of their own |

## Errors and their tags

No function of the package fails.

## Memory

- `ObjectIdentifier.String(a)` allocates the string, which the caller frees with `strings.Free(s, a)`.
- `BitString.RightAlign(a)` allocates the slice, which the caller frees with `free(s, a)`; an empty bit string gives nil.
- Nothing else allocates.

## SIMD

- `BitString.RightAlign` shifts a string of bytes by one to seven bits: no version. Two loads a byte apart, two shifts and an or, 16 bytes at once, were slower than the ported loop through clang, which makes vectors of it itself (`docs/SIMD.md`, "Step 25.10: tried and not kept"). The bit strings of certificates have no padding bits, so it is a copy there.

What became of each is in `docs/SIMD.md`, "Every function of the PORT.md files".

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `asn1_test.go` | 34, 1 benchmark | `TestBitStringAt`, `TestBitStringRightAlign`, `TestObjectIdentifierEqual` | the tests of `Unmarshal` and of the functions below it. The same cases for object identifiers, bit strings, integers and times are in the tests of `crypto/cryptobyte` |
| `marshal_test.go` | 9, 2 benchmarks | | the tests of `Marshal` |

`TestObjectIdentifierString` and `TestNull` are of this port. 5 tests in all.
