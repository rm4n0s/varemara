# `encoding/json`, its core

Source: Go 1.27.3, `reference/go/src/encoding/json` (`scanner.go`, `encode.go`, `decode.go`, and of `indent.go` the function `appendCompact`; the tests `scanner_test.go`, `encode_test.go`, `decode_test.go`, `tagkey_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`. It is the package without `goexperiment.jsonv2`.

This is the part that step 10.4 of the plan asks for: `Marshal`, `Unmarshal`, `Valid`, `RawMessage`, and `Free`, which Go does not have. Step 19.1 ports the rest (`MarshalIndent`, `Indent`, `Compact`, `HTMLEscape`, `Marshaler` and `Unmarshaler`, `Encoder` and `Decoder`, `Number`, decoding into an interface).

## How it differs

- **No reflection.** Go asks the package `reflect` what a value is made of, and builds an encoder for each type the first time it sees it. Here the compiler writes the shape of every type that a program with this package puts into an interface (SPEC P17, §21, `std/runtime/shape.vare`): what a pointer points to, the element of an array, a slice, a dynamic array and a map, and the fields of a struct with their names in JSON and their options, which the compiler works out from the tags by Go's rules (`internal/lower/shape.go`, `JSONFields`: Go's `typeFields`, for a struct without embedded fields). The functions here walk a `*runtime.Type` and an address where Go's walk a `reflect.Value`. So nothing is built or kept while the program runs, and there is no cache.
- **Memory.** `Marshal` returns one block of its allocator. `Unmarshal` takes every string, slice, dynamic array, map and pointed-to value from its allocator, and gives back to it what it replaces; `Free` gives all of it back and leaves the value zero (SPEC §17.1). The value is therefore zero when `Unmarshal` starts, or holds memory of that allocator: with a value that has parts of another kind (a constant string as a default), the allocator is an arena, whose `Free` does nothing.
- **A slice is counted first.** Go appends to a slice and lets it grow. Here the elements of a JSON array are counted before its block is taken (`countArray`), so a slice is one block of exactly its elements. A slice or a dynamic array that the value held is replaced, never reused: Go reuses its backing array and decodes on top of the old elements.
- **A string is measured first**, for the same reason: `jsonwire.Unquote` (Go's `unquoteBytes`) with a nil buffer counts, and then writes into a block of that size. Go's grows a buffer.
- **The value of a map is decoded where it lies in the map.** Go decodes into a temporary value and stores it; here the key goes in first (`runtime.MapSet`), and the value is decoded at its address. A key that the map already has gets a new value, and its old one is given back.
- **Errors are tags.** `Unmarshal` fails with `Syntax` (Go's `SyntaxError`), `UnmarshalType` (Go's `UnmarshalTypeError`, and the errors that Go makes with `fmt.Errorf` for a misused option `string` and for base64) or `NotAPointer` (Go's `InvalidUnmarshalError`); `Marshal` fails with `Unsupported` (Go's `UnsupportedTypeError`, `UnsupportedValueError` and `MarshalerError`). A message is a constant (SPEC §9.2), so what Go puts into the text is metadata: see the table below. Only `Marshal` and `Unmarshal` fail (a function fails with its own tags); the functions under them note what went wrong in their state, as Go's `saveError` does.
- **The scanner needs no memory.** Go's keeps its stack of states in a slice that grows; this one has room in itself for the 10000 levels that Go accepts (10 kB on the stack of `Valid` and `Unmarshal`), so `Valid` takes no allocator.
- **The keys of a map are sorted with a heap sort** (`sortKeyed`) over a list that is a block of the allocator, given back before `Marshal` returns. Go calls `slices.SortFunc`.
- **A dynamic array** is written and read as a slice is. A dynamic array that `Unmarshal` fills holds its allocator, so `append` grows it afterwards. An empty JSON array gives a slice or a dynamic array that is empty and not nil, without a block (`runtime.ZeroBlock`, the address that `make([]T, 0)` gives).
- **What an interface holds is encoded** by the shape of its type, as in Go. Decoding into an interface that holds a pointer decodes into what it points to, as in Go; into any other interface only `null` goes (see "Left out").
- **The fields are found by going through them**: an exact name first, then one that differs only in the case of the letters of ASCII. Go has two maps for each struct type, and folds every letter of Unicode (`fold.go`), which needs the tables of the package `unicode`.
- **A type that JSON has no form for**: a function, an unsafe pointer, and the types that Go does not have (`error`, `tag`, `route`, `place`) are `Unsupported` when encoded, and take only `null` when decoded.
- **`text.vare`** holds what the package needs of `encoding/base64` (`appendBase64`, `decodeBase64`), written for this package to do what Go's functions do, until that package is ported (M11). Floats are written and read by `internal/strconv`, which is Go's code.
- **The text of a string is `internal/jsonwire`** (since step 10.7): `appendString`, `unquoteBytes` and `getu4` of Go's package, and what they need of `strconv`, are `jsonwire.AppendString` and `Unquote` (what they need of `unicode/utf8`, `unicode/utf16` and `strconv` was there too, until those packages came with steps 11.2, 11.4 and 11.9: a whole number is read by `ParseInt` and `ParseUint` of `internal/strconv` now, as Go's `decode.go` reads it with `strconv`). The package `destiny` writes and reads its recordings with the same functions, and cannot import this package (a program with `encoding/json` gets the shapes of its types).

