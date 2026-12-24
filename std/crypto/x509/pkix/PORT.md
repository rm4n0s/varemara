# `crypto/x509/pkix`, ported

Source: Go 1.27.3, `reference/go/src/crypto/x509/pkix` (`pkix.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

Ported from audited code; this port itself has not been audited.

The structures of a name, an extension and an algorithm identifier that `crypto/x509` reads. All of them are here, but for the ones of the old form of revocation lists and of certificate requests.

`go run ./cmd/portcheck crypto/x509/pkix` prints nothing for this package.

## Changed

| Go | Here | Why |
|---|---|---|
| `func (n *Name) FillFromRDNSequence(rdns *RDNSequence)` | `(rdns *RDNSequence, a mem.Allocator = context.allocator)`, and `Name.Free(a)` | new memory: each list of the name is one block. The strings and the values are the ones of `rdns` |
| `FillFromRDNSequence` appends to the lists that the name has | the lists are made anew, and take the place of those of the name: a name that has some is given back with `Free` first | a list is one block of its length |
| `func (n Name) ToRDNSequence() RDNSequence` | `(n *Name) ToRDNSequence(a mem.Allocator = context.allocator)`, and `RDNSequence.Free(a)` | two blocks. Its values point into `n` |
| `func (n Name) String() string`, `func (r RDNSequence) String() string` | with `a`; `n` is a pointer | new memory |
| `func (n Name) appendRDNs(in RDNSequence, values []string, oid)` appends a new set | `rdnWriter`, which counts first and then fills | two blocks and not one for each set |
| `String` writes a value of a type without a name as `#` and its DER, whatever `asn1.Marshal` makes of it | as text (`fmt.Sprint`), as Go does for what `asn1.Marshal` refuses, when the DER cannot be made here: a `RawValue` without `FullBytes` whose tag is 31 or more or whose class is not 0 to 3, and an `ObjectIdentifier` with a negative number | `cryptobyte` writes tags of one byte. For such an identifier Go writes bytes that are none. A name that was read from a certificate has neither |
| `String` writes a value of an unknown attribute type with `asn1.Marshal` | it writes the types that a certificate can have with `crypto/cryptobyte` | there is no reflection (SPEC §17.2). A value of another type is written as `fmt` writes it, as Go does when `Marshal` fails |

A value that a program puts into `AttributeTypeAndValue.Value` itself is an interface that points to what it holds: a variable of the function, which is good until that returns.

## Left out

| What | Why |
|---|---|
| `AttributeTypeAndValueSET` | of certificate requests, which are not ported |
| `CertificateList`, `CertificateList.HasExpired`, `TBSCertificateList`, `RevokedCertificate` | the deprecated form of revocation lists: `x509.RevocationList` |

## Errors and their tags

The package has no error.

## Memory

- `FillFromRDNSequence`, `ToRDNSequence` and the `String` methods allocate, as above.
- The names of a parsed certificate are memory of the certificate and are not freed.

## SIMD

Go has no assembly for this package. `appendEscaped` looks at each character of a value for one that needs a backslash: 16 bytes at a time. Values are short.

What became of each is in `docs/SIMD.md`, "Every function of the PORT.md files".

## Tests

4 tests. Go's package has none of its own: what tests it is in `crypto/x509`, where `TestPKIXNameString` and `TestMultipleRDN` are ported. Added: the text of sequences and of values of every type, and the memory.
