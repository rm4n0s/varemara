# `encoding/json`, ported

Source: Go 1.27.3, `reference/go/src/encoding/json` (`encode.go`, `decode.go`, `scanner.go`, `indent.go`, `stream.go`, `fold.go`; the tests `encode_test.go`, `decode_test.go`, `scanner_test.go`, `stream_test.go`, `number_test.go`, `tagkey_test.go`), BSD 3-Clause, see `third_party/go/LICENSE`. It is the package without `goexperiment.jsonv2`: the files `v2_*.go` and the packages under it are not here.

**The results can differ from those of the `encoding/json` of an installed Go.** Go 1.27.3 as it is installed builds the package on its new implementation (`jsonv2`, which is on by default) and not from the files that are ported here, and the two differ in places. For the input `[nul`, for example, an installed Go says `unexpected end of JSON input`, and this package says `invalid character ' ' in literal null (expecting 'l')`. The results here are those of Go built with `GOEXPERIMENT=nojsonv2` (`docs/QUESTIONS.md` 135).

JSON to and from the values of a program, one value at a time or as a stream. Step 10.4 brought the core (`Marshal`, `Unmarshal`, `Valid`, `RawMessage`) and step 19.1 the rest. `Free`, which gives back what was decoded, is not in Go.

`go run ./cmd/portcheck encoding/json` prints nothing for this package.

## Changed

| Go | Here | Why |
|---|---|---|
| `func Marshal(v any) ([]byte, error)` | `func Marshal(v any, a mem.Allocator = context.allocator) []byte cant Unsupported` | new memory |
| `func MarshalIndent(v any, prefix, indent string) ([]byte, error)` | `func MarshalIndent(v any, prefix, indent string, a mem.Allocator = context.allocator) []byte cant Syntax` | new memory. `Syntax` is for a value that is nested deeper than 10000 levels, which `Indent` does not read; the failures of `Marshal` come through |
| `func Unmarshal(data []byte, v any) error` | `func Unmarshal(data []byte, v any, a mem.Allocator = context.allocator) cant Syntax, UnmarshalType, NotAPointer` | what it stores is memory of `a` |
| | `func Free(v any, a mem.Allocator = context.allocator)` | gives back what `Unmarshal`, `Decode` and `Token` stored |
| `func Compact(dst *bytes.Buffer, src []byte) error` | `func Compact(dst *bytes.Buffer, src []byte) cant Syntax` | |
| `func Indent(dst *bytes.Buffer, src []byte, prefix, indent string) error` | `func Indent(dst *bytes.Buffer, src []byte, prefix, indent string) cant Syntax` | |
| `type Marshaler interface { MarshalJSON() ([]byte, error) }` | `type Marshaler interface { MarshalJSON(a mem.Allocator = context.allocator) []byte cant }` | the JSON is memory of `a`, which the encoder gives back |
| `type Unmarshaler interface { UnmarshalJSON([]byte) error }` | `type Unmarshaler interface { UnmarshalJSON(data []byte, a mem.Allocator = context.allocator) cant }` | what the value keeps is memory of `a`. A method that needs none has the parameter `_ mem.Allocator = context.allocator` |
| `func (m RawMessage) MarshalJSON() ([]byte, error)` | `func (m RawMessage) MarshalJSON(a mem.Allocator = context.allocator) []byte` | a copy: what `Marshaler` asks for. It never fails |
| `func (m *RawMessage) UnmarshalJSON(data []byte) error` | `func (m *RawMessage) UnmarshalJSON(data []byte, a mem.Allocator = context.allocator) cant NilPointer` | a copy, as in Go |
| `func (n Number) Float64() (float64, error)`, `func (n Number) Int64() (int64, error)` | `func (n Number) Float64() float64 cant`, `func (n Number) Int64() int64 cant` | the errors are those of `strconv` |
| `func NewDecoder(r io.Reader) *Decoder` | `func NewDecoder(r io.Reader, a mem.Allocator = context.allocator) *Decoder` | the decoder and its buffer are memory of `a` |
| | `func (dec *Decoder) Free()` | gives them back |
| `func (dec *Decoder) Decode(v any) error` | `func (dec *Decoder) Decode(v any, a mem.Allocator = context.allocator) cant EOF, UnexpectedEOF, Syntax, UnmarshalType, NotAPointer, UnknownField` | the value is memory of this `a`, not of the decoder's |
| `func (dec *Decoder) Token() (Token, error)` | `func (dec *Decoder) Token(a mem.Allocator = context.allocator) Token cant EOF, Syntax` | the same |
| `func NewEncoder(w io.Writer) *Encoder` | `func NewEncoder(w io.Writer, a mem.Allocator = context.allocator) *Encoder` | the encoder and its buffers are memory of `a` |
| | `func (enc *Encoder) Free()` | gives them back |
| `func (enc *Encoder) Encode(v any) error` | `func (enc *Encoder) Encode(v any) cant Unsupported, Syntax` | |
| `func (d Delim) String() string` | `func (d Delim) String(a mem.Allocator = context.allocator) string` | new memory |

