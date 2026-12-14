# `crypto`, ported

Source: Go 1.27.3, `reference/go/src/crypto` (`crypto.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

Ported from audited code; this port itself has not been audited.

The numbers of the hash functions, and the interfaces of keys. All of Go's package is here.

`go run ./cmd/portcheck crypto` prints nothing for this package.

## Changed

| Go | Here | Why |
|---|---|---|
| `func (h Hash) New() hash.Hash` | `func (h Hash) New(a mem.Allocator = context.allocator) hash.Hash` | new memory: which hash it is, is known only when the program runs. `hash.Free(h, a)` gives it back. A program that knows its hash writes `sha256.New()`, which needs no memory |
| `func RegisterHash(h Hash, f func() hash.Hash)` | `func RegisterHash(h Hash, f func(a mem.Allocator) hash.Hash)` | the same |
| `func (h Hash) String() string` | the same with `a` | new memory: the name of an unknown hash has its number |
| `Sign`, `SignMessage` and `Decrypt` of the interfaces return `([]byte, error)` | `[]byte cant`, with `a` as the last parameter | new memory, and errors (SPEC §17.1). An implementation has tags of its own |
| `func SignMessage(signer Signer, rand io.Reader, msg []byte, opts SignerOpts) (signature []byte, err error)` | `func SignMessage(signer Signer, rand io.Reader, msg []byte, opts SignerOpts, a mem.Allocator = context.allocator) []byte cant HashUnavailable` | the same |
| `Decapsulate`, `Encapsulate` and `Bytes` of `Decapsulator` and `Encapsulator` | with `a` | new memory |

**The hashes of the library need no registration.** In Go a package of hashes calls `RegisterHash` from its `init` function, so that `crypto.SHA256.New()` works in a program that imports `crypto/sha256`, if only as `_ "crypto/sha256"`. The port does not use the `init` functions that Varemara has (SPEC §24.2): a package of the library has nothing to do when a program starts (SPEC §16.5). Here `crypto` imports the five packages of hashes, and `New` and `Available` know their twelve numbers. A program that never calls `New` has none of that code, since only what is reached is built. `RegisterHash` is for the other numbers, and replaces one of the twelve when it is given that.

## Left out

No exported name. The interfaces `Decapsulator` and `Encapsulator` have no implementation in the library: `crypto/mlkem` is not ported.

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `hashUnavailableError` | the tag `HashUnavailable` of `SignMessage` | `hash`, the name of the hash function |

Panics, with Go's texts: `crypto: Size of unknown hash function`, `crypto: requested hash function unavailable: ...`, `crypto: RegisterHash of unknown hash function`, `crypto: cannot RegisterHash for MLDSAMu`.

## Memory

- `Hash.New(a)` allocates one block of `a`, freed with `hash.Free(h, a)`.
- `Hash.String(a)` allocates one string of `a`, freed with `strings.Free(s, a)`.
- `SignMessage(signer, rand, msg, opts, a)` returns what the signer allocates from `a`, freed with `free(signature, a)`. The hash and the digest between are freed before it returns.

## SIMD

No function of the package is a loop.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `crypto_test.go` | 4 | 1 | `TestSignMessage` signs with RSA and is in `crypto/rsa`, which imports this package; `TestRegisterHashLimits` is the programs `21.1-panic-register` and `21.1-panic-mldsa`; `TestDisallowedAssemblyInstructions` reads Go's assembly |
| `issue21104_test.go` | 5 | | they are about the ciphers: see `crypto/cipher` (step 21.4) |
| `purego_test.go` | 1 | | it reads the build tags of Go's files |

`TestMLDSAMu` is in `varemara_test.vare`, with 5 tests of Varemara's own: `SignMessage` with keys made for the test, its tag by the route, the names and sizes of all hash functions, the memory of `New`, and the hashes of the library by their numbers. The program `21.1-panic-hash` asks for a hash function that is not there.
