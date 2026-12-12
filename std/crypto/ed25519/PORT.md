# `crypto/ed25519`, ported

Source: Go 1.27.3, `reference/go/src/crypto/ed25519/ed25519.go`, `reference/go/src/crypto/internal/fips140/ed25519/ed25519.go` (and the numbers of its `cast.go`), the test `ed25519_test.go` and `testdata/sign.input.gz`, BSD 3-Clause, see `third_party/go/LICENSE`.

Ported from audited code; this port itself has not been audited.

Signatures with Ed25519, Ed25519ph and Ed25519ctx. All of Go's package is here.

`go run ./cmd/portcheck crypto/ed25519` prints nothing for this package.

	public, private := try ed25519.GenerateKey(rand.Reader)
	sig := ed25519.Sign(private, message)
	defer free(sig)
	ok := ed25519.Verify(public, message, sig)

## Constant time

What works with a private key (`NewKeyFromSeed`, `Sign`, `PrivateKey.Equal`) has no branch and no index that depends on it: SHA-512, the arithmetic of the scalars, and `ScalarBaseMult`, which looks at every entry of a table (`std/crypto/internal/edwards25519/PORT.md`). Verifying takes a time that depends on its inputs, as in Go, whose comment says so.

## Changed

| Go | Here | Why |
|---|---|---|
| `type PublicKey []byte`, `type PrivateKey []byte` | `type PublicKey [PublicKeySize]byte`, `type PrivateKey [PrivateKeySize]byte` | a key is a value, as the other keys and the hashes of the library, so nothing has to be freed. It is also what lets a private key be a `crypto.Signer`: `Public()` returns an interface, which holds a pointer, and a pointer into the private key needs no memory (a slice would have to be allocated, by a method that has no allocator). A key has the right length by its type: the panics `bad public key length` and `bad private key length` are gone |
| `func GenerateKey(random io.Reader) (PublicKey, PrivateKey, error)` | `func GenerateKey(random io.Reader) (PublicKey, PrivateKey) cant` | errors |
| `func (priv PrivateKey) Public() crypto.PublicKey` | `func (priv *PrivateKey) Public() crypto.PublicKey`: a `*PublicKey` that points into `priv` | the same |
| `func (priv PrivateKey) Seed() []byte` | `func (priv *PrivateKey) Seed(a mem.Allocator = context.allocator) []byte` | new memory; `priv[:SeedSize]` is a view |
| `func Sign(privateKey PrivateKey, message []byte) []byte` | the same with `a` | new memory |
| `func (priv PrivateKey) Sign(rand io.Reader, message []byte, opts crypto.SignerOpts) ([]byte, error)` | `func (priv *PrivateKey) Sign(rand io.Reader, message []byte, opts crypto.SignerOpts, a mem.Allocator = context.allocator) []byte cant BadHashLength, BadContextLength, UnsupportedHash` | new memory, and errors |
| `func VerifyWithOptions(publicKey PublicKey, message, sig []byte, opts *Options) error` | `cant BadPublicKey, UnsupportedHash, BadHashLength, BadContextLength, BadSignatureLength, InvalidSignature` | errors |

- **The address of a private key is the `crypto.Signer`**: `var s crypto.Signer = &private`.
- **`Equal` takes a key or a pointer to one**: `public.Equal(other)` is written as in Go, and `public.Equal(s.Public())` too.
- A key from a file or a certificate is copied into a variable after a look at its length: `copy(public[:], b)`.
- **`GenerateKey(nil)`** takes the randomness of the system. A reader of the program is always read from, as Go documents it.
- **One package for Go's two.** `crypto/internal/fips140/ed25519` has the work in Go. Here it is the file `sign.vare`, with types that are not exported (`expandedKey`, `decodedKey`), so that the tags are those of functions that a program can name.
- **The key is hashed again for every signature.** Go keeps the hashed key in a cache that the garbage collector empties. That is one block of SHA-512, less than a hundredth of the time of a signature.
- `Verify` makes no error.

## Left out

No exported name. The self-tests, the pairwise test and the mode FIPS 140-only are not ported, as the plan says. `GODEBUG=cryptocustomrand=1` does not exist here.

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `ed25519: bad Ed25519ph message hash length`, `message hash length` | the tag `BadHashLength` of `PrivateKey.Sign` and of `VerifyWithOptions` | `size` |
| `ed25519: bad Ed25519ph context length`, `bad Ed25519ctx context length` | the tag `BadContextLength` of both | `size` |
| `ed25519: expected opts.HashFunc() zero ... or SHA-512 ...` | the tag `UnsupportedHash` of both | `hash`, the name |
| `ed25519: bad public key` | the tag `BadPublicKey` of `VerifyWithOptions` | |
| `ed25519: bad signature length` | the tag `BadSignatureLength` of `VerifyWithOptions` | `size` |
| `ed25519: invalid signature` | the tag `InvalidSignature` of `VerifyWithOptions` | |

`GenerateKey` fails as its reader does. `NewKeyFromSeed` panics with Go's text when the seed does not have 32 bytes.

## Memory

- `PublicKey` and `PrivateKey` are values without memory of their own.
- `Sign(k, message, a)`, `PrivateKey.Sign(rand, message, opts, a)` and `PrivateKey.Seed(a)` allocate one block of `a`, freed with `free(b, a)`. Nothing else allocates.

Free zeroes nothing, here as in Go.

## SIMD

Nothing of its own: see `std/crypto/internal/edwards25519/PORT.md` and `std/crypto/internal/sha512/PORT.md`.

## Tests

| Go's file | Tests there | Ported | Left out |
|---|---|---|---|
| `ed25519_test.go` | 9, 4 benchmarks, 1 example | 9 and the example | the benchmarks; `TestAllocations` is `TestMemory` |
| `ed25519vectors_test.go` | 1 | 0 | its vectors are read from a module that is not here |
| `ed25519_wycheproof_test.go` | 1 | 0 | the same |

The 128 vectors of `testdata/sign.input.gz` are all there, unpacked into `sign_input_test.vare`. Added in `varemara_test.vare`: the known answer of Go's self-test, every tag by its route, and the memory. `testdata/run/21.8-ed25519` makes signatures in the three variants, changes them and the keys, and prints what it prints in Go. The same comparison with 6000 signatures and 24000 verdicts was made once. `testdata/run/21.8-panic-seed` is the panic.

Speed on a busy machine, natively and with clang in a release: a signature 2 ms and 0.17 ms, verifying 5 ms and 0.7 ms. The first signature of a program makes a table, 90 ms and 17 ms, and the first verification one of 25 ms and 1 ms.
