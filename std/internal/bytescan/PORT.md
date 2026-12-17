# `internal/bytescan`

Varemara's own: no package of Go. It finds where a run of plain bytes ends, for the functions of `strconv`, `encoding/json`, `internal/jsonwire`, `html`, `net/url`, `encoding/xml`, `html/template`, `text/template` and `vare/scanner` that copy, skip or escape text (steps 25.5, 41.3, the review of M41 and step 42.1). Go has these loops in the functions that need them.

Only the packages of the library can import it (SPEC §4.1).

## Errors and their tags

None: no function of the package fails.

## Memory

No function takes memory. `Bytes` gives the bytes of a string without a copy.

## SIMD

Every function is a loop over bytes. Each has its loop one byte at a time, with the suffix `Generic` (`bytescan_generic.vare`), which `-no-simd` runs, and a version with vectors (`bytescan.vare`): 16 bytes compared at once and the bits of the mask counted from its low end, and 32 with AVX2 for a run that goes on behind its first 32 bytes. The method is the one of Go's assembly for a search of a byte (`indexbyte_amd64.s`), written anew; the sets of bytes are written for this package. Data of less than 16 bytes, and data that does not begin with two bytes of its set, is read by a loop. No function reads outside its slice. Measured in `docs/SIMD.md`.

| Function | The bytes of its set | Used by |
|---|---|---|
| `QuotedRun` | printable ASCII but a quote and the backslash | `strconv` |
| `BackquoteRun` | printable ASCII and the tab, but the backquote | `strconv.CanBackquote` |
| `JSONRun` | ASCII from the space on but `"` and `\` | `internal/jsonwire`, `encoding/json` |
| `JSONHTMLRun` | the same but `<`, `>` and `&` | `internal/jsonwire` |
| `HTMLRun` | every byte but `<`, `>`, `&`, `'` and `"` | `html.EscapeString` |
| `MarkRun` | every byte but `<`, `>`, `&` and 0xE2 | `encoding/json` |
| `SpaceRun` | the white space of JSON | `encoding/json` |
| `QuoteRun` | every byte but `"` and `\` | `encoding/json` |
| `UnreservedRun` | the unreserved characters of a URL | `net/url` |
| `CTLFreeRun` | every byte but the control characters | `net/url` |
| `PercentRun` | every byte but `%` and `+` | `net/url` |
| `XMLRun` | printable ASCII but `"`, `'`, `&`, `<` and `>` | `encoding/xml` (`escapeText`, `EscapeString`) |
| `XMLTextRun` | the same and the newline | `encoding/xml` (`escapeText` that leaves the newline) |
| `XMLDataRun` | every byte but `<`, `&`, `]`, `>`, the carriage return, the newline and a quote that is given | `encoding/xml` (`Decoder.text`) |
| `XMLCharRun` | the characters of XML that are one byte: printable ASCII, the tab, the newline and the carriage return | `encoding/xml` (the check of the characters of `Decoder.text`) |
| `XMLNameRun` | the letters, the digits and `_ : . -` | `encoding/xml` (`Decoder.readName`, `isName`, `isNameString`) |
| `HTMLAttrRun` | every byte but NUL, `"`, `&`, `'`, `+`, `<` and `>` (a byte of 0x80 and above is plain) | `html/template` (`htmlReplacer` with `htmlReplacementTable`) |
| `HTMLAttrNormRun` | the same but `&` | `html/template` (`htmlReplacer` with `htmlNormReplacementTable`) |
| `HTMLNospaceRun` | the ASCII bytes but NUL, the white space, `"`, `&`, `'`, `+`, `<`, `=`, `>` and the backquote; a byte of 0x80 and above ends a run | `html/template` (`htmlReplacer` with `htmlNospaceReplacementTable`) |
| `HTMLNospaceNormRun` | the same but `&` | `html/template` (`htmlReplacer` with `htmlNospaceNormReplacementTable`) |
| `JSStrRun` | every byte but the control characters, `"`, `&`, `'`, `+`, `/`, `<`, `>`, the backslash, the backquote and 0xe2 | `html/template` (`replace` with `jsStrReplacementTable`) |
| `JSStrNormRun` | the same but the backslash | `html/template` (`replace` with `jsStrNormReplacementTable`) |
| `JSTmplRun` | the same as `JSStrRun` but `$`, `{` and `}` | `html/template` (`replace` with `jsBqStrReplacementTable`) |
| `JSRegexpRun` | every byte but the control characters, `"`, `$`, `&` to `+`, `-` to `/`, `<`, `>`, `?`, `[` to `^`, `{` to `}` and 0xe2 | `html/template` (`replace` with `jsRegexpReplacementTable`) |
| `CSSRun` | every byte but NUL, tab, newline, form feed, carriage return, `"`, `&` to `)`, `+`, `/`, `:` to `<`, `>`, the backslash, `{` and `}` | `html/template` (`cssEscaper`) |
| `URLNormRun` | the letters, the digits, `-._~` and the reserved characters `!#$&*+,/:;=?@[]` | `html/template` (`processURLOnto` that normalizes) |
| `HTMLNonSpaceRun` | every byte but the white space of HTML (tab, newline, form feed, carriage return, space) | `html/template` (`filterSrcsetElement`) |
| `HTMLSpaceAlnumRun` | the white space of HTML and the letters and digits of ASCII | `html/template` (`filterSrcsetElement`) |
| `TemplateHTMLRun` | every byte but NUL, `"`, `&`, `'`, `<` and `>` | `text/template` (`HTMLEscape`) |
| `TemplateJSRun` | the ASCII bytes from the space on but `"`, `&`, `'`, `<`, `=`, `>` and the backslash; a byte of 0x80 and above ends a run | `text/template` (`JSEscape`, `JSEscapeString`) |
| `IdentRun` | the letters and digits of ASCII and `_` | `std/vare/scanner` (`scanIdentifier`) |
| `LineCommentRun` | every ASCII byte but NUL and the newline | `std/vare/scanner` (`scanComment`, a comment of `//`) |
| `BlockCommentRun` | every ASCII byte but NUL and `*` | `std/vare/scanner` (`scanComment`, a comment of `/*`) |
| `RawStringRun` | every ASCII byte but NUL, `` ` `` and the carriage return | `std/vare/scanner` (`scanRawString`) |
| `StringRun` | every ASCII byte but NUL, the newline, `\` and the quote that is given | `std/vare/scanner` (`scanString`, `scanRune`) |
| `DigitRun` | the digits `0` to `9` and `_` | `std/vare/scanner` (`digits` of a decimal number) |
| `HexDigitRun` | the digits `0` to `9`, `a` to `f`, `A` to `F` and `_` | `std/vare/scanner` (`digits` of a hexadecimal number) |
| `BlankRun` | space, tab and the carriage return | `std/vare/scanner` (`skipWhitespace` after a token that ends a line) |

## Tests

39 tests (`simd_test.vare`): each function against its loop through `testing/simdtest`, on random data and on data that is mostly of its set, and `TestEveryByte`, which puts each of the 256 values at every place of runs of up to 100 bytes. `bench_test.vare` has the benchmarks.
