# `crypto/elliptic`, ported

Source: Go 1.27.3, `reference/go/src/crypto/elliptic` (`elliptic.go`, `params.go`, the names of `nistec.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

Ported from audited code; this port itself has not been audited.

The names of the curves P-224, P-256, P-384 and P-521, which `crypto/ecdsa` and `crypto/x509` need to say which curve a key is of. The arithmetic of Go's package is not here: Go has deprecated all of it, in favour of `crypto/ecdh`, `crypto/ecdsa` and their keys.

`go run ./cmd/portcheck crypto/elliptic` prints nothing for this package.

## Changed

- **`Curve` has one method, `Params`.** Go's has `IsOnCurve`, `Add`, `Double`, `ScalarMult` and `ScalarBaseMult` too, every one deprecated. Two curves are compared with `==`, as in Go.
- **`CurveParams` has the fields `BitSize` and `Name`.** Its numbers `P`, `N`, `B`, `Gx` and `Gy` are for a program that does the arithmetic itself. The size of a scalar is the one of `BitSize` for these four curves, so nothing here needs `N`.
- The curves are data, and a program that imports the package has nothing to do when it starts. Go makes their numbers at the first use.

## Left out

| What | Why |
|---|---|
| `GenerateKey`, `Marshal`, `Unmarshal` | deprecated in Go. `crypto/ecdh` and `crypto/ecdsa` make keys, write and read them |
| `MarshalCompressed`, `UnmarshalCompressed` | points with one coordinate. `crypto/internal/nistec` has them; nothing in the library needs them |
| `CurveParams.Add`, `CurveParams.Double`, `CurveParams.IsOnCurve`, `CurveParams.ScalarBaseMult`, `CurveParams.ScalarMult` | deprecated in Go, and not constant in time: for curves that a program makes itself |

## Errors and their tags

None.

## Memory

Nothing allocates.

## SIMD

Nothing to do.

## Tests

Go's tests (`elliptic_test.go`, `p224_test.go`, `p256_test.go`, 14 tests) are about what is left out. `crypto/internal/nistec` has the known answers of the points. One test of this port, `TestCurves`: the four values are different, and the same at every call.
