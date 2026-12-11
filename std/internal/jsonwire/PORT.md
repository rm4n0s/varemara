# `internal/jsonwire`

Source: Go 1.27.3 (`reference/go/src`), BSD 3-Clause, see `third_party/go/LICENSE`. The package is not one of Go's: it holds what two packages of the library need of the text of JSON, so that neither has a copy.

- `encoding/json` writes and reads strings with it.
- `destiny` writes and reads its recordings with it (`std/destiny/dump.vare`, `load.vare`). It writes and reads its line by hand, and uses `encoding/json` only for the values of its tape (since step 10.8): a program that reaches no function of `encoding/json` gets no shapes (SPEC §21), and every program with a `grow` statement has `destiny`.

Until step 10.7 these functions were unexported in `encoding/json` (`text.vare`, `encode.vare`, `decode.vare`); they moved here unchanged but for their names.

| Here | Go |
|---|---|
| `AppendString(dst [dynamic]byte, src []byte) [dynamic]byte` | `appendString` of `encoding/json/encode.go`, with `escapeHTML` on, as `Marshal` has it |
| `AppendEscaped(dst, src)` | the same without the two quotes, for a string that is written in pieces; `AppendString` is the quotes around it |
| `Unquote(b []byte, s []byte) (int, bool)` | `unquoteBytes` of `encoding/json/decode.go`. With a nil `b` it only counts, so that the caller takes a block of that size: Go's function grows a buffer as it goes |
| `getu4` | the same of `decode.go` |
| `ParseInt(s []byte) (int64, bool)`, `ParseUint` | `strconv.ParseInt(s, 10, 64)` and `ParseUint`, for a number without space around it, until step 11.9 |
| `Hex` | the constant `hex` of `encoding/json` |

The characters of UTF-8 (`DecodeRune`, `EncodeRune`, `RuneLen` and the constants) were here until step 11.2, and the two halves of a character of UTF-16 (`IsSurrogate`, `DecodeSurrogates`) until step 11.4: the package calls `unicode/utf8` and `unicode/utf16` now, as Go's `decode.go` does. When `strconv` exists, `ParseInt` and `ParseUint` are calls of that package too, and what stays is the string of JSON.

## Tests

3 tests of its own (`wire_test.vare`): the strings of `TestStringBytes` and `TestHTMLEscape` of Go's `encoding/json` through `AppendString`, in two pieces through `AppendEscaped`, and back through `Unquote`; the cases of Go's `TestUnquote` that are about the text of a string; `ParseInt` and `ParseUint` at their edges. A pair of surrogates, half a pair and a pair the wrong way round are among the cases of `Unquote`. The 53 tests of `encoding/json` run through the same functions.

## SIMD

The functions whose work is a loop over bytes (SPEC §17.4), for M25:

- `AppendEscaped`: looks for the first byte that has to be escaped (a control character, `"`, `\`, `<`, `>`, `&`, or a byte of 0x80 and above), and copies the run before it. Most strings have none.
- `Unquote`: looks for the first backslash or byte of 0x80 and above, and copies the run before it.
- `utf8.DecodeRune`, which both call for a byte of 0x80 and above: listed with `unicode/utf8`.
- `ParseInt`, `ParseUint`: a few digits, one at a time; listed with `strconv` (step 11.9).