How the package works, where that is not as in Go:

- **No reflection.** Go asks the package `reflect` what a value is made of, and builds an encoder for each type the first time it sees it. Here the compiler writes the shape of every type that a program with this package puts into an interface (SPEC P17, §21, `std/runtime/shape.vare`): what a pointer points to, the element of an array, a slice, a dynamic array and a map, and the fields of a struct with their names in JSON and their options, which the compiler works out from the tags by Go's rules (`internal/lower/shape.go`, `JSONFields` and `JSONFlat`: Go's `typeFields`, with the fields of the embedded structs, see "Embedded structs" below). The functions here walk a `*runtime.Type` and an address where Go's walk a `reflect.Value`. So nothing is built or kept while the program runs, and there is no cache.
- **The methods of a type are found with a type switch.** The value that lies at an address is put into an `any` (`methodsOf`), and the switch asks for `Marshaler`, `Unmarshaler` and the interfaces of `encoding`. A method with a pointer receiver belongs to `*T`: the shape of `T` has the description of `*T` in its field `Ptr`, when `*T` satisfies one of those interfaces and `T` does not (SPEC §21). As in Go, such a method is called for a value that has an address, what a pointer points to or an element of a slice, and not for one that has none.
- **A slice is counted first.** Go appends to a slice and lets it grow. Here the elements of a JSON array are counted before its block is taken (`countArray`), so a slice is one block of exactly its elements. Each level of nested arrays is counted on its own, so a value that holds itself (a slice of itself, a comment with its answers) would be counted as often as it is deep. The counting stops when it has looked at 16 times the input (`maxCounted`): a slice then grows by doubling, and is moved into one block of exactly its elements at its end. So the time grows with the input and not with its depth too, and the result is the same; an allocator that does not take blocks back, an arena, keeps the blocks that a slice grew out of. An `any` is not counted. A slice or a dynamic array that the value held is replaced, never reused: Go reuses its backing array and decodes on top of the old elements.
- **A string is measured first**, for the same reason: `jsonwire.Unquote` (Go's `unquoteBytes`) with a nil buffer counts, and then writes into a block of that size. Go's grows a buffer.
- **A value in an `any` is one block**: a `float64`, the words of a `string` or a `Number` with the bytes behind them, the words of a `[]any` with the elements behind them, a `map[string]any` with its own two. A bool takes none: it is one of two constants of the package. The elements of an array wait on a stack of the decoder until their number is known.
- **The value of a map is decoded where it lies in the map.** Go decodes into a temporary value and stores it. Here the key goes in first (`runtime.MapSet`), and the value is decoded at its address. A key that the map already has gets a new value, and its old one is given back. So the `UnmarshalText` of a key is called before the value is read: when both fail, the error of the key comes, where Go reports the one of the value; and after a method that failed, the map has the key with what the value was by then.
- **The error of a method is passed on as it is**, with its own tag and its route through this package. Go wraps the error of a `MarshalJSON` or a `MarshalText` in a `MarshalerError`, and adds the outer struct and field to an `UnmarshalTypeError` that an `UnmarshalJSON` returns: neither is done here, since an error cannot be changed and has no error inside it (SPEC P6).
- **The scanner needs no memory.** Go's keeps its stack of states in a slice that grows; this one has room in itself for the 10000 levels that Go accepts (10 kB on the stack of `Valid` and `Unmarshal`), so `Valid` takes no allocator. A `Decoder` has one scanner where Go's has two.
- **The depth.** `Marshal`, `Unmarshal` and `Free` call themselves for each level, as Go's do. Go's stack grows; here a thread has the stack that it was given. The functions that call themselves are split, so that little of each is on the stack: 10000 levels fit in the 8 MB of the main thread with both backends and without an optimizer. What such a function gets from one that it calls is one value (`member`, `place`, `tried`, `held`) and not several results: the address sanitizer puts room around each variable that another function writes. So 10000 levels of `Unmarshal` and `Free` fit with the sanitizer and `-mem-history` together as well, the build with the largest frames (`TestDeepJSON` of `internal/e2e`). With the address sanitizer, which makes frames larger, `Marshal` of 9999 nested objects does not fit; 3000 do. `Marshal` itself has no limit, as in Go: a value that is deeper than the stack ends the program. In a module of WebAssembly, whose engine has about 1 MB for calls, the readers take 1000 levels and not 10000 (`depth_wasm32.vare`): in a build without the optimizer about 2500 use up 1 MB.
- **A cycle** is found as in Go, from the thousandth pointer on. A pointer, a slice and a map are the same as one seen before when the type, the address and the length are.
- **The keys of a map are sorted with a heap sort** (`sortKeyed`) over a list that is a block of the allocator, given back before `Marshal` returns. Go calls `slices.SortFunc`.
- **A dynamic array** is written and read as a slice is. One that `Unmarshal` fills holds its allocator, so `append` grows it afterwards. An empty JSON array gives a slice or a dynamic array that is empty and not nil, without a block (`runtime.ZeroBlock`, the address that `make([]T, 0)` gives).
- **Embedded structs** (step 38.3) have Go's rules, worked out by the compiler as Go's `typeFields` works them out (`JSONFlat`), and written into the shape of the struct as the list `JSON` (SPEC §21): the fields of an embedded struct are fields of the struct that holds it, depth by depth; of two of one name the nearer stays, and of two of one depth the one whose name comes from its tag, and neither when both or neither do; an embedded struct with a name in its tag, and an embedded type that is no struct (a number, an interface, a pointer to a number), is one field with the name of its type; an embedded type that is not exported has its exported fields, and none at all when it is no struct; an embedded type is visited once. Each field of the list has the embedded fields that lead to it (`Via`): `Marshal` follows them and leaves the field out when an embedded pointer on the way is nil; `Unmarshal` makes the value of such a pointer, from the allocator, when a field behind it is read, and `Free` gives it back. A nil embedded pointer to a struct that is not exported cannot be set: Go saves the error `json: cannot set embedded pointer to unexported struct: T` and goes on, and here it is `UnmarshalType` with that message and the type `T` as `typeName` (the failure for a value that cannot be put where it should go). A field of an embedded struct has the path of its embedded fields in the `field` of an `UnmarshalType` (`Embed0a.Level1a`). The methods of an embedded type are the methods of the struct that holds it, in Go and here, so `Marshal` calls a `MarshalJSON` that a struct has from an embedded field, also when the field has a name in its tag.
- **The fields are found by going through them**: an exact name first, then one that is the same but for the case of its letters, of any alphabet (`fold.vare`). Go has two maps for each struct type.
- **A type that JSON has no form for**: a function, an unsafe pointer, a complex number (`complex64`, `complex128`, and a type made of one, step 39.3), and the types that Go does not have (`error`, `tag`, `route`, `place`) are `Unsupported` when encoded, and take only `null` when decoded. As in Go, a complex number has no `omitempty` (it is never empty) and no `,string` (the option is ignored), a map with a complex key is refused as a map with a key that is no string, integer or `TextMarshaler`, and a nil pointer to a complex number is `null`. A complex number that is decoded into is an `UnmarshalType` error whose `value` is `number`, `string`, `array`, `object` or `bool`, and a `null` leaves it; the rest of the value is decoded, as in Go.
- **`Buffered`** returns a reader that the decoder has in itself, good until the next `Decode` or `Token`; Go makes a new one.
- **An error that ends a stream** is kept, as in Go: every later call fails in the same way, with a copy of the error of the reader or the writer.
- **`Compact`, `Indent` and `HTMLEscape`** write into memory of `context.allocator` first and then into the buffer. Go takes the free end of the buffer.
- **The text of a string is `internal/jsonwire`** (since step 10.7), which `destiny` uses too. It escapes `<`, `>` and `&`; without that (`SetEscapeHTML(false)`) `appendString` of this package gives it the text between those characters. Base64 is `encoding/base64`, and floats are `internal/strconv`, which is Go's code.
- **`number.vare`** is a file of its own because the methods of `Number` call `strconv`, and `decode.vare` calls `internal/strconv`, which has the same name.

## Left out

| What | Why |
|---|---|
| `SyntaxError`, `UnmarshalTypeError`, `InvalidUnmarshalError`, `UnsupportedTypeError`, `UnsupportedValueError` | tags, see the next section |
| `MarshalerError` | the error of a method is passed on as it is |
| `UnmarshalFieldError`, `InvalidUTF8Error` | Go no longer uses them |
| the cache of encoders and of the fields of a type, the pools of `encodeState` and `scanner` | the shape is constant data, and the states are on the stack |
| `v2_*.go`, `jsontext`, `v2`, `internal` | the experiment `jsonv2` |

## Errors and their tags

| Go | Here | Metadata |
|---|---|---|
| `SyntaxError{msg: "invalid character 'x' looking for beginning of value", Offset}` | `Syntax` of `Unmarshal`, `Compact`, `Indent`, `MarshalIndent`, `Decoder.Decode`, `Decoder.Token` and `Encoder.Encode`, message `invalid character` | `char` (`'x'`, written as Go's `quoteChar` writes it), `where` (`looking for beginning of value`), `offset` |
| `SyntaxError{"unexpected end of JSON input", Offset}` | `Syntax` of `Unmarshal`, `Compact` and `Indent`, message `unexpected end of JSON input` | `offset` |
| `SyntaxError{"expected comma after array element", Offset}`, `SyntaxError{"expected colon after object key", Offset}` | `Decoder.Decode.Syntax`, with the same messages | `offset` |
| `SyntaxError{"not at beginning of value", Offset}` | `Decoder.Decode.Syntax`, message `not at beginning of value` | `offset` |
| `UnmarshalTypeError{Value, Type, Offset, Struct, Field}` | `UnmarshalType` of `Unmarshal` and `Decoder.Decode`, message `json: cannot unmarshal the value into the type` | `value` (`number 300`), `typeName`, `offset`, `structName`, `field` (`Inner.Count`) |
| `json: invalid use of ,string struct tag, trying to unmarshal "x" into bool` | `UnmarshalType`, message `json: invalid use of ,string struct tag` | `value` (`x`), `typeName` |
| `... trying to unmarshal unquoted value into bool` | `UnmarshalType`, message `json: invalid use of ,string struct tag, trying to unmarshal unquoted value` | `typeName` |
| `json: invalid number literal, trying to unmarshal "x" into Number` | `UnmarshalType`, message `json: invalid number literal` | `value`, `typeName` |
| `base64.CorruptInputError` | `UnmarshalType`, message `json: illegal base64 data` | `typeName`, `offset` (of the string, not of the byte in it) |
| `InvalidUnmarshalError{Type}` | `NotAPointer` of `Unmarshal` and `Decoder.Decode`, messages `json: Unmarshal(nil)`, `json: Unmarshal(non-pointer)`, `json: Unmarshal(nil pointer)` | `typeName` |
| `json: unknown field "x"` | `Decoder.Decode.UnknownField` | `field` (the first 256 bytes of the key), `structName`, `offset` |
| `io.EOF` | `EOF` of `Decoder.Decode` and `Decoder.Token` | |
| `io.ErrUnexpectedEOF` | `Decoder.Decode.UnexpectedEOF` | `offset` |
| the other errors of the reader and of the writer | passed on | |
| `UnsupportedTypeError{Type}` | `Unsupported` of `Marshal` and `Encoder.Encode`, message `json: unsupported type` (and `...: the keys of a map are strings, integers or have a MarshalText`); Go's text is `json: unsupported type: complex128`, here the message and the metadata `typeName`, `complex128` (a message is a constant, SPEC P2) | `typeName`, `field` |
| `UnsupportedValueError{Value, Str}` | `Unsupported`, messages `json: unsupported value` and `json: unsupported value: encountered a cycle` | `value` (`NaN`, `+Inf`, `-Inf`), `typeName`, `field` |
| `json: invalid number literal "x"` | `Unsupported`, message `json: invalid number literal` | `value`, `typeName`, `field` |
| `MarshalerError` with a `SyntaxError` | `Unsupported`, messages `json: a MarshalJSON that returned no valid JSON` and `json: a RawMessage that is no valid JSON` | `typeName`, `field` |
| `MarshalerError` with the error of a method, and the error of an `UnmarshalJSON` or `UnmarshalText` | that error | |
| `json.RawMessage: UnmarshalJSON on nil pointer` | `RawMessage.UnmarshalJSON.NilPointer` | |

Only the exported functions fail with a tag of the package; the functions under them note what went wrong in their state, as Go's `saveError` does. `Token` reads a number, a string and a word with `Decode`, so what is wrong with one of them has the tags of `Decode`. `Compact` gives the offset of the error; Go's always says 0.

The names of types are those of the descriptions of the compiler, with the package: `json.T`, `map[string]int`. `type` and `struct` are words of the language, so the keys are `typeName` and `structName`. `field` of `Unsupported` is the innermost field of a struct that the value is in. A type has the name that the program wrote first for it, so `uint8` may read `byte`. A struct type without a name is written out in `structName` (`struct { V int }`), where Go's `Struct` is empty.

## Memory

- `Marshal(v, a)` and `MarshalIndent(v, prefix, indent, a)` allocate: the result is one block of `a`, which the caller frees with `free(b, a)`. They give back everything else, also what the methods of the program return to them.
- `Unmarshal(data, &v, a)` and `Decode(&v, a)` take every string, slice, dynamic array, map, pointed-to value and value in an interface from `a`, and give back to `a` what they replace. `Free(&v, a)` gives all of it back and leaves the value zero (SPEC §17.1). The value is therefore zero when `Unmarshal` starts, or holds memory of that allocator. With a value that has parts of another kind (a constant string as a default), the allocator is an arena, whose `Free` does nothing. After a failure the value holds what was decoded, and is freed in the same way.
- **What a program puts into a decoded value is its own.** `Free` takes everything in the value for memory of `a`.
- **A type with an `UnmarshalJSON` or an `UnmarshalText`.** What such a method took is known to the type only, so `Free` does not look into the value. It calls the method `Free` of the value when there is one: `func (x *T) Free(a mem.Allocator = context.allocator)`, which gets `a`, or `func (x *T) Free()`. A type without one has taken nothing, like `time.Time`, or the program gives that memory back before. `Unmarshal` does the same for a value that it replaces. The exception is `RawMessage`, which the package knows.
- The text of a `Number` is memory of the decoded value, as a string is. `Number.String` does not allocate: the result is the text itself.
- `Token(a)` takes a number and a string from `a`, and `Free(&t, a)` gives the token back. A `Delim`, a bool and nil take nothing, and `Free` does nothing for them.
- `Delim.String(a)` allocates: the caller frees the string with `free(s, a)`. (`String` of an `fmt.Stringer` gives its text in memory that it is told.)
- `NewDecoder(r, a)` and `NewEncoder(w, a)` allocate: each is one block of `a` with a buffer that grows, and `dec.Free()` and `enc.Free()` give both back. Neither touches the reader, the writer or a decoded value.
- `RawMessage.MarshalJSON(a)` and `RawMessage.UnmarshalJSON(data, a)` allocate a copy of `a`. The second gives back what the `RawMessage` held.
- `Compact`, `Indent` and `HTMLEscape` grow the buffer of the caller, which holds its own allocator.
- `Valid` does not allocate, nor does `Decoder.Buffered`.

## SIMD

Go's package has no assembly. The versions with vectors are in `scan_simd.vare`; each has its ported body with the suffix `Generic`, the reference of its test, which `-no-simd` runs. Those of `scanWhile` and `unquote` are in `scan_simd_test.vare`, and `-no-simd` runs the same loop inside the function itself: the decoder calls both at every level of a nested value, and a function that only chooses between two costs stack there under the address sanitizer. The runs are found with `internal/bytescan`, by the method of Go's assembly for a search of a byte (`indexbyte_amd64.s`). Measured in `docs/SIMD.md`, which has the numbers of every "none" below.

| Function | With vectors |
|---|---|
| `jsonwire.AppendString` | yes: `internal/jsonwire/PORT.md` |
| `jsonwire.Unquote` | yes: the same |
| `(*decodeState).unquote` | the check that a string has nothing to change skips the runs of ASCII |
| `stringEnd` | the runs without a quote and a backslash are skipped, after the first 7 bytes |
| `(*decodeState).scanWhile`, `(*Decoder).peek`, `nonSpace` | runs of white space between two values are skipped |
| `appendHTMLEscape` | the runs without `<`, `>`, `&` and 0xE2 are skipped |
| `equalFold` | 16 bytes of ASCII of each name compared at once |
| `checkValid`, `(*Decoder).readValue`, `(*decodeState).skip`, `appendCompact`, `appendIndent` | none: they step the scanner over a whole document. Skipping the insides of strings and the white space was 1.5 times as fast on documents of long strings only, and as fast or slower on documents of short ones |
| `appendString` without the escapes of HTML | none: the search for `<`, `>` and `&` is a small part of it, which `AppendEscaped` speeds up |
| `countArray` | none: the elements of an array are a few bytes apart, and it was slower |
| `numberEnd` | none: a number is short, and at 64 bytes it was 1.2 times as fast with gcc |
| `isZeroValue` for arrays and structs | none: it cannot compare memory, since padding may hold anything and an empty string has a pointer |
| `mem.Zero` after `Free` | the routine of the runtime, which has vectors |

`utf8.DecodeRune` is listed with `unicode/utf8` (`Valid`), `base64.Encoding.Encode` and `Decode` with `encoding/base64`, and `ParseUint` with `internal/strconv`.

## Tests

135 tests in 9 files. Eight of them are in `scan_simd_test.vare`: seven compare the versions with vectors with the ported loops through `testing/simdtest`, and `TestDocumentIsValid` checks the documents that they are made of. Their benchmarks are in `bench_simd_test.vare`. Of Go's tests and of the port's own there are 127. Every test runs with the allocator of `varemara test` that reports what was not freed, so each is also a test of `Free`.

| File of Go | Tests | Ported | Left out |
|---|---|---|---|
| `scanner_test.go` | 6 | 6 | |
| `encode_test.go` | 34 | 32 | 2, below |
| `decode_test.go` | 35 | 34 | 1, below |
| `stream_test.go` | 13 | 13 | |
| `number_test.go` | 1 | 1 | |
| `tagkey_test.go` | 1 | 1 | |
| `tags_test.go` | 1 | | 1: `TestTagParsing` tests the unexported `parseTag`; the compiler reads the tags (`TestJSONFields` of `internal/lower`) |
| `fuzz_test.go`, `bench_test.go`, `example_*_test.go`, `fold_test.go` | | | `fold_test.go` has only a fuzz test, whose property `TestEqualFold` asks of a list of names; examples and benchmarks are not ported |

Left out:

| Test | Why |
|---|---|
| `TestMarshalPanic`, `TestUnmarshalPanic` | a panic of a method goes through the package in Go, and `recover` catches it: there is no `recover` |
| `TestSynctestMarshal` | `testing/synctest`, and the cache that it is about |

Where the tests are: `embed_test.vare` has those about embedded fields (step 38.3: `TestAnonymousFields`, `TestEmbeddedBug`, `TestMarshalEmbeds`, `TestUnmarshalEmbeddedUnexported`, the rows of `TestUnmarshal` with `Top`, `S5` and `S10` as `TestUnmarshalEmbedded` and `TestDecoderOptionsEmbedded`), `json_test.vare` has those whose types have no methods, `marshaler_test.vare` those of `encode_test.go` and `decode_test.go` whose types have some, `scanner_test.vare` those of `scanner_test.go` with `TestHTMLEscape` and `TestUnmarshalMarshal`, which need its large value, `stream_test.vare` those of `stream_test.go` with `TestUnmarshalErrorAfterMultipleJSON`, and `number_test.vare` those about `Number`.

What changed in the tests that were ported:

- **No `fmt`.** The texts that Go makes with `fmt` in `marshaler_test.vare` and `stream_test.vare` are made by a `sprintf` of the tests, which knows the four verbs that they use. A test of this package cannot import `fmt`: `fmt` imports `os`, which grows outcomes (SPEC §17.5) and so has the package `destiny`, which imports this one.
- **Comparing.** Go compares what `Unmarshal` stored with `reflect.DeepEqual`. Here the value is encoded again and the JSON is compared (`roundTrip`, `failTrip`), or its fields are read.
- **Tables by kind.** The rows of Go's `TestUnmarshal` are in four tests: `TestUnmarshal` (plain values), `TestUnmarshalMethods` (types with methods), `TestUnmarshalNumber` (`UseNumber`) and `TestDecoderOptions` (`DisallowUnknownFields`). The rows with an embedded struct (`Top`, `S5`, `S10` and their rows of `DisallowUnknownFields`) are in `embed_test.vare` (step 38.3). The row `UnsupportedTypes` has a complex number as Go has (step 39.3), a pointer where Go has a channel, and a function. Go's rows with `allValueIndent` and `pallValueIndent` are not there: the compact ones are, and `TestMarshal` reads a smaller value with white space. A few rows are added (a key that comes twice, names that differ in the case of their letters). Its rows of syntax errors are `TestUnmarshalSyntaxErrors`, with the character, the place and the offset in place of Go's message. `TestEncodeBytekind`, `TestNilMarshal`, `TestOmitZero` and `TestUnmarshalNulls` have a second test for their types with methods (`TestEncodeBytekindMethods`, `TestNilMarshalMethods`, `TestOmitZeroMethod`, `TestUnmarshalNullMethods`).
- **`MarshalIndent`** in the four tests of `omitempty` and `omitzero`, and in `TestRoundtripStringTag`, is `Marshal`: the expected text is Go's without the white space.
- **`TestTaggedFieldDominates` and `TestDuplicatedFieldDisappears`** are Go's, with the embedded structs (step 38.3). `TestTwoTagsOneName` is the older form of the second, with two fields in one struct.
- **`TestSliceNoCycle`** builds its slices of slices with one block; Go's has an `[]any` in an `[]any`, a thousand deep.
- **`TestUnsupportedValues`** has every cycle of Go's test, with a pointer where Go puts a slice or a map into an interface (a value that is no pointer is copied when it goes into an interface, SPEC §5.1, so it cannot hold itself).
- **`TestMarshalFloat`** steps through every third length of the digits (Go: every length, or the last four with `-short`), and checks what Go's list of regular expressions checks with a function (`badFloat`): 13 of the 17 expressions. The four about too many significant digits are left out; that the text is the shortest one is what the tests of `internal/strconv` check. `math.Nextafter` is two functions of the test.
- **`TestMarshalerError`** asks for the tag and the route of the error of the method, since there is no `MarshalerError`.
- **`TestUnmarshalNulls`** has no `big.Int` and `bytes.Buffer`, and has a dynamic array.
- **`TestPrefilled`**: the rows of slices say what differs (a slice is replaced), what an interface holds before is decoded too, and a struct and a map that keep what the JSON does not name are added.
- **`TestInvalidUnmarshal`** has no `net.IP`; a slice takes its place.
- **`TestUnmarshalRescanLiteralMangledUnquote`** has a `map[string]string`: Go's key type has `UnmarshalText`, which `TestUnmarshalMapWithTextUnmarshalerStringKey` tests.
- **`TestUnmarshalMaxDepth`** has Go's four targets and a `RawMessage`, and also asks `Valid`. Its values have an allocator without routes: the one of a test writes down the route of every block, with a step for each function on the way.
- **`TestBlocking`** has a reader that fails when it is read once more than it should, where Go's has a pipe that nobody writes to. **`TestHTTPDecoding`** has a reader that gives the body of the answer, without a server: there is no package `net/http` yet.
- **The names** in a failure are compared as metadata, and every helper asserts the route of the failure (`err.HasRoute(Unmarshal.Syntax)`), which is what marks a tag as tested (SPEC §15).

The tests that Go does not have: `TestComplexUnsupported` and `TestComplexUnmarshal` (step 39.3: what a complex number does in `Marshal`, `Encoder.Encode` and `Unmarshal`, in a value of its own, a field, a slice, an array, an interface, a map as key and as value, and under `omitempty`, `omitzero`, `-` and `,string`; the program `testdata/run/39.2-complex-json`), `TestMarshalFloatGolden` (the numbers of Go's table that are marked golden, written as they were read), `TestUnmarshalSyntaxErrors` (above), `TestDynamic` (dynamic arrays, `Free`, and `Free` twice), `TestUnmarshalReplaces` (three times into one value, and `null` over what it held), `TestUnmarshalArena` and `TestAnyArena` (an arena, with a constant string in the value), `TestFreeAfterFailure` (what was decoded before a failure is freed; base64 that is none), `TestUnsupportedTypes` (a function in a struct, a map with keys of a bool, an error, a route), `TestInterfaces` (what an interface holds is encoded, a pointer in it is decoded into, and `Free` zeroes what it points to), `TestAnyTypes` (the types that an `any` gets), `TestFreeOwn` (`Free` with a type that has an `UnmarshalJSON`, with each form of its own `Free` and without one), `TestDeepValues` (values near the 10000 levels, written, read and freed), `TestTime` (a `time.Time`), `TestFoldedFields`, `TestRawMessageMethods`, `TestDecodeErrors` and `TestEncodeErrors` (every tag and message of the stream, and that it goes on), `TestDecoderAfterReaderError`, `TestTextMarshalerField`, `TestOmitZeroNegativeZero`, `TestBadMapKeyValue`, `TestIndentMaxDepth`. `TestCountingIsBounded` and `TestUncountedArrays` (the arrays of a deep tree are not counted for every level, and what is read without counting is the same).

`testdata/run/19.1-marshaler` and `testdata/run/19.1-stream` are programs that both backends run: methods with a pointer receiver that the program puts into no interface itself, and a stream of values with `Decoder`, `Encoder` and `Token`. `testdata/run/10.4-json` is the one of the core.
