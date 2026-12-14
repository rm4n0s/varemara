# `crypto/internal/rand`, ported

Source: Go 1.27.3, `reference/go/src/crypto/internal/rand/rand.go` and `reference/go/src/crypto/internal/fips140/drbg/rand.go`, BSD 3-Clause, see `third_party/go/LICENSE`.

Ported from audited code; this port itself has not been audited.

The random bytes for the packages under `crypto`. They call this package and not `crypto/rand`, whose `Reader` a program can set.

## Changed

- One package for Go's two. `drbg.Read` passes the bytes through a generator of its own only under FIPS 140-3, and otherwise returns those of the system, which is what `Read` does here.
- `IsDefaultReader` asks for the type of `Reader`. Go embeds a type for this, since two packages have such a reader; the embedding is inside the package and stays as it was written (step 38.4).
- The `Read` of a testing reader is repeated until the bytes are there, and a failure is a panic.

## Left out

- `CustomReader`: without `GODEBUG=cryptocustomrand=1`, which is not there, it returns `Reader` whatever it is given. The functions of `crypto/ecdh`, `crypto/ecdsa` and `crypto/rsa` that ignore their reader pass `Reader` themselves.
- `ReadWithReader` is in `crypto/internal/drbg`.
- The generator (`ctrdrbg.go`) and its entropy, `cast.go`, as the plan says: only FIPS 140-3 asks for them.

## Errors and their tags

None. A failure of the system is a panic.

## Memory

No function takes memory.

## SIMD

None.

## Tests

`varemara_test.vare` has one, the testing reader. The rest is tested from `crypto/rand`.
