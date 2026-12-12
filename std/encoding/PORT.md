# `encoding`, ported

Source: Go 1.27.3, `reference/go/src/encoding/encoding.go`, BSD 3-Clause, see `third_party/go/LICENSE`.

Six interfaces: what a type has that writes itself as bytes or as text, and reads itself back. All of Go's package is here. `encoding/json` and `flag.TextVar` ask values for them.

`go run ./cmd/portcheck encoding` prints nothing for this package.

## Changed

| Go | Here | Why |
|---|---|---|
| `MarshalBinary() (data []byte, err error)` | `MarshalBinary(a mem.Allocator = context.allocator) (data []byte) cant` | new memory |
| `MarshalText() (text []byte, err error)` | `MarshalText(a mem.Allocator = context.allocator) (text []byte) cant` | new memory |
| `UnmarshalBinary(data []byte) error` | `UnmarshalBinary(data []byte, a mem.Allocator = context.allocator) cant` | what the value keeps is memory of `a` |
| `UnmarshalText(text []byte) error` | `UnmarshalText(text []byte, a mem.Allocator = context.allocator) cant` | the same |
| `AppendBinary(b []byte) ([]byte, error)` | `AppendBinary(b [dynamic]byte) [dynamic]byte cant` | appends to a dynamic array, which holds its allocator |
| `AppendText(b []byte) ([]byte, error)` | `AppendText(b [dynamic]byte) [dynamic]byte cant` | the same |

- **Every method that may take memory has the parameter**, also in a type that needs none: a method without it is another method than the one of the interface. Such a type writes `_ mem.Allocator = context.allocator`, and a caller that gives no allocator writes the call as before. `time.Time` and the hashes of `hash` got it for their `Unmarshal...` methods with this package.
- **`cant` without tags:** each type has its own tags, and a caller of the interface handles any error.

## Left out

Nothing.

## Errors and their tags

The package has no error of its own.

## Memory

- The result of `MarshalBinary` and `MarshalText` is new memory of `a`, which the caller frees with `free(data, a)`. One that fails has given back what it took.
- `UnmarshalBinary` and `UnmarshalText` copy what they keep into memory of `a`. They do not keep the bytes that they read, and give back what the value held before. How the value is freed is up to its type: `json.Free` calls its method `Free`.
- `AppendBinary` and `AppendText` grow the array of the caller. One that fails leaves that array good to use.

## SIMD

Nothing: the package has only interfaces.

## Tests

Go's package has no tests. 3 tests of Varemara's own, in `encoding_test.vare`: `TestTimeHasAll` (a `time.Time` satisfies all six, and goes through each and back), `TestHashesHaveBinary` (the state of a hash through `BinaryMarshaler` and `BinaryUnmarshaler`), `TestOwnType` (a type of a program that takes memory in both directions).
