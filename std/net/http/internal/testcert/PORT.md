# `net/http/internal/testcert`, ported

Source: Go 1.27.3, `reference/go/src/net/http/internal/testcert/testcert.go`, BSD 3-Clause, see `third_party/go/LICENSE`.

The certificate for `127.0.0.1`, `::1`, `example.com` and `*.example.com` with its private key, both Go's own and public: for tests, and for nothing else. `httptest` serves TLS with it.

`go run ./cmd/portcheck net/http/internal/testcert` is silent.

## Changed

`LocalhostKey` is a function that returns the key in memory of `a`, where Go has a variable: the text in the source says `TESTING KEY` where the PEM block says `PRIVATE KEY`, as Go's does, and the function puts it right.

## SIMD

None.

## Tests

Go has none. The tests of `net/http` and `httptest` use the certificate.
