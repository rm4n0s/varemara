# `errors`, Varemara's own

Source: none of Go's. Go's package `errors` is not ported: errors are part of the language (SPEC §9, §17.2). The package here is Varemara's own and has one function, `FromJson`, which makes an error again that was written as JSON (SPEC §9.8). The form of that JSON is the `ErrorJson` of `github.com/rm4n0s/errors` v0.3.2 (`reference/errors`), MIT, see `third_party/errors/LICENSE` and `NOTICE`.

`go run ./cmd/portcheck errors` prints nothing: the row of the package in `std/README.md` says "Varemara's own", and such a package is compared with nothing of Go.

## Changed

What differs from the library `rm4n0s/errors`:

| The library | Here | Why |
|---|---|---|
| `FromJson(errj ErrorJson) *Error`, from a struct that `encoding/json` filled | `FromJson(data []byte, a mem.Allocator = context.allocator) error cant Malformed, TooLarge`, from the text | a program that reads an error does not need `encoding/json`; a text from outside is checked and limited |
| the frames stay as `StackFrame` values | the steps of the error, names that a route is matched against as text | the error is one as any other |
| the tag is the string | the tag of the program when one has that name at that function, else a tag of the error | a tag is declared by a signature (SPEC P64) |
| `OriginalErr` becomes an error again | its text is the value of the key `OriginalErr` | there are no foreign errors (SPEC P6) |
| `ToJson`, `ErrorJson` | the method `err.Json(a)` of every error | it is a part of the language |

## Left out

| What | Why |
|---|---|
| everything else of Go's `errors` and of `rm4n0s/errors` | errors are part of the language: tags, routes, `fail` and `try` (SPEC §9) |

## Errors and their tags

| What is wrong | Here | Metadata |
|---|---|---|
| the text is no JSON, no object, has no `Tag` that is a string, or has a value of another kind than its place asks for; it is nested more than 10000 deep | `FromJson.Malformed` | `offset` (the place in the text), `why` |
| more than 1 MB of text, more than 1024 steps or more than 1024 values | `FromJson.TooLarge` | `what` (`text`, `steps` or `values`), and `bytes`, `steps` or `values` |

## Memory

- `FromJson(data, a)` allocates: the error is one block of `a`, which holds everything that was read, so `data` may go. Its holder frees it as any error (SPEC §9.6).
- It takes nothing else from any allocator while it runs: the text is walked twice, once to check and to count and once to write.
- Without an allocator, or when it has no memory, the error is the reduced one (SPEC §9.4): of the tag of the program with the names that were read, and otherwise of the tag `Lost`.

## SIMD

- The strings of the text: the run of bytes without a quote and a backslash is found with vectors (`internal/bytescan.QuoteRun`), and they are unescaped by `internal/jsonwire.Unquote`, which has a version with vectors.
- `FromJson` walks the structure of the text a token at a time (`reader.skip`), and `keyIs` compares a key of at most eleven letters: no loop that vectors would speed up. White space between tokens is a loop over bytes; a recording or an error that a program wrote has none.
- The writer of `err.Json()` (`internal/errjson`) writes its strings with `internal/jsonwire.AppendString`, which has a version with vectors; `literal` and the search for the `.` of a float are loops over a few bytes.

## Tests

No test of Go's: its package is not ported. The tests of `rm4n0s/errors` about the JSON of an error are ported, table-driven where they are a table: `TestFromJson_CopiesTagAndMessage`, `_SetsOriginalErr`, `_NoOriginalErr`, `_EmptyMetadataIsSkipped`, `_KeepsStackFrames`, `_NoStackFrames`, `_JsonMetadata`, `TestErrorJson_Route_BuildsExpectedString`, `_SingleFrame`, `_EmptyFrames`, `TestErrorJson_HasRoute` and `TestLogValue_ReplaysAsErrorJson` (12, in `TestRead`, `TestRouteOfFrames` and `TestLoggedError`). `TestToJson_CopiesMetadata` is left out: what an error holds is read only. The others were written for this package: the round trip of every kind of value, the tag, the refusals by their routes, the limits, deep nesting, every beginning and every change of one byte of a text, tags that are kept, a program without memory. The tests run under the tracking allocator where they count blocks: no leak.

The other direction, and the Go package itself, are in `internal/errorscompat`.
