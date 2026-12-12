# `internal/jsonwire`

Source: Go 1.27.3 (`reference/go/src`), BSD 3-Clause, see `third_party/go/LICENSE`. The package is not one of Go's: it holds what two packages of the library need of the text of JSON, so that neither has a copy.

- `encoding/json` writes and reads strings with it.
- `destiny` writes and reads its recordings with it (`std/destiny/dump.vare`, `load.vare`). It writes and reads its line by hand, and uses `encoding/json` only for the values of its tape (since step 10.8): a program that reaches no function of `encoding/json` gets no shapes (SPEC §21), and every program with a `grow` statement has `destiny`.

Until step 10.7 these functions were unexported in `encoding/json` (`text.vare`, `encode.vare`, `decode.vare`); they moved here unchanged but for their names.

| Here | Go |
|---|---|
| `AppendString(dst [dynamic]byte, src []byte) [dynamic]byte` | `appendString` of `encoding/json/encode.go`, with `escapeHTML` on, as `Marshal` has it |
| `AppendEscaped(dst, src)` | the same without the two quotes, for a string that is written in pieces; `AppendString` is the quotes around it |
| `AppendPlain(b [dynamic]byte, s string) [dynamic]byte` | `appendEscapedJSONString` of `log/slog/json_handler.go`: `<`, `>` and `&` stay as they are. `log` and `log/slog` write with it; until step 23.1 it was in `log` |
| `Unquote(b []byte, s []byte) (int, bool)` | `unquoteBytes` of `encoding/json/decode.go`. With a nil `b` it only counts, so that the caller takes a block of that size: Go's function grows a buffer as it goes |
| `getu4` | the same of `decode.go` |
| `Hex` | the constant `hex` of `encoding/json` |

The characters of UTF-8 (`DecodeRune`, `EncodeRune`, `RuneLen` and the constants) were here until step 11.2, and the two halves of a character of UTF-16 (`IsSurrogate`, `DecodeSurrogates`) until step 11.4: the package calls `unicode/utf8` and `unicode/utf16` now, as Go's `decode.go` does. Two functions for whole numbers, `ParseInt` and `ParseUint`, were here until step 11.9: `encoding/json` and `destiny` call `internal/strconv` now, as Go's `decode.go` calls `strconv`. What stays is the string of JSON.

## Tests

3 tests of its own (`wire_test.vare`): the strings of `TestStringBytes` and `TestHTMLEscape` of Go's `encoding/json` through `AppendString`, in two pieces through `AppendEscaped`, and back through `Unquote`; the cases of Go's `TestUnquote` that are about the text of a string. A pair of surrogates, half a pair and a pair the wrong way round are among the cases of `Unquote`. `TestAppendPlain` has the characters that `AppendPlain` escapes and those that it leaves. The tests of `encoding/json` run through the same functions.

Three more, in `wire_simd_test.vare`, compare the versions with vectors with the loops of `wire.vare` through `testing/simdtest` (`TestAppendEscapedSIMD`, `TestAppendPlainSIMD`, `TestUnquoteSIMD`), and the file has their benchmarks: 6 tests.

## SIMD

The versions with vectors are in `wire_simd.vare`; each keeps its body in `wire.vare` with the suffix `Generic`, which `-no-simd` runs. The runs are found with `internal/bytescan`, by the method of Go's assembly for a search of a byte (`indexbyte_amd64.s`); Go has no assembly for these functions. Measured in `docs/SIMD.md`.

| Function | With vectors |
|---|---|
| `AppendEscaped`, and `AppendString` over it | the runs of ASCII that need no escape are found 16 or 32 bytes at once and copied whole |
| `AppendPlain` | the same, and `<`, `>` and `&` belong to the runs |
| `Unquote` | the runs of ASCII without a backslash are copied whole |

A byte of 0x80 and above goes through `utf8.DecodeRune` as before (listed with `unicode/utf8`).
