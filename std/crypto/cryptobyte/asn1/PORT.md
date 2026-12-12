# `crypto/cryptobyte/asn1`, ported

Source: `golang.org/x/crypto/cryptobyte/asn1`, as Go 1.27.3 has it in `reference/go/src/vendor/golang.org/x/crypto/cryptobyte/asn1` (`asn1.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

Ported from audited code; this port itself has not been audited.

The type `Tag` and the tags of ASN.1 that `crypto/cryptobyte` is called with. All of Go's package is here.

`go run ./cmd/portcheck crypto/cryptobyte/asn1` prints nothing for this package.

## Changed

Nothing.

## Left out

Nothing.

## Errors and their tags

No function of the package fails.

## Memory

Nothing allocates.

## SIMD

The package has no loop.

## Tests

It has no tests in Go. The tests of `crypto/cryptobyte` use it.
