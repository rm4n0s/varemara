# `crypto/internal/tls13`, ported

Source: Go 1.27.3, `reference/go/src/crypto/internal/fips140/tls13/tls13.go`, BSD 3-Clause, see `third_party/go/LICENSE`.

Ported from audited code; this port itself has not been audited.

The key schedule of TLS 1.3 (RFC 8446, Section 7.1), for `crypto/tls`.

## Constant time

There is no branch and no index on a secret. The work is HKDF over SHA-2, whose time depends on the lengths only.

## Changed

| Go | Here | Why |
|---|---|---|
| `func ExpandLabel[H hash.Hash](hash func() H, ...) []byte`, `func NewEarlySecret[H hash.Hash](h func() H, psk []byte) *EarlySecret` | `ExpandLabel(h crypto.Hash, ..., a)`, `NewEarlySecret(h crypto.Hash, psk []byte) EarlySecret` | which hash a connection has is known when the program runs, and the hashes are values of different types here: a `switch` chooses the copy of the generic function |
| `*EarlySecret`, `*HandshakeSecret`, `*MasterSecret`, `*ExporterMasterSecret` | values | each has its secret in an array of 48 bytes, the size of SHA-384, and no memory of its own |
| the methods that return `[]byte` | with `a mem.Allocator = context.allocator` | new memory |

- The hash is `crypto.SHA256` or `crypto.SHA384`: TLS 1.3 has no other. Every other is a panic.
- `extract` and `deriveSecret` are methods of `secret`, which the four types are made of.
- The parameter that Go names `context` is `ctx`: the word is taken.

## Left out

`cast.go`, the self-test of FIPS 140-3.

## Memory

- `ExpandLabel`, `Exporter` and every method whose name ends in `Secret` or `Key` and that returns bytes allocate one block of `a`, which the caller frees with `free(b, a)`. `EarlySecret.HandshakeSecret`, `HandshakeSecret.MasterSecret` and the two `ExporterMasterSecret` return values.
- `TestingOnlyExporterSecret` does not allocate: it is a view of its argument.
- What is between is memory of `context.allocator` and is freed before the function returns.

Free zeroes nothing, here as in Go: a program that minds overwrites the variable.

## SIMD

None of its own: the hashes are the candidates.

## Tests

Go's test of the package is `TestACVPVectors` in `crypto/tls`, and it is there here too. `TestRFC8448Schedule` goes through the schedule of RFC 8448, Section 3: from the ClientHello, the ServerHello and the shared secret to the traffic secrets of the handshake, the keys of the server, the traffic secrets of the application and the exporter. The hash of the messages up to the Finished of the server is given, since the test has not those messages. The values were written down without the text of the RFC, which is not in the repository; they confirm each other, since each secret is derived from the ones before it, and the traffic secret and the keys of the server are also in `TestTrafficKey` of Go. `TestMemory` frees every result with both hashes.

ExpandLabel uses bounded local storage for the two one-byte vectors.
For a nil PSK only, publicSchedule holds the constant first Extract and
derived salt for each supported hash. These inputs are determined solely
by the hash choice in RFC 8446 section 7.1. TestPublicSchedule compares
them with the general schedule and exercises the distinct PSK path.
The handshake still extracts from the negotiated shared secret each time.
