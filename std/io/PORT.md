# `io`, a first part

Source: Go's `io` (`reference/go/src/io/io.go`), BSD 3-Clause, see `third_party/go/LICENSE`.

Step 10.7 needs something to write a recording to and to read it from, so the two interfaces are here before the package (step 11.10):

| Go | Here |
|---|---|
| `Reader`, `Read(p []byte) (n int, err error)` | `Read(p []byte) int cant EOF` |
| `Writer`, `Write(p []byte) (n int, err error)` | `Write(p []byte) int cant` |

- **`io.EOF` is the tag `EOF` of the method** (SPEC §17.1): a caller asks `err.Tag == io.Reader.Read.EOF`, which is true for the `EOF` of the `Read` of every type behind the interface.
- **The bytes or the end, not both.** A function returns its results or an error (SPEC §9.1). Go's `Read` may return `n > 0` together with `io.EOF`; here it returns the bytes and fails at the next call. Go's `Write` returns how many bytes it wrote before it failed; here a failed `Write` returns nothing, and a writer that has to say how far it came puts the number into the metadata of its error.

## Waiting

Everything else of the package: step 11.10.

## SIMD

Nothing here is a loop: the package is two interfaces.