## The functions

| Go | Here |
|---|---|
| `Marshal(v any) ([]byte, error)` | `Marshal(v any, a mem.Allocator = context.allocator) []byte cant Unsupported` |
| `Unmarshal(data []byte, v any) error` | `Unmarshal(data []byte, v any, a mem.Allocator = context.allocator) cant Syntax, UnmarshalType, NotAPointer` |
| `Valid(data []byte) bool` | the same; it allocates nothing |
| `RawMessage` with `MarshalJSON` and `UnmarshalJSON` | `RawMessage`, which the encoder and the decoder know by its type: there are no `Marshaler` and `Unmarshaler` yet |
| | `Free(v any, a mem.Allocator = context.allocator)` |

## Errors and their metadata

| Go | Here | Metadata |
|---|---|---|
| `SyntaxError{msg: "invalid character 'x' looking for beginning of value", Offset}` | `Unmarshal.Syntax`, message `invalid character` | `char` (`'x'`, written as Go's `quoteChar` writes it), `where` (`looking for beginning of value`), `offset` |
| `SyntaxError{"unexpected end of JSON input", Offset}` | `Unmarshal.Syntax`, message `unexpected end of JSON input` | `offset` |
| `UnmarshalTypeError{Value, Type, Offset, Struct, Field}` | `Unmarshal.UnmarshalType`, message `json: cannot unmarshal the value into the type` | `value` (`number 300`), `typeName`, `offset`, `structName`, `field` (`Inner.Count`) |
| `json: invalid use of ,string struct tag, trying to unmarshal "x" into bool` | `Unmarshal.UnmarshalType`, message `json: invalid use of ,string struct tag` | `value` (`x`), `typeName` |
| `... trying to unmarshal unquoted value into bool` | `Unmarshal.UnmarshalType`, message `json: invalid use of ,string struct tag, trying to unmarshal unquoted value` | `typeName` |
| `base64.CorruptInputError` | `Unmarshal.UnmarshalType`, message `json: illegal base64 data` | `typeName`, `offset` (of the string, not of the byte in it) |
| `InvalidUnmarshalError{Type}` | `Unmarshal.NotAPointer`, messages `json: Unmarshal(nil)`, `json: Unmarshal(non-pointer)`, `json: Unmarshal(nil pointer)` | `typeName` |
| `UnsupportedTypeError{Type}` | `Marshal.Unsupported`, message `json: unsupported type` (and `...: the keys of a map are strings or integers`) | `typeName`, `field` |
| `UnsupportedValueError{Value, Str}` | `Marshal.Unsupported`, messages `json: unsupported value` and `json: unsupported value: encountered a cycle` | `value` (`NaN`, `+Inf`, `-Inf`), `typeName`, `field` |
| `MarshalerError` of a `RawMessage` that is no JSON | `Marshal.Unsupported`, message `json: a RawMessage that is no valid JSON` | `typeName`, `field` |

The names of types are those of the descriptions of the compiler, with the package: `json.T`, `map[string]int`. `type` and `struct` are words of the language, so the keys are `typeName` and `structName`. `field` of `Unsupported` is the innermost field of a struct that the value is in. A type has the name that the program wrote first for it, so `uint8` may read `byte`.

## SIMD

No function has a SIMD version yet (SPEC §17.4; the vectors come with M24, and M25 works from this list). Go's package has no assembly. The functions whose work is a loop over bytes:

- `jsonwire.AppendString` (listed in `internal/jsonwire/PORT.md` too): looks for the next byte that needs an escape (below 0x20, `"`, `\`, `<`, `>`, `&`, or not ASCII). Vectors would classify 16 or 32 bytes at once and copy the run before the first hit whole.
- `appendCompact` (`encode.vare`): steps the scanner byte by byte to drop white space. Vectors would find the strings and the white space of a block with masks, as simdjson does.
- `checkValid` (`scanner.vare`): one step of the state machine for each byte. Inside a string, vectors would jump to the next `"`, `\` or control character; between values, over white space.
- `stringEnd`, `numberEnd`, `countArray` (`decode.vare`): look for a quote or a backslash, for the first byte that is no part of a number, and for the commas and brackets of one level. Each is a search for one of a few bytes.
- `(*decodeState).unquote` (`decode.vare`) and `jsonwire.Unquote`: the check that a string has nothing to change (no `\`, no control character, valid UTF-8), and the copy of the runs between escapes.
- `utf8.DecodeRune`, as it is used by `AppendString` and `unquote`: the validation of UTF-8, which vectors do for 16 bytes at once (Keiser and Lemire); listed with `unicode/utf8` (`Valid`).
- `appendBase64`, `decodeBase64` (`text.vare`): three bytes to four characters and back, which vectors do 12 or 24 bytes at a time (Muła and Lemire).
- `ParseUint` of `internal/strconv`, which reads a whole number: listed there.
- `equalFold` (`decode.vare`): two names compared without regard to case, a vector compare of the folded bytes.
- `isZeroValue` for arrays and structs (`encode.vare`) and `mem.Zero` after `Free`: comparing memory with zero.

## Left out

| What | Why |
|---|---|
| Decoding into an interface: a number, a string, a bool, an array or an object into an `any` | Go makes a `float64`, a `string`, a `[]any` or a `map[string]any` and puts it into the interface. The interface would hold memory that nothing in the type tells `Free` about. It comes with step 19.1; until then such a value is the failure `UnmarshalType`, and `null` makes the interface nil |
| `Marshaler`, `Unmarshaler`, `encoding.TextMarshaler`, `encoding.TextUnmarshaler` | found through the methods of a type: step 19.1, which adds the two interfaces to the ones that every type that reaches this package is checked against |
| `Number`, `Decoder.UseNumber` | step 19.1 |
| `MarshalIndent`, `Indent`, `Compact`, `HTMLEscape` (`indent.go`) | step 19.1; `appendCompact` is here because a `RawMessage` is written through it |
| `Encoder`, `Decoder`, `NewEncoder`, `NewDecoder`, `Token`, `Delim`, and `RawMessage.MarshalJSON` and `RawMessage.UnmarshalJSON` (`stream.go`) | step 19.1, after `io`; a `RawMessage` is written and read by the encoder and the decoder themselves until `Marshaler` exists |
| `DisallowUnknownFields`, `SetEscapeHTML` | options of `Decoder` and `Encoder` |
| embedded structs: Go's rules for the names of promoted fields | Varemara has no embedding in 0.1 (SPEC §5) |
| folding of letters outside ASCII (`fold.go`) | the tables of `unicode` (step 11.1) |
| `UnmarshalFieldError`, `InvalidUTF8Error` | Go no longer uses them |
| the cache of encoders and of the fields of a type, the pools of `encodeState` and `scanner` | the shape is constant data, and the states are on the stack |
| `v2_*.go`, `jsontext`, `internal` | the experiment `jsonv2` |

## Tests

`json_test.vare`, 53 tests. Every test runs with the allocator of `varemara test` that reports what was not freed, so each is also a test of `Free`.

| File of Go | Tests | Ported | Left out |
|---|---|---|---|
| `scanner_test.go` | 6 | 1: `TestValid` | 5: `TestCompactAndIndent`, `TestCompactSeparators`, `TestCompactBig`, `TestIndentBig`, `TestIndentErrors` (`Compact` and `Indent`, step 19.1) |
| `encode_test.go` | 34 | 20 | 14, below |
| `decode_test.go` | 35 | 23 | 12, below |
| `tagkey_test.go` | 1 | 1: `TestStructTagObjectKey` | |
| `number_test.go`, `tags_test.go`, `stream_test.go` | 15 | | 15: `Number`, the unexported `parseTag` (the compiler reads the tags, `TestJSONFields` of `internal/lower`), `Encoder` and `Decoder` |
| `fuzz_test.go`, `bench_test.go`, `example_*_test.go` | | | fuzzing and benchmarks come with step 11.15 and M25; examples are not ported |

Ported from `encode_test.go`: `TestOmitEmpty`, `TestOmitZero`, `TestOmitZeroMap`, `TestOmitEmptyZero`, `TestRoundtripStringTag`, `TestEncodeRenamedByteSlice`, `TestSamePointerNoCycle`, `TestSliceNoCycle`, `TestUnsupportedValues`, `TestUnsupportedValueErrorValue`, `TestNilMarshal`, `TestTaggedFieldDominates`, `TestDuplicatedFieldDisappears`, `TestMarshalErrorAndReuseEncodeState`, `TestEncodePointerString`, `TestEncodeString`, `TestEncodeBytekind`, `TestMarshalFloat`, `TestMarshalRawMessageValue`, `TestMarshalUncommonFieldNames`.

Left out of `encode_test.go`:

| Test | Why |
|---|---|
| `TestMarshalTextFloatMap`, `TestRefValMarshal`, `TestMarshalerEscaping`, `TestTextMarshalerMapKeysAreSorted`, `TestNilMarshalerTextMapKey`, `TestStringKindTextMarshalerMapKey`, `TestMarshalPanic`, `TestMarshalerError`, `TestIssue63379` | `Marshaler` and `TextMarshaler` |
| `TestAnonymousFields`, `TestEmbeddedBug` | embedded structs |
| `TestIssue10281` | `Number` |
| `TestHTMLEscape` | `HTMLEscape` |
| `TestSynctestMarshal` | `testing/synctest` |

Ported from `decode_test.go`: `TestMarshal`, `TestMarshalInvalidUTF8`, `TestUnmarshal`, `TestLargeByteSlice`, `TestUnmarshalPtrPtr`, `TestEscape`, `TestErrorMessageFromMisusedString`, `TestEmptyString`, `TestNullString`, `TestUnmarshalNulls`, `TestStringKind`, `TestByteKind`, `TestSliceOfCustomByte`, `TestUnmarshalTypeError`, `TestUnmarshalSyntax`, `TestUnmarshalUnexported`, `TestSkipArrayObjects`, `TestPrefilled`, `TestInvalidUnmarshal`, `TestInvalidStringOption`, `TestUnmarshalRecursivePointer`, `TestUnmarshalRescanLiteralMangledUnquote`, `TestUnmarshalMaxDepth`.

Left out of `decode_test.go`:

| Test | Why |
|---|---|
| `TestUnmarshalInterface`, `TestRefUnmarshal`, `TestUnmarshalJSONLiteralError`, `TestUnmarshalPanic`, `TestUnmarshalMapWithTextUnmarshalerStringKey` | `Unmarshaler` and `TextUnmarshaler` |
| `TestInterfaceSet`, `TestUnmarshalMarshal` | decoding into an interface (the second reads a large JSON text into an `any` and writes it again) |
| `TestMarshalNumberZeroVal`, `TestNumberAccessors` | `Number` |
| `TestMarshalEmbeds`, `TestUnmarshalEmbeddedUnexported` | embedded structs |
| `TestUnmarshalErrorAfterMultipleJSON` | `Decoder` |

What changed in the tests that were ported:

- **Comparing.** Go compares what `Unmarshal` stored with `reflect.DeepEqual`. Here the value is encoded again and the JSON is compared (`roundTrip`, `failTrip`), or its fields are read.
- **The tables.** `TestUnmarshal` has the rows of Go's table whose values are plain, and a few of its own (a key that comes twice, names that differ in the case of their letters): 67 rows. The rows with a `Marshaler`, an `Unmarshaler`, a `Number`, an embedded struct, a value in an `any`, `time.Time`, or the options of a `Decoder` are left out. Its rows of syntax errors are `TestUnmarshalSyntaxErrors`, with the character, the place and the offset in place of Go's message, and with rows of its own for how a character is written. `TestMarshalRawMessageValue` has the rows without a `[]any` and with a `map[string]any` that holds a pointer; `TestEncodeBytekind` and `TestNilMarshal` have the rows without a `Marshaler`.
- **`MarshalIndent`** in the four tests of `omitempty` and `omitzero`, and in `TestRoundtripStringTag`, is `Marshal`: the expected text is Go's without the white space. The fields of `OptionalsZero` with `time.Time` and with a method `IsZero` are left out; an interface that holds a pointer stands for them.
- **`allValue` and `pallValue`** are the JSON that Go's `Marshal` writes for them, with `null` where Go's values hold 5.2 in an interface; `TestMarshal` encodes an interface with 5.2 by itself.
- **`TestTaggedFieldDominates` and `TestDuplicatedFieldDisappears`** have the two fields in one struct: Go's have them in two embedded structs.
- **`TestSliceNoCycle`** builds its slices of slices with one block; Go's has an `[]any` in an `[]any`, a thousand deep.
- **`TestUnsupportedValues`** has every cycle of Go's test, with a pointer where Go puts a slice or a map into an interface (a value that is no pointer is copied when it goes into an interface, SPEC §5.1, so it cannot hold itself).
- **`TestMarshalFloat`** steps through every third length of the digits (Go: every length, or the last four with `-short`), and checks what Go's list of regular expressions checks with a function (`badFloat`), since there is no package `regexp` yet: 13 of the 17 expressions. The four about too many significant digits are left out; that the text is the shortest one is what the tests of `internal/strconv` check. `math.Nextafter` is two functions of the test.
- **`TestUnmarshalTypeError`** decodes into an `error` as Go's does; the value is `UnmarshalType` here for the same reason, and the row `null` would not fail.
- **`TestUnmarshalNulls`** has no `time.Time`, `big.Int` and `bytes.Buffer`, and has a dynamic array.
- **`TestPrefilled`**: the rows with an `any` are left out; the rows of slices say what differs (a slice is replaced), and a struct and a map that keep what the JSON does not name are added.
- **`TestInvalidUnmarshal`** has no `net.IP`; a slice takes its place.
- **`TestInvalidStringOption`** has no `time.Time` and no `any`.
- **`TestUnmarshalRecursivePointer`**: Go decodes an object into the interface that points to itself. Here the object does not go into an interface, and the test is that `Unmarshal` comes back, with `UnmarshalType`.
- **`TestUnmarshalRescanLiteralMangledUnquote`** has a `map[string]string`: Go's key type has `UnmarshalText`.
- **`TestUnmarshalMaxDepth`** has two targets, a `RawMessage` under the name and a struct without the name: Go's other two are an `any` and an `Unmarshaler`. It also asks `Valid`.
- **`TestStructTagObjectKey`** decodes into a `map[string]string`; Go's decodes into an `any`.
- **The names** in a failure are compared as metadata, and every helper asserts the route of the failure (`err.HasRoute(Unmarshal.Syntax)`), which is what marks a tag as tested (SPEC §15).

The tests that Go does not have: `TestMarshalFloatGolden` (the numbers of Go's table that are marked golden, written as they were read), `TestUnmarshalSyntaxErrors` (above), `TestDynamic` (dynamic arrays, `Free`, and `Free` twice), `TestUnmarshalReplaces` (three times into one value, and `null` over what it held), `TestUnmarshalArena` (an arena, with a constant string in the value), `TestFreeAfterFailure` (what was decoded before a failure is freed; base64 that is none), `TestUnsupportedTypes` (a function in a struct, a map with keys of a bool, an error, a route), `TestInterfaces` (what an interface holds is encoded, a pointer in it is decoded into, and `Free` zeroes what it points to).
